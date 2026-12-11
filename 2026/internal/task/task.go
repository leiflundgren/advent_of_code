// Package task defines what a puzzle solution looks like and keeps a registry
// of every solution the binary knows about.
package task

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"sync"

	"aoc2026/internal/stream"
)

// ID is a task number such as 1.0, 1.5, 2.0 ... Day is the AoC day, Half is
// false for the ".0" task and true for the ".5" task.
type ID struct {
	Day  int
	Half bool
}

// ParseID turns a task id into an ID. It accepts the human form ("1.0",
// "1.5", "01.5") and the package/folder form ("task1_0", "1_0"), so editor
// configs can pass the name of the folder the open file lives in.
func ParseID(s string) (ID, error) {
	raw := strings.TrimSpace(s)
	norm := strings.TrimPrefix(raw, "task")
	norm = strings.ReplaceAll(norm, "_", ".")

	day, frac, ok := strings.Cut(norm, ".")
	if !ok {
		return ID{}, fmt.Errorf("task %q: expected form <day>.<0|5>, e.g. 1.0, 1.5 or task1_0", s)
	}
	d, err := strconv.Atoi(day)
	if err != nil || d < 1 {
		return ID{}, fmt.Errorf("task %q: bad day part %q", s, day)
	}
	switch frac {
	case "0":
		return ID{Day: d, Half: false}, nil
	case "5":
		return ID{Day: d, Half: true}, nil
	default:
		return ID{}, fmt.Errorf("task %q: fraction must be 0 or 5, got %q", s, frac)
	}
}

func (id ID) String() string {
	if id.Half {
		return fmt.Sprintf("%d.5", id.Day)
	}
	return fmt.Sprintf("%d.0", id.Day)
}

// Dir is the conventional source folder for this task, relative to the
// module root: tasks/task1_0, tasks/task1_5, ...
func (id ID) Dir() string {
	if id.Half {
		return fmt.Sprintf("tasks/task%d_5", id.Day)
	}
	return fmt.Sprintf("tasks/task%d_0", id.Day)
}

// sortKey orders 1.0 < 1.5 < 2.0 ...
func (id ID) sortKey() int {
	k := id.Day * 2
	if id.Half {
		k++
	}
	return k
}

// Solver is the one thing every task implements: read a Source, return the
// answer as a string.
type Solver interface {
	Solve(src stream.Source) (string, error)
}

// SolverFunc lets a plain function satisfy Solver.
type SolverFunc func(src stream.Source) (string, error)

func (f SolverFunc) Solve(src stream.Source) (string, error) { return f(src) }

// Task is a registered solution.
type Task struct {
	ID    ID
	Title string
	Solver
}

var (
	mu       sync.Mutex
	registry = map[ID]*Task{}
)

// Register adds a task. It is meant to be called from a package init function
// and panics on a duplicate, since that is a programming error.
func Register(id string, title string, solver Solver) {
	parsed, err := ParseID(id)
	if err != nil {
		panic(err)
	}
	mu.Lock()
	defer mu.Unlock()
	if _, dup := registry[parsed]; dup {
		panic(fmt.Sprintf("task %s registered twice", parsed))
	}
	registry[parsed] = &Task{ID: parsed, Title: title, Solver: solver}
}

// RegisterFunc is Register for a bare function.
func RegisterFunc(id string, title string, fn func(stream.Source) (string, error)) {
	Register(id, title, SolverFunc(fn))
}

// Lookup finds a registered task by its textual id ("1.0").
func Lookup(id string) (*Task, error) {
	parsed, err := ParseID(id)
	if err != nil {
		return nil, err
	}
	mu.Lock()
	defer mu.Unlock()
	t, ok := registry[parsed]
	if !ok {
		return nil, fmt.Errorf("no solution registered for task %s", parsed)
	}
	return t, nil
}

// All returns every registered task in ascending task order.
func All() []*Task {
	mu.Lock()
	defer mu.Unlock()
	out := make([]*Task, 0, len(registry))
	for _, t := range registry {
		out = append(out, t)
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].ID.sortKey() < out[j].ID.sortKey()
	})
	return out
}
