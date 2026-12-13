# LWWRegister

A register holding a single value. Each write is stamped with the time, and
the write with the latest timestamp wins.

## When to use it

A single value where keeping the most recent write is good enough and losing
a concurrent write is acceptable, such as a user's display name, a
configuration setting or a "last seen" status. It depends on synchronized
clocks; read [Caveats: clocks](../caveats.md#last-writer-wins-and-clocks). If
you need to see conflicting writes, use [`MVRegister`](mv-register.md).

## State

The current value and the `time.Now().UnixNano()` timestamp of the write that
set it. `T` can be any type.

## Operations

| Method                                    | Description                                                                   |
| ----------------------------------------- | ----------------------------------------------------------------------------- |
| `NewLWWRegister[T](name string, value T)` | Creates a register holding `value`, stamped with the current time.            |
| `Assign(value T)`                         | Sets the value and stamps it with the current time.                           |
| `Value() T`                               | Returns the current value.                                                    |
| `Merge(that *LWWRegister[T])`             | Takes `that`'s value if its timestamp is strictly newer.                      |
| `Clone() *LWWRegister[T]`                 | Returns a copy, to hand to another goroutine. The value is not copied deeply. |

## Merge semantics

`Merge` keeps whichever value has the larger timestamp. When timestamps are
all distinct this converges: every replica ends up with the value written at
the latest time.

## Example

```go
older := crdt.NewLWWRegister("theme", "light")
newer := crdt.NewLWWRegister("theme", "light")
newer.Assign("dark")

// Merging in an older write does not overwrite a newer one.
newer.Merge(older)

fmt.Println(newer.Value()) // dark
```

## Pitfalls

- **Ties don't converge.** `Merge` only accepts a strictly newer timestamp. If
  two replicas write different values with the same timestamp, each keeps its
  own value until one of them writes again. Ties are most likely on platforms
  with a coarse wall clock.
- **Clock skew decides the outcome.** A replica whose clock runs ahead wins
  against writes that really happened later.
- **Construction is a write.** The constructor stamps the initial value with
  the current time. A replica created after another replica's last `Assign`
  will win with its initial value. Create every replica before writing.
- Values are stored as they are. After a merge, replicas may share the same
  slice, map or pointer; don't modify stored values in place.
- Merging registers with different names silently does nothing.

See [Caveats](../caveats.md).

## Paper reference

§3.2.1, Specification 8: *State-based Last-Writer-Wins Register
(LWW-Register)*. The paper assumes timestamps that are unique and consistent
with causality; this package uses wall-clock time, which is neither.
