# GCounter

A grow-only counter: it can be incremented but never decremented.

## When to use it

Counting events that only accumulate, such as page views, requests served or
messages received. If the count must also go down, use
[`PNCounter`](pn-counter.md).

## State

Each replica keeps one count per node ID. A replica only ever increments its
own node's count. The counter's value is the sum of all the counts.

## Operations

| Method                           | Description                                        |
| -------------------------------- | -------------------------------------------------- |
| `NewGCounter(name, node string)` | Creates a counter at 0 for replica `node`.         |
| `Increment()`                    | Adds 1 to this node's count.                       |
| `Value() int`                    | Returns the sum of all nodes' counts.              |
| `Merge(that *GCounter)`          | Takes the larger count for every node.             |
| `Clone() *GCounter`              | Returns a deep copy, to hand to another goroutine. |

## Merge semantics

For every node ID, `Merge` keeps the larger of the two counts. Each node's
count only grows and only that node changes it, so the larger count always
includes everything the smaller one does. Taking the maximum is idempotent,
commutative and associative, so replicas converge.

## Example

```go
a := crdt.NewGCounter("requests", "node-a")
b := crdt.NewGCounter("requests", "node-b")

a.Increment()
b.Increment()
b.Increment()

// Merging is idempotent: merging the same state twice changes nothing.
a.Merge(b)
a.Merge(b)

fmt.Println(a.Value()) // 3
```

## Pitfalls

- Every replica needs its own node ID. Two replicas that share one overwrite
  each other's count, and increments are lost.
- A clone keeps the original's node ID, so it is a snapshot, not a new
  replica. Merge it into other replicas, but don't update it.
- Merging counters with different names silently does nothing.
- Every node ID ever seen keeps a slot forever.

See [Caveats](../caveats.md).

## Paper reference

§3.1.2, Specification 6: *State-based increment-only counter (G-Counter)*.
