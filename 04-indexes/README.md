# Indexes — `NewIndex` + `FilterIndex`

## What is it?

`NewIndex` creates an efficient lookup index over a collection. Instead of scanning all objects in a collection, you can look up objects by a computed key in O(1) time.

```go
func NewIndex[K comparable, O any](c Collection[O], name string, extract func(o O) []K) Index[K, O]
```

The `extract` function returns the index keys for a given object (an object can appear under multiple keys).

Once created, an index can be used in two ways:

1. **Direct lookup**: `index.Lookup(key)` returns all objects matching the key.
2. **With Fetch**: `krt.Fetch(ctx, collection, krt.FilterIndex(index, key))` queries with dependency tracking.

```go
func FilterIndex[K comparable, I any](idx Index[K, I], k K) FetchOption
```

There's also a convenience helper for the common case of indexing by namespace:

```go
func NewNamespaceIndex[O Namespacer](c Collection[O]) Index[string, O]
```

## Why use it?

Without indexes, filtering a collection requires scanning every object. With indexes, lookups are constant-time. This matters when you have thousands of objects and need to find matches for each input.

## Demo

This demo creates a collection of `Pod` objects and indexes them by namespace. It then demonstrates both direct `Lookup` and `FilterIndex` within a `Fetch` call.

```bash
go run main.go
```

## Istio Codebase Example

**File**: [`pilot/pkg/config/kube/ingress/ingress.go`](https://github.com/istio/istio/blob/master/pilot/pkg/config/kube/ingress/ingress.go)

Istio builds a namespace index for Pods once, then uses it to limit pod lookups to the ingress namespace.

```go
podsByNamespace := krt.NewNamespaceIndex(pods)
```

That index is later consumed with `FilterIndex` during a fetch:

```go
igPods := krt.Fetch(
    ctx,
    pods,
    krt.FilterLabel(igSelector),
    krt.FilterIndex(podsByNamespace, IngressNamespace),
)
```

This is a small and concrete example of index usage: instead of scanning all Pods, krt will first narrow to a namespace, then applies label filtering.
