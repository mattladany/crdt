# MVRegister

A register that keeps the most recent value written by each node, so that
readers can see every node's latest write and decide for themselves.

> **Note:** this is not the multi-value register described in the paper. The
> paper's design uses version vectors to keep only the values written
> concurrently. This package keeps the latest value from every node, whether or
> not a later write from another node has replaced it. See
> [Differences from the paper](../caveats.md#differences-from-the-paper).

## When to use it

When you want each node's own latest value, such as each node's reported
status or version, or when you want to resolve conflicting writes in
application code rather than letting a timestamp pick a winner.

## State

One [`LWWRegister`](lww-register.md) per node ID. A replica writes only to its
own node's register.

## Operations

| Method                                                | Description                                                                        |
| ----------------------------------------------------- | ---------------------------------------------------------------------------------- |
| `NewMVRegister[T](name, node string, initialValue T)` | Creates a register with `initialValue` as this node's value.                       |
| `Assign(value T)`                                     | Sets this node's value, stamped with the current time.                             |
| `Value() map[string]T`                                | Returns the latest value from each node this replica has heard from.               |
| `Merge(that *MVRegister[T])`                          | For each node, keeps the value with the newer timestamp.                           |
| `Clone() *MVRegister[T]`                              | Returns a copy, to hand to another goroutine. Stored values are not copied deeply. |

## Merge semantics

For each node ID, `Merge` adopts the other replica's value if this replica has
none for that node, or if the other value is strictly newer. Each node's slot
is written only by that node, so its timestamps normally only increase and
replicas converge.

## Example

```go
a := crdt.NewMVRegister("status", "node-a", "idle")
b := crdt.NewMVRegister("status", "node-b", "idle")

a.Assign("busy")

a.Merge(b)
b.Merge(a)

// Value reports the latest value written by each node.
fmt.Println(a.Value()) // map[node-a:busy node-b:idle]
fmt.Println(b.Value()) // map[node-a:busy node-b:idle]
```

## Pitfalls

- `Value` returns one entry per node ever seen, including stale values from
  nodes that haven't written in a long time. Nodes can't be removed.
- If a node writes twice within one clock tick, a replica that merged the first
  write will not accept the second, because the timestamps tie.
- Node IDs must be unique per replica.
- A clone keeps the original's node ID, so it is a snapshot, not a new
  replica. Merge it into other replicas, but don't update it.
- Values are stored as they are. After a merge, replicas may share the same
  slice, map or pointer; don't modify stored values in place.
- Merging registers with different names silently does nothing.

See [Caveats](../caveats.md).

## Paper reference

§3.2.2, Specification 10: *State-based Multi-Value Register (MV-Register)*.
This package departs from that design as described in the note above.
