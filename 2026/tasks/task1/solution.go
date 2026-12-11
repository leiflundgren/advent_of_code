// Package task1 solves day 1, both parts.
//
// This one is a worked example so the scaffolding has something real to run.
// Part one multiplies the three most common integers in the input; part two
// multiplies the three least common ones.
package task1

import (
	"strconv"

	"aoc2026/internal/stream"
	"aoc2026/internal/task"
	"aoc2026/internal/util"
)

func init() {
	task.RegisterParts("1", "Example: most and least common products",
		SolveFirst, SolveSecond)
}

// IsBetterFunc reports whether x beats y. It is what lets FindBestElements
// pick either end of the range without knowing which one it is after.
type IsBetterFunc func(x int, y int) bool

func IsBigger(x int, y int) bool  { return x > y }
func IsSmaller(x int, y int) bool { return x < y }

func ReadSource(src stream.Source) (map[int]int, error) {
	counts := map[int]int{}
	err := stream.ForEachLine(src, func(line string) error {
		n := util.MustAtoi(line)
		counts[n]++
		return nil
	})
	return counts, err
}

// SolveFirst reads src and returns part one's answer.
func SolveFirst(src stream.Source) (string, error) {
	counts__, err := ReadSource(src)
	if err != nil {
		return "", err
	}

	top3 := FindBestElements(counts__, IsBigger, 3)
	return strconv.Itoa(MultiplyArray(top3)), nil
}

// SolveSecond reads src and returns part two's answer.
func SolveSecond(src stream.Source) (string, error) {
	counts__, err := ReadSource(src)
	if err != nil {
		return "", err
	}

	top3 := FindBestElements(counts__, IsSmaller, 3)
	return strconv.Itoa(MultiplyArray(top3)), nil
}

// FindBestElements returns the keys of the top counts, best first, where
// "best" is whatever isBetter says it is. It returns fewer than top entries if
// counts holds fewer, and leaves counts untouched.
func FindBestElements(counts map[int]int, isBetter IsBetterFunc, top int) []int {
	taken := make(map[int]bool, top)
	tops := make([]int, 0, top)

	for i := 0; i < top; i++ {
		best_key := 0
		best_val := 0
		found := false

		for key, cnt := range counts {
			if taken[key] {
				continue
			}
			// The first candidate wins by default; after that, ask isBetter.
			if found && !isBetter(cnt, best_val) {
				continue
			}
			best_key = key
			best_val = cnt
			found = true
		}
		if !found {
			break // counts is exhausted
		}
		taken[best_key] = true
		tops = append(tops, best_key)
	}

	return tops
}

// MultiplyArray returns the product of every element.
func MultiplyArray(array_ []int) int {
	sum := 1
	for _, n := range array_ {
		sum *= n
	}
	return sum
}
