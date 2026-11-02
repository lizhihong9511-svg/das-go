package fieldpath

import (
	"context"
	"errors"
	"sort"
)

// MaxVisitedNodes bounds traversal work across every rule in one response,
// including non-string/null values, empty containers and repeated paths.
const MaxVisitedNodes = 65536

var (
	ErrShape      = errors.New("field path container shape mismatch")
	ErrVisitLimit = errors.New("field path traversal limit exceeded")
)

// Reference points to an existing string value in a decoded response copy.
// SetString changes neither object keys nor array ordering or length.
type Reference struct {
	object map[string]any
	key    string
	array  []any
	index  int
}

func (r Reference) SetString(value string) {
	if r.object != nil {
		r.object[r.key] = value
	} else if r.array != nil && r.index >= 0 && r.index < len(r.array) {
		r.array[r.index] = value
	}
}

// Walker shares its visit budget across successive Walk calls. It is intended
// for one response and must not be reused concurrently or across requests.
type Walker struct {
	ctx     context.Context
	visited int
}

func NewWalker(ctx context.Context) *Walker {
	if ctx == nil {
		ctx = context.Background()
	}
	return &Walker{ctx: ctx}
}

func (w *Walker) Visited() int { return w.visited }

func (w *Walker) visit() error {
	if err := w.ctx.Err(); err != nil {
		return err
	}
	if w.visited >= MaxVisitedNodes {
		return ErrVisitLimit
	}
	w.visited++
	return nil
}

func (w *Walker) checkWidth(size int) error {
	if err := w.ctx.Err(); err != nil {
		return err
	}
	if size > MaxVisitedNodes-w.visited {
		return ErrVisitLimit
	}
	return nil
}

func (w *Walker) Walk(root any, path Path, fn func(Reference, string) error) error {
	if len(path.segments) == 0 || fn == nil {
		return ErrInvalidPath
	}
	return w.walk(root, path.segments, Reference{}, fn)
}

func (w *Walker) walk(node any, segments []Segment, ref Reference, fn func(Reference, string) error) error {
	if err := w.visit(); err != nil {
		return err
	}
	if node == nil {
		return nil
	}
	if len(segments) == 0 {
		if text, ok := node.(string); ok {
			return fn(ref, text)
		}
		return nil
	}
	object, ok := node.(map[string]any)
	if !ok {
		return ErrShape
	}
	segment := segments[0]
	if segment.Name != "*" {
		value, exists := object[segment.Name]
		if !exists {
			return nil
		}
		return w.walkArrays(value, segment.ArrayDepth, segments[1:], Reference{object: object, key: segment.Name}, fn)
	}
	// Check before allocating/sorting keys: a very wide map must not consume
	// unbounded CPU or memory merely to discover the traversal limit afterward.
	if err := w.checkWidth(len(object)); err != nil {
		return err
	}
	keys := make([]string, 0, len(object))
	for key := range object {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		if err := w.walkArrays(object[key], segment.ArrayDepth, segments[1:], Reference{object: object, key: key}, fn); err != nil {
			return err
		}
	}
	return nil
}

func (w *Walker) walkArrays(node any, depth int, segments []Segment, ref Reference, fn func(Reference, string) error) error {
	if depth == 0 {
		return w.walk(node, segments, ref, fn)
	}
	if err := w.visit(); err != nil {
		return err
	}
	if node == nil {
		return nil
	}
	items, ok := node.([]any)
	if !ok {
		return ErrShape
	}
	if err := w.checkWidth(len(items)); err != nil {
		return err
	}
	for index, item := range items {
		if err := w.walkArrays(item, depth-1, segments, Reference{array: items, index: index}, fn); err != nil {
			return err
		}
	}
	return nil
}
