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
		{"theme-ops", "-h"},
		{"theme-ops", "--help"},
		{"theme-ops", "help"},
		{"theme-ops", "help", "generate"},
		{"theme-ops", "design", "--help"},
		{"theme-ops", "design", "-h"},
		{"theme-ops", "generate", "--help"},
		{"theme-ops", "audit-mise", "--help"},
		{"theme-ops", "artwork", "--help"},
		{"theme-ops", "screenshots", "--help"},
	}
	for _, args := range okCases {
		var out, errBuf bytes.Buffer
		if code := run(args, &out, &errBuf); code != 0 {
			t.Errorf("%v exit = %d, want 0 (stderr=%q)", args, code, errBuf.String())
		}
		if out.Len() == 0 {
			t.Errorf("%v stdout empty, want help output", args)
		}
	}

	usageCases := []struct {
		args    []string
		wantErr string
	}{
		{args: []string{"theme-ops", "bogus"}, wantErr: "unknown command"},
		{args: []string{"theme-ops", "help", "bogus"}, wantErr: "unknown command"},
		{args: []string{"theme-ops", "help", "a", "b"}, wantErr: "unexpected arguments"},
		{args: []string{"theme-ops", "design", "--bogus"}, wantErr: "not defined"},
		{args: []string{"theme-ops", "generate", "--bogus"}, wantErr: "not defined"},
		{args: []string{"theme-ops", "artwork", "extra"}, wantErr: "unexpected arguments"},
		{args: []string{"theme-ops", "generate", "extra"}, wantErr: "unexpected arguments"},
	}
	for _, tc := range usageCases {
		var out, errBuf bytes.Buffer
		if code := run(tc.args, &out, &errBuf); code != 2 {
			t.Errorf("%v exit = %d, want 2 (stderr=%q)", tc.args, code, errBuf.String())
		}
		if !strings.Contains(errBuf.String(), tc.wantErr) {
			t.Errorf("%v stderr = %q, want substring %q", tc.args, errBuf.String(), tc.wantErr)
		}
	}
}
