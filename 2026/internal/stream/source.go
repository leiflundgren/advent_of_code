// Package stream provides a small abstraction over "where the puzzle input
// comes from". Go has no classes, so the Go-idiomatic equivalent of a
// "base class" is an interface (Source) plus small concrete implementations
// (fileSource, stringSource) that satisfy it.
package stream

import (
	"io"
	"os"
	"strings"
)

// Source is anything that can hand out a fresh stream of input bytes.
// Open may be called more than once; each call returns an independent reader
// positioned at the start of the data.
type Source interface {
	// Name is a human readable label used in errors and logs.
	Name() string
	// Open returns a fresh reader over the data. The caller must Close it.
	Open() (io.ReadCloser, error)
}

// --- string backed source ---------------------------------------------------

type stringSource struct {
	name string
	data string
}

// FromString builds a Source backed by an in-memory string. Handy for tests
// and for the small sample inputs in the puzzle description.
func FromString(data string) Source {
	return &stringSource{name: "<string>", data: data}
}

// FromNamedString is FromString with an explicit label for error messages.
func FromNamedString(name, data string) Source {
	return &stringSource{name: name, data: data}
}

func (s *stringSource) Name() string { return s.name }

func (s *stringSource) Open() (io.ReadCloser, error) {
	return io.NopCloser(strings.NewReader(s.data)), nil
}

// --- file backed source -----------------------------------------------------

type fileSource struct {
	path string
}

// FromFile builds a Source backed by a file on disk. The file is not touched
// until Open is called.
func FromFile(path string) Source {
	return &fileSource{path: path}
}

func (f *fileSource) Name() string { return f.path }

func (f *fileSource) Open() (io.ReadCloser, error) {
	file, err := os.Open(f.path)
	if err != nil {
		return nil, err
	}
	return file, nil
}
