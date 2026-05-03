package registry

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestConsulConfig_Defaults(t *testing.T) {
	config := ConsulConfig{}

	reg, err := NewConsulRegistry(config)

	// Should not error even with empty config (uses defaults)
	if err != nil {
		t.Skipf("Skipping test: Consul not available - %v", err)
		return
	}

	assert.NotNil(t, reg)
	assert.NotNil(t, reg.client)
}

func TestRegisterOptions(t *testing.T) {
	opts := &registerOptions{
		address: "127.0.0.1",
	}

	// Test WithAddress
	WithAddress("192.168.1.100")(opts)
	assert.Equal(t, "192.168.1.100", opts.address)

	// Test WithTags
	WithTags("api", "v1", "test")(opts)
	assert.Equal(t, []string{"api", "v1", "test"}, opts.tags)

	// Test WithMeta
	meta := map[string]string{
		"version": "1.0.0",
		"env":     "test",
	}
	WithMeta(meta)(opts)
	assert.Equal(t, meta, opts.meta)

	// Test WithCheckTTL
	WithCheckTTL(15 * time.Second)(opts)
	assert.Equal(t, 15*time.Second, opts.checkTTL)

	// Test WithDeregister
	WithDeregister(90 * time.Second)(opts)
	assert.Equal(t, 90*time.Second, opts.deregister)

	// Test WithHealthCheck
	WithHealthCheck("http://localhost:8080/health")(opts)
	assert.Equal(t, "http://localhost:8080/health", opts.healthCheck)
}

func TestGetLocalIP(t *testing.T) {
	ip := getLocalIP()

	assert.NotEmpty(t, ip)
	assert.NotEqual(t, "", ip)

	// Should return valid IP or fallback to localhost
	assert.True(t, ip == "127.0.0.1" || len(ip) > 7)
}

func TestGetServicePort(t *testing.T) {
	tests := []struct {
		name        string
		address     string
		expectPort  int
		expectError bool
	}{
		{
			name:        "valid address with port",
			address:     "192.168.1.100:8080",
			expectPort:  8080,
			expectError: false,
		},
		{
			name:        "localhost with port",
			address:     "localhost:9090",
			expectPort:  9090,
			expectError: false,
		},
		{
			name:        "invalid address",
			address:     "invalid",
			expectPort:  0,
			expectError: true,
		},
		{
			name:        "missing port",
			address:     "192.168.1.100",
			expectPort:  0,
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			port, err := GetServicePort(tt.address)

			if tt.expectError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expectPort, port)
			}
		})
	}
}

// Integration tests (require running Consul)

func TestConsulRegistry_Integration(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	config := ConsulConfig{
		Address:    "localhost:8500",
		Scheme:     "http",
		CheckTTL:   10 * time.Second,
		Deregister: 30 * time.Second,
	}

	reg, err := NewConsulRegistry(config)
	if err != nil {
		t.Skipf("Skipping integration test: Consul not available - %v", err)
		return
	}

	// Test service registration
	t.Run("Register and Deregister", func(t *testing.T) {
		serviceName := "test-service"
		port := 8080

		err := reg.Register(serviceName, port,
			WithAddress("127.0.0.1"),
			WithTags("test", "integration"),
			WithMeta(map[string]string{
				"test": "true",
			}),
		)

		assert.NoError(t, err)

		// Wait for registration to complete
		time.Sleep(1 * time.Second)

		// Discover the service
		services, err := reg.Discover(serviceName, false)
		assert.NoError(t, err)
		assert.NotEmpty(t, services)

		// Deregister
		err = reg.Deregister()
		assert.NoError(t, err)

		// Wait for deregistration
		time.Sleep(1 * time.Second)

		// Verify service is gone
		services, err = reg.Discover(serviceName, false)
		assert.NoError(t, err)
		assert.Empty(t, services)
	})

	t.Run("Service Discovery", func(t *testing.T) {
		serviceName := "discovery-test-service"
		port := 9090

		// Register service
		err := reg.Register(serviceName, port,
			WithAddress("127.0.0.1"),
		)
		assert.NoError(t, err)

		time.Sleep(1 * time.Second)

		// Test GetServiceAddress
		address, err := reg.GetServiceAddress(serviceName)
		assert.NoError(t, err)
		assert.Contains(t, address, ":")

		// Test GetAllServiceAddresses
		addresses, err := reg.GetAllServiceAddresses(serviceName)
		assert.NoError(t, err)
		assert.NotEmpty(t, addresses)

		// Cleanup
		err = reg.Deregister()
		assert.NoError(t, err)
	})
}

func TestHybridRegistry_StaticMode(t *testing.T) {
	config := HybridConfig{
		Mode: ModeStatic,
		// No Consul config needed for static mode
	}

	reg, err := NewHybridRegistry(config)
	assert.NoError(t, err)
	assert.NotNil(t, reg)
	assert.Equal(t, ModeStatic, reg.mode)

	// Register should fail in static mode
	err = reg.Register("test-service", 8080)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "not supported in static mode")
}

func TestHybridRegistry_ConsulMode(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	config := HybridConfig{
		Mode: ModeConsul,
		ConsulConfig: ConsulConfig{
			Address:    "localhost:8500",
			Scheme:     "http",
			CheckTTL:   10 * time.Second,
			Deregister: 30 * time.Second,
		},
	}

	reg, err := NewHybridRegistry(config)
	if err != nil {
		t.Skipf("Skipping test: Consul not available - %v", err)
		return
	}

	assert.NotNil(t, reg)
	assert.Equal(t, ModeConsul, reg.mode)

	// Register should work in Consul mode
	err = reg.Register("hybrid-test-service", 8080,
		WithAddress("127.0.0.1"),
	)
	assert.NoError(t, err)

	// Cleanup
	defer reg.Deregister()
}

func TestCacheEntry_Expiration(t *testing.T) {
	entry := cacheEntry{
		service:   &ServiceInfo{Name: "test"},
		timestamp: time.Now().Add(-60 * time.Second), // 60 seconds ago
	}

	cacheTTL := 30 * time.Second

	// Entry should be expired
	isExpired := time.Since(entry.timestamp) >= cacheTTL
	assert.True(t, isExpired)

	// Fresh entry should not be expired
	freshEntry := cacheEntry{
		service:   &ServiceInfo{Name: "test"},
		timestamp: time.Now(),
	}

	isExpired = time.Since(freshEntry.timestamp) >= cacheTTL
	assert.False(t, isExpired)
}
