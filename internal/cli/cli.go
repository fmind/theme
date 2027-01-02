// Package cli implements the urfave/cli/v3 command-line interface for theme.
package cli

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"

	"github.com/urfave/cli/v3"
	"golang.org/x/term"

	"github.com/fmind/theme/v17/internal/theme"
)

const (
	exitOK      = 0
	exitFail    = 1
	exitUsage   = 2
	exitSIGINT  = 130
	exitSIGTERM = 143
)

var (
	// ErrSIGINT signals exit code 130 when interrupted by os.Interrupt.
	ErrSIGINT = errors.New("interrupted by SIGINT")
	// ErrSIGTERM signals exit code 143 when terminated by SIGTERM.
	ErrSIGTERM = errors.New("terminated by SIGTERM")
)

type cliError struct {
	code     string
	exitCode int
	msg      string
	hint     string
	asJSON   bool
}

func (e cliError) Error() string { return e.msg }

type jsonErrorPayload struct {
	ErrorCode string `json:"error_code"`
	Message   string `json:"message"`
	Hint      string `json:"hint,omitempty"`
}

// Run executes the theme CLI and returns its POSIX exit code.
func Run(ctx context.Context, args []string, stdin io.Reader, stdout, stderr io.Writer, version string) int {
	if version == "" {
		version = "dev"
	}
	var unknownCmd string
	var parsedJSON bool
	cmd := buildRootCommand(stdin, stdout, stderr, version, &unknownCmd, &parsedJSON)
	if len(args) >= 2 && !strings.HasPrefix(args[1], "-") && args[1] != "help" && args[1] != "completion" && cmd.Command(args[1]) == nil {
		wantsJSON := slices.Contains(args[2:], "--json")
		return handleExit(ctx, cliError{
			code:     "usage_error",
			exitCode: exitUsage,
			msg:      "unknown command: " + args[1],
			hint:     "Run `theme --help` to see available commands.",
			asJSON:   wantsJSON,
		}, stderr, wantsJSON)
	}
	err := cmd.Run(ctx, args)
	if err == nil && unknownCmd != "" {
		err = cliError{
			code:     "usage_error",
			exitCode: exitUsage,
			msg:      "unknown command: " + unknownCmd,
			hint:     "Run `theme --help` to see available commands.",
			asJSON:   parsedJSON,
		}
	}
	return handleExit(ctx, err, stderr, parsedJSON)
}

func handleExit(ctx context.Context, err error, stderr io.Writer, parsedJSON bool) int {
	if errors.Is(context.Cause(ctx), ErrSIGINT) || errors.Is(err, ErrSIGINT) {
		return exitSIGINT
	}
	if errors.Is(context.Cause(ctx), ErrSIGTERM) || errors.Is(err, ErrSIGTERM) {
		return exitSIGTERM
	}
	if err == nil || errors.Is(err, syscall.EPIPE) {
		return exitOK
	}
	if cerr, ok := errors.AsType[cliError](err); ok {
		if cerr.msg != "" {
			writeError(stderr, cerr.asJSON || parsedJSON, cerr.code, cerr.msg, cerr.hint)
		}
		return cerr.exitCode
	}
	writeError(stderr, parsedJSON, "runtime_error", err.Error(), "")
	return exitFail
}

func writeError(w io.Writer, asJSON bool, code, msg, hint string) {
	if asJSON {
		payload := jsonErrorPayload{ErrorCode: code, Message: msg, Hint: hint}
		_ = writeJSON(w, payload)
		return
	}
	if hint != "" {
		_, _ = fmt.Fprintf(w, "theme: %s\nhint: %s\n", msg, hint)
		return
	}
	_, _ = fmt.Fprintf(w, "theme: %s\n", msg)
}

func isTTY(w io.Writer) bool {
	if os.Getenv("TERM") == "dumb" {
		return false
	}
	f, ok := w.(*os.File)
	if !ok {
		return false
	}
	return term.IsTerminal(int(f.Fd()))
}

func writeJSON(w io.Writer, v any) error {
	var (
		data []byte
		err  error
	)
	if isTTY(w) {
		data, err = json.Marshal(v, jsontext.WithIndent("  "), json.Deterministic(true))
	} else {
		data, err = json.Marshal(v, json.Deterministic(true))
	}
	if err != nil {
		return err
	}
	_, err = w.Write(append(data, '\n'))
	return err
}

func writeOut(w io.Writer, s string) error {
	_, err := io.WriteString(w, s)
	return err
}

func buildRootCommand(stdin io.Reader, stdout, stderr io.Writer, version string, unknownCmd *string, parsedJSON *bool) *cli.Command {
	onUsage := func(_ context.Context, c *cli.Command, err error, _ bool) error {
		if c != nil && c.Bool("json") {
			*parsedJSON = true
		}
		return cliError{
			code:     "usage_error",
			exitCode: exitUsage,
			msg:      err.Error(),
			hint:     "Run `theme --help` or `theme <command> --help` for usage.",
			asJSON:   *parsedJSON,
		}
	}
	return &cli.Command{
		Name:                  "theme",
		Usage:                 "Embed, sync, audit, and export Fmind design system assets.",
		HideVersion:           true,
		Writer:                stdout,
		ErrWriter:             stderr,
		EnableShellCompletion: true,
		ExitErrHandler:        func(_ context.Context, _ *cli.Command, _ error) {},
		OnUsageError:          onUsage,
		CommandNotFound: func(_ context.Context, _ *cli.Command, name string) {
			if unknownCmd != nil && *unknownCmd == "" {
				*unknownCmd = name
			}
		},
		Flags: []cli.Flag{
			&cli.BoolFlag{
				Name:    "version",
				Aliases: []string{"V"},
				Local:   true,
				Usage:   "Show version and exit.",
			},
		},
		Before: func(ctx context.Context, c *cli.Command) (context.Context, error) {
			if c.Bool("version") && c.Args().Len() > 0 {
				return ctx, cliError{
					code:     "usage_error",
					exitCode: exitUsage,
					msg:      "unexpected argument with --version: " + c.Args().First(),
				}
			}
			return ctx, nil
		},
		Action: func(ctx context.Context, c *cli.Command) error {
			if err := context.Cause(ctx); err != nil {
				return err
			}
			if c.Bool("version") {
				return writeOut(stdout, "theme version "+version+"\n")
			}
			if c.Args().Len() > 0 {
				return cliError{
					code:     "usage_error",
					exitCode: exitUsage,
					msg:      "unknown command: " + c.Args().First(),
					hint:     "Run `theme --help` to see available commands.",
				}
			}
			return cli.ShowAppHelp(c)
		},
		Description: "Examples:\n  theme list --json\n  theme show design\n  theme sync --file tailwind=assets/fmind.css\n  theme sync --file mermaid=docs/mermaid\n  theme check --diff\n  theme audit --banner .github/assets/banner.svg\n  theme contrast primary canvas --min 7\n  theme export --format css --prefix \"\"\n\nExit codes:\n  0    Success\n  1    Operational error (drift, audit finding, lint failure, or I/O error)\n  2    CLI usage error (invalid flags, unknown command, or missing inputs)\n  130  Interrupted (SIGINT)\n  143  Terminated (SIGTERM)",
		Commands: []*cli.Command{
			listCommand(stdout, version, parsedJSON),
			showCommand(stdout),
			syncCommand(stdout, stderr, version, parsedJSON),
			checkCommand(stdout, stderr, version, parsedJSON),
			auditCommand(stdout, stderr, version, parsedJSON),
			contrastCommand(stdout, version, parsedJSON),
			exportCommand(stdin, stdout),
			generateCommand(stdout, stderr, version, parsedJSON),
		},
	}
}

func listCommand(stdout io.Writer, version string, parsedJSON *bool) *cli.Command {
	return &cli.Command{
		Name:      "list",
		Usage:     "List embedded design system assets and SHA-256 digests.",
		ArgsUsage: "[prefix|alias]",
		Flags: []cli.Flag{
			&cli.BoolFlag{Name: "json", Usage: "Emit machine-readable JSON on stdout."},
		},
		Action: func(_ context.Context, c *cli.Command) error {
			asJSON := c.Bool("json")
			*parsedJSON = asJSON
			if c.Args().Len() > 1 {
				return cliError{code: "usage_error", exitCode: exitUsage, msg: "list accepts at most one prefix or alias", asJSON: asJSON}
			}
			assets, err := theme.ListAssets(c.Args().First())
			if err != nil {
				if errors.Is(err, theme.ErrAssetNotFound) {
					return cliError{
						code:     "not_found",
						exitCode: exitFail,
						msg:      err.Error(),
						hint:     "Run `theme list` to see available embedded assets.",
						asJSON:   asJSON,
					}
				}
				return cliError{code: "usage_error", exitCode: exitUsage, msg: err.Error(), asJSON: asJSON}
			}
			if asJSON {
				return writeJSON(stdout, struct {
					Version string            `json:"version"`
					Count   int               `json:"count"`
					Assets  []theme.AssetInfo `json:"assets"`
				}{
					Version: version,
					Count:   len(assets),
					Assets:  assets,
				})
			}
			for _, a := range assets {
				alias := a.Alias
				if alias == "" {
					alias = "-"
				}
				if err := writeOut(stdout, fmt.Sprintf("%s\t%s\t%d\t%s\n", a.Path, alias, a.Size, a.SHA256[:12])); err != nil {
					return err
				}
			}
			return nil
		},
	}
}

func showCommand(stdout io.Writer) *cli.Command {
	return &cli.Command{
		Name:      "show",
		Usage:     "Print an embedded asset verbatim to stdout (accepts full path or short alias).",
		ArgsUsage: "<asset|alias>",
		Action: func(_ context.Context, c *cli.Command) error {
			if c.Args().Len() != 1 {
				return cliError{
					code:     "usage_error",
					exitCode: exitUsage,
					msg:      "show requires exactly one asset path or alias",
					hint:     "Run `theme list` to see available embedded assets.",
				}
			}
			data, err := theme.ReadAsset(c.Args().First())
			if err != nil {
				if errors.Is(err, theme.ErrAssetNotFound) {
					return cliError{
						code:     "not_found",
						exitCode: exitFail,
						msg:      err.Error(),
						hint:     "Run `theme list` to see available embedded assets.",
					}
				}
				return cliError{code: "usage_error", exitCode: exitUsage, msg: err.Error()}
			}
			_, err = stdout.Write(data)
			return err
		},
	}
}

func resolveConfigAndBaseDir(rawDir, explicitCfg string) (baseDir string, cfg *theme.Config, err error) {
	if explicitCfg != "" {
		if strings.ContainsRune(explicitCfg, 0) {
			return "", nil, cliError{code: "usage_error", exitCode: exitUsage, msg: "config path contains NUL byte"}
		}
		var cfgPath string
		if rawDir != "" {
			baseDir, err = resolveBaseDir(rawDir)
			if err != nil {
				return "", nil, cliError{code: "usage_error", exitCode: exitUsage, msg: err.Error()}
			}
			cfgPath = explicitCfg
			if !filepath.IsAbs(cfgPath) {
				cfgPath = filepath.Join(baseDir, cfgPath)
			}
		} else {
			cfgPath, err = filepath.Abs(explicitCfg)
			if err != nil {
				return "", nil, cliError{code: "usage_error", exitCode: exitUsage, msg: err.Error()}
			}
			baseDir = filepath.Dir(cfgPath)
		}
		cfg, err = theme.LoadConfig(cfgPath)
		if err != nil {
			return "", nil, cliError{code: "io_error", exitCode: exitFail, msg: err.Error()}
		}
		return baseDir, cfg, nil
	}

	baseDir, err = resolveBaseDir(rawDir)
	if err != nil {
		return "", nil, cliError{code: "usage_error", exitCode: exitUsage, msg: err.Error()}
	}
	defaultPath := filepath.Join(baseDir, theme.DefaultConfigName)
	cfg, err = theme.LoadConfig(defaultPath)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return baseDir, &theme.Config{}, nil
		}
		return "", nil, cliError{code: "io_error", exitCode: exitFail, msg: err.Error()}
	}
	return baseDir, cfg, nil
}

func collectMappings(cfg *theme.Config, fileFlags []string) ([]theme.FileMapping, error) {
	out := slices.Clone(cfg.Sync)
	for _, raw := range fileFlags {
		m, err := theme.ParseMappingFlag(raw)
		if err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, nil
}

func resolveBaseDir(raw string) (string, error) {
	if raw == "" {
		return os.Getwd()
	}
	if strings.ContainsRune(raw, 0) {
		return "", errors.New("directory path contains NUL byte")
	}
	return filepath.Abs(raw)
}

func withJSONError(err error, asJSON bool) error {
	if cerr, ok := errors.AsType[cliError](err); ok {
		cerr.asJSON = cerr.asJSON || asJSON
		return cerr
	}
	return err
}

func syncCommand(stdout, stderr io.Writer, version string, parsedJSON *bool) *cli.Command {
	return &cli.Command{
		Name:  "sync",
		Usage: "Copy embedded theme assets (files, aliases, or directories) into destinations atomically.",
		Flags: []cli.Flag{
			&cli.StringSliceFlag{Name: "file", Usage: "Asset mapping `<asset|alias|dir>=<dest>` (repeatable)."},
			&cli.StringFlag{Name: "config", Usage: "Path to theme.yaml manifest."},
			&cli.StringFlag{Name: "dir", Aliases: []string{"C"}, Usage: "Base directory for destination paths (defaults to config dir or CWD)."},
			&cli.BoolFlag{Name: "dry-run", Aliases: []string{"n"}, Usage: "Report planned changes without writing files."},
			&cli.BoolFlag{Name: "diff", Usage: "Include line diffs for modified text files."},
			&cli.BoolFlag{Name: "json", Usage: "Emit machine-readable JSON on stdout."},
		},
		Action: func(_ context.Context, c *cli.Command) error {
			asJSON := c.Bool("json")
			*parsedJSON = asJSON
			if c.Args().Len() > 0 {
				return cliError{code: "usage_error", exitCode: exitUsage, msg: "sync accepts no positional arguments", asJSON: asJSON}
			}
			baseDir, cfg, err := resolveConfigAndBaseDir(c.String("dir"), c.String("config"))
			if err != nil {
				return withJSONError(err, asJSON)
			}
			mappings, err := collectMappings(cfg, c.StringSlice("file"))
			if err != nil {
				return cliError{code: "usage_error", exitCode: exitUsage, msg: err.Error(), asJSON: asJSON}
			}
			if len(mappings) == 0 {
				return cliError{
					code:     "usage_error",
					exitCode: exitUsage,
					msg:      "no sync mappings configured",
					hint:     "Pass --file <asset>=<dest> or create theme.yaml.",
					asJSON:   asJSON,
				}
			}
			report, err := theme.Sync(baseDir, mappings, theme.SyncOptions{
				DryRun: c.Bool("dry-run"),
				Diff:   c.Bool("diff"),
			})
			if err != nil {
				code := "runtime_error"
				hint := ""
				if errors.Is(err, theme.ErrAssetNotFound) {
					code = "not_found"
					hint = "Run `theme list` to see available embedded assets."
				}
				return cliError{code: code, exitCode: exitFail, msg: err.Error(), hint: hint, asJSON: asJSON}
			}
			if asJSON {
				return writeJSON(stdout, struct {
					Version string `json:"version"`
					*theme.SyncReport
				}{Version: version, SyncReport: report})
			}
			for _, res := range report.Results {
				if err := writeOut(stdout, fmt.Sprintf("%s\t%s\n", res.Status, res.To)); err != nil {
					return err
				}
				if res.Diff != "" {
					if err := writeOut(stderr, res.Diff); err != nil {
						return err
					}
				}
			}
			return nil
		},
	}
}

func checkCommand(stdout, stderr io.Writer, version string, parsedJSON *bool) *cli.Command {
	return &cli.Command{
		Name:  "check",
		Usage: "Verify synced files match embedded assets and run configured palette audits without writing.",
		Flags: []cli.Flag{
			&cli.StringSliceFlag{Name: "file", Usage: "Asset mapping `<asset|alias|dir>=<dest>` (repeatable)."},
			&cli.StringSliceFlag{Name: "audit", Usage: "Additional file or directory path to palette-audit (repeatable)."},
			&cli.StringSliceFlag{Name: "banner", Usage: "Additional SVG banner path to lint for dimensions, frame, and palette (repeatable)."},
			&cli.StringSliceFlag{Name: "ignore-hex", Usage: "Additional allowed #rrggbb hex color during audit (repeatable)."},
			&cli.StringFlag{Name: "config", Usage: "Path to theme.yaml manifest."},
			&cli.StringFlag{Name: "dir", Aliases: []string{"C"}, Usage: "Base directory for relative paths (defaults to config dir or CWD)."},
			&cli.BoolFlag{Name: "diff", Usage: "Include line diffs for drifted text files."},
			&cli.BoolFlag{Name: "json", Usage: "Emit machine-readable JSON on stdout."},
		},
		Action: func(_ context.Context, c *cli.Command) error {
			asJSON := c.Bool("json")
			*parsedJSON = asJSON
			if c.Args().Len() > 0 {
				return cliError{code: "usage_error", exitCode: exitUsage, msg: "check accepts no positional arguments", asJSON: asJSON}
			}
			baseDir, cfg, err := resolveConfigAndBaseDir(c.String("dir"), c.String("config"))
			if err != nil {
				return withJSONError(err, asJSON)
			}
			mappings, err := collectMappings(cfg, c.StringSlice("file"))
			if err != nil {
				return cliError{code: "usage_error", exitCode: exitUsage, msg: err.Error(), asJSON: asJSON}
			}
			cliAuditPaths := c.StringSlice("audit")
			auditPaths := append(slices.Clone(cfg.Audit.Paths), cliAuditPaths...)
			cliBannerPaths := c.StringSlice("banner")
			bannerPaths := append(slices.Clone(cfg.Audit.Banners), cliBannerPaths...)
			ignoreHex := append(slices.Clone(cfg.Audit.IgnoreHex), c.StringSlice("ignore-hex")...)
			if len(mappings) == 0 && len(auditPaths) == 0 && len(bannerPaths) == 0 {
				return cliError{
					code:     "usage_error",
					exitCode: exitUsage,
					msg:      "nothing to check",
					hint:     "Pass --file <asset>=<dest>, --audit <path>, --banner <svg>, or create theme.yaml.",
					asJSON:   asJSON,
				}
			}
			syncRep, err := theme.Sync(baseDir, mappings, theme.SyncOptions{
				CheckOnly: true,
				Diff:      c.Bool("diff"),
			})
			if err != nil {
				code := "runtime_error"
				if errors.Is(err, theme.ErrAssetNotFound) {
					code = "not_found"
				}
				return cliError{code: code, exitCode: exitFail, msg: err.Error(), asJSON: asJSON}
			}
			auditRep, err := runAuditTargets(baseDir, auditPaths, len(cliAuditPaths) > 0, bannerPaths, len(cliBannerPaths) > 0, ignoreHex)
			if err != nil {
				return cliError{code: "runtime_error", exitCode: exitFail, msg: err.Error(), asJSON: asJSON}
			}
			ok := syncRep.Drifted == 0 && len(auditRep.Findings) == 0
			if asJSON {
				if err := writeJSON(stdout, struct {
					Version string             `json:"version"`
					OK      bool               `json:"ok"`
					Sync    *theme.SyncReport  `json:"sync"`
					Audit   *theme.AuditReport `json:"audit"`
				}{
					Version: version,
					OK:      ok,
					Sync:    syncRep,
					Audit:   auditRep,
				}); err != nil {
					return err
				}
				if !ok {
					return cliError{exitCode: exitFail}
				}
				return nil
			}
			for _, res := range syncRep.Results {
				if res.Status == "unchanged" {
					continue
				}
				if err := writeOut(stderr, fmt.Sprintf("%s: %s (expected %s)\n", res.To, res.Status, res.From)); err != nil {
					return err
				}
				if res.Diff != "" {
					if err := writeOut(stderr, res.Diff); err != nil {
						return err
					}
				}
			}
			for _, f := range auditRep.Findings {
				if err := writeOut(stderr, formatFinding(f)); err != nil {
					return err
				}
			}
			if !ok {
				return cliError{
					code:     "conflict",
					exitCode: exitFail,
					msg:      fmt.Sprintf("check failed: %d drifted file(s), %d audit finding(s)", syncRep.Drifted, len(auditRep.Findings)),
					hint:     "Run `theme sync` to update drifted files and fix reported off-palette values.",
				}
			}
			return nil
		},
	}
}

func runAuditTargets(baseDir string, paths []string, allowAbsPaths bool, banners []string, allowAbsBanners bool, ignoreHex []string) (*theme.AuditReport, error) {
	report, err := theme.Audit(baseDir, paths, theme.AuditOptions{
		IgnoreHex:     ignoreHex,
		AllowAbsolute: allowAbsPaths,
	})
	if err != nil {
		return nil, err
	}
	if len(banners) > 0 {
		bannerRep, berr := theme.Audit(baseDir, banners, theme.AuditOptions{
			IgnoreHex:     ignoreHex,
			AllowAbsolute: allowAbsBanners,
			Banner:        true,
		})
		if berr != nil {
			return nil, berr
		}
		report.CheckedFiles += bannerRep.CheckedFiles
		report.Findings = append(report.Findings, bannerRep.Findings...)
		slices.SortFunc(report.Findings, func(a, b theme.AuditFinding) int {
			if c := strings.Compare(a.Path, b.Path); c != 0 {
				return c
			}
			if a.Line != b.Line {
				if a.Line < b.Line {
					return -1
				}
				return 1
			}
			return strings.Compare(a.Value, b.Value)
		})
	}
	return report, nil
}

func auditCommand(stdout, stderr io.Writer, version string, parsedJSON *bool) *cli.Command {
	return &cli.Command{
		Name:      "audit",
		Usage:     "Audit files or directories against the canonical Fmind palette, CSS guardrails, and SVG banner rules.",
		ArgsUsage: "[path...]",
		Flags: []cli.Flag{
			&cli.StringSliceFlag{Name: "banner", Usage: "SVG banner path to lint for dimensions, frame, and palette (repeatable)."},
			&cli.StringFlag{Name: "config", Usage: "Path to theme.yaml manifest."},
			&cli.StringFlag{Name: "dir", Aliases: []string{"C"}, Usage: "Base directory for relative paths (defaults to config dir or CWD)."},
			&cli.StringSliceFlag{Name: "ignore-hex", Usage: "Additional allowed #rrggbb hex color (repeatable)."},
			&cli.BoolFlag{Name: "json", Usage: "Emit machine-readable JSON on stdout."},
		},
		Action: func(_ context.Context, c *cli.Command) error {
			asJSON := c.Bool("json")
			*parsedJSON = asJSON
			baseDir, cfg, err := resolveConfigAndBaseDir(c.String("dir"), c.String("config"))
			if err != nil {
				return withJSONError(err, asJSON)
			}
			cliPaths := c.Args().Slice()
			cliBanners := c.StringSlice("banner")
			paths := cliPaths
			banners := cliBanners
			allowAbsPaths := len(cliPaths) > 0
			allowAbsBanners := len(cliBanners) > 0
			if len(paths) == 0 && len(banners) == 0 {
				paths = cfg.Audit.Paths
				banners = cfg.Audit.Banners
			}
			if len(paths) == 0 && len(banners) == 0 {
				return cliError{
					code:     "usage_error",
					exitCode: exitUsage,
					msg:      "no audit paths provided",
					hint:     "Pass file paths, --banner <svg>, or configure audit.paths / audit.banners in theme.yaml.",
					asJSON:   asJSON,
				}
			}
			ignoreHex := append(slices.Clone(cfg.Audit.IgnoreHex), c.StringSlice("ignore-hex")...)
			report, err := runAuditTargets(baseDir, paths, allowAbsPaths, banners, allowAbsBanners, ignoreHex)
			if err != nil {
				return cliError{code: "runtime_error", exitCode: exitFail, msg: err.Error(), asJSON: asJSON}
			}
			if asJSON {
				if err := writeJSON(stdout, struct {
					Version string `json:"version"`
					OK      bool   `json:"ok"`
					*theme.AuditReport
				}{
					Version:     version,
					OK:          len(report.Findings) == 0,
					AuditReport: report,
				}); err != nil {
					return err
				}
				if len(report.Findings) > 0 {
					return cliError{exitCode: exitFail}
				}
				return nil
			}
			for _, f := range report.Findings {
				if err := writeOut(stderr, formatFinding(f)); err != nil {
					return err
				}
			}
			if len(report.Findings) > 0 {
				return cliError{
					code:     "conflict",
					exitCode: exitFail,
					msg:      fmt.Sprintf("audit found %d issue(s) across %d file(s)", len(report.Findings), report.CheckedFiles),
				}
			}
			return nil
		},
	}
}

func contrastCommand(stdout io.Writer, version string, parsedJSON *bool) *cli.Command {
	return &cli.Command{
		Name:      "contrast",
		Usage:     "Compute WCAG 2.1 contrast ratio between two palette token names or #RRGGBB hex colors.",
		ArgsUsage: "<fg> <bg>",
		Flags: []cli.Flag{
			&cli.Float64Flag{Name: "min", Usage: "Exit 1 when contrast ratio is below this threshold (e.g. 3, 4.5, 7)."},
			&cli.BoolFlag{Name: "json", Usage: "Emit machine-readable JSON on stdout."},
		},
		Action: func(_ context.Context, c *cli.Command) error {
			asJSON := c.Bool("json")
			*parsedJSON = asJSON
			if c.Args().Len() != 2 {
				return cliError{
					code:     "usage_error",
					exitCode: exitUsage,
					msg:      "contrast requires exactly two colors (<fg> <bg>)",
					hint:     "Pass palette token names (e.g. primary canvas) or #RRGGBB hex colors.",
					asJSON:   asJSON,
				}
			}
			minRatio := c.Float64("min")
			report, err := theme.EvaluateContrast(c.Args().Get(0), c.Args().Get(1), minRatio)
			if err != nil {
				return cliError{code: "usage_error", exitCode: exitUsage, msg: err.Error(), asJSON: asJSON}
			}
			if asJSON {
				if err := writeJSON(stdout, struct {
					Version string `json:"version"`
					*theme.ContrastReport
				}{
					Version:        version,
					ContrastReport: report,
				}); err != nil {
					return err
				}
				if !report.OK {
					return cliError{exitCode: exitFail}
				}
				return nil
			}
			line := fmt.Sprintf("%.2f:1\t%s on %s\tAA-UI:%s AA:%s AAA:%s\n",
				report.Ratio,
				formatColorRef(report.FG),
				formatColorRef(report.BG),
				passFail(report.AAUI),
				passFail(report.AA),
				passFail(report.AAA),
			)
			if err := writeOut(stdout, line); err != nil {
				return err
			}
			if !report.OK {
				return cliError{
					code:     "conflict",
					exitCode: exitFail,
					msg:      fmt.Sprintf("contrast %.2f:1 is below minimum %.2f:1", report.Ratio, minRatio),
				}
			}
			return nil
		},
	}
}

func formatColorRef(ref theme.ColorRef) string {
	if ref.Token != "" {
		return fmt.Sprintf("%s (%s)", ref.Token, ref.Hex)
	}
	return ref.Hex
}

func passFail(ok bool) string {
	if ok {
		return "PASS"
	}
	return "FAIL"
}

func formatFinding(f theme.AuditFinding) string {
	if f.Line > 0 {
		return fmt.Sprintf("%s:%d: %s (%s)\n", f.Path, f.Line, f.Value, f.Reason)
	}
	return fmt.Sprintf("%s: %s (%s)\n", f.Path, f.Value, f.Reason)
}

func exportCommand(stdin io.Reader, stdout io.Writer) *cli.Command {
	return &cli.Command{
		Name:  "export",
		Usage: "Export DESIGN.md tokens as CSS custom properties, Tailwind v4 @theme, or JSON.",
		Flags: []cli.Flag{
			&cli.StringFlag{Name: "from", Usage: "Path to DESIGN.md (or '-' for stdin; defaults to embedded DESIGN.md)."},
			&cli.StringFlag{Name: "format", Usage: "Output format: css, tailwind, or json (required)."},
			&cli.StringFlag{Name: "prefix", Value: theme.DefaultCSSPrefix, Usage: "CSS custom-property prefix for --format css (pass \"\" for unprefixed tokens)."},
			&cli.StringFlag{Name: "output", Aliases: []string{"o"}, Usage: "Write output atomically to path instead of stdout."},
		},
		Action: func(_ context.Context, c *cli.Command) error {
			if c.Args().Len() > 0 {
				return cliError{code: "usage_error", exitCode: exitUsage, msg: "export accepts no positional arguments"}
			}
			format := strings.ToLower(strings.TrimSpace(c.String("format")))
			if format == "" {
				return cliError{
					code:     "usage_error",
					exitCode: exitUsage,
					msg:      "missing required flag --format (expected css, tailwind, or json)",
					hint:     "Run `theme export --help` for usage.",
				}
			}
			if c.IsSet("prefix") && format != "css" {
				return cliError{
					code:     "usage_error",
					exitCode: exitUsage,
					msg:      "--prefix is only supported with --format css",
				}
			}
			var (
				doc *theme.Spec
				err error
			)
			from := c.String("from")
			if from == "" {
				doc, err = theme.LoadEmbeddedDesign()
				if err != nil {
					return err
				}
			} else {
				var raw []byte
				if from == "-" {
					raw, err = io.ReadAll(stdin)
				} else {
					raw, err = readLocalFile(from)
				}
				if err != nil {
					return cliError{code: "io_error", exitCode: exitFail, msg: err.Error()}
				}
				var headings []string
				doc, headings, err = theme.ParseDesign(raw)
				if err != nil {
					return cliError{code: "runtime_error", exitCode: exitFail, msg: err.Error()}
				}
				if findings := theme.LintGenericDesign(doc, headings); len(findings) > 0 {
					return cliError{code: "runtime_error", exitCode: exitFail, msg: strings.Join(findings, "; ")}
				}
			}

			var out []byte
			switch format {
			case "css":
				cssStr, cerr := theme.ExportCSS(doc, c.String("prefix"))
				if cerr != nil {
					return cliError{code: "usage_error", exitCode: exitUsage, msg: cerr.Error()}
				}
				out = []byte(cssStr)
			case "tailwind":
				out = []byte(theme.ExportTailwind(doc))
			case "json":
				out, err = theme.ExportJSON(doc)
				if err != nil {
					return err
				}
			default:
				return cliError{
					code:     "usage_error",
					exitCode: exitUsage,
					msg:      fmt.Sprintf("unknown export format %q (expected css, tailwind, or json)", c.String("format")),
				}
			}
			dst := c.String("output")
			if dst == "" || dst == "-" {
				_, err = stdout.Write(out)
				return err
			}
			if err := theme.WriteFileAtomic(dst, out); err != nil {
				return cliError{code: "io_error", exitCode: exitFail, msg: err.Error()}
			}
			return nil
		},
	}
}

func readLocalFile(p string) ([]byte, error) {
	abs, err := filepath.Abs(p)
	if err != nil {
		return nil, err
	}
	resolved, err := filepath.EvalSymlinks(abs)
	if err != nil {
		return nil, err
	}
	root, err := os.OpenRoot(filepath.Dir(resolved))
	if err != nil {
		return nil, err
	}
	defer func() { _ = root.Close() }()
	return root.ReadFile(filepath.Base(resolved))
}

func generateCommand(stdout, stderr io.Writer, version string, parsedJSON *bool) *cli.Command {
	return &cli.Command{
		Name:   "generate",
		Hidden: true,
		Usage:  "Validate local DESIGN.md and verify or regenerate fmind/theme repository outputs.",
		Flags: []cli.Flag{
			&cli.BoolFlag{Name: "write", Usage: "Regenerate derived CSS, Tailwind, and palette SVG files in place."},
			&cli.BoolFlag{Name: "json", Usage: "Emit machine-readable JSON on stdout."},
		},
		Action: func(_ context.Context, c *cli.Command) error {
			asJSON := c.Bool("json")
			*parsedJSON = asJSON
			if c.Args().Len() > 0 {
				return cliError{code: "usage_error", exitCode: exitUsage, msg: "generate accepts no positional arguments", asJSON: asJSON}
			}
			cwd, err := os.Getwd()
			if err != nil {
				return err
			}
			root, err := theme.FindRepoRoot(cwd)
			if err != nil {
				return cliError{code: "not_found", exitCode: exitFail, msg: err.Error(), asJSON: asJSON}
			}
			report, genErr := theme.Generate(root, c.Bool("write"))
			if asJSON {
				if report != nil {
					if err := writeJSON(stdout, struct {
						Version string `json:"version"`
						OK      bool   `json:"ok"`
						*theme.GenerateReport
					}{
						Version:        version,
						OK:             genErr == nil,
						GenerateReport: report,
					}); err != nil {
						return err
					}
					if genErr != nil {
						return cliError{exitCode: exitFail}
					}
					return nil
				}
				return cliError{code: "runtime_error", exitCode: exitFail, msg: genErr.Error(), asJSON: true}
			}
			if report != nil {
				for _, f := range report.Findings {
					_ = writeOut(stderr, fmt.Sprintf("DESIGN.md: %s\n", f))
				}
				for _, res := range report.Results {
					if res.Diff != "" {
						_ = writeOut(stderr, fmt.Sprintf("%s differs from generated output:\n%s%s is out of date; run `mise run generate`.\n",
							res.To, res.Diff, res.To))
					}
				}
				if genErr == nil && report.Write {
					_ = writeOut(stdout, fmt.Sprintf("Generated %d/%d files.\n", report.Written, report.Total))
				}
			}
			if genErr != nil {
				return cliError{code: "runtime_error", exitCode: exitFail, msg: genErr.Error()}
			}
			return nil
		},
	}
}
