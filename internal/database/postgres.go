package database

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func NewPostgresPool(ctx context.Context, dsn string) (*pgxpool.Pool, error) {
	config, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("unable to parse db dsn: %w", err)
	}

	config.MaxConns = 25
	config.MinConns = 5
	config.MaxConnLifetime = 30 * time.Minute

	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, fmt.Errorf("unable to connect to database pool: %w", err)
	}

	if err := pool.Ping(ctx); err != nil {
		return nil, fmt.Errorf("unable to ping database: %w", err)
	}

	// Verify PostGIS extension is active
	var postgisVersion string
	err = pool.QueryRow(ctx, "SELECT PostGIS_Full_Version();").Scan(&postgisVersion)
	if err != nil {
		log.Printf("Warning: PostGIS extension might not be enabled yet: %v", err)
	} else {
		log.Printf("PostGIS initialized successfully: %s", postgisVersion)
	}

	return pool, nil
}

func AutoMigrate(ctx context.Context, pool *pgxpool.Pool, migrationFilePath string) error {
	content, err := os.ReadFile(migrationFilePath)
	if err != nil {
		return fmt.Errorf("failed to read migration script: %w", err)
	}

	_, err = pool.Exec(ctx, string(content))
	if err != nil {
		return fmt.Errorf("failed to execute migration: %w", err)
	}

	log.Println("Database migration completed successfully.")
	return nil
}
