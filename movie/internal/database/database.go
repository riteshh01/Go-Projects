
package database

import (
	"context"
	"fmt"
	"movie/internal/config"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func ConnectDB(cfg *config.Config) (*pgxpool.Pool, error) {

	// creating Data Source Name
	// ye postgres sql connection string hai
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		cfg.DBHost,
		cfg.DBPort,
		cfg.DBUser,
		cfg.DBPassword,
		cfg.DBName,
		cfg.DBSSLMode,
	)

	// here pasrsing the DB configuration => structured configuration object
	poolConfig, err := pgxpool.ParseConfig(dsn)

	if err != nil {
		return nil, fmt.Errorf("unable to parse DB config: %w", err)
	}

	poolConfig.MaxConns = 10
	poolConfig.MinConns = 0

	// creating connection pool
	pool, err := pgxpool.NewWithConfig(
		context.Background(),
		poolConfig,
	)

	if err != nil {
		return nil, fmt.Errorf("unable to connect to database: %w", err)
	}

	// verifying database connection
	ctx, cancel := context.WithTimeout(
		// this one creates an empty context
		// dekho context ye ye major builtin functions hai WithTimeout, WithCancel, Done() aur Err() isko sahi se likhna hai bss
		context.Background(),
		5*time.Second,
	)
	// current function return hone se just pehle ye function execute hoga
	defer cancel()

	err = pool.Ping(ctx)

	if err != nil {
		pool.Close()
		return nil, fmt.Errorf("unable to ping database: %w", err)
	}

	return pool, nil
}
