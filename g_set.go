package crdt

import (
	"maps"
	"slices"
)

// GSet is a CRDT set in which elements can only be added to it.
// The types of elements (T) must be set on initialization.
type GSet[T comparable] struct {
	name string
	set  map[T]bool
}

// NewGSet constructs a GSet with the associated name.
// It is assumed the name of this specific GSet uniquely identifies this
// set throughout the cluster.
func NewGSet[T comparable](name string) *GSet[T] {
	gset := new(GSet[T])
	gset.name = name
	gset.set = make(map[T]bool)
	return gset
}

// Add adds the specified value to the set.
// Is a no-op if the value has ever previously been added to the set.
func (gset *GSet[T]) Add(value T) {
	gset.set[value] = true
}

// Lookup reports whether the T value exists within the set.
func (gset *GSet[T]) Lookup(value T) (exists bool) {
	_, exists = gset.set[value]
	return
}

// Size returns the number of elements that currently exist within the set.
func (gset *GSet[T]) Size() int {
	return len(gset.set)
}

// getSet returns a slice of all the elements that currently exist within the set.
func (gset *GSet[T]) getSet() []T {
	return slices.Collect(maps.Keys(gset.set))
}

// Merge adds all elements in that.set to gset.set.
// This is an idempotent operation and is a no-op if gset.name != that.name.
func (gset *GSet[T]) Merge(that *GSet[T]) {
	if gset.name == that.name {
		for key := range that.set {
			gset.set[key] = true
		}
	}
}

// Clone returns a deep copy of gset that shares no state with it, with the
// same name. Clone is the safe way to hand state to another goroutine: take
// the clone in the goroutine that owns gset, then pass it on.
func (gset *GSet[T]) Clone() *GSet[T] {
	clone := *gset
	clone.set = maps.Clone(gset.set)
	return &clone
}
