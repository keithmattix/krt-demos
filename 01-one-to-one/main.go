package main

import (
	"fmt"

	"istio.io/istio/pkg/kube"
	"istio.io/istio/pkg/kube/krt"
)

// Pod represents a simplified Kubernetes Pod.
type Pod struct {
	Name      string
	Namespace string
	IP        string
	NodeName  string
	Labels    map[string]string
}

func (p Pod) ResourceName() string {
	return p.Namespace + "/" + p.Name
}

func (p Pod) Equals(other Pod) bool {
	return p.Name == other.Name && p.Namespace == other.Namespace &&
		p.IP == other.IP && p.NodeName == other.NodeName
}

// SimplePod is the derived output — just the fields we care about.
type SimplePod struct {
	Name      string
	Namespace string
	IP        string
}

func (s SimplePod) ResourceName() string {
	return s.Namespace + "/" + s.Name
}

func (s SimplePod) Equals(other SimplePod) bool {
	return s.Name == other.Name && s.Namespace == other.Namespace && s.IP == other.IP
}

func main() {
	fmt.Println("=== krt Demo: 1:1 Collection (NewCollection) ===")
	fmt.Println()

	stop := make(chan struct{})
	defer close(stop)

	// Create a static collection of Pods (simulating a Kubernetes informer).
	pods := krt.NewStaticCollection[Pod](nil, nil, krt.WithName("Pods"), krt.WithStop(stop))

	// Derive a 1:1 collection: each Pod becomes a SimplePod.
	// Only name, namespace, and IP are kept.
	simplePods := krt.NewCollection[Pod, SimplePod](
		pods,
		func(ctx krt.HandlerContext, pod Pod) *SimplePod {
			return &SimplePod{
				Name:      pod.Name,
				Namespace: pod.Namespace,
				IP:        pod.IP,
			}
		},
		krt.WithName("SimplePods"), krt.WithStop(stop),
	)

	// Register an event handler to see changes propagate.
	simplePods.Register(func(ev krt.Event[SimplePod]) {
		if ev.New != nil {
			fmt.Printf("  [EVENT] SimplePod added/updated: %s (IP: %s)\n", ev.New.ResourceName(), ev.New.IP)
		}
		if ev.Old != nil && ev.New == nil {
			fmt.Printf("  [EVENT] SimplePod deleted: %s\n", ev.Old.ResourceName())
		}
	})

	// Add some pods to the static collection.
	fmt.Println("Adding pods...")
	pods.UpdateObject(Pod{Name: "web-abc", Namespace: "default", IP: "10.0.0.1", NodeName: "node-1"})
	pods.UpdateObject(Pod{Name: "api-def", Namespace: "default", IP: "10.0.0.2", NodeName: "node-2"})
	pods.UpdateObject(Pod{Name: "db-ghi", Namespace: "database", IP: "10.0.1.1", NodeName: "node-1"})
	fmt.Println()
	// Wait for the derived collection to reflect the new source pods.
	kube.WaitForCacheSync("adding source pods", stop, func() bool {
		return len(simplePods.List()) == 3
	})

	// List the derived SimplePods.
	fmt.Println("SimplePods in collection:")
	for _, sp := range simplePods.List() {
		fmt.Printf("  %s -> IP: %s\n", sp.ResourceName(), sp.IP)
	}
	fmt.Println()

	// Update a pod's IP — only that SimplePod is recomputed.
	fmt.Println("Updating pod web-abc IP to 10.0.0.99...")
	pods.UpdateObject(Pod{Name: "web-abc", Namespace: "default", IP: "10.0.0.99", NodeName: "node-1"})
	kube.WaitForCacheSync("updating web-abc", stop, func() bool {
		sp := simplePods.GetKey("default/web-abc")
		return sp != nil && sp.IP == "10.0.0.99"
	})
	// Fetch by key.
	if sp := simplePods.GetKey("default/web-abc"); sp != nil {
		fmt.Printf("Fetched by key: %s -> IP: %s\n", sp.ResourceName(), sp.IP)
	}
	fmt.Println()

	// Delete a pod.
	fmt.Println("Deleting pod api-def...")
	pods.DeleteObject("default/api-def")
	kube.WaitForCacheSync("deleting api-def", stop, func() bool {
		return simplePods.GetKey("default/api-def") == nil
	})
	fmt.Println()

	fmt.Println("Final SimplePods:")
	for _, sp := range simplePods.List() {
		fmt.Printf("  %s -> IP: %s\n", sp.ResourceName(), sp.IP)
	}
}
