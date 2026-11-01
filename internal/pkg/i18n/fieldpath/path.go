// Package fieldpath defines the JSON path contract shared by catalog generation
// and response translation. It deliberately does not depend on the runtime.
package fieldpath

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
)

const MaxSegments = 16
const MaxBytes = 255
const MaxDepth = 32

var namePattern = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

var ErrInvalidPath = errors.New("invalid field path")

// Segment selects a named object field or every object value (Name == "*").
// ArrayDepth then enumerates that many explicitly declared array layers.
type Segment struct {
	Name       string
	ArrayDepth int
}

// Path is immutable after Parse; callers receive a copy from Segments.
type Path struct {
	text     string
	segments []Segment
}

func (p Path) String() string { return p.text }
func (p Path) Segments() []Segment {
	return append([]Segment(nil), p.segments...)
}

func Validate(path string) error {
	_, err := Parse(path)
	return err
}

// Parse accepts only explicit data-rooted field, object-value and array steps.
// It does not accept recursive descent, numeric indexes, expressions or escaping.
func Parse(path string) (Path, error) {
	if len(path) == 0 || len(path) > MaxBytes {
		return Path{}, fmt.Errorf("%w: at most %d bytes required", ErrInvalidPath, MaxBytes)
	}
	parts := strings.Split(path, ".")
	if len(parts) > MaxSegments {
		return Path{}, fmt.Errorf("%w: at most %d segments allowed", ErrInvalidPath, MaxSegments)
	}
	parsed := Path{text: path, segments: make([]Segment, 0, len(parts))}
	depth := 0
	for index, part := range parts {
		name, suffix, array := strings.Cut(part, "[")
		if !namePattern.MatchString(name) && name != "*" {
			return Path{}, fmt.Errorf("%w: unsupported segment", ErrInvalidPath)
		}
		if index == 0 && name != "data" {
			return Path{}, fmt.Errorf("%w: must start at data", ErrInvalidPath)
		}
		segment := Segment{Name: name}
		if array {
			suffix = "[" + suffix
			for strings.HasPrefix(suffix, "[*]") {
				segment.ArrayDepth++
				suffix = strings.TrimPrefix(suffix, "[*]")
			}
			if suffix != "" {
				return Path{}, fmt.Errorf("%w: only [*] array steps are supported", ErrInvalidPath)
			}
		}
		depth += 1 + segment.ArrayDepth
		parsed.segments = append(parsed.segments, segment)
	}
	if depth > MaxDepth {
		return Path{}, fmt.Errorf("%w: at most %d traversal levels allowed", ErrInvalidPath, MaxDepth)
	}
	return parsed, nil
}

// Overlap reports whether two paths can select the same string leaf in a JSON
// response. An ancestor leaf does not overlap a descendant: a string cannot at
// the same time be the object or array needed to reach that descendant.
func Overlap(left, right Path) bool {
	if len(left.segments) == 0 || len(left.segments) != len(right.segments) {
		return false
	}
	for index, a := range left.segments {
		b := right.segments[index]
		if a.ArrayDepth != b.ArrayDepth || (a.Name != b.Name && a.Name != "*" && b.Name != "*") {
			return false
		}
	}
	return true
}
