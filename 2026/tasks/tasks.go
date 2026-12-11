// Package tasks exists only to pull every task package into the binary, so
// that their init functions register them with the task registry.
package tasks

import (
	_ "aoc2026/tasks/task1"
	_ "aoc2026/tasks/task2"
	_ "aoc2026/tasks/task3"
	_ "aoc2026/tasks/task4"
	_ "aoc2026/tasks/task5"
	_ "aoc2026/tasks/task6"
	_ "aoc2026/tasks/task7"
)
