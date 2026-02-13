# krt Demos: Istio's Kubernetes Declarative Controller Runtime

[`krt`](https://github.com/istio/istio/tree/master/pkg/kube/krt) (**K**ubernetes Declarative Controller **R**un**t**ime) is a framework for building declarative controllers in Go. It provides a reactive, collection-based programming model where you define transformations between data types, and the framework automatically handles dependency tracking, event propagation, and incremental recomputation.

Think of it like a spreadsheet: you define formulas (transformations) and the system automatically updates dependent cells when inputs change.

## Key Concepts

- **Collection**: The core primitive — like an Informer, but not tied to Kubernetes types. Holds a set of objects that can be listed, fetched by key, and subscribed to for changes.
- **Transformation**: A pure function that derives output objects from input objects. The framework calls it when inputs change.
- **Fetch**: A dependency-tracking query. When used inside a transformation, it registers a dependency so the transformation is re-run when the fetched data changes.
- **Index**: An efficient lookup structure over a collection, enabling fast queries by arbitrary keys.

## Demos

Each subdirectory contains a standalone Go program demonstrating a specific krt feature:

| # | Directory | Feature | Description |
|---|-----------|---------|-------------|
| 1 | [`01-one-to-one`](./01-one-to-one/) | `NewCollection` | 1:1 transformation from input to output |
| 2 | [`02-one-to-many`](./02-one-to-many/) | `NewManyCollection` | 1:many transformation — one input produces multiple outputs |
| 3 | [`03-collection-dependencies`](./03-collection-dependencies/) | `Fetch` | Transformations that depend on multiple collections |
| 4 | [`04-indexes`](./04-indexes/) | `NewIndex` + `FilterIndex` | Efficient lookups via indexed collections |
| 5 | [`05-event-handling`](./05-event-handling/) | `Register` / `RegisterBatch` | Subscribing to collection changes at system boundaries |
| 6 | [`06-many-from-nothing`](./06-many-from-nothing/) | `NewManyFromNothing` | Collections with no primary input dependency |
| 7 | [`07-static-collections`](./07-static-collections/) | `NewStatic` / `NewStaticCollection` | Manually managed collections and singletons |
| 8 | [`08-recompute-triggers`](./08-recompute-triggers/) | `RecomputeTrigger` | Escape hatch for external state dependencies |
| 9 | [`09-join-collections`](./09-join-collections/) | `JoinCollection` | Merging multiple collections of the same type |

## Running the Demos

```bash
# From the krt-demos directory
cd 01-one-to-one && go run main.go
cd ../02-one-to-many && go run main.go
# ... etc
```

## Resources

- [krt README](https://github.com/istio/istio/blob/master/pkg/kube/krt/README.md)
- [Design Doc](https://docs.google.com/document/d/1-ywpCnOfubqg7WAXSPf4YgbaFDBEU9HIqMWcxZLhzwE/edit#heading=h.ffjmk8byb9gt)
- [KubeCon Talk](https://sched.co/1R2oY)
