package main

import (
	"fmt"
	"sync"

	"istio.io/istio/pkg/kube"
	"istio.io/istio/pkg/kube/krt"
)

// Cluster represents a discovered remote Kubernetes cluster.
type Cluster struct {
	ID       string
	Endpoint string
	Ready    bool
}

func (c Cluster) ResourceName() string {
	return c.ID
}

func (c Cluster) Equals(other Cluster) bool {
	return c.ID == other.ID && c.Endpoint == other.Endpoint && c.Ready == other.Ready
}

// ClusterStore simulates an external cluster registry (non-krt state).
type ClusterStore struct {
	mu       sync.RWMutex
	clusters map[string]Cluster
	trigger  *krt.RecomputeTrigger
}

func NewClusterStore(stop <-chan struct{}) *ClusterStore {
	return &ClusterStore{
		clusters: make(map[string]Cluster),
		trigger:  krt.NewRecomputeTrigger(true, krt.WithStop(stop)),
	}
}

func (s *ClusterStore) AddCluster(c Cluster) {
	s.mu.Lock()
	s.clusters[c.ID] = c
	s.mu.Unlock()
	// Signal krt that external state has changed.
	s.trigger.TriggerRecomputation()
}

func (s *ClusterStore) RemoveCluster(id string) {
	s.mu.Lock()
	delete(s.clusters, id)
	s.mu.Unlock()
	s.trigger.TriggerRecomputation()
}

func (s *ClusterStore) AllClusters() []Cluster {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]Cluster, 0, len(s.clusters))
	for _, c := range s.clusters {
		result = append(result, c)
	}
	return result
}

func (s *ClusterStore) MarkDependant(ctx krt.HandlerContext) {
	s.trigger.MarkDependant(ctx)
}

func main() {
	fmt.Println("=== krt Demo: ManyFromNothing + RecomputeTrigger ===")
	fmt.Println()

	stop := make(chan struct{})
	defer close(stop)

	// Create the external cluster store.
	store := NewClusterStore(stop)

	// Create a ManyFromNothing collection.
	// This has no primary input — it reads from the external store.
	// MarkDependant registers the dependency so TriggerRecomputation causes re-evaluation.
	clusters := krt.NewManyFromNothing[Cluster](
		func(ctx krt.HandlerContext) []Cluster {
			store.MarkDependant(ctx)
			return store.AllClusters()
		},
		krt.WithName("Clusters"), krt.WithStop(stop),
	)

	// Watch for changes.
	clusters.Register(func(ev krt.Event[Cluster]) {
		if ev.New != nil {
			fmt.Printf("  [EVENT] Cluster added/updated: %s (endpoint: %s)\n",
				ev.New.ID, ev.New.Endpoint)
		}
		if ev.Old != nil && ev.New == nil {
			fmt.Printf("  [EVENT] Cluster removed: %s\n", ev.Old.ID)
		}
	})

	// Discover some clusters.
	fmt.Println("Discovering cluster 'us-east-1'...")
	store.AddCluster(Cluster{ID: "us-east-1", Endpoint: "https://us-east-1.example.com", Ready: true})

	fmt.Println("Discovering cluster 'eu-west-1'...")
	store.AddCluster(Cluster{ID: "eu-west-1", Endpoint: "https://eu-west-1.example.com", Ready: true})
	kube.WaitForCacheSync("discovering clusters", stop, func() bool {
		return len(clusters.List()) == 2
	})
	fmt.Println()

	fmt.Println("Known clusters:")
	for _, c := range clusters.List() {
		fmt.Printf("  %s -> %s (ready: %v)\n", c.ID, c.Endpoint, c.Ready)
	}
	fmt.Println()

	// Remove a cluster.
	fmt.Println("Removing cluster 'us-east-1'...")
	store.RemoveCluster("us-east-1")
	kube.WaitForCacheSync("removing us-east-1", stop, func() bool {
		return clusters.GetKey("us-east-1") == nil && len(clusters.List()) == 1
	})
	fmt.Println()

	fmt.Println("Final clusters:")
	for _, c := range clusters.List() {
		fmt.Printf("  %s -> %s (ready: %v)\n", c.ID, c.Endpoint, c.Ready)
	}
}
