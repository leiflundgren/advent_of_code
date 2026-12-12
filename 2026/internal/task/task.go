// Package task defines what a puzzle solution looks like and keeps a registry
// of every solution the binary knows about.
//
// One task is one Advent of Code day. A day has two parts that share the same
// input, so a solution answers both at once and returns them as an Answer.
package task

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"sync"

	"aoc2026/internal/stream"
)

// ID is a task number: the Advent of Code day, 1 and up.
type ID int

// ParseID turns a task id into an ID. It accepts the plain day ("1", "07"),
// the package/folder form ("task1", "day1"), a path to the task's folder
// ("tasks/task1", "D:\\repos\\aoc\\2026\\tasks\\task1"), and the older
// half-task forms ("1.0", "1.5", "task1_0"), which both name the same day now.
//
// Taking a whole path is what lets the editor configs pass ${fileDirname} and
// get the task of whichever file is open.
func ParseID(s string) (ID, error) {
	raw := strings.TrimSpace(s)

	// Keep only the last path segment, so a full folder path works.
	raw = strings.TrimRight(raw, "/\\")
	if i := strings.LastIndexAny(raw, "/\\"); i >= 0 {
		raw = raw[i+1:]
	}

	norm := strings.TrimPrefix(raw, "task")
	norm = strings.TrimPrefix(norm, "day")

	// Old half-task forms: 1.0, 1.5, 1_0, 1_5 all mean day 1.
	norm = strings.ReplaceAll(norm, "_", ".")
	if day, frac, ok := strings.Cut(norm, "."); ok {
		if frac != "0" && frac != "5" {
			return 0, fmt.Errorf("task %q: fraction must be 0 or 5, got %q", s, frac)
		}
		norm = day
	}

	d, err := strconv.Atoi(norm)
	if err != nil || d < 1 {
		return 0, fmt.Errorf("task %q: expected a day number, e.g. 1 or task1", s)
	}
	return ID(d), nil
}

func (id ID) String() string { return strconv.Itoa(int(id)) }

// Dir is the conventional source folder for this task, relative to the
// module root: tasks/task1, tasks/task2, ...
func (id ID) Dir() string { return fmt.Sprintf("tasks/task%d", int(id)) }

// Answer holds a day's two results: First is part one, Second is part two.
type Answer struct {
	First  string
	Second string
}

// String renders the pair the way the CLI prints it.
func (a Answer) String() string {
	return fmt.Sprintf("part 1: %s\npart 2: %s", blank(a.First), blank(a.Second))
}

func blank(s string) string {
	if s == "" {
		return "-"
	}
	return s
}

// Solver is the one thing every task implements: read a Source, return both
// answers.
type Solver interface {
	Solve(src stream.Source) (Answer, error)
}

// SolverFunc lets a plain function satisfy Solver.
type SolverFunc func(src stream.Source) (Answer, error)

func (f SolverFunc) Solve(src stream.Source) (Answer, error) { return f(src) }

// Result is what a part function may return. A puzzle answer is always
// pasted into a web page in the end, so whole numbers and text are the whole
// of it. Floats are left out on purpose: they would make the number of
// decimals in the printed answer an accident of fmt's defaults.
type Result interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~string
}

// PartFunc solves one half of a day, with the answer already rendered. Task
// packages rarely name this type: they write a function returning an int or a
// string and let RegisterParts adapt it.
type PartFunc func(src stream.Source) (string, error)

// Part adapts a part function returning any Result to a PartFunc. Use it when
// you need a PartFunc value directly; RegisterParts calls it for you.
func Part[T Result](fn func(src stream.Source) (T, error)) PartFunc {
	return func(src stream.Source) (string, error) {
		v, err := fn(src)
		if err != nil {
			return "", err
		}
		return fmt.Sprint(v), nil
	}
}

// Parts builds a Solver from the two part functions. If part one fails the
// whole thing fails; if only part two fails, the Answer still carries part
// one's result alongside the error, so a half-finished day is still useful.
func Parts(first, second PartFunc) Solver {
	return SolverFunc(func(src stream.Source) (Answer, error) {
		one, err := first(src)
		if err != nil {
			return Answer{}, fmt.Errorf("part 1: %w", err)
		}
		two, err := second(src)
		if err != nil {
			return Answer{First: one}, fmt.Errorf("part 2: %w", err)
		}
		return Answer{First: one, Second: two}, nil
	})
}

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

// RegisterFunc is Register for a bare function answering both parts.
func RegisterFunc(id string, title string, fn func(stream.Source) (Answer, error)) {
	Register(id, title, SolverFunc(fn))
}

// RegisterParts is Register for a day written as two part functions. This is
// what the task packages use.
//
// The two parts are typed independently, so part one may answer with an int
// while part two answers with a string. Type inference picks A and B up from
// the functions themselves, so call sites name no type:
//
//	func SolveFirst(src stream.Source) (int, error)    { ... }
//	func SolveSecond(src stream.Source) (string, error) { ... }
//
//	task.RegisterParts("1", "Short title", SolveFirst, SolveSecond)
func RegisterParts[A, B Result](
	id string, title string,
	first func(src stream.Source) (A, error),
	second func(src stream.Source) (B, error),
) {
	Register(id, title, Parts(Part(first), Part(second)))
}

// Lookup finds a registered task by its textual id ("1").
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

// All returns every registered task in ascending day order.
func All() []*Task {
	mu.Lock()
	defer mu.Unlock()
	out := make([]*Task, 0, len(registry))
	for _, t := range registry {
		out = append(out, t)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}
