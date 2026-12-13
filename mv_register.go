package crdt

// MVRegister is a CRDT register that holds the most recently assigned value
// from each node in the cluster, using a LWWRegister per node.
// Note, this is not the version-vector based multi-value register described
// in the paper: concurrent writes are kept per node, not per causal history.
type MVRegister[T any] struct {
	name      string
	node      string
	registers map[string]*LWWRegister[T]
}

// NewMVRegister constructs a MVRegister with a value for this node set to initialValue.
// It is assumed the name of this specific MVRegister uniquely identifies this
// register throughout the cluster.
func NewMVRegister[T any](name string, node string, initialValue T) *MVRegister[T] {
	mvRegister := new(MVRegister[T])
	mvRegister.name = name
	mvRegister.node = node
	mvRegister.registers = make(map[string]*LWWRegister[T])

	mvRegister.registers[node] = NewLWWRegister(name, initialValue)

	return mvRegister
}

// Assign sets the value in the parameter to the value of the register for
// this node.
func (reg *MVRegister[T]) Assign(value T) {
	reg.registers[reg.node] = NewLWWRegister(reg.name, value)
}

// Value returns a map of node -> value for each node this replica has
// received a value from, including itself.
func (reg *MVRegister[T]) Value() map[string]T {
	values := make(map[string]T)
	for node, register := range reg.registers {
		values[node] = register.value
	}
	return values
}

// Merge sets the value of each node's register using a last-writer-wins
// implementation.
// This is an idempotent operation and is a no-op if reg.name != that.name.
func (reg *MVRegister[T]) Merge(that *MVRegister[T]) {
	if reg.name != that.name {
		return
	}
	for node, subReg := range that.registers {
		if existing, exists := reg.registers[node]; !exists || existing.timestamp < subReg.timestamp {
			copied := *subReg
			reg.registers[node] = &copied
		}
	}
}

// Clone returns a deep copy of reg that shares no state with it.
//
// The copy keeps reg's name and node ID, so treat it as a snapshot rather than
// a new replica: merge it into other replicas, but don't update it alongside
// reg. Clone is the safe way to hand state to another goroutine: take the
// clone in the goroutine that owns reg, then pass it on.
//
// Stored values are copied as is, not deeply.
func (reg *MVRegister[T]) Clone() *MVRegister[T] {
	clone := *reg
	if reg.registers != nil {
		clone.registers = make(map[string]*LWWRegister[T], len(reg.registers))
		for node, register := range reg.registers {
			clone.registers[node] = register.Clone()
		}
	}
	return &clone
}
