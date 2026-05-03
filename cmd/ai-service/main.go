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
	"go.uber.org/zap"

	"github.com/liqcui/cogninexus/internal/aiassistant"
	"github.com/liqcui/cogninexus/internal/aigateway"
	"github.com/liqcui/cogninexus/internal/auth"
	"github.com/liqcui/cogninexus/internal/reports"
	"github.com/liqcui/cogninexus/pkg/ai"
	"github.com/liqcui/cogninexus/pkg/database"
	"github.com/liqcui/cogninexus/pkg/logger"
	"github.com/liqcui/cogninexus/pkg/middleware"
)

func main() {
	// Initialize logger
	if err := logger.Init(logger.Config{
		Level:  "info",
		Format: "json",
		Output: "stdout",
	}); err != nil {
		log.Fatalf("Failed to initialize logger: %v", err)
	}
	defer logger.Sync()

	appLogger := logger.Get()
	appLogger.Info("Starting CogniNexus AI Service")

	// Load configuration
	config := loadConfig()

	// Initialize database
	db, err := database.NewDB(&database.Config{
		Host:            config.Database.Host,
		Port:            config.Database.Port,
		User:            config.Database.User,
		Password:        config.Database.Password,
		DBName:          config.Database.Name,
		SSLMode:         config.Database.SSLMode,
		MaxOpenConns:    config.Database.MaxConns,
		MaxIdleConns:    config.Database.MaxConns / 2,
		ConnMaxLifetime: 3600, // 1 hour
	})
	if err != nil {
		appLogger.Fatal("Failed to connect to database", zap.Error(err))
	}
	defer db.Close()

	appLogger.Info("Database connected successfully")

	// Initialize AI client (unified LLM configuration)
	var aiClient ai.LLMClient
	if config.AI.Enabled {
		llmConfig := &ai.LLMConfig{
			Provider:    ai.LLMProvider(config.AI.Provider),
			APIKey:      config.AI.APIKey,
			BaseURL:     config.AI.BaseURL,
			Temperature: 0.7,
			MaxTokens:   2048,
			Timeout:     30 * time.Second,
		}
		var err error
		aiClient, err = ai.NewLLMClient(llmConfig)
		if err != nil {
			appLogger.Error("Failed to initialize AI client", zap.Error(err))
		} else {
			appLogger.Info("AI client initialized", zap.String("provider", config.AI.Provider))
		}
	} else {
		appLogger.Warn("AI client disabled - AI features will not work")
	}

	// Initialize AI services
	aiGatewayService := aigateway.NewService(db)
	reportsService := reports.NewService(db)

	// Wrap AI client with adapter for assistant service
	var assistantAIClient aiassistant.AIClient
	if aiClient != nil {
		assistantAIClient = ai.NewAssistantAdapter(aiClient)
	}
	aiAssistantService := aiassistant.NewService(db, assistantAIClient)

	// Initialize handlers
	aiGatewayHandler := aigateway.NewHandler(aiGatewayService)
	reportsHandler := reports.NewHandler(reportsService)
	aiAssistantHandler := aiassistant.NewHandler(aiAssistantService)

	// Setup Gin router
	if config.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()

	// Global middleware
	r.Use(gin.Recovery())
	r.Use(gin.Logger())
	r.Use(middleware.CORSMiddleware())

	// Health check endpoint
	r.GET("/health", func(c *gin.Context) {
		status := "healthy"
		aiStatus := "disabled"
		if config.AI.Enabled {
			if aiClient != nil {
				aiStatus = "enabled"
			} else {
				aiStatus = "error"
				status = "degraded"
			}
		}

		c.JSON(http.StatusOK, gin.H{
			"status":     status,
			"service":    "ai-service",
			"timestamp":  time.Now().Unix(),
			"version":    config.Version,
			"ai_enabled": config.AI.Enabled,
			"ai_status":  aiStatus,
			"ai_provider": config.AI.Provider,
		})
	})

	// Readiness check
	r.GET("/ready", func(c *gin.Context) {
		// Check database connectivity
		if err := db.HealthCheck(context.Background()); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{
				"status": "not ready",
				"reason": "database unavailable",
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"status": "ready",
		})
	})

	// Initialize JWT manager for authentication
	jwtManager := auth.NewJWTManager(
		config.JWT.SecretKey,
		config.JWT.TokenExpirationMinutes,
		config.JWT.RefreshExpirationDays,
	)
	appLogger.Info("JWT authentication enabled",
		zap.Int("token_expiration_minutes", config.JWT.TokenExpirationMinutes),
	)

	// Create auth middleware wrapper that converts JWT claims to UserClaims
	authMiddleware := func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error":   "unauthorized",
				"message": "missing authorization header",
			})
			c.Abort()
			return
		}

		// Extract token from "Bearer <token>" format
		var token string
		if len(authHeader) > 7 && authHeader[:7] == "Bearer " {
			token = authHeader[7:]
		} else {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error":   "unauthorized",
				"message": "invalid authorization header format",
			})
			c.Abort()
			return
		}

		// Validate token
		claims, err := jwtManager.ValidateToken(token)
		if err != nil {
			appLogger.Warn("Token validation failed",
				zap.String("error", err.Error()),
				zap.String("ip", c.ClientIP()),
			)
			c.JSON(http.StatusUnauthorized, gin.H{
				"error":   "unauthorized",
				"message": "invalid or expired token",
			})
			c.Abort()
			return
		}

		// Extract role from claims
		var role middleware.Role = middleware.RoleViewer // default
		if roles, ok := claims["roles"].([]interface{}); ok && len(roles) > 0 {
			if roleStr, ok := roles[0].(string); ok {
				if parsedRole, err := middleware.ParseRoleFromString(roleStr); err == nil {
					role = parsedRole
				}
			}
		}

		// Store user claims in context (compatible with existing middleware)
		c.Set("user", &middleware.UserClaims{
			UserID:   claims["user_id"].(string),
			Username: claims["username"].(string),
			Role:     role,
			TenantID: claims["tenant_id"].(string),
		})

		c.Next()
	}

	// API v1 routes with authentication
	v1 := r.Group("/api/v1")
	{
		// AI Insights routes (aigateway module)
		aiGroup := v1.Group("/ai-insights")
		aiGroup.Use(authMiddleware) // Require authentication
		aiGatewayHandler.RegisterRoutes(aiGroup)

		// AI Assistant routes (chat)
		assistantGroup := v1.Group("/ai-assistant")
		assistantGroup.Use(authMiddleware) // Require authentication
		aiAssistantHandler.RegisterRoutes(assistantGroup)

		// Reports routes (AI-powered analysis)
		reportsGroup := v1.Group("/reports")
		reportsGroup.Use(authMiddleware) // Require authentication
		reportsHandler.RegisterRoutes(reportsGroup)
	}

	// Setup HTTP server
	srv := &http.Server{
		Addr:         fmt.Sprintf(":%d", config.Port),
		Handler:      r,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	// Start server in goroutine
	go func() {
		appLogger.Info("Server starting", zap.Int("port", config.Port))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			appLogger.Fatal("Server failed to start", zap.Error(err))
		}
	}()

	appLogger.Info("🚀 CogniNexus AI Service started successfully",
		zap.Int("port", config.Port),
		zap.String("env", config.Env),
		zap.Bool("ai_enabled", config.AI.Enabled),
		zap.String("ai_provider", config.AI.Provider),
	)

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	appLogger.Info("Shutting down AI service...")

	// Graceful shutdown
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer shutdownCancel()

	// Shutdown HTTP server
	if err := srv.Shutdown(shutdownCtx); err != nil {
		appLogger.Error("Server forced to shutdown", zap.Error(err))
	}

	appLogger.Info("AI Service exited")
}

// Config holds application configuration
type Config struct {
	Env      string
	Port     int
	Version  string
	Database struct {
		Host     string
		Port     int
		User     string
		Password string
		Name     string
		SSLMode  string
		MaxConns int
	}
	AI struct {
		Enabled  bool
		Provider string
		APIKey   string
		BaseURL  string
	}
	JWT struct {
		SecretKey              string
		TokenExpirationMinutes int
		RefreshExpirationDays  int
	}
}

// loadConfig loads configuration from environment variables
func loadConfig() *Config {
	config := &Config{
		Env:     getEnv("ENV", "development"),
		Port:    getEnvAsInt("PORT", 8093), // Default port for AI service
		Version: getEnv("VERSION", "1.0.0"),
	}

	// Database configuration
	config.Database.Host = getEnv("DB_HOST", "localhost")
	config.Database.Port = getEnvAsInt("DB_PORT", 5432)
	config.Database.User = getEnv("DB_USER", "cogninexus")
	config.Database.Password = getEnv("DB_PASSWORD", "")
	config.Database.Name = getEnv("DB_NAME", "cogninexus")
	config.Database.SSLMode = getEnv("DB_SSLMODE", "disable")
	config.Database.MaxConns = getEnvAsInt("DB_MAX_CONNS", 25)

	// AI configuration
	config.AI.Enabled = getEnvAsBool("AI_ENABLED", false)
	config.AI.Provider = getEnv("AI_PROVIDER", "openai")
	config.AI.APIKey = getEnv("AI_API_KEY", "")
	config.AI.BaseURL = getEnv("AI_BASE_URL", "")

	// JWT configuration
	config.JWT.SecretKey = getEnv("JWT_SECRET_KEY", "your-secret-key-change-in-production")
	config.JWT.TokenExpirationMinutes = getEnvAsInt("JWT_TOKEN_EXPIRATION_MINUTES", 15)
	config.JWT.RefreshExpirationDays = getEnvAsInt("JWT_REFRESH_EXPIRATION_DAYS", 7)

	return config
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvAsInt(key string, defaultValue int) int {
	valueStr := getEnv(key, "")
	if valueStr == "" {
		return defaultValue
	}
	var value int
	if _, err := fmt.Sscanf(valueStr, "%d", &value); err != nil {
		return defaultValue
	}
	return value
}

func getEnvAsBool(key string, defaultValue bool) bool {
	valueStr := getEnv(key, "")
	if valueStr == "" {
		return defaultValue
	}
	return valueStr == "true" || valueStr == "1" || valueStr == "yes"
}
