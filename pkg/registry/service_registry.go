package registry

import (
	"fmt"
	"os"
	"sort"

	"gopkg.in/yaml.v3"
)

// ServiceInfo represents a service configuration
type ServiceInfo struct {
	Name        string            `yaml:"name"`
	Port        int               `yaml:"port"`
	Protocol    string            `yaml:"protocol"`
	Description string            `yaml:"description"`
	Status      string            `yaml:"status"`
	Command     string            `yaml:"command,omitempty"`
	ConfigFile  string            `yaml:"config_file,omitempty"`
	HealthCheck string            `yaml:"health_check,omitempty"`
	Routes      []RouteInfo       `yaml:"routes,omitempty"`
	Deployment  string            `yaml:"deployment,omitempty"`
	Namespace   string            `yaml:"namespace,omitempty"`
	ServiceType string            `yaml:"service_type,omitempty"`
	ProxyTo     string            `yaml:"proxy_to,omitempty"`
	Databases   []string          `yaml:"databases,omitempty"`
	Extra       map[string]string `yaml:",inline"`
}

// RouteInfo represents a service route
type RouteInfo struct {
	Path        string `yaml:"path"`
	Description string `yaml:"description"`
	ProxyTo     string `yaml:"proxy_to,omitempty"`
}

// ServiceRegistry holds all service configurations
type ServiceRegistry struct {
	Frontend       []ServiceInfo `yaml:"frontend"`
	Backend        []ServiceInfo `yaml:"backend"`
	GRPC           []ServiceInfo `yaml:"grpc"`
	Storage        []ServiceInfo `yaml:"storage"`
	Messaging      []ServiceInfo `yaml:"messaging"`
	Infrastructure []ServiceInfo `yaml:"infrastructure"`
	Kubernetes     []ServiceInfo `yaml:"kubernetes"`
	External       []ServiceInfo `yaml:"external"`
}

// LoadRegistry loads service registry from YAML file
func LoadRegistry(filepath string) (*ServiceRegistry, error) {
	data, err := os.ReadFile(filepath)
	if err != nil {
		return nil, fmt.Errorf("failed to read registry file: %w", err)
	}

	var registry ServiceRegistry
	if err := yaml.Unmarshal(data, &registry); err != nil {
		return nil, fmt.Errorf("failed to parse registry file: %w", err)
	}

	return &registry, nil
}

// GetAllServices returns all services from the registry
func (r *ServiceRegistry) GetAllServices() []ServiceInfo {
	services := make([]ServiceInfo, 0)
	services = append(services, r.Frontend...)
	services = append(services, r.Backend...)
	services = append(services, r.GRPC...)
	services = append(services, r.Storage...)
	services = append(services, r.Messaging...)
	services = append(services, r.Infrastructure...)
	services = append(services, r.Kubernetes...)
	services = append(services, r.External...)
	return services
}

// GetServiceByName finds a service by name
func (r *ServiceRegistry) GetServiceByName(name string) *ServiceInfo {
	for _, service := range r.GetAllServices() {
		if service.Name == name {
			return &service
		}
	}
	return nil
}

// GetServiceByPort finds a service by port
func (r *ServiceRegistry) GetServiceByPort(port int) *ServiceInfo {
	for _, service := range r.GetAllServices() {
		if service.Port == port {
			return &service
		}
	}
	return nil
}

// CheckPortConflict checks if a port is already allocated
func (r *ServiceRegistry) CheckPortConflict(port int) (bool, string) {
	if service := r.GetServiceByPort(port); service != nil {
		return true, service.Name
	}
	return false, ""
}

// GetActiveServices returns only active services
func (r *ServiceRegistry) GetActiveServices() []ServiceInfo {
	services := make([]ServiceInfo, 0)
	for _, service := range r.GetAllServices() {
		if service.Status == "active" {
			services = append(services, service)
		}
	}
	return services
}

// GetPortMap returns a map of port to service name
func (r *ServiceRegistry) GetPortMap() map[int]string {
	portMap := make(map[int]string)
	for _, service := range r.GetAllServices() {
		if service.Port > 0 {
			portMap[service.Port] = service.Name
		}
	}
	return portMap
}

// GetSortedPorts returns all allocated ports in sorted order
func (r *ServiceRegistry) GetSortedPorts() []int {
	ports := make([]int, 0)
	portMap := r.GetPortMap()
	for port := range portMap {
		ports = append(ports, port)
	}
	sort.Ints(ports)
	return ports
}

// ValidateRegistry checks for port conflicts and other issues
func (r *ServiceRegistry) ValidateRegistry() []string {
	errors := make([]string, 0)
	portMap := make(map[int][]string)

	// Check for duplicate ports
	for _, service := range r.GetAllServices() {
		if service.Port > 0 {
			portMap[service.Port] = append(portMap[service.Port], service.Name)
		}
	}

	for port, services := range portMap {
		if len(services) > 1 {
			errors = append(errors, fmt.Sprintf("Port %d conflict: %v", port, services))
		}
	}

	// Check for missing required fields
	for _, service := range r.GetActiveServices() {
		if service.Name == "" {
			errors = append(errors, "Service with empty name found")
		}
		if service.Port == 0 && service.Protocol != "grpc" {
			errors = append(errors, fmt.Sprintf("Service %s has no port assigned", service.Name))
		}
	}

	return errors
}

// PrintRegistry prints a formatted service registry
func (r *ServiceRegistry) PrintRegistry() {
	fmt.Println("=== CogniNexus Service Registry ===")
	fmt.Println()

	portMap := r.GetPortMap()
	ports := r.GetSortedPorts()

	for _, port := range ports {
		service := r.GetServiceByPort(port)
		status := "❌"
		if service.Status == "active" {
			status = "✅"
		} else if service.Status == "planned" {
			status = "📋"
		}

		fmt.Printf("%s Port %d: %s (%s)\n", status, port, service.Name, service.Description)
		if service.HealthCheck != "" {
			fmt.Printf("   Health: %s\n", service.HealthCheck)
		}
	}

	fmt.Println()
	fmt.Printf("Total services: %d\n", len(r.GetAllServices()))
	fmt.Printf("Active services: %d\n", len(r.GetActiveServices()))
	fmt.Printf("Allocated ports: %d\n", len(portMap))
}
