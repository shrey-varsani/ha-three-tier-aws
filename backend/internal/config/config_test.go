package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

// clearDBEnv clears env vars via t.Setenv and unsets them so godotenv.Load can populate from file.
func clearDBEnvForTest(t *testing.T, keys ...string) {
	t.Helper()
	for _, k := range keys {
		if orig, had := os.LookupEnv(k); had {
			t.Cleanup(func() { _ = os.Setenv(k, orig) })
		} else {
			t.Cleanup(func() { _ = os.Unsetenv(k) })
		}
		_ = os.Unsetenv(k)
	}
}

func TestLoadFromEnvFileAndDSN(t *testing.T) {
	clearDBEnvForTest(t,
		"ENV_FILE", "APP_ENV", "SERVER_PORT", "INSTANCE_ID",
		"DATABASE_URL", "DB_HOST", "DB_PORT", "DB_USER", "DB_PASSWORD",
		"DB_NAME", "DB_SSLMODE", "DB_MAX_CONNS", "DB_MIN_CONNS", "AUTO_MIGRATE",
	)

	tmpDir := t.TempDir()
	envPath := filepath.Join(tmpDir, ".env.test")
	envContent := `
APP_ENV=production
SERVER_PORT=9090
INSTANCE_ID=api-test-1
DB_HOST=db.internal
DB_PORT=5433
DB_USER=appuser
DB_PASSWORD="p@ss:word/1 2"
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

	if cfg.EnvFile != envPath {
		t.Errorf("expected EnvFile %q, got %q", envPath, cfg.EnvFile)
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

	poolCfg, err := pgxpool.ParseConfig(cfg.DB.DSN())
	if err != nil {
		t.Fatalf("pgxpool.ParseConfig() unexpected error: %v", err)
	}
	if poolCfg.ConnConfig.User != "appuser" {
		t.Errorf("expected pool user 'appuser', got %q", poolCfg.ConnConfig.User)
	}
	if poolCfg.ConnConfig.Password != "p@ss:word/1 2" {
		t.Errorf("expected exact special-char password in pgxpool config, got %q", poolCfg.ConnConfig.Password)
	}
}

func TestLoadDiscoversBackendEnvFromRepoRootAndRespectsPrecedence(t *testing.T) {
	clearDBEnvForTest(t,
		"ENV_FILE", "DATABASE_URL", "DB_HOST", "DB_PORT", "DB_USER", "DB_PASSWORD", "DB_NAME",
	)

	tmpRoot := t.TempDir()
	backendDir := filepath.Join(tmpRoot, "backend")
	if err := os.MkdirAll(backendDir, 0755); err != nil {
		t.Fatalf("mkdir backend: %v", err)
	}
	envPath := filepath.Join(backendDir, ".env")
	if err := os.WriteFile(envPath, []byte("DB_USER=fileuser\nDB_PASSWORD=filepass\nDB_NAME=filedb\n"), 0600); err != nil {
		t.Fatalf("write backend/.env: %v", err)
	}

	// Simulate running from repository root instead of backend/.
	t.Chdir(tmpRoot)

	// Pre-existing process env var must override .env value.
	t.Setenv("DB_USER", "envuser")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() unexpected error: %v", err)
	}
	if cfg.EnvFile != "backend/.env" {
		t.Errorf("expected EnvFile 'backend/.env', got %q", cfg.EnvFile)
	}
	if cfg.DB.User != "envuser" {
		t.Errorf("expected env var override DB_USER='envuser', got %q", cfg.DB.User)
	}
	if cfg.DB.Password != "filepass" {
		t.Errorf("expected DB_PASSWORD from backend/.env, got %q", cfg.DB.Password)
	}
	if cfg.DB.Name != "filedb" {
		t.Errorf("expected DB_NAME='filedb', got %q", cfg.DB.Name)
	}
}

func TestDatabaseURLTakesPrecedenceOverIndividualFields(t *testing.T) {
	dbCfg := DBConfig{
		URL:      "postgres://urluser:urlpass@dbhost:5432/urldb?sslmode=require",
		Host:     "ignored-host",
		Port:     5432,
		User:     "ignored-user",
		Password: "ignored-password",
		Name:     "ignored-db",
		SSLMode:  "disable",
	}

	if got := dbCfg.DSN(); got != dbCfg.URL {
		t.Errorf("DSN() = %q, want DATABASE_URL %q", got, dbCfg.URL)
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
