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

func main() {
	// Parse command line flags
	serviceName := "example-service"
	port := 8090

	if len(os.Args) > 1 {
		serviceName = os.Args[1]
	}
	if len(os.Args) > 2 {
		fmt.Sscanf(os.Args[2], "%d", &port)
	}

	log.Printf("Starting %s on port %d\n", serviceName, port)

	// Create hybrid registry with Consul
	reg, err := registry.NewHybridRegistry(registry.HybridConfig{
		Mode:     registry.ModeHybrid,
		YAMLPath: "configs/service-registry.yaml",
		ConsulConfig: registry.ConsulConfig{
			Address:    "localhost:8500",
			Scheme:     "http",
			CheckTTL:   10 * time.Second,
			Deregister: 30 * time.Second,
			Tags:       []string{"api", "v1"},
			Meta: map[string]string{
				"version": "1.0.0",
				"env":     "development",
			},
		},
		CacheTTL: 30 * time.Second,
	})

	if err != nil {
		log.Fatalf("Failed to create registry: %v", err)
	}

	log.Printf("Registry initialized in %s mode\n", reg.GetMode())

	// Create HTTP server
	router := gin.Default()

	// Health check endpoint
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "healthy",
			"service": serviceName,
			"port":    port,
		})
	})

	// Service info endpoint
	router.GET("/info", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"name":    serviceName,
			"port":    port,
			"version": "1.0.0",
			"mode":    reg.GetMode(),
		})
	})

	// Discover other services
	router.GET("/discover/:service", func(c *gin.Context) {
		targetService := c.Param("service")

		address, err := reg.GetServiceAddress(targetService)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"service": targetService,
			"address": address,
		})
	})

	// List all services
	router.GET("/services", func(c *gin.Context) {
		services, err := reg.GetAllServices()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"count":    len(services),
			"services": services,
		})
	})

	// Start HTTP server
	srv := &http.Server{
		Addr:    fmt.Sprintf(":%d", port),
		Handler: router,
	}

	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed: %v", err)
		}
	}()

	log.Printf("HTTP server started on port %d\n", port)

	// Register with Consul
	if reg.GetMode() != registry.ModeStatic {
		healthCheck := fmt.Sprintf("http://localhost:%d/health", port)

		err = reg.Register(serviceName, port,
			registry.WithHealthCheck(healthCheck),
			registry.WithTags("api", "v1", "example"),
			registry.WithMeta(map[string]string{
				"version": "1.0.0",
				"env":     "development",
			}),
		)

		if err != nil {
			log.Printf("Warning: Failed to register with Consul: %v", err)
		} else {
			log.Printf("Service registered with Consul: %s", serviceName)
		}

		defer func() {
			if err := reg.Deregister(); err != nil {
				log.Printf("Failed to deregister: %v", err)
			} else {
				log.Println("Service deregistered from Consul")
			}
		}()
	}

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")

	// Graceful shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited")
}
