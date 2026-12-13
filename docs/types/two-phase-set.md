# TwoPhaseSet

A set in which each element can be added and then removed, once. After
removal an element can never be added back.

## When to use it

Collections where removal is permanent, such as revoked tokens, deleted
record IDs that must never be reused, or cancelled orders. If removed elements
need to come back, use [`ORSet`](or-set.md).

## State

Two [`GSet`](g-set.md)s: the elements ever added, and the elements ever removed
(the *tombstones*). An element is in the set if it has been added and is not
a tombstone.

## Operations

| Method                           | Description                                                                   |
| -------------------------------- | ----------------------------------------------------------------------------- |
| `NewTwoPhaseSet[T](name string)` | Creates an empty set.                                                         |
| `Add(value T)`                   | Adds `value`. Has no visible effect if `value` was ever removed.              |
| `Remove(value T)`                | Removes `value` permanently. Ignored if this replica has never seen it added. |
| `RemoveIf(fn func(T) bool)`      | Removes every element ever added for which `fn` returns true.                 |
| `Lookup(value T) bool`           | Reports whether `value` is added and not removed.                             |
| `Size() int`                     | Returns the number of elements currently in the set.                          |
| `Merge(that *TwoPhaseSet[T])`    | Merges both the added and the removed sets.                                   |
| `Clone() *TwoPhaseSet[T]`        | Returns a deep copy, to hand to another goroutine.                            |

## Merge semantics

`Merge` takes the union of the added sets and the union of the removed sets.
Both are `GSet`s, so the result converges. When one replica removes an element
while another adds it, the remove wins: the element is a tombstone in the
merged state, so it stays out.

## Example

```go
set := crdt.NewTwoPhaseSet[string]("sessions")

set.Add("s1")
set.Remove("s1")

// Once removed, an element can never be added back.
set.Add("s1")

fmt.Println(set.Lookup("s1")) // false
```

`RemoveIf` removes by predicate:

```go
set := crdt.NewTwoPhaseSet[int]("numbers")
for i := 1; i <= 6; i++ {
    set.Add(i)
}

set.RemoveIf(func(n int) bool { return n%2 == 0 })

fmt.Println(set.Size(), set.Lookup(3), set.Lookup(4)) // 3 true false
```

## Pitfalls

- Removal is forever. Calling `Add` on a removed element is silently ignored.
- A replica can only remove elements it has seen added, locally or through
  `Merge`. Merge first if you want to remove something another replica added.
- Tombstones are never cleaned up, so the state keeps every element ever
  removed.
- Merging sets with different names silently does nothing.

See [Caveats](../caveats.md).

## Paper reference

§3.3.2, Specification 12: *State-based 2P-Set*.
