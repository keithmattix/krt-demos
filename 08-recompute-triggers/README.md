# Recompute Triggers — `RecomputeTrigger`

## What is it?

`RecomputeTrigger` is an **escape hatch** that allows krt transformations to depend on external state that isn't managed by krt. Normally, all dependencies are tracked through `krt.Fetch`, which automatically detects changes. But when state lives outside krt, you need a way to manually signal "something changed, please recompute."

```go
func NewRecomputeTrigger(startSynced bool, opts ...CollectionOption) *RecomputeTrigger
```

Key methods:
- `MarkDependant(ctx HandlerContext)` — called inside a transformation to register a dependency on this trigger
- `TriggerRecomputation()` — called externally when the state has changed, causing all dependent transformations to re-run
- `MarkSynced()` — signals that initial state is ready (blocks dependent collections until called)

There's also `RecomputeProtected[T]` which wraps a value with a trigger, ensuring data access always registers a dependency:

```go
func NewRecomputeProtected[T any](initialData T, startSynced bool, opts ...CollectionOption) RecomputeProtected[T]
```

## Why use it?

Use `RecomputeTrigger` when you have state that:
- Comes from a non-krt source (external API, in-memory cache, etc.)
- Changes independently of any krt collection
- Needs to trigger recomputation of krt-managed collections

**Important**: This is a temporary escape hatch. Ideally, all state should flow through krt collections. `RecomputeTrigger` exists for cases where that's not yet feasible.

## Demo

This demo shows a cluster registry that lives outside krt. When clusters are added/removed, `TriggerRecomputation()` is called, causing a `NewManyFromNothing` collection to re-evaluate and produce updated cluster information.

```bash
go run main.go
```

## Istio Codebase Example

**File**: [`pilot/pkg/serviceregistry/kube/controller/ambient/multicluster/clusterstore.go`](https://github.com/istio/istio/blob/master/pilot/pkg/serviceregistry/kube/controller/ambient/multicluster/clusterstore.go)

Istio's multicluster `ClusterStore` embeds a `RecomputeTrigger`:

```go
type ClusterStore struct {
    *krt.RecomputeTrigger
    // ... cluster state ...
}

func NewClustersStore() *ClusterStore {
    return &ClusterStore{
        RecomputeTrigger: krt.NewRecomputeTrigger(false),
    }
}
```

When clusters are added or removed, the store calls `TriggerRecomputation()`:

```go
func (c *ClusterStore) Store(secretName string, clusterID cluster.ID, cl *Cluster) {
    // ... store the cluster ...
    c.TriggerRecomputation()
}

func (c *ClusterStore) Delete(secretName string, clusterID cluster.ID) {
    // ... delete the cluster ...
    c.TriggerRecomputation()
}
```

The dependent collection (in `remotesecrets.go`) registers itself via `MarkDependant`:

```go
Clusters := krt.NewManyFromNothing(func(ctx krt.HandlerContext) []*multicluster.Cluster {
    a.cs.MarkDependant(ctx) // Register dependency
    return a.cs.AllReady()  // Read external state
}, ...)
```
