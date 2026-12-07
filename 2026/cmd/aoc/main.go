// Command aoc runs one Advent of Code task.
//
//	aoc -task 1.0                      # reads tasks/task1_0/input.txt
//	aoc -task 1.0 -input other.txt     # reads a specific file
//	aoc -task 1.0 -text "1 2 3"        # reads an inline string
//	cat input.txt | aoc -task 1.0 -    # reads standard input
//	aoc -list                          # show every registered task
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"aoc2026/internal/stream"
	"aoc2026/internal/task"
	_ "aoc2026/tasks" // registers every task
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run() error {
	var (
		id     = flag.String("task", "", "task to run, e.g. 1.0 or 1.5")
		input  = flag.String("input", "", "input file (default: <task dir>/input.txt, \"-\" for stdin)")
		text   = flag.String("text", "", "use this literal string as the input instead of a file")
		list   = flag.Bool("list", false, "list the registered tasks and exit")
		timing = flag.Bool("time", false, "print how long the solution took")
	)
	flag.Parse()

	if *list {
		for _, t := range task.All() {
			fmt.Printf("%-5s %s\n", t.ID, t.Title)
		}
		return nil
	}

	if *id == "" {
		flag.Usage()
		return fmt.Errorf("no -task given")
	}

	t, err := task.Lookup(*id)
	if err != nil {
		return err
	}

	src, err := pickSource(t, *input, *text)
	if err != nil {
		return err
	}

	start := time.Now()
	answer, err := t.Solve(src)
	elapsed := time.Since(start)
	if err != nil {
		return fmt.Errorf("task %s: %w", t.ID, err)
	}

	fmt.Printf("task %s (%s) [%s]\n%s\n", t.ID, t.Title, src.Name(), answer)
	if *timing {
		fmt.Printf("took %s\n", elapsed)
	}
	return nil
}

// pickSource decides where the input comes from: an explicit string, stdin,
// an explicit file, or the task's conventional input.txt.
func pickSource(t *task.Task, input, text string) (stream.Source, error) {
	if text != "" && input != "" {
		return nil, fmt.Errorf("-text and -input are mutually exclusive")
	}
	if text != "" {
		return stream.FromNamedString("<-text>", text), nil
	}
	if input == "-" {
		data, err := io.ReadAll(os.Stdin)
		if err != nil {
			return nil, fmt.Errorf("read stdin: %w", err)
		}
		return stream.FromNamedString("<stdin>", string(data)), nil
	}
	if input != "" {
		return stream.FromFile(input), nil
	}

	path := filepath.Join(filepath.FromSlash(t.ID.Dir()), "input.txt")
	if _, err := os.Stat(path); err != nil {
		return nil, fmt.Errorf("no input: %s not found (use -input or -text)", path)
	}
	return stream.FromFile(path), nil
}
