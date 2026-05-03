package gateway

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/liqcui/cogninexus/pkg/logger"
	"github.com/liqcui/cogninexus/pkg/registry"
)

// Gateway represents the API gateway
type Gateway struct {
	config    Config
	routes    *RouteConfig
	discovery *registry.HybridRegistry
}

// Config holds gateway configuration
type Config struct {
	Routes    *RouteConfig
	Discovery *registry.HybridRegistry
}

// New creates a new API gateway
func New(config Config) *Gateway {
	return &Gateway{
		config:    config,
		routes:    config.Routes,
		discovery: config.Discovery,
	}
}

// ProxyHandler handles incoming requests and proxies them to backend services
func (g *Gateway) ProxyHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		requestPath := c.Request.URL.Path
		
		// Find matching route
		route := g.findRoute(requestPath, c.Request.Method)
		if route == nil {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "route not found",
				"path":  requestPath,
			})
			return
		}

		// Discover backend service
		backend, err := g.discoverBackend(route)
		if err != nil {
			logger.Error("Failed to discover backend service",
				zap.String("service", route.Service),
				zap.Error(err),
			)
			c.JSON(http.StatusServiceUnavailable, gin.H{
				"error":   "service unavailable",
				"service": route.Service,
			})
			return
		}

		// Proxy request to backend
		g.proxyRequest(c, route, backend)
	}
}

// findRoute finds a matching route for the request
func (g *Gateway) findRoute(path, method string) *Route {
	for _, route := range g.routes.Routes {
		if g.matchRoute(route, path, method) {
			return &route
		}
	}
	return nil
}

// matchRoute checks if a route matches the request
func (g *Gateway) matchRoute(route Route, path, method string) bool {
	// Check method
	if len(route.Methods) > 0 {
		methodMatch := false
		for _, m := range route.Methods {
			if strings.EqualFold(m, method) {
				methodMatch = true
				break
			}
		}
		if !methodMatch {
			return false
		}
	}

	// Check path pattern (simple prefix matching for now)
	// Support wildcard: /api/v1/auth/* matches /api/v1/auth/login
	if strings.HasSuffix(route.Path, "/*") {
		prefix := strings.TrimSuffix(route.Path, "/*")
		return strings.HasPrefix(path, prefix)
	}

	return path == route.Path
}

// discoverBackend discovers the backend service address
func (g *Gateway) discoverBackend(route *Route) (string, error) {
	// Local / static-only deployments: no Consul client, use YAML static URL.
	if g.discovery == nil {
		if route.Discovery.Static != "" {
			return route.Discovery.Static, nil
		}
		return "", fmt.Errorf("service discovery not configured and no static address for route %s", route.Name)
	}

	// Try to get service address from discovery
	address, err := g.discovery.GetServiceAddress(route.Service)
	if err != nil {
		// If discovery fails and we have a static fallback, use it
		if route.Discovery.Static != "" {
			logger.Warn("Service discovery failed, using static fallback",
				zap.String("service", route.Service),
				zap.String("static", route.Discovery.Static),
			)
			return route.Discovery.Static, nil
		}
		return "", err
	}

	return address, nil
}

// proxyRequest proxies the request to the backend service
func (g *Gateway) proxyRequest(c *gin.Context, route *Route, backend string) {
	// Parse backend URL
	backendURL, err := url.Parse(backend)
	if err != nil {
		logger.Error("Invalid backend URL",
			zap.String("backend", backend),
			zap.Error(err),
		)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "invalid backend configuration",
		})
		return
	}

	// Ensure backend URL has scheme
	if backendURL.Scheme == "" {
		backendURL.Scheme = "http"
	}

	// Create reverse proxy
	proxy := httputil.NewSingleHostReverseProxy(backendURL)

	// Customize proxy
	originalDirector := proxy.Director
	proxy.Director = func(req *http.Request) {
		originalDirector(req)
		
		// Add custom headers
		req.Header.Set("X-Forwarded-Host", req.Host)
		req.Header.Set("X-Gateway", "cogninexus-gateway")
		req.Header.Set("X-Request-ID", c.GetString("request_id"))
	}

	// Custom error handler
	proxy.ErrorHandler = func(w http.ResponseWriter, r *http.Request, err error) {
		logger.Error("Proxy error",
			zap.String("backend", backend),
			zap.Error(err),
		)
		
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadGateway)
		w.Write([]byte(`{"error":"backend service error"}`))
	}

	// Set timeout context
	timeout := route.Timeout
	if timeout == 0 {
		timeout = 30 * time.Second
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), timeout)
	defer cancel()

	c.Request = c.Request.WithContext(ctx)

	// Perform the proxy
	proxy.ServeHTTP(c.Writer, c.Request)
}

// HealthCheck returns a handler for gateway health checks
func (g *Gateway) HealthCheck() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Check if discovery is available
		discoveryStatus := "healthy"
		if g.discovery != nil {
			// Try to ping a known service (optional)
			discoveryStatus = "available"
		} else {
			discoveryStatus = "unavailable"
		}

		c.JSON(http.StatusOK, gin.H{
			"status":    "healthy",
			"service":   "api-gateway",
			"version":   "v0.1.0",
			"discovery": discoveryStatus,
			"routes":    len(g.routes.Routes),
		})
	}
}

// ProxyWithRetry proxies request with retry logic
func (g *Gateway) ProxyWithRetry(c *gin.Context, route *Route, backend string) {
	maxRetries := route.Retry
	if maxRetries == 0 {
		maxRetries = 1
	}

	var lastErr error
	for attempt := 1; attempt <= maxRetries; attempt++ {
		// Clone request body for retry
		var bodyBytes []byte
		if c.Request.Body != nil {
			bodyBytes, _ = io.ReadAll(c.Request.Body)
			c.Request.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))
		}

		// Try proxy request
		g.proxyRequest(c, route, backend)

		// If successful (status < 500), return
		if c.Writer.Status() < 500 {
			return
		}

		lastErr = fmt.Errorf("backend returned status %d", c.Writer.Status())

		// If not last attempt, reset and retry
		if attempt < maxRetries {
			logger.Warn("Retrying request",
				zap.Int("attempt", attempt),
				zap.Int("max_retries", maxRetries),
				zap.String("service", route.Service),
			)

			// Note: Response writer cannot be reset, but body can be restored for retry
			// Restore request body
			if bodyBytes != nil {
				c.Request.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))
			}

			// Small delay before retry
			time.Sleep(100 * time.Millisecond * time.Duration(attempt))
		}
	}

	// All retries failed
	logger.Error("All retry attempts failed",
		zap.String("service", route.Service),
		zap.Error(lastErr),
	)

	c.JSON(http.StatusBadGateway, gin.H{
		"error":   "service unavailable after retries",
		"service": route.Service,
	})
}
