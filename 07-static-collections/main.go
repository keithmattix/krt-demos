package main

import (
	"fmt"

	"istio.io/istio/pkg/kube/krt"
	"istio.io/istio/pkg/ptr"
)

// Config represents global configuration.
type Config struct {
	LogLevel    string
	MaxReplicas int
}

func (c Config) ResourceName() string {
	return "global"
}

func (c Config) Equals(other Config) bool {
	return c.LogLevel == other.LogLevel && c.MaxReplicas == other.MaxReplicas
}

// Named is a simple named object for the static collection demo.
type Named struct {
	Name      string
	Namespace string
	Value     string
}

func (n Named) ResourceName() string {
	return n.Namespace + "/" + n.Name
}

func (n Named) Equals(other Named) bool {
	return n.Name == other.Name && n.Namespace == other.Namespace && n.Value == other.Value
}

func main() {
	fmt.Println("=== krt Demo: Static Collections ===")
	fmt.Println()

	stop := make(chan struct{})
	defer close(stop)
	opts := []krt.CollectionOption{krt.WithStop(stop)}

	// --- NewStatic: Static Singleton ---
	fmt.Println("--- Static Singleton (NewStatic) ---")

	// Create a static singleton with initial config.
	configSingleton := krt.NewStatic[Config](
		ptr.Of(Config{LogLevel: "info", MaxReplicas: 3}),
		true, // start synced
		append(opts, krt.WithName("GlobalConfig"))...,
	)

	// Use AsCollection() to make it fetchable from transformations.
	configCollection := configSingleton.AsCollection()

	fmt.Printf("Initial config: %+v\n", *configSingleton.Get())

	// Register a handler to observe changes.
	configCollection.Register(func(ev krt.Event[Config]) {
		if ev.New != nil {
			fmt.Printf("  [EVENT] Config updated: LogLevel=%s, MaxReplicas=%d\n",
				ev.New.LogLevel, ev.New.MaxReplicas)
		}
	})

	// Update the singleton.
	fmt.Println("Updating config: LogLevel=debug, MaxReplicas=5...")
	configSingleton.Set(ptr.Of(Config{LogLevel: "debug", MaxReplicas: 5}))
	fmt.Printf("Updated config: %+v\n", *configSingleton.Get())
	fmt.Println()

	// --- NewStaticCollection: Multi-Object Static Collection ---
	fmt.Println("--- Static Collection (NewStaticCollection) ---")

	// Create a static collection with initial objects.
	items := krt.NewStaticCollection[Named](nil, []Named{
		{Name: "item-a", Namespace: "ns1", Value: "alpha"},
		{Name: "item-b", Namespace: "ns1", Value: "beta"},
	}, append(opts, krt.WithName("Items"))...)

	items.Register(func(ev krt.Event[Named]) {
		if ev.New != nil {
			fmt.Printf("  [EVENT] Item added/updated: %s = %s\n", ev.New.ResourceName(), ev.New.Value)
		}
		if ev.Old != nil && ev.New == nil {
			fmt.Printf("  [EVENT] Item deleted: %s\n", ev.Old.ResourceName())
		}
	})

	fmt.Println("Initial items:")
	for _, item := range items.List() {
		fmt.Printf("  %s = %s\n", item.ResourceName(), item.Value)
	}
	fmt.Println()

	// Add a new item.
	fmt.Println("Adding item-c...")
	items.UpdateObject(Named{Name: "item-c", Namespace: "ns2", Value: "gamma"})

	// Update an existing item.
	fmt.Println("Updating item-a value to 'ALPHA'...")
	items.UpdateObject(Named{Name: "item-a", Namespace: "ns1", Value: "ALPHA"})

	// Delete an item.
	fmt.Println("Deleting item-b...")
	items.DeleteObject("ns1/item-b")
	fmt.Println()

	fmt.Println("Final items:")
	for _, item := range items.List() {
		fmt.Printf("  %s = %s\n", item.ResourceName(), item.Value)
	}
	fmt.Println()

	// --- Using static collections in derived collections ---
	fmt.Println("--- Static as Input to Derived Collections ---")

	// A derived collection that depends on both the config singleton and items.
	type Summary struct {
		ItemCount int
		LogLevel  string
	}

	summary := krt.NewSingleton[Summary](func(ctx krt.HandlerContext) *Summary {
		cfg := krt.FetchOne(ctx, configCollection)
		allItems := krt.Fetch(ctx, items)
		if cfg == nil {
			return nil
		}
		return &Summary{
			ItemCount: len(allItems),
			LogLevel:  cfg.LogLevel,
		}
	}, append(opts, krt.WithName("Summary"))...)

	if s := summary.Get(); s != nil {
		fmt.Printf("Summary: %d items, log level: %s\n", s.ItemCount, s.LogLevel)
	}
}
