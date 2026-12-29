package themeops

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"
)

const auditTimeout = 120 * time.Second

type fixedVersions []string

func (f *fixedVersions) UnmarshalJSON(data []byte) error {
	trimmed := strings.TrimSpace(string(data))
	if trimmed == "" || trimmed == "null" {
		*f = nil
		return nil
	}
	if strings.HasPrefix(trimmed, "[") {
		var list []string
		if err := json.Unmarshal(data, &list); err != nil {
			return err
		}
		*f = list
		return nil
	}
	var single string
	if err := json.Unmarshal(data, &single); err != nil {
		return err
	}
	if single != "" {
		*f = []string{single}
	}
	return nil
}

type auditVuln struct {
	Tool    string        `json:"tool"`
	Version string        `json:"version"`
	ID      string        `json:"id"`
	Fixed   fixedVersions `json:"fixed"`
	Source  struct {
		Path string `json:"path"`
	} `json:"source"`
}

func (v *auditVuln) UnmarshalJSON(data []byte) error {
	var raw map[string]jsontext.Value
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	if raw == nil {
		return errors.New("vulnerability entry must be an object")
	}
	if _, ok := raw["fixed"]; !ok {
		return errors.New("vulnerability entry missing 'fixed' field")
	}
	type alias auditVuln
	var parsed alias
	if err := json.Unmarshal(data, &parsed); err != nil {
		return err
	}
	if parsed.Tool == "" || parsed.Version == "" || parsed.ID == "" {
		return errors.New("vulnerability entry missing required tool, version, or id")
	}
	*v = auditVuln(parsed)
	return nil
}

type auditPayload struct {
	Vulnerabilities []auditVuln `json:"vulnerabilities"`
}

// RunMiseAudit audits the root, artworks, and screenshots mise locks, warning on unfixed advisories and failing on fixable ones.
func RunMiseAudit(ctx context.Context, root string, stderr io.Writer) error {
	env := miseEnv()
	execFn := func(c context.Context, dir string, args []string, timeout time.Duration) (cmdResult, error) {
		return runCommandEnv(c, env, dir, args, timeout)
	}
	return runMiseAuditWith(ctx, root, []string{".", "artworks", "screenshots"}, execFn, stderr)
}

func runMiseAuditWith(
	ctx context.Context,
	root string,
	dirs []string,
	execFn cmdRunner,
	stderr io.Writer,
) error {
	seen := make(map[string]struct{})
	var fixed []string
	for _, dir := range dirs {
		args := []string{"mise", "-C", dir, "audit", "--no-global", "--json"}
		res, err := execFn(ctx, root, args, auditTimeout)
		if err != nil {
			return err
		}
		vulns, err := parseMiseAuditOutput(dir, res)
		if err != nil {
			return err
		}
		fixed = append(fixed, collectAuditFindings(dir, vulns, seen, stderr)...)
	}
	if len(fixed) > 0 {
		for _, item := range fixed {
			if stderr != nil {
				_, _ = fmt.Fprintf(stderr, "fail: %s\n", item)
			}
		}
		return errors.New("fixable vulnerabilities found in mise audit")
	}
	return nil
}

func collectAuditFindings(dir string, vulns []auditVuln, seen map[string]struct{}, stderr io.Writer) []string {
	var fixed []string
	for _, v := range vulns {
		key := strings.Join([]string{v.Source.Path, v.Tool, v.Version, v.ID}, "\x00")
		if v.Source.Path != "" {
			if _, dup := seen[key]; dup {
				continue
			}
			seen[key] = struct{}{}
		}
		nonEmpty := nonEmptyStrings(v.Fixed)
		desc := fmt.Sprintf("%s: %s %s %s", dir, v.Tool, v.Version, v.ID)
		if len(nonEmpty) > 0 {
			fixed = append(fixed, desc+" fixed in "+strings.Join(nonEmpty, ", "))
		} else if stderr != nil {
			_, _ = fmt.Fprintf(stderr, "warn: %s (unfixed)\n", desc)
		}
	}
	return fixed
}

func nonEmptyStrings(items []string) []string {
	out := make([]string, 0, len(items))
	for _, item := range items {
		if s := strings.TrimSpace(item); s != "" {
			out = append(out, s)
		}
	}
	return out
}

func parseMiseAuditOutput(dir string, res cmdResult) ([]auditVuln, error) {
	if res.ExitCode != 0 && res.ExitCode != 1 {
		detail := diagnosticLine(res.Stderr)
		if detail == "" {
			detail = diagnosticLine(res.Stdout)
		}
		return nil, fmt.Errorf("mise audit (%s): exit %d: %s", dir, res.ExitCode, detail)
	}
	var payload auditPayload
	if err := json.Unmarshal([]byte(res.Stdout), &payload); err != nil {
		detail := diagnosticLine(res.Stderr)
		if res.ExitCode != 0 && strings.TrimSpace(res.Stdout) == "" && detail != "" {
			return nil, fmt.Errorf("mise audit (%s): exit %d: %s", dir, res.ExitCode, detail)
		}
		if res.ExitCode != 0 && detail != "" {
			return nil, fmt.Errorf("mise audit (%s): exit %d: invalid JSON: %w (%s)", dir, res.ExitCode, err, detail)
		}
		if detail != "" {
			return nil, fmt.Errorf("mise audit (%s): invalid JSON: %w (%s)", dir, err, detail)
		}
		return nil, fmt.Errorf("mise audit (%s): invalid JSON: %w", dir, err)
	}
	if payload.Vulnerabilities == nil {
		return nil, fmt.Errorf("mise audit (%s): missing vulnerabilities list (exit %d)", dir, res.ExitCode)
	}
	if res.ExitCode != 0 && len(payload.Vulnerabilities) == 0 {
		detail := diagnosticLine(res.Stderr)
		return nil, fmt.Errorf("mise audit (%s): exit %d with empty vulnerabilities: %s", dir, res.ExitCode, detail)
	}
	return payload.Vulnerabilities, nil
}
