package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"Go-React-Admin/server/internal/platform/iam/dto"
	"Go-React-Admin/server/internal/platform/iam/model"
	"Go-React-Admin/server/internal/platform/iam/repo"
	apctx "Go-React-Admin/server/internal/shared/ctx"
)

// auditJSON serialises v to compact JSON for audit state snapshots.
// Returns "{}" on error to ensure audit writes never panic.
func auditJSON(v interface{}) string {
	if v == nil {
		return "{}"
	}
	b, err := json.Marshal(v)
	if err != nil {
		return "{}"
	}
	return string(b)
}

var (
	ErrNotFound   = errors.New("not found")
	ErrConflict   = errors.New("conflict")
	ErrBadRequest = errors.New("bad request")
	ErrForbidden  = errors.New("forbidden")

	// Structured errors for /me view validation — mapped to 403 sub-codes by handler.
	ErrMissingTenantHeader = errors.New("X-Tenant-Id header required")
	ErrTenantDisabled      = errors.New("tenant not found or disabled")
	ErrNoTenantRole        = errors.New("no active role in tenant")
)

const superAdminBuiltInCode = "platform_super_admin"
const platformResourcePrefix = "platform:"

type Service struct {
	repo *repo.Repo
}

func New(r *repo.Repo) *Service {
	return &Service{repo: r}
}

// ─── /me ─────────────────────────────────────────────────────────────────────

// Me returns identity, permissions, and menu tree for the current request view.
//
// View logic (ADR-0005):
//
//   - No X-Tenant-Id header + can_access_platform  → view=platform, platform:* only.
//   - No X-Tenant-Id header + !can_access_platform → view=none, empty permissions.
//   - X-Tenant-Id header present:
//   - tenant not active  → ErrTenantDisabled (40311)
//   - user has no role   → ErrNoTenantRole   (40312)
//   - valid              → view=tenant, non-platform:* only.
func (s *Service) Me(ctx context.Context) (dto.Me, error) {
	userID := apctx.UserID(ctx)
	userName := apctx.UserName(ctx)
	tenantID := apctx.TenantID(ctx)

	isSuperAdmin, err := s.repo.IsSuperAdmin(ctx, userID)
	if err != nil {
		return dto.Me{}, err
	}

	// can_access_platform: super admin OR any active platform role.
	canAccessPlatform := isSuperAdmin
	if !canAccessPlatform {
		hasPlatformRole, pErr := s.repo.HasActivePlatformRole(ctx, userID)
		if pErr == nil {
			canAccessPlatform = hasPlatformRole
		}
	}

	// Build tenants list.
	var tenantRefs []dto.TenantRef
	if isSuperAdmin {
		rows, tErr := s.repo.GetAllActiveTenants(ctx)
		if tErr != nil {
			return dto.Me{}, tErr
		}
		for _, t := range rows {
			tenantRefs = append(tenantRefs, dto.TenantRef{ID: t.ID, Name: t.Name})
		}
	} else {
		rows, tErr := s.repo.GetUserActiveTenants(ctx, userID)
		if tErr != nil {
			return dto.Me{}, tErr
		}
		for _, t := range rows {
			tenantRefs = append(tenantRefs, dto.TenantRef{ID: t.ID, Name: t.Name})
		}
	}
	if tenantRefs == nil {
		tenantRefs = []dto.TenantRef{}
	}

	// defaultTenantID: empty for platform users; first tenant in tenantRefs otherwise.
	defaultTenantID := ""
	if !canAccessPlatform && len(tenantRefs) > 0 {
		defaultTenantID = tenantRefs[0].ID
	}

	// ── Tenant view (X-Tenant-Id header present) ──────────────────────────
	if tenantID != "" {
		// Validate tenant is active.
		active, aErr := s.repo.HasActiveTenant(ctx, tenantID)
		if aErr != nil {
			return dto.Me{}, aErr
		}
		if !active {
			return dto.Me{}, ErrTenantDisabled
		}
		// Validate user has access (SA skips).
		if !isSuperAdmin {
			hasRole, rErr := s.repo.HasTenantRole(ctx, userID, tenantID)
			if rErr != nil {
				return dto.Me{}, rErr
			}
			if !hasRole {
				return dto.Me{}, ErrNoTenantRole
			}
		}

		// Look up tenant name.
		tenantName := ""
		for _, t := range tenantRefs {
			if t.ID == tenantID {
				tenantName = t.Name
				break
			}
		}
		if tenantName == "" {
			// fallback: SA with a valid tenant not in their own list (shouldn't happen)
			rows, _ := s.repo.GetAllActiveTenants(ctx)
			for _, t := range rows {
				if t.ID == tenantID {
					tenantName = t.Name
					break
				}
			}
		}

		// Permissions (non-platform:* only).
		var permissions []string
		if isSuperAdmin {
			permissions, err = s.repo.GetAllActiveTenantResourceCodes(ctx)
		} else {
			permissions, err = s.repo.GetUserTenantPermissionCodes(ctx, userID, tenantID)
		}
		if err != nil {
			permissions = []string{}
		}

		// Roles (tenant-scoped for this tenant only).
		var roleItems []dto.RoleItem
		if isSuperAdmin {
			rows, rErr := s.repo.GetUserTenantRoleItems(ctx, userID, tenantID)
			if rErr == nil {
				for _, r := range rows {
					roleItems = append(roleItems, toRoleItem(r))
				}
			}
		} else {
			rows, rErr := s.repo.GetUserTenantRoleItems(ctx, userID, tenantID)
			if rErr == nil {
				for _, r := range rows {
					roleItems = append(roleItems, toRoleItem(r))
				}
			}
		}
		if roleItems == nil {
			roleItems = []dto.RoleItem{}
		}

		// Menus (non-platform:* only).
		var menus []model.IAMResource
		if isSuperAdmin {
			menus, err = s.repo.GetAllActiveTenantMenus(ctx)
		} else {
			menus, err = s.repo.GetUserTenantMenuResourcesByTenant(ctx, userID, tenantID)
		}
		if err != nil {
			menus = nil
		}

		return dto.Me{
			View:              "tenant",
			UserID:            userID,
			UserName:          userName,
			DisplayName:       userName,
			TenantID:          tenantID,
			TenantName:        tenantName,
			CanAccessPlatform: canAccessPlatform,
			IsSuperAdmin:      isSuperAdmin,
			Tenants:           tenantRefs,
			DefaultTenantID:   "", // platform users have no default; tenants list shows options
			Roles:             roleItems,
			Permissions:       permissions,
			MenuTree:          buildMenuTree(menus, nil),
		}, nil
	}

	// ── Platform or none view (no X-Tenant-Id header) ─────────────────────
	if canAccessPlatform {
		// Platform view: only platform:* resources.
		var permissions []string
		if isSuperAdmin {
			permissions, err = s.repo.GetAllActivePlatformResourceCodes(ctx)
		} else {
			permissions, err = s.repo.GetUserPlatformPermissionCodes(ctx, userID)
		}
		if err != nil {
			permissions = []string{}
		}

		var roleItems []dto.RoleItem
		if isSuperAdmin {
			rows, rErr := s.repo.GetUserPlatformRoleItems(ctx, userID)
			if rErr == nil {
				for _, r := range rows {
					roleItems = append(roleItems, toRoleItem(r))
				}
			}
		} else {
			rows, rErr := s.repo.GetUserPlatformRoleItems(ctx, userID)
			if rErr == nil {
				for _, r := range rows {
					roleItems = append(roleItems, toRoleItem(r))
				}
			}
		}
		if roleItems == nil {
			roleItems = []dto.RoleItem{}
		}

		var menus []model.IAMResource
		if isSuperAdmin {
			menus, err = s.repo.GetAllActivePlatformMenus(ctx)
		} else {
			menus, err = s.repo.GetUserPlatformMenuResources(ctx, userID)
		}
		if err != nil {
			menus = nil
		}

		return dto.Me{
			View:              "platform",
			UserID:            userID,
			UserName:          userName,
			DisplayName:       userName,
			CanAccessPlatform: true,
			IsSuperAdmin:      isSuperAdmin,
			Tenants:           tenantRefs,
			DefaultTenantID:   "", // platform users: no default tenant
			Roles:             roleItems,
			Permissions:       permissions,
			MenuTree:          buildMenuTree(menus, nil),
		}, nil
	}

	// No platform access and no tenant header → view=none.
	return dto.Me{
		View:              "none",
		UserID:            userID,
		UserName:          userName,
		DisplayName:       userName,
		CanAccessPlatform: false,
		IsSuperAdmin:      false,
		Tenants:           tenantRefs,
		DefaultTenantID:   defaultTenantID,
		Roles:             []dto.RoleItem{},
		Permissions:       []string{},
		MenuTree:          []dto.MenuNode{},
	}, nil
}

// ─── Permissions (used by middleware) ────────────────────────────────────────

// IsSuperAdmin returns true if the given user has super admin status.
func (s *Service) IsSuperAdmin(ctx context.Context, userID string) (bool, error) {
	return s.repo.IsSuperAdmin(ctx, userID)
}

// HasPlatformPermission returns true if the user has the given permission code
// via active platform-scoped roles only. Super-admins always pass.
// Tenant roles never satisfy a platform permission check.
func (s *Service) HasPlatformPermission(ctx context.Context, userID, code string) (bool, error) {
	isSA, err := s.repo.IsSuperAdmin(ctx, userID)
	if err != nil {
		return false, err
	}
	if isSA {
		return true, nil
	}
	codes, err := s.repo.GetUserPlatformPermissions(ctx, userID)
	if err != nil {
		return false, err
	}
	for _, c := range codes {
		if c == code {
			return true, nil
		}
	}
	return false, nil
}

// HasTenantPermission returns true if the user has the given permission code
// via active tenant-scoped roles for tenantID only. Super-admins always pass.
// Platform roles never satisfy a tenant permission check.
func (s *Service) HasTenantPermission(ctx context.Context, userID, tenantID, code string) (bool, error) {
	isSA, err := s.repo.IsSuperAdmin(ctx, userID)
	if err != nil {
		return false, err
	}
	if isSA {
		return true, nil
	}
	codes, err := s.repo.GetUserTenantPermissions(ctx, userID, tenantID)
	if err != nil {
		return false, err
	}
	for _, c := range codes {
		if c == code {
			return true, nil
		}
	}
	return false, nil
}

// HasTenantRole returns true if the user has an active role in the target tenant
// (also requires tenant.status=active).
func (s *Service) HasTenantRole(ctx context.Context, userID, tenantID string) (bool, error) {
	return s.repo.HasTenantRole(ctx, userID, tenantID)
}

// HasActiveTenant returns true if the tenant exists and has status=active.
func (s *Service) HasActiveTenant(ctx context.Context, tenantID string) (bool, error) {
	return s.repo.HasActiveTenant(ctx, tenantID)
}

// HasActivePlatformRole returns true if the user has at least one active platform role.
func (s *Service) HasActivePlatformRole(ctx context.Context, userID string) (bool, error) {
	return s.repo.HasActivePlatformRole(ctx, userID)
}

// ─── Resources ───────────────────────────────────────────────────────────────

func (s *Service) ListResources(ctx context.Context, q dto.ResourceListQuery) ([]dto.ResourceItem, error) {
	rows, err := s.repo.ListResources(ctx, q.Type, q.Status)
	if err != nil {
		return nil, err
	}
	out := make([]dto.ResourceItem, 0, len(rows))
	for _, r := range rows {
		out = append(out, toResourceItem(r))
	}
	return out, nil
}

func (s *Service) GetResourceTree(ctx context.Context) ([]dto.ResourceNode, error) {
	rows, err := s.repo.ListResources(ctx, "", "active")
	if err != nil {
		return nil, err
	}
	items := make([]dto.ResourceItem, 0, len(rows))
	for _, r := range rows {
		items = append(items, toResourceItem(r))
	}
	return buildResourceTree(items, nil), nil
}

func (s *Service) CreateResource(ctx context.Context, req dto.CreateResourceRequest) (*dto.ResourceItem, error) {
	req.Code = strings.TrimSpace(req.Code)
	req.Name = strings.TrimSpace(req.Name)
	if req.Code == "" || req.Name == "" {
		return nil, ErrBadRequest
	}
	if req.Type == "api" && (req.Method == "" || req.APIPath == "") {
		return nil, fmt.Errorf("%w: api type requires method and api_path", ErrBadRequest)
	}

	// Validate parent: must exist and must be of type "menu".
	if req.ParentID != nil && *req.ParentID != "" {
		parent, err := s.repo.GetResource(ctx, *req.ParentID)
		if err != nil {
			if errors.Is(err, repo.ErrNotFound) {
				return nil, fmt.Errorf("%w: parent_id not found", ErrBadRequest)
			}
			return nil, err
		}
		if parent.Type != "menu" {
			return nil, fmt.Errorf("%w: parent must be a menu resource", ErrBadRequest)
		}
	}

	visible := true
	if req.Visible != nil {
		visible = *req.Visible
	}

	row := model.IAMResource{
		ParentID:    req.ParentID,
		Type:        req.Type,
		Name:        req.Name,
		Code:        req.Code,
		Path:        req.Path,
		Component:   req.Component,
		Icon:        req.Icon,
		Visible:     visible,
		Method:      strings.ToUpper(req.Method),
		APIPath:     req.APIPath,
		Sort:        req.Sort,
		Status:      "active",
		Description: req.Description,
	}

	created, err := s.repo.CreateResource(ctx, row)
	if err != nil {
		if errors.Is(err, repo.ErrConflict) {
			return nil, ErrConflict
		}
		return nil, err
	}
	out := toResourceItem(*created)
	callerID := apctx.UserID(ctx)
	s.repo.WriteAuditLog(ctx, model.RBACAuditLog{
		ActorID:     callerID,
		Action:      "resource:create",
		TargetType:  "resource",
		TargetID:    created.ID,
		BeforeState: "{}",
		AfterState:  auditJSON(out),
	})
	return &out, nil
}

func (s *Service) UpdateResource(ctx context.Context, id string, req dto.UpdateResourceRequest) (*dto.ResourceItem, error) {
	// Early validation — before any DB round-trip.
	if req.Status != nil && *req.Status != "active" && *req.Status != "disabled" {
		return nil, fmt.Errorf("%w: status must be 'active' or 'disabled'", ErrBadRequest)
	}

	_, err := s.repo.GetResource(ctx, id)
	if err != nil {
		if errors.Is(err, repo.ErrNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	updates := make(map[string]interface{})

	// Handle parent_id update with type and cycle detection.
	if req.ParentID != nil {
		newParent := strings.TrimSpace(*req.ParentID)
		if newParent == "" {
			// Move to root.
			updates["parent_id"] = nil
		} else {
			// Self-reference check.
			if newParent == id {
				return nil, fmt.Errorf("%w: resource cannot be its own parent", ErrBadRequest)
			}
			// Ensure new parent exists and is of type "menu".
			parentRes, err := s.repo.GetResource(ctx, newParent)
			if err != nil {
				if errors.Is(err, repo.ErrNotFound) {
					return nil, fmt.Errorf("%w: parent_id not found", ErrBadRequest)
				}
				return nil, err
			}
			if parentRes.Type != "menu" {
				return nil, fmt.Errorf("%w: parent must be a menu resource", ErrBadRequest)
			}
			// Cycle detection: ensure newParent is not a descendant of id.
			parentMap, err := s.repo.GetAllResourceParents(ctx)
			if err != nil {
				return nil, err
			}
			if isDescendant(parentMap, newParent, id) {
				return nil, fmt.Errorf("%w: circular parent reference detected", ErrBadRequest)
			}
			updates["parent_id"] = newParent
		}
	}

	if req.Name != nil {
		updates["name"] = strings.TrimSpace(*req.Name)
	}
	if req.Path != nil {
		updates["path"] = *req.Path
	}
	if req.Component != nil {
		updates["component"] = *req.Component
	}
	if req.Icon != nil {
		updates["icon"] = *req.Icon
	}
	if req.Visible != nil {
		updates["visible"] = *req.Visible
	}
	if req.Method != nil {
		updates["method"] = strings.ToUpper(*req.Method)
	}
	if req.APIPath != nil {
		updates["api_path"] = *req.APIPath
	}
	if req.Sort != nil {
		updates["sort"] = *req.Sort
	}
	if req.Status != nil {
		updates["status"] = *req.Status
	}
	if req.Description != nil {
		updates["description"] = *req.Description
	}
	updates["updated_at"] = time.Now().UTC()

	before, _ := s.repo.GetResource(ctx, id)
	updated, err := s.repo.UpdateResource(ctx, id, updates)
	if err != nil {
		if errors.Is(err, repo.ErrNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	out := toResourceItem(*updated)
	auditCallerID := apctx.UserID(ctx)
	s.repo.WriteAuditLog(ctx, model.RBACAuditLog{
		ActorID:     auditCallerID,
		Action:      "resource:update",
		TargetType:  "resource",
		TargetID:    id,
		BeforeState: auditJSON(before),
		AfterState:  auditJSON(out),
	})
	return &out, nil
}

// isDescendant returns true if targetID is an ancestor of nodeID (i.e., nodeID
// is in the subtree rooted at targetID). We walk UP from nodeID using parentMap.
func isDescendant(parentMap map[string]*string, nodeID, targetID string) bool {
	current := nodeID
	for {
		parentPtr, ok := parentMap[current]
		if !ok || parentPtr == nil {
			return false
		}
		parent := *parentPtr
		if parent == targetID {
			return true
		}
		current = parent
	}
}

func (s *Service) DeleteResource(ctx context.Context, id string) error {
	callerID := apctx.UserID(ctx)
	before, _ := s.repo.GetResource(ctx, id)
	err := s.repo.DeleteResource(ctx, id)
	if err != nil {
		if errors.Is(err, repo.ErrNotFound) {
			return ErrNotFound
		}
		if errors.Is(err, repo.ErrConflict) {
			return ErrConflict
		}
		return err
	}
	s.repo.WriteAuditLog(ctx, model.RBACAuditLog{
		ActorID:     callerID,
		Action:      "resource:delete",
		TargetType:  "resource",
		TargetID:    id,
		BeforeState: auditJSON(before),
		AfterState:  "{}",
	})
	return nil
}

// ─── Roles ────────────────────────────────────────────────────────────────────

func (s *Service) GetRole(ctx context.Context, id string) (*dto.RoleItem, error) {
	role, err := s.repo.GetRole(ctx, id)
	if err != nil {
		if errors.Is(err, repo.ErrNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	out := toRoleItem(*role)
	return &out, nil
}

func (s *Service) ListRoles(ctx context.Context, q dto.RoleListQuery) ([]dto.RoleItem, error) {
	// Scope is determined by the request view (ctx tenant), not by query parameters.
	// Platform IAM routes have no tenant header → platform:* roles only.
	// Tenant IAM routes always have a tenant header (enforced by RequireTenantContext).
	tenantID := apctx.TenantID(ctx)
	if tenantID == "" {
		q.ScopeType = "platform"
		q.TenantID = ""
	} else {
		q.ScopeType = "tenant"
		q.TenantID = tenantID
	}

	rows, err := s.repo.ListRoles(ctx, q.ScopeType, q.TenantID, q.Keyword)
	if err != nil {
		return nil, err
	}
	out := make([]dto.RoleItem, 0, len(rows))
	for _, r := range rows {
		out = append(out, toRoleItem(r))
	}
	return out, nil
}

func (s *Service) CreateRole(ctx context.Context, req dto.CreateRoleRequest) (*dto.RoleItem, error) {
	if ctxTenantID := strings.TrimSpace(apctx.TenantID(ctx)); ctxTenantID != "" {
		req.ScopeType = "tenant"
		req.TenantID = &ctxTenantID
	}
	req.Code = strings.TrimSpace(req.Code)
	req.Name = strings.TrimSpace(req.Name)
	if req.Code == "" || req.Name == "" {
		return nil, ErrBadRequest
	}
	if req.ScopeType == "tenant" && (req.TenantID == nil || strings.TrimSpace(*req.TenantID) == "") {
		return nil, fmt.Errorf("%w: tenant_id required for tenant-scoped roles", ErrBadRequest)
	}

	callerID := apctx.UserID(ctx)
	isSA, err := s.repo.IsSuperAdmin(ctx, callerID)
	if err != nil {
		return nil, err
	}

	if !isSA {
		// Platform roles: only super-admin can create.
		if req.ScopeType == "platform" {
			return nil, fmt.Errorf("%w: only super-admin can create platform roles", ErrForbidden)
		}
		// Tenant roles: tenant_id must match the current request tenant.
		ctxTenantID := apctx.TenantID(ctx)
		if req.TenantID == nil || strings.TrimSpace(*req.TenantID) != ctxTenantID {
			return nil, fmt.Errorf("%w: tenant_id must match the current request tenant", ErrForbidden)
		}
		// Tenant membership is validated by RequireTenantContext middleware.
	}

	row := model.Role{
		ScopeType:   req.ScopeType,
		TenantID:    req.TenantID,
		Name:        req.Name,
		Code:        req.Code,
		Description: req.Description,
		Status:      "active",
		BuiltIn:     false,
	}
	created, err := s.repo.CreateRole(ctx, row)
	if err != nil {
		if errors.Is(err, repo.ErrConflict) {
			return nil, ErrConflict
		}
		return nil, err
	}
	out := toRoleItem(*created)
	s.repo.WriteAuditLog(ctx, model.RBACAuditLog{
		ActorID:     callerID,
		Action:      "role:create",
		TargetType:  "role",
		TargetID:    created.ID,
		BeforeState: "{}",
		AfterState:  auditJSON(out),
	})
	return &out, nil
}

func (s *Service) UpdateRole(ctx context.Context, id string, req dto.UpdateRoleRequest) (*dto.RoleItem, error) {
	// Early validation — before any DB round-trip.
	if req.Status != nil && *req.Status != "active" && *req.Status != "disabled" {
		return nil, fmt.Errorf("%w: status must be 'active' or 'disabled'", ErrBadRequest)
	}

	callerID := apctx.UserID(ctx)
	isSA, err := s.repo.IsSuperAdmin(ctx, callerID)
	if err != nil {
		return nil, err
	}

	// Load the role upfront for scope/built-in checks.
	role, err := s.repo.GetRole(ctx, id)
	if err != nil {
		if errors.Is(err, repo.ErrNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	// Built-in roles are immutable — no one, not even super-admin, may modify them.
	if role.BuiltIn {
		return nil, fmt.Errorf("%w: cannot modify built-in role", ErrForbidden)
	}

	if !isSA {
		// Platform roles: only super-admin.
		if role.ScopeType == "platform" {
			return nil, fmt.Errorf("%w: only super-admin can modify platform roles", ErrForbidden)
		}
		// Tenant roles: must be in the current request tenant.
		ctxTenantID := apctx.TenantID(ctx)
		if role.TenantID == nil || *role.TenantID != ctxTenantID {
			return nil, fmt.Errorf("%w: cannot modify role in another tenant", ErrForbidden)
		}
		// Tenant membership is validated by RequireTenantContext middleware.
	}

	updates := make(map[string]interface{})
	if req.Name != nil {
		updates["name"] = strings.TrimSpace(*req.Name)
	}
	if req.Description != nil {
		updates["description"] = *req.Description
	}
	if req.Status != nil {
		updates["status"] = *req.Status
	}
	if len(updates) == 0 {
		return nil, ErrBadRequest
	}

	updated, err := s.repo.UpdateRole(ctx, id, updates)
	if err != nil {
		if errors.Is(err, repo.ErrNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	out := toRoleItem(*updated)
	s.repo.WriteAuditLog(ctx, model.RBACAuditLog{
		ActorID:     callerID,
		Action:      "role:update",
		TargetType:  "role",
		TargetID:    id,
		BeforeState: auditJSON(role),
		AfterState:  auditJSON(out),
	})
	return &out, nil
}

func (s *Service) DeleteRole(ctx context.Context, id string) error {
	callerID := apctx.UserID(ctx)
	isSA, err := s.repo.IsSuperAdmin(ctx, callerID)
	if err != nil {
		return err
	}

	// Load role for scope/built-in checks before attempting deletion.
	role, err := s.repo.GetRole(ctx, id)
	if err != nil {
		if errors.Is(err, repo.ErrNotFound) {
			return ErrNotFound
		}
		return err
	}

	// Built-in roles are immutable — no one, not even super-admin, may delete them.
	if role.BuiltIn {
		return fmt.Errorf("%w: cannot delete built-in role", ErrForbidden)
	}

	if !isSA {
		// Platform roles: only super-admin.
		if role.ScopeType == "platform" {
			return fmt.Errorf("%w: only super-admin can delete platform roles", ErrForbidden)
		}
		// Tenant roles: must be in the current request tenant.
		ctxTenantID := apctx.TenantID(ctx)
		if role.TenantID == nil || *role.TenantID != ctxTenantID {
			return fmt.Errorf("%w: cannot delete role in another tenant", ErrForbidden)
		}
		// Tenant membership is validated by RequireTenantContext middleware.
	}

	if err := s.repo.DeleteRole(ctx, id); err != nil {
		if errors.Is(err, repo.ErrNotFound) {
			return ErrNotFound
		}
		if errors.Is(err, repo.ErrConflict) {
			return ErrConflict
		}
		return err
	}
	s.repo.WriteAuditLog(ctx, model.RBACAuditLog{
		ActorID:     callerID,
		Action:      "role:delete",
		TargetType:  "role",
		TargetID:    id,
		BeforeState: auditJSON(role),
		AfterState:  "{}",
	})
	return nil
}

func (s *Service) GetRoleResources(ctx context.Context, roleID string) ([]dto.ResourceItem, error) {
	role, err := s.repo.GetRole(ctx, roleID)
	if err != nil {
		if errors.Is(err, repo.ErrNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	callerID := apctx.UserID(ctx)
	isSA, err := s.repo.IsSuperAdmin(ctx, callerID)
	if err != nil {
		return nil, err
	}

	if !isSA {
		// Built-in role resource details are restricted to super-admin.
		if role.BuiltIn {
			return nil, fmt.Errorf("%w: built-in role resource details are restricted to super-admin", ErrForbidden)
		}
		// Platform role resources: only super-admin.
		if role.ScopeType == "platform" {
			return nil, fmt.Errorf("%w: only super-admin can view platform role resources", ErrForbidden)
		}
		// Tenant role resources: role must belong to the current tenant.
		ctxTenantID := apctx.TenantID(ctx)
		if ctxTenantID == "" {
			return nil, fmt.Errorf("%w: tenant context required", ErrForbidden)
		}
		if role.TenantID == nil || *role.TenantID != ctxTenantID {
			return nil, fmt.Errorf("%w: cannot view resources of a role in another tenant", ErrForbidden)
		}
		// Tenant membership is validated by RequireTenantContext middleware.
	}

	rows, err := s.repo.GetRoleResources(ctx, roleID)
	if err != nil {
		return nil, err
	}
	out := make([]dto.ResourceItem, 0, len(rows))
	for _, r := range rows {
		out = append(out, toResourceItem(r))
	}
	return out, nil
}

func (s *Service) SetRoleResources(ctx context.Context, roleID string, resourceIDs []string) error {
	// De-duplicate resource IDs before any validation.
	resourceIDs = deduplicateStrings(resourceIDs)

	role, err := s.repo.GetRole(ctx, roleID)
	if err != nil {
		if errors.Is(err, repo.ErrNotFound) {
			return ErrNotFound
		}
		return err
	}

	// Built-in roles are immutable — no one, not even super-admin, may modify their resources.
	if role.BuiltIn {
		return fmt.Errorf("%w: cannot modify built-in role resources", ErrForbidden)
	}

	callerID := apctx.UserID(ctx)
	isSA, err := s.repo.IsSuperAdmin(ctx, callerID)
	if err != nil {
		return err
	}

	if !isSA {
		// Platform roles: only super-admin.
		if role.ScopeType == "platform" {
			return fmt.Errorf("%w: only super-admin can modify platform role resources", ErrForbidden)
		}
		// Tenant roles: must belong to the current request tenant.
		ctxTenantID := apctx.TenantID(ctx)
		if role.TenantID == nil || *role.TenantID != ctxTenantID {
			return fmt.Errorf("%w: cannot modify resources of a role in another tenant", ErrForbidden)
		}
		// Tenant membership is validated by RequireTenantContext middleware.

		// Delegation check: use only tenant-scoped permissions (not platform union).
		// Spec: non-SA can only delegate resources they hold via tenant roles.
		callerCodes, err := s.repo.GetUserTenantPermissions(ctx, callerID, ctxTenantID)
		if err != nil {
			return err
		}
		callerCodeSet := make(map[string]bool, len(callerCodes))
		for _, c := range callerCodes {
			callerCodeSet[c] = true
		}

		// PRESERVE LOGIC: get existing role resources; keep the ones caller cannot delegate.
		existingResources, err := s.repo.GetRoleResources(ctx, roleID)
		if err != nil {
			return err
		}
		preservedIDs := make([]string, 0, len(existingResources))
		for _, res := range existingResources {
			if !callerCodeSet[res.Code] {
				// Caller cannot delegate this resource (including disabled ones) — preserve it.
				preservedIDs = append(preservedIDs, res.ID)
			}
		}

		// Validate that submitted resource IDs exist and are delegatable by the caller.
		if len(resourceIDs) > 0 {
			found, err := s.repo.GetResourcesByIDs(ctx, resourceIDs)
			if err != nil {
				return err
			}
			foundSet := make(map[string]bool, len(found))
			for _, r := range found {
				foundSet[r.ID] = true
			}
			for _, rid := range resourceIDs {
				if !foundSet[rid] {
					return fmt.Errorf("%w: resource %q not found", ErrNotFound, rid)
				}
			}
			// Tenant role cannot hold platform:* resources.
			// Caller cannot assign resources outside their delegatable set.
			for _, res := range found {
				if strings.HasPrefix(res.Code, platformResourcePrefix) {
					return fmt.Errorf("%w: tenant role cannot hold platform resources (%q)", ErrForbidden, res.Code)
				}
				if !callerCodeSet[res.Code] {
					return fmt.Errorf("%w: cannot assign resource %q that you do not hold", ErrForbidden, res.Code)
				}
			}
		}

		// Expand submitted IDs to include menu ancestor nodes for tree consistency.
		expandedIDs, err := s.repo.ExpandWithMenuAncestors(ctx, resourceIDs)
		if err != nil {
			return err
		}

		// After ancestor expansion, re-verify every newly added ancestor is also delegatable.
		// Spec: "自动补菜单祖先后再校验新增集合"
		if len(expandedIDs) > 0 {
			expandedRes, err := s.repo.GetResourcesByIDs(ctx, expandedIDs)
			if err != nil {
				return err
			}
			for _, res := range expandedRes {
				if !callerCodeSet[res.Code] {
					return fmt.Errorf("%w: cannot assign resource %q (via ancestor expansion) that you do not hold", ErrForbidden, res.Code)
				}
			}
		}

		// Final set = preserved (caller can't touch) + expanded submitted (caller controls).
		finalIDs := deduplicateStrings(append(preservedIDs, expandedIDs...))
		if err := s.repo.SetRoleResources(ctx, roleID, finalIDs); err != nil {
			return err
		}
		s.repo.WriteAuditLog(ctx, model.RBACAuditLog{
			ActorID:     callerID,
			Action:      "role_resources:set",
			TargetType:  "role",
			TargetID:    roleID,
			BeforeState: "{}",
			AfterState:  auditJSON(map[string]interface{}{"resource_ids": finalIDs}),
		})
		return nil
	}

	// ── Super-admin path ──────────────────────────────────────────────────────

	// Validate every requested resource_id exists; return 404 (not FK 500).
	if len(resourceIDs) > 0 {
		found, err := s.repo.GetResourcesByIDs(ctx, resourceIDs)
		if err != nil {
			return err
		}
		foundSet := make(map[string]bool, len(found))
		for _, r := range found {
			foundSet[r.ID] = true
		}
		for _, rid := range resourceIDs {
			if !foundSet[rid] {
				return fmt.Errorf("%w: resource %q not found", ErrNotFound, rid)
			}
		}
		// Tenant roles can never hold platform:* resources (enforced for all callers).
		if role.ScopeType == "tenant" {
			for _, res := range found {
				if strings.HasPrefix(res.Code, platformResourcePrefix) {
					return fmt.Errorf("%w: tenant role cannot hold platform resources (%q)", ErrForbidden, res.Code)
				}
			}
		}
	}

	// Expand to include menu ancestor nodes for tree consistency.
	expandedIDs, err := s.repo.ExpandWithMenuAncestors(ctx, resourceIDs)
	if err != nil {
		return err
	}

	if err := s.repo.SetRoleResources(ctx, roleID, expandedIDs); err != nil {
		return err
	}

	s.repo.WriteAuditLog(ctx, model.RBACAuditLog{
		ActorID:     callerID,
		Action:      "role_resources:set",
		TargetType:  "role",
		TargetID:    roleID,
		BeforeState: "{}",
		AfterState:  auditJSON(map[string]interface{}{"resource_ids": expandedIDs}),
	})
	return nil
}

// ─── Users ───────────────────────────────────────────────────────────────────

func (s *Service) ListUsers(ctx context.Context, q dto.UserListQuery) ([]dto.UserItem, error) {
	// Tenant view: list users who have a role in the current tenant.
	// Platform view: list all users.
	// Access control is enforced by the calling route's middleware.
	tenantID := apctx.TenantID(ctx)

	var (
		rows []model.PlatformUser
		err  error
	)
	if tenantID != "" {
		rows, err = s.repo.ListUsersInTenant(ctx, tenantID, q.Keyword)
	} else {
		rows, err = s.repo.ListUsers(ctx, q.Keyword)
	}
	if err != nil {
		return nil, err
	}
	out := make([]dto.UserItem, 0, len(rows))
	for _, u := range rows {
		out = append(out, toUserItem(u))
	}
	return out, nil
}

func (s *Service) GetUserRoles(ctx context.Context, userID string) ([]dto.RoleItem, error) {
	// Tenant view: return only roles for the current tenant.
	// Platform view: return all roles for the user.
	// Access control is enforced by the calling route's middleware.
	tenantID := apctx.TenantID(ctx)

	var (
		rows []model.Role
		err  error
	)
	if tenantID != "" {
		rows, err = s.repo.GetUserRolesByScope(ctx, userID, "tenant", tenantID)
	} else {
		rows, err = s.repo.GetUserRoles(ctx, userID)
	}
	if err != nil {
		return nil, err
	}
	out := make([]dto.RoleItem, 0, len(rows))
	for _, r := range rows {
		out = append(out, toRoleItem(r))
	}
	return out, nil
}

func (s *Service) SetUserRoles(ctx context.Context, userID string, req dto.SetUserRolesRequest) error {
	if ctxTenantID := strings.TrimSpace(apctx.TenantID(ctx)); ctxTenantID != "" {
		req.ScopeType = "tenant"
		req.TenantID = &ctxTenantID
	}
	// De-duplicate role IDs before any validation.
	req.RoleIDs = deduplicateStrings(req.RoleIDs)

	// Validate: tenant scope requires tenant_id.
	if req.ScopeType == "tenant" && (req.TenantID == nil || strings.TrimSpace(*req.TenantID) == "") {
		return fmt.Errorf("%w: tenant_id required for tenant-scoped role assignment", ErrBadRequest)
	}

	tenantID := ""
	if req.TenantID != nil {
		tenantID = strings.TrimSpace(*req.TenantID)
	}

	// Validate: every requested role_id must match the requested scope_type and tenant_id.
	// This runs even when role_ids is empty so the caller auth checks below still fire.
	for _, rid := range req.RoleIDs {
		role, err := s.repo.GetRole(ctx, rid)
		if err != nil {
			if errors.Is(err, repo.ErrNotFound) {
				return fmt.Errorf("%w: role %q not found", ErrNotFound, rid)
			}
			return err
		}
		if role.ScopeType != req.ScopeType {
			return fmt.Errorf("%w: role %q scope_type %q does not match request scope_type %q",
				ErrBadRequest, rid, role.ScopeType, req.ScopeType)
		}
		if req.ScopeType == "tenant" {
			if role.TenantID == nil || *role.TenantID != tenantID {
				return fmt.Errorf("%w: role %q tenant_id does not match request tenant_id", ErrBadRequest, rid)
			}
		}
	}

	callerID := apctx.UserID(ctx)
	isSA, err := s.repo.IsSuperAdmin(ctx, callerID)
	if err != nil {
		return err
	}

	// finalRoleIDs is the set that will be written by SetUserRolesByScope.
	// For super-admin it equals req.RoleIDs; for non-SA it merges preserved + submitted.
	finalRoleIDs := req.RoleIDs

	if !isSA {
		// Non-super-admin cannot add or remove any platform roles.
		if req.ScopeType == "platform" {
			return fmt.Errorf("%w: non-super-admin cannot manage platform roles", ErrForbidden)
		}

		// For tenant scope: tenant_id must equal the apctx current tenant.
		ctxTenantID := apctx.TenantID(ctx)
		if tenantID != ctxTenantID {
			return fmt.Errorf("%w: tenant_id must match the current request tenant", ErrForbidden)
		}

		// Tenant membership is validated by RequireTenantContext middleware before reaching here.
		// Proceeding directly to delegation check.

		// Build delegatable subset: only active non-built-in same-scope/tenant roles the caller holds.
		callerRoles, err := s.repo.GetUserActiveRolesByScope(ctx, callerID, req.ScopeType, tenantID)
		if err != nil {
			return err
		}
		callerRoleSet := make(map[string]bool, len(callerRoles))
		for _, r := range callerRoles {
			if !r.BuiltIn {
				callerRoleSet[r.ID] = true
			}
		}

		// Validate submitted roles: each must be non-built-in and in caller's delegatable set.
		for _, rid := range req.RoleIDs {
			role, err := s.repo.GetRole(ctx, rid)
			if err != nil {
				return err
			}
			if role.BuiltIn {
				return fmt.Errorf("%w: cannot assign built-in role %q", ErrForbidden, role.Code)
			}
			if !callerRoleSet[rid] {
				return fmt.Errorf("%w: cannot assign role %q that you do not hold", ErrForbidden, role.Code)
			}
		}

		// PRESERVE LOGIC: get existing user roles in this scope.
		// Keep roles the caller cannot delegate (built-in or not in callerRoleSet).
		existingRoles, err := s.repo.GetUserRolesByScope(ctx, userID, req.ScopeType, tenantID)
		if err != nil {
			return err
		}
		preservedRoleIDs := make([]string, 0, len(existingRoles))
		for _, r := range existingRoles {
			if r.BuiltIn || !callerRoleSet[r.ID] {
				preservedRoleIDs = append(preservedRoleIDs, r.ID)
			}
		}

		// Final = preserved (untouchable) + submitted (caller controls).
		finalRoleIDs = deduplicateStrings(append(preservedRoleIDs, req.RoleIDs...))
	}

	// Scoped replacement: only replace roles in the requested scope,
	// leaving roles in other scopes untouched.
	if err := s.repo.SetUserRolesByScope(ctx, userID, req.ScopeType, tenantID, finalRoleIDs); err != nil {
		return err
	}

	s.repo.WriteAuditLog(ctx, model.RBACAuditLog{
		ActorID:     callerID,
		Action:      "user_roles:set",
		TargetType:  "user_roles",
		TargetID:    userID,
		BeforeState: "{}",
		AfterState: auditJSON(map[string]interface{}{
			"scope_type": req.ScopeType,
			"tenant_id":  tenantID,
			"role_ids":   finalRoleIDs,
		}),
	})
	return nil
}

// ─── helpers ─────────────────────────────────────────────────────────────────

func toResourceItem(r model.IAMResource) dto.ResourceItem {
	return dto.ResourceItem{
		ID:          r.ID,
		ParentID:    r.ParentID,
		Type:        r.Type,
		Name:        r.Name,
		Code:        r.Code,
		Path:        r.Path,
		Component:   r.Component,
		Icon:        r.Icon,
		Visible:     r.Visible,
		Method:      r.Method,
		APIPath:     r.APIPath,
		Sort:        r.Sort,
		Status:      r.Status,
		Description: r.Description,
		CreatedAt:   r.CreatedAt,
		UpdatedAt:   r.UpdatedAt,
	}
}

func toRoleItem(r model.Role) dto.RoleItem {
	return dto.RoleItem{
		ID:          r.ID,
		ScopeType:   r.ScopeType,
		TenantID:    r.TenantID,
		Name:        r.Name,
		Code:        r.Code,
		Description: r.Description,
		Status:      r.Status,
		BuiltIn:     r.BuiltIn,
		CreatedAt:   r.CreatedAt,
		UpdatedAt:   r.UpdatedAt,
	}
}

func toUserItem(u model.PlatformUser) dto.UserItem {
	return dto.UserItem{
		ID:          u.ID,
		Username:    u.Username,
		DisplayName: u.DisplayName,
		Role:        u.Role,
		CreatedAt:   u.CreatedAt,
		UpdatedAt:   u.UpdatedAt,
	}
}

func buildResourceTree(items []dto.ResourceItem, parentID *string) []dto.ResourceNode {
	var nodes []dto.ResourceNode
	for _, item := range items {
		match := false
		if parentID == nil && item.ParentID == nil {
			match = true
		} else if parentID != nil && item.ParentID != nil && *parentID == *item.ParentID {
			match = true
		}
		if match {
			id := item.ID
			node := dto.ResourceNode{
				ResourceItem: item,
				Children:     buildResourceTree(items, &id),
			}
			nodes = append(nodes, node)
		}
	}
	return nodes
}

// deduplicateStrings returns a new slice with duplicate entries removed,
// preserving the first occurrence order.
func deduplicateStrings(ss []string) []string {
	if len(ss) == 0 {
		return ss
	}
	seen := make(map[string]bool, len(ss))
	out := make([]string, 0, len(ss))
	for _, s := range ss {
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}

func buildMenuTree(menus []model.IAMResource, parentID *string) []dto.MenuNode {
	var nodes []dto.MenuNode
	for _, m := range menus {
		match := false
		if parentID == nil && m.ParentID == nil {
			match = true
		} else if parentID != nil && m.ParentID != nil && *parentID == *m.ParentID {
			match = true
		}
		if match {
			id := m.ID
			node := dto.MenuNode{
				ID:       m.ID,
				Code:     m.Code,
				Name:     m.Name,
				Path:     m.Path,
				Icon:     m.Icon,
				Sort:     m.Sort,
				Visible:  m.Visible,
				Children: buildMenuTree(menus, &id),
			}
			nodes = append(nodes, node)
		}
	}
	return nodes
}
