package stream

import (
	"bufio"
	"fmt"
	"io"
	"strings"
)

// maxLine is the largest single line we accept (1 MiB). AoC inputs sometimes
// contain one very long line, which the default bufio.Scanner buffer rejects.
const maxLine = 1 << 20

// Reader is the "stream" built on top of a Source. It is deliberately thin:
// open once, iterate lines, close.
type Reader struct {
	source  Source
	closer  io.Closer
	scanner *bufio.Scanner
}

// Open creates a Reader over src. Close must be called when done.
func Open(src Source) (*Reader, error) {
	rc, err := src.Open()
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", src.Name(), err)
	}
	sc := bufio.NewScanner(rc)
	sc.Buffer(make([]byte, 0, 64*1024), maxLine)
	return &Reader{source: src, closer: rc, scanner: sc}, nil
}

// Name returns the label of the underlying source.
func (r *Reader) Name() string { return r.source.Name() }

// Next advances to the next line, returning false at EOF or on error.
func (r *Reader) Next() bool { return r.scanner.Scan() }

// Line returns the current line, without its trailing newline or carriage
// return. Only valid after a Next that returned true.
func (r *Reader) Line() string {
	return strings.TrimRight(r.scanner.Text(), "\r")
}

// Err returns the first error hit while scanning, if any.
func (r *Reader) Err() error {
	if err := r.scanner.Err(); err != nil {
		return fmt.Errorf("read %s: %w", r.source.Name(), err)
	}
	return nil
}

// Close releases the underlying reader.
func (r *Reader) Close() error { return r.closer.Close() }

// --- convenience helpers ----------------------------------------------------

// Lines reads the whole source into a slice of lines. A trailing empty line
// (from a final newline) is dropped.
func Lines(src Source) ([]string, error) {
	r, err := Open(src)
	if err != nil {
		return nil, err
	}
	defer r.Close()

	var out []string
	for r.Next() {
		out = append(out, r.Line())
	}
	if err := r.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

// ForEachLine calls fn for every line. If fn returns an error, iteration stops
// and that error is returned.
func ForEachLine(src Source, fn func(line string) error) error {
	r, err := Open(src)
	if err != nil {
		return err
	}
	defer r.Close()

	for r.Next() {
		if err := fn(r.Line()); err != nil {
			return err
		}
	}
	return r.Err()
}

// Text reads the entire source as a single string.
func Text(src Source) (string, error) {
	rc, err := src.Open()
	if err != nil {
		return "", fmt.Errorf("open %s: %w", src.Name(), err)
	}
	defer rc.Close()

	data, err := io.ReadAll(rc)
	if err != nil {
		return "", fmt.Errorf("read %s: %w", src.Name(), err)
	}
	return strings.ReplaceAll(string(data), "\r\n", "\n"), nil
}

// Blocks splits the source on blank lines, each block as its own line slice.
// Many AoC inputs are two or more blank-line separated sections.
func Blocks(src Source) ([][]string, error) {
	lines, err := Lines(src)
	if err != nil {
		return nil, err
	}
	var blocks [][]string
	var cur []string
	for _, line := range lines {
		if strings.TrimSpace(line) == "" {
			if len(cur) > 0 {
				blocks = append(blocks, cur)
				cur = nil
			}
			continue
		}
		cur = append(cur, line)
	}
	if len(cur) > 0 {
		blocks = append(blocks, cur)
	}
	return blocks, nil
}
