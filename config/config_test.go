package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDefault(t *testing.T) {
	cfg := Default()

	if cfg.Env != "development" {
		t.Errorf("expected default Env to be 'development', got %q", cfg.Env)
	}
	if cfg.HTTPAddr != ":8080" {
		t.Errorf("expected default HTTPAddr to be ':8080', got %q", cfg.HTTPAddr)
	}
	if cfg.LogLevel != "info" {
		t.Errorf("expected default LogLevel to be 'info', got %q", cfg.LogLevel)
	}
	if cfg.Database.Postgres == nil {
		t.Errorf("expected default Database.Postgres to be non-nil")
		return
	}
	if cfg.Database.Postgres.Host != "localhost" {
		t.Errorf("expected default Database.Postgres.Host to be 'localhost', got %q", cfg.Database.Postgres.Host)
	}
	if cfg.Database.Postgres.Port != "5432" {
		t.Errorf("expected default Database.Postgres.Port to be '5432', got %q", cfg.Database.Postgres.Port)
	}
	if cfg.Database.Postgres.User != "postgres" {
		t.Errorf("expected default Database.Postgres.User to be 'postgres', got %q", cfg.Database.Postgres.User)
	}
	if cfg.Database.Postgres.Password != "" {
		t.Errorf("expected default Database.Postgres.Password to be empty, got %q", cfg.Database.Postgres.Password)
	}
	if cfg.Database.Postgres.Name != "boilerplate" {
		t.Errorf("expected default Database.Postgres.Name to be 'boilerplate', got %q", cfg.Database.Postgres.Name)
	}
	if cfg.Database.Postgres.SSLMode != "disable" {
		t.Errorf("expected default Database.Postgres.SSLMode to be 'disable', got %q", cfg.Database.Postgres.SSLMode)
	}
	if cfg.Database.Postgres.MaxConns != 10 {
		t.Errorf("expected default Database.Postgres.MaxConns to be 10, got %d", cfg.Database.Postgres.MaxConns)
	}
	if cfg.Database.Postgres.MinConns != 2 {
		t.Errorf("expected default Database.Postgres.MinConns to be 2, got %d", cfg.Database.Postgres.MinConns)
	}
	if cfg.Database.Postgres.MaxConnLifetime != "1h" {
		t.Errorf("expected default Database.Postgres.MaxConnLifetime to be '1h', got %q", cfg.Database.Postgres.MaxConnLifetime)
	}
	if cfg.Database.Postgres.MaxConnIdleTime != "30m" {
		t.Errorf("expected default Database.Postgres.MaxConnIdleTime to be '30m', got %q", cfg.Database.Postgres.MaxConnIdleTime)
	}
	if cfg.CORSOrigins != "*" {
		t.Errorf("expected default CORSOrigins to be '*', got %q", cfg.CORSOrigins)
	}
}

func TestLoad_FromFile(t *testing.T) {
	tmpDir := t.TempDir()
	yamlContent := `
env: production
http_addr: ":9000"
log_level: debug
database:
  postgres:
    host: db.example.com
    port: "5433"
    user: testuser
    password: testpass
    name: testdb
    sslmode: require
    max_conns: 50
    min_conns: 5
    max_conn_lifetime: "2h"
    max_conn_idle_time: "15m"
cors_origins: "https://example.com"
`
	configPath := filepath.Join(tmpDir, "config.yaml")
	if err := os.WriteFile(configPath, []byte(yamlContent), 0600); err != nil {
		t.Fatalf("failed to write temp config file: %v", err)
	}

	cfg, err := Load(configPath)
	if err != nil {
		t.Fatalf("unexpected error loading config: %v", err)
	}

	if cfg.Env != "production" {
		t.Errorf("expected Env 'production', got %q", cfg.Env)
	}
	if cfg.HTTPAddr != ":9000" {
		t.Errorf("expected HTTPAddr ':9000', got %q", cfg.HTTPAddr)
	}
	if cfg.LogLevel != "debug" {
		t.Errorf("expected LogLevel 'debug', got %q", cfg.LogLevel)
	}
	if cfg.Database.Postgres == nil {
		t.Errorf("expected Database.Postgres to be non-nil")
		return
	}
	if cfg.Database.Postgres.Host != "db.example.com" {
		t.Errorf("expected Database.Postgres.Host 'db.example.com', got %q", cfg.Database.Postgres.Host)
	}
	if cfg.Database.Postgres.Port != "5433" {
		t.Errorf("expected Database.Postgres.Port '5433', got %q", cfg.Database.Postgres.Port)
	}
	if cfg.Database.Postgres.User != "testuser" {
		t.Errorf("expected Database.Postgres.User 'testuser', got %q", cfg.Database.Postgres.User)
	}
	if cfg.Database.Postgres.Password != "testpass" {
		t.Errorf("expected Database.Postgres.Password 'testpass', got %q", cfg.Database.Postgres.Password)
	}
	if cfg.Database.Postgres.Name != "testdb" {
		t.Errorf("expected Database.Postgres.Name 'testdb', got %q", cfg.Database.Postgres.Name)
	}
	if cfg.Database.Postgres.SSLMode != "require" {
		t.Errorf("expected Database.Postgres.SSLMode 'require', got %q", cfg.Database.Postgres.SSLMode)
	}
	if cfg.Database.Postgres.MaxConns != 50 {
		t.Errorf("expected Database.Postgres.MaxConns to be 50, got %d", cfg.Database.Postgres.MaxConns)
	}
	if cfg.Database.Postgres.MinConns != 5 {
		t.Errorf("expected Database.Postgres.MinConns to be 5, got %d", cfg.Database.Postgres.MinConns)
	}
	if cfg.Database.Postgres.MaxConnLifetime != "2h" {
		t.Errorf("expected Database.Postgres.MaxConnLifetime to be '2h', got %q", cfg.Database.Postgres.MaxConnLifetime)
	}
	if cfg.Database.Postgres.MaxConnIdleTime != "15m" {
		t.Errorf("expected Database.Postgres.MaxConnIdleTime to be '15m', got %q", cfg.Database.Postgres.MaxConnIdleTime)
	}
	if cfg.CORSOrigins != "https://example.com" {
		t.Errorf("expected CORSOrigins 'https://example.com', got %q", cfg.CORSOrigins)
	}
}

func TestLoad_EnvOverrides(t *testing.T) {
	tmpDir := t.TempDir()
	yamlContent := `
env: development
http_addr: ":8080"
database:
  postgres:
    host: default-host
    port: "5432"
    user: default-user
    password: default-pass
    name: default-db
    sslmode: disable
`
	configPath := filepath.Join(tmpDir, "config.yaml")
	if err := os.WriteFile(configPath, []byte(yamlContent), 0600); err != nil {
		t.Fatalf("failed to write temp config file: %v", err)
	}

	t.Setenv("APP_ENV", "staging")
	t.Setenv("HTTP_ADDR", ":7070")
	t.Setenv("DB_HOST", "override-host")
	t.Setenv("DB_PASSWORD", "override-pass")

	cfg, err := Load(configPath)
	if err != nil {
		t.Fatalf("unexpected error loading config: %v", err)
	}

	if cfg.Env != "staging" {
		t.Errorf("expected Env 'staging', got %q", cfg.Env)
	}
	if cfg.HTTPAddr != ":7070" {
		t.Errorf("expected HTTPAddr ':7070', got %q", cfg.HTTPAddr)
	}
	if cfg.Database.Postgres == nil {
		t.Errorf("expected Database.Postgres to be non-nil")
		return
	}
	if cfg.Database.Postgres.Host != "override-host" {
		t.Errorf("expected Database.Postgres.Host override, got %q", cfg.Database.Postgres.Host)
	}
	if cfg.Database.Postgres.Password != "override-pass" {
		t.Errorf("expected Database.Postgres.Password override, got %q", cfg.Database.Postgres.Password)
	}
	// Unchanged fields should retain default values
	if cfg.Database.Postgres.Port != "5432" {
		t.Errorf("expected Database.Postgres.Port '5432' (unchanged), got %q", cfg.Database.Postgres.Port)
	}
	if cfg.Database.Postgres.User != "default-user" {
		t.Errorf("expected Database.Postgres.User 'default-user' (unchanged), got %q", cfg.Database.Postgres.User)
	}
}

func TestLoad_NonExistentCustomFile(t *testing.T) {
	_, err := Load("non-existent-custom-file.yaml")
	if err == nil {
		t.Fatal("expected error for non-existent custom config file, got nil")
	}
}

func TestLoad_InvalidYAML(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "invalid.yaml")
	if err := os.WriteFile(configPath, []byte("invalid: [yaml: content"), 0600); err != nil {
		t.Fatalf("failed to write temp config file: %v", err)
	}

	_, err := Load(configPath)
	if err == nil {
		t.Fatal("expected error for invalid YAML file, got nil")
	}
}

func TestPostgresDSN(t *testing.T) {
	tests := []struct {
		name     string
		cfg      Config
		expected string
	}{
		{
			name: "with password",
			cfg: Config{
				Database: Database{
					Postgres: &PostgresConfig{
						User:     "testuser",
						Password: "testpass",
						Host:     "localhost",
						Port:     "5432",
						Name:     "testdb",
						SSLMode:  "disable",
					},
				},
			},
			expected: "postgres://testuser:testpass@localhost:5432/testdb?sslmode=disable",
		},
		{
			name: "with special characters in password",
			cfg: Config{
				Database: Database{
					Postgres: &PostgresConfig{
						User:     "user",
						Password: "p@ss:word",
						Host:     "db.example.com",
						Port:     "5433",
						Name:     "mydb",
						SSLMode:  "require",
					},
				},
			},
			expected: "postgres://user:p@ss:word@db.example.com:5433/mydb?sslmode=require",
		},
		{
			name: "without password returns empty",
			cfg: Config{
				Database: Database{
					Postgres: &PostgresConfig{
						User:     "user",
						Password: "",
						Host:     "localhost",
						Port:     "5432",
						Name:     "testdb",
						SSLMode:  "disable",
					},
				},
			},
			expected: "",
		},
		{
			name: "nil postgres config returns empty",
			cfg: Config{
				Database: Database{
					Postgres: nil,
				},
			},
			expected: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.cfg.PostgresDSN()
			if result != tt.expected {
				t.Errorf("PostgresDSN() = %q, want %q", result, tt.expected)
			}
		})
	}
}
