package main

import (
	"cmp"
	"flag"
	"fmt"
	"maps"
	"os"
	"slices"

	"adventofcode2026/internal/aoc"
)

func main() {
	sample := flag.Bool("sample", false, "use sample.txt instead of input.txt")
	flag.Parse()

	file := "input.txt"
	if *sample {
		file = "sample.txt"
	}

	nums, err := aoc.ReadInts(file)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}

	fmt.Println("Part 1:", part1(nums))
	fmt.Println("Part 2:", part2(nums))
}

func part1(nums []int) int {
	ids := sortedByCount(nums)
	return product(ids[len(ids)-3:])
}

func part2(nums []int) int {
	return product(sortedByCount(nums)[:3])
}

func sortedByCount(nums []int) []int {
	counts := make(map[int]int)
	for _, n := range nums {
		counts[n]++
	}

	ids := slices.Collect(maps.Keys(counts))
	slices.SortFunc(ids, func(a, b int) int {
		return cmp.Compare(counts[a], counts[b])
	})
	return ids
}

func product(nums []int) int {
	result := 1
	for _, n := range nums {
		result *= n
	}
	return result
}
