# TwoPhaseGraph

A directed graph whose vertices and edges can each be added once and removed
once. Once removed, a vertex or edge can never be added again.

## When to use it

Graphs where removal is permanent, such as a dependency graph whose retired
nodes must never be reused, or links between records that are deleted for
good.

## State

Two [`TwoPhaseSet`](two-phase-set.md)s: one of vertices and one of directed
edges `v1 → v2`. A vertex is in the graph if its set says so. An edge is in
the graph only if the edge set contains it **and** both of its vertices are in
the graph.

## Operations

| Method                                   | Description                                                                        |
| ---------------------------------------- | ---------------------------------------------------------------------------------- |
| `NewTwoPhaseGraph[T](name string)`       | Creates an empty graph.                                                            |
| `AddVertex(vertex T)`                    | Adds `vertex`. Has no visible effect if it was ever removed.                       |
| `AddEdge(v1, v2 T)`                      | Adds the edge `v1 → v2`, only if both vertices are currently in the graph.         |
| `RemoveVertex(vertex T)`                 | Removes `vertex` permanently, along with every edge to or from it.                 |
| `RemoveEdge(v1, v2 T)`                   | Removes the edge `v1 → v2` permanently.                                            |
| `LookupVertex(vertex T) bool`            | Reports whether `vertex` is in the graph.                                          |
| `LookupEdge(v1, v2 T) bool`              | Reports whether `v1 → v2` is in the graph and both its vertices exist.             |
| `VertexCount() int`                      | Returns the number of vertices.                                                    |
| `EdgeCount() int`                        | Returns the number of edges whose vertices both exist.                             |
| `Merge(that *TwoPhaseGraph[T])`          | Merges the vertex sets and the edge sets.                                          |

## Merge semantics

`Merge` merges the vertex `TwoPhaseSet` and the edge `TwoPhaseSet`
separately, so both converge. Removes win over concurrent adds.

One case needs care: a replica can add an edge to a vertex while another
replica removes that vertex. After merging, the edge is still in the edge set,
but because one of its vertices is gone, `LookupEdge` reports false and
`EdgeCount` does not count it. Because a removed vertex can never come back,
the edge stays hidden forever.

## Example

```go
a := crdt.NewTwoPhaseGraph[string]("deps")
a.AddVertex("app")
a.AddVertex("lib")
a.AddEdge("app", "lib")

b := crdt.NewTwoPhaseGraph[string]("deps")
b.Merge(a)

// Removing a vertex also removes every edge that touches it.
b.RemoveVertex("lib")
a.Merge(b)

fmt.Println(a.VertexCount(), a.EdgeCount(), a.LookupEdge("app", "lib")) // 1 0 false
```

## Pitfalls

- Removal is forever, for both vertices and edges.
- Edges are directed: `AddEdge("a", "b")` doesn't add `b → a`.
- `AddEdge` is silently ignored unless both vertices are already in this
  replica's graph. Merge first if a vertex was added on another replica.
- There is no way to list vertices, edges or neighbours; only lookups and
  counts are available.
- Removed vertices and edges are remembered forever.
- Merging graphs with different names silently does nothing.

See [Caveats](../caveats.md).

## Paper reference

§3.4, Specification 16: *2P2P-Graph (op-based)*. The paper specifies an
operation-based graph; this package implements a state-based version built
from two 2P-Sets.
