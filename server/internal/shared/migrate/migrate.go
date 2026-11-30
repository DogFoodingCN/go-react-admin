// Package migrate provides a lightweight versioned SQL migration runner.
// Migrations are embedded SQL files in the sql/ subdirectory, named
// NNN_description.sql (e.g. 001_rbac_schema.sql).
// The runner tracks applied versions in a schema_migrations table and is
// safe to call multiple times (idempotent).
package migrate

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
	"io/fs"
	"log/slog"
	"sort"
	"strings"

	"gorm.io/gorm"
)

//go:embed sql/*.sql
var sqlFS embed.FS

// advisoryLockKey is a stable 64-bit key used as a PostgreSQL advisory lock
// to serialise concurrent migration runners (e.g. multiple pods starting
// simultaneously).  The numeric value is arbitrary but must be constant.
const advisoryLockKey = int64(0x5243424D49475231) // "RCBMIGR1"

// Run executes all pending SQL migrations against gdb.
// It creates the schema_migrations table if necessary, then applies any
// file whose version prefix has not yet been recorded.
//
// All work — advisory lock acquisition, DDL, and each migration transaction —
// is performed on a single dedicated *sql.Conn so the lock session cannot
// diverge from the executing session.
//
// On PostgreSQL, pg_advisory_lock serialises concurrent migration runners
// (e.g. multiple pods starting simultaneously).  On other databases
// (e.g. SQLite for tests) the lock call fails gracefully and migrations
// proceed unlocked.
//
// If the advisory-lock release fails, Run returns an error (even when
// migrations themselves succeeded) so the caller can observe the condition.
func Run(gdb *gorm.DB) (retErr error) {
	if gdb == nil {
		return fmt.Errorf("migrate: db is nil")
	}

	sqlDB, dbErr := gdb.DB()
	if dbErr != nil {
		return fmt.Errorf("migrate: get sql.DB: %w", dbErr)
	}

	ctx := context.Background()

	// Acquire a dedicated connection so that:
	//   (a) the advisory lock and all migration SQL run on the same session, and
	//   (b) the deferred unlock targets exactly the session that holds the lock.
	conn, connErr := sqlDB.Conn(ctx)
	if connErr != nil {
		return fmt.Errorf("migrate: acquire connection: %w", connErr)
	}

	// locked tracks whether the advisory lock was actually acquired so that
	// we only attempt an unlock when needed.
	locked := false

	defer func() {
		if locked {
			if _, unlockErr := conn.ExecContext(ctx,
				"SELECT pg_advisory_unlock($1)", advisoryLockKey); unlockErr != nil {
				slog.Error("migrate: advisory lock release failed", "err", unlockErr)
				// Surface unlock failure to the caller (overrides nil retErr).
				if retErr == nil {
					retErr = fmt.Errorf("migrate: advisory lock release: %w", unlockErr)
				}
			}
		}
		if closeErr := conn.Close(); closeErr != nil {
			slog.Warn("migrate: connection close failed", "err", closeErr)
		}
	}()

	// Attempt to acquire a PostgreSQL session-level advisory lock.
	// Falls back gracefully on non-PostgreSQL databases (e.g. SQLite for tests):
	// pg_advisory_lock is unknown → error → we proceed unlocked with a warning.
	if _, lockErr := conn.ExecContext(ctx,
		"SELECT pg_advisory_lock($1)", advisoryLockKey); lockErr == nil {
		locked = true
	} else {
		slog.Warn("migrate: advisory lock not acquired, proceeding without lock", "err", lockErr)
	}

	// Ensure tracking table exists. Run directly on the dedicated conn so this
	// statement is part of the same session that holds the advisory lock.
	if _, err := conn.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (
		version    VARCHAR(32) PRIMARY KEY,
		applied_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	)`); err != nil {
		return fmt.Errorf("migrate: create schema_migrations: %w", err)
	}

	// Load already-applied versions using the same conn.
	applied, err := loadAppliedConn(ctx, conn)
	if err != nil {
		return fmt.Errorf("migrate: load applied: %w", err)
	}

	// Collect migration files.
	entries, err := fs.ReadDir(sqlFS, "sql")
	if err != nil {
		return fmt.Errorf("migrate: read sql dir: %w", err)
	}

	sort.Slice(entries, func(i, j int) bool {
		return entries[i].Name() < entries[j].Name()
	})

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".sql") {
			continue
		}

		version := versionFromName(entry.Name())
		if applied[version] {
			slog.Debug("migration already applied", "version", version)
			continue
		}

		content, err := sqlFS.ReadFile("sql/" + entry.Name())
		if err != nil {
			return fmt.Errorf("migrate: read %s: %w", entry.Name(), err)
		}

		slog.Info("applying migration", "version", version, "file", entry.Name())
		if err := runMigrationConn(ctx, conn, version, string(content)); err != nil {
			return fmt.Errorf("migrate: apply %s: %w", entry.Name(), err)
		}
	}

	return nil
}

// versionFromName extracts the numeric prefix from a filename like "001_foo.sql".
func versionFromName(name string) string {
	return strings.TrimSuffix(name, ".sql")
}

// loadAppliedConn reads already-applied versions via the dedicated connection.
func loadAppliedConn(ctx context.Context, conn *sql.Conn) (map[string]bool, error) {
	rows, err := conn.QueryContext(ctx, "SELECT version FROM schema_migrations")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	m := make(map[string]bool)
	for rows.Next() {
		var v string
		if err := rows.Scan(&v); err != nil {
			return nil, err
		}
		m[v] = true
	}
	return m, rows.Err()
}

// runMigrationConn executes a single migration SQL inside a transaction on conn
// and records the version in schema_migrations, all within the same session.
func runMigrationConn(ctx context.Context, conn *sql.Conn, version, migSQL string) error {
	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer func() {
		// Rollback is a no-op if the transaction was already committed.
		_ = tx.Rollback()
	}()

	if _, err := tx.ExecContext(ctx, migSQL); err != nil {
		return fmt.Errorf("exec migration: %w", err)
	}
	if _, err := tx.ExecContext(ctx,
		"INSERT INTO schema_migrations (version) VALUES ($1)", version); err != nil {
		return fmt.Errorf("record version: %w", err)
	}
	return tx.Commit()
}
