package dto

import "time"

// ─── /me ─────────────────────────────────────────────────────────────────────

// TenantRef is a compact tenant descriptor for the /me tenants list.
type TenantRef struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// Me is the response for GET /iam/me. The shape depends on the request view:
//
//   - view=platform: no tenant header; user has platform access.
//   - view=tenant:   X-Tenant-Id header present and valid.
//   - view=none:     no tenant header; user has no platform access.
type Me struct {
	View              string      `json:"view"` // "platform" | "tenant" | "none"
	UserID            string      `json:"user_id"`
	UserName          string      `json:"user_name"`
	DisplayName       string      `json:"display_name"`
	TenantID          string      `json:"tenant_id,omitempty"`
	TenantName        string      `json:"tenant_name,omitempty"`
	CanAccessPlatform bool        `json:"can_access_platform"`
	IsSuperAdmin      bool        `json:"is_super_admin"`
	Tenants           []TenantRef `json:"tenants"`
	DefaultTenantID   string      `json:"default_tenant_id,omitempty"`
	Roles             []RoleItem  `json:"roles"`
	Permissions       []string    `json:"permissions"`
	MenuTree          []MenuNode  `json:"menu_tree"`
}

type MenuNode struct {
	ID       string     `json:"id"`
	Code     string     `json:"code"`
	Name     string     `json:"name"`
	Path     string     `json:"path"`
	Icon     string     `json:"icon"`
	Sort     int        `json:"sort"`
	Visible  bool       `json:"visible"`
	Children []MenuNode `json:"children,omitempty"`
}

// ─── Resources ───────────────────────────────────────────────────────────────

type ResourceItem struct {
	ID          string    `json:"id"`
	ParentID    *string   `json:"parent_id"`
	Type        string    `json:"type"`
	Name        string    `json:"name"`
	Code        string    `json:"code"`
	Path        string    `json:"path"`
	Component   string    `json:"component"`
	Icon        string    `json:"icon"`
	Visible     bool      `json:"visible"`
	Method      string    `json:"method"`
	APIPath     string    `json:"api_path"`
	Sort        int       `json:"sort"`
	Status      string    `json:"status"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type ResourceNode struct {
	ResourceItem
	Children []ResourceNode `json:"children,omitempty"`
}

type CreateResourceRequest struct {
	ParentID    *string `json:"parent_id"`
	Type        string  `json:"type"       binding:"required,oneof=menu api button"`
	Name        string  `json:"name"       binding:"required"`
	Code        string  `json:"code"       binding:"required"`
	Path        string  `json:"path"`
	Component   string  `json:"component"`
	Icon        string  `json:"icon"`
	Visible     *bool   `json:"visible"`
	Method      string  `json:"method"`
	APIPath     string  `json:"api_path"`
	Sort        int     `json:"sort"`
	Description string  `json:"description"`
}

type UpdateResourceRequest struct {
	ParentID    *string `json:"parent_id"` // use empty string to clear parent (move to root)
	Name        *string `json:"name"`
	Path        *string `json:"path"`
	Component   *string `json:"component"`
	Icon        *string `json:"icon"`
	Visible     *bool   `json:"visible"`
	Method      *string `json:"method"`
	APIPath     *string `json:"api_path"`
	Sort        *int    `json:"sort"`
	Status      *string `json:"status"`
	Description *string `json:"description"`
}

type ResourceListQuery struct {
	Type   string `form:"type"`
	Status string `form:"status"`
}

// ─── Roles ───────────────────────────────────────────────────────────────────

type RoleItem struct {
	ID          string    `json:"id"`
	ScopeType   string    `json:"scope_type"`
	TenantID    *string   `json:"tenant_id"`
	Name        string    `json:"name"`
	Code        string    `json:"code"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
	BuiltIn     bool      `json:"built_in"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type CreateRoleRequest struct {
	ScopeType   string  `json:"scope_type"  binding:"required,oneof=platform tenant"`
	TenantID    *string `json:"tenant_id"`
	Name        string  `json:"name"        binding:"required"`
	Code        string  `json:"code"        binding:"required"`
	Description string  `json:"description"`
}

type UpdateRoleRequest struct {
	Name        *string `json:"name"`
	Description *string `json:"description"`
	Status      *string `json:"status"`
}

type RoleListQuery struct {
	ScopeType string `form:"scope_type"`
	TenantID  string `form:"tenant_id"`
	Keyword   string `form:"keyword"`
}

type SetRoleResourcesRequest struct {
	ResourceIDs []string `json:"resource_ids" binding:"required"`
}

// ─── Users ───────────────────────────────────────────────────────────────────

type UserItem struct {
	ID          string    `json:"id"`
	Username    string    `json:"username"`
	DisplayName string    `json:"display_name"`
	Role        string    `json:"role"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type UserListQuery struct {
	Keyword string `form:"keyword"`
	Status  string `form:"status"`
}

// SetUserRolesRequest replaces all roles in a single scope (platform or tenant)
// for a user. RoleIDs may be empty to explicitly clear the scope.
// ScopeType is required; for scope_type=tenant, TenantID is also required.
type SetUserRolesRequest struct {
	ScopeType string   `json:"scope_type" binding:"required,oneof=platform tenant"`
	TenantID  *string  `json:"tenant_id"` // required when scope_type=tenant
	RoleIDs   []string `json:"role_ids"`  // nil or [] both mean "clear this scope"
}
