package main

import (
	"fmt"
	"strings"

	"istio.io/istio/pkg/kube"
	"istio.io/istio/pkg/kube/controllers"
	"istio.io/istio/pkg/kube/krt"
)

// Route represents a simplified Gateway API HTTPRoute.
type Route struct {
	Name      string
	Namespace string
	Hostname  string
	Backend   string
}

func (r Route) ResourceName() string {
	return r.Namespace + "/" + r.Name
}

func (r Route) Equals(other Route) bool {
	return r.Name == other.Name && r.Namespace == other.Namespace &&
		r.Hostname == other.Hostname && r.Backend == other.Backend
}

// RouteConfig is the derived xDS-like config pushed to proxies.
type RouteConfig struct {
	Name     string
	Hostname string
	Cluster  string
}

func (r RouteConfig) ResourceName() string {
	return r.Name
}

func (r RouteConfig) Equals(other RouteConfig) bool {
	return r.Name == other.Name && r.Hostname == other.Hostname && r.Cluster == other.Cluster
}

// Simulated XDS server that receives pushes.
type FakeXDSServer struct {
	pushCount int
}

func (x *FakeXDSServer) Push(keys []string) {
	x.pushCount++
	fmt.Printf("  [XDS PUSH #%d] Configs updated: %v\n", x.pushCount, keys)
}

func main() {
	fmt.Println("=== krt Demo: Event Handling (Register / RegisterBatch) ===")
	fmt.Println()

	stop := make(chan struct{})
	defer close(stop)
	opts := []krt.CollectionOption{krt.WithStop(stop)}

	// --- Source collection ---
	routes := krt.NewStaticCollection[Route](nil, nil, append(opts, krt.WithName("Routes"))...)

	// --- Derived collection: Route -> RouteConfig ---
	routeConfigs := krt.NewCollection[Route, RouteConfig](
		routes,
		func(ctx krt.HandlerContext, r Route) *RouteConfig {
			return &RouteConfig{
				Name:     r.Namespace + "/" + r.Name,
				Hostname: r.Hostname,
				Cluster:  fmt.Sprintf("outbound|80||%s.%s.svc.cluster.local", r.Backend, r.Namespace),
			}
		},
		append(opts, krt.WithName("RouteConfigs"))...,
	)

	// --- Register: single event handler (e.g., logging/status) ---
	fmt.Println("--- Register (single event handler) ---")
	fmt.Println("Registering a per-event handler for logging...")
	fmt.Println()

	routeConfigs.Register(func(ev krt.Event[RouteConfig]) {
		switch ev.Event {
		case controllers.EventAdd:
			fmt.Printf("  [LOG] RouteConfig ADDED: %s -> host=%s, cluster=%s\n",
				ev.New.Name, ev.New.Hostname, ev.New.Cluster)
		case controllers.EventUpdate:
			fmt.Printf("  [LOG] RouteConfig UPDATED: %s (host: %s -> %s)\n",
				ev.New.Name, ev.Old.Hostname, ev.New.Hostname)
		case controllers.EventDelete:
			fmt.Printf("  [LOG] RouteConfig DELETED: %s\n", ev.Old.Name)
		}
	})

	// --- RegisterBatch: batch event handler (e.g., XDS push) ---
	fmt.Println("--- RegisterBatch (batch event handler) ---")
	fmt.Println("Registering a batch handler simulating XDS push...")
	fmt.Println()

	xds := &FakeXDSServer{}

	// RegisterBatch with runExistingState=false means we only get notified
	// of future changes, not the current state. This is the pattern Istio
	// uses for XDS pushes.
	routeConfigs.RegisterBatch(func(events []krt.Event[RouteConfig]) {
		keys := make([]string, 0, len(events))
		for _, ev := range events {
			latest := ev.Latest()
			keys = append(keys, latest.Name)
		}
		xds.Push(keys)
	}, false)

	// --- Add routes and observe events ---
	fmt.Println("Adding route 'web-route'...")
	routes.UpdateObject(Route{
		Name: "web-route", Namespace: "default",
		Hostname: "web.example.com", Backend: "web-svc",
	})

	fmt.Println("Adding route 'api-route'...")
	routes.UpdateObject(Route{
		Name: "api-route", Namespace: "default",
		Hostname: "api.example.com", Backend: "api-svc",
	})
	fmt.Println()

	// --- Update a route (changes hostname) ---
	fmt.Println("Updating 'web-route' hostname to 'www.example.com'...")
	routes.UpdateObject(Route{
		Name: "web-route", Namespace: "default",
		Hostname: "www.example.com", Backend: "web-svc",
	})
	fmt.Println()

	// --- Delete a route ---
	fmt.Println("Deleting 'api-route'...")
	routes.DeleteObject("default/api-route")
	kube.WaitForCacheSync("deleting api-route", stop, func() bool {
		return routeConfigs.GetKey("default/api-route") == nil && len(routeConfigs.List()) == 1
	})
	fmt.Println()

	// --- RegisterBatch with runExistingState=true ---
	fmt.Println("--- RegisterBatch with runExistingState=true ---")
	fmt.Println("Registering a NEW batch handler that receives existing state...")
	fmt.Println()
	kube.WaitForCacheSync("sync before existing-state batch", stop, func() bool {
		return routeConfigs.GetKey("default/web-route") != nil &&
			routeConfigs.GetKey("default/api-route") == nil
	})

	routeConfigs.RegisterBatch(func(events []krt.Event[RouteConfig]) {
		names := make([]string, 0, len(events))
		for _, ev := range events {
			names = append(names, ev.Latest().Name)
		}
		fmt.Printf("  [SYNC HANDLER] Received %d events: %s\n",
			len(events), strings.Join(names, ", "))
	}, true) // true = send all existing state immediately

	// --- Event[T] helper methods ---
	fmt.Println()
	fmt.Println("--- Event[T] Helper Methods ---")
	routes.Register(func(ev krt.Event[Route]) {
		// Items() returns both Old and New if present
		items := ev.Items()
		fmt.Printf("  ev.Items() returned %d item(s)\n", len(items))

		// Latest() returns New for add/update, Old for delete
		latest := ev.Latest()
		fmt.Printf("  ev.Latest() = %s\n", latest.ResourceName())
	})

	fmt.Println("Adding 'demo-route' to show helper methods...")
	routes.UpdateObject(Route{
		Name: "demo-route", Namespace: "test",
		Hostname: "demo.example.com", Backend: "demo-svc",
	})
	fmt.Println()
	kube.WaitForCacheSync("waiting for xds pushes", stop, func() bool {
		return xds.pushCount > 0
	})

	fmt.Printf("Total XDS pushes: %d\n", xds.pushCount)
}
