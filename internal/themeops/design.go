package themeops

import (
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/go-cmp/cmp"
)

const designTimeout = 30 * time.Second

type designExport struct {
	flags  []string
	relOut string
}

type designFinding struct {
	Severity string `json:"severity"`
	Rule     string `json:"rule"`
	Message  string `json:"message"`
}

var defaultDesignExports = []designExport{
	{flags: []string{"--format", "css-vars", "--prefix", "fmind"}, relOut: "themes/css/fmind.css"},
	{flags: []string{"--format", "css-tailwind"}, relOut: "themes/tailwind/fmind.css"},
}

// RunDesign lints DESIGN.md and verifies or regenerates CSS and Tailwind token files.
func RunDesign(ctx context.Context, root string, write bool, stderr io.Writer) error {
	return runDesignWith(ctx, root, write, defaultDesignExports, runCommand, stderr)
}

func runDesignWith(
	ctx context.Context,
	root string,
	write bool,
	exports []designExport,
	execFn cmdRunner,
	stderr io.Writer,
) error {
	designPath := filepath.Join(root, "DESIGN.md")
	if write {
		return writeDesignExports(ctx, root, designPath, exports, execFn)
	}

	findings, err := lintDesignMD(ctx, root, designPath, execFn)
	if err != nil {
		return err
	}
	for _, f := range findings {
		_, _ = fmt.Fprintf(stderr, "DESIGN.md %s [%s]: %s\n", f.Severity, f.Rule, f.Message)
	}

	stale, err := checkDesignExports(ctx, root, designPath, exports, execFn, stderr)
	if err != nil {
		return err
	}
	if len(findings) > 0 || stale {
		return errors.New("DESIGN.md lint findings or stale generated tokens")
	}
	return nil
}

func writeDesignExports(ctx context.Context, root, designPath string, exports []designExport, execFn cmdRunner) error {
	rendered := make([]string, len(exports))
	for i, exp := range exports {
		out, err := exportDesignToken(ctx, root, designPath, exp, execFn)
		if err != nil {
			return err
		}
		rendered[i] = out
	}
	for i, exp := range exports {
		target := filepath.Join(root, filepath.FromSlash(exp.relOut))
		if err := atomicWriteFile(target, []byte(rendered[i])); err != nil {
			return err
		}
	}
	return nil
}

func checkDesignExports(ctx context.Context, root, designPath string, exports []designExport, execFn cmdRunner, stderr io.Writer) (bool, error) {
	stale := false
	for _, exp := range exports {
		expected, err := exportDesignToken(ctx, root, designPath, exp, execFn)
		if err != nil {
			return false, err
		}
		target := filepath.Join(root, filepath.FromSlash(exp.relOut))
		actualBytes, err := os.ReadFile(target) //nolint:gosec // G304: export path is static inside repo root.
		if err != nil {
			return false, err
		}
		actual := string(actualBytes)
		if actual != expected {
			stale = true
			diff := cmp.Diff(strings.Split(actual, "\n"), strings.Split(expected, "\n"))
			_, _ = fmt.Fprintf(stderr, "%s differs from generated output:\n%s", exp.relOut, diff)
			_, _ = fmt.Fprintf(stderr, "%s is out of date; run `mise run tokens`.\n", exp.relOut)
		}
	}
	return stale, nil
}

func exportDesignToken(ctx context.Context, root, designPath string, exp designExport, execFn cmdRunner) (string, error) {
	args := append([]string{"design.md", "export"}, exp.flags...)
	args = append(args, designPath)
	res, err := execFn(ctx, root, args, designTimeout)
	if err != nil {
		return "", err
	}
	if res.ExitCode != 0 {
		return "", formatCmdFailure("design.md", args[1:], res.ExitCode, res.Stderr, res.Stdout)
	}
	return res.Stdout, nil
}

func lintDesignMD(ctx context.Context, root, designPath string, execFn cmdRunner) ([]designFinding, error) {
	args := []string{"design.md", "lint", designPath}
	res, err := execFn(ctx, root, args, designTimeout)
	if err != nil {
		return nil, err
	}
	if res.ExitCode != 0 && res.ExitCode != 1 {
		return nil, formatCmdFailure("design.md", args[1:], res.ExitCode, res.Stderr, res.Stdout)
	}
	var payload struct {
		Findings []map[string]any `json:"findings"`
	}
	if err := json.Unmarshal([]byte(res.Stdout), &payload); err != nil {
		return nil, formatCmdFailure("design.md", args[1:], res.ExitCode, res.Stderr, res.Stdout)
	}
	if payload.Findings == nil {
		return nil, formatCmdFailure("design.md", args[1:], res.ExitCode, res.Stderr, res.Stdout)
	}
	findings := make([]designFinding, 0, len(payload.Findings))
	for _, raw := range payload.Findings {
		if raw == nil {
			return nil, formatCmdFailure("design.md", args[1:], res.ExitCode, res.Stderr, res.Stdout)
		}
		sev, okSev := raw["severity"].(string)
		rule, okRule := raw["rule"].(string)
		msg, okMsg := raw["message"].(string)
		if !okSev || !okRule || !okMsg {
			return nil, formatCmdFailure("design.md", args[1:], res.ExitCode, res.Stderr, res.Stdout)
		}
		if sev != "info" {
			findings = append(findings, designFinding{Severity: sev, Rule: rule, Message: msg})
		}
	}
	if res.ExitCode != 0 && len(findings) == 0 {
		return nil, formatCmdFailure("design.md", args[1:], res.ExitCode, res.Stderr, res.Stdout)
	}
	return findings, nil
}
