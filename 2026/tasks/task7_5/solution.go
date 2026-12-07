// Package task7_5 solves task 7.5.
package task7_5

import (
	"errors"

	"aoc2026/internal/stream"
	"aoc2026/internal/task"
)

func init() {
	task.RegisterFunc("7.5", "Task 7.5 (not solved yet)", Solve)
}

// ErrNotImplemented is returned until this task is solved.
var ErrNotImplemented = errors.New("task 7.5: not implemented yet")

// Solve reads src and returns the answer.
func Solve(src stream.Source) (string, error) {
	lines, err := stream.Lines(src)
	if err != nil {
		return "", err
	}
	_ = lines

	return "", ErrNotImplemented
}
