// Command theme-ops runs repository validation, token export, theme generation, artwork generation, and screenshot capture for fmind/theme.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"

	"github.com/fmind/theme/internal/themeops"
)

var (
	errSIGINT  = errors.New("interrupted by SIGINT")
	errSIGTERM = errors.New("terminated by SIGTERM")
)

type usageError struct{ err error }

func (e usageError) Error() string { return e.err.Error() }
func (e usageError) Unwrap() error { return e.err }

type subcommand struct {
	name      string
	usage     string
	hasWrite  bool
	writeDesc string
	run       func(ctx context.Context, root string, write bool, stdout, stderr io.Writer) error
}

var commands = []subcommand{
	{
		name:  "design",
		usage: "Lint DESIGN.md frontmatter, tokens, contrast, and required sections",
		run: func(ctx context.Context, root string, _ bool, _, stderr io.Writer) error {
			return themeops.RunDesign(ctx, root, stderr)
		},
	},
	{
		name:      "generate",
		usage:     "Verify or regenerate CSS, Tailwind, terminal, CLI, TextMate, Mermaid-in-Zensical, and SVG assets",
		hasWrite:  true,
		writeDesc: "Regenerate derived theme, CSS, and SVG files in place",
		run:       themeops.RunGenerate,
	},
	{
		name:  "audit-mise",
		usage: "Run mise audit across root, artworks, and screenshots lockfiles",
		run: func(ctx context.Context, root string, _ bool, _, stderr io.Writer) error {
			return themeops.RunMiseAudit(ctx, root, stderr)
		},
	},
	{
		name:  "artwork",
		usage: "Regenerate branding SVGs, PNGs, previews, and manifest using Go and resvg",
		run: func(ctx context.Context, root string, _ bool, stdout, _ io.Writer) error {
			return themeops.GenerateArtwork(ctx, root, stdout)
		},
	},
	{
		name:  "screenshots",
		usage: "Capture terminal screenshots with VHS in an isolated environment",
		run: func(ctx context.Context, root string, _ bool, stdout, stderr io.Writer) error {
			return themeops.CaptureScreenshots(ctx, root, stdout, stderr)
		},
	},
}

func signalContext() (context.Context, func()) {
	ctx, cancel := context.WithCancelCause(context.Background())
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	go func() {
		select {
		case sig := <-sigCh:
			// Restore default handling so a second signal terminates immediately.
			signal.Stop(sigCh)
			if sig == syscall.SIGTERM {
				cancel(errSIGTERM)
			} else {
				cancel(errSIGINT)
			}
		case <-ctx.Done():
		}
	}()
	return ctx, func() {
		signal.Stop(sigCh)
		cancel(nil)
	}
}

func findSubcommand(name string) (subcommand, bool) {
	for _, cmd := range commands {
		if cmd.name == name {
			return cmd, true
		}
	}
	return subcommand{}, false
}

func writeRootHelp(w io.Writer) {
	_, _ = fmt.Fprintln(w, "theme-ops - Repository maintenance operations for fmind/theme")
	_, _ = fmt.Fprintln(w, "\nUsage:")
	_, _ = fmt.Fprintln(w, "  theme-ops <command> [flags]")
	_, _ = fmt.Fprintln(w, "\nCommands:")
	for _, cmd := range commands {
		_, _ = fmt.Fprintf(w, "  %-12s %s\n", cmd.name, cmd.usage)
	}
	_, _ = fmt.Fprintln(w, "  help         Show help for theme-ops or a command")
}

func writeSubcommandHelp(w io.Writer, cmd subcommand) {
	_, _ = fmt.Fprintf(w, "theme-ops %s - %s\n\nUsage:\n", cmd.name, cmd.usage)
	if cmd.hasWrite {
		_, _ = fmt.Fprintf(w, "  theme-ops %s [--write]\n\nFlags:\n  --write  %s\n", cmd.name, cmd.writeDesc)
		return
	}
	_, _ = fmt.Fprintf(w, "  theme-ops %s\n", cmd.name)
}

func dispatch(ctx context.Context, args []string, stdout, stderr io.Writer) error {
	if len(args) <= 1 || args[1] == "-h" || args[1] == "--help" {
		writeRootHelp(stdout)
		return nil
	}
	name := args[1]
	rest := args[2:]
	if name == "help" {
		if len(rest) == 0 {
			writeRootHelp(stdout)
			return nil
		}
		if len(rest) > 1 {
			return usageError{errors.New("unexpected arguments")}
		}
		sub, ok := findSubcommand(rest[0])
		if !ok {
			return usageError{fmt.Errorf("unknown command: %s", rest[0])}
		}
		writeSubcommandHelp(stdout, sub)
		return nil
	}
	sub, ok := findSubcommand(name)
	if !ok {
		return usageError{fmt.Errorf("unknown command: %s", name)}
	}
	fs := flag.NewFlagSet(sub.name, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	var write bool
	if sub.hasWrite {
		fs.BoolVar(&write, "write", false, sub.writeDesc)
	}
	if err := fs.Parse(rest); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			writeSubcommandHelp(stdout, sub)
			return nil
		}
		return usageError{err}
	}
	if fs.NArg() != 0 {
		return usageError{errors.New("unexpected arguments")}
	}
	root, err := themeops.FindRoot()
	if err != nil {
		return err
	}
	return sub.run(ctx, root, write, stdout, stderr)
}

func runWithContext(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	err := dispatch(ctx, args, stdout, stderr)
	if err == nil || errors.Is(err, syscall.EPIPE) {
		return 0
	}
	if errors.Is(ctx.Err(), context.Canceled) {
		cause := context.Cause(ctx)
		if errors.Is(cause, errSIGTERM) {
			_, _ = fmt.Fprintf(stderr, "theme-ops: %s\n", cause)
			return 143
		}
		if errors.Is(cause, errSIGINT) {
			_, _ = fmt.Fprintf(stderr, "theme-ops: %s\n", cause)
			return 130
		}
	}
	_, _ = fmt.Fprintf(stderr, "theme-ops: %s\n", err)
	if _, ok := errors.AsType[usageError](err); ok {
		return 2
	}
	return 1
}

func run(args []string, stdout, stderr io.Writer) int {
	ctx, stop := signalContext()
	defer stop()
	return runWithContext(ctx, args, stdout, stderr)
}

func main() {
	// Handle SIGPIPE in Go so broken pipes return cleanly without leaking SIG_IGN to children.
	signal.Notify(make(chan os.Signal, 1), syscall.SIGPIPE)
	os.Exit(run(os.Args, os.Stdout, os.Stderr))
}
