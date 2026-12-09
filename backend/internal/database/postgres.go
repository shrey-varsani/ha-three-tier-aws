package database

import (
	"context"
	"fmt"
	"time"

	"github.com/ha-three-tier-aws/backend/internal/config"
	"github.com/jackc/pgx/v5/pgxpool"
)

// PoolStatus summarizes PostgreSQL connection pool health and saturation metrics.
type PoolStatus struct {
	Status       string `json:"status"`
	LatencyMS    int64  `json:"latency_ms"`
	TotalConns   int32  `json:"total_conns"`
	IdleConns    int32  `json:"idle_conns"`
	AcquiredConn int32  `json:"acquired_conns"`
	MaxConns     int32  `json:"max_conns"`
}

// NewPool initializes a bounded pgxpool.Pool and verifies connectivity with a startup ping.
func NewPool(ctx context.Context, cfg config.DBConfig) (*pgxpool.Pool, error) {
	poolCfg, err := pgxpool.ParseConfig(cfg.DSN())
	if err != nil {
		return nil, fmt.Errorf("parse postgres DSN: %w", err)
	}

	// Bounded connection limits prevent multiple backend instances from exhausting DB max_connections.
	poolCfg.MaxConns = cfg.MaxConns
	poolCfg.MinConns = cfg.MinConns
	poolCfg.MaxConnLifetime = cfg.MaxConnLifetime
	poolCfg.MaxConnIdleTime = cfg.MaxConnIdleTime
	poolCfg.HealthCheckPeriod = cfg.HealthCheckPeriod
	poolCfg.ConnConfig.ConnectTimeout = cfg.ConnectTimeout

	pool, err := pgxpool.NewWithConfig(ctx, poolCfg)
	if err != nil {
		return nil, fmt.Errorf("create postgres pool: %w", err)
	}

	pingCtx, cancel := context.WithTimeout(ctx, cfg.ConnectTimeout)
	defer cancel()

	if err := pool.Ping(pingCtx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping postgres: %w", err)
	}

	return pool, nil
}

// CheckHealth pings PostgreSQL and captures pool saturation statistics.
func CheckHealth(ctx context.Context, pool *pgxpool.Pool) (PoolStatus, error) {
	start := time.Now()
	err := pool.Ping(ctx)
	latency := time.Since(start).Milliseconds()

	stats := pool.Stat()
	status := PoolStatus{
		Status:       "up",
		LatencyMS:    latency,
		TotalConns:   stats.TotalConns(),
		IdleConns:    stats.IdleConns(),
		AcquiredConn: stats.AcquiredConns(),
		MaxConns:     stats.MaxConns(),
	}

	if err != nil {
		status.Status = "down"
		return status, err
	}

	return status, nil
}
