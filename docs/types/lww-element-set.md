# LWWESet

A last-writer-wins element set: every add and remove is stamped with the
time, and for each element the most recent action decides whether it is in
the set.

## When to use it

Sets where elements come and go repeatedly and "the most recent action wins"
is the behaviour you want, such as a shopping cart or a set of feature flags.
It only behaves well if your replicas' clocks are closely synchronized; read
[Caveats: clocks](../caveats.md#last-writer-wins-and-clocks) first. If clocks
are a concern, [`ORSet`](or-set.md) supports re-adding elements without them.

## State

Two maps from element to timestamp: the latest time each element was added,
and the latest time it was removed. Timestamps come from
`time.Now().UnixNano()`.

An element is in the set if it has an add timestamp and either no remove
timestamp or a remove timestamp strictly earlier than the add. On a tie, the
remove wins.

## Operations

| Method                       | Description                                                                                            |
| ---------------------------- | ------------------------------------------------------------------------------------------------------ |
| `NewLWWESet[T](name string)` | Creates an empty set.                                                                                  |
| `Add(value T)`               | Records an add of `value` at the current time.                                                         |
| `Remove(value T)`            | Records a remove of `value` at the current time. Ignored if this replica has never seen `value` added. |
| `Lookup(value T) bool`       | Reports whether the latest add of `value` is later than its latest remove.                             |
| `Size() int`                 | Returns the number of elements currently in the set.                                                   |
| `Merge(that *LWWESet[T])`    | Keeps the later timestamp for each element, separately for adds and removes.                           |
| `Clone() *LWWESet[T]`        | Returns a deep copy, to hand to another goroutine.                                                     |

## Merge semantics

For each element, `Merge` keeps the larger add timestamp and the larger remove
timestamp. Taking a maximum converges, and since `Lookup` depends only on those
two timestamps, all replicas agree on membership once they have exchanged
state.

## Example

```go
a := crdt.NewLWWESet[string]("cart")
b := crdt.NewLWWESet[string]("cart")

a.Add("apple")
b.Merge(a)

// The remove on b happens after the add on a, so it wins once the
// replicas exchange state.
b.Remove("apple")
a.Merge(b)

fmt.Println(a.Lookup("apple"), b.Lookup("apple")) // false false
```

## Pitfalls

- **Clocks decide the outcome.** A replica whose clock is ahead wins
  disagreements, even against actions that really happened later.
- An add and a remove with the same timestamp resolve as "removed". On
  platforms with a coarse clock, an `Add` straight after a `Remove` of the same
  element can land in the same tick and appear to have no effect.
- A replica can only remove elements it has seen added. Merge first if you
  want to remove something another replica added.
- Timestamps for every element ever seen are kept forever.
- Merging sets with different names silently does nothing.

See [Caveats](../caveats.md).

## Paper reference

§3.3.3, *LWW-element-Set* (Figure 12). The paper describes this type in prose
and does not give it a numbered specification.
