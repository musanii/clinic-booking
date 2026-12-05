package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		log.Fatal("DATABASE_URL is required")
	}

	migration, err := os.ReadFile("migrations/001_create_tables.sql")
	if err != nil {
		log.Fatalf("read migration file (run this command from the repository root): %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		log.Fatalf("create database pool: %v", err)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		log.Fatalf("connect to database: %v", err)
	}

	tx, err := pool.Begin(ctx)
	if err != nil {
		log.Fatalf("begin migration transaction: %v", err)
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	// Simple protocol allows PostgreSQL to execute the migration's multiple
	// SQL statements in one call.
	if _, err := tx.Exec(ctx, string(migration), pgx.QueryExecModeSimpleProtocol); err != nil {
		log.Fatalf("apply 001_create_tables.sql: %v", err)
	}

	if err := tx.Commit(ctx); err != nil {
		log.Fatalf("commit migration: %v", err)
	}

	fmt.Println("Database migration applied successfully.")
}
