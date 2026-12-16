package database

import (
	"context"
	"fmt"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func ConnectDb(ctx context.Context) (*pgxpool.Pool, error) {
	//dbURL := "jdbc:postgresql://localhost:5432/postgres"

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		return nil, fmt.Errorf("DATABASE_URL environment variable is not set")
	}
	pool, err := pgxpool.New(ctx, dbURL)

	if err != nil {
		return nil, fmt.Errorf("unable to create connection pool: %w", err)
	}

	if err := pool.Ping(ctx); err != nil {
		return nil, fmt.Errorf("unable to ping database: %w", err)
	}

	return pool, nil
}

func NewGorm(pool *pgxpool.Pool) (*gorm.DB, error) {
	sqlDb := stdlib.OpenDBFromPool(pool)

	return gorm.Open(postgres.New(postgres.Config{Conn: sqlDb}), &gorm.Config{})
}
