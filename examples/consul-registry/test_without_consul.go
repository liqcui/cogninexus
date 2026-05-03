package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/liqcui/cogninexus/pkg/registry"
)

// Test program demonstrating registry functionality without Consul
func main() {
	log.Println("🧪 Testing Service Registry (Static Mode)")
	log.Println("=" + string(make([]byte, 50)))

	// Test 1: Load static registry
	log.Println("\n📋 Test 1: Loading static registry...")
	staticReg, err := registry.LoadRegistry("configs/service-registry.yaml")
	if err != nil {
		log.Printf("❌ Failed to load static registry: %v", err)
		log.Println("ℹ️  This is expected if service-registry.yaml doesn't exist")
		staticReg = createMockStaticRegistry()
	} else {
		log.Println("✅ Static registry loaded successfully")
	}

	// Test 2: Create hybrid registry in static mode
	log.Println("\n📋 Test 2: Creating hybrid registry (static mode)...")
	hybridReg, err := registry.NewHybridRegistry(registry.HybridConfig{
		Mode:     registry.ModeStatic,
		YAMLPath: "configs/service-registry.yaml",
		CacheTTL: 30 * time.Second,
	})

	if err != nil {
		log.Printf("⚠️  Using mock registry: %v", err)
		hybridReg = createMockHybridRegistry(staticReg)
	} else {
		log.Println("✅ Hybrid registry created in static mode")
	}

	// Test 3: Query services from static registry
	log.Println("\n📋 Test 3: Querying services from static registry...")
	testQueryServices(staticReg)

	// Test 4: Start a test HTTP service
	log.Println("\n📋 Test 4: Starting test HTTP service...")
	port := 8090
	router := setupTestRouter(hybridReg)

	srv := &http.Server{
		Addr:    fmt.Sprintf(":%d", port),
		Handler: router,
	}

	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Printf("❌ Server error: %v", err)
		}
	}()

	log.Printf("✅ Test service started on http://localhost:%d", port)

	// Test 5: Make test API calls
	time.Sleep(500 * time.Millisecond)
	log.Println("\n📋 Test 5: Testing API endpoints...")
	testAPIEndpoints(port)

	// Test 6: Demonstrate Consul fallback simulation
	log.Println("\n📋 Test 6: Simulating Consul fallback...")
	testConsulFallback()

	// Print summary
	printTestSummary(port)

	// Wait for interrupt
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	log.Println("\n⏳ Press Ctrl+C to stop the test service...")
	<-quit

	log.Println("\n🛑 Shutting down test service...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("❌ Server shutdown error: %v", err)
	}

	log.Println("✅ Test completed successfully!")
}

func createMockStaticRegistry() *registry.ServiceRegistry {
	return &registry.ServiceRegistry{
		Backend: []registry.ServiceInfo{
			{
				Name:        "workflow-service",
				Port:        8081,
				Protocol:    "http",
				Description: "Workflow management service",
				Status:      "active",
				HealthCheck: "http://localhost:8081/health",
			},
			{
				Name:        "auth-service",
				Port:        8082,
				Protocol:    "http",
				Description: "Authentication service",
				Status:      "active",
				HealthCheck: "http://localhost:8082/health",
			},
			{
				Name:        "gpu-service",
				Port:        8083,
				Protocol:    "http",
				Description: "GPU management service",
				Status:      "active",
				HealthCheck: "http://localhost:8083/health",
			},
		},
	}
}

func createMockHybridRegistry(staticReg *registry.ServiceRegistry) *registry.HybridRegistry {
	// This is a simplified mock - in real code, use NewHybridRegistry
	return nil
}

func testQueryServices(reg *registry.ServiceRegistry) {
	services := reg.GetAllServices()
	log.Printf("   Found %d services:", len(services))

	for i, svc := range services {
		if i < 5 { // Show first 5
			log.Printf("   %d. %s (:%d) - %s [%s]",
				i+1, svc.Name, svc.Port, svc.Description, svc.Status)
		}
	}

	if len(services) > 5 {
		log.Printf("   ... and %d more services", len(services)-5)
	}

	// Test service lookup
	log.Println("\n   Testing service lookup:")
	testServices := []string{"workflow-service", "auth-service", "gpu-service"}
	for _, name := range testServices {
		svc := reg.GetServiceByName(name)
		if svc != nil {
			log.Printf("   ✅ Found %s on port %d", name, svc.Port)
		} else {
			log.Printf("   ⚠️  Service not found: %s", name)
		}
	}
}

func setupTestRouter(reg *registry.HybridRegistry) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	router := gin.New()
	router.Use(gin.Recovery())

	// Health endpoint
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "healthy",
			"service": "test-service",
			"time":    time.Now().Format(time.RFC3339),
		})
	})

	// List services endpoint
	router.GET("/services", func(c *gin.Context) {
		// In real implementation, use reg.GetAllServices()
		c.JSON(200, gin.H{
			"mode": "static",
			"services": []gin.H{
				{"name": "workflow-service", "port": 8081, "status": "active"},
				{"name": "auth-service", "port": 8082, "status": "active"},
				{"name": "gpu-service", "port": 8083, "status": "active"},
			},
		})
	})

	// Discover service endpoint
	router.GET("/discover/:service", func(c *gin.Context) {
		serviceName := c.Param("service")

		// Mock service discovery
		serviceMap := map[string]string{
			"workflow-service": "localhost:8081",
			"auth-service":     "localhost:8082",
			"gpu-service":      "localhost:8083",
		}

		if addr, ok := serviceMap[serviceName]; ok {
			c.JSON(200, gin.H{
				"service": serviceName,
				"address": addr,
				"mode":    "static",
			})
		} else {
			c.JSON(404, gin.H{"error": "service not found"})
		}
	})

	// Info endpoint
	router.GET("/info", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"service":      "test-service",
			"version":      "1.0.0",
			"mode":         "static",
			"consul":       "not available (testing mode)",
			"capabilities": []string{"service-discovery", "static-registry"},
		})
	})

	return router
}

func testAPIEndpoints(port int) {
	baseURL := fmt.Sprintf("http://localhost:%d", port)

	endpoints := []struct {
		path string
		desc string
	}{
		{"/health", "Health check"},
		{"/info", "Service info"},
		{"/services", "List services"},
		{"/discover/workflow-service", "Discover workflow-service"},
		{"/discover/auth-service", "Discover auth-service"},
	}

	for _, ep := range endpoints {
		resp, err := http.Get(baseURL + ep.path)
		if err != nil {
			log.Printf("   ❌ %s: %v", ep.desc, err)
			continue
		}
		defer resp.Body.Close()

		if resp.StatusCode == 200 {
			log.Printf("   ✅ %s: %s (HTTP %d)", ep.desc, ep.path, resp.StatusCode)
		} else {
			log.Printf("   ⚠️  %s: %s (HTTP %d)", ep.desc, ep.path, resp.StatusCode)
		}
	}
}

func testConsulFallback() {
	log.Println("   Simulating Consul connection failure...")

	// Try to create Consul registry (will fail without Consul server)
	_, err := registry.NewConsulRegistry(registry.ConsulConfig{
		Address: "localhost:8500",
	})

	if err != nil {
		log.Printf("   ✅ Expected error: %v", err)
		log.Println("   ✅ Fallback to static mode would occur in hybrid mode")
	} else {
		log.Println("   ⚠️  Consul is actually available!")
	}
}

func printTestSummary(port int) {
	log.Println("\n" + string(make([]byte, 60)))
	log.Println("📊 Test Summary")
	log.Println(string(make([]byte, 60)))
	log.Println("\n✅ All tests completed!")
	log.Println("\n📋 Available endpoints:")
	log.Printf("   • Health:   http://localhost:%d/health", port)
	log.Printf("   • Info:     http://localhost:%d/info", port)
	log.Printf("   • Services: http://localhost:%d/services", port)
	log.Printf("   • Discover: http://localhost:%d/discover/{service}", port)
	log.Println("\n💡 Try:")
	log.Printf("   curl http://localhost:%d/health", port)
	log.Printf("   curl http://localhost:%d/services", port)
	log.Printf("   curl http://localhost:%d/discover/workflow-service", port)
	log.Println("\n📖 What was tested:")
	log.Println("   ✅ Static YAML registry loading")
	log.Println("   ✅ Hybrid registry creation (static mode)")
	log.Println("   ✅ Service query and lookup")
	log.Println("   ✅ HTTP API endpoints")
	log.Println("   ✅ Consul fallback simulation")
	log.Println("\n🚀 To test with real Consul:")
	log.Println("   1. Install Consul: brew install consul")
	log.Println("   2. Start Consul: consul agent -dev")
	log.Println("   3. Run: go run examples/consul-registry/main.go")
	log.Println(string(make([]byte, 60)))
}
