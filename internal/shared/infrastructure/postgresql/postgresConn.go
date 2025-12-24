package postgresql

import (
	"context"
	"database/sql"
	"os"
	"time"
)

type Config struct {
	URL             string        // e.g. postgres://user:pass@localhost:5432/app?sslmode=disable
	MaxOpenConns    int           // e.g. 10–50
	MaxIdleConns    int           // e.g. 5–10
	ConnMaxLifetime time.Duration // e.g. 30 * time.Minute
	ConnMaxIdleTime time.Duration // e.g. 5 * time.Minute
}

// NewPostgres opens a pool and does a fast health check (with timeout).
func NewPostgres(cfg *Config) (*sql.DB, error) {
	if cfg == nil {
		cfg = &Config{
			URL:             os.Getenv("DATABASE_URL"),
			MaxOpenConns:    10,
			MaxIdleConns:    5,
			ConnMaxLifetime: 30 * time.Minute,
			ConnMaxIdleTime: 5 * time.Minute,
		}
	}
	dsn := cfg.URL
	if dsn == "" {
		dsn = os.Getenv("DATABASE_URL")
	}
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, err
	}

	// Pool tuning (safe defaults)
	if cfg.MaxOpenConns > 0 {
		db.SetMaxOpenConns(cfg.MaxOpenConns)
	}
	if cfg.MaxIdleConns > 0 {
		db.SetMaxIdleConns(cfg.MaxIdleConns)
	}
	if cfg.ConnMaxLifetime > 0 {
		db.SetConnMaxLifetime(cfg.ConnMaxLifetime)
	}
	if cfg.ConnMaxIdleTime > 0 {
		db.SetConnMaxIdleTime(cfg.ConnMaxIdleTime)
	}

	// Quick health check with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, err
	}
	return db, nil
}
