// Package source provides source locations and deterministic file storage.
package source

import (
	"fmt"
	"sort"
)

// Span is a half-open source range in UTF-16 offsets (matching TypeScript).
type Span struct {
	File   string `json:"file"`
	Line   int    `json:"line"`
	Column int    `json:"column"`
	Offset int    `json:"offset"`
	Length int    `json:"length"`
}

func (s Span) String() string {
	if s.File == "" {
		return fmt.Sprintf("%d:%d", s.Line, s.Column)
	}
	return fmt.Sprintf("%s:%d:%d", s.File, s.Line, s.Column)
}

// File is an in-memory source file.
type File struct {
	Path string
	Text string
}

// Set stores source files with deterministic ordering.
type Set struct {
	files map[string]*File
	order []string
}

func NewSet() *Set {
	return &Set{files: make(map[string]*File)}
}

func (s *Set) Add(path, text string) *File {
	if s.files == nil {
		s.files = make(map[string]*File)
	}
	f, ok := s.files[path]
	if !ok {
		f = &File{Path: path}
		s.files[path] = f
		s.order = append(s.order, path)
		sort.Strings(s.order)
	}
	f.Text = text
	return f
}

func (s *Set) Get(path string) (*File, bool) {
	f, ok := s.files[path]
	return f, ok
}

func (s *Set) Paths() []string {
	out := make([]string, len(s.order))
	copy(out, s.order)
	return out
}

func (s *Set) LineColumn(path string, offset int) (int, int) {
	f, ok := s.files[path]
	if !ok || offset < 0 {
		return 1, 1
	}
	line, col := 1, 1
	for _, r := range f.Text {
		if offset <= 0 {
			return line, col
		}
		if r == '\n' {
			line++
			col = 1
		} else {
			col++
		}
		offset--
	}
	return line, col
}

// Input is a source file read from disk.
type Input struct {
	Path string `json:"path"`
	Text string `json:"text"`
}
