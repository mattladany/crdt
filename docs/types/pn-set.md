# PNSet

A set in which each element has a counter: adding increments it, removing
decrements it, and the element is in the set while its counter is above zero.

## When to use it

Sets where you want adds and removes to be *counted* rather than resolved by
time or causality. This is uncommon. For most add-and-remove sets,
[`ORSet`](or-set.md) is a better fit; see the pitfalls below.

## State

A map from each element to a [`PNCounter`](pn-counter.md). The counters are
per node, so every replica needs a unique node ID.

## Operations

| Method                           | Description                                                                                                     |
| -------------------------------- | --------------------------------------------------------------------------------------------------------------- |
| `NewPNSet[T](name, node string)` | Creates an empty set for replica `node`.                                                                        |
| `Add(value T)`                   | Increments `value`'s counter.                                                                                   |
| `Remove(value T)`                | Decrements `value`'s counter, even if it is already 0 or below. Ignored if this replica has never seen `value`. |
| `Lookup(value T) bool`           | Reports whether `value`'s counter is greater than 0.                                                            |
| `Size() int`                     | Returns the number of elements whose counter is greater than 0.                                                 |
| `Merge(that *PNSet[T])`          | Merges the counters of every element.                                                                           |
| `Clone() *PNSet[T]`              | Returns a deep copy, to hand to another goroutine.                                                              |

## Merge semantics

`Merge` merges each element's `PNCounter` with the other replica's counter for
the same element, adding any elements it hasn't seen. The counters converge,
so membership does too.

## Example

```go
a := crdt.NewPNSet[string]("online", "node-a")
b := crdt.NewPNSet[string]("online", "node-b")

a.Add("alice")
b.Merge(a)

b.Remove("alice")
a.Merge(b)
fmt.Println(a.Lookup("alice")) // false

// Unlike a TwoPhaseSet, a removed element can be added again.
a.Add("alice")
fmt.Println(a.Lookup("alice")) // true
```

## Pitfalls

- **Concurrent removes can make an element hard to re-add.** If two replicas
  both remove an element whose counter was 1, the merged counter is -1. A
  single `Add` then takes it to 0, which still counts as absent:

  ```go
  a := crdt.NewPNSet[string]("s", "node-a")
  b := crdt.NewPNSet[string]("s", "node-b")

  a.Add("e")
  b.Merge(a)

  a.Remove("e") // concurrently...
  b.Remove("e") // ...on both replicas
  a.Merge(b)    // counter is now -1

  a.Add("e")
  fmt.Println(a.Lookup("e")) // false
  ```

  The paper describes this anomaly in §3.3.4.
- Likewise, adding an element twice means it must be removed twice.
- Node IDs must be unique per replica.
- A clone keeps the original's node ID, so it is a snapshot, not a new
  replica. Merge it into other replicas, but don't update it.
- A counter is kept for every element ever added.
- Merging sets with different names silently does nothing.

See [Caveats](../caveats.md).

## Paper reference

§3.3.4, *PN-Set* (Figure 13). The paper describes this type in prose and does
not give it a numbered specification.
