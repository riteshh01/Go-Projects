package database

import (
	"context"
	"fmt"
	"strings"
	"time"
	"todo-app/internal/config"

	"github.com/jackc/pgx/v4/pgxpool"
)

// go will automatically handle await and async ?? learn it
func ConnectDB(cfg *config.Config) (*pgxpool.Pool, error) {

	// create database url, dsn means data source name
	dsn := fmt.Sprintf("host=%s port=%s user=%s dbname=%s sslmode=%s",
		cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBName, cfg.DBSSLMode)

	if cfg.DBPassword != "" {
		escapedPassword := strings.NewReplacer(`\`, `\\`, `'`, `\'`).Replace(cfg.DBPassword)
		dsn += fmt.Sprintf(" password='%s'", escapedPassword)
	}

	poolConfig, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("Unable to parse database config: %w", err)
	}

	// here we can keep 100 max size
	poolConfig.MaxConns = 10
	poolConfig.MinConns = 2

	pool, err := pgxpool.ConnectConfig(
		context.Background(),
		poolConfig,
	)

	if err != nil {
		return nil, fmt.Errorf("Unable to connect to database: %w", err)
	}

	// context cancellation ??
	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer cancel()

	err = pool.Ping(ctx)
	if err != nil {
		pool.Close()
		return nil, fmt.Errorf("unable to connect to database: %w", err)
	}

	return pool, nil
}
