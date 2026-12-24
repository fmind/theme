package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestCLIHelpAndUsage(t *testing.T) {
	t.Parallel()
	for _, sub := range []string{"design", "audit-mise", "artwork", "screenshots"} {
		var out, errBuf bytes.Buffer
		code := run([]string{"theme-ops", sub, "--help"}, strings.NewReader(""), &out, &errBuf)
		if code != 0 {
			t.Errorf("%s --help exit = %d, want 0 (stderr=%q)", sub, code, errBuf.String())
		}
	}
	var out, errBuf bytes.Buffer
	if code := run([]string{"theme-ops", "artwork", "extra"}, strings.NewReader(""), &out, &errBuf); code != 2 {
		t.Errorf("unexpected arg exit = %d, want 2", code)
	}
}
