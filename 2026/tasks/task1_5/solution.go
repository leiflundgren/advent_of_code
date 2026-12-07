// Package task1_5 solves task 1.5.
//
// Worked example: the largest per-line sum of integers.
package task1_5

import (
	"strconv"

	"aoc2026/internal/stream"
	"aoc2026/internal/task"
	"aoc2026/internal/util"
)

func init() {
	task.RegisterFunc("1.5", "Example: largest line sum", Solve)
}

// Solve reads src and returns the answer.
func Solve(src stream.Source) (string, error) {
	lines, err := stream.Lines(src)
	if err != nil {
		return "", err
	}
	best := 0
	for i, line := range lines {
		sum := util.Sum(util.Ints(line))
		if i == 0 || sum > best {
			best = sum
		}
	}
	return strconv.Itoa(best), nil
}
