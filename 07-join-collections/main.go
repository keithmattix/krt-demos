package main

import (
	"fmt"

	"istio.io/istio/pkg/kube"
	"istio.io/istio/pkg/kube/krt"
)

// Workload represents a workload from any source.
type Workload struct {
	Name      string
	Namespace string
	Source    string // "pod", "workload-entry", or "service-entry"
	IP        string
}

func (w Workload) ResourceName() string {
	return w.Namespace + "/" + w.Name
}

func (w Workload) Equals(other Workload) bool {
	return w.Name == other.Name && w.Namespace == other.Namespace &&
		w.Source == other.Source && w.IP == other.IP
}

func main() {
	fmt.Println("=== krt Demo: Join Collections (JoinCollection) ===")
	fmt.Println()

	stop := make(chan struct{})
	defer close(stop)
	opts := []krt.CollectionOption{krt.WithStop(stop)}

	// Create separate collections for different workload sources.
	// In Istio, these would come from different informers/transformations.
	podWorkloads := krt.NewStaticCollection[Workload](nil, nil,
		append(opts, krt.WithName("PodWorkloads"))...)
	workloadEntryWorkloads := krt.NewStaticCollection[Workload](nil, nil,
		append(opts, krt.WithName("WorkloadEntryWorkloads"))...)
	serviceEntryWorkloads := krt.NewStaticCollection[Workload](nil, nil,
		append(opts, krt.WithName("ServiceEntryWorkloads"))...)

	// Join all workload sources into a single unified collection.
	// WithJoinUnchecked is an optimization: we guarantee keys don't overlap
	// between collections (each source produces unique names).
	allWorkloads := krt.JoinCollection(
		[]krt.Collection[Workload]{
			podWorkloads,
			workloadEntryWorkloads,
			serviceEntryWorkloads,
		},
		append(opts, krt.WithName("AllWorkloads"), krt.WithJoinUnchecked())...,
	)

	// Watch the joined collection for changes from ANY source.
	allWorkloads.Register(func(ev krt.Event[Workload]) {
		if ev.New != nil {
			fmt.Printf("  [EVENT] Workload added/updated: %s (source: %s, ip: %s)\n",
				ev.New.ResourceName(), ev.New.Source, ev.New.IP)
		}
		if ev.Old != nil && ev.New == nil {
			fmt.Printf("  [EVENT] Workload deleted: %s\n", ev.Old.ResourceName())
		}
	})

	// Add workloads from different sources.
	fmt.Println("Adding pod workloads...")
	podWorkloads.UpdateObject(Workload{
		Name: "web-pod-abc", Namespace: "default", Source: "pod", IP: "10.0.0.1",
	})
	podWorkloads.UpdateObject(Workload{
		Name: "api-pod-def", Namespace: "default", Source: "pod", IP: "10.0.0.2",
	})

	fmt.Println("Adding workload entry workloads...")
	workloadEntryWorkloads.UpdateObject(Workload{
		Name: "legacy-vm-1", Namespace: "default", Source: "workload-entry", IP: "192.168.1.10",
	})

	fmt.Println("Adding service entry workloads...")
	serviceEntryWorkloads.UpdateObject(Workload{
		Name: "external-api", Namespace: "external", Source: "service-entry", IP: "203.0.113.1",
	})
	kube.WaitForCacheSync("adding workloads", stop, func() bool {
		return len(allWorkloads.List()) == 4
	})
	fmt.Println()

	// List all workloads — they come from a single unified collection.
	fmt.Println("All workloads (from joined collection):")
	for _, w := range allWorkloads.List() {
		fmt.Printf("  %-25s source=%-15s ip=%s\n", w.ResourceName(), w.Source, w.IP)
	}
	fmt.Println()

	// Update a workload in one source — change propagates through the join.
	fmt.Println("Updating VM workload IP...")
	workloadEntryWorkloads.UpdateObject(Workload{
		Name: "legacy-vm-1", Namespace: "default", Source: "workload-entry", IP: "192.168.1.99",
	})

	// Delete a workload from one source.
	fmt.Println("Deleting external-api service entry workload...")
	serviceEntryWorkloads.DeleteObject("external/external-api")
	kube.WaitForCacheSync("updating joined workloads", stop, func() bool {
		vm := allWorkloads.GetKey("default/legacy-vm-1")
		return vm != nil && vm.IP == "192.168.1.99" &&
			allWorkloads.GetKey("external/external-api") == nil &&
			len(allWorkloads.List()) == 3
	})
	fmt.Println()

	fmt.Println("Final workloads:")
	for _, w := range allWorkloads.List() {
		fmt.Printf("  %-25s source=%-15s ip=%s\n", w.ResourceName(), w.Source, w.IP)
	}
}
