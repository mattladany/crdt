package crdt

import (
	"reflect"
	"testing"
)

func TestPNSetInitialization(t *testing.T) {
	pnset := NewPNSet[int]("pnset", "node1")
	if pnset.Size() != 0 {
		t.Fatalf("pnset should initialize to a size of 0")
	}
}

func TestPNSetAdd(t *testing.T) {
	pnset := NewPNSet[int]("pnset", "node1")
	pnset.Add(5)
	if pnset.Size() != 1 {
		t.Fatalf("pnset size should be 1")
	}
}

func TestPNSetLookupTrue(t *testing.T) {
	pnset := NewPNSet[int]("pnset", "node1")
	pnset.Add(5)
	if !pnset.Lookup(5) {
		t.Fatalf("pnset lookup should have been true")
	}
}

func TestPNSetLookupFalse(t *testing.T) {
	pnset := NewPNSet[int]("pnset", "node1")
	pnset.Add(5)
	if pnset.Lookup(10) {
		t.Fatalf("pnset lookup should have been false")
	}
}

func TestPNSetValidRemove(t *testing.T) {
	pnset := NewPNSet[int]("pnset", "node1")
	pnset.Add(5)
	pnset.Remove(5)
	if pnset.Size() != 0 {
		t.Fatalf("pnset size should be 0")
	}
	if pnset.Lookup(5) {
		t.Fatalf("pnset lookup should have been false")
	}
}

func TestPNSetInvalidRemove(t *testing.T) {
	pnset := NewPNSet[int]("pnset", "node1")
	pnset.Remove(5)
	pnset.Add(5)
	if pnset.Size() != 1 {
		t.Fatalf("pnset size should be 1")
	}
	if !pnset.Lookup(5) {
		t.Fatalf("pnset lookup should have been true")
	}
}

func TestPNSetMerge(t *testing.T) {
	pnset := NewPNSet[int]("pnset", "node1")
	pnset.Add(5)
	pnset2 := NewPNSet[int]("pnset", "node2")
	pnset2.Add(10)
	pnset2.Add(15)
	pnset2.Remove(10)

	if pnset.Lookup(10) {
		t.Fatalf("pnset lookup for 10 should have been false before merge")
	}
	if pnset.Lookup(15) {
		t.Fatalf("pnset lookup for 15 should have been false before merge")
	}

	pnset.Merge(pnset2)

	if pnset.Size() != 2 {
		t.Fatalf("pnset size should have been 2 after merge")
	}
	if pnset.Lookup(10) {
		t.Fatalf("pnset lookup for 10 should have been false after merge")
	}
	if !pnset.Lookup(15) {
		t.Fatalf("pnset lookup for 15 should have been true after merge")
	}
}

func TestPNSetMergeRemoveRaceConditionCausingEmptyAdd(t *testing.T) {
	pnset1 := NewPNSet[int]("pnset", "node1")
	pnset1.Add(5)
	pnset2 := NewPNSet[int]("pnset", "node2")
	pnset2.Merge(pnset1)

	pnset1.Remove(5)
	pnset2.Remove(5)

	pnset2.Merge(pnset1)
	pnset2.Add(5)

	if pnset2.Size() != 0 {
		t.Fatalf("pnset size should have remained 0 due to the remove race condition")
	}
}

func TestPNSetMergeIdempotent(t *testing.T) {
	pnset := NewPNSet[int]("pnset", "node1")
	pnset.Add(5)
	pnset2 := NewPNSet[int]("pnset", "node2")
	pnset2.Add(10)
	pnset2.Add(15)
	pnset2.Remove(10)

	if pnset.Lookup(10) {
		t.Fatalf("pnset lookup for 10 should have been false before merge")
	}
	if pnset.Lookup(15) {
		t.Fatalf("pnset lookup for 15 should have been false before merge")
	}

	pnset.Merge(pnset2)

	if pnset.Size() != 2 {
		t.Fatalf("pnset size should have been 2 after merge")
	}
	if pnset.Lookup(10) {
		t.Fatalf("pnset lookup for 10 should have been false after merge")
	}
	if !pnset.Lookup(15) {
		t.Fatalf("pnset lookup for 15 should have been true after merge")
	}

	pnset.Merge(pnset2)
	pnset.Merge(pnset2)
	pnset.Merge(pnset2)

	if pnset.Size() != 2 {
		t.Fatalf("pnset size should have been 2 after merge")
	}
	if pnset.Lookup(10) {
		t.Fatalf("pnset lookup for 10 should have been false after merge")
	}
	if !pnset.Lookup(15) {
		t.Fatalf("pnset lookup for 15 should have been true after merge")
	}
}

func TestPNSetMergeUnmatchedName(t *testing.T) {
	pnset := NewPNSet[int]("pnset", "node1")
	pnset.Add(5)
	pnset2 := NewPNSet[int]("pnset2", "node2")
	pnset2.Add(10)
	pnset2.Add(15)
	pnset2.Remove(10)

	if pnset.Lookup(10) {
		t.Fatalf("pnset lookup for 10 should have been false before merge")
	}
	if pnset.Lookup(15) {
		t.Fatalf("pnset lookup for 15 should have been false before merge")
	}

	pnset.Merge(pnset2)

	if pnset.Size() != 1 {
		t.Fatalf("pnset size should have been 1 after merge")
	}
	if pnset.Lookup(10) {
		t.Fatalf("pnset lookup for 10 should have been false after merge")
	}
	if pnset.Lookup(15) {
		t.Fatalf("pnset lookup for 15 should have been false after merge")
	}
}

func TestPNSetMergeDoesNotShareState(t *testing.T) {
	pnset1 := NewPNSet[int]("pnset", "node1")
	pnset1.Add(5)
	pnset2 := NewPNSet[int]("pnset", "node2")
	pnset2.Merge(pnset1)

	pnset2.Remove(5)

	if !pnset1.Lookup(5) {
		t.Fatalf("removing from pnset2 should not affect pnset1 before they merge")
	}
}

func TestPNSetMergeConcurrentAdds(t *testing.T) {
	pnset1 := NewPNSet[int]("pnset", "node1")
	pnset2 := NewPNSet[int]("pnset", "node2")
	pnset1.Add(5)
	pnset2.Add(5)

	pnset1.Merge(pnset2)
	pnset1.Remove(5)

	if !pnset1.Lookup(5) {
		t.Fatalf("two concurrent adds and one remove should leave 5 in the set")
	}
}

func TestPNSetClone(t *testing.T) {
	pnset := NewPNSet[string]("pnset1", "srv1")
	pnset.Add("a")
	pnset.Add("b")
	pnset.Remove("b")

	clone := pnset.Clone()
	if !reflect.DeepEqual(pnset, clone) {
		t.Fatalf("clone should equal the original")
	}
	pnset.Remove("a")
	pnset.Add("b")
	if !clone.Lookup("a") || clone.Lookup("b") {
		t.Fatalf("updating the original should not change the clone")
	}
	clone.Add("c")
	if pnset.Lookup("c") {
		t.Fatalf("updating the clone should not change the original")
	}
}

func TestPNSetCloneZeroValue(t *testing.T) {
	var pnset PNSet[string]
	if clone := pnset.Clone(); !reflect.DeepEqual(&pnset, clone) {
		t.Fatalf("clone of a zero value should be a zero value, got %+v", clone)
	}
}
