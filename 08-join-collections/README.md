# Join Collections — `JoinCollection`

## What is it?

`JoinCollection` merges multiple `Collection[T]` of the **same type** into a single unified `Collection[T]`. This is a union operation — all objects from all input collections appear in the output.

```go
func JoinCollection[T any](cs []Collection[T], opts ...CollectionOption) Collection[T]
```

Key behaviors:
- **Conflict resolution**: If the same key exists in multiple input collections, the item from the **first** collection in the list wins.
- **Event propagation**: Changes in any input collection are propagated to the joined collection.
- **`WithJoinUnchecked()`**: An optimization for when you know the input collections have **disjoint keys** (no overlaps). Skips conflict checking for better performance.

## Why use it?

Use `JoinCollection` when you have multiple sources of the same type of object and want to present them as a unified collection. Common patterns:
- Merging objects from multiple cluster sources
- Combining different object types that share a common interface (e.g., Services from Kubernetes + ServiceEntries)
- Aggregating workloads from different sources (pods, workload entries, etc.)

## Demo

This demo creates two separate collections of `Named` objects (simulating objects from two different clusters) and joins them into a single unified collection.

```bash
go run main.go
```

## Istio Codebase Example

**File**: [`pilot/pkg/serviceregistry/kube/controller/ambient/workloads.go`](https://github.com/istio/istio/blob/master/pilot/pkg/serviceregistry/kube/controller/ambient/workloads.go)

In Istio's ambient controller, workloads come from 5 different sources (Pods, WorkloadEntries, ServiceEntries, EndpointSlices, NetworkGateways). `JoinCollection` merges them into a single unified workload collection:

```go
Workloads := krt.JoinCollection(
    []krt.Collection[model.WorkloadInfo]{
        PodWorkloads,
        WorkloadEntryWorkloads,
        ServiceEntryWorkloads,
        EndpointSliceWorkloads,
        NetworkGatewayWorkloads,
    },
    append(opts.WithName("Workloads"), krt.WithJoinUnchecked())...)
```

`WithJoinUnchecked()` is used here because the different workload sources produce objects with disjoint keys — a Pod workload will never have the same key as a WorkloadEntry workload.

Similarly, services from Kubernetes `Service` objects and `ServiceEntry` objects are joined in [`pilot/pkg/serviceregistry/kube/controller/ambient/services.go`](https://github.com/istio/istio/blob/master/pilot/pkg/serviceregistry/kube/controller/ambient/services.go):

```go
allTypedServiceInfos := krt.JoinCollection([]krt.Collection[TypedServiceInfo]{
    ServicesInfo, ServiceEntriesInfo,
}, ...)
```
