package middleware

import (
	"context"

	"github.com/gin-gonic/gin"

	apctx "Go-React-Admin/server/internal/shared/ctx"
	"Go-React-Admin/server/internal/shared/response"
)

// PermissionChecker abstracts the IAM service for permission checks.
// Using an interface keeps the middleware package free of IAM import cycles.
//
// HasPlatformPermission checks only active platform-scoped roles.
// HasTenantPermission checks only active tenant-scoped roles for the given tenant.
// Neither method unions across scopes; super-admins always pass in both.
type PermissionChecker interface {
	IsSuperAdmin(ctx context.Context, userID string) (bool, error)
	HasPlatformPermission(ctx context.Context, userID, code string) (bool, error)
	HasTenantPermission(ctx context.Context, userID, tenantID, code string) (bool, error)
	HasTenantRole(ctx context.Context, userID, tenantID string) (bool, error)
}

// RequirePlatformPermission returns a Gin middleware for platform API routes.
// It does NOT require a tenant header and does NOT check tenant membership.
// Only active platform-scoped roles are considered; super-admins always pass.
func RequirePlatformPermission(checker PermissionChecker, code string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if checker == nil {
			response.Forbidden(c, "IAM checker unavailable")
			return
		}
		ctx := c.Request.Context()
		userID := apctx.UserID(ctx)
		if userID == "" {
			response.Unauthorized(c, "not authenticated")
			return
		}

		isSA, err := checker.IsSuperAdmin(ctx, userID)
		if err != nil {
			response.Internal(c, "permission check failed")
			return
		}
		if isSA {
			c.Next()
			return
		}

		ok, err := checker.HasPlatformPermission(ctx, userID, code)
		if err != nil {
			response.Internal(c, "permission check failed")
			return
		}
		if !ok {
			response.Forbidden(c, "permission denied: "+code)
			return
		}

		c.Next()
	}
}

// RequirePermission returns a Gin middleware for tenant-scoped routes.
// It checks only active tenant-scoped roles for the tenant in context (X-Tenant-Id).
// Platform roles do NOT grant tenant permissions. Super-admins always pass.
// Use RequireTenantRole before this middleware to enforce tenant membership.
func RequirePermission(checker PermissionChecker, code string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if checker == nil {
			response.Forbidden(c, "IAM checker unavailable")
			return
		}
		ctx := c.Request.Context()
		userID := apctx.UserID(ctx)
		if userID == "" {
			response.Unauthorized(c, "not authenticated")
			return
		}

		isSA, err := checker.IsSuperAdmin(ctx, userID)
		if err != nil {
			response.Internal(c, "permission check failed")
			return
		}
		if isSA {
			c.Next()
			return
		}

		tenantID := apctx.TenantID(ctx)
		if tenantID == "" {
			response.Forbidden(c, "X-Tenant-Id required for tenant permission")
			return
		}

		ok, err := checker.HasTenantPermission(ctx, userID, tenantID, code)
		if err != nil {
			response.Internal(c, "permission check failed")
			return
		}
		if !ok {
			response.Forbidden(c, "permission denied: "+code)
			return
		}

		c.Next()
	}
}

// RequireTenantRole returns middleware that rejects non-super-admin requests
// that do not have an active role in the tenant specified by X-Tenant-Id.
// Apply this to routes that always require tenant context.
func RequireTenantRole(checker PermissionChecker) gin.HandlerFunc {
	return func(c *gin.Context) {
		if checker == nil {
			response.Forbidden(c, "IAM checker unavailable")
			return
		}
		ctx := c.Request.Context()
		userID := apctx.UserID(ctx)
		if userID == "" {
			response.Unauthorized(c, "not authenticated")
			return
		}

		isSA, err := checker.IsSuperAdmin(ctx, userID)
		if err != nil {
			response.Internal(c, "permission check failed")
			return
		}
		if isSA {
			c.Next()
			return
		}

		tenantID := apctx.TenantID(ctx)
		if tenantID == "" {
			response.Forbidden(c, "X-Tenant-Id required")
			return
		}

		ok, err := checker.HasTenantRole(ctx, userID, tenantID)
		if err != nil {
			response.Internal(c, "tenant role check failed")
			return
		}
		if !ok {
			response.Forbidden(c, "no access to tenant "+tenantID)
			return
		}

		c.Next()
	}
}
