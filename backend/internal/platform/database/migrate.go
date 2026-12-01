package database

import (
	"context"
	"fmt"
	"io/fs"
	"log"
	"sort"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/manubodhi/digital-marketing-assistant/backend/sql/schema"
)

// RunMigrations executes embedded idempotent SQL schema files in lexical order.
func RunMigrations(ctx context.Context, pool *pgxpool.Pool) error {
	if err := pool.Ping(ctx); err != nil {
		log.Printf("Warning: Skipping migrations because database is unreachable: %v", err)
		return nil
	}

	entries, err := fs.ReadDir(schema.Files, ".")
	if err != nil {
		return fmt.Errorf("failed to read embedded schema dir: %w", err)
	}

	var files []string
	for _, entry := range entries {
		if !entry.IsDir() && len(entry.Name()) > 4 && entry.Name()[len(entry.Name())-4:] == ".sql" {
			files = append(files, entry.Name())
		}
	}
	sort.Strings(files)

	// Only apply incremental migrations >= 002 on existing databases where 001 tables already exist;
	// if users table doesn't exist yet, execute all files in order.
	var usersExists bool
	if err := pool.QueryRow(ctx, "SELECT to_regclass('public.users') IS NOT NULL").Scan(&usersExists); err != nil {
		return fmt.Errorf("failed to inspect database schema: %w", err)
	}

	for _, name := range files {
		if usersExists && name == "001_initial_schema.sql" {
			continue
		}
		sqlBytes, err := schema.Files.ReadFile(name)
		if err != nil {
			return fmt.Errorf("failed to read migration %s: %w", name, err)
		}
		if _, err := pool.Exec(ctx, string(sqlBytes)); err != nil {
			return fmt.Errorf("failed to execute migration %s: %w", name, err)
		}
		log.Printf("Applied migration: %s", name)
	}

	return nil
}
