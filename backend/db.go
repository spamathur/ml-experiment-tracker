package main

import (
	"context"
	"fmt"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
)

var db *pgxpool.Pool

func connectDB() error {
	databaseURL := os.Getenv("DATABASE_URL")

	if databaseURL == "" {
		return fmt.Errorf("DATABASE_URL environment variable is not set")
	}

	pool, err := pgxpool.New(context.Background(), databaseURL)
	if err != nil {
		return fmt.Errorf("unable to create database pool: %w", err)
	}

	// pgxpool.New does not guarantee that a connection
	// has actually been established yet, so test it.
	if err := pool.Ping(context.Background()); err != nil {
		pool.Close()
		return fmt.Errorf("unable to connect to database: %w", err)
	}

	db = pool

	return nil
}
