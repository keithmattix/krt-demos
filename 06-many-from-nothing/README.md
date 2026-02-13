# ManyFromNothing Collections — `NewManyFromNothing`

## What is it?

`NewManyFromNothing` creates a collection that has **no primary input dependency**. Instead of transforming objects from another collection, it generates objects from scratch, typically by reading external state.

```go
func NewManyFromNothing[O any](hf TransformationEmptyToMulti[O], opts ...CollectionOption) Collection[O]
```

The transformation function signature is:
```go
func(ctx krt.HandlerContext) []O
```

Since there's no primary input to trigger recomputation, `NewManyFromNothing` is almost always paired with a `RecomputeTrigger` (via `MarkDependant`) to manually signal when the collection should be recomputed.

## Why use it?

Use `NewManyFromNothing` when your data source is **not** a krt Collection — for example:
- Data from an external API or database
- State managed by a non-krt component
- Aggregated data that doesn't naturally map from a single input

The `RecomputeTrigger` provides the "push" mechanism to tell krt when to re-run the transformation.

## Demo

This demo simulates a cluster discovery system. A `RecomputeTrigger` is used to signal when new clusters are discovered, and `NewManyFromNothing` generates `Cluster` objects from an external store.

```bash
go run main.go
```

## Istio Codebase Example

**File**: [`pilot/pkg/serviceregistry/kube/controller/ambient/remotesecrets.go`](https://github.com/istio/istio/blob/master/pilot/pkg/serviceregistry/kube/controller/ambient/remotesecrets.go)

In Istio's multicluster support, remote clusters are discovered through Kubernetes secrets. Since the cluster store is managed outside of krt, `NewManyFromNothing` with a `RecomputeTrigger` is used:

```go
Clusters := krt.NewManyFromNothing(func(ctx krt.HandlerContext) []*multicluster.Cluster {
    a.cs.MarkDependant(ctx) // Register dependency on the RecomputeTrigger
    remoteClustersBySecretThenID := a.cs.AllReady()
    var remoteClusters []*multicluster.Cluster
    for _, clusters := range remoteClustersBySecretThenID {
        for _, cluster := range clusters {
            remoteClusters = append(remoteClusters, cluster)
        }
    }
    return remoteClusters
}, opts.WithName("RemoteClusters")...)
```

When a new cluster secret is added/removed, `TriggerRecomputation()` is called on the `ClusterStore`, which causes this collection to re-evaluate and produce the updated list of clusters.
