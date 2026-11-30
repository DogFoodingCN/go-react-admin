package middleware

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"

	apctx "Go-React-Admin/server/internal/shared/ctx"
	"Go-React-Admin/server/internal/shared/response"
)

// PermissionChecker abstracts the IAM service for permission checks.
// Using an interface keeps the middleware package free of IAM import cycles.
//
// HasPlatformPermission checks only active platform-scoped roles.
// HasTenantPermission checks only active tenant-scoped roles for the given tenant.
// HasTenantRole checks the user has an active role in the tenant (requires tenant active).
// HasActiveTenant checks whether the tenant exists and has status=active.
// Neither method unions across scopes; super-admins always pass in both.
type PermissionChecker interface {
	IsSuperAdmin(ctx context.Context, userID string) (bool, error)
	HasPlatformPermission(ctx context.Context, userID, code string) (bool, error)
	HasTenantPermission(ctx context.Context, userID, tenantID, code string) (bool, error)
	HasTenantRole(ctx context.Context, userID, tenantID string) (bool, error)
	HasActiveTenant(ctx context.Context, tenantID string) (bool, error)
}

// RequireTenantContext enforces that a valid, active tenant has been specified
// via the X-Tenant-Id request header and that the caller has access to it.
//
// Error codes:
//
//	40310 – X-Tenant-Id header is missing or empty.
//	40311 – the tenant does not exist or is not active (status != "active").
//	40312 – the caller (non-super-admin) has no active role in the tenant.
//
// Super-admins must still pass the 40310/40311 checks; they bypass 40312 only.
func RequireTenantContext(checker PermissionChecker) gin.HandlerFunc {
	return func(c *gin.Context) {
		if checker == nil {
			response.Fail(c, http.StatusForbidden, 40300, "IAM checker unavailable")
			return
		}
		ctx := c.Request.Context()
		userID := apctx.UserID(ctx)
		if userID == "" {
			response.Unauthorized(c, "not authenticated")
			return
		}

		tenantID := apctx.TenantID(ctx)
		if tenantID == "" {
			response.Fail(c, http.StatusForbidden, 40310, "X-Tenant-Id header required")
			return
		}

		active, err := checker.HasActiveTenant(ctx, tenantID)
		if err != nil {
			response.Internal(c, "tenant check failed")
			return
		}
		if !active {
			response.Fail(c, http.StatusForbidden, 40311, "tenant not found or disabled")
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

		hasRole, err := checker.HasTenantRole(ctx, userID, tenantID)
		if err != nil {
			response.Internal(c, "tenant role check failed")
			return
		}
		if !hasRole {
			response.Fail(c, http.StatusForbidden, 40312, "no active role in tenant "+tenantID)
			return
		}

		c.Next()
	}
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
// Use RequireTenantContext before this middleware to enforce tenant membership.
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
//
// Deprecated: prefer RequireTenantContext which also validates tenant existence
// and returns structured error codes (40310/40311/40312).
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
