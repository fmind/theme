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
		Commands: []*cli.Command{
			{
				Name:         "design",
				Usage:        "Lint DESIGN.md and verify or regenerate CSS and Tailwind token files",
				OnUsageError: onUsage,
				Flags: []cli.Flag{
					&cli.BoolFlag{Name: "write", Usage: "Regenerate CSS and Tailwind token files in place"},
				},
				Action: func(ctx context.Context, c *cli.Command) error {
					if c.Args().Len() != 0 {
						return cli.Exit(errors.New("unexpected arguments"), 2)
					}
					root, err := themeops.FindRoot()
					if err != nil {
						return err
					}
					return themeops.RunDesign(ctx, root, c.Bool("write"), stderr)
				},
			},
			{
				Name:         "audit-mise",
				Usage:        "Audit root and screenshots mise locks with strict schema validation",
				OnUsageError: onUsage,
				Action: func(ctx context.Context, c *cli.Command) error {
					if c.Args().Len() != 0 {
						return cli.Exit(errors.New("unexpected arguments"), 2)
					}
					root, err := themeops.FindRoot()
					if err != nil {
						return err
					}
					return themeops.RunMiseAudit(ctx, root, stderr)
				},
			},
			{
				Name:         "artwork",
				Usage:        "Regenerate branding SVGs, PNGs, previews, and manifest using Go and resvg",
				OnUsageError: onUsage,
				Action: func(ctx context.Context, c *cli.Command) error {
					if c.Args().Len() != 0 {
						return cli.Exit(errors.New("unexpected arguments"), 2)
					}
					root, err := themeops.FindRoot()
					if err != nil {
						return err
					}
					return themeops.GenerateArtwork(ctx, root, stdout)
				},
			},
			{
				Name:         "screenshots",
				Usage:        "Capture terminal screenshots with VHS in an isolated environment",
				OnUsageError: onUsage,
				Action: func(ctx context.Context, c *cli.Command) error {
					if c.Args().Len() != 0 {
						return cli.Exit(errors.New("unexpected arguments"), 2)
					}
					root, err := themeops.FindRoot()
					if err != nil {
						return err
					}
					return themeops.CaptureScreenshots(ctx, root, stdout)
				},
			},
		},
	}
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	err := newCommand(stdin, stdout, stderr).Run(ctx, args)
	if err == nil {
		return 0
	}
	if errors.Is(err, syscall.EPIPE) {
		return 0
	}
	if errors.Is(ctx.Err(), context.Canceled) {
		if sig := context.Cause(ctx); sig != nil {
			_, _ = fmt.Fprintf(stderr, "theme-ops: interrupted: %s\n", sig)
		}
		return 130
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
