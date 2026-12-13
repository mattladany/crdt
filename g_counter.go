package crdt

import "maps"

// GCounter is a CRDT counter that can only be incremented.
type GCounter struct {
	name   string
	node   string
	values map[string]int
}

// NewGCounter constructs a GCounter based on the parameters provided.
// The GCounter will be initialized to a value of 0.
// It is assumed the name of this specific GCounter uniquely identifies this
// counter throughout the cluster.
func NewGCounter(name string, node string) *GCounter {
	counter := new(GCounter)
	counter.name = name
	counter.node = node
	counter.values = make(map[string]int)
	counter.values[node] = 0
	return counter
}

// Value returns the current value of this counter.
func (counter *GCounter) Value() int {
	sum := 0
	for _, val := range counter.values {
		sum += val
	}
	return sum
}

// Increment increments this counter by 1.
func (counter *GCounter) Increment() {
	counter.values[counter.node]++
}

// Merge performs an idempotent operation which combines that with counter.
// The maximum value for each value in values is set to each counter.values.
// This is an idempotent operation and is a no-op if counter.name != that.name.
func (counter *GCounter) Merge(that *GCounter) {
	if counter.name != that.name {
		return
	}
	for key, thatValue := range that.values {
		if counterValue, exists := counter.values[key]; exists {
			if counterValue < thatValue {
				counter.values[key] = thatValue
			}
		} else {
			counter.values[key] = thatValue
		}
	}
}

// Clone returns a deep copy of counter that shares no state with it.
//
// The copy keeps counter's name and node ID, so treat it as a snapshot rather than
// a new replica: merge it into other replicas, but don't update it alongside
// counter. Clone is the safe way to hand state to another goroutine: take the
// clone in the goroutine that owns counter, then pass it on.
func (counter *GCounter) Clone() *GCounter {
	clone := *counter
	clone.values = maps.Clone(counter.values)
	return &clone
}
