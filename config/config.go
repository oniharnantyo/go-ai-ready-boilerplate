// Package config loads the application configuration from a YAML file
// (default: config.yaml) with environment variable overrides.
package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// PostgresConfig holds PostgreSQL-specific connection configuration.
type PostgresConfig struct {
	Host     string `yaml:"host"`
	Port     string `yaml:"port"`
	User     string `yaml:"user"`
	Password string `yaml:"password"`
	Name     string `yaml:"name"`
	SSLMode  string `yaml:"sslmode"`

	// Connection pool settings
	MaxConns        int32  `yaml:"max_conns"`          // Maximum number of connections (0 = unlimited)
	MinConns        int32  `yaml:"min_conns"`          // Minimum number of idle connections
	MaxConnLifetime string `yaml:"max_conn_lifetime"`  // Maximum time a connection can be reused (e.g., "1h")
	MaxConnIdleTime string `yaml:"max_conn_idle_time"` // Maximum time a connection can be idle (e.g., "30m")
}

// Database holds database connection configuration.
type Database struct {
	Postgres *PostgresConfig `yaml:"postgres"`
}

// Config holds every runtime setting of the service.
type Config struct {
	Env         string   `yaml:"env"`
	HTTPAddr    string   `yaml:"http_addr"`
	LogLevel    string   `yaml:"log_level"`
	Database    Database `yaml:"database"`
	CORSOrigins string   `yaml:"cors_origins"`
}

// Default returns the default configuration.
func Default() Config {
	return Config{
		Env:      "development",
		HTTPAddr: ":8080",
		LogLevel: "info",
		Database: Database{
			Postgres: &PostgresConfig{
				Host:            "localhost",
				Port:            "5432",
				User:            "postgres",
				Password:        "",
				Name:            "boilerplate",
				SSLMode:         "disable",
				MaxConns:        10,    // Reasonable default for most apps
				MinConns:        2,     // Keep 2 idle connections ready
				MaxConnLifetime: "1h",  // Reuse connections for up to 1 hour
				MaxConnIdleTime: "30m", // Close idle connections after 30 min
			},
		},
		CORSOrigins: "*",
	}
}

// Load reads configuration from a YAML file at the specified path (or "config.yaml"
// if none is provided) and applies environment variable overrides.
func Load(path ...string) (Config, error) {
	filePath := "config.yaml"
	if len(path) > 0 && path[0] != "" {
		filePath = path[0]
	}

	cfg := Default()

	data, err := os.ReadFile(filePath)
	if err != nil {
		// If a specific custom path was given and cannot be read, report the error.
		if len(path) > 0 && path[0] != "" {
			return Config{}, fmt.Errorf("read config file %s: %w", filePath, err)
		}
		// If default config.yaml is not present, fall back to defaults + env vars.
	} else {
		expanded := os.ExpandEnv(string(data))
		if err := yaml.Unmarshal([]byte(expanded), &cfg); err != nil {
			return Config{}, fmt.Errorf("parse config file %s: %w", filePath, err)
		}
	}

	// Environment variable overrides (12-factor / container compatibility)
	if v := os.Getenv("APP_ENV"); v != "" {
		cfg.Env = v
	}
	if v := os.Getenv("HTTP_ADDR"); v != "" {
		cfg.HTTPAddr = v
	}
	if v := os.Getenv("LOG_LEVEL"); v != "" {
		cfg.LogLevel = v
	}
	// Individual postgres field overrides
	if cfg.Database.Postgres == nil {
		cfg.Database.Postgres = &PostgresConfig{}
	}
	if v := os.Getenv("DB_HOST"); v != "" {
		cfg.Database.Postgres.Host = v
	}
	if v := os.Getenv("DB_PORT"); v != "" {
		cfg.Database.Postgres.Port = v
	}
	if v := os.Getenv("DB_USER"); v != "" {
		cfg.Database.Postgres.User = v
	}
	if v := os.Getenv("DB_PASSWORD"); v != "" {
		cfg.Database.Postgres.Password = v
	}
	if v := os.Getenv("DB_NAME"); v != "" {
		cfg.Database.Postgres.Name = v
	}
	if v := os.Getenv("DB_SSLMODE"); v != "" {
		cfg.Database.Postgres.SSLMode = v
	}
	if v := os.Getenv("CORS_ALLOWED_ORIGINS"); v != "" {
		cfg.CORSOrigins = v
	}

	return cfg, nil
}

// PostgresDSN constructs a PostgreSQL connection string from individual postgres configuration fields.
// Returns an empty string if postgres config is nil or no password is configured (in-memory store will be used).
// Uses the postgres:// scheme to match the imported golang-migrate pgx/v5 driver.
func (c *Config) PostgresDSN() string {
	if c.Database.Postgres == nil || c.Database.Postgres.Password == "" {
		return ""
	}
	return fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=%s",
		c.Database.Postgres.User,
		c.Database.Postgres.Password,
		c.Database.Postgres.Host,
		c.Database.Postgres.Port,
		c.Database.Postgres.Name,
		c.Database.Postgres.SSLMode,
	)
}
