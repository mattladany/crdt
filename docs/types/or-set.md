# ORSet

An observed-remove set: a remove only cancels the adds it has seen, so if an
element is added on one replica while it is removed on another, the add wins.

## When to use it

The general-purpose choice for a set whose elements are added and removed
over time, such as a to-do list, group membership, or a shopping cart. It
doesn't depend on clocks, and removed elements can be added again.

## State

Every `Add` attaches a fresh UUID (a *tag*) to the element. The set keeps:

- for each element, the tags of its adds that have not been removed; and
- for each element, the tags that have been removed (the *tombstones*).

An element is in the set while it has at least one tag that has not been
removed.

## Operations

| Method                     | Description                                                                     |
| -------------------------- | ------------------------------------------------------------------------------- |
| `NewORSet[T](name string)` | Creates an empty set.                                                           |
| `Add(value T)`             | Adds `value` with a new unique tag.                                             |
| `Remove(value T)`          | Removes every tag of `value` that this replica has seen.                        |
| `Lookup(value T) bool`     | Reports whether `value` has a tag that hasn't been removed.                     |
| `Size() int`               | Returns the number of elements currently in the set.                            |
| `Merge(that *ORSet[T])`    | Unions the tags and tombstones, then drops elements whose tags are all removed. |
| `Clone() *ORSet[T]`        | Returns a deep copy, to hand to another goroutine.                              |

## Merge semantics

`Merge` takes the union of both replicas' tags and the union of their
tombstones, then drops any element whose tags have all been removed. A
concurrent `Add` creates a tag the remover never saw, so it survives the merge.
Unions converge, so replicas agree once they have exchanged state.

## Example

```go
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
fmt.Println(a.Lookup("write docs"), b.Lookup("write docs")) // true true
```

## Pitfalls

- State grows with every `Add`: each one stores a 36-character UUID, and
  removed tags are kept forever.
- A replica can only remove an element it has seen added. Merge first if you
  want to remove something another replica added.
- Merging sets with different names silently does nothing.

See [Caveats](../caveats.md).

## Paper reference

§3.3.5, Specification 15: *Op-based Observed-Remove Set (OR-Set)*. The paper
specifies an operation-based OR-Set; this package implements a state-based
version of the same semantics.
