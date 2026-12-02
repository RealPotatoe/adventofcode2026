package main

import "testing"

func TestPart1(t *testing.T) {
	tests := []struct {
		program string
		want    int
	}{
		{"obbvb", 1 + 3 + 6 + 1 + 5},
		{"roygbv", 11},
		{"vbgyor", 30},
		{"vvvvvv", 35},
	}

	for _, tt := range tests {
		t.Run(tt.program, func(t *testing.T) {
			if got := part1(parseProgram(tt.program)); got != tt.want {
				t.Errorf("part1(%q) = %d, want %d", tt.program, got, tt.want)
			}
		})
	}
}

func TestPart2(t *testing.T) {
	tests := []struct {
		program string
		want    int
	}{
		{"rybryb", 32},
		{"vrvbvg", 33},
		{"groovyyoyo", 55},
		{"roygbvroygbvroygbv", 103},
	}

	for _, tt := range tests {
		t.Run(tt.program, func(t *testing.T) {
			if got := part2(parseProgram(tt.program)); got != tt.want {
				t.Errorf("part2(%q) = %d, want %d", tt.program, got, tt.want)
			}
		})
	}
}
