package task_test

import (
	"testing"

	"aoc2026/internal/stream"
	"aoc2026/internal/task"
	_ "aoc2026/tasks" // registers every task
)

func TestParseID(t *testing.T) {
	ok := map[string]string{
		"1.0": "1.0", "1.5": "1.5", "07.0": "7.0", " 2.5 ": "2.5",
		// folder / package form, as passed by the VS Code launch configs
		"task1_0": "1.0", "task7_5": "7.5", "3_5": "3.5",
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

	for _, in := range []string{"", "1", "1.2", "x.0", "0.0", "1.0.0", "task", "tasks"} {
		if _, err := task.ParseID(in); err == nil {
			t.Errorf("ParseID(%q): expected an error, got nil", in)
		}
	}
}

func TestIDDir(t *testing.T) {
	cases := map[string]string{"1.0": "tasks/task1_0", "7.5": "tasks/task7_5"}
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

func TestAllFourteenTasksRegistered(t *testing.T) {
	all := task.All()
	if len(all) != 14 {
		t.Fatalf("got %d registered tasks, want 14", len(all))
	}
	want := []string{"1.0", "1.5", "2.0", "2.5", "3.0", "3.5", "4.0",
		"4.5", "5.0", "5.5", "6.0", "6.5", "7.0", "7.5"}
	for i, t2 := range all {
		if t2.ID.String() != want[i] {
			t.Errorf("task %d = %s, want %s", i, t2.ID, want[i])
		}
	}
}

func TestLookupUnknown(t *testing.T) {
	if _, err := task.Lookup("99.0"); err == nil {
		t.Fatal("expected an error for an unregistered task")
	}
}

func TestLookupAndSolve(t *testing.T) {
	t1, err := task.Lookup("1.0")
	if err != nil {
		t.Fatalf("Lookup: %v", err)
	}
	got, err := t1.Solve(stream.FromString("1 2 3\n4\n"))
	if err != nil {
		t.Fatalf("Solve: %v", err)
	}
	if want := "10"; got != want {
		t.Errorf("Solve = %q, want %q", got, want)
	}
}
