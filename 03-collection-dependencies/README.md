# Collection Dependencies — `Fetch`

## What is it?

`Fetch` is how transformations declare dependencies on other collections. When you call `krt.Fetch(ctx, otherCollection)` inside a transformation function, it:

1. **Queries** the other collection for matching objects
2. **Registers a dependency** so the transformation is automatically re-run when those objects change

```go
func Fetch[T any](ctx HandlerContext, c Collection[T], opts ...FetchOption) []T
func FetchOne[T any](ctx HandlerContext, c Collection[T], opts ...FetchOption) *T
```

Available filters for Fetch:
- `FilterKey(key)` — fetch by exact key
- `FilterObjectName(name)` — fetch by namespaced name
- `FilterLabel(labels)` — fetch objects matching labels
- `FilterSelects(labels)` — fetch objects whose selector matches labels
- `FilterIndex(index, key)` — fetch using a pre-built index
- `FilterGeneric(func)` — arbitrary filter function

## Why use it?

Fetch is what makes krt **reactive**. Instead of manually wiring up event handlers between controllers, you simply `Fetch` the data you need, and the framework handles the rest. If the fetched data changes, your transformation is re-invoked automatically.

## Demo

This demo shows a collection of `Service` objects and a collection of `Endpoint` objects. A derived `ServiceWithEndpoints` collection uses `Fetch` to look up endpoints for each service, creating a dependency chain: when an endpoint changes, the affected `ServiceWithEndpoints` is recomputed.

```bash
go run main.go
```

## Istio Codebase Example

**File**: [`pilot/pkg/config/kube/ingress/ingress.go`](https://github.com/istio/istio/blob/master/pilot/pkg/config/kube/ingress/ingress.go)

In Istio's Ingress controller, a single transformation uses multiple `Fetch` calls to pull in dependent resources:

```go
krt.NewManyCollection(ingresses, func(ctx krt.HandlerContext, i *knetworking.Ingress) []config.Config {
    // Fetch the IngressClass if referenced
    c := krt.FetchOne(ctx, ingressClass, krt.FilterKey(*i.Spec.IngressClassName))

    // Fetch the mesh config singleton
    mesh := krt.FetchOne(ctx, meshConfig.AsCollection())

    // Fetch pods matching a label selector, filtered by namespace index
    igPods := krt.Fetch(ctx, pods,
        krt.FilterLabel(igSelector),
        krt.FilterIndex(podsByNamespace, IngressNamespace),
    )
    ...
})
```

Each `Fetch`/`FetchOne` call creates a dependency — if any of those resources change, the ingress transformation is automatically re-evaluated.
