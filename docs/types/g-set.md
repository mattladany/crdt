# GSet

A grow-only set: elements can be added but never removed.

## When to use it

Collections that only accumulate, such as seen message IDs, tags that are
never withdrawn, or an audit log of keys. `GSet` is also a building block for
[`TwoPhaseSet`](two-phase-set.md).

## State

The set of every element that has been added. `T` can be any `comparable`
type.

## Operations

| Method                    | Description                                        |
| ------------------------- | -------------------------------------------------- |
| `NewGSet[T](name string)` | Creates an empty set.                              |
| `Add(value T)`            | Adds `value`. Adding it again has no effect.       |
| `Lookup(value T) bool`    | Reports whether `value` is in the set.             |
| `Size() int`              | Returns the number of elements.                    |
| `Merge(that *GSet[T])`    | Adds every element of `that`.                      |
| `Clone() *GSet[T]`        | Returns a deep copy, to hand to another goroutine. |

## Merge semantics

`Merge` is set union. Union is idempotent, commutative and associative, so
replicas converge to the union of everything every replica has added.

## Example

```go
a := crdt.NewGSet[string]("tags")
b := crdt.NewGSet[string]("tags")

a.Add("go")
b.Add("crdt")
b.Add("go")

a.Merge(b)

fmt.Println(a.Size(), a.Lookup("crdt")) // 2 true
```

## Pitfalls

- There is no way to remove an element. If you need one, pick another set; see
  [Choosing a type](../choosing-a-type.md#sets).
- Merging sets with different names silently does nothing.

See [Caveats](../caveats.md).

## Paper reference

§3.3.1, Specification 11: *State-based grow-only Set (G-Set)*.
