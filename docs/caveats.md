# Caveats

The package is pre-1.0. This page lists its known limitations and the ways
its types differ from the designs in the
[paper](https://inria.hal.science/inria-00555588/document), so that you can
decide whether it fits your use case.

- [No serialization](#no-serialization)
- [Not safe for concurrent use](#not-safe-for-concurrent-use)
- [Last-writer-wins and clocks](#last-writer-wins-and-clocks)
- [Names: mismatches are silent](#names-mismatches-are-silent)
- [Node IDs must be unique](#node-ids-must-be-unique)
- [Use the constructors](#use-the-constructors)
- [Metadata is never collected](#metadata-is-never-collected)
- [Stored values are not copied deeply](#stored-values-are-not-copied-deeply)
- [Differences from the paper](#differences-from-the-paper)

## No serialization

Every type keeps its state in unexported fields, and none of them implements
`encoding.BinaryMarshaler`, `json.Marshaler` or `gob.GobEncoder`. `Merge`
takes a value of the same type **in the same process**.

So, as it stands, the package can't by itself replicate state between
machines or processes. It is suited to:

- learning and experimenting with CRDT semantics;
- simulating replicas inside one program, for example in tests;
- replicas that live in one process, such as per-goroutine copies that you
  merge later (see the next section).

Serialization may be added in a later release.

## Not safe for concurrent use

Like maps, slices and most Go types, values have no locks of their own. Any
number of goroutines may read a value at once: `Value`, `Lookup`, `Size` and the
other read methods change nothing, and `Merge` doesn't change its argument.
But calling a method that modifies a value while another goroutine is using
it is a data race. That includes modifying `that` while another goroutine is
merging it.

Locking is left to you because CRDTs are designed for replicas that change
independently and merge later, which needs no locks. There are two ways to
share state between goroutines:

- **Give each goroutine its own replica**, with its own node ID where the type
  takes one. To share a replica's state, call `Clone` in the goroutine that
  owns it and send the copy to the other goroutine, for example over a
  channel. The copy shares nothing with the original, so the receiver can merge
  it while the owner keeps updating. See the `Example_goroutines` example in
  [`example_test.go`](../example_test.go).
- **Share one value and guard it with a `sync.Mutex`.** Hold the lock for every
  call, reads included if anything writes concurrently. A lock also makes
  sequences of calls such as `if !s.Lookup(x) { s.Add(x) }` atomic, which
  locking inside each method could not.

`Merge` copies everything it takes from `that` except the stored values of
`LWWRegister` and `MVRegister` (see
[below](#stored-values-are-not-copied-deeply)), so merged replicas share no
state.

## Last-writer-wins and clocks

`LWWRegister`, `LWWESet` and `MVRegister` stamp each write with
`time.Now().UnixNano()` and let the larger timestamp win. This brings three
problems.

**Clock skew.** If one machine's clock runs ahead, its writes win over later
writes from other machines until the clocks catch up. The paper assumes
timestamps that are consistent with causality; wall clocks don't guarantee
that.

**Ties.** Two writes can get the same timestamp, which is likely on platforms
where the wall clock has coarse resolution (on Windows it can be
around a millisecond or more). What happens on a tie depends on the type:

- `LWWESet`: when an element's add and remove timestamps are equal, the
  remove wins. Replicas still converge.
- `LWWRegister`: `Merge` only accepts a strictly newer timestamp, so on a tie
  each replica keeps its own value. **Two replicas that wrote different values
  at the same nanosecond will never converge** until one of them writes
  again.
- `MVRegister`: each node's slot is an `LWWRegister`, so if a node writes twice
  within one clock tick, a replica that already merged the first write won't
  accept the second.

**Construction counts as a write.** `NewLWWRegister` and `NewMVRegister` stamp
their initial value with the current time. A replica constructed *after*
another replica's last `Assign` has a newer timestamp, so its initial value
wins when they merge. There's no way to create a replica that defers to
existing state, so create every replica before any of them assigns a value.

## Names: mismatches are silent

Every `Merge` method returns without doing anything if the two values have
different names. There is no error and no panic. If replicas never seem to
converge, check that they were constructed with the same name.

## Node IDs must be unique

`GCounter`, `PNCounter`, `PNSet` and `MVRegister` keep one slot per node ID.
Two replicas that share a node ID write to the same slot; `Merge` keeps the
larger count (or later write) and the other replica's updates are lost.

## Use the constructors

Always create values with their `New…` function. The zero value of every type
has nil maps, so methods that write to it panic. `Merge(nil)` also panics.

## Metadata is never collected

State grows with history, not just with the current contents:

- `TwoPhaseSet` and `TwoPhaseGraph` remember every element, vertex and edge
  ever removed.
- `ORSet` keeps a UUID for every `Add`, and keeps removed UUIDs forever.
- `LWWESet` keeps an add timestamp and a remove timestamp for every element
  ever seen.
- `PNSet` keeps a counter for every element ever added.
- `GCounter`, `PNCounter`, `PNSet` and `MVRegister` keep a slot for every node
  ever seen; nodes can't be retired.

Long-lived objects with high churn will keep growing.

## Stored values are not copied deeply

`LWWRegister` and `MVRegister` store values of any type `T` as they are.
After a merge, two replicas may hold the same slice, map or pointer. Treat
stored values as immutable: assign a new value instead of changing one in place.
`Clone` copies these values in the same shallow way.

## Differences from the paper

Section and specification numbers refer to Shapiro et al., INRIA RR-7506.

| Type            | Paper                                     | Difference                                                                                                                                                                                                         |
| --------------- | ----------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `LWWRegister`   | §3.2.1, Specification 8                   | The paper assumes unique timestamps consistent with causality, such as a counter paired with a replica ID. This package uses wall-clock nanoseconds, which can tie or skew; see [above](#last-writer-wins-and-clocks). |
| `MVRegister`    | §3.2.2, Specification 10                  | **Not the paper's design.** The paper uses version vectors and keeps every concurrent value. This package keeps the latest value per node ID, using an `LWWRegister` per node. A node's old value is never dropped, even if it was causally overwritten by another node. |
| `LWWESet`       | §3.3.3, Figure 12                         | Same clock caveats as `LWWRegister`. `Remove` is ignored for an element this replica has never seen added.                                                                                                       |
| `PNSet`         | §3.3.4, Figure 13                         | Follows the paper, including its anomaly: concurrent removes can push an element's counter below zero, after which an `Add` does not make it visible. See [PNSet](types/pn-set.md#pitfalls).                      |
| `ORSet`         | §3.3.5, Specification 15                  | The paper gives an operation-based design; this is a state-based version that ships the set of tags and the set of removed tags and takes the union of each.                                                        |
| `TwoPhaseGraph` | §3.4, Specification 16 (2P2P-Graph)       | The paper gives an operation-based design; this is a state-based version built from two `TwoPhaseSet`s. Edges are directed. An edge whose vertex was removed concurrently is hidden rather than rejected.         |
