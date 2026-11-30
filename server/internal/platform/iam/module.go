package iam

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"Go-React-Admin/server/internal/module"
	"Go-React-Admin/server/internal/platform/iam/handler"
	"Go-React-Admin/server/internal/platform/iam/repo"
	"Go-React-Admin/server/internal/platform/iam/service"
	"Go-React-Admin/server/internal/shared/middleware"
	"Go-React-Admin/server/internal/shared/response"
)

type Module struct {
	h   *handler.Handler
	svc *service.Service
}

func NewModule(deps module.Deps) *Module {
	r := repo.New(deps.DBHolder)
	svc := service.New(r)
	return &Module{h: handler.New(svc), svc: svc}
}

func (m *Module) Name() string { return "platform.iam" }

func (m *Module) RegisterHTTP(mp module.MountPoints, _ module.Deps) {
	// ── /me (shared across both views) ───────────────────────────────────────
	platform := mp.Secured.Group("/platform/iam")
	platform.GET("/me", m.h.Me)

	blocked := func(c *gin.Context) {
		response.Fail(c, http.StatusForbidden, 40300, "IAM service unavailable")
	}

	if m.svc == nil {
		// fail-closed: svc should never be nil, but guard defensively.
		for _, g := range []*gin.RouterGroup{platform} {
			g.GET("/resources", blocked)
			g.GET("/resources/tree", blocked)
			g.POST("/resources", blocked)
			g.PATCH("/resources/:id", blocked)
			g.DELETE("/resources/:id", blocked)
			g.GET("/roles", blocked)
			g.POST("/roles", blocked)
			g.PATCH("/roles/:id", blocked)
			g.DELETE("/roles/:id", blocked)
			g.GET("/roles/:id/resources", blocked)
			g.PUT("/roles/:id/resources", blocked)
			g.GET("/users", blocked)
			g.GET("/users/:id/roles", blocked)
			g.PUT("/users/:id/roles", blocked)
		}
		tenantG := mp.Secured.Group("/tenant/iam")
		tenantG.GET("/users", blocked)
		tenantG.GET("/users/:id/roles", blocked)
		tenantG.PUT("/users/:id/roles", blocked)
		tenantG.GET("/roles", blocked)
		tenantG.GET("/roles/:id", blocked)
		tenantG.POST("/roles", blocked)
		tenantG.PATCH("/roles/:id", blocked)
		tenantG.DELETE("/roles/:id", blocked)
		tenantG.GET("/roles/:id/resources", blocked)
		tenantG.PUT("/roles/:id/resources", blocked)
		return
	}

	// ── Platform IAM (/api/v1/platform/iam) ──────────────────────────────────
	// Platform routes use platform-only permission checks (no tenant membership required).
	rp := func(code string) gin.HandlerFunc {
		return middleware.RequirePlatformPermission(m.svc, code)
	}

	// Resources (platform super-admin only)
	platform.GET("/resources", rp("platform:iam:resource:read"), m.h.ListResources)
	platform.GET("/resources/tree", rp("platform:iam:resource:read"), m.h.GetResourceTree)
	platform.POST("/resources", rp("platform:iam:resource:create"), m.h.CreateResource)
	platform.PATCH("/resources/:id", rp("platform:iam:resource:update"), m.h.UpdateResource)
	platform.DELETE("/resources/:id", rp("platform:iam:resource:delete"), m.h.DeleteResource)

	// Roles (platform view: returns platform roles only)
	platform.GET("/roles", rp("platform:iam:role:read"), m.h.ListRoles)
	platform.POST("/roles", rp("platform:iam:role:create"), m.h.CreateRole)
	platform.PATCH("/roles/:id", rp("platform:iam:role:update"), m.h.UpdateRole)
	platform.DELETE("/roles/:id", rp("platform:iam:role:delete"), m.h.DeleteRole)
	platform.GET("/roles/:id/resources", rp("platform:iam:role:resource:read"), m.h.GetRoleResources)
	platform.PUT("/roles/:id/resources", rp("platform:iam:role:resource:assign"), m.h.SetRoleResources)

	// Users (platform view: returns all users)
	platform.GET("/users", rp("platform:iam:user:read"), m.h.ListUsers)
	platform.GET("/users/:id/roles", rp("platform:iam:user:role:read"), m.h.GetUserRoles)
	platform.PUT("/users/:id/roles", rp("platform:iam:user:role:assign"), m.h.SetUserRoles)

	// ── Tenant IAM (/api/v1/tenant/iam) ──────────────────────────────────────
	// All tenant IAM routes require: RequireTenantContext + tenant:iam:* permission.
	// RequireTenantContext enforces tenant validity (40310/40311/40312).
	// Only current-tenant roles can be managed; no cross-tenant, no platform:* resources.
	rtc := middleware.RequireTenantContext(m.svc)
	rt := func(code string) gin.HandlerFunc {
		return middleware.RequirePermission(m.svc, code)
	}

	tenantG := mp.Secured.Group("/tenant/iam")

	// Users (tenant view: returns users in current tenant)
	tenantG.GET("/users", rtc, rt("tenant:iam:user:read"), m.h.ListUsers)
	tenantG.GET("/users/:id/roles", rtc, rt("tenant:iam:user:role:read"), m.h.GetUserRoles)
	tenantG.PUT("/users/:id/roles", rtc, rt("tenant:iam:user:role:assign"), m.h.SetUserRoles)

	// Roles (tenant view: returns tenant roles for current tenant)
	tenantG.GET("/roles", rtc, rt("tenant:iam:role:read"), m.h.ListRoles)
	tenantG.GET("/roles/:id", rtc, rt("tenant:iam:role:read"), m.h.GetRoleByID)
	tenantG.POST("/roles", rtc, rt("tenant:iam:role:create"), m.h.CreateRole)
	tenantG.PATCH("/roles/:id", rtc, rt("tenant:iam:role:update"), m.h.UpdateRole)
	tenantG.DELETE("/roles/:id", rtc, rt("tenant:iam:role:delete"), m.h.DeleteRole)
	tenantG.GET("/roles/:id/resources", rtc, rt("tenant:iam:role:resource:read"), m.h.GetRoleResources)
	tenantG.PUT("/roles/:id/resources", rtc, rt("tenant:iam:role:resource:assign"), m.h.SetRoleResources)
}

// Svc exposes the IAM service so other modules can use permission middleware.
func (m *Module) Svc() *service.Service { return m.svc }
