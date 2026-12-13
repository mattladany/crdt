package crdt

import (
	"reflect"
	"testing"
	"time"
)

func TestMVRegisterInitialization(t *testing.T) {
	reg := NewMVRegister("mvreg", "node1", 5)
	for _, subValue := range reg.Value() {
		if subValue != 5 {
			t.Fatalf("subValue should be 5")
		}
	}

}

func TestMVRegisterAssign(t *testing.T) {
	reg := NewMVRegister("mvreg", "node1", 0)
	reg.Assign(5)
	if reg.Value()["node1"] != 5 {
		t.Fatalf("value should be 5")
	}
}

func TestMVRegisterMergeNoChange(t *testing.T) {
	reg := NewMVRegister("mvreg", "node1", 0)
	reg.Assign(5)
	if reg.Value()["node1"] != 5 {
		t.Fatalf("value should be 5")
	}

	reg2 := NewMVRegister("mvreg", "node2", 0)
	reg.Merge(reg2)
	if reg.Value()["node1"] != 5 {
		t.Fatalf("reg[node1] should be 5, was %d", reg.Value()["node1"])
	}
	if reg.Value()["node2"] != 0 {
		t.Fatalf("reg[node2] should be 0, was %d", reg.Value()["node2"])
	}
}

func TestMVRegisterMergeMismatchedName(t *testing.T) {
	reg := NewMVRegister("mvreg", "node1", 0)
	reg.Assign(5)
	if reg.Value()["node1"] != 5 {
		t.Fatalf("value should be 5")
	}

	reg2 := NewMVRegister("mvreg2", "node2", 0)
	reg.Merge(reg2)
	if reg.Value()["node1"] != 5 {
		t.Fatalf("reg[node1] should be 5, was %d", reg.Value()["node1"])
	}
	if _, exists := reg.Value()["node2"]; exists {
		t.Fatalf("reg[node2] should not exist since the name was mismatched")
	}
}

func TestMVRegisterMergeChange(t *testing.T) {
	reg := NewMVRegister("mvreg", "node1", 0)
	reg.Assign(5)
	if reg.Value()["node1"] != 5 {
		t.Fatalf("value should be 5")
	}

	reg2 := NewMVRegister("mvreg", "node2", 0)
	time.Sleep(50 * time.Millisecond)
	reg2.Assign(10)
	reg.Merge(reg2)
	if reg.Value()["node1"] != 5 {
		t.Fatalf("reg[node1] should be 5, was %d", reg.Value()["node1"])
	}
	if reg.Value()["node2"] != 10 {
		t.Fatalf("reg[node2] should be 10, was %d", reg.Value()["node2"])
	}
}

func TestMVRegisterMergeAdditionalChange(t *testing.T) {
	reg := NewMVRegister("mvreg", "node1", 0)
	reg.Assign(5)
	if reg.Value()["node1"] != 5 {
		t.Fatalf("value should be 5")
	}

	reg2 := NewMVRegister("mvreg", "node2", 0)
	time.Sleep(50 * time.Millisecond)
	reg2.Assign(10)
	reg.Merge(reg2)
	if reg.Value()["node1"] != 5 {
		t.Fatalf("reg[node1] should be 5, was %d", reg.Value()["node1"])
	}
	if reg.Value()["node2"] != 10 {
		t.Fatalf("reg[node2] should be 10, was %d", reg.Value()["node2"])
	}

	time.Sleep(50 * time.Millisecond)
	reg2.Assign(15)
	reg.Merge(reg2)
	if reg.Value()["node1"] != 5 {
		t.Fatalf("reg[node1] should be 5, was %d", reg.Value()["node1"])
	}
	if reg.Value()["node2"] != 15 {
		t.Fatalf("reg[node2] should be 15, was %d", reg.Value()["node2"])
	}
}

func TestMVRegisterMergeIdempotence(t *testing.T) {
	reg := NewMVRegister("mvreg", "node1", 0)
	reg.Assign(5)
	if reg.Value()["node1"] != 5 {
		t.Fatalf("value should be 5")
	}

	reg2 := NewMVRegister("mvreg", "node2", 0)
	time.Sleep(50 * time.Millisecond)
	reg2.Assign(10)

	reg.Merge(reg2)
	reg.Merge(reg2)
	reg.Merge(reg2)

	if reg.Value()["node1"] != 5 {
		t.Fatalf("reg[node1] should be 5, was %d", reg.Value()["node1"])
	}
	if reg.Value()["node2"] != 10 {
		t.Fatalf("reg[node2] should be 10, was %d", reg.Value()["node2"])
	}
}

func TestMVRegisterMergeDoesNotShareState(t *testing.T) {
	reg1 := NewMVRegister("reg", "node1", 1)
	reg2 := NewMVRegister("reg", "node2", 2)
	reg2.Merge(reg1)

	reg1.registers["node1"].Assign(3)

	if reg2.Value()["node1"] != 1 {
		t.Fatalf("changing reg1 should not affect reg2 before they merge")
	}
}

func TestMVRegisterClone(t *testing.T) {
	reg := NewMVRegister("reg1", "srv1", "a")
	other := NewMVRegister("reg1", "srv2", "x")
	reg.Merge(other)

	clone := reg.Clone()
	if !reflect.DeepEqual(reg, clone) {
		t.Fatalf("clone should equal the original")
	}
	reg.Assign("b")
	reg.registers["srv2"].Assign("y")
	if got := clone.Value(); got["srv1"] != "a" || got["srv2"] != "x" {
		t.Fatalf("updating the original should not change the clone, got %v", got)
	}
}

func TestMVRegisterCloneZeroValue(t *testing.T) {
	var reg MVRegister[string]
	if clone := reg.Clone(); !reflect.DeepEqual(&reg, clone) {
		t.Fatalf("clone of a zero value should be a zero value, got %+v", clone)
	}
}
