# Advent of Code 2026 — Go

One Go module (`aoc2026`) holding all 7 tasks (days 1 … 7), a common
utilities layer, and a single CLI that runs any one of them.

A task is one Advent of Code day. Both of a day's parts share the same input,
so one task solves both and returns the pair of answers.

## Layout

```
2026/
  cmd/aoc/            the runner binary
  internal/stream/    input abstraction: string or file backed
  internal/grid/      2D character maps (x,y -> value)
  internal/task/      Solver interface + task registry
  internal/util/      shared parsing / math helpers
  tasks/task1/        one folder per day: solution.go, solution_test.go, input.txt
  tasks/task2/
  ...
  tasks/tasks.go      blank imports that pull every task into the binary
```

## Running

```sh
go run ./cmd/aoc -list                # every registered task
go run ./cmd/aoc -task 1              # reads tasks/task1/input.txt
go run ./cmd/aoc -task 1 -time        # also print the elapsed time
go run ./cmd/aoc -task 1 -input x.txt # explicit file
go run ./cmd/aoc -task 1 -text "1 2"  # inline string
cat x.txt | go run ./cmd/aoc -task 1 -input -
```

Build a real binary with `go build -o aoc.exe ./cmd/aoc`.

It prints both parts:

```
task 1 (Example: ...) [tasks/task1/input.txt]
part 1: 186276
part 2: 7
```

`-task` accepts the day on its own (`1`) or the folder name (`task1`). The
second is what the VS Code configs pass, so they can derive the task from the
open file. The old half-task spellings (`1.0`, `1.5`, `task1_0`) still resolve
to their day.

## VS Code

Open the `2026` folder itself as the workspace root. With any file of a task
open (say `tasks/task3/solution.go`), F5 offers:

| Configuration | Does |
| --- | --- |
| Run THIS task (open file) | runs `cmd/aoc` against that task's `input.txt` |
| Test THIS task (open file) | runs that task's tests, verbose |
| Run task (pick from list) | same, choosing the id from a dropdown |
| Run task (pick, inline text) | prompts for literal input instead of a file |
| List tasks / Test everything | `-list`, and the whole suite |

The same pair exists without the debugger under **Tasks: Run Task** —
*aoc: run THIS task* and *aoc: test THIS task*. Debugging needs delve:
`go install github.com/go-delve/delve/cmd/dlv@latest`.

## Testing

```sh
go test ./...                      # everything
go test ./tasks/task1/             # one task
go test -run TestSolveFirst ./...  # one test
```

Unsolved parts ship with a skipped test, so the suite stays green.

## Input sources

`stream.Source` is the "reader base class": an interface with two backends,
both re-readable.

```go
src := stream.FromString("xyz\n...\n")   // in-memory
src := stream.FromFile("input.txt")      // on disk

lines, err := stream.Lines(src)          // []string, newlines stripped
text,  err := stream.Text(src)           // whole thing as one string
blocks,err := stream.Blocks(src)         // split on blank lines
err := stream.ForEachLine(src, func(line string) error { ... })

r, err := stream.Open(src)               // streaming, for huge inputs
defer r.Close()
for r.Next() { use(r.Line()) }
err = r.Err()
```

Because every task takes a `stream.Source`, a test feeds it the sample string
and the CLI feeds it the real file — same code path.

## 2D maps

`Grid[T]` holds any comparable cell type. Text parsing still gives you runes,
so the calls below are unchanged; `grid.Runes` is the alias for `Grid[rune]`.

```go
g, err := grid.ParseDots(src)       // '.' pads short rows -> *grid.Runes
g := grid.FromString("xyz\n...\n", '.')

g.Width(); g.Height()
g.Get(grid.Point{X: 1, Y: 0})       // out of bounds reads return g.Filler
v, ok := g.At(p)                    // ok == false when out of bounds
g.Set(p, '#')                       // out of bounds writes are ignored
g.Row(0); g.Column(0)

g.Find('S'); g.FindAll('#'); g.Count('x')
g.Neighbours(p, grid.Orthogonal)    // or grid.AllDirections for 8-way
g.Ray(p, grid.East, func(p grid.Point, r rune) bool { return true })
g.Each(func(p grid.Point, r rune) error { return nil })

g2 := g.Move(grid.East)             // every cell shifted, same size
g2 := g.MoveXY(-2, 1)
g2 := g.RotateClockwise()
g2 := g.Flip(grid.North)            // mirror along y: rows reversed
g2 := g.Flip(grid.East)             // mirror along x: columns reversed
g2 := g.Transpose()                 // mirror across the diagonal, w x h -> h x w
g.Resize(w, h)                      // in place, anchored top-left
g2 := g.Resized(w, h)               // same, as a copy
g.Replace('x', 'o')
g.Map(func(p grid.Point, r rune) rune { return r })
g2 := g.Clone()
m := g.ToMap('.')                   // sparse map[Point]rune

fmt.Print(g)                        // or g.Print(os.Stdout), g.Lines()
```

`grid.Point` is comparable, so it works directly as a map key or set member.

Cells need not be runes:

```go
g := grid.New(w, h, 0)                   // *grid.Grid[int], Filler 0
g := grid.New[*Node](w, h, nil)          // cells are pointers
digits := grid.FromStringAs(s, 0, func(r rune) int { return int(r - '0') })
heights, err := grid.ParseAs(src, 0, func(r rune) int { return int(r - '0') })
flags := grid.Convert(digits, func(n int) bool { return n%2 == 0 })

g.Values()                          // every cell, reading order, as a copy
g.RowCells(0); g.ColumnCells(0)     // the values; Row/Column render as text
g.FindFunc(pred); g.CountFunc(pred) // when == is not the test you want
g.Render = func(n int) string { ... } // how String and Row print a cell
```

`T` must be comparable because `Find`, `Count`, `Replace`, `ToMap` and
`CountIn` compare cells with `==`. Store pointers to anything that is not.

## Adding a solution

Each day's folder already exists with a stub holding both parts. Fill in
`SolveFirst` and `SolveSecond`, put the puzzle sample in the test's `sample`
constant, drop the real input in `input.txt`, and delete the `t.Skip`s.

```go
func init() {
	task.RegisterParts("2", "Short title", SolveFirst, SolveSecond)
}

func SolveFirst(src stream.Source) (string, error) {
	lines, err := stream.Lines(src)
	if err != nil {
		return "", err
	}
	return strconv.Itoa(len(lines)), nil
}

func SolveSecond(src stream.Source) (string, error) { ... }
```

`task.RegisterParts` stitches the two halves into one `Solver` returning a
`task.Answer{First, Second}`. Part one is run first; if part two is still
unimplemented, the CLI prints part one's answer and then reports the error, so
a day in progress stays runnable.

Registration happens in `init`, so a new task is reachable from the CLI as soon
as its package is listed in `tasks/tasks.go` (all 7 already are).
