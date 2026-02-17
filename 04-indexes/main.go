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
	NodeName  string
	Labels    map[string]string
}

func (p Pod) ResourceName() string {
	return p.Namespace + "/" + p.Name
}

func (p Pod) Equals(other Pod) bool {
	return p.Name == other.Name && p.Namespace == other.Namespace && p.NodeName == other.NodeName
}

func (p Pod) GetNamespace() string {
	return p.Namespace
}

// NodePodCount tracks how many pods are on a given node.
type NodePodCount struct {
	NodeName string
	Count    int
}

func (n NodePodCount) ResourceName() string {
	return n.NodeName
}

func (n NodePodCount) Equals(other NodePodCount) bool {
	return n.NodeName == other.NodeName && n.Count == other.Count
}

func main() {
	fmt.Println("=== krt Demo: Indexes (NewIndex + FilterIndex) ===")
	fmt.Println()

	stop := make(chan struct{})
	defer close(stop)
	opts := []krt.CollectionOption{krt.WithStop(stop)}

	// Create a static collection of Pods.
	pods := krt.NewStaticCollection[Pod](nil, nil, append(opts, krt.WithName("Pods"))...)

	// Create an index by namespace.
	podsByNamespace := krt.NewNamespaceIndex[Pod](pods)

	// Create a custom index by node name.
	podsByNode := krt.NewIndex[string, Pod](pods, "byNode", func(p Pod) []string {
		return []string{p.NodeName}
	})

	// Add some pods across namespaces and nodes.
	fmt.Println("Adding pods...")
	pods.UpdateObject(Pod{Name: "web-1", Namespace: "default", NodeName: "node-a"})
	pods.UpdateObject(Pod{Name: "web-2", Namespace: "default", NodeName: "node-b"})
	pods.UpdateObject(Pod{Name: "api-1", Namespace: "default", NodeName: "node-a"})
	pods.UpdateObject(Pod{Name: "db-1", Namespace: "database", NodeName: "node-a"})
	pods.UpdateObject(Pod{Name: "db-2", Namespace: "database", NodeName: "node-b"})
	pods.UpdateObject(Pod{Name: "cache-1", Namespace: "cache", NodeName: "node-c"})
	kube.WaitForCacheSync("adding pods", stop, func() bool {
		return len(pods.List()) == 6
	})
	fmt.Println()

	// Direct index lookup — no dependency tracking, just fast O(1) lookup.
	fmt.Println("--- Direct Index Lookup ---")
	fmt.Println("Pods in 'default' namespace:")
	for _, p := range podsByNamespace.Lookup("default") {
		fmt.Printf("  %s (node: %s)\n", p.ResourceName(), p.NodeName)
	}

	fmt.Println("Pods on 'node-a':")
	for _, p := range podsByNode.Lookup("node-a") {
		fmt.Printf("  %s (ns: %s)\n", p.ResourceName(), p.Namespace)
	}
	fmt.Println()

	// Using FilterIndex inside a derived collection — with dependency tracking.
	fmt.Println("--- FilterIndex in Derived Collection ---")

	// Create a static collection of node names to drive the transformation.
	nodes := krt.NewStaticCollection[string](nil, nil, append(opts, krt.WithName("Nodes"))...)
	nodes.UpdateObject("node-a")
	nodes.UpdateObject("node-b")
	nodes.UpdateObject("node-c")

	// For each node, use FilterIndex to efficiently find its pods.
	nodePodCounts := krt.NewCollection[string, NodePodCount](
		nodes,
		func(ctx krt.HandlerContext, nodeName string) *NodePodCount {
			// FilterIndex efficiently queries the index instead of scanning all pods.
			nodePods := krt.Fetch(ctx, pods, krt.FilterIndex(podsByNode, nodeName))
			return &NodePodCount{
				NodeName: nodeName,
				Count:    len(nodePods),
			}
		},
		append(opts, krt.WithName("NodePodCounts"))...,
	)
	kube.WaitForCacheSync("creating node pod counts", stop, func() bool {
		if len(nodePodCounts.List()) != 3 {
			return false
		}
		return nodePodCounts.GetKey("node-a") != nil &&
			nodePodCounts.GetKey("node-b") != nil &&
			nodePodCounts.GetKey("node-c") != nil
	})

	fmt.Println("Pod counts per node:")
	for _, npc := range nodePodCounts.List() {
		fmt.Printf("  %s: %d pods\n", npc.NodeName, npc.Count)
	}
	fmt.Println()

	// Add a pod and see the count update.
	fmt.Println("Adding pod 'web-3' to node-c...")
	pods.UpdateObject(Pod{Name: "web-3", Namespace: "default", NodeName: "node-c"})
	kube.WaitForCacheSync("adding web-3", stop, func() bool {
		npc := nodePodCounts.GetKey("node-c")
		return npc != nil && npc.Count == 2
	})

	fmt.Println("Updated pod counts:")
	for _, npc := range nodePodCounts.List() {
		fmt.Printf("  %s: %d pods\n", npc.NodeName, npc.Count)
	}
}
