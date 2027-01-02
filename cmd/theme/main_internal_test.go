package main

import "testing"

//nolint:paralleltest // mutates package-level version variable
func TestEffectiveVersion(t *testing.T) {
	orig := version
	t.Cleanup(func() { version = orig })

	version = "v17.0.0"
	if got := effectiveVersion(); got != "17.0.0" {
		t.Errorf("effectiveVersion(v17.0.0) = %q, want 17.0.0", got)
	}
	version = ""
	if got := effectiveVersion(); got != fallbackVersion {
		t.Errorf("effectiveVersion(\"\") = %q, want %q", got, fallbackVersion)
	}
}

func TestSignalContext(t *testing.T) {
	t.Parallel()
	ctx, stop := signalContext()
	if ctx.Err() != nil {
		t.Fatalf("fresh signalContext unexpectedly done: %v", ctx.Err())
	}
	stop()
	if ctx.Err() == nil {
		t.Fatal("stopped signalContext should be canceled")
	}
}
