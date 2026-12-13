package task3

import (
	"os"
	"strings"
	"testing"

	"aoc2026/internal/stream"
)

// The maps from the puzzle description. Each is a grid of ground (.) and
// trees (#); the answer is how many grid-aligned squares have a tree at each
// of their four corners.
//
// The description runs the maps together, so they are kept apart here. Every
// sample map is square, which is what fixes where one ends and the next
// begins.
var samples = []struct {
	name string
	grid string
	want int
}{
	// "each of these small maps contains one square"
	{
		name: "corners of the whole map",
		grid: `#...#
.....
.....
.....
#...#`,
		want: 1,
	},
	{
		name: "square above an empty bottom row",
		grid: `.#..#
.....
.....
.#..#
.....`,
		want: 1,
	},
	{
		name: "smallest possible square, a 2x2 block",
		grid: `.....
.....
.##..
.##..
.....`,
		want: 1,
	},
	{
		name: "one square among many trees",
		grid: `#.###
.##.#
##.##
.#.#.
.##.#`,
		want: 1,
	},

	// "these maps each contain two squares"
	{
		name: "two squares, 4x4",
		grid: `#..#
.##.
.##.
#..#`,
		want: 2,
	},
	{
		name: "two squares sharing trees",
		grid: `#...#
.....
..#.#
.....
#.#.#`,
		want: 2,
	},
	{
		name: "two squares, 7x7",
		grid: `#...#..
.......
..#...#
.......
#...#..
.......
..#...#`,
		want: 2,
	},
	{
		name: "two squares among blocks",
		grid: `.##..
.##.#
.....
#.##.
..##.`,
		want: 2,
	},

	// "this map contains 5 squares (four small and one large)"
	{
		name: "lattice: four small squares and one large",
		grid: `#.#.#
.....
#.#.#
.....
#.#.#`,
		want: 5,
	},

	// "this map contains 30 squares"
	{
		name: "every position a tree",
		grid: `#####
#####
#####
#####
#####`,
		want: 30,
	},
}

func TestSolveFirstSamples(t *testing.T) {
	for _, s := range samples {
		t.Run(s.name, func(t *testing.T) {
			got, err := SolveFirst(stream.FromString(s.grid))
			if err != nil {
				t.Fatalf("SolveFirst: %v", err)
			}
			if got != s.want {
				t.Errorf("SolveFirst =\n%s\ngot %d squares, want %d", s.grid, got, s.want)
			}
		})
	}
}

// A grid with no trees at all, and one too small to hold a square, are the
// edges worth pinning down early.
func TestSolveFirstDegenerate(t *testing.T) {
	cases := []struct {
		name string
		grid string
		want int
	}{
		{"empty ground", ".....\n.....\n.....\n.....\n.....", 0},
		{"a single tree", "#", 0},
		{"one row", "#####", 0},
		{"one column", "#\n#\n#\n#", 0},
		{"three corners only", "#.#\n...\n#..", 0},
		{"the smallest square there is", "##\n##", 1},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := SolveFirst(stream.FromString(c.grid))
			if err != nil {
				t.Fatalf("SolveFirst: %v", err)
			}
			if got != c.want {
				t.Errorf("SolveFirst =\n%s\ngot %d, want %d", c.grid, got, c.want)
			}
		})
	}
}

// The real input must at least parse and produce an answer. The expected
// value is unknown until the puzzle is solved, so this only pins down that
// reading the file works and the count is sane.
func TestSolveFirstRealInput(t *testing.T) {
	const path = "input.txt"
	data, err := os.ReadFile(path)
	if err != nil {
		t.Skipf("no %s yet: %v", path, err)
	}
	text := strings.TrimRight(string(data), "\n")
	if text == "" {
		t.Skipf("%s is empty", path)
	}

	got, err := SolveFirst(stream.FromFile(path))
	if err != nil {
		t.Fatalf("SolveFirst(%s): %v", path, err)
	}
	if got < 0 {
		t.Errorf("SolveFirst(%s) = %d, want a count of zero or more", path, got)
	}
	t.Logf("%s: %d lines, answer %d", path, len(strings.Split(text, "\n")), got)
}

// Part two counts squares at ANY rotation, not just grid-aligned ones, so
// every part-one square still counts and tilted ones are added to them.
//
// As with part one the description runs the maps together; every sample map
// being square is what fixes the boundaries.
var rotatedSamples = []struct {
	name string
	grid string
	want int
}{
	// "these maps each contain one square"
	{
		name: "grid-aligned, so it counts here too",
		grid: `#...#
.....
.....
.....
#...#`,
		want: 1,
	},
	{
		name: "tilted by a 3-1 edge",
		grid: `.#...
....#
.....
#....
...#.`,
		want: 1,
	},
	{
		name: "a diamond, tilted 45 degrees",
		grid: `..#..
.....
#...#
.....
..#..`,
		want: 1,
	},
	{
		name: "tilted by a 4-2 edge, 7x7",
		grid: `....#..
.......
#......
.......
......#
.......
..#....`,
		want: 1,
	},

	// "these maps each contain 6 squares (four small squares, a medium
	// square, and a large square)"
	{
		name: "lattice: four small, one tilted medium, one large",
		grid: `#..#..#
.......
.......
#..#..#
.......
.......
#..#..#`,
		want: 6,
	},
	{
		name: "six squares, none of them grid-aligned",
		grid: `..#....
....#..
.#....#
...#...
#....#.
..#....
....#..`,
		want: 6,
	},

	// "this map contains 5 squares" -- the same map part one scores 1 on,
	// so the four extra squares are all tilted.
	{
		name: "one aligned square plus four tilted",
		grid: `#.###
.##.#
##.##
.#.#.
.##.#`,
		want: 5,
	},

	// "this map contains 196 squares"
	{
		name: "every position a tree, 7x7",
		grid: `#######
#######
#######
#######
#######
#######
#######`,
		want: 196,
	},
}

func TestSolveSecondSamples(t *testing.T) {
	for _, s := range rotatedSamples {
		t.Run(s.name, func(t *testing.T) {
			got, err := SolveSecond(stream.FromString(s.grid))
			if err != nil {
				t.Fatalf("SolveSecond: %v", err)
			}
			if got != s.want {
				t.Errorf("SolveSecond =\n%s\ngot %d squares, want %d", s.grid, got, s.want)
			}
		})
	}
}

// The smallest tilted square needs a 3x3 window: its corners are the four
// midpoints of the edges. Anything smaller can hold no tilted square at all.
func TestSolveSecondDegenerate(t *testing.T) {
	cases := []struct {
		name string
		grid string
		want int
	}{
		{"empty ground", ".....\n.....\n.....\n.....\n.....", 0},
		{"a single tree", "#", 0},
		{"one row", "#######", 0},
		{"the smallest aligned square", "##\n##", 1},
		{"the smallest tilted square", ".#.\n#.#\n.#.", 1},
		{"three corners of a tilt", ".#.\n#..\n.#.", 0},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := SolveSecond(stream.FromString(c.grid))
			if err != nil {
				t.Fatalf("SolveSecond: %v", err)
			}
			if got != c.want {
				t.Errorf("SolveSecond =\n%s\ngot %d, want %d", c.grid, got, c.want)
			}
		})
	}
}

// Every grid-aligned square is a square at rotation zero, so part two can
// never report fewer than part one on the same map.
func TestSolveSecondCountsAtLeastPartOne(t *testing.T) {
	for _, s := range samples {
		t.Run(s.name, func(t *testing.T) {
			first, err := SolveFirst(stream.FromString(s.grid))
			if err != nil {
				t.Fatalf("SolveFirst: %v", err)
			}
			second, err := SolveSecond(stream.FromString(s.grid))
			if err != nil {
				t.Fatalf("SolveSecond: %v", err)
			}
			if second < first {
				t.Errorf("part 2 found %d squares but part 1 found %d on\n%s",
					second, first, s.grid)
			}
		})
	}
}

// The real input must parse and produce an answer, as for part one.
func TestSolveSecondRealInput(t *testing.T) {
	const path = "input.txt"
	if _, err := os.Stat(path); err != nil {
		t.Skipf("no %s yet: %v", path, err)
	}

	got, err := SolveSecond(stream.FromFile(path))
	if err != nil {
		t.Fatalf("SolveSecond(%s): %v", path, err)
	}
	if got < 0 {
		t.Errorf("SolveSecond(%s) = %d, want a count of zero or more", path, got)
	}
	t.Logf("%s: answer %d", path, got)
}
