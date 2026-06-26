//go:build !cgo

package main

import (
	"fmt"
	"io"
	"os"
)

func main() {
	os.Exit(run(os.Stderr))
}

func run(stderr io.Writer) int {
	_, _ = fmt.Fprintln(stderr, "cmd/download/duckdb requires cgo; enable CGO_ENABLED=1")
	return 1
}
