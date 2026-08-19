package store

import (
	"context"
	"testing"
)

func TestFailedMigrationDoesNotAdvanceVersion(t *testing.T) {
	ctx := context.Background()
	database := newTestDatabase(t)
	original := migrations
	migrations = append(append([]migration(nil), original...), migration{version: 999, statements: []string{`CREATE TABLE migration_probe(id TEXT PRIMARY KEY)`, `THIS IS NOT VALID SQL`}})
	defer func() { migrations = original }()
	if err := database.Migrate(ctx); err == nil {
		t.Fatal("expected migration failure")
	}
	var versions int
	if err := database.SQL().QueryRowContext(ctx, `SELECT COUNT(*) FROM schema_migrations WHERE version=999`).Scan(&versions); err != nil {
		t.Fatal(err)
	}
	var tables int
	if err := database.SQL().QueryRowContext(ctx, `SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name='migration_probe'`).Scan(&tables); err != nil {
		t.Fatal(err)
	}
	if versions != 0 || tables != 0 {
		t.Fatalf("failed migration escaped rollback: versions=%d tables=%d", versions, tables)
	}
}
