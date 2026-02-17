package main

import (
	"fmt"
	"strings"

	"istio.io/istio/pkg/kube"
	"istio.io/istio/pkg/kube/krt"
)

// Service represents a Kubernetes Service with multiple ports.
type Service struct {
	Name      string
	Namespace string
	Ports     []Port
}

func (s Service) ResourceName() string {
	return s.Namespace + "/" + s.Name
}

func (s Service) Equals(other Service) bool {
	if s.Name != other.Name || s.Namespace != other.Namespace || len(s.Ports) != len(other.Ports) {
		return false
	}
	for i := range s.Ports {
		if s.Ports[i] != other.Ports[i] {
			return false
		}
	}
	return true
}

type Port struct {
	Name     string
	Protocol string
	Port     int32
}

// ServicePort is the derived output — one per port per service.
type ServicePort struct {
	ServiceName string
	Namespace   string
	PortName    string
	Protocol    string
	Port        int32
}

func (sp ServicePort) ResourceName() string {
	return fmt.Sprintf("%s/%s/%s", sp.Namespace, sp.ServiceName, sp.PortName)
}

func (sp ServicePort) Equals(other ServicePort) bool {
	return sp == other
}

func main() {
	fmt.Println("=== krt Demo: 1:Many Collection (NewManyCollection) ===")
	fmt.Println()

	stop := make(chan struct{})
	defer close(stop)

	// Create a static collection of Services.
	services := krt.NewStaticCollection[Service](nil, nil, krt.WithName("Services"), krt.WithStop(stop))

	// Derive a 1:many collection: each Service produces one ServicePort per port.
	servicePorts := krt.NewManyCollection[Service, ServicePort](
		services,
		func(ctx krt.HandlerContext, svc Service) []ServicePort {
			result := make([]ServicePort, 0, len(svc.Ports))
			for _, p := range svc.Ports {
				result = append(result, ServicePort{
					ServiceName: svc.Name,
					Namespace:   svc.Namespace,
					PortName:    p.Name,
					Protocol:    p.Protocol,
					Port:        p.Port,
				})
			}
			return result
		},
		krt.WithName("ServicePorts"), krt.WithStop(stop),
	)

	// Register an event handler.
	servicePorts.Register(func(ev krt.Event[ServicePort]) {
		if ev.New != nil {
			fmt.Printf("  [EVENT] ServicePort added/updated: %s (port %d/%s)\n",
				ev.New.ResourceName(), ev.New.Port, ev.New.Protocol)
		}
		if ev.Old != nil && ev.New == nil {
			fmt.Printf("  [EVENT] ServicePort deleted: %s\n", ev.Old.ResourceName())
		}
	})

	// Add a service with multiple ports.
	fmt.Println("Adding 'web' service with 2 ports (http, https)...")
	services.UpdateObject(Service{
		Name:      "web",
		Namespace: "default",
		Ports: []Port{
			{Name: "http", Protocol: "TCP", Port: 80},
			{Name: "https", Protocol: "TCP", Port: 443},
		},
	})
	fmt.Println()

	// Add another service.
	fmt.Println("Adding 'api' service with 3 ports (http, grpc, metrics)...")
	services.UpdateObject(Service{
		Name:      "api",
		Namespace: "default",
		Ports: []Port{
			{Name: "http", Protocol: "TCP", Port: 8080},
			{Name: "grpc", Protocol: "TCP", Port: 9090},
			{Name: "metrics", Protocol: "TCP", Port: 9091},
		},
	})
	kube.WaitForCacheSync("adding services", stop, func() bool {
		return len(servicePorts.List()) == 5
	})
	fmt.Println()

	// List all derived ServicePorts.
	fmt.Println("All ServicePorts:")
	for _, sp := range servicePorts.List() {
		fmt.Printf("  %s -> %s:%d\n", sp.ResourceName(), strings.ToLower(sp.Protocol), sp.Port)
	}
	fmt.Println()

	// Update: remove a port from the web service.
	fmt.Println("Updating 'web' service — removing https port...")
	services.UpdateObject(Service{
		Name:      "web",
		Namespace: "default",
		Ports: []Port{
			{Name: "http", Protocol: "TCP", Port: 80},
		},
	})
	kube.WaitForCacheSync("updating web service ports", stop, func() bool {
		return servicePorts.GetKey("default/web/http") != nil &&
			servicePorts.GetKey("default/web/https") == nil &&
			len(servicePorts.List()) == 4
	})
	fmt.Println()

	fmt.Println("Final ServicePorts:")
	for _, sp := range servicePorts.List() {
		fmt.Printf("  %s -> %s:%d\n", sp.ResourceName(), strings.ToLower(sp.Protocol), sp.Port)
	}
}
