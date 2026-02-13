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

**File**: [`pilot/pkg/serviceregistry/kube/controller/ambient/ambientindex.go`](https://github.com/istio/istio/blob/master/pilot/pkg/serviceregistry/kube/controller/ambient/ambientindex.go)

In Istio's ambient controller, indexes are used heavily for efficient lookups. For example, services are indexed by their owning waypoint hostname:

```go
ServiceInfosByOwningWaypointHostname := krt.NewIndex(WorkloadServices, "namespaceHostname",
    func(s model.ServiceInfo) []NamespaceHostname {
        // Extract the waypoint hostname to use as the index key
        ...
    })
```

This index is then used with `FilterIndex` in [`pilot/pkg/config/kube/gateway/gateway_collection.go`](https://github.com/istio/istio/blob/master/pilot/pkg/config/kube/gateway/gateway_collection.go):

```go
listenersFromSets := krt.Fetch(ctx, listenerSets,
    krt.FilterIndex(listenerIndex, config.NamespacedName(obj)))
```

This pattern allows O(1) lookups instead of scanning all services every time a waypoint changes.
