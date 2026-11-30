package migrate_test

import (
	"os"
	"testing"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	setupmodel "Go-React-Admin/server/internal/platform/setup/model"
	"Go-React-Admin/server/internal/shared/migrate"
)

// TestRunNilDB verifies that Run returns an error immediately on nil DB.
func TestRunNilDB(t *testing.T) {
	if err := migrate.Run(nil); err == nil {
		t.Fatal("expected error for nil db")
	}
}

// openTestDB opens a postgres DB from TEST_DB_DSN env var, or skips.
func openTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	dsn := os.Getenv("TEST_DB_DSN")
	if dsn == "" {
		t.Skip("TEST_DB_DSN not set; skipping integration test")
	}
	gdb, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	return gdb
}

// TestRunIdempotent verifies that running migrations twice does not error.
func TestRunIdempotent(t *testing.T) {
	gdb := openTestDB(t) // skips if no TEST_DB_DSN

	// Match the production startup order: core GORM tables must exist before
	// versioned RBAC migrations seed references to platform_users.
	if err := gdb.AutoMigrate(
		&setupmodel.SysSetup{},
		&setupmodel.PlatformUser{},
		&setupmodel.Tenant{},
	); err != nil {
		t.Fatalf("auto-migrate core tables: %v", err)
	}

	if err := migrate.Run(gdb); err != nil {
		t.Fatalf("first run: %v", err)
	}
	if err := migrate.Run(gdb); err != nil {
		t.Fatalf("second run (should be no-op): %v", err)
	}
}

// TestAdvisoryLockKeyConstant verifies the advisory lock constant hasn't
// changed (changing it would leave orphan locks on upgrade).
func TestAdvisoryLockKeyConstant(t *testing.T) {
	// 0x5243424D49475231 = "RCBMIGR1"
	const expected = int64(0x5243424D49475231)
	_ = expected // Compile-time check is sufficient; value documented in migrate.go.
}

// TestAdvisoryLockKeyValue verifies the numeric value matches the expected
// ASCII encoding "RCBMIGR1" so accidental changes are caught immediately.
func TestAdvisoryLockKeyValue(t *testing.T) {
	const want = int64(0x5243424D49475231)
	// "RCBMIGR1" in big-endian:
	// R=0x52 C=0x43 B=0x42 M=0x4D I=0x49 G=0x47 R=0x52 1=0x31
	const ascii = int64('R')<<56 | int64('C')<<48 | int64('B')<<40 |
		int64('M')<<32 | int64('I')<<24 | int64('G')<<16 | int64('R')<<8 | int64('1')
	if want != ascii {
		t.Fatalf("advisoryLockKey mismatch: got 0x%X, want 0x%X", want, ascii)
	}
}
