// Package testutil provides helpers shared by exercise and solution tests.
package testutil

import (
	"fmt"
	"reflect"
	"slices"
	"sort"
)

// EqualOrdered reports whether a and b contain the same values in the same order.
func EqualOrdered[T comparable](a, b []T) bool {
	return slices.Equal(a, b)
}

// EqualOrderedDeep reports whether a and b contain the same values in the same
// order, comparing nested values (for example pointers) by the values they point
// to. Empty and nil slices are treated as equal.
func EqualOrderedDeep[T any](a, b []T) bool {
	if len(a) == 0 && len(b) == 0 {
		return true
	}
	return reflect.DeepEqual(a, b)
}

// EqualUnordered reports whether a and b contain the same multiset of values.
func EqualUnordered[T any](a, b []T) bool {
	if len(a) != len(b) {
		return false
	}
	ka := make([]string, len(a))
	for i, v := range a {
		ka[i] = fmt.Sprintf("%#v", v)
	}
	kb := make([]string, len(b))
	for i, v := range b {
		kb[i] = fmt.Sprintf("%#v", v)
	}
	sort.Strings(ka)
	sort.Strings(kb)
	return slices.Equal(ka, kb)
}

// Clone returns a copy of s. A nil input stays nil.
func Clone[T any](s []T) []T {
	return slices.Clone(s)
}
