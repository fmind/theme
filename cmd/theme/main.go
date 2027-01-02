// Command theme embeds, syncs, audits, and exports Fmind design system assets.
package main

import (
	"context"
	"os"
	"os/signal"
	"runtime/debug"
	"strings"
	"syscall"

	"github.com/fmind/theme/v17/internal/cli"
)

const fallbackVersion = "dev"

// version is overridden at release build time via -X main.version={{.Version}}.
var version string

func effectiveVersion() string {
	if version != "" {
		return strings.TrimPrefix(version, "v")
	}
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" && info.Main.Version != "(devel)" {
		return strings.TrimPrefix(info.Main.Version, "v")
	}
	return fallbackVersion
}

func signalContext() (context.Context, func()) {
	ctx, cancel := context.WithCancelCause(context.Background())
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	go func() {
		select {
		case sig := <-sigCh:
			signal.Stop(sigCh)
			if sig == syscall.SIGTERM {
				cancel(cli.ErrSIGTERM)
			} else {
				cancel(cli.ErrSIGINT)
			}
		case <-ctx.Done():
		}
	}()
	return ctx, func() {
		signal.Stop(sigCh)
		cancel(nil)
	}
}

func main() {
	signal.Notify(make(chan os.Signal, 1), syscall.SIGPIPE)
	ctx, stop := signalContext()
	code := cli.Run(ctx, os.Args, os.Stdin, os.Stdout, os.Stderr, effectiveVersion())
	stop()
	os.Exit(code)
}
