// Command theme-ops runs repository validation, token export, artwork generation, and screenshot capture for fmind/theme.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"

	"github.com/urfave/cli/v3"

	"github.com/fmind/theme/internal/themeops"
)

var (
	errSIGINT  = errors.New("interrupted by SIGINT")
	errSIGTERM = errors.New("terminated by SIGTERM")
)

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

func rootAction(fn func(context.Context, *cli.Command, string) error) cli.ActionFunc {
	return func(ctx context.Context, c *cli.Command) error {
		if c.Args().Len() != 0 {
			return cli.Exit(errors.New("unexpected arguments"), 2)
		}
		root, err := themeops.FindRoot()
		if err != nil {
			return err
		}
		return fn(ctx, c, root)
	}
}

func newCommand(stdin io.Reader, stdout, stderr io.Writer) *cli.Command {
	onUsage := func(_ context.Context, _ *cli.Command, err error, _ bool) error {
		return cli.Exit(err, 2)
	}
	return &cli.Command{
		Name:           "theme-ops",
		Usage:          "Repository maintenance operations for fmind/theme",
		Reader:         stdin,
		Writer:         stdout,
		ErrWriter:      stderr,
		ExitErrHandler: func(context.Context, *cli.Command, error) {},
		OnUsageError:   onUsage,
		Action: func(_ context.Context, c *cli.Command) error {
			if c.Args().Len() > 0 {
				return cli.Exit(fmt.Errorf("unknown command: %s", c.Args().First()), 2)
			}
			return cli.ShowAppHelp(c)
		},
		Commands: []*cli.Command{
			{
				Name:         "design",
				Usage:        "Lint DESIGN.md and verify or regenerate CSS and Tailwind token files",
				OnUsageError: onUsage,
				Flags: []cli.Flag{
					&cli.BoolFlag{Name: "write", Usage: "Regenerate CSS and Tailwind token files in place"},
				},
				Action: rootAction(func(ctx context.Context, c *cli.Command, root string) error {
					return themeops.RunDesign(ctx, root, c.Bool("write"), stderr)
				}),
			},
			{
				Name:         "audit-mise",
				Usage:        "Audit root and screenshots mise locks with strict schema validation",
				OnUsageError: onUsage,
				Action: rootAction(func(ctx context.Context, _ *cli.Command, root string) error {
					return themeops.RunMiseAudit(ctx, root, stderr)
				}),
			},
			{
				Name:         "artwork",
				Usage:        "Regenerate branding SVGs, PNGs, previews, and manifest using Go and resvg",
				OnUsageError: onUsage,
				Action: rootAction(func(ctx context.Context, _ *cli.Command, root string) error {
					return themeops.GenerateArtwork(ctx, root, stdout)
				}),
			},
			{
				Name:         "screenshots",
				Usage:        "Capture terminal screenshots with VHS in an isolated environment",
				OnUsageError: onUsage,
				Action: rootAction(func(ctx context.Context, _ *cli.Command, root string) error {
					return themeops.CaptureScreenshots(ctx, root, stdout, stderr)
				}),
			},
		},
	}
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	ctx, stop := signalContext()
	defer stop()

	err := newCommand(stdin, stdout, stderr).Run(ctx, args)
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
	if ec, ok := errors.AsType[cli.ExitCoder](err); ok {
		return ec.ExitCode()
	}
	return 1
}

func main() {
	// Handle SIGPIPE in Go so broken pipes return cleanly without leaking SIG_IGN to children.
	signal.Notify(make(chan os.Signal, 1), syscall.SIGPIPE)
	os.Exit(run(os.Args, os.Stdin, os.Stdout, os.Stderr))
}
