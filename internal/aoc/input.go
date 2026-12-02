package aoc

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

// Input reads input.txt from the directory of the calling .go file
// (e.g. days/day02/input.txt) and returns it without surrounding whitespace.
// It exits the program if the file can't be read.
func Input() string {
	// Caller(1) = whoever called Input. Keep this call directly in Input:
	// moving it into another helper would need Caller(2).
	_, caller, _, ok := runtime.Caller(1)
	if !ok {
		Must(0, errors.New("aoc: cannot find caller directory"))
	}
	path := filepath.Join(filepath.Dir(caller), "input.txt")

	data := Must(os.ReadFile(path))
	return strings.TrimSpace(string(data))
}

// ParseInts parses whitespace-separated integers.
// Puzzle input is trusted, so it panics on anything that isn't a number.
func ParseInts(s string) []int {
	fields := strings.Fields(s)
	nums := make([]int, 0, len(fields))
	for _, f := range fields {
		n, err := strconv.Atoi(f)
		if err != nil {
			panic(err)
		}
		nums = append(nums, n)
	}
	return nums
}
