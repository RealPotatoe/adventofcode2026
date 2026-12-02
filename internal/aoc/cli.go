package aoc

import (
	"fmt"
	"os"
)

// Must returns v, or prints err and exits the program if err is non-nil.
func Must[T any](v T, err error) T {
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	return v
}
