# 1:1 Collections — `NewCollection`

## What is it?

`NewCollection` creates a **one-to-one** transformation between an input collection and an output collection. For every input object of type `I`, the transformation function produces exactly zero or one output object of type `O`.

```go
func NewCollection[I, O any](c Collection[I], hf TransformationSingle[I, O], opts ...CollectionOption) Collection[O]
```

The transformation function signature is:
```go
func(ctx krt.HandlerContext, input I) *O
```

Return `nil` to filter out an input (producing no output for that item). Call `ctx.DiscardResult` to essentially ignore the change and revert to previous output for that input (if it exists).

## Why use it?

`NewCollection` is the base building block for all transformations in KRT. It is ideal for the common case where each input object corresponds to at most one output object. Benefits include:
- **More efficient**: When a single input changes, only that one transformation is re-run (not all of them).
- **Simpler to write**: The transformation function only concerns itself with one input at a time.
- **Better for consumers**: Downstream collections can query, filter, and index individual output objects.

## Demo

This demo creates a static collection of `Pod` objects, then derives a `SimplePod` collection that extracts just the name and namespace. When a pod is added or updated, only that pod's `SimplePod` is recomputed.

```bash
go run main.go
```

## Istio Codebase Example

**File**: [`pilot/pkg/config/kube/gateway/controller.go`](https://github.com/istio/istio/blob/master/pilot/pkg/config/kube/gateway/controller.go)

In Istio's Gateway API controller, `NewCollection` transforms Kubernetes `Gateway` objects into Istio's internal `config.Config` representation:

```go
GatewayConfigs := krt.NewCollection(Gateways, func(ctx krt.HandlerContext, gw Gateway) *config.Config {
    // 1:1 transform: each Gateway becomes one config.Config
    // Uses Fetch internally to read dependent resources
    ...
}, opts.WithName("GatewayConfigs")...)
```

Each Gateway resource maps to exactly one Istio config object. When a single Gateway changes, only that one config is recomputed — not all Gateways.
