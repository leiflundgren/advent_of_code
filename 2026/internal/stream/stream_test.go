package stream_test

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"aoc2026/internal/stream"
)

const sample = "alpha\nbeta\n\ngamma\n"

// writeTemp drops content into a throwaway file and returns its path.
func writeTemp(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "input.txt")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write temp: %v", err)
	}
	return path
}

// sources returns the same data behind each backend, so every test below runs
// against both.
func sources(t *testing.T, content string) map[string]stream.Source {
	t.Helper()
	return map[string]stream.Source{
		"string": stream.FromString(content),
		"file":   stream.FromFile(writeTemp(t, content)),
	}
}

func TestLines(t *testing.T) {
	want := []string{"alpha", "beta", "", "gamma"}
	for name, src := range sources(t, sample) {
		t.Run(name, func(t *testing.T) {
			got, err := stream.Lines(src)
			if err != nil {
				t.Fatalf("Lines: %v", err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("Lines = %q, want %q", got, want)
			}
		})
	}
}

func TestLinesStripsCarriageReturn(t *testing.T) {
	got, err := stream.Lines(stream.FromString("a\r\nb\r\n"))
	if err != nil {
		t.Fatalf("Lines: %v", err)
	}
	if want := []string{"a", "b"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Lines = %q, want %q", got, want)
	}
}

func TestText(t *testing.T) {
	for name, src := range sources(t, sample) {
		t.Run(name, func(t *testing.T) {
			got, err := stream.Text(src)
			if err != nil {
				t.Fatalf("Text: %v", err)
			}
			if got != sample {
				t.Errorf("Text = %q, want %q", got, sample)
			}
		})
	}
}

func TestBlocks(t *testing.T) {
	want := [][]string{{"alpha", "beta"}, {"gamma"}}
	for name, src := range sources(t, sample) {
		t.Run(name, func(t *testing.T) {
			got, err := stream.Blocks(src)
			if err != nil {
				t.Fatalf("Blocks: %v", err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("Blocks = %q, want %q", got, want)
			}
		})
	}
}

func TestSourceIsReReadable(t *testing.T) {
	for name, src := range sources(t, sample) {
		t.Run(name, func(t *testing.T) {
			first, err := stream.Lines(src)
			if err != nil {
				t.Fatalf("first Lines: %v", err)
			}
			second, err := stream.Lines(src)
			if err != nil {
				t.Fatalf("second Lines: %v", err)
			}
			if !reflect.DeepEqual(first, second) {
				t.Errorf("second read = %q, want %q", second, first)
			}
		})
	}
}

func TestMissingFileErrors(t *testing.T) {
	src := stream.FromFile(filepath.Join(t.TempDir(), "nope.txt"))
	if _, err := stream.Lines(src); err == nil {
		t.Fatal("expected an error for a missing file, got nil")
	}
}

func TestReaderIteration(t *testing.T) {
	r, err := stream.Open(stream.FromString("one\ntwo\n"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer r.Close()

	var got []string
	for r.Next() {
		got = append(got, r.Line())
	}
	if err := r.Err(); err != nil {
		t.Fatalf("Err: %v", err)
	}
	if want := []string{"one", "two"}; !reflect.DeepEqual(got, want) {
		t.Errorf("iteration = %q, want %q", got, want)
	}
}
