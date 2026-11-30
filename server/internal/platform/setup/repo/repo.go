package repo

import (
	"context"
	"errors"
	"log/slog"
	"strings"

	"gorm.io/gorm"

	"Go-React-Admin/server/internal/platform/setup/model"
	"Go-React-Admin/server/internal/shared/db"
	"Go-React-Admin/server/internal/shared/migrate"
)

type Repo struct {
	holder *db.Holder
}

func New(holder *db.Holder) *Repo {
	return &Repo{holder: holder}
}

func (r *Repo) DB() *gorm.DB {
	if r == nil || r.holder == nil {
		return nil
	}
	return r.holder.Get()
}

func (r *Repo) TablesReady(gdb *gorm.DB) bool {
	if gdb == nil {
		return false
	}
	return gdb.Migrator().HasTable(&model.SysSetup{}) &&
		gdb.Migrator().HasTable(&model.PlatformUser{})
}

// AutoMigrate creates the core tables (GORM) then runs versioned SQL migrations.
func (r *Repo) AutoMigrate(gdb *gorm.DB) error {
	if gdb == nil {
		return errors.New("database is nil")
	}
	// Core tables via GORM (preserves existing behaviour).
	if err := gdb.AutoMigrate(&model.SysSetup{}, &model.PlatformUser{}, &model.Tenant{}); err != nil {
		return err
	}
	// Versioned SQL migrations (RBAC tables + seed).
	return migrate.Run(gdb)
}

func (r *Repo) SetupCompleted(ctx context.Context, gdb *gorm.DB) (bool, error) {
	if gdb == nil || !gdb.Migrator().HasTable(&model.SysSetup{}) {
		return false, nil
	}
	var row model.SysSetup
	err := gdb.WithContext(ctx).Where("completed = ?", true).First(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return row.Completed, nil
}

func (r *Repo) HasAdmin(ctx context.Context, gdb *gorm.DB) (bool, error) {
	if gdb == nil || !gdb.Migrator().HasTable(&model.PlatformUser{}) {
		return false, nil
	}
	var count int64
	if err := gdb.WithContext(ctx).Model(&model.PlatformUser{}).Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *Repo) FindUserByUsername(ctx context.Context, gdb *gorm.DB, username string) (*model.PlatformUser, error) {
	if gdb == nil || !gdb.Migrator().HasTable(&model.PlatformUser{}) {
		return nil, gorm.ErrRecordNotFound
	}
	var user model.PlatformUser
	err := gdb.WithContext(ctx).Where("username = ?", username).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

const builtInSuperAdminRoleID = "00000000-0000-0000-0000-000000000001"

// SeedInitialize creates the initial tenant, super-admin user, setup marker,
// and links the user to the built-in platform_super_admin role (if it exists).
func (r *Repo) SeedInitialize(ctx context.Context, gdb *gorm.DB, user model.PlatformUser, tenant *model.Tenant, setup model.SysSetup) error {
	return gdb.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if tenant != nil {
			if err := tx.Create(tenant).Error; err != nil {
				return err
			}
		}
		if err := tx.Create(&user).Error; err != nil {
			return err
		}
		if err := tx.Create(&setup).Error; err != nil {
			return err
		}

		// Link the new super-admin user to the built-in platform_super_admin role
		// if that role already exists (migration 002 may have seeded it).
		// Use Exec with ON CONFLICT DO NOTHING so it is safe to call more than once.
		// If the user_roles table does not exist yet (PostgreSQL error code 42P01 /
		// "undefined_table"), we silently skip — migration 002 backfill handles the
		// association later.  Any other DB error is surfaced to the caller.
		if execErr := tx.Exec(`
			INSERT INTO user_roles (user_id, role_id)
			SELECT ?, r.id
			FROM roles r
			WHERE r.code = 'platform_super_admin' AND r.built_in = TRUE
			ON CONFLICT (user_id, role_id) DO NOTHING
		`, user.ID).Error; execErr != nil {
			if isUndefinedTable(execErr) {
				slog.Debug("setup: user_roles table not yet present, skipping role link",
					"user_id", user.ID)
			} else {
				return execErr
			}
		}
		return nil
	})
}

// isUndefinedTable returns true when err is a PostgreSQL "undefined_table"
// error (SQLSTATE 42P01).  It also matches the SQLite "no such table" message
// so tests that use an in-memory SQLite DB are handled correctly.
func isUndefinedTable(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "42p01") ||
		strings.Contains(msg, "undefined_table") ||
		strings.Contains(msg, "no such table")
}
