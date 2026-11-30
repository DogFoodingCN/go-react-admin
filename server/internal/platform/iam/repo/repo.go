package repo

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"Go-React-Admin/server/internal/platform/iam/model"
	"Go-React-Admin/server/internal/shared/db"
)

var (
	ErrNotFound = errors.New("not found")
	ErrConflict = errors.New("conflict")
)

const superAdminBuiltInCode = "platform_super_admin"

type Repo struct {
	holder *db.Holder
}

func New(holder *db.Holder) *Repo {
	return &Repo{holder: holder}
}

func (r *Repo) db() *gorm.DB {
	return r.holder.Get()
}

// ─── Super-admin check ────────────────────────────────────────────────────────

// IsSuperAdmin returns true when the user has role='super_admin' in platform_users
// OR has the built-in platform_super_admin role.
func (r *Repo) IsSuperAdmin(ctx context.Context, userID string) (bool, error) {
	gdb := r.db()
	if gdb == nil {
		return false, nil
	}

	var count int64
	// Check legacy role field
	if err := gdb.WithContext(ctx).Model(&model.PlatformUser{}).
		Where("id = ? AND role = 'super_admin'", userID).
		Count(&count).Error; err != nil {
		return false, err
	}
	if count > 0 {
		return true, nil
	}

	// Check via user_roles + roles
	if err := gdb.WithContext(ctx).
		Table("user_roles ur").
		Joins("JOIN roles r ON r.id = ur.role_id").
		Where("ur.user_id = ? AND r.code = ? AND r.built_in = TRUE AND r.status = 'active'",
			userID, superAdminBuiltInCode).
		Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

// ─── Resources ───────────────────────────────────────────────────────────────

func (r *Repo) ListResources(ctx context.Context, resType, status string) ([]model.IAMResource, error) {
	gdb := r.db()
	if gdb == nil {
		return nil, errors.New("database not ready")
	}

	q := gdb.WithContext(ctx).Model(&model.IAMResource{}).Order("sort ASC, created_at ASC")
	if resType != "" {
		q = q.Where("type = ?", resType)
	}
	if status != "" {
		q = q.Where("status = ?", status)
	}
	var rows []model.IAMResource
	return rows, q.Find(&rows).Error
}

func (r *Repo) GetResource(ctx context.Context, id string) (*model.IAMResource, error) {
	gdb := r.db()
	if gdb == nil {
		return nil, errors.New("database not ready")
	}
	var row model.IAMResource
	if err := gdb.WithContext(ctx).First(&row, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &row, nil
}

func (r *Repo) CreateResource(ctx context.Context, row model.IAMResource) (*model.IAMResource, error) {
	gdb := r.db()
	if gdb == nil {
		return nil, errors.New("database not ready")
	}
	row.ID = uuid.NewString()
	row.CreatedAt = time.Now().UTC()
	row.UpdatedAt = row.CreatedAt
	if err := gdb.WithContext(ctx).Create(&row).Error; err != nil {
		if isUniqueViolation(err) {
			return nil, ErrConflict
		}
		return nil, err
	}
	return &row, nil
}

func (r *Repo) UpdateResource(ctx context.Context, id string, updates map[string]interface{}) (*model.IAMResource, error) {
	gdb := r.db()
	if gdb == nil {
		return nil, errors.New("database not ready")
	}
	updates["updated_at"] = time.Now().UTC()
	if err := gdb.WithContext(ctx).Model(&model.IAMResource{}).
		Where("id = ?", id).Updates(updates).Error; err != nil {
		if isUniqueViolation(err) {
			return nil, ErrConflict
		}
		return nil, err
	}
	return r.GetResource(ctx, id)
}

func (r *Repo) DeleteResource(ctx context.Context, id string) error {
	gdb := r.db()
	if gdb == nil {
		return errors.New("database not ready")
	}

	// Check for children
	var childCount int64
	if err := gdb.WithContext(ctx).Model(&model.IAMResource{}).
		Where("parent_id = ?", id).Count(&childCount).Error; err != nil {
		return err
	}
	if childCount > 0 {
		return ErrConflict
	}

	// Check for role assignments
	var refCount int64
	if err := gdb.WithContext(ctx).Model(&model.RoleResource{}).
		Where("resource_id = ?", id).Count(&refCount).Error; err != nil {
		return err
	}
	if refCount > 0 {
		return ErrConflict
	}

	return gdb.WithContext(ctx).Where("id = ?", id).Delete(&model.IAMResource{}).Error
}

// ResourceExists checks whether the given parent_id exists as a resource.
func (r *Repo) ResourceExists(ctx context.Context, id string) (bool, error) {
	gdb := r.db()
	if gdb == nil {
		return false, errors.New("database not ready")
	}
	var count int64
	err := gdb.WithContext(ctx).Model(&model.IAMResource{}).Where("id = ?", id).Count(&count).Error
	return count > 0, err
}

// ─── Roles ────────────────────────────────────────────────────────────────────

func (r *Repo) ListRoles(ctx context.Context, scopeType, tenantID, keyword string) ([]model.Role, error) {
	gdb := r.db()
	if gdb == nil {
		return nil, errors.New("database not ready")
	}
	q := gdb.WithContext(ctx).Model(&model.Role{}).Order("created_at ASC")
	if scopeType != "" {
		q = q.Where("scope_type = ?", scopeType)
	}
	if tenantID != "" {
		q = q.Where("tenant_id = ?", tenantID)
	}
	if keyword != "" {
		like := "%" + keyword + "%"
		q = q.Where("name LIKE ? OR code LIKE ?", like, like)
	}
	var rows []model.Role
	return rows, q.Find(&rows).Error
}

func (r *Repo) GetRole(ctx context.Context, id string) (*model.Role, error) {
	gdb := r.db()
	if gdb == nil {
		return nil, errors.New("database not ready")
	}
	var row model.Role
	if err := gdb.WithContext(ctx).First(&row, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &row, nil
}

func (r *Repo) CreateRole(ctx context.Context, row model.Role) (*model.Role, error) {
	gdb := r.db()
	if gdb == nil {
		return nil, errors.New("database not ready")
	}
	row.ID = uuid.NewString()
	row.CreatedAt = time.Now().UTC()
	row.UpdatedAt = row.CreatedAt
	if err := gdb.WithContext(ctx).Create(&row).Error; err != nil {
		if isUniqueViolation(err) {
			return nil, ErrConflict
		}
		return nil, err
	}
	return &row, nil
}

func (r *Repo) UpdateRole(ctx context.Context, id string, updates map[string]interface{}) (*model.Role, error) {
	gdb := r.db()
	if gdb == nil {
		return nil, errors.New("database not ready")
	}
	updates["updated_at"] = time.Now().UTC()
	if err := gdb.WithContext(ctx).Model(&model.Role{}).
		Where("id = ?", id).Updates(updates).Error; err != nil {
		return nil, err
	}
	return r.GetRole(ctx, id)
}

func (r *Repo) DeleteRole(ctx context.Context, id string) error {
	gdb := r.db()
	if gdb == nil {
		return errors.New("database not ready")
	}

	// Check if built-in
	role, err := r.GetRole(ctx, id)
	if err != nil {
		return err
	}
	if role.BuiltIn {
		return ErrConflict
	}

	// Check user references
	var count int64
	if err := gdb.WithContext(ctx).Model(&model.UserRole{}).
		Where("role_id = ?", id).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return ErrConflict
	}

	return gdb.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Remove role_resources
		if err := tx.Where("role_id = ?", id).Delete(&model.RoleResource{}).Error; err != nil {
			return err
		}
		return tx.Where("id = ?", id).Delete(&model.Role{}).Error
	})
}

// GetRoleResources returns resources assigned to the given role.
func (r *Repo) GetRoleResources(ctx context.Context, roleID string) ([]model.IAMResource, error) {
	gdb := r.db()
	if gdb == nil {
		return nil, errors.New("database not ready")
	}
	var rows []model.IAMResource
	err := gdb.WithContext(ctx).
		Joins("JOIN role_resources rr ON rr.resource_id = iam_resources.id").
		Where("rr.role_id = ?", roleID).
		Order("iam_resources.sort ASC").
		Find(&rows).Error
	return rows, err
}

// SetRoleResources replaces all resource assignments for a role in one transaction.
func (r *Repo) SetRoleResources(ctx context.Context, roleID string, resourceIDs []string) error {
	gdb := r.db()
	if gdb == nil {
		return errors.New("database not ready")
	}
	return gdb.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("role_id = ?", roleID).Delete(&model.RoleResource{}).Error; err != nil {
			return err
		}
		for _, rid := range resourceIDs {
			if err := tx.Create(&model.RoleResource{RoleID: roleID, ResourceID: rid}).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

// ─── Users ───────────────────────────────────────────────────────────────────

func (r *Repo) ListUsers(ctx context.Context, keyword string) ([]model.PlatformUser, error) {
	gdb := r.db()
	if gdb == nil {
		return nil, errors.New("database not ready")
	}
	q := gdb.WithContext(ctx).Model(&model.PlatformUser{}).Order("created_at ASC")
	if keyword != "" {
		like := "%" + keyword + "%"
		q = q.Where("username LIKE ? OR display_name LIKE ?", like, like)
	}
	var rows []model.PlatformUser
	return rows, q.Find(&rows).Error
}

func (r *Repo) GetUserRoles(ctx context.Context, userID string) ([]model.Role, error) {
	gdb := r.db()
	if gdb == nil {
		return nil, errors.New("database not ready")
	}
	var rows []model.Role
	err := gdb.WithContext(ctx).
		Joins("JOIN user_roles ur ON ur.role_id = roles.id").
		Where("ur.user_id = ?", userID).
		Order("roles.created_at ASC").
		Find(&rows).Error
	return rows, err
}

// SetUserRoles replaces ALL role assignments for a user in one transaction.
// Deprecated: prefer SetUserRolesByScope which replaces only one scope at a time.
func (r *Repo) SetUserRoles(ctx context.Context, userID string, roleIDs []string) error {
	gdb := r.db()
	if gdb == nil {
		return errors.New("database not ready")
	}
	return gdb.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("user_id = ?", userID).Delete(&model.UserRole{}).Error; err != nil {
			return err
		}
		for _, rid := range roleIDs {
			if err := tx.Create(&model.UserRole{UserID: userID, RoleID: rid}).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

// SetUserRolesByScope replaces role assignments for a user within a single scope
// (platform or tenant) without affecting roles in other scopes.
// scopeType must be "platform" or "tenant"; for "tenant", tenantID must be non-empty.
// An empty roleIDs slice clears all roles in that scope for the user.
func (r *Repo) SetUserRolesByScope(ctx context.Context, userID, scopeType, tenantID string, roleIDs []string) error {
	gdb := r.db()
	if gdb == nil {
		return errors.New("database not ready")
	}
	return gdb.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Delete existing roles in this scope for the user.
		// We JOIN through roles to filter by scope_type (and tenant_id).
		subQ := tx.Table("roles r").
			Where("r.scope_type = ?", scopeType)
		if scopeType == "tenant" {
			subQ = subQ.Where("r.tenant_id = ?", tenantID)
		} else {
			subQ = subQ.Where("r.tenant_id IS NULL")
		}
		subQ = subQ.Select("r.id")

		if err := tx.Where("user_id = ? AND role_id IN (?)", userID, subQ).
			Delete(&model.UserRole{}).Error; err != nil {
			return err
		}

		// Insert the new role assignments.
		for _, rid := range roleIDs {
			if err := tx.Create(&model.UserRole{UserID: userID, RoleID: rid}).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

// ─── Permissions ─────────────────────────────────────────────────────────────

// GetUserPermissions returns the effective resource codes for a user.
// Considers both platform-scoped roles and tenant-scoped roles for tenantID.
// Deprecated: use GetUserPlatformPermissions or GetUserTenantPermissions for
// scope-isolated checks. Retained for /me endpoint which still unions both.
func (r *Repo) GetUserPermissions(ctx context.Context, userID, tenantID string) ([]string, error) {
	gdb := r.db()
	if gdb == nil {
		return nil, errors.New("database not ready")
	}

	// Collect roleIDs: platform roles + (tenant roles for tenantID)
	subQ := gdb.Table("user_roles ur").
		Joins("JOIN roles r ON r.id = ur.role_id").
		Where("ur.user_id = ? AND r.status = 'active'", userID).
		Where("r.scope_type = 'platform' OR (r.scope_type = 'tenant' AND r.tenant_id = ?)", tenantID).
		Select("r.id")

	var codes []string
	err := gdb.WithContext(ctx).
		Table("iam_resources ir").
		Joins("JOIN role_resources rr ON rr.resource_id = ir.id").
		Where("rr.role_id IN (?) AND ir.status = 'active'", subQ).
		Distinct("ir.code").
		Pluck("ir.code", &codes).Error
	return codes, err
}

// GetUserPlatformPermissions returns resource codes from active platform-scoped roles only.
// Tenant roles are excluded regardless of any tenant header.
func (r *Repo) GetUserPlatformPermissions(ctx context.Context, userID string) ([]string, error) {
	gdb := r.db()
	if gdb == nil {
		return nil, errors.New("database not ready")
	}

	subQ := gdb.Table("user_roles ur").
		Joins("JOIN roles r ON r.id = ur.role_id").
		Where("ur.user_id = ? AND r.scope_type = 'platform' AND r.status = 'active' AND r.tenant_id IS NULL", userID).
		Select("r.id")

	var codes []string
	err := gdb.WithContext(ctx).
		Table("iam_resources ir").
		Joins("JOIN role_resources rr ON rr.resource_id = ir.id").
		Where("rr.role_id IN (?) AND ir.status = 'active'", subQ).
		Distinct("ir.code").
		Pluck("ir.code", &codes).Error
	return codes, err
}

// GetUserTenantPermissions returns resource codes from active tenant-scoped roles
// for the specified tenantID only. Platform roles are excluded.
// Also requires tenant.status='active'.
func (r *Repo) GetUserTenantPermissions(ctx context.Context, userID, tenantID string) ([]string, error) {
	gdb := r.db()
	if gdb == nil {
		return nil, errors.New("database not ready")
	}

	subQ := gdb.Table("user_roles ur").
		Joins("JOIN roles r ON r.id = ur.role_id").
		Joins("JOIN tenants t ON t.id = r.tenant_id AND t.status = 'active'").
		Where("ur.user_id = ? AND r.scope_type = 'tenant' AND r.tenant_id = ? AND r.status = 'active'", userID, tenantID).
		Select("r.id")

	var codes []string
	err := gdb.WithContext(ctx).
		Table("iam_resources ir").
		Joins("JOIN role_resources rr ON rr.resource_id = ir.id").
		Where("rr.role_id IN (?) AND ir.status = 'active'", subQ).
		Distinct("ir.code").
		Pluck("ir.code", &codes).Error
	return codes, err
}

// GetAllActiveResourceCodes returns codes for every active resource (for super admin).
func (r *Repo) GetAllActiveResourceCodes(ctx context.Context) ([]string, error) {
	gdb := r.db()
	if gdb == nil {
		return nil, errors.New("database not ready")
	}
	var codes []string
	err := gdb.WithContext(ctx).Model(&model.IAMResource{}).
		Where("status = 'active'").
		Pluck("code", &codes).Error
	return codes, err
}

// GetMenuResources returns active menu resources (for building menu tree).
func (r *Repo) GetMenuResources(ctx context.Context) ([]model.IAMResource, error) {
	gdb := r.db()
	if gdb == nil {
		return nil, errors.New("database not ready")
	}
	var rows []model.IAMResource
	err := gdb.WithContext(ctx).Where("type = 'menu' AND status = 'active'").
		Order("sort ASC, created_at ASC").Find(&rows).Error
	return rows, err
}

// GetUserMenuResources returns active menu resources for a specific user's roles.
func (r *Repo) GetUserMenuResources(ctx context.Context, userID, tenantID string) ([]model.IAMResource, error) {
	gdb := r.db()
	if gdb == nil {
		return nil, errors.New("database not ready")
	}

	subQ := gdb.Table("user_roles ur").
		Joins("JOIN roles r ON r.id = ur.role_id").
		Where("ur.user_id = ? AND r.status = 'active'", userID).
		Where("r.scope_type = 'platform' OR (r.scope_type = 'tenant' AND r.tenant_id = ?)", tenantID).
		Select("r.id")

	var rows []model.IAMResource
	err := gdb.WithContext(ctx).
		Joins("JOIN role_resources rr ON rr.resource_id = iam_resources.id").
		Where("rr.role_id IN (?) AND iam_resources.type = 'menu' AND iam_resources.status = 'active'", subQ).
		Order("iam_resources.sort ASC").
		Distinct("iam_resources.id", "iam_resources.parent_id", "iam_resources.type",
			"iam_resources.name", "iam_resources.code", "iam_resources.path",
			"iam_resources.component", "iam_resources.icon", "iam_resources.visible",
			"iam_resources.sort", "iam_resources.status", "iam_resources.description",
			"iam_resources.method", "iam_resources.api_path",
			"iam_resources.created_at", "iam_resources.updated_at").
		Find(&rows).Error
	return rows, err
}

// GetAllResourceParents loads all resources (id + parent_id only) for cycle detection.
func (r *Repo) GetAllResourceParents(ctx context.Context) (map[string]*string, error) {
	gdb := r.db()
	if gdb == nil {
		return nil, errors.New("database not ready")
	}
	var rows []struct {
		ID       string
		ParentID *string
	}
	if err := gdb.WithContext(ctx).Table("iam_resources").Select("id, parent_id").Scan(&rows).Error; err != nil {
		return nil, err
	}
	m := make(map[string]*string, len(rows))
	for _, row := range rows {
		m[row.ID] = row.ParentID
	}
	return m, nil
}

// GetResourcesByIDs returns resources matching the given IDs.
func (r *Repo) GetResourcesByIDs(ctx context.Context, ids []string) ([]model.IAMResource, error) {
	gdb := r.db()
	if gdb == nil {
		return nil, errors.New("database not ready")
	}
	if len(ids) == 0 {
		return nil, nil
	}
	var rows []model.IAMResource
	err := gdb.WithContext(ctx).Where("id IN ?", ids).Find(&rows).Error
	return rows, err
}

// ExpandWithMenuAncestors returns the input IDs plus ancestor resource IDs whose
// type is "menu", ensuring the resource tree is consistent when assigned to a role.
// Only menu-typed ancestors are added; api/button ancestors are skipped.
func (r *Repo) ExpandWithMenuAncestors(ctx context.Context, resourceIDs []string) ([]string, error) {
	gdb := r.db()
	if gdb == nil {
		return resourceIDs, nil // graceful degradation
	}
	if len(resourceIDs) == 0 {
		return resourceIDs, nil
	}

	// Load all resources to build the tree (id, parent_id, type).
	var all []model.IAMResource
	if err := gdb.WithContext(ctx).Select("id, parent_id, type").Find(&all).Error; err != nil {
		return resourceIDs, err
	}

	// Build parent and type lookups.
	parentOf := make(map[string]*string, len(all))
	typeOf := make(map[string]string, len(all))
	for _, res := range all {
		parentOf[res.ID] = res.ParentID
		typeOf[res.ID] = res.Type
	}

	expanded := make(map[string]bool, len(resourceIDs))
	for _, id := range resourceIDs {
		expanded[id] = true
		// Walk up the tree adding only menu-type ancestors.
		current := id
		for {
			parentPtr, ok := parentOf[current]
			if !ok || parentPtr == nil {
				break
			}
			parent := *parentPtr
			if typeOf[parent] == "menu" {
				expanded[parent] = true
			}
			current = parent
		}
	}

	result := make([]string, 0, len(expanded))
	for id := range expanded {
		result = append(result, id)
	}
	return result, nil
}

// GetUserRolesByScope returns ALL roles (any status) assigned to userID in the given scope.
// This is used for the PRESERVE logic in SetUserRoles: we need to know which roles
// already exist so we can keep the ones the caller cannot delegate.
func (r *Repo) GetUserRolesByScope(ctx context.Context, userID, scopeType, tenantID string) ([]model.Role, error) {
	gdb := r.db()
	if gdb == nil {
		return nil, errors.New("database not ready")
	}
	q := gdb.WithContext(ctx).
		Joins("JOIN user_roles ur ON ur.role_id = roles.id").
		Where("ur.user_id = ? AND roles.scope_type = ?", userID, scopeType)
	if scopeType == "tenant" {
		q = q.Where("roles.tenant_id = ?", tenantID)
	} else {
		q = q.Where("roles.tenant_id IS NULL")
	}
	var rows []model.Role
	return rows, q.Order("roles.created_at ASC").Find(&rows).Error
}

// ListUsersInTenant returns platform users who have at least one role scoped to tenantID.
// Used by ListUsers when the caller is a non-super-admin tenant manager.
func (r *Repo) ListUsersInTenant(ctx context.Context, tenantID, keyword string) ([]model.PlatformUser, error) {
	gdb := r.db()
	if gdb == nil {
		return nil, errors.New("database not ready")
	}
	q := gdb.WithContext(ctx).
		Distinct("platform_users.id", "platform_users.username", "platform_users.display_name",
			"platform_users.role", "platform_users.created_at", "platform_users.updated_at").
		Joins("JOIN user_roles ur ON ur.user_id = platform_users.id").
		Joins("JOIN roles r ON r.id = ur.role_id").
		Where("r.scope_type = 'tenant' AND r.tenant_id = ?", tenantID).
		Order("platform_users.created_at ASC")
	if keyword != "" {
		like := "%" + keyword + "%"
		q = q.Where("platform_users.username LIKE ? OR platform_users.display_name LIKE ?", like, like)
	}
	var rows []model.PlatformUser
	return rows, q.Find(&rows).Error
}

// GetUserScopedPermissions returns the effective resource codes for a user with strict scope isolation:
//   - Platform roles contribute only resources with code LIKE 'platform:%'.
//   - Tenant roles contribute only resources with code NOT LIKE 'platform:%'.
//
// This prevents platform roles from leaking app-specific resource codes into the /me response
// and tenant roles from leaking platform:* codes.
func (r *Repo) GetUserScopedPermissions(ctx context.Context, userID, tenantID string) ([]string, error) {
	gdb := r.db()
	if gdb == nil {
		return nil, errors.New("database not ready")
	}

	// Platform roles: only platform:* resource codes.
	platformSubQ := gdb.Table("user_roles ur").
		Joins("JOIN roles r ON r.id = ur.role_id").
		Where("ur.user_id = ? AND r.scope_type = 'platform' AND r.status = 'active' AND r.tenant_id IS NULL", userID).
		Select("r.id")

	var platformCodes []string
	if err := gdb.WithContext(ctx).Table("iam_resources ir").
		Joins("JOIN role_resources rr ON rr.resource_id = ir.id").
		Where("rr.role_id IN (?) AND ir.status = 'active' AND ir.code LIKE 'platform:%'", platformSubQ).
		Distinct("ir.code").
		Pluck("ir.code", &platformCodes).Error; err != nil {
		return nil, err
	}

	// Tenant roles: only non-platform:* resource codes (app/tenant-specific).
	var tenantCodes []string
	if tenantID != "" {
		tenantSubQ := gdb.Table("user_roles ur").
			Joins("JOIN roles r ON r.id = ur.role_id").
			Where("ur.user_id = ? AND r.scope_type = 'tenant' AND r.tenant_id = ? AND r.status = 'active'", userID, tenantID).
			Select("r.id")

		if err := gdb.WithContext(ctx).Table("iam_resources ir").
			Joins("JOIN role_resources rr ON rr.resource_id = ir.id").
			Where("rr.role_id IN (?) AND ir.status = 'active' AND ir.code NOT LIKE 'platform:%'", tenantSubQ).
			Distinct("ir.code").
			Pluck("ir.code", &tenantCodes).Error; err != nil {
			return nil, err
		}
	}

	// Merge both sets.
	codeSet := make(map[string]bool, len(platformCodes)+len(tenantCodes))
	for _, c := range platformCodes {
		codeSet[c] = true
	}
	for _, c := range tenantCodes {
		codeSet[c] = true
	}
	result := make([]string, 0, len(codeSet))
	for c := range codeSet {
		result = append(result, c)
	}
	return result, nil
}

// GetUserScopedMenuResources returns active menu resources for a user with strict scope isolation:
//   - Platform roles contribute only menus with code LIKE 'platform:%'.
//   - Tenant roles contribute only menus with code NOT LIKE 'platform:%'.
func (r *Repo) GetUserScopedMenuResources(ctx context.Context, userID, tenantID string) ([]model.IAMResource, error) {
	gdb := r.db()
	if gdb == nil {
		return nil, errors.New("database not ready")
	}

	var allMenus []model.IAMResource

	// Platform roles: platform:* menus only.
	platformSubQ := gdb.Table("user_roles ur").
		Joins("JOIN roles r ON r.id = ur.role_id").
		Where("ur.user_id = ? AND r.scope_type = 'platform' AND r.status = 'active' AND r.tenant_id IS NULL", userID).
		Select("r.id")

	var platformMenus []model.IAMResource
	if err := gdb.WithContext(ctx).
		Joins("JOIN role_resources rr ON rr.resource_id = iam_resources.id").
		Where("rr.role_id IN (?) AND iam_resources.type = 'menu' AND iam_resources.status = 'active' AND iam_resources.code LIKE 'platform:%'", platformSubQ).
		Order("iam_resources.sort ASC").
		Distinct("iam_resources.id", "iam_resources.parent_id", "iam_resources.type",
			"iam_resources.name", "iam_resources.code", "iam_resources.path",
			"iam_resources.component", "iam_resources.icon", "iam_resources.visible",
			"iam_resources.sort", "iam_resources.status", "iam_resources.description",
			"iam_resources.method", "iam_resources.api_path",
			"iam_resources.created_at", "iam_resources.updated_at").
		Find(&platformMenus).Error; err != nil {
		return nil, err
	}
	allMenus = append(allMenus, platformMenus...)

	// Tenant roles: non-platform:* menus only (app/tenant-specific).
	if tenantID != "" {
		tenantSubQ := gdb.Table("user_roles ur").
			Joins("JOIN roles r ON r.id = ur.role_id").
			Where("ur.user_id = ? AND r.scope_type = 'tenant' AND r.tenant_id = ? AND r.status = 'active'", userID, tenantID).
			Select("r.id")

		var tenantMenus []model.IAMResource
		if err := gdb.WithContext(ctx).
			Joins("JOIN role_resources rr ON rr.resource_id = iam_resources.id").
			Where("rr.role_id IN (?) AND iam_resources.type = 'menu' AND iam_resources.status = 'active' AND iam_resources.code NOT LIKE 'platform:%'", tenantSubQ).
			Order("iam_resources.sort ASC").
			Distinct("iam_resources.id", "iam_resources.parent_id", "iam_resources.type",
				"iam_resources.name", "iam_resources.code", "iam_resources.path",
				"iam_resources.component", "iam_resources.icon", "iam_resources.visible",
				"iam_resources.sort", "iam_resources.status", "iam_resources.description",
				"iam_resources.method", "iam_resources.api_path",
				"iam_resources.created_at", "iam_resources.updated_at").
			Find(&tenantMenus).Error; err != nil {
			return nil, err
		}
		allMenus = append(allMenus, tenantMenus...)
	}

	return allMenus, nil
}

// GetUserActiveRolesByScope returns active roles assigned to userID within a specific scope.
// For scope_type="tenant", only roles whose tenant_id matches tenantID are returned.
// For scope_type="platform", only platform roles (tenant_id IS NULL) are returned.
func (r *Repo) GetUserActiveRolesByScope(ctx context.Context, userID, scopeType, tenantID string) ([]model.Role, error) {
	gdb := r.db()
	if gdb == nil {
		return nil, errors.New("database not ready")
	}
	q := gdb.WithContext(ctx).
		Joins("JOIN user_roles ur ON ur.role_id = roles.id").
		Where("ur.user_id = ? AND roles.scope_type = ? AND roles.status = 'active'", userID, scopeType)
	if scopeType == "tenant" {
		q = q.Where("roles.tenant_id = ?", tenantID)
	} else {
		q = q.Where("roles.tenant_id IS NULL")
	}
	var rows []model.Role
	return rows, q.Order("roles.created_at ASC").Find(&rows).Error
}

// HasTenantRole returns true if the user has at least one active role scoped to tenantID
// AND the tenant itself is active (status='active').
func (r *Repo) HasTenantRole(ctx context.Context, userID, tenantID string) (bool, error) {
	gdb := r.db()
	if gdb == nil {
		return false, nil
	}
	var count int64
	err := gdb.WithContext(ctx).
		Table("user_roles ur").
		Joins("JOIN roles r ON r.id = ur.role_id").
		Joins("JOIN tenants t ON t.id = r.tenant_id AND t.status = 'active'").
		Where("ur.user_id = ? AND r.scope_type = 'tenant' AND r.tenant_id = ? AND r.status = 'active'",
			userID, tenantID).
		Count(&count).Error
	return count > 0, err
}

// HasActiveTenant returns true if a tenant with the given ID exists and has status='active'.
func (r *Repo) HasActiveTenant(ctx context.Context, tenantID string) (bool, error) {
	gdb := r.db()
	if gdb == nil {
		return false, nil
	}
	var count int64
	err := gdb.WithContext(ctx).
		Table("tenants").
		Where("id = ? AND status = 'active'", tenantID).
		Count(&count).Error
	return count > 0, err
}

// HasActivePlatformRole returns true if the user has at least one active platform-scoped role.
// This is distinct from IsSuperAdmin: a non-SA user can still have active platform roles.
func (r *Repo) HasActivePlatformRole(ctx context.Context, userID string) (bool, error) {
	gdb := r.db()
	if gdb == nil {
		return false, nil
	}
	var count int64
	err := gdb.WithContext(ctx).
		Table("user_roles ur").
		Joins("JOIN roles r ON r.id = ur.role_id").
		Where("ur.user_id = ? AND r.scope_type = 'platform' AND r.status = 'active' AND r.tenant_id IS NULL",
			userID).
		Count(&count).Error
	return count > 0, err
}

// GetUserActiveTenants returns active tenants in which the user has at least one active role.
func (r *Repo) GetUserActiveTenants(ctx context.Context, userID string) ([]struct {
	ID   string
	Name string
}, error) {
	gdb := r.db()
	if gdb == nil {
		return nil, errors.New("database not ready")
	}
	var rows []struct {
		ID   string
		Name string
	}
	err := gdb.WithContext(ctx).
		Table("tenants t").
		Select("t.id, t.name").
		Where("t.status = 'active'").
		Where(`EXISTS (
			SELECT 1 FROM roles r
			JOIN user_roles ur ON ur.role_id = r.id
			WHERE r.tenant_id = t.id
			  AND r.scope_type = 'tenant'
			  AND r.status = 'active'
			  AND ur.user_id = ?
		)`, userID).
		Order("t.created_at ASC").
		Scan(&rows).Error
	return rows, err
}

// GetAllActiveTenants returns all tenants with status='active'.
func (r *Repo) GetAllActiveTenants(ctx context.Context) ([]struct {
	ID   string
	Name string
}, error) {
	gdb := r.db()
	if gdb == nil {
		return nil, errors.New("database not ready")
	}
	var rows []struct {
		ID   string
		Name string
	}
	err := gdb.WithContext(ctx).
		Table("tenants").
		Select("id, name").
		Where("status = 'active'").
		Order("created_at ASC").
		Scan(&rows).Error
	return rows, err
}

// GetAllActivePlatformResourceCodes returns codes for every active platform:* resource.
// Used for super-admin platform view.
func (r *Repo) GetAllActivePlatformResourceCodes(ctx context.Context) ([]string, error) {
	gdb := r.db()
	if gdb == nil {
		return nil, errors.New("database not ready")
	}
	var codes []string
	err := gdb.WithContext(ctx).Model(&model.IAMResource{}).
		Where("status = 'active' AND code LIKE 'platform:%'").
		Pluck("code", &codes).Error
	return codes, err
}

// GetAllActiveTenantResourceCodes returns codes for every active non-platform:* resource.
// Used for super-admin tenant view.
func (r *Repo) GetAllActiveTenantResourceCodes(ctx context.Context) ([]string, error) {
	gdb := r.db()
	if gdb == nil {
		return nil, errors.New("database not ready")
	}
	var codes []string
	err := gdb.WithContext(ctx).Model(&model.IAMResource{}).
		Where("status = 'active' AND code NOT LIKE 'platform:%'").
		Pluck("code", &codes).Error
	return codes, err
}

// GetAllActivePlatformMenus returns active menu resources with code LIKE 'platform:%'.
func (r *Repo) GetAllActivePlatformMenus(ctx context.Context) ([]model.IAMResource, error) {
	gdb := r.db()
	if gdb == nil {
		return nil, errors.New("database not ready")
	}
	var rows []model.IAMResource
	err := gdb.WithContext(ctx).
		Where("type = 'menu' AND status = 'active' AND code LIKE 'platform:%'").
		Order("sort ASC, created_at ASC").Find(&rows).Error
	return rows, err
}

// GetAllActiveTenantMenus returns active menu resources with code NOT LIKE 'platform:%'.
func (r *Repo) GetAllActiveTenantMenus(ctx context.Context) ([]model.IAMResource, error) {
	gdb := r.db()
	if gdb == nil {
		return nil, errors.New("database not ready")
	}
	var rows []model.IAMResource
	err := gdb.WithContext(ctx).
		Where("type = 'menu' AND status = 'active' AND code NOT LIKE 'platform:%'").
		Order("sort ASC, created_at ASC").Find(&rows).Error
	return rows, err
}

// GetUserPlatformMenuResources returns active platform:* menu resources from active platform roles.
func (r *Repo) GetUserPlatformMenuResources(ctx context.Context, userID string) ([]model.IAMResource, error) {
	gdb := r.db()
	if gdb == nil {
		return nil, errors.New("database not ready")
	}
	subQ := gdb.Table("user_roles ur").
		Joins("JOIN roles r ON r.id = ur.role_id").
		Where("ur.user_id = ? AND r.scope_type = 'platform' AND r.status = 'active' AND r.tenant_id IS NULL", userID).
		Select("r.id")

	var rows []model.IAMResource
	err := gdb.WithContext(ctx).
		Joins("JOIN role_resources rr ON rr.resource_id = iam_resources.id").
		Where("rr.role_id IN (?) AND iam_resources.type = 'menu' AND iam_resources.status = 'active' AND iam_resources.code LIKE 'platform:%'", subQ).
		Order("iam_resources.sort ASC").
		Distinct("iam_resources.id", "iam_resources.parent_id", "iam_resources.type",
			"iam_resources.name", "iam_resources.code", "iam_resources.path",
			"iam_resources.component", "iam_resources.icon", "iam_resources.visible",
			"iam_resources.sort", "iam_resources.status", "iam_resources.description",
			"iam_resources.method", "iam_resources.api_path",
			"iam_resources.created_at", "iam_resources.updated_at").
		Find(&rows).Error
	return rows, err
}

// GetUserTenantMenuResourcesByTenant returns active non-platform:* menu resources from active
// tenant roles for the specified tenantID (also requires tenant.status=active).
func (r *Repo) GetUserTenantMenuResourcesByTenant(ctx context.Context, userID, tenantID string) ([]model.IAMResource, error) {
	gdb := r.db()
	if gdb == nil {
		return nil, errors.New("database not ready")
	}
	subQ := gdb.Table("user_roles ur").
		Joins("JOIN roles r ON r.id = ur.role_id").
		Joins("JOIN tenants t ON t.id = r.tenant_id AND t.status = 'active'").
		Where("ur.user_id = ? AND r.scope_type = 'tenant' AND r.tenant_id = ? AND r.status = 'active'", userID, tenantID).
		Select("r.id")

	var rows []model.IAMResource
	err := gdb.WithContext(ctx).
		Joins("JOIN role_resources rr ON rr.resource_id = iam_resources.id").
		Where("rr.role_id IN (?) AND iam_resources.type = 'menu' AND iam_resources.status = 'active' AND iam_resources.code NOT LIKE 'platform:%'", subQ).
		Order("iam_resources.sort ASC").
		Distinct("iam_resources.id", "iam_resources.parent_id", "iam_resources.type",
			"iam_resources.name", "iam_resources.code", "iam_resources.path",
			"iam_resources.component", "iam_resources.icon", "iam_resources.visible",
			"iam_resources.sort", "iam_resources.status", "iam_resources.description",
			"iam_resources.method", "iam_resources.api_path",
			"iam_resources.created_at", "iam_resources.updated_at").
		Find(&rows).Error
	return rows, err
}

// GetUserPlatformPermissionCodes returns platform:* resource codes from active platform roles.
func (r *Repo) GetUserPlatformPermissionCodes(ctx context.Context, userID string) ([]string, error) {
	gdb := r.db()
	if gdb == nil {
		return nil, errors.New("database not ready")
	}
	subQ := gdb.Table("user_roles ur").
		Joins("JOIN roles r ON r.id = ur.role_id").
		Where("ur.user_id = ? AND r.scope_type = 'platform' AND r.status = 'active' AND r.tenant_id IS NULL", userID).
		Select("r.id")

	var codes []string
	err := gdb.WithContext(ctx).
		Table("iam_resources ir").
		Joins("JOIN role_resources rr ON rr.resource_id = ir.id").
		Where("rr.role_id IN (?) AND ir.status = 'active' AND ir.code LIKE 'platform:%'", subQ).
		Distinct("ir.code").
		Pluck("ir.code", &codes).Error
	return codes, err
}

// GetUserTenantPermissionCodes returns non-platform:* resource codes from active tenant roles
// for the specified tenantID (also requires tenant.status=active).
func (r *Repo) GetUserTenantPermissionCodes(ctx context.Context, userID, tenantID string) ([]string, error) {
	gdb := r.db()
	if gdb == nil {
		return nil, errors.New("database not ready")
	}
	subQ := gdb.Table("user_roles ur").
		Joins("JOIN roles r ON r.id = ur.role_id").
		Joins("JOIN tenants t ON t.id = r.tenant_id AND t.status = 'active'").
		Where("ur.user_id = ? AND r.scope_type = 'tenant' AND r.tenant_id = ? AND r.status = 'active'", userID, tenantID).
		Select("r.id")

	var codes []string
	err := gdb.WithContext(ctx).
		Table("iam_resources ir").
		Joins("JOIN role_resources rr ON rr.resource_id = ir.id").
		Where("rr.role_id IN (?) AND ir.status = 'active' AND ir.code NOT LIKE 'platform:%'", subQ).
		Distinct("ir.code").
		Pluck("ir.code", &codes).Error
	return codes, err
}

// GetUserPlatformRoleItems returns active platform-scoped roles assigned to the user.
func (r *Repo) GetUserPlatformRoleItems(ctx context.Context, userID string) ([]model.Role, error) {
	gdb := r.db()
	if gdb == nil {
		return nil, errors.New("database not ready")
	}
	var rows []model.Role
	err := gdb.WithContext(ctx).
		Joins("JOIN user_roles ur ON ur.role_id = roles.id").
		Where("ur.user_id = ? AND roles.scope_type = 'platform' AND roles.status = 'active'", userID).
		Order("roles.created_at ASC").
		Find(&rows).Error
	return rows, err
}

// GetUserTenantRoleItems returns active tenant-scoped roles assigned to the user for tenantID
// (also requires tenant.status=active).
func (r *Repo) GetUserTenantRoleItems(ctx context.Context, userID, tenantID string) ([]model.Role, error) {
	gdb := r.db()
	if gdb == nil {
		return nil, errors.New("database not ready")
	}
	var rows []model.Role
	err := gdb.WithContext(ctx).
		Joins("JOIN user_roles ur ON ur.role_id = roles.id").
		Joins("JOIN tenants t ON t.id = roles.tenant_id AND t.status = 'active'").
		Where("ur.user_id = ? AND roles.scope_type = 'tenant' AND roles.tenant_id = ? AND roles.status = 'active'",
			userID, tenantID).
		Order("roles.created_at ASC").
		Find(&rows).Error
	return rows, err
}

// GetEarliestActiveTenantWithRole returns the earliest active tenant (by created_at) where
// the user has at least one active role.
func (r *Repo) GetEarliestActiveTenantWithRole(ctx context.Context, userID string) (id, name string, err error) {
	gdb := r.db()
	if gdb == nil {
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

// ─── Audit ───────────────────────────────────────────────────────────────────

// WriteAuditLog persists a single IAM audit entry.
// Errors are logged at ERROR level but do not abort the caller's operation —
// audit failures are non-fatal to the IAM write, but must be surfaced.
func (r *Repo) WriteAuditLog(ctx context.Context, entry model.RBACAuditLog) {
	gdb := r.db()
	if gdb == nil {
		return
	}
	entry.ID = uuid.NewString()
	entry.CreatedAt = time.Now().UTC()
	if err := gdb.WithContext(ctx).Create(&entry).Error; err != nil {
		slog.Error("rbac audit log write failed",
			"err", err,
			"action", entry.Action,
			"actor_id", entry.ActorID,
			"target_type", entry.TargetType,
			"target_id", entry.TargetID,
		)
	}
}

// ─── helpers ─────────────────────────────────────────────────────────────────

func isUniqueViolation(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "duplicate") ||
		strings.Contains(msg, "unique") ||
		strings.Contains(msg, "23505") // postgres error code
}
