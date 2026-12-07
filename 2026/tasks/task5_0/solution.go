// Package task5_0 solves task 5.0.
package task5_0

import (
	"errors"

	"aoc2026/internal/stream"
	"aoc2026/internal/task"
)

func init() {
	task.RegisterFunc("5.0", "Task 5.0 (not solved yet)", Solve)
}

// ErrNotImplemented is returned until this task is solved.
var ErrNotImplemented = errors.New("task 5.0: not implemented yet")

// Solve reads src and returns the answer.
func Solve(src stream.Source) (string, error) {
	lines, err := stream.Lines(src)
	if err != nil {
		return "", err
	}
	_ = lines

	return "", ErrNotImplemented
}
