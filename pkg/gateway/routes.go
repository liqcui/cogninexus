package gateway

import (
	"fmt"
	"os"
	"time"

	"gopkg.in/yaml.v3"
)

// RouteConfig holds all gateway routes
type RouteConfig struct {
	APIVersion string  `yaml:"apiVersion"`
	Kind       string  `yaml:"kind"`
	Routes     []Route `yaml:"routes"`
}

// Route represents a single route configuration
type Route struct {
	Name      string        `yaml:"name"`
	Path      string        `yaml:"path"`
	Service   string        `yaml:"service"`
	Version   string        `yaml:"version"`
	Methods   []string      `yaml:"methods"`
	Timeout   time.Duration `yaml:"timeout"`
	Retry     int           `yaml:"retry"`
	Discovery DiscoveryConfig `yaml:"discovery"`
}

// DiscoveryConfig holds service discovery configuration for a route
type DiscoveryConfig struct {
	Static   string `yaml:"static"`   // Static backend address
	Consul   string `yaml:"consul"`   // Consul service name
	Fallback string `yaml:"fallback"` // Fallback strategy: "static" or "error"
}

// LoadRoutes loads route configuration from YAML file
func LoadRoutes(filename string) (*RouteConfig, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to read routes file: %w", err)
	}

	var config RouteConfig
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse routes file: %w", err)
	}

	// Validate configuration
	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("invalid route configuration: %w", err)
	}

	return &config, nil
}

// Validate validates the route configuration
func (rc *RouteConfig) Validate() error {
	if len(rc.Routes) == 0 {
		return fmt.Errorf("no routes defined")
	}

	for i, route := range rc.Routes {
		if route.Path == "" {
			return fmt.Errorf("route %d: path is required", i)
		}
		if route.Service == "" {
			return fmt.Errorf("route %d: service is required", i)
		}
		if route.Discovery.Static == "" && route.Discovery.Consul == "" {
			return fmt.Errorf("route %d: either static or consul discovery must be configured", i)
		}
	}

	return nil
}

// GetRouteByPath finds a route by path
func (rc *RouteConfig) GetRouteByPath(path string) *Route {
	for _, route := range rc.Routes {
		if route.Path == path {
			return &route
		}
	}
	return nil
}

// GetRoutesByService finds all routes for a service
func (rc *RouteConfig) GetRoutesByService(service string) []Route {
	var routes []Route
	for _, route := range rc.Routes {
		if route.Service == service {
			routes = append(routes, route)
		}
	}
	return routes
}
