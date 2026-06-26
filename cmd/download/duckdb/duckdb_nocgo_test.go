//go:build !cgo

package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestRunReportsCGORequirement(t *testing.T) {
	var stderr bytes.Buffer

	code := run(&stderr)

	if code != 1 {
		t.Fatalf("run() exit code = %d, want 1", code)
	}
	if got := stderr.String(); !strings.Contains(got, "requires cgo") {
		t.Fatalf("run() stderr = %q, want cgo guidance", got)
	}
	if got := stderr.String(); !strings.Contains(got, "CGO_ENABLED=1") {
		t.Fatalf("run() stderr = %q, want CGO_ENABLED=1 guidance", got)
	}
}
