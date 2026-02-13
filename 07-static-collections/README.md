# Static Collections — `NewStatic` / `NewStaticCollection`

## What is it?

Static collections are **manually managed** collections where you explicitly add, update, and remove objects. Unlike derived collections (which are computed from transformations), static collections are the **entry points** of a krt dependency graph.

### `NewStatic` — Static Singleton

Creates a singleton (single-value) collection that you can manually `Set`:

```go
func NewStatic[T any](initial *T, startSynced bool, opts ...CollectionOption) StaticSingleton[T]
```

The `StaticSingleton` interface adds:
- `Set(*T)` — update the value
- `MarkSynced()` — signal that initial state is ready
- `AsCollection()` — convert to a `Collection[T]` for use with `Fetch`

### `NewStaticCollection` — Static Multi-Object Collection

Creates a collection of multiple objects that you can manually manage:

```go
func NewStaticCollection[T any](synced Syncer, vals []T, opts ...CollectionOption) StaticCollection[T]
```

The `StaticCollection` provides:
- `UpdateObject(obj T)` — add or update an object
- `DeleteObject(key string)` — remove an object by key
- `Reset(newState []T)` — replace entire state atomically

## Why use it?

Static collections are the **inputs** to your krt graph. They're used for:
- Wrapping external data sources that aren't Kubernetes informers
- Testing (providing mock data to transformations)
- Configuration that changes infrequently
- Bridging between non-krt systems and krt pipelines

## Demo

This demo creates a static singleton for global configuration and a static collection of named objects. It shows how updating these collections triggers downstream recomputation.

```bash
go run main.go
```

## Istio Codebase Example

**File**: [`pilot/pkg/config/kube/gateway/controller.go`](https://github.com/istio/istio/blob/master/pilot/pkg/config/kube/gateway/controller.go)

In Istio's Gateway API controller, `NewStaticCollection` is used to create empty placeholder collections when certain CRDs are not installed:

```go
inputs.TCPRoutes = krt.NewStaticCollection[*gatewayalpha.TCPRoute](nil, nil,
    opts.WithName("disable/TCPRoutes")...)
```

This allows the rest of the controller logic to work uniformly — it can `Fetch` from TCPRoutes regardless of whether the CRD is installed. If the CRD isn't present, the collection is simply empty.

Static collections are also used extensively in krt's own test infrastructure via [`krttest.GetMockCollection`](https://github.com/istio/istio/blob/master/pkg/kube/krt/krttest/helpers.go), which creates `NewStaticCollection` instances from test fixtures.
