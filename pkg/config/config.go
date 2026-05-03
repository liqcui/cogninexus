package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/spf13/viper"
)

// Config holds the application configuration
type Config struct {
	Server     ServerConfig     `mapstructure:"server"`
	Database   DatabaseConfig   `mapstructure:"database"`
	Redis      RedisConfig      `mapstructure:"redis"`
	Consul     ConsulConfig     `mapstructure:"consul"`
	Messaging  MessagingConfig  `mapstructure:"messaging"`
	Kubernetes KubernetesConfig `mapstructure:"kubernetes"`
	Monitoring MonitoringConfig `mapstructure:"monitoring"`
	Auth       AuthConfig       `mapstructure:"auth"`
	Logger     LoggerConfig     `mapstructure:"logger"`
}

// ServerConfig contains HTTP/gRPC server settings
type ServerConfig struct {
	HTTPPort string `mapstructure:"http_port"`
	GRPCPort string `mapstructure:"grpc_port"`
	Mode     string `mapstructure:"mode"` // debug, release
}

// DatabaseConfig contains database connection settings
type DatabaseConfig struct {
	Host            string `mapstructure:"host"`
	Port            int    `mapstructure:"port"`
	User            string `mapstructure:"user"`
	Password        string `mapstructure:"password"`
	DBName          string `mapstructure:"dbname"`
	SSLMode         string `mapstructure:"sslmode"`
	MaxOpenConns    int    `mapstructure:"max_open_conns"`
	MaxIdleConns    int    `mapstructure:"max_idle_conns"`
	ConnMaxLifetime int    `mapstructure:"conn_max_lifetime"` // seconds
}

// RedisConfig contains Redis connection settings
type RedisConfig struct {
	Addresses  []string `mapstructure:"addresses"`
	Password   string   `mapstructure:"password"`
	DB         int      `mapstructure:"db"`
	PoolSize   int      `mapstructure:"pool_size"`
	MaxRetries int      `mapstructure:"max_retries"`
}

// ConsulConfig contains Consul connection settings
type ConsulConfig struct {
	Enabled       bool   `mapstructure:"enabled"`
	Address       string `mapstructure:"address"`
	Datacenter    string `mapstructure:"datacenter"`
	Token         string `mapstructure:"token"`
	Scheme        string `mapstructure:"scheme"` // http or https
	RegistryMode  string `mapstructure:"registry_mode"` // static, consul, hybrid
	CheckTTL      int    `mapstructure:"check_ttl"` // seconds
	DeregisterTTL int    `mapstructure:"deregister_ttl"` // seconds
}

// MessagingConfig contains message queue settings
type MessagingConfig struct {
	Type      string      `mapstructure:"type"` // nats, kafka
	NATS      NATSConfig  `mapstructure:"nats"`
	Kafka     KafkaConfig `mapstructure:"kafka"`
}

// NATSConfig contains NATS settings
type NATSConfig struct {
	URL         string `mapstructure:"url"`
	ClusterID   string `mapstructure:"cluster_id"`
	ClientID    string `mapstructure:"client_id"`
	MaxReconnect int    `mapstructure:"max_reconnect"`
}

// KafkaConfig contains Kafka settings
type KafkaConfig struct {
	Brokers []string `mapstructure:"brokers"`
	GroupID string   `mapstructure:"group_id"`
}

// KubernetesConfig contains Kubernetes client settings
type KubernetesConfig struct {
	InCluster  bool   `mapstructure:"in_cluster"`
	Kubeconfig string `mapstructure:"kubeconfig"`
	Namespace  string `mapstructure:"namespace"`
}

// MonitoringConfig contains monitoring settings
type MonitoringConfig struct {
	Enabled           bool   `mapstructure:"enabled"`
	PrometheusAddress string `mapstructure:"prometheus_address"`
	MetricsPort       string `mapstructure:"metrics_port"`
	TracingEnabled    bool   `mapstructure:"tracing_enabled"`
	JaegerEndpoint    string `mapstructure:"jaeger_endpoint"`
}

// AuthConfig contains authentication settings
type AuthConfig struct {
	JWTSecret          string `mapstructure:"jwt_secret"`
	JWTExpiration      int    `mapstructure:"jwt_expiration"`      // minutes
	RefreshExpiration  int    `mapstructure:"refresh_expiration"`  // days
	PasswordBcryptCost int    `mapstructure:"password_bcrypt_cost"`
}

// LoggerConfig contains logger settings
type LoggerConfig struct {
	Level      string `mapstructure:"level"` // debug, info, warn, error
	Format     string `mapstructure:"format"` // json, text
	Output     string `mapstructure:"output"` // stdout, file
	FilePath   string `mapstructure:"file_path"`
	MaxSize    int    `mapstructure:"max_size"`    // megabytes
	MaxBackups int    `mapstructure:"max_backups"`
	MaxAge     int    `mapstructure:"max_age"` // days
}

var (
	globalConfig *Config
	once         sync.Once
	mu           sync.RWMutex
)

// Load loads configuration from file and environment variables
func Load(configPath string) (*Config, error) {
	v := viper.New()

	// Set config file
	if configPath != "" {
		v.SetConfigFile(configPath)
	} else {
		// Search for config in multiple paths
		v.SetConfigName("config")
		v.SetConfigType("yaml")
		v.AddConfigPath(".")
		v.AddConfigPath("./configs")
		v.AddConfigPath("/etc/cogninexus")
	}

	// Environment variables
	v.SetEnvPrefix("COGNINEXUS")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()

	// Set defaults
	setDefaults(v)

	// Read config file
	if err := v.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); ok {
			// Config file not found; use defaults
			fmt.Println("Config file not found, using defaults and environment variables")
		} else {
			return nil, fmt.Errorf("error reading config file: %w", err)
		}
	}

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("error unmarshaling config: %w", err)
	}

	// Override with environment variables for sensitive data
	if secret := os.Getenv("COGNINEXUS_AUTH_JWT_SECRET"); secret != "" {
		cfg.Auth.JWTSecret = secret
	}
	if dbPassword := os.Getenv("COGNINEXUS_DATABASE_PASSWORD"); dbPassword != "" {
		cfg.Database.Password = dbPassword
	}
	if redisPassword := os.Getenv("COGNINEXUS_REDIS_PASSWORD"); redisPassword != "" {
		cfg.Redis.Password = redisPassword
	}

	// Set global config
	mu.Lock()
	globalConfig = &cfg
	mu.Unlock()

	return &cfg, nil
}

// setDefaults sets default configuration values
func setDefaults(v *viper.Viper) {
	// Server defaults
	v.SetDefault("server.http_port", "8080")
	v.SetDefault("server.grpc_port", "9090")
	v.SetDefault("server.mode", "release")

	// Database defaults
	v.SetDefault("database.host", "localhost")
	v.SetDefault("database.port", 5432)
	v.SetDefault("database.user", "postgres")
	v.SetDefault("database.dbname", "workflow_db")
	v.SetDefault("database.sslmode", "disable")
	v.SetDefault("database.max_open_conns", 100)
	v.SetDefault("database.max_idle_conns", 10)
	v.SetDefault("database.conn_max_lifetime", 3600)

	// Redis defaults
	v.SetDefault("redis.addresses", []string{"localhost:6379"})
	v.SetDefault("redis.db", 0)
	v.SetDefault("redis.pool_size", 10)
	v.SetDefault("redis.max_retries", 3)

	// Consul defaults
	v.SetDefault("consul.address", "localhost:8500")
	v.SetDefault("consul.datacenter", "dc1")

	// Messaging defaults
	v.SetDefault("messaging.type", "nats")
	v.SetDefault("messaging.nats.url", "nats://localhost:4222")
	v.SetDefault("messaging.nats.max_reconnect", 10)

	// Kubernetes defaults
	v.SetDefault("kubernetes.in_cluster", false)
	v.SetDefault("kubernetes.kubeconfig", filepath.Join(os.Getenv("HOME"), ".kube", "config"))
	v.SetDefault("kubernetes.namespace", "default")

	// Monitoring defaults
	v.SetDefault("monitoring.enabled", true)
	v.SetDefault("monitoring.prometheus_address", "http://localhost:9090")
	v.SetDefault("monitoring.metrics_port", "9091")
	v.SetDefault("monitoring.tracing_enabled", false)

	// Auth defaults
	v.SetDefault("auth.jwt_expiration", 15)
	v.SetDefault("auth.refresh_expiration", 7)
	v.SetDefault("auth.password_bcrypt_cost", 12)

	// Logger defaults
	v.SetDefault("logger.level", "info")
	v.SetDefault("logger.format", "json")
	v.SetDefault("logger.output", "stdout")
	v.SetDefault("logger.max_size", 100)
	v.SetDefault("logger.max_backups", 3)
	v.SetDefault("logger.max_age", 7)
}

// Get returns the global configuration
func Get() *Config {
	mu.RLock()
	defer mu.RUnlock()
	return globalConfig
}

// GetDatabaseDSN returns the PostgreSQL connection string
func (c *DatabaseConfig) GetDatabaseDSN() string {
	return fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		c.Host, c.Port, c.User, c.Password, c.DBName, c.SSLMode,
	)
}

// Validate validates the configuration
func (c *Config) Validate() error {
	if c.Server.HTTPPort == "" {
		return fmt.Errorf("server.http_port is required")
	}
	if c.Database.Host == "" {
		return fmt.Errorf("database.host is required")
	}
	if c.Auth.JWTSecret == "" {
		return fmt.Errorf("auth.jwt_secret is required")
	}
	return nil
}
