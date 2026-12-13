# crdt

[![Go Reference](https://pkg.go.dev/badge/github.com/mattladany/crdt.svg)](https://pkg.go.dev/github.com/mattladany/crdt)
[![Go](https://github.com/mattladany/crdt/actions/workflows/go.yml/badge.svg)](https://github.com/mattladany/crdt/actions/workflows/go.yml)
[![Go Report Card](https://goreportcard.com/badge/github.com/mattladany/crdt)](https://goreportcard.com/report/github.com/mattladany/crdt)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

State-based Conflict-free Replicated Data Types (CRDTs) for Go, modelled on
[*A comprehensive study of Convergent and Commutative Replicated Data Types*](https://inria.hal.science/inria-00555588/document)
(Shapiro, Preguiça, Baquero and Zawirski, 2011).

Each replica of a CRDT accepts updates locally, with no coordination. Calling
`Merge` combines the state of two replicas, and replicas that have seen the same
updates always agree, whatever order the updates arrived in.

> **Status:** pre-1.0. The API may change between minor versions. Read the
> [limitations](#limitations) before using the package in production.

## Install

Requires Go 1.26 or later.

```sh
go get github.com/mattladany/crdt@latest
```

## Quick start

```go
package main

import (
    "fmt"

    "github.com/mattladany/crdt"
)

func main() {
    // Two replicas of the same counter: same name, different node IDs.
    a := crdt.NewGCounter("page-views", "node-a")
    b := crdt.NewGCounter("page-views", "node-b")

    // Each replica is updated independently...
    a.Increment()
    a.Increment()
    b.Increment()

    // ...and they converge once they exchange state.
    a.Merge(b)
    b.Merge(a)

    fmt.Println(a.Value(), b.Value()) // 3 3
}
```

New to CRDTs? Start with [Concepts](docs/concepts.md).

## Types

| Type                                                | Kind     | Operations                                     | Paper                      |
| --------------------------------------------------- | -------- | ---------------------------------------------- | -------------------------- |
| [`GCounter`](docs/types/g-counter.md)               | Counter  | Increment                                      | §3.1.2, Spec. 6            |
| [`PNCounter`](docs/types/pn-counter.md)             | Counter  | Increment, Decrement                           | §3.1.3, Spec. 7            |
| [`GSet`](docs/types/g-set.md)                       | Set      | Add                                            | §3.3.1, Spec. 11           |
| [`TwoPhaseSet`](docs/types/two-phase-set.md)        | Set      | Add, Remove (once), RemoveIf                   | §3.3.2, Spec. 12           |
| [`LWWESet`](docs/types/lww-element-set.md)          | Set      | Add, Remove (latest timestamp wins)            | §3.3.3                     |
| [`PNSet`](docs/types/pn-set.md)                     | Set      | Add, Remove (counted per element)              | §3.3.4                     |
| [`ORSet`](docs/types/or-set.md)                     | Set      | Add, Remove (add wins)                         | §3.3.5, Spec. 15           |
| [`LWWRegister`](docs/types/lww-register.md)         | Register | Assign (latest timestamp wins)                 | §3.2.1, Spec. 8            |
| [`MVRegister`](docs/types/mv-register.md)           | Register | Assign (latest value kept per node)            | §3.2.2, Spec. 10 (differs) |
| [`TwoPhaseGraph`](docs/types/two-phase-graph.md)    | Graph    | Add/Remove vertices and directed edges (once)  | §3.4, Spec. 16             |

Every type also has `Merge`, plus `Value`, `Lookup` or `Size` for reading.
Not sure which one you need? See [Choosing a type](docs/choosing-a-type.md).

## Documentation

- [API reference](https://pkg.go.dev/github.com/mattladany/crdt) on pkg.go.dev,
  with runnable examples for every type
- [Concepts](docs/concepts.md): state-based CRDTs, merging, names and node IDs
- [Choosing a type](docs/choosing-a-type.md)
- [Caveats](docs/caveats.md): limitations and differences from the paper
- [All documentation](docs/README.md)

## Limitations

- **No serialization.** State is held in unexported fields and can't be
  encoded, so `Merge` only works between values in the same process.
- **No internal locking.** Like most Go types, a value must not be modified
  while another goroutine uses it. Give each goroutine its own replica and
  send it `Clone`s to merge, or guard a shared value with a mutex.
- **Wall-clock timestamps.** `LWWRegister`, `LWWESet` and `MVRegister` order
  writes by `time.Now().UnixNano()`. Clock skew can pick the wrong winner, and
  `LWWRegister` replicas whose writes tie on timestamp don't converge.
- **Silent name mismatch.** `Merge` does nothing if the two values were
  created with different names.
- **Unbounded metadata.** Tombstones, tags and per-node slots are never
  collected.
- **`MVRegister` differs from the paper.** It keeps the latest value per node,
  not the version-vector design.

See [Caveats](docs/caveats.md) for the details.

## Contributing

Issues and pull requests are welcome. The Makefile wraps the common tasks:

| Command      | What it does                                                    |
| ------------ | --------------------------------------------------------------- |
| `make test`  | Runs the tests (including examples) in shuffled order.          |
| `make race`  | Runs the tests with the race detector (needs cgo).              |
| `make cover` | Runs the tests with coverage and prints a summary.              |
| `make fmt`   | Formats the code.                                               |
| `make ci`    | Runs the same checks as CI: format, vet, tidy, build and test.  |
| `make help`  | Lists every target.                                             |

Please run `make ci` before opening a pull request.

## License

[MIT](LICENSE)
