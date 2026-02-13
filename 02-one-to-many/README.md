# 1:Many Collections — `NewManyCollection`

## What is it?

`NewManyCollection` creates a **one-to-many** transformation. For every input object of type `I`, the transformation function produces zero or more output objects of type `O`.

```go
func NewManyCollection[I, O any](c Collection[I], hf TransformationMulti[I, O], opts ...CollectionOption) Collection[O]
```

The transformation function signature is:
```go
func(ctx krt.HandlerContext, input I) []O
```

Each output must have a unique key. The order of the returned slice does not matter.

## Why use it?

Use `NewManyCollection` when one input naturally maps to multiple outputs. For example:
- A Kubernetes `Service` → multiple `Endpoint` objects
- A `Pod` → multiple container names
- An `HTTPRoute` → multiple backend references

Without `NewManyCollection`, you'd need to flatten these into a single collection manually, losing the ability to track which outputs came from which input.

## Demo

This demo creates a collection of `Service` objects (each with multiple ports), then derives a `ServicePort` collection where each service produces one `ServicePort` per port definition.

```bash
go run main.go
```

## Istio Codebase Example

**File**: [`pilot/pkg/serviceregistry/kube/controller/ambient/services.go`](https://github.com/istio/istio/blob/master/pilot/pkg/serviceregistry/kube/controller/ambient/services.go)

In Istio's ambient controller, `NewManyCollection` transforms `ServiceEntry` objects into multiple `ServiceInfo` objects, since a single ServiceEntry can define multiple services:

```go
ServiceEntriesInfo := krt.NewManyCollection(serviceEntries, a.serviceEntryServiceBuilder(waypoints, namespaces),
    opts.WithName("ServiceEntriesInfo")...)
```

Another clear example is in the Gateway API route handling at [`pilot/pkg/config/kube/gateway/route_collections.go`](https://github.com/istio/istio/blob/master/pilot/pkg/config/kube/gateway/route_collections.go), where one `HTTPRoute` produces multiple `AncestorBackend` objects.
