package main

import (
	"testing"

	"adventofcode2026/internal/aoc"
)

const sample = `57
57
55
57
76
78
57
45
43
78
43
76
43
78
57
45
57
76
43
43
76`

func TestSample(t *testing.T) {
	nums := aoc.ParseInts(sample)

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
