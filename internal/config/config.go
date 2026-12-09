package config

import (
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

// Config holds all runtime configuration loaded from .env and process environment variables.
type Config struct {
	EnvFile            string
	AppEnv             string
	ServerPort         string
	InstanceID         string
	CORSAllowedOrigins []string
	ReadTimeout        time.Duration
	WriteTimeout       time.Duration
	IdleTimeout        time.Duration
	RequestTimeout     time.Duration
	ShutdownTimeout    time.Duration
	AutoMigrate        bool
	DB                 DBConfig
}

// DBConfig holds PostgreSQL connectivity and bounded pool settings.
type DBConfig struct {
	URL               string
	Host              string
	Port              int
	User              string
	Password          string
	Name              string
	SSLMode           string
	MaxConns          int32
	MinConns          int32
	MaxConnLifetime   time.Duration
	MaxConnIdleTime   time.Duration
	HealthCheckPeriod time.Duration
	ConnectTimeout    time.Duration
}

// DSN builds a PostgreSQL connection URI from DATABASE_URL or individual DB_* fields.
func (d DBConfig) DSN() string {
	if strings.TrimSpace(d.URL) != "" {
		return d.URL
	}

	u := &url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(d.User, d.Password),
		Host:   fmt.Sprintf("%s:%d", d.Host, d.Port),
		Path:   d.Name,
	}
	q := url.Values{}
	q.Set("sslmode", d.SSLMode)
	u.RawQuery = q.Encode()
	return u.String()
}

// Load reads environment variables (loading .env if present) and validates the resulting Config.
// Existing process environment variables always take precedence over .env entries.
func Load() (*Config, error) {
	loadedEnvFile, err := loadEnvFile()
	if err != nil {
		return nil, err
	}

	defaultInstanceID, err := os.Hostname()
	if err != nil || strings.TrimSpace(defaultInstanceID) == "" {
		defaultInstanceID = "api-1"
	}

	cfg := &Config{
		EnvFile:            loadedEnvFile,
		AppEnv:             getEnvString("APP_ENV", "development"),
		ServerPort:         getEnvString("SERVER_PORT", "8080"),
		InstanceID:         getEnvString("INSTANCE_ID", defaultInstanceID),
		CORSAllowedOrigins: parseCSV(getEnvString("CORS_ALLOWED_ORIGINS", "*")),
		ReadTimeout:        getEnvDuration("SERVER_READ_TIMEOUT", 10*time.Second),
		WriteTimeout:       getEnvDuration("SERVER_WRITE_TIMEOUT", 15*time.Second),
		IdleTimeout:        getEnvDuration("SERVER_IDLE_TIMEOUT", 60*time.Second),
		RequestTimeout:     getEnvDuration("REQUEST_TIMEOUT", 10*time.Second),
		ShutdownTimeout:    getEnvDuration("SHUTDOWN_TIMEOUT", 15*time.Second),
		AutoMigrate:        getEnvBool("AUTO_MIGRATE", true),
		DB: DBConfig{
			URL:               getEnvExact("DATABASE_URL", ""),
			Host:              getEnvString("DB_HOST", "localhost"),
			Port:              getEnvInt("DB_PORT", 5432),
			User:              getEnvString("DB_USER", "postgres"),
			Password:          getEnvExact("DB_PASSWORD", "postgres"),
			Name:              getEnvString("DB_NAME", "appdb"),
			SSLMode:           getEnvString("DB_SSLMODE", "disable"),
			MaxConns:          int32(getEnvInt("DB_MAX_CONNS", 15)),
			MinConns:          int32(getEnvInt("DB_MIN_CONNS", 2)),
			MaxConnLifetime:   getEnvDuration("DB_MAX_CONN_LIFETIME", 30*time.Minute),
			MaxConnIdleTime:   getEnvDuration("DB_MAX_CONN_IDLE_TIME", 5*time.Minute),
			HealthCheckPeriod: getEnvDuration("DB_HEALTH_CHECK_PERIOD", 30*time.Second),
			ConnectTimeout:    getEnvDuration("DB_CONNECT_TIMEOUT", 5*time.Second),
		},
	}

	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	return cfg, nil
}

// loadEnvFile resolves and loads an .env file without overwriting existing process env vars.
func loadEnvFile() (string, error) {
	if explicit := strings.TrimSpace(os.Getenv("ENV_FILE")); explicit != "" {
		if err := godotenv.Load(explicit); err != nil {
			return "", fmt.Errorf("load env file %q: %w", explicit, err)
		}
		return explicit, nil
	}

	// Support running from repo root (.env) or cmd/api (../../.env).
	candidates := []string{".env", "../../.env"}
	for _, path := range candidates {
		info, err := os.Stat(path)
		if err == nil && !info.IsDir() {
			if err := godotenv.Load(path); err != nil {
				return "", fmt.Errorf("load env file %q: %w", path, err)
			}
			return path, nil
		}
	}

	return "", nil
}

// Validate checks required settings and sanity bounds.
func (c *Config) Validate() error {
	port, err := strconv.Atoi(c.ServerPort)
	if err != nil || port < 1 || port > 65535 {
		return fmt.Errorf("invalid SERVER_PORT %q: must be between 1 and 65535", c.ServerPort)
	}

	if strings.TrimSpace(c.InstanceID) == "" {
		return fmt.Errorf("INSTANCE_ID must not be empty")
	}

	if strings.TrimSpace(c.DB.URL) == "" {
		if strings.TrimSpace(c.DB.Host) == "" {
			return fmt.Errorf("DB_HOST must not be empty when DATABASE_URL is unset")
		}
		if c.DB.Port < 1 || c.DB.Port > 65535 {
			return fmt.Errorf("invalid DB_PORT %d: must be between 1 and 65535", c.DB.Port)
		}
		if strings.TrimSpace(c.DB.User) == "" {
			return fmt.Errorf("DB_USER must not be empty when DATABASE_URL is unset")
		}
		if strings.TrimSpace(c.DB.Name) == "" {
			return fmt.Errorf("DB_NAME must not be empty when DATABASE_URL is unset")
		}
	}

	if c.DB.MaxConns <= 0 {
		return fmt.Errorf("DB_MAX_CONNS must be greater than 0")
	}
	if c.DB.MinConns < 0 || c.DB.MinConns > c.DB.MaxConns {
		return fmt.Errorf("DB_MIN_CONNS (%d) must be between 0 and DB_MAX_CONNS (%d)", c.DB.MinConns, c.DB.MaxConns)
	}

	return nil
}

func parseCSV(raw string) []string {
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if trimmed := strings.TrimSpace(p); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}

func getEnvString(key, fallback string) string {
	if val, ok := os.LookupEnv(key); ok && strings.TrimSpace(val) != "" {
		return strings.TrimSpace(val)
	}
	return fallback
}

// getEnvExact preserves exact characters (such as spaces in passwords) when a variable is set.
func getEnvExact(key, fallback string) string {
	if val, ok := os.LookupEnv(key); ok {
		return val
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	val, ok := os.LookupEnv(key)
	if !ok || strings.TrimSpace(val) == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(strings.TrimSpace(val))
	if err != nil {
		return fallback
	}
	return parsed
}

func getEnvBool(key string, fallback bool) bool {
	val, ok := os.LookupEnv(key)
	if !ok || strings.TrimSpace(val) == "" {
		return fallback
	}
	parsed, err := strconv.ParseBool(strings.TrimSpace(val))
	if err != nil {
		return fallback
	}
	return parsed
}

func getEnvDuration(key string, fallback time.Duration) time.Duration {
	val, ok := os.LookupEnv(key)
	if !ok || strings.TrimSpace(val) == "" {
		return fallback
	}
	parsed, err := time.ParseDuration(strings.TrimSpace(val))
	if err != nil {
		return fallback
	}
	return parsed
}
