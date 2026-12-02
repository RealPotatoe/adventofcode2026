package main

import (
	"errors"
	"io/fs"
	"testing"

	"adventofcode2026/internal/aoc"
)

func TestSample(t *testing.T) {
	nums, err := aoc.ReadInts("sample.txt")
	if errors.Is(err, fs.ErrNotExist) {
		t.Skip("sample.txt not present")
	}
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name string
		fn   func([]int) int
		want int
	}{
		{"part1", part1, 76 * 43 * 57},
		{"part2", part2, 45 * 78 * 55},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.fn(nums); got != tt.want {
				t.Errorf("%s(sample) = %d, want %d", tt.name, got, tt.want)
			}
		})
	}
}
