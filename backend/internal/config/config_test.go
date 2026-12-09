package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadFromEnvFileAndDSN(t *testing.T) {
	tmpDir := t.TempDir()
	envPath := filepath.Join(tmpDir, ".env.test")
	envContent := `
APP_ENV=production
SERVER_PORT=9090
INSTANCE_ID=api-test-1
DB_HOST=db.internal
DB_PORT=5433
DB_USER=appuser
DB_PASSWORD=secret
DB_NAME=appprod
DB_SSLMODE=require
DB_MAX_CONNS=20
DB_MIN_CONNS=4
AUTO_MIGRATE=false
`
	if err := os.WriteFile(envPath, []byte(envContent), 0600); err != nil {
		t.Fatalf("write temp env file: %v", err)
	}

	t.Setenv("ENV_FILE", envPath)

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() unexpected error: %v", err)
	}

	if cfg.ServerPort != "9090" {
		t.Errorf("expected ServerPort 9090, got %s", cfg.ServerPort)
	}
	if cfg.InstanceID != "api-test-1" {
		t.Errorf("expected InstanceID api-test-1, got %s", cfg.InstanceID)
	}
	if cfg.AutoMigrate {
		t.Errorf("expected AutoMigrate false")
	}

	wantDSN := "postgres://appuser:secret@db.internal:5433/appprod?sslmode=require"
	if got := cfg.DB.DSN(); got != wantDSN {
		t.Errorf("DSN() = %q, want %q", got, wantDSN)
	}
}

func TestValidateRejectsInvalidPortAndPoolBounds(t *testing.T) {
	cfg := &Config{
		ServerPort: "99999",
		InstanceID: "api-1",
		DB: DBConfig{
			Host:     "localhost",
			Port:     5432,
			User:     "postgres",
			Name:     "appdb",
			MaxConns: 10,
			MinConns: 2,
		},
	}

	if err := cfg.Validate(); err == nil {
		t.Fatal("expected Validate() to fail for invalid SERVER_PORT")
	}

	cfg.ServerPort = "8080"
	cfg.DB.MinConns = 12
	if err := cfg.Validate(); err == nil {
		t.Fatal("expected Validate() to fail when DB_MIN_CONNS > DB_MAX_CONNS")
	}
}
