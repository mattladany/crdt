# PNCounter

A counter that can be both incremented and decremented.

## When to use it

Counts that go up and down, such as items in stock, active sessions, or votes
that can be withdrawn.

## State

A `PNCounter` is two [`GCounter`](g-counter.md)s: one counts increments
(P) and the other counts decrements (N). Its value is P minus N.

## Operations

| Method                               | Description                                   |
| ------------------------------------ | --------------------------------------------- |
| `NewPNCounter(name, node string)`    | Creates a counter at 0 for replica `node`.    |
| `Increment()`                        | Adds 1.                                       |
| `Decrement()`                        | Subtracts 1.                                  |
| `Value() int`                        | Returns increments minus decrements.          |
| `Merge(that *PNCounter)`             | Merges the increment and decrement counters.  |

## Merge semantics

`Merge` merges the increment counter with the other replica's increment
counter, and likewise for decrements. Both halves are `GCounter`s, so the
result converges for the same reasons.

## Example

```go
a := crdt.NewPNCounter("stock", "node-a")
b := crdt.NewPNCounter("stock", "node-b")

a.Increment()
a.Increment()
a.Increment()
b.Decrement()

a.Merge(b)
b.Merge(a)

fmt.Println(a.Value(), b.Value()) // 2 2
```

## Pitfalls

- The value can go below zero. A replica that refuses to decrement at 0 does
  not prevent this: two replicas at 1 can each decrement, and the merged value
  is -1. The paper (§3.1.4) discusses why a non-negative counter is hard.
- Node IDs must be unique per replica, as for `GCounter`.
- Merging counters with different names silently does nothing.

See [Caveats](../caveats.md).

## Paper reference

§3.1.3, Specification 7: *State-based PN-Counter*.
