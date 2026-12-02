package main

import (
	"cmp"
	"fmt"
	"maps"
	"slices"

	"adventofcode2026/internal/aoc"
)

type Color int

const (
	Red Color = iota
	Orange
	Yellow
	Green
	Blue
	Violet
	numColors
)

var sortOrder = []Color{Red, Violet, Blue, Green, Yellow, Orange}

func main() {
	program := parseProgram(aoc.Input())
	fmt.Println("Part 1:", part1(program))
	fmt.Println("Part 2:", part2(program))
}

func part1(program []Color) int {
	distance := 0
	pos := Red

	for _, c := range program {
		distance += stepBetween(pos, c)
		pos = c
	}
	return distance
}

func part2(program []Color) int {
	counts := make(map[Color]int)
	for _, c := range program {
		counts[c]++
	}

	keys := slices.Collect(maps.Keys(counts))
	slices.SortFunc(keys, func(a, b Color) int {
		return cmp.Compare(slices.Index(sortOrder, a), slices.Index(sortOrder, b))
	})

	distance := 0
	pos := Red

	for _, color := range keys {
		distance += stepBetween(pos, color)
		distance += (counts[color] - 1) * int(numColors)
		pos = color
	}

	return distance
}

func stepBetween(from, to Color) int {
	step := (to - from + numColors) % numColors
	if step == 0 {
		step = numColors
	}
	return int(step)
}

func parseColor(c byte) Color {
	switch c {
	case 'r':
		return Red
	case 'o':
		return Orange
	case 'y':
		return Yellow
	case 'g':
		return Green
	case 'b':
		return Blue
	case 'v':
		return Violet
	default:
		panic("unknown color")
	}
}

func parseProgram(program string) []Color {
	colors := make([]Color, len(program))
	for i := 0; i < len(program); i++ {
		colors[i] = parseColor(program[i])
	}
	return colors
}
