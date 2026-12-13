package crdt_test

import (
	"fmt"
	"sync"

	"github.com/mattladany/crdt"
)

// Two replicas of the same counter are updated independently and then
// exchange state. After merging in both directions they agree.
func Example() {
	// Every replica of one logical counter shares a name; each replica has
	// its own node ID.
	a := crdt.NewGCounter("page-views", "node-a")
	b := crdt.NewGCounter("page-views", "node-b")

	a.Increment()
	a.Increment()
	b.Increment()

	a.Merge(b)
	b.Merge(a)

	fmt.Println(a.Value(), b.Value())
	// Output: 3 3
}

// Each goroutine owns its replica and updates it without locks. To share its
// state, it sends a Clone over a channel; the receiver merges each snapshot
// while the sender carries on updating its own replica.
func Example_goroutines() {
	snapshots := make(chan *crdt.GCounter)

	var workers sync.WaitGroup
	for i := range 3 {
		workers.Go(func() {
			replica := crdt.NewGCounter("jobs", fmt.Sprintf("worker-%d", i))
			for range 10 {
				replica.Increment()
				snapshots <- replica.Clone()
			}
		})
	}
	go func() {
		workers.Wait()
		close(snapshots)
	}()

	total := crdt.NewGCounter("jobs", "collector")
	for snapshot := range snapshots {
		total.Merge(snapshot)
	}

	fmt.Println(total.Value())
	// Output: 30
}

func ExampleGCounter() {
	a := crdt.NewGCounter("requests", "node-a")
	b := crdt.NewGCounter("requests", "node-b")

	a.Increment()
	b.Increment()
	b.Increment()

	// Merging is idempotent: merging the same state twice changes nothing.
	a.Merge(b)
	a.Merge(b)

	fmt.Println(a.Value())
	// Output: 3
}

func ExamplePNCounter() {
	a := crdt.NewPNCounter("stock", "node-a")
	b := crdt.NewPNCounter("stock", "node-b")

	a.Increment()
	a.Increment()
	a.Increment()
	b.Decrement()

	a.Merge(b)
	b.Merge(a)

	fmt.Println(a.Value(), b.Value())
	// Output: 2 2
}

func ExampleGSet() {
	a := crdt.NewGSet[string]("tags")
	b := crdt.NewGSet[string]("tags")

	a.Add("go")
	b.Add("crdt")
	b.Add("go")

	a.Merge(b)

	fmt.Println(a.Size(), a.Lookup("crdt"))
	// Output: 2 true
}

func ExampleTwoPhaseSet() {
	set := crdt.NewTwoPhaseSet[string]("sessions")

	set.Add("s1")
	set.Remove("s1")

	// Once removed, an element can never be added back.
	set.Add("s1")

	fmt.Println(set.Lookup("s1"))
	// Output: false
}

func ExampleTwoPhaseSet_RemoveIf() {
	set := crdt.NewTwoPhaseSet[int]("numbers")
	for i := 1; i <= 6; i++ {
		set.Add(i)
	}

	set.RemoveIf(func(n int) bool { return n%2 == 0 })

	fmt.Println(set.Size(), set.Lookup(3), set.Lookup(4))
	// Output: 3 true false
}

func ExampleLWWESet() {
	a := crdt.NewLWWESet[string]("cart")
	b := crdt.NewLWWESet[string]("cart")

	a.Add("apple")
	b.Merge(a)

	// The remove on b happens after the add on a, so it wins once the
	// replicas exchange state.
	b.Remove("apple")
	a.Merge(b)

	fmt.Println(a.Lookup("apple"), b.Lookup("apple"))
	// Output: false false
}

func ExamplePNSet() {
	a := crdt.NewPNSet[string]("online", "node-a")
	b := crdt.NewPNSet[string]("online", "node-b")

	a.Add("alice")
	b.Merge(a)

	b.Remove("alice")
	a.Merge(b)
	fmt.Println(a.Lookup("alice"))

	// Unlike a TwoPhaseSet, a removed element can be added again.
	a.Add("alice")
	fmt.Println(a.Lookup("alice"))
	// Output:
	// false
	// true
}

func ExampleORSet() {
	a := crdt.NewORSet[string]("todo")
	b := crdt.NewORSet[string]("todo")

	a.Add("write docs")
	b.Merge(a)

	// Concurrently, a removes the element while b adds it again.
	a.Remove("write docs")
	b.Add("write docs")

	a.Merge(b)
	b.Merge(a)

	// b's add was not observed by a's remove, so the element survives.
	fmt.Println(a.Lookup("write docs"), b.Lookup("write docs"))
	// Output: true true
}

func ExampleLWWRegister() {
	older := crdt.NewLWWRegister("theme", "light")
	newer := crdt.NewLWWRegister("theme", "light")
	newer.Assign("dark")

	// Merging in an older write does not overwrite a newer one.
	newer.Merge(older)

	fmt.Println(newer.Value())
	// Output: dark
}

func ExampleMVRegister() {
	a := crdt.NewMVRegister("status", "node-a", "idle")
	b := crdt.NewMVRegister("status", "node-b", "idle")

	a.Assign("busy")

	a.Merge(b)
	b.Merge(a)

	// Value reports the latest value written by each node.
	fmt.Println(a.Value())
	fmt.Println(b.Value())
	// Output:
	// map[node-a:busy node-b:idle]
	// map[node-a:busy node-b:idle]
}

func ExampleTwoPhaseGraph() {
	a := crdt.NewTwoPhaseGraph[string]("deps")
	a.AddVertex("app")
	a.AddVertex("lib")
	a.AddEdge("app", "lib")

	b := crdt.NewTwoPhaseGraph[string]("deps")
	b.Merge(a)

	// Removing a vertex also removes every edge that touches it.
	b.RemoveVertex("lib")
	a.Merge(b)

	fmt.Println(a.VertexCount(), a.EdgeCount(), a.LookupEdge("app", "lib"))
	// Output: 1 0 false
}
