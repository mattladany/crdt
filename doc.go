// Package crdt implements state-based Conflict-free Replicated Data Types
// (CRDTs), also known as Convergent Replicated Data Types (CvRDTs).
//
// The types follow the designs in Shapiro, Preguiça, Baquero and Zawirski,
// "A comprehensive study of Convergent and Commutative Replicated Data Types"
// (INRIA RR-7506, 2011): https://inria.hal.science/inria-00555588/document
//
// Each replica of a data type is updated locally, without coordination. Two
// replicas converge by calling Merge, which is designed to be idempotent,
// commutative and associative, so replicas may exchange state in any order and any number of
// times.
//
// The package provides:
//
//   - Counters: [GCounter], [PNCounter]
//   - Sets: [GSet], [TwoPhaseSet], [LWWESet], [PNSet], [ORSet]
//   - Registers: [LWWRegister], [MVRegister]
//   - Graphs: [TwoPhaseGraph]
//
// # Names and nodes
//
// Every constructor takes a name, which identifies one logical object across
// the cluster: Merge does nothing when the two names differ. Types that keep
// per-replica state also take a node ID, which must be unique to each
// replica.
//
// # Goroutines
//
// Values have no internal locking. Concurrent reads are safe, but a value must
// not be modified while another goroutine reads, modifies or merges it. Either
// guard a shared value with a mutex, or give each goroutine its own replica
// and share state by sending a copy made with Clone, as in the goroutines
// example.
//
// # Limitations
//
// The package does not serialize state for sending between processes. The
// last-writer-wins types order writes by time.Now().UnixNano() and assume
// clocks agree across replicas. See the caveats guide at
// https://github.com/mattladany/crdt/blob/main/docs/caveats.md for details.
package crdt
