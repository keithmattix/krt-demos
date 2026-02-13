package main

import (
	"fmt"
	"sync"

	"istio.io/istio/pkg/kube/krt"
)

// Cluster represents a remote Kubernetes cluster.
type Cluster struct {
	ID       string
	Endpoint string
}

func (c Cluster) ResourceName() string {
	return c.ID
}

func (c Cluster) Equals(other Cluster) bool {
	return c.ID == other.ID && c.Endpoint == other.Endpoint
}

// ClusterInfo is derived from Cluster with additional metadata.
type ClusterInfo struct {
	ID       string
	Endpoint string
	Region   string
}

func (c ClusterInfo) ResourceName() string {
	return c.ID
}

func (c ClusterInfo) Equals(other ClusterInfo) bool {
	return c.ID == other.ID && c.Endpoint == other.Endpoint && c.Region == other.Region
}

// ExternalClusterRegistry manages cluster state outside of krt.
type ExternalClusterRegistry struct {
	mu       sync.RWMutex
	clusters map[string]Cluster
	trigger  *krt.RecomputeTrigger
}

func NewExternalClusterRegistry(stop <-chan struct{}) *ExternalClusterRegistry {
	return &ExternalClusterRegistry{
		clusters: make(map[string]Cluster),
		trigger:  krt.NewRecomputeTrigger(true, krt.WithStop(stop)),
	}
}

func (r *ExternalClusterRegistry) Add(c Cluster) {
	r.mu.Lock()
	r.clusters[c.ID] = c
	r.mu.Unlock()
	// Notify krt that data has changed.
	r.trigger.TriggerRecomputation()
}

func (r *ExternalClusterRegistry) Remove(id string) {
	r.mu.Lock()
	delete(r.clusters, id)
	r.mu.Unlock()
	r.trigger.TriggerRecomputation()
}

func (r *ExternalClusterRegistry) List() []Cluster {
	r.mu.RLock()
	defer r.mu.RUnlock()
	result := make([]Cluster, 0, len(r.clusters))
	for _, c := range r.clusters {
		result = append(result, c)
	}
	return result
}

func (r *ExternalClusterRegistry) MarkDependant(ctx krt.HandlerContext) {
	r.trigger.MarkDependant(ctx)
}

func regionFromEndpoint(endpoint string) string {
	switch {
	case len(endpoint) > 20:
		return "us-east"
	default:
		return "unknown"
	}
}

func main() {
	fmt.Println("=== krt Demo: RecomputeTrigger ===")
	fmt.Println()
	fmt.Println("RecomputeTrigger is an escape hatch for depending on external state.")
	fmt.Println("It lets you manually signal 'data changed, please recompute'.")
	fmt.Println()

	stop := make(chan struct{})
	defer close(stop)

	registry := NewExternalClusterRegistry(stop)

	// Create a ManyFromNothing collection that reads from the registry.
	clusters := krt.NewManyFromNothing[Cluster](
		func(ctx krt.HandlerContext) []Cluster {
			// MarkDependant registers this transformation as depending on the trigger.
			// When TriggerRecomputation() is called, this function will be re-invoked.
			registry.MarkDependant(ctx)
			return registry.List()
		},
		krt.WithName("Clusters"), krt.WithStop(stop),
	)

	// Build a derived collection on top — to show the chain works.
	clusterInfos := krt.NewCollection[Cluster, ClusterInfo](
		clusters,
		func(ctx krt.HandlerContext, c Cluster) *ClusterInfo {
			return &ClusterInfo{
				ID:       c.ID,
				Endpoint: c.Endpoint,
				Region:   regionFromEndpoint(c.Endpoint),
			}
		},
		krt.WithName("ClusterInfos"), krt.WithStop(stop),
	)

	clusterInfos.Register(func(ev krt.Event[ClusterInfo]) {
		if ev.New != nil {
			fmt.Printf("  [EVENT] ClusterInfo: %s (region: %s)\n", ev.New.ID, ev.New.Region)
		}
		if ev.Old != nil && ev.New == nil {
			fmt.Printf("  [EVENT] ClusterInfo removed: %s\n", ev.Old.ID)
		}
	})

	// Add clusters to the external registry.
	fmt.Println("Adding cluster 'prod-us-east'...")
	registry.Add(Cluster{ID: "prod-us-east", Endpoint: "https://prod-us-east.example.com"})

	fmt.Println("Adding cluster 'prod-eu-west'...")
	registry.Add(Cluster{ID: "prod-eu-west", Endpoint: "https://prod-eu-west.example.com"})
	fmt.Println()

	fmt.Println("ClusterInfos:")
	for _, ci := range clusterInfos.List() {
		fmt.Printf("  %s -> endpoint: %s, region: %s\n", ci.ID, ci.Endpoint, ci.Region)
	}
	fmt.Println()

	// Remove a cluster.
	fmt.Println("Removing cluster 'prod-us-east'...")
	registry.Remove("prod-us-east")
	fmt.Println()

	fmt.Println("Final ClusterInfos:")
	for _, ci := range clusterInfos.List() {
		fmt.Printf("  %s -> endpoint: %s, region: %s\n", ci.ID, ci.Endpoint, ci.Region)
	}
}
