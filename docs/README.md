# crdt documentation

This folder documents `github.com/mattladany/crdt`, a Go package of
state-based Conflict-free Replicated Data Types (CRDTs).

The API reference is on
[pkg.go.dev](https://pkg.go.dev/github.com/mattladany/crdt). These pages
explain what each type does, when to use it, and what to watch out for.

## Guides

- [Concepts](concepts.md): what a state-based CRDT is, how merging works, and
  what names and node IDs are for. Start here if you are new to CRDTs.
- [Choosing a type](choosing-a-type.md): a decision guide for picking the
  right counter, set, register or graph.
- [Caveats](caveats.md): limitations of the package and ways each type
  departs from the paper. Read this before you use the package in production.

## Types

| Kind      | Type                                          | In one line                                                    |
| --------- | --------------------------------------------- | -------------------------------------------------------------- |
| Counter   | [`GCounter`](types/g-counter.md)              | A counter that only goes up.                                   |
| Counter   | [`PNCounter`](types/pn-counter.md)            | A counter that goes up and down.                               |
| Set       | [`GSet`](types/g-set.md)                      | A set you can only add to.                                     |
| Set       | [`TwoPhaseSet`](types/two-phase-set.md)       | Add and remove, but a removed element can never come back.     |
| Set       | [`LWWESet`](types/lww-element-set.md)         | Add and remove; the latest timestamp wins.                     |
| Set       | [`PNSet`](types/pn-set.md)                    | Add and remove, tracked by a counter per element.              |
| Set       | [`ORSet`](types/or-set.md)                    | Add and remove; a concurrent add beats a remove.               |
| Register  | [`LWWRegister`](types/lww-register.md)        | A single value; the latest write wins.                         |
| Register  | [`MVRegister`](types/mv-register.md)          | The latest value written by each node.                         |
| Graph     | [`TwoPhaseGraph`](types/two-phase-graph.md)   | A directed graph built from two two-phase sets.                |

## Reference

The designs follow Marc Shapiro, Nuno Preguiça, Carlos Baquero and Marek
Zawirski,
[*A comprehensive study of Convergent and Commutative Replicated Data Types*](https://inria.hal.science/inria-00555588/document),
INRIA Research Report RR-7506, 2011. Section and specification numbers in
these pages refer to that report.
