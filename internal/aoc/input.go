package aoc

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

func ReadInts(filename string) ([]int, error) {
	_, caller, _, ok := runtime.Caller(1)
	if !ok {
		return nil, errors.New("aoc: cannot find caller directory")
	}
	path := filepath.Join(filepath.Dir(caller), filename)

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	fields := strings.Fields(string(data))
	nums := make([]int, 0, len(fields))
	for _, f := range fields {
		n, err := strconv.Atoi(f)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		nums = append(nums, n)
	}
	return nums, nil
}
