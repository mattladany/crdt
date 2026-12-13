package crdt

// PNSet is a CRDT set in which each element can be added/removed from the set.
// Each element has a PNCounter that tracks additions and removals per node;
// an element is in the set while its counter is greater than 0.
// Note, it is possible for a no-op add to occur if two nodes remove the same
// element from the set and are then merged again, making the counter equal to
// -1.
// The types of elements (T) must be set on initialization.
type PNSet[T comparable] struct {
	name string
	node string
	set  map[T]*PNCounter
}

// NewPNSet constructs a PNSet with the associated name, for the given node.
// It is assumed the name of this specific PNSet uniquely identifies this
// set throughout the cluster, and that node uniquely identifies this replica.
func NewPNSet[T comparable](name string, node string) *PNSet[T] {
	pnset := new(PNSet[T])
	pnset.name = name
	pnset.node = node
	pnset.set = make(map[T]*PNCounter)
	return pnset
}

// Add adds the specified value to the set (i.e., its counter is incremented
// by 1).
func (pnset *PNSet[T]) Add(value T) {
	if counter, exists := pnset.set[value]; exists {
		counter.Increment()
	} else {
		newCounter := NewPNCounter(pnset.name, pnset.node)
		newCounter.Increment()
		pnset.set[value] = newCounter
	}
}

// Remove removes the specified value from the set (i.e., its counter is
// decremented by 1).
// This is a no-op if this replica has never seen value, either through Add or
// through Merge. Otherwise the counter is decremented even if it is already 0
// or below, which can leave it negative.
func (pnset *PNSet[T]) Remove(value T) {
	if counter, exists := pnset.set[value]; exists {
		counter.Decrement()
	}
}

// Lookup reports whether the T value exists within the set.
func (pnset *PNSet[T]) Lookup(value T) bool {
	if counter, exists := pnset.set[value]; exists {
		return counter.Value() > 0
	}
	return false
}

// Size returns the number of elements that currently exist within the set.
func (pnset *PNSet[T]) Size() int {
	size := 0
	for _, counter := range pnset.set {
		if counter.Value() > 0 {
			size++
		}
	}
	return size
}

// Merge adds all elements in that.set to pnset.set that did not exist
// previously, and merges the counters for each element that exists in both.
// This is an idempotent operation and is a no-op if pnset.name != that.name.
func (pnset *PNSet[T]) Merge(that *PNSet[T]) {
	if pnset.name != that.name {
		return
	}
	for value, thatCounter := range that.set {
		counter, exists := pnset.set[value]
		if !exists {
			counter = NewPNCounter(pnset.name, pnset.node)
			pnset.set[value] = counter
		}
		counter.Merge(thatCounter)
	}
}

// Clone returns a deep copy of pnset that shares no state with it.
//
// The copy keeps pnset's name and node ID, so treat it as a snapshot rather than
// a new replica: merge it into other replicas, but don't update it alongside
// pnset. Clone is the safe way to hand state to another goroutine: take the
// clone in the goroutine that owns pnset, then pass it on.
func (pnset *PNSet[T]) Clone() *PNSet[T] {
	clone := *pnset
	if pnset.set != nil {
		clone.set = make(map[T]*PNCounter, len(pnset.set))
		for value, counter := range pnset.set {
			clone.set[value] = counter.Clone()
		}
	}
	return &clone
}
