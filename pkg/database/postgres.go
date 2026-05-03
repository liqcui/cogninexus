package database

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
	"go.uber.org/zap"

	"github.com/liqcui/cogninexus/pkg/logger"
)

// PostgresConfig holds PostgreSQL configuration
type PostgresConfig struct {
	Host            string
	Port            int
	User            string
	Password        string
	DBName          string
	SSLMode         string
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime int // seconds
}

// PostgresClient wraps the PostgreSQL database connection
type PostgresClient struct {
	DB     *sql.DB
	DBX    *sqlx.DB
	logger *zap.Logger
}

// DB is an alias for PostgresClient for backward compatibility
type DB = PostgresClient

// Config is an alias for PostgresConfig
type Config = PostgresConfig

// NewDB creates a new database connection (alias for NewPostgresClient)
func NewDB(cfg *Config) (*DB, error) {
	return NewPostgresClient(*cfg)
}

// NewPostgresClient creates a new PostgreSQL client
func NewPostgresClient(cfg PostgresConfig) (*PostgresClient, error) {
	// Build DSN with proper escaping for empty password
	var dsn string
	if cfg.Password == "" {
		dsn = fmt.Sprintf(
			"host=%s port=%d user=%s dbname=%s sslmode=%s search_path=public",
			cfg.Host, cfg.Port, cfg.User, cfg.DBName, cfg.SSLMode,
		)
	} else {
		dsn = fmt.Sprintf(
			"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s search_path=public",
			cfg.Host, cfg.Port, cfg.User, cfg.Password, cfg.DBName, cfg.SSLMode,
		)
	}

	dbx, err := sqlx.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// Set connection pool settings
	dbx.SetMaxOpenConns(cfg.MaxOpenConns)
	dbx.SetMaxIdleConns(cfg.MaxIdleConns)
	dbx.SetConnMaxLifetime(time.Duration(cfg.ConnMaxLifetime) * time.Second)

	// Ping to verify connection
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := dbx.PingContext(ctx); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	client := &PostgresClient{
		DB:     dbx.DB,
		DBX:    dbx,
		logger: logger.Get().With(zap.String("component", "postgres")),
	}

	client.logger.Info("PostgreSQL connection established",
		zap.String("host", cfg.Host),
		zap.Int("port", cfg.Port),
		zap.String("database", cfg.DBName),
	)

	return client, nil
}

// Close closes the database connection
func (c *PostgresClient) Close() error {
	if c.DB != nil {
		c.logger.Info("Closing PostgreSQL connection")
		return c.DB.Close()
	}
	return nil
}

// Ping checks the database connection
func (c *PostgresClient) Ping(ctx context.Context) error {
	return c.DB.PingContext(ctx)
}

// BeginTx starts a new transaction
func (c *PostgresClient) BeginTx(ctx context.Context, opts *sql.TxOptions) (*sql.Tx, error) {
	return c.DB.BeginTx(ctx, opts)
}

// GetStats returns database statistics
func (c *PostgresClient) GetStats() sql.DBStats {
	return c.DB.Stats()
}

// HealthCheck performs a health check on the database
func (c *PostgresClient) HealthCheck(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	if err := c.Ping(ctx); err != nil {
		return fmt.Errorf("database health check failed: %w", err)
	}

	// Check if we can execute a simple query
	var result int
	err := c.DB.QueryRowContext(ctx, "SELECT 1").Scan(&result)
	if err != nil {
		return fmt.Errorf("database query check failed: %w", err)
	}

	if result != 1 {
		return fmt.Errorf("database query returned unexpected result: %d", result)
	}

	return nil
}

// Execute executes a SQL statement
func (c *PostgresClient) Execute(ctx context.Context, query string, args ...interface{}) (sql.Result, error) {
	start := time.Now()
	result, err := c.DB.ExecContext(ctx, query, args...)
	duration := time.Since(start)

	if err != nil {
		c.logger.Error("Failed to execute query",
			zap.String("query", query),
			zap.Duration("duration", duration),
			zap.Error(err),
		)
		return nil, err
	}

	c.logger.Debug("Query executed",
		zap.String("query", query),
		zap.Duration("duration", duration),
	)

	return result, nil
}

// QueryRow executes a query that returns a single row
func (c *PostgresClient) QueryRow(ctx context.Context, query string, args ...interface{}) *sql.Row {
	start := time.Now()
	row := c.DB.QueryRowContext(ctx, query, args...)
	duration := time.Since(start)

	c.logger.Debug("Query row executed",
		zap.String("query", query),
		zap.Duration("duration", duration),
	)

	return row
}

// Query executes a query that returns rows
func (c *PostgresClient) Query(ctx context.Context, query string, args ...interface{}) (*sql.Rows, error) {
	start := time.Now()
	rows, err := c.DB.QueryContext(ctx, query, args...)
	duration := time.Since(start)

	if err != nil {
		c.logger.Error("Failed to execute query",
			zap.String("query", query),
			zap.Duration("duration", duration),
			zap.Error(err),
		)
		return nil, err
	}

	c.logger.Debug("Query executed",
		zap.String("query", query),
		zap.Duration("duration", duration),
	)

	return rows, nil
}

// Get executes a query and scans the result into dest (single row)
// Uses sqlx for automatic struct scanning
func (c *PostgresClient) Get(dest interface{}, query string, args ...interface{}) error {
	return c.DBX.Get(dest, query, args...)
}

// Select executes a query and scans multiple rows into dest
// Uses sqlx for automatic struct scanning
func (c *PostgresClient) Select(dest interface{}, query string, args ...interface{}) error {
	return c.DBX.Select(dest, query, args...)
}

// Exec executes a query without returning rows
func (c *PostgresClient) Exec(query string, args ...interface{}) (sql.Result, error) {
	return c.DBX.Exec(query, args...)
}
