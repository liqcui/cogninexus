package registry

import (
	"fmt"
	"sync"
	"time"

	"github.com/hashicorp/consul/api"
)

// HybridRegistry combines static YAML registry with Consul dynamic registry
type HybridRegistry struct {
	staticRegistry *ServiceRegistry
	consulRegistry *ConsulRegistry
	mode           RegistryMode
	cache          sync.Map
	cacheTTL       time.Duration
	mu             sync.RWMutex
}

// RegistryMode defines the registry operation mode
type RegistryMode string

const (
	// ModeStatic uses only static YAML registry
	ModeStatic RegistryMode = "static"
	// ModeConsul uses only Consul registry
	ModeConsul RegistryMode = "consul"
	// ModeHybrid uses both (Consul preferred)
	ModeHybrid RegistryMode = "hybrid"
)

// HybridConfig holds configuration for hybrid registry
type HybridConfig struct {
	Mode         RegistryMode
	YAMLPath     string
	ConsulConfig ConsulConfig
	CacheTTL     time.Duration
}

// NewHybridRegistry creates a new hybrid registry
func NewHybridRegistry(config HybridConfig) (*HybridRegistry, error) {
	hr := &HybridRegistry{
		mode:     config.Mode,
		cacheTTL: config.CacheTTL,
	}

	if hr.cacheTTL == 0 {
		hr.cacheTTL = 30 * time.Second
	}

	// Load static registry if not Consul-only mode
	if config.Mode != ModeConsul && config.YAMLPath != "" {
		staticReg, err := LoadRegistry(config.YAMLPath)
		if err != nil {
			return nil, fmt.Errorf("failed to load static registry: %w", err)
		}
		hr.staticRegistry = staticReg
	}

	// Initialize Consul if not static-only mode
	if config.Mode != ModeStatic {
		consulReg, err := NewConsulRegistry(config.ConsulConfig)
		if err != nil {
			// In hybrid mode, Consul failure is not fatal
			if config.Mode == ModeHybrid {
				fmt.Printf("Warning: Consul unavailable, falling back to static mode: %v\n", err)
				hr.mode = ModeStatic
			} else {
				return nil, fmt.Errorf("failed to initialize consul: %w", err)
			}
		} else {
			hr.consulRegistry = consulReg
		}
	}

	return hr, nil
}

// Register registers a service
func (hr *HybridRegistry) Register(serviceName string, port int, options ...RegisterOption) error {
	switch hr.mode {
	case ModeStatic:
		// Static mode doesn't support dynamic registration
		return fmt.Errorf("registration not supported in static mode")
	case ModeConsul, ModeHybrid:
		if hr.consulRegistry == nil {
			return fmt.Errorf("consul registry not initialized")
		}
		return hr.consulRegistry.Register(serviceName, port, options...)
	default:
		return fmt.Errorf("unknown registry mode: %s", hr.mode)
	}
}

// Deregister removes a service
func (hr *HybridRegistry) Deregister() error {
	switch hr.mode {
	case ModeStatic:
		return fmt.Errorf("deregistration not supported in static mode")
	case ModeConsul, ModeHybrid:
		if hr.consulRegistry == nil {
			return fmt.Errorf("consul registry not initialized")
		}
		return hr.consulRegistry.Deregister()
	default:
		return fmt.Errorf("unknown registry mode: %s", hr.mode)
	}
}

// GetServiceByName finds a service by name
func (hr *HybridRegistry) GetServiceByName(name string) (*ServiceInfo, error) {
	// Check cache first
	if cached, ok := hr.cache.Load(name); ok {
		entry := cached.(cacheEntry)
		if time.Since(entry.timestamp) < hr.cacheTTL {
			return entry.service, nil
		}
	}

	var service *ServiceInfo
	var err error

	switch hr.mode {
	case ModeStatic:
		service = hr.staticRegistry.GetServiceByName(name)
		if service == nil {
			return nil, fmt.Errorf("service not found: %s", name)
		}

	case ModeConsul:
		service, err = hr.getFromConsul(name)
		if err != nil {
			return nil, err
		}

	case ModeHybrid:
		// Try Consul first
		if hr.consulRegistry != nil {
			service, err = hr.getFromConsul(name)
			if err == nil {
				break
			}
		}

		// Fallback to static
		if hr.staticRegistry != nil {
			service = hr.staticRegistry.GetServiceByName(name)
			if service == nil {
				return nil, fmt.Errorf("service not found: %s", name)
			}
		} else {
			return nil, fmt.Errorf("service not found: %s", name)
		}
	}

	// Cache the result
	hr.cache.Store(name, cacheEntry{
		service:   service,
		timestamp: time.Now(),
	})

	return service, nil
}

// GetServiceAddress returns a service endpoint address
func (hr *HybridRegistry) GetServiceAddress(serviceName string) (string, error) {
	service, err := hr.GetServiceByName(serviceName)
	if err != nil {
		return "", err
	}

	// If service has proxy_to, return that
	if service.ProxyTo != "" {
		return service.ProxyTo, nil
	}

	// Otherwise construct address
	return fmt.Sprintf("localhost:%d", service.Port), nil
}

// GetAllServices returns all services
func (hr *HybridRegistry) GetAllServices() ([]ServiceInfo, error) {
	var allServices []ServiceInfo

	switch hr.mode {
	case ModeStatic:
		allServices = hr.staticRegistry.GetAllServices()

	case ModeConsul:
		// List all services from Consul
		services, err := hr.listConsulServices()
		if err != nil {
			return nil, err
		}
		allServices = services

	case ModeHybrid:
		// Merge Consul and static services
		consulServices := make(map[string]ServiceInfo)

		if hr.consulRegistry != nil {
			services, err := hr.listConsulServices()
			if err == nil {
				for _, svc := range services {
					consulServices[svc.Name] = svc
				}
			}
		}

		// Add static services (Consul takes priority)
		if hr.staticRegistry != nil {
			staticServices := hr.staticRegistry.GetAllServices()
			for _, svc := range staticServices {
				if _, exists := consulServices[svc.Name]; !exists {
					consulServices[svc.Name] = svc
				}
			}
		}

		// Convert map to slice
		for _, svc := range consulServices {
			allServices = append(allServices, svc)
		}
	}

	return allServices, nil
}

// GetActiveServices returns only active/healthy services
func (hr *HybridRegistry) GetActiveServices() ([]ServiceInfo, error) {
	allServices, err := hr.GetAllServices()
	if err != nil {
		return nil, err
	}

	activeServices := make([]ServiceInfo, 0)
	for _, svc := range allServices {
		if svc.Status == "active" {
			activeServices = append(activeServices, svc)
		}
	}

	return activeServices, nil
}

// WatchService watches for service changes (Consul only)
func (hr *HybridRegistry) WatchService(serviceName string, callback func([]*api.ServiceEntry)) error {
	if hr.mode == ModeStatic {
		return fmt.Errorf("watch not supported in static mode")
	}

	if hr.consulRegistry == nil {
		return fmt.Errorf("consul registry not initialized")
	}

	return hr.consulRegistry.WatchService(serviceName, callback)
}

// InvalidateCache clears the service cache
func (hr *HybridRegistry) InvalidateCache() {
	hr.cache = sync.Map{}
}

// getFromConsul retrieves service info from Consul
func (hr *HybridRegistry) getFromConsul(serviceName string) (*ServiceInfo, error) {
	services, err := hr.consulRegistry.Discover(serviceName, true)
	if err != nil {
		return nil, err
	}

	if len(services) == 0 {
		return nil, fmt.Errorf("no healthy instances found")
	}

	// Convert first instance to ServiceInfo
	entry := services[0]
	address := entry.Service.Address
	if address == "" {
		address = entry.Node.Address
	}

	return &ServiceInfo{
		Name:        serviceName,
		Port:        entry.Service.Port,
		Protocol:    "http",
		Description: "Service discovered via Consul",
		Status:      "active",
		ProxyTo:     fmt.Sprintf("%s:%d", address, entry.Service.Port),
		Extra:       entry.Service.Meta,
	}, nil
}

// listConsulServices lists all services from Consul
func (hr *HybridRegistry) listConsulServices() ([]ServiceInfo, error) {
	// Get all service names
	services, _, err := hr.consulRegistry.client.Catalog().Services(nil)
	if err != nil {
		return nil, fmt.Errorf("failed to list consul services: %w", err)
	}

	result := make([]ServiceInfo, 0)

	// Get details for each service
	for serviceName := range services {
		// Skip consul internal service
		if serviceName == "consul" {
			continue
		}

		entries, err := hr.consulRegistry.Discover(serviceName, true)
		if err != nil || len(entries) == 0 {
			continue
		}

		// Use first healthy instance
		entry := entries[0]
		address := entry.Service.Address
		if address == "" {
			address = entry.Node.Address
		}

		result = append(result, ServiceInfo{
			Name:        serviceName,
			Port:        entry.Service.Port,
			Protocol:    "http",
			Description: fmt.Sprintf("Consul service (%d instances)", len(entries)),
			Status:      "active",
			ProxyTo:     fmt.Sprintf("%s:%d", address, entry.Service.Port),
			Extra:       entry.Service.Meta,
		})
	}

	return result, nil
}

// UpdateStatus updates service health status (Consul only)
func (hr *HybridRegistry) UpdateStatus(status, output string) error {
	if hr.mode == ModeStatic {
		return fmt.Errorf("status update not supported in static mode")
	}

	if hr.consulRegistry == nil {
		return fmt.Errorf("consul registry not initialized")
	}

	return hr.consulRegistry.UpdateStatus(status, output)
}

// GetMode returns the current registry mode
func (hr *HybridRegistry) GetMode() RegistryMode {
	return hr.mode
}

// cacheEntry holds cached service info with timestamp
type cacheEntry struct {
	service   *ServiceInfo
	timestamp time.Time
}
