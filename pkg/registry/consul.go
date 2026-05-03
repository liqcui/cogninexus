package registry

import (
	"fmt"
	"net"
	"strconv"
	"time"

	"github.com/hashicorp/consul/api"
)

// ConsulRegistry handles service registration with Consul
type ConsulRegistry struct {
	client      *api.Client
	serviceName string
	serviceID   string
	address     string
	port        int
	tags        []string
	meta        map[string]string
	checkTTL    time.Duration
	deregister  time.Duration
}

// ConsulConfig holds Consul client configuration
type ConsulConfig struct {
	Address    string            // Consul agent address (default: localhost:8500)
	Datacenter string            // Consul datacenter
	Token      string            // ACL token
	Scheme     string            // http or https
	Tags       []string          // Service tags
	Meta       map[string]string // Service metadata
	CheckTTL   time.Duration     // Health check TTL (default: 10s)
	Deregister time.Duration     // Deregister after critical (default: 30s)
}

// NewConsulRegistry creates a new Consul registry client
func NewConsulRegistry(config ConsulConfig) (*ConsulRegistry, error) {
	// Set defaults
	if config.Address == "" {
		config.Address = "localhost:8500"
	}
	if config.Scheme == "" {
		config.Scheme = "http"
	}
	if config.CheckTTL == 0 {
		config.CheckTTL = 10 * time.Second
	}
	if config.Deregister == 0 {
		config.Deregister = 30 * time.Second
	}

	// Create Consul client
	consulConfig := api.DefaultConfig()
	consulConfig.Address = config.Address
	consulConfig.Datacenter = config.Datacenter
	consulConfig.Token = config.Token
	consulConfig.Scheme = config.Scheme

	client, err := api.NewClient(consulConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to create consul client: %w", err)
	}

	return &ConsulRegistry{
		client:     client,
		tags:       config.Tags,
		meta:       config.Meta,
		checkTTL:   config.CheckTTL,
		deregister: config.Deregister,
	}, nil
}

// Register registers a service with Consul
func (r *ConsulRegistry) Register(serviceName string, port int, options ...RegisterOption) error {
	// Apply options
	opts := &registerOptions{
		address:     getLocalIP(),
		tags:        r.tags,
		meta:        r.meta,
		checkTTL:    r.checkTTL,
		deregister:  r.deregister,
		healthCheck: "",
	}

	for _, opt := range options {
		opt(opts)
	}

	// Generate service ID
	serviceID := fmt.Sprintf("%s-%s-%d", serviceName, opts.address, port)

	// Store service info
	r.serviceName = serviceName
	r.serviceID = serviceID
	r.address = opts.address
	r.port = port

	// Create service registration
	registration := &api.AgentServiceRegistration{
		ID:      serviceID,
		Name:    serviceName,
		Address: opts.address,
		Port:    port,
		Tags:    opts.tags,
		Meta:    opts.meta,
	}

	// Add health check
	if opts.healthCheck != "" {
		// HTTP health check
		registration.Check = &api.AgentServiceCheck{
			HTTP:                           opts.healthCheck,
			Interval:                       (opts.checkTTL / 2).String(),
			Timeout:                        "5s",
			DeregisterCriticalServiceAfter: opts.deregister.String(),
		}
	} else {
		// TTL-based health check
		registration.Check = &api.AgentServiceCheck{
			TTL:                            opts.checkTTL.String(),
			DeregisterCriticalServiceAfter: opts.deregister.String(),
		}
	}

	// Register with Consul
	if err := r.client.Agent().ServiceRegister(registration); err != nil {
		return fmt.Errorf("failed to register service: %w", err)
	}

	// Start TTL update goroutine if using TTL check
	if opts.healthCheck == "" {
		go r.updateTTL()
	}

	return nil
}

// Deregister removes the service from Consul
func (r *ConsulRegistry) Deregister() error {
	if r.serviceID == "" {
		return fmt.Errorf("service not registered")
	}

	if err := r.client.Agent().ServiceDeregister(r.serviceID); err != nil {
		return fmt.Errorf("failed to deregister service: %w", err)
	}

	return nil
}

// UpdateStatus updates the health check status
func (r *ConsulRegistry) UpdateStatus(status string, output string) error {
	if r.serviceID == "" {
		return fmt.Errorf("service not registered")
	}

	checkID := "service:" + r.serviceID

	switch status {
	case "passing":
		return r.client.Agent().UpdateTTL(checkID, output, api.HealthPassing)
	case "warning":
		return r.client.Agent().UpdateTTL(checkID, output, api.HealthWarning)
	case "critical":
		return r.client.Agent().UpdateTTL(checkID, output, api.HealthCritical)
	default:
		return fmt.Errorf("invalid status: %s", status)
	}
}

// updateTTL periodically updates the TTL health check
func (r *ConsulRegistry) updateTTL() {
	ticker := time.NewTicker(r.checkTTL / 2)
	defer ticker.Stop()

	for range ticker.C {
		if err := r.UpdateStatus("passing", "Service is healthy"); err != nil {
			// Log error but continue
			fmt.Printf("Failed to update TTL: %v\n", err)
		}
	}
}

// Discover finds services by name
func (r *ConsulRegistry) Discover(serviceName string, passingOnly bool) ([]*api.ServiceEntry, error) {
	var queryOptions *api.QueryOptions
	if passingOnly {
		queryOptions = &api.QueryOptions{
			// Only return passing services
		}
	}

	services, _, err := r.client.Health().Service(serviceName, "", passingOnly, queryOptions)
	if err != nil {
		return nil, fmt.Errorf("failed to discover service: %w", err)
	}

	return services, nil
}

// GetServiceAddress returns a random healthy instance address
func (r *ConsulRegistry) GetServiceAddress(serviceName string) (string, error) {
	services, err := r.Discover(serviceName, true)
	if err != nil {
		return "", err
	}

	if len(services) == 0 {
		return "", fmt.Errorf("no healthy instances found for service: %s", serviceName)
	}

	// Return first healthy instance (could add random selection or load balancing)
	service := services[0]
	address := service.Service.Address
	if address == "" {
		address = service.Node.Address
	}

	return fmt.Sprintf("%s:%d", address, service.Service.Port), nil
}

// GetAllServiceAddresses returns all healthy instances
func (r *ConsulRegistry) GetAllServiceAddresses(serviceName string) ([]string, error) {
	services, err := r.Discover(serviceName, true)
	if err != nil {
		return nil, err
	}

	addresses := make([]string, 0, len(services))
	for _, service := range services {
		address := service.Service.Address
		if address == "" {
			address = service.Node.Address
		}
		addresses = append(addresses, fmt.Sprintf("%s:%d", address, service.Service.Port))
	}

	return addresses, nil
}

// WatchService watches for service changes
func (r *ConsulRegistry) WatchService(serviceName string, callback func([]*api.ServiceEntry)) error {
	var lastIndex uint64

	for {
		queryOptions := &api.QueryOptions{
			WaitIndex: lastIndex,
			WaitTime:  5 * time.Minute,
		}

		services, meta, err := r.client.Health().Service(serviceName, "", true, queryOptions)
		if err != nil {
			return fmt.Errorf("failed to watch service: %w", err)
		}

		if meta.LastIndex != lastIndex {
			lastIndex = meta.LastIndex
			callback(services)
		}
	}
}

// RegisterOption is a function that modifies register options
type RegisterOption func(*registerOptions)

type registerOptions struct {
	address     string
	tags        []string
	meta        map[string]string
	checkTTL    time.Duration
	deregister  time.Duration
	healthCheck string
}

// WithAddress sets the service address
func WithAddress(address string) RegisterOption {
	return func(o *registerOptions) {
		o.address = address
	}
}

// WithTags sets service tags
func WithTags(tags ...string) RegisterOption {
	return func(o *registerOptions) {
		o.tags = tags
	}
}

// WithMeta sets service metadata
func WithMeta(meta map[string]string) RegisterOption {
	return func(o *registerOptions) {
		o.meta = meta
	}
}

// WithCheckTTL sets health check TTL
func WithCheckTTL(ttl time.Duration) RegisterOption {
	return func(o *registerOptions) {
		o.checkTTL = ttl
	}
}

// WithDeregister sets deregister timeout
func WithDeregister(timeout time.Duration) RegisterOption {
	return func(o *registerOptions) {
		o.deregister = timeout
	}
}

// WithHealthCheck sets HTTP health check endpoint
func WithHealthCheck(endpoint string) RegisterOption {
	return func(o *registerOptions) {
		o.healthCheck = endpoint
	}
}

// getLocalIP returns the local IP address
func getLocalIP() string {
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return "127.0.0.1"
	}

	for _, addr := range addrs {
		if ipnet, ok := addr.(*net.IPNet); ok && !ipnet.IP.IsLoopback() {
			if ipnet.IP.To4() != nil {
				return ipnet.IP.String()
			}
		}
	}

	return "127.0.0.1"
}

// GetServicePort extracts port from address
func GetServicePort(address string) (int, error) {
	_, portStr, err := net.SplitHostPort(address)
	if err != nil {
		return 0, err
	}

	port, err := strconv.Atoi(portStr)
	if err != nil {
		return 0, err
	}

	return port, nil
}
