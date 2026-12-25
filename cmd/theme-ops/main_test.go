package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestCLIHelpAndUsage(t *testing.T) {
	t.Parallel()
	okCases := [][]string{
		{"theme-ops"},
		{"theme-ops", "--help"},
		{"theme-ops", "design", "--help"},
		{"theme-ops", "audit-mise", "--help"},
		{"theme-ops", "artwork", "--help"},
		{"theme-ops", "screenshots", "--help"},
	}
	for _, args := range okCases {
		var out, errBuf bytes.Buffer
		if code := run(args, strings.NewReader(""), &out, &errBuf); code != 0 {
			t.Errorf("%v exit = %d, want 0 (stderr=%q)", args, code, errBuf.String())
		}
	}

	usageCases := []struct {
		args    []string
		wantErr string
	}{
		{args: []string{"theme-ops", "bogus"}, wantErr: "unknown command"},
		{args: []string{"theme-ops", "design", "--bogus"}, wantErr: "not defined"},
		{args: []string{"theme-ops", "artwork", "extra"}, wantErr: "unexpected arguments"},
	}
	for _, tc := range usageCases {
		var out, errBuf bytes.Buffer
		if code := run(tc.args, strings.NewReader(""), &out, &errBuf); code != 2 {
			t.Errorf("%v exit = %d, want 2 (stderr=%q)", tc.args, code, errBuf.String())
		}
		if !strings.Contains(errBuf.String(), tc.wantErr) {
			t.Errorf("%v stderr = %q, want substring %q", tc.args, errBuf.String(), tc.wantErr)
		}
	}
}
