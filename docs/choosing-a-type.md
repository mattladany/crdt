# Choosing a type

Start from the shape of your data (a number, a collection, a single value or a
graph), then pick the type whose conflict rule matches what your application
should do when replicas disagree.

```mermaid
flowchart TD
    start([What are you replicating?]) --> kind{Kind of data}

    kind -->|A number| num{Can it go down?}
    num -->|No| gc[GCounter]
    num -->|Yes| pnc[PNCounter]

    kind -->|A collection| rm{Do elements need removing?}
    rm -->|No| gs[GSet]
    rm -->|Yes| readd{Can a removed element come back?}
    readd -->|No, never| tps[TwoPhaseSet]
    readd -->|Yes| conflict{On a concurrent add and remove...}
    conflict -->|the add should win| ors[ORSet]
    conflict -->|the later one should win| lww[LWWESet]
    conflict -->|count adds against removes| pns[PNSet]

    kind -->|A single value| keep{On concurrent writes...}
    keep -->|keep only the latest| lwwr[LWWRegister]
    keep -->|keep each node's latest| mvr[MVRegister]

    kind -->|A graph| tpg[TwoPhaseGraph]
```

## Counters

| Need                                | Use                                   |
| ----------------------------------- | ------------------------------------- |
| Count things that only increase     | [`GCounter`](types/g-counter.md)      |
| Count things that go up and down    | [`PNCounter`](types/pn-counter.md)    |

Neither counter can be kept from going negative: a `PNCounter` can be
decremented below zero, and concurrent decrements on different replicas cannot
check each other. Enforce such limits in your application.

## Sets

| Type                                         | Remove? | Re-add after remove?  | Concurrent add and remove                | Depends on clocks? |
| -------------------------------------------- | ------- | --------------------- | --------------------------------------   | ------------------ |
| [`GSet`](types/g-set.md)                     | No      | n/a                   | n/a                                      | No                 |
| [`TwoPhaseSet`](types/two-phase-set.md)      | Yes     | No                    | Remove wins                              | No                 |
| [`LWWESet`](types/lww-element-set.md)        | Yes     | Yes                   | Later timestamp wins; remove wins a tie  | Yes                |
| [`PNSet`](types/pn-set.md)                   | Yes     | Usually (see page)    | Adds and removes are counted             | No                 |
| [`ORSet`](types/or-set.md)                   | Yes     | Yes                   | Add wins                                 | No                 |

**`ORSet` is the usual default** when elements need to be both added and
removed. Its behaviour matches what users tend to expect: an element you add
is there unless someone removed that very addition. Its cost is metadata: each
add stores a UUID, and removed UUIDs are kept forever.

Choose **`TwoPhaseSet`** when "removed" really means "gone for good", such as
revoked tokens or deleted IDs that must never be reused.

Choose **`LWWESet`** when you have trustworthy, synchronized clocks and want
the most recent action to win. Read
[Caveats: clocks](caveats.md#last-writer-wins-and-clocks) first.

Choose **`PNSet`** only if counting semantics are what you want; concurrent
removes can leave an element that cannot be re-added straight away. See the
[`PNSet` page](types/pn-set.md).

## Registers

| Need                                                            | Use                                     |
| --------------------------------------------------------------- | --------------------------------------- |
| A single current value, where losing a concurrent write is fine | [`LWWRegister`](types/lww-register.md)  |
| See what every node last wrote and decide yourself              | [`MVRegister`](types/mv-register.md)    |

## Graphs

[`TwoPhaseGraph`](types/two-phase-graph.md) is the only graph type. It holds a
directed graph whose vertices and edges, once removed, cannot be added again.
