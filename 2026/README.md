# Advent of Code 2026 — Go

One Go module (`aoc2026`) holding all 14 tasks (1.0, 1.5, 2.0 … 7.5), a common
utilities layer, and a single CLI that runs any one of them.

## Layout

```
2026/
  cmd/aoc/            the runner binary
  internal/stream/    input abstraction: string or file backed
  internal/grid/      2D character maps (x,y -> value)
  internal/task/      Solver interface + task registry
  internal/util/      shared parsing / math helpers
  tasks/task1_0/      one folder per task: solution.go, solution_test.go, input.txt
  tasks/task1_5/
  ...
  tasks/tasks.go      blank imports that pull every task into the binary
```

## Running

```sh
go run ./cmd/aoc -list                  # every registered task
go run ./cmd/aoc -task 1.0              # reads tasks/task1_0/input.txt
go run ./cmd/aoc -task 1.0 -time        # also print the elapsed time
go run ./cmd/aoc -task 1.0 -input x.txt # explicit file
go run ./cmd/aoc -task 1.0 -text "1 2"  # inline string
cat x.txt | go run ./cmd/aoc -task 1.0 -input -
```

Build a real binary with `go build -o aoc.exe ./cmd/aoc`.

`-task` accepts either form: `1.0` or the folder name `task1_0`. The second is
what the VS Code configs pass, so they can derive the task from the open file.

## VS Code

Open the `2026` folder itself as the workspace root. With any file of a task
open (say `tasks/task3_0/solution.go`), F5 offers:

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
go test ./...                 # everything
go test ./tasks/task1_0/      # one task
go test -run TestSolve ./...  # one test
```

Unsolved tasks ship with a skipped test, so the suite stays green.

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

```go
g, err := grid.ParseDots(src)       // '.' pads short rows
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

g.Replace('x', 'o')
g.Map(func(p grid.Point, r rune) rune { return r })
g2 := g.Clone()
m := g.ToMap('.')                   // sparse map[Point]rune

fmt.Print(g)                        // or g.Print(os.Stdout), g.Lines()
```

`grid.Point` is comparable, so it works directly as a map key or set member.

## Adding a solution

Each task folder already exists with a stub. Fill in `Solve`, put the puzzle
sample in the test's `sample` constant, drop the real input in `input.txt`, and
delete the `t.Skip`.

```go
func init() {
	task.RegisterFunc("2.0", "Short title", Solve)
}

func Solve(src stream.Source) (string, error) {
	lines, err := stream.Lines(src)
	if err != nil {
		return "", err
	}
	return strconv.Itoa(len(lines)), nil
}
```

Registration happens in `init`, so a new task is reachable from the CLI as soon
as its package is listed in `tasks/tasks.go` (all 14 already are).
