// Package task1_0 solves task 1.0.
//
// This one is a worked example so the scaffolding has something real to run:
// sum every integer appearing in the input.
package task1_0

import (
	"aoc2026/internal/stream"
	"aoc2026/internal/task"
	"aoc2026/internal/util"
	"fmt"
	"os"
	"strconv"
)

func init() {
	task.RegisterFunc("1.0", "Example: find most common, then multiply", Solve)
}

// Solve reads src and returns the answer.
func Solve(src stream.Source) (string, error) {
	top3, err := FindMostCommon(src, 3)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Solve: %v", err)
	}

	sum := MultiplyArray(top3)
	return strconv.Itoa(sum), nil
}

// 186276 counts how often each integer appears in src and returns
// the most common ones
func FindMostCommon(src stream.Source, top int) ([]int, error) {
	counts := map[int]int{}
	err := stream.ForEachLine(src, func(line string) error {
		n := util.MustAtoi(line)
		counts[n]++
		return nil
	})
	if err != nil {
		return []int{}, err
	}

	tops := make([]int, 0)
	for i := 0; i < top; i++ {
		max_key := -1
		max_val := 0

		for key, cnt := range counts {
			if cnt <= max_val {
				continue
			}
			max_key = key
			max_val = cnt
		}
		tops = append(tops, max_key)
		counts[max_key] = 0 // will not be largets any more
	}

	return tops, nil
}

func MultiplyArray(array_ []int) int {
	sum := 1
	for _, n := range array_ {
		sum *= n
	}
	return sum
}
