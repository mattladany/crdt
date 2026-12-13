# Concepts

This page explains the ideas you need to use the package well. If you already
know CRDTs, skim the sections on [names and node IDs](#names-and-node-ids) and
[what this package does not do](#what-this-package-does-not-do).

## The problem

Suppose several machines each keep a copy (a *replica*) of the same piece of
data, such as a counter of page views. You want every replica to accept
updates immediately, even while the network is down, and you want all the
replicas to end up agreeing once they can talk again.

Locks and consensus protocols can keep replicas in agreement, but they make
every update wait for the network. A Conflict-free Replicated Data Type (CRDT)
takes a different route: it restricts the data type so that concurrent updates
can always be combined automatically, with no conflicts to resolve.

## State-based CRDTs

There are two families of CRDT. *Operation-based* CRDTs send each update to
the other replicas. *State-based* CRDTs, the kind this package implements,
send the whole state of a replica, and the receiver combines it with its own
state by calling `Merge`.

For replicas to converge, `Merge` must be:

- **Idempotent**: merging the same state twice has the same effect as merging
  it once, so duplicate messages are harmless.
- **Commutative**: `a.Merge(b)` and `b.Merge(a)` lead to the same result, so
  the order in which replicas hear from each other does not matter.
- **Associative**: merging `a` with `b` and then with `c` gives the same
  result as any other grouping, so state can pass through intermediate
  replicas.

In addition, every local update only moves the state "forward"; it never
throws away information a merge would need. Together these properties
guarantee *strong eventual consistency*: any two replicas that have seen the
same set of updates hold the same value, no matter the order in which those
updates arrived.

The diagram shows two replicas of a `GCounter` that diverge and then converge.

```mermaid
sequenceDiagram
    participant A as Replica A (node-a)
    participant B as Replica B (node-b)
    Note over A,B: Both start at 0
    A->>A: Increment() → 1
    A->>A: Increment() → 2
    B->>B: Increment() → 1
    Note over A,B: The replicas now disagree (2 vs 1)
    B-->>A: send state {node-b: 1}
    A->>A: Merge → {node-a: 2, node-b: 1} = 3
    A-->>B: send state {node-a: 2, node-b: 1}
    B->>B: Merge → {node-a: 2, node-b: 1} = 3
    Note over A,B: Both read 3
```

The same exchange in code:

```go
a := crdt.NewGCounter("page-views", "node-a")
b := crdt.NewGCounter("page-views", "node-b")

a.Increment()
a.Increment()
b.Increment()

a.Merge(b)
b.Merge(a)

fmt.Println(a.Value(), b.Value()) // 3 3
```

## Names and node IDs

Every constructor takes a **name**. All replicas of one logical object must
share its name, and no two different objects should use the same name.
`Merge` checks the name first and **does nothing** if the two names differ.
This guards against accidentally merging, say, the `"likes"` counter into the
`"views"` counter. Note that the guard is silent: no error is returned.

Some types also take a **node ID**: `GCounter`, `PNCounter`, `PNSet` and
`MVRegister`. These types keep a separate slot for each replica, and the node
ID says which slot is this replica's. Each replica must have its own, unique
node ID. If two replicas share a node ID they overwrite each other's slot and
updates are lost.

Typical choices are a hostname, a process ID or a randomly generated UUID that
the replica keeps for its whole life.

## How merging moves state

`Merge` takes another value of the same type in the same process. The package
does not serialize state, so to replicate across machines you need to send the
information yourself; see [Caveats](caveats.md#no-serialization).

In tests and examples, "replicas" are simply separate values in one program,
which is enough to show how the types behave.

## Choosing semantics

Different types resolve concurrent updates differently. For example, if one
replica removes an element while another adds it:

- [`TwoPhaseSet`](types/two-phase-set.md): the remove wins, forever.
- [`LWWESet`](types/lww-element-set.md): whichever happened at the later
  timestamp wins.
- [`ORSet`](types/or-set.md): the add wins.

None of these is "correct"; they suit different applications. See
[Choosing a type](choosing-a-type.md).

## What this package does not do

- It does not send or receive state, and it does not serialize it.
- It does not lock values for you. Concurrent reads are safe, but give each
  goroutine its own replica, or guard a shared one with a mutex.
- It does not garbage-collect tombstones: removed elements in the sets and
  graph are remembered forever.

These are covered in detail in [Caveats](caveats.md).
