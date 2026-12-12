package task_test

import (
	"testing"

	"aoc2026/internal/stream"
	"aoc2026/internal/task"
	_ "aoc2026/tasks" // registers every task
)

func TestParseID(t *testing.T) {
	ok := map[string]string{
		"1": "1", "07": "7", " 2 ": "2",
		// folder / package form, as passed by the VS Code launch configs
		"task1": "1", "task7": "7", "day3": "3", "tasks/task5": "5",
		// a whole folder path, as ${fileDirname} passes it
		"tasks\\task5":                       "5",
		"D:\\repos\\aoc\\2026\\tasks\\task4": "4",
		"/home/leif/aoc/2026/tasks/task6":    "6",
		"tasks/task2/":                       "2",
		// the older half-task forms both name the day
		"1.0": "1", "1.5": "1", "task7_5": "7", "3_5": "3",
	}
	for in, want := range ok {
		id, err := task.ParseID(in)
		if err != nil {
			t.Errorf("ParseID(%q): %v", in, err)
			continue
		}
		if id.String() != want {
			t.Errorf("ParseID(%q) = %s, want %s", in, id, want)
		}
	}

	for _, in := range []string{"", "1.2", "x", "0", "1.0.0", "task", "tasks"} {
		if _, err := task.ParseID(in); err == nil {
			t.Errorf("ParseID(%q): expected an error, got nil", in)
		}
	}
}

func TestIDDir(t *testing.T) {
	cases := map[string]string{"1": "tasks/task1", "7": "tasks/task7"}
	for in, want := range cases {
		id, err := task.ParseID(in)
		if err != nil {
			t.Fatalf("ParseID(%q): %v", in, err)
		}
		if got := id.Dir(); got != want {
			t.Errorf("ID(%s).Dir() = %q, want %q", in, got, want)
		}
	}
}

func TestAllSevenTasksRegistered(t *testing.T) {
	all := task.All()
	if len(all) != 7 {
		t.Fatalf("got %d registered tasks, want 7", len(all))
	}
	want := []string{"1", "2", "3", "4", "5", "6", "7"}
	for i, t2 := range all {
		if t2.ID.String() != want[i] {
			t.Errorf("task %d = %s, want %s", i, t2.ID, want[i])
		}
	}
}

func TestLookupUnknown(t *testing.T) {
	if _, err := task.Lookup("99"); err == nil {
		t.Fatal("expected an error for an unregistered task")
	}
}

func TestLookupAndSolve(t *testing.T) {
	t1, err := task.Lookup("1")
	if err != nil {
		t.Fatalf("Lookup: %v", err)
	}
	got, err := t1.Solve(stream.FromString("3\n3\n4\n4\n5\n"))
	if err != nil {
		t.Fatalf("Solve: %v", err)
	}
	// Only three distinct values, so both parts pick all of them: 3*4*5 = 60.
	// The 3/4 tie makes the order unstable, but the product is not.
	if want := "60"; got.First != want {
		t.Errorf("Solve first = %q, want %q", got.First, want)
	}
	if want := "60"; got.Second != want {
		t.Errorf("Solve second = %q, want %q", got.Second, want)
	}
}

func TestPartsReportsPartialAnswer(t *testing.T) {
	solver := task.Parts(
		func(stream.Source) (string, error) { return "one", nil },
		func(stream.Source) (string, error) { return "", errNotYet },
	)
	got, err := solver.Solve(stream.FromString(""))
	if err == nil {
		t.Fatal("expected part 2's error")
	}
	if got.First != "one" {
		t.Errorf("partial answer = %q, want %q", got.First, "one")
	}
}

var errNotYet = errTest("not yet")

type errTest string

func (e errTest) Error() string { return string(e) }

// A day may answer with an int, a string, or one of each.
func TestPartsAcceptMixedTypes(t *testing.T) {
	num := func(stream.Source) (int, error) { return 42, nil }
	str := func(stream.Source) (string, error) { return "hello", nil }

	got, err := task.Parts(task.Part(num), task.Part(str)).Solve(stream.FromString(""))
	if err != nil {
		t.Fatalf("Solve: %v", err)
	}
	if got.First != "42" || got.Second != "hello" {
		t.Errorf("Solve = %+v, want {42 hello}", got)
	}
}

// Part renders each Result kind the way the puzzle page expects to be pasted
// into: plain decimal, no quotes, no Go syntax.
func TestPartRendering(t *testing.T) {
	type myInt int // a named type, to exercise the ~int in the constraint

	cases := []struct {
		name string
		part task.PartFunc
		want string
	}{
		{"int", task.Part(func(stream.Source) (int, error) { return 186276, nil }), "186276"},
		{"negative", task.Part(func(stream.Source) (int, error) { return -7, nil }), "-7"},
		{"zero", task.Part(func(stream.Source) (int, error) { return 0, nil }), "0"},
		{"int64 big", task.Part(func(stream.Source) (int64, error) { return 1 << 40, nil }), "1099511627776"},
		{"uint", task.Part(func(stream.Source) (uint, error) { return 9, nil }), "9"},
		{"named int", task.Part(func(stream.Source) (myInt, error) { return 5, nil }), "5"},
		{"string", task.Part(func(stream.Source) (string, error) { return "PZBGAC", nil }), "PZBGAC"},
		{"empty string", task.Part(func(stream.Source) (string, error) { return "", nil }), ""},
	}

	for _, c := range cases {
		got, err := c.part(stream.FromString(""))
		if err != nil {
			t.Errorf("%s: %v", c.name, err)
			continue
		}
		if got != c.want {
			t.Errorf("%s: rendered %q, want %q", c.name, got, c.want)
		}
	}
}

// A failing part reports the error and renders nothing, rather than the
// zero value dressed up as an answer.
func TestPartDiscardsValueOnError(t *testing.T) {
	boom := task.Part(func(stream.Source) (int, error) { return 99, errNotYet })
	got, err := boom(stream.FromString(""))
	if err == nil {
		t.Fatal("expected the error through")
	}
	if got != "" {
		t.Errorf("rendered %q on error, want %q", got, "")
	}
}
