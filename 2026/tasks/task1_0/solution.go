// Package task1_0 solves task 1.0.
//
// This one is a worked example so the scaffolding has something real to run:
// sum every integer appearing in the input.
package task1_0

import (
	"strconv"

	"aoc2026/internal/stream"
	"aoc2026/internal/task"
	"aoc2026/internal/util"
)

func init() {
	task.RegisterFunc("1.0", "Example: sum of all integers", Solve)
}

// Solve reads src and returns the answer.
func Solve(src stream.Source) (string, error) {
	total := 0
	err := stream.ForEachLine(src, func(line string) error {
		total += util.Sum(util.Ints(line))
		return nil
	})
	if err != nil {
		return "", err
	}
	return strconv.Itoa(total), nil
}
