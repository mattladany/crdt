package crdt

import (
	"reflect"
	"testing"
)

func TestORSetInitialization(t *testing.T) {
	orset := NewORSet[int]("orset")
	if orset.Size() != 0 {
		t.Fatalf("orset should initialize to a size of 0")
	}
}

func TestORSetAdd(t *testing.T) {
	orset := NewORSet[int]("orset")
	orset.Add(5)
	if orset.Size() != 1 {
		t.Fatalf("orset size should be 1")
	}
}

func TestORSetDoubleAdd(t *testing.T) {
	orset := NewORSet[int]("orset")
	orset.Add(5)
	orset.Add(5)
	if orset.Size() != 1 {
		t.Fatalf("orset size should be 1")
	}
}

func TestORSetLookupTrue(t *testing.T) {
	orset := NewORSet[int]("orset")
	orset.Add(5)
	if !orset.Lookup(5) {
		t.Fatalf("orset lookup should have been true")
	}
}

func TestORSetLookupFalse(t *testing.T) {
	orset := NewORSet[int]("orset")
	orset.Add(5)
	if orset.Lookup(10) {
		t.Fatalf("orset lookup should have been false")
	}
}

func TestORSetValidRemove(t *testing.T) {
	orset := NewORSet[int]("orset")
	orset.Add(5)
	orset.Remove(5)
	if orset.Size() != 0 {
		t.Fatalf("orset size should be 0")
	}
	if orset.Lookup(5) {
		t.Fatalf("orset lookup should have been false")
	}
}

func TestORSetInvalidRemove(t *testing.T) {
	orset := NewORSet[int]("orset")
	orset.Remove(5)
	orset.Add(5)
	if orset.Size() != 1 {
		t.Fatalf("orset size should be 1")
	}
	if !orset.Lookup(5) {
		t.Fatalf("orset lookup should have been true")
	}
}

func TestORSetValidRemoveAfterReAdd(t *testing.T) {
	orset := NewORSet[int]("orset")
	orset.Add(5)
	orset.Remove(5)
	orset.Add(5)
	orset.Remove(5)
	if orset.Size() != 0 {
		t.Fatalf("orset size should be 0")
	}
	if orset.Lookup(5) {
		t.Fatalf("orset lookup should have been false")
	}
}

func TestORSetMerge(t *testing.T) {
	orset := NewORSet[int]("orset")
	orset.Add(5)
	orset2 := NewORSet[int]("orset")
	orset2.Add(10)
	orset2.Add(15)
	orset2.Remove(10)

	if orset.Lookup(10) {
		t.Fatalf("orset lookup for 10 should have been false before merge")
	}
	if orset.Lookup(15) {
		t.Fatalf("orset lookup for 15 should have been false before merge")
	}

	if orset2.Lookup(10) {
		t.Fatalf("orset2 lookup for 10 should have been false")
	}
	if !orset2.Lookup(15) {
		t.Fatalf("orset2 lookup for 15 should have been true")
	}

	orset.Merge(orset2)

	if orset.Size() != 2 {
		t.Fatalf("orset size should have been 2 after merge, was %d", orset.Size())
	}
	if orset.Lookup(10) {
		t.Fatalf("orset lookup for 10 should have been false after merge")
	}
	if !orset.Lookup(15) {
		t.Fatalf("orset lookup for 15 should have been true after merge")
	}

}

func TestORSetMergeIdempotent(t *testing.T) {
	orset := NewORSet[int]("orset")
	orset.Add(5)
	orset2 := NewORSet[int]("orset")
	orset2.Add(10)
	orset2.Add(15)
	orset2.Remove(10)

	if orset.Lookup(10) {
		t.Fatalf("orset lookup for 10 should have been false before merge")
	}
	if orset.Lookup(15) {
		t.Fatalf("orset lookup for 15 should have been false before merge")
	}

	orset.Merge(orset2)

	if orset.Size() != 2 {
		t.Fatalf("orset size should have been 2 after merge, was %d", orset.Size())
	}
	if orset.Lookup(10) {
		t.Fatalf("orset lookup for 10 should have been false after merge")
	}
	if !orset.Lookup(15) {
		t.Fatalf("orset lookup for 15 should have been true after merge")
	}

	orset.Merge(orset2)
	orset.Merge(orset2)
	orset.Merge(orset2)

	if orset.Size() != 2 {
		t.Fatalf("orset size should have been 2 after merge, was %d", orset.Size())
	}
	if orset.Lookup(10) {
		t.Fatalf("orset lookup for 10 should have been false after merge")
	}
	if !orset.Lookup(15) {
		t.Fatalf("orset lookup for 10 should have been true after merge")
	}
}

func TestORSetMergeUnmatchedNames(t *testing.T) {
	orset := NewORSet[int]("orset")
	orset.Add(5)
	orset2 := NewORSet[int]("orset2")
	orset2.Add(10)
	orset2.Add(15)
	orset2.Remove(10)

	if orset.Lookup(10) {
		t.Fatalf("orset lookup for 10 should have been false before merge")
	}
	if orset.Lookup(15) {
		t.Fatalf("orset lookup for 15 should have been false before merge")
	}

	if orset2.Lookup(10) {
		t.Fatalf("orset2 lookup for 10 should have been false")
	}
	if !orset2.Lookup(15) {
		t.Fatalf("orset2 lookup for 15 should have been true")
	}

	orset.Merge(orset2)

	if orset.Size() != 1 {
		t.Fatalf("orset size should have been 1 after merge, was %d", orset.Size())
	}
	if orset.Lookup(10) {
		t.Fatalf("orset lookup for 10 should have been false after merge")
	}
	if orset.Lookup(15) {
		t.Fatalf("orset lookup for 15 should have been false after merge")
	}

}

func TestORSetMergeRemoteRemoval(t *testing.T) {
	orset := NewORSet[int]("orset")
	orset.Add(5)
	orset2 := NewORSet[int]("orset")
	orset2.Add(10)
	orset2.Add(15)
	orset2.Remove(10)

	if orset.Lookup(10) {
		t.Fatalf("orset lookup for 10 should have been false before merge")
	}
	if orset.Lookup(15) {
		t.Fatalf("orset lookup for 15 should have been false before merge")
	}

	if orset2.Lookup(10) {
		t.Fatalf("orset2 lookup for 10 should have been false")
	}
	if !orset2.Lookup(15) {
		t.Fatalf("orset2 lookup for 15 should have been true")
	}

	orset.Merge(orset2)

	if orset.Size() != 2 {
		t.Fatalf("orset size should have been 2 after merge, was %d", orset.Size())
	}
	if orset.Lookup(10) {
		t.Fatalf("orset lookup for 10 should have been false after merge")
	}
	if !orset.Lookup(15) {
		t.Fatalf("orset lookup for 15 should have been true after merge")
	}

	// Test remote removal
	orset2.Merge(orset)
	orset2.Remove(5)

	orset.Merge(orset2)

	if orset.Size() != 1 {
		t.Fatalf("orset size should have been 1 after merge, was %d", orset.Size())
	}
	if orset.Lookup(5) {
		t.Fatalf("orset lookup for 5 should have been false after merge")
	}
	if !orset.Lookup(15) {
		t.Fatalf("orset lookup for 15 should have been true after merge")
	}

	// Test remote removal with local re-addition
	orset.Add(5)

	orset.Merge(orset2)

	if orset.Size() != 2 {
		t.Fatalf("orset size should have been 2 after merge, was %d", orset.Size())
	}
	if !orset.Lookup(5) {
		t.Fatalf("orset lookup for 5 should have been true after merge")
	}
	if !orset.Lookup(15) {
		t.Fatalf("orset lookup for 15 should have been true after merge")
	}

}

func TestORSetMergeDoesNotShareState(t *testing.T) {
	orset1 := NewORSet[int]("orset")
	orset1.Add(5)
	orset2 := NewORSet[int]("orset")
	orset2.Merge(orset1)

	// orset2's add is concurrent with orset1's remove, so the add should win.
	orset2.Add(5)
	orset1.Remove(5)
	orset2.Merge(orset1)

	if !orset2.Lookup(5) {
		t.Fatalf("an add concurrent with a remove should survive the merge")
	}
}

func TestORSetClone(t *testing.T) {
	orset := NewORSet[string]("orset1")
	orset.Add("a")
	orset.Add("b")
	orset.Remove("b")

	clone := orset.Clone()
	if !reflect.DeepEqual(orset, clone) {
		t.Fatalf("clone should equal the original")
	}
	orset.Add("a") // adds a second tag to a's existing tag map
	orset.Remove("a")
	if !clone.Lookup("a") || len(clone.set["a"]) != 1 {
		t.Fatalf("updating the original should not change the clone")
	}
	clone.Add("b")
	if orset.Lookup("b") {
		t.Fatalf("updating the clone should not change the original")
	}
}

func TestORSetCloneHandoffIsRaceFree(t *testing.T) {
	// Run with -race: the owner keeps updating its replica while another
	// goroutine merges the clones it sent.
	owner := NewORSet[int]("orset1")
	snapshots := make(chan *ORSet[int])
	go func() {
		defer close(snapshots)
		for i := range 100 {
			owner.Add(i % 10)
			owner.Remove((i + 5) % 10)
			snapshots <- owner.Clone()
		}
	}()
	receiver := NewORSet[int]("orset1")
	for snapshot := range snapshots {
		receiver.Merge(snapshot)
	}
	if !reflect.DeepEqual(receiver.set, owner.set) {
		t.Fatalf("receiver should converge with the owner's final state")
	}
}

func TestORSetCloneZeroValue(t *testing.T) {
	var orset ORSet[string]
	if clone := orset.Clone(); !reflect.DeepEqual(&orset, clone) {
		t.Fatalf("clone of a zero value should be a zero value, got %+v", clone)
	}
}
