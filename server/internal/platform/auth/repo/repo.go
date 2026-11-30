package repo

import (
	"context"

	"gorm.io/gorm"

	setupmodel "Go-React-Admin/server/internal/platform/setup/model"
	"Go-React-Admin/server/internal/shared/db"
)

// Repo looks up platform_users for login when the DB is available.
type Repo struct {
	holder *db.Holder
}

func New(holder *db.Holder) *Repo {
	return &Repo{holder: holder}
}

func (r *Repo) db() *gorm.DB {
	if r == nil || r.holder == nil {
		return nil
	}
	return r.holder.Get()
}

func (r *Repo) HasUsersTable() bool {
	gdb := r.db()
	if gdb == nil {
		return false
	}
	return gdb.Migrator().HasTable(&setupmodel.PlatformUser{})
}

func (r *Repo) CountUsers(ctx context.Context) (int64, error) {
	gdb := r.db()
	if gdb == nil || !r.HasUsersTable() {
		return 0, nil
	}
	var n int64
	err := gdb.WithContext(ctx).Model(&setupmodel.PlatformUser{}).Count(&n).Error
	return n, err
}

func (r *Repo) FindByUsername(ctx context.Context, username string) (*setupmodel.PlatformUser, error) {
	gdb := r.db()
	if gdb == nil || !r.HasUsersTable() {
		return nil, gorm.ErrRecordNotFound
	}
	var user setupmodel.PlatformUser
	err := gdb.WithContext(ctx).Where("username = ?", username).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// IsSuperAdminOrHasPlatformRole returns true when the user has role='super_admin'
// in platform_users OR has at least one active platform-scoped role in the roles table.
func (r *Repo) IsSuperAdminOrHasPlatformRole(ctx context.Context, userID string) (bool, error) {
	gdb := r.db()
	if gdb == nil {
		return false, nil
	}

	// Check legacy super_admin field.
	var count int64
	if err := gdb.WithContext(ctx).Table("platform_users").
		Where("id = ? AND role = 'super_admin'", userID).Count(&count).Error; err != nil {
		return false, err
	}
	if count > 0 {
		return true, nil
	}

	// Check built-in super admin role.
	if err := gdb.WithContext(ctx).Table("user_roles ur").
		Joins("JOIN roles r ON r.id = ur.role_id").
		Where("ur.user_id = ? AND r.code = 'platform_super_admin' AND r.built_in = TRUE AND r.status = 'active'",
			userID).Count(&count).Error; err != nil {
		return false, err
	}
	if count > 0 {
		return true, nil
	}

	// Check any active platform role.
	if err := gdb.WithContext(ctx).Table("user_roles ur").
		Joins("JOIN roles r ON r.id = ur.role_id").
		Where("ur.user_id = ? AND r.scope_type = 'platform' AND r.status = 'active' AND r.tenant_id IS NULL",
			userID).Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

// FindEarliestActiveTenantWithRole returns (id, name) of the earliest active tenant
// (by tenants.created_at) where the user has at least one active role.
// Returns ("", "") with nil error if no such tenant exists.
func (r *Repo) FindEarliestActiveTenantWithRole(ctx context.Context, userID string) (id, name string, err error) {
	gdb := r.db()
	if gdb == nil || !gdb.Migrator().HasTable(&setupmodel.Tenant{}) {
		return "", "", nil
	}
	var row struct {
		ID   string
		Name string
	}
	err = gdb.WithContext(ctx).
		Table("tenants t").
		Select("t.id, t.name").
		Joins("JOIN roles r ON r.tenant_id = t.id AND r.scope_type = 'tenant' AND r.status = 'active'").
		Joins("JOIN user_roles ur ON ur.role_id = r.id AND ur.user_id = ?", userID).
		Where("t.status = 'active'").
		Order("t.created_at ASC").
		Limit(1).
		Scan(&row).Error
	if err != nil {
		return "", "", err
	}
	return row.ID, row.Name, nil
}
