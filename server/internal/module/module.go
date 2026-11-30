package module

import (
	"context"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"Go-React-Admin/server/internal/config"
	"Go-React-Admin/server/internal/shared/authjwt"
	"Go-React-Admin/server/internal/shared/db"
)

// PermissionChecker abstracts IAM permission enforcement. Implemented by
// the platform/iam service. Other modules receive it via Deps.
//
// HasPlatformPermission checks only active platform-scoped roles (no tenant union).
// HasTenantPermission checks only active tenant-scoped roles for the given tenant.
// Super-admins pass both checks unconditionally.
type PermissionChecker interface {
	IsSuperAdmin(ctx context.Context, userID string) (bool, error)
	HasPlatformPermission(ctx context.Context, userID, code string) (bool, error)
	HasTenantPermission(ctx context.Context, userID, tenantID, code string) (bool, error)
	HasTenantRole(ctx context.Context, userID, tenantID string) (bool, error)
}

// Deps is the shared runtime dependency bag for HTTP modules.
type Deps struct {
	Config     *config.Config
	DB         *gorm.DB // snapshot at boot; prefer DBHolder.Get() for live handle
	DBHolder   *db.Holder
	JWT        *authjwt.Manager
	IAMChecker PermissionChecker // may be nil before IAM module is registered
}

// MountPoints separates public and authenticated route groups under /api/v1.
type MountPoints struct {
	Public  *gin.RouterGroup
	Secured *gin.RouterGroup
}

// Module is a self-contained platform or app feature pack.
type Module interface {
	Name() string
	RegisterHTTP(mp MountPoints, deps Deps)
}
