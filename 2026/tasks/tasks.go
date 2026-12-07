// Package tasks exists only to pull every task package into the binary, so
// that their init functions register them with the task registry.
package tasks

import (
	_ "aoc2026/tasks/task1_0"
	_ "aoc2026/tasks/task1_5"
	_ "aoc2026/tasks/task2_0"
	_ "aoc2026/tasks/task2_5"
	_ "aoc2026/tasks/task3_0"
	_ "aoc2026/tasks/task3_5"
	_ "aoc2026/tasks/task4_0"
	_ "aoc2026/tasks/task4_5"
	_ "aoc2026/tasks/task5_0"
	_ "aoc2026/tasks/task5_5"
	_ "aoc2026/tasks/task6_0"
	_ "aoc2026/tasks/task6_5"
	_ "aoc2026/tasks/task7_0"
	_ "aoc2026/tasks/task7_5"
)
