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

	"github.com/liqcui/cogninexus/internal/billing"
	_ "github.com/liqcui/cogninexus/internal/monitor"
	_ "github.com/liqcui/cogninexus/internal/scheduler"
	"github.com/liqcui/cogninexus/pkg/database"
	"github.com/liqcui/cogninexus/pkg/email"
	"github.com/liqcui/cogninexus/pkg/logger"
	"github.com/liqcui/cogninexus/pkg/middleware"

	// Note: AI services (aigateway, aiassistant, reports) moved to ai-service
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
	appLogger.Info("Starting CogniNexus API Server")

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

	// Initialize email service
	_ = email.NewService(&email.Config{
		SMTPHost:    config.Email.SMTPHost,
		SMTPPort:    config.Email.SMTPPort,
		Username:    config.Email.Username,
		Password:    config.Email.Password,
		FromAddress: config.Email.FromAddress,
		FromName:    config.Email.FromName,
		UseTLS:      config.Email.UseTLS,
	}, appLogger)

	appLogger.Info("Email service initialized (currently unused)")

	// Note: AI services (AI client, aigateway, aiassistant, reports) moved to ai-service (Port 8093)

	// Initialize services
	// Note: monitor.NewService requires MetricsCollector and Notifier which need Prometheus/alertmanager
	// For simplified startup, we'll comment out monitor service for now
	// monitorService := monitor.NewService(db, nil, nil)
	billingService := billing.NewDashboardService(db)

	// Initialize handlers
	// monitorHandler := monitor.NewHandler(monitorService)
	billingHandler := billing.NewDashboardHandler(billingService)

	// Initialize scheduler (disabled for now - signature mismatch)
	// reportScheduler := scheduler.NewReportScheduler(reportsService, emailService)

	// Start scheduler in background (disabled)
	// ctx, cancel := context.WithCancel(context.Background())
	// defer cancel()

	// if err := reportScheduler.Start(ctx); err != nil {
	// 	appLogger.Error("Failed to start report scheduler", zap.Error(err))
	// } else {
	// 	appLogger.Info("Report scheduler started", zap.Int("active_jobs", reportScheduler.GetActiveJobsCount()))
	// }

	// Setup Gin router
	if config.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()

	// Global middleware
	r.Use(gin.Recovery())
	r.Use(gin.Logger()) // Using gin's default logger since GinLogger() doesn't exist
	r.Use(middleware.CORSMiddleware())

	// Health check endpoint
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":    "healthy",
			"timestamp": time.Now().Unix(),
			"version":   config.Version,
		})
	})

	// API v1 routes
	v1 := r.Group("/api/v1")
	{
		// Monitor routes (disabled - requires Prometheus setup)
		// monitorGroup := v1.Group("/monitor")
		// monitorGroup.Use(middleware.AuthMiddleware())
		// monitorHandler.RegisterRoutes(monitorGroup)

		// Billing routes (auth disabled for now - requires JWT validator)
		billingGroup := v1.Group("/billing")
		// billingGroup.Use(middleware.AuthMiddleware(jwtValidator))
		billingHandler.RegisterRoutes(billingGroup)

		// Note: AI routes moved to ai-service (Port 8093)
		// - /api/v1/ai-insights/* → ai-service
		// - /api/v1/ai-assistant/* → ai-service
		// - /api/v1/reports/* → ai-service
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

	appLogger.Info("🚀 CogniNexus API Server started successfully",
		zap.Int("port", config.Port),
		zap.String("env", config.Env),
	)

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	appLogger.Info("Shutting down server...")

	// Graceful shutdown
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer shutdownCancel()

	// Stop scheduler (disabled)
	// reportScheduler.Stop()
	// appLogger.Info("Report scheduler stopped")

	// Shutdown HTTP server
	if err := srv.Shutdown(shutdownCtx); err != nil {
		appLogger.Error("Server forced to shutdown", zap.Error(err))
	}

	appLogger.Info("Server exited")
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
	Email struct {
		SMTPHost    string
		SMTPPort    int
		Username    string
		Password    string
		FromAddress string
		FromName    string
		UseTLS      bool
	}
	// Note: AI configuration removed - moved to ai-service
}

// loadConfig loads configuration from environment variables
func loadConfig() *Config {
	config := &Config{
		Env:     getEnv("ENV", "development"),
		Port:    getEnvAsInt("PORT", 8000),
		Version: getEnv("VERSION", "2.0.0"),
	}

	// Database configuration
	config.Database.Host = getEnv("DB_HOST", "localhost")
	config.Database.Port = getEnvAsInt("DB_PORT", 5432)
	config.Database.User = getEnv("DB_USER", "cogninexus")
	config.Database.Password = getEnv("DB_PASSWORD", "")
	config.Database.Name = getEnv("DB_NAME", "cogninexus")
	config.Database.SSLMode = getEnv("DB_SSLMODE", "disable")
	config.Database.MaxConns = getEnvAsInt("DB_MAX_CONNS", 25)

	// Email configuration
	config.Email.SMTPHost = getEnv("SMTP_HOST", "smtp.gmail.com")
	config.Email.SMTPPort = getEnvAsInt("SMTP_PORT", 587)
	config.Email.Username = getEnv("SMTP_USERNAME", "")
	config.Email.Password = getEnv("SMTP_PASSWORD", "")
	config.Email.FromAddress = getEnv("EMAIL_FROM_ADDRESS", "noreply@cogninexus.com")
	config.Email.FromName = getEnv("EMAIL_FROM_NAME", "CogniNexus")
	config.Email.UseTLS = getEnvAsBool("SMTP_USE_TLS", true)

	// Note: AI configuration removed - moved to ai-service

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
	if value, err := fmt.Sscanf(valueStr, "%d", new(int)); err == nil && value == 1 {
		var result int
		fmt.Sscanf(valueStr, "%d", &result)
		return result
	}
	return defaultValue
}

func getEnvAsBool(key string, defaultValue bool) bool {
	valueStr := getEnv(key, "")
	if valueStr == "true" || valueStr == "1" {
		return true
	}
	if valueStr == "false" || valueStr == "0" {
		return false
	}
	return defaultValue
}
