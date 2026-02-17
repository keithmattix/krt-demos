package main

import (
	"fmt"
	"strings"

	"istio.io/istio/pkg/kube"
	"istio.io/istio/pkg/kube/krt"
)

// Service represents a simplified Kubernetes Service.
type Service struct {
	Name      string
	Namespace string
	Selector  map[string]string
}

func (s Service) ResourceName() string {
	return s.Namespace + "/" + s.Name
}

func (s Service) Equals(other Service) bool {
	return s.Name == other.Name && s.Namespace == other.Namespace
}

// Endpoint represents a pod backing a service.
type Endpoint struct {
	Name      string
	Namespace string
	IP        string
	Labels    map[string]string
}

func (e Endpoint) ResourceName() string {
	return e.Namespace + "/" + e.Name
}

func (e Endpoint) Equals(other Endpoint) bool {
	return e.Name == other.Name && e.Namespace == other.Namespace && e.IP == other.IP
}

func (e Endpoint) GetLabels() map[string]string {
	return e.Labels
}

// ServiceWithEndpoints is the derived type: a service plus its matching endpoints.
type ServiceWithEndpoints struct {
	ServiceName   string
	Namespace     string
	EndpointNames []string
	EndpointIPs   []string
}

func (s ServiceWithEndpoints) ResourceName() string {
	return s.Namespace + "/" + s.ServiceName
}

func (s ServiceWithEndpoints) Equals(other ServiceWithEndpoints) bool {
	return s.ServiceName == other.ServiceName &&
		s.Namespace == other.Namespace &&
		strings.Join(s.EndpointIPs, ",") == strings.Join(other.EndpointIPs, ",")
}

func main() {
	fmt.Println("=== krt Demo: Collection Dependencies (Fetch) ===")
	fmt.Println()

	stop := make(chan struct{})
	defer close(stop)
	opts := []krt.CollectionOption{krt.WithStop(stop)}

	// Create static collections for Services and Endpoints.
	services := krt.NewStaticCollection[Service](nil, nil, append(opts, krt.WithName("Services"))...)
	endpoints := krt.NewStaticCollection[Endpoint](nil, nil, append(opts, krt.WithName("Endpoints"))...)

	// Derive a collection that joins each Service with its matching Endpoints.
	// This uses Fetch to create a dependency: when endpoints change, affected
	// ServiceWithEndpoints are recomputed.
	servicesWithEndpoints := krt.NewCollection[Service, ServiceWithEndpoints](
		services,
		func(ctx krt.HandlerContext, svc Service) *ServiceWithEndpoints {
			// Fetch endpoints matching this service's label selector.
			// This creates a dependency — if matching endpoints change, this
			// transformation is automatically re-invoked.
			matchingEndpoints := krt.Fetch(ctx, endpoints,
				krt.FilterLabel(svc.Selector),
			)

			names := make([]string, 0, len(matchingEndpoints))
			ips := make([]string, 0, len(matchingEndpoints))
			for _, ep := range matchingEndpoints {
				names = append(names, ep.Name)
				ips = append(ips, ep.IP)
			}

			return &ServiceWithEndpoints{
				ServiceName:   svc.Name,
				Namespace:     svc.Namespace,
				EndpointNames: names,
				EndpointIPs:   ips,
			}
		},
		append(opts, krt.WithName("ServiceWithEndpoints"))...,
	)

	// Watch for changes.
	servicesWithEndpoints.Register(func(ev krt.Event[ServiceWithEndpoints]) {
		if ev.New != nil {
			fmt.Printf("  [EVENT] %s updated: endpoints=%v ips=%v\n",
				ev.New.ResourceName(), ev.New.EndpointNames, ev.New.EndpointIPs)
		}
	})

	// Create a service that selects app=web.
	fmt.Println("Creating service 'web-svc' (selector: app=web)...")
	services.UpdateObject(Service{
		Name: "web-svc", Namespace: "default",
		Selector: map[string]string{"app": "web"},
	})
	fmt.Println()

	// Add matching endpoints.
	fmt.Println("Adding endpoint 'web-pod-1' (labels: app=web)...")
	endpoints.UpdateObject(Endpoint{
		Name: "web-pod-1", Namespace: "default", IP: "10.0.0.1",
		Labels: map[string]string{"app": "web"},
	})

	fmt.Println("Adding endpoint 'web-pod-2' (labels: app=web)...")
	endpoints.UpdateObject(Endpoint{
		Name: "web-pod-2", Namespace: "default", IP: "10.0.0.2",
		Labels: map[string]string{"app": "web"},
	})
	fmt.Println()

	// Add a non-matching endpoint — should NOT trigger recomputation.
	fmt.Println("Adding endpoint 'db-pod-1' (labels: app=db) — should not affect web-svc...")
	endpoints.UpdateObject(Endpoint{
		Name: "db-pod-1", Namespace: "default", IP: "10.0.1.1",
		Labels: map[string]string{"app": "db"},
	})
	kube.WaitForCacheSync("adding non-matching endpoint", stop, func() bool {
		swe := servicesWithEndpoints.GetKey("default/web-svc")
		if swe == nil || len(swe.EndpointIPs) != 2 {
			return false
		}
		for _, ip := range swe.EndpointIPs {
			if ip == "10.0.1.1" {
				return false
			}
		}
		return true
	})
	fmt.Println()

	// Show current state.
	fmt.Println("Current ServiceWithEndpoints:")
	for _, swe := range servicesWithEndpoints.List() {
		fmt.Printf("  %s -> endpoints: %v, ips: %v\n",
			swe.ResourceName(), swe.EndpointNames, swe.EndpointIPs)
	}
	fmt.Println()

	// Update an endpoint IP — should trigger recomputation of web-svc.
	fmt.Println("Updating web-pod-1 IP to 10.0.0.99...")
	endpoints.UpdateObject(Endpoint{
		Name: "web-pod-1", Namespace: "default", IP: "10.0.0.99",
		Labels: map[string]string{"app": "web"},
	})
	kube.WaitForCacheSync("updating web endpoint", stop, func() bool {
		swe := servicesWithEndpoints.GetKey("default/web-svc")
		if swe == nil {
			return false
		}
		for _, ip := range swe.EndpointIPs {
			if ip == "10.0.0.99" {
				return true
			}
		}
		return false
	})
	fmt.Println()

	fmt.Println("Final state:")
	for _, swe := range servicesWithEndpoints.List() {
		fmt.Printf("  %s -> endpoints: %v, ips: %v\n",
			swe.ResourceName(), swe.EndpointNames, swe.EndpointIPs)
	}
}
