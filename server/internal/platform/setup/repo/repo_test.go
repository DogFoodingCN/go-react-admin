package repo

import (
	"errors"
	"testing"
)

// TestIsUndefinedTable verifies the PostgreSQL 42P01 / SQLite "no such table"
// detection used by SeedInitialize.
func TestIsUndefinedTable_Postgres42P01(t *testing.T) {
	err := errors.New("ERROR: relation \"user_roles\" does not exist (SQLSTATE 42P01)")
	if !isUndefinedTable(err) {
		t.Fatalf("expected true for 42P01 error, got false: %v", err)
	}
}

func TestIsUndefinedTable_UndefinedTableKeyword(t *testing.T) {
	err := errors.New("pq: undefined_table: roles does not exist")
	if !isUndefinedTable(err) {
		t.Fatalf("expected true for undefined_table error, got false: %v", err)
	}
}

func TestIsUndefinedTable_SQLiteNoSuchTable(t *testing.T) {
	err := errors.New("no such table: user_roles")
	if !isUndefinedTable(err) {
		t.Fatalf("expected true for 'no such table' error, got false: %v", err)
	}
}

func TestIsUndefinedTable_NilError(t *testing.T) {
	if isUndefinedTable(nil) {
		t.Fatal("expected false for nil error")
	}
}

func TestIsUndefinedTable_GenericError(t *testing.T) {
	err := errors.New("connection refused")
	if isUndefinedTable(err) {
		t.Fatalf("expected false for generic error, got true: %v", err)
	}
}

func TestIsUndefinedTable_DuplicateKeyError(t *testing.T) {
	err := errors.New("ERROR: duplicate key value violates unique constraint (SQLSTATE 23505)")
	if isUndefinedTable(err) {
		t.Fatalf("expected false for duplicate-key error, got true: %v", err)
	}
}
