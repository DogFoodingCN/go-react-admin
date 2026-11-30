package model

import "time"

// Role is a named permission set with platform or tenant scope.
type Role struct {
	ID          string    `gorm:"primaryKey;size:36"`
	ScopeType   string    `gorm:"size:16;not null"` // "platform" | "tenant"
	TenantID    *string   `gorm:"size:36"`          // non-null for tenant-scoped roles
	Name        string    `gorm:"size:128;not null"`
	Code        string    `gorm:"size:64;not null"`
	Description string    `gorm:"type:text;not null;default:''"`
	Status      string    `gorm:"size:16;not null;default:active"` // "active" | "disabled"
	BuiltIn     bool      `gorm:"not null;default:false"`
	CreatedAt   time.Time `gorm:""`
	UpdatedAt   time.Time `gorm:""`
}

func (Role) TableName() string { return "roles" }

// IAMResource is a node in the resource tree (menu | api | button).
type IAMResource struct {
	ID          string    `gorm:"primaryKey;size:36"`
	ParentID    *string   `gorm:"size:36"`          // nil = root
	Type        string    `gorm:"size:16;not null"` // "menu" | "api" | "button"
	Name        string    `gorm:"size:128;not null"`
	Code        string    `gorm:"size:128;not null;uniqueIndex"`
	Path        string    `gorm:"size:255;not null;default:''"`
	Component   string    `gorm:"size:255;not null;default:''"`
	Icon        string    `gorm:"size:128;not null;default:''"`
	Visible     bool      `gorm:"not null;default:true"`
	Method      string    `gorm:"size:16;not null;default:''"` // HTTP method for api type
	APIPath     string    `gorm:"column:api_path;size:255;not null;default:''"`
	Sort        int       `gorm:"not null;default:0"`
	Status      string    `gorm:"size:16;not null;default:active"` // "active" | "disabled"
	Description string    `gorm:"type:text;not null;default:''"`
	CreatedAt   time.Time `gorm:""`
	UpdatedAt   time.Time `gorm:""`
}

func (IAMResource) TableName() string { return "iam_resources" }

// RoleResource is the join table between roles and resources.
type RoleResource struct {
	RoleID     string `gorm:"primaryKey;size:36"`
	ResourceID string `gorm:"primaryKey;size:36"`
}

func (RoleResource) TableName() string { return "role_resources" }

// UserRole is the join table between users and roles.
type UserRole struct {
	UserID string `gorm:"primaryKey;size:36"`
	RoleID string `gorm:"primaryKey;size:36"`
}

func (UserRole) TableName() string { return "user_roles" }

// PlatformUser mirrors the users table for IAM queries.
type PlatformUser struct {
	ID          string    `gorm:"primaryKey;size:36"`
	Username    string    `gorm:"size:64;uniqueIndex;not null"`
	DisplayName string    `gorm:"size:128"`
	Role        string    `gorm:"size:32;not null;default:super_admin"`
	CreatedAt   time.Time `gorm:""`
	UpdatedAt   time.Time `gorm:""`
}

func (PlatformUser) TableName() string { return "platform_users" }

// RBACAuditLog records IAM write operations for security auditing.
type RBACAuditLog struct {
	ID          string    `gorm:"primaryKey;size:36"`
	ActorID     string    `gorm:"size:36;not null"`
	Action      string    `gorm:"size:64;not null"` // e.g. "role:create", "user_roles:set"
	TargetType  string    `gorm:"size:32;not null"` // e.g. "role", "resource", "user_roles"
	TargetID    string    `gorm:"size:36;not null"`
	BeforeState string    `gorm:"type:text;not null;default:'{}'"`
	AfterState  string    `gorm:"type:text;not null;default:'{}'"`
	CreatedAt   time.Time `gorm:""`
}

func (RBACAuditLog) TableName() string { return "rbac_audit_logs" }
