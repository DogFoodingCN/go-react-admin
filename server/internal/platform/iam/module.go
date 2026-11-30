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
	g := mp.Secured.Group("/platform/iam")

	// /me – available to any authenticated user (no permission required)
	g.GET("/me", m.h.Me)

	if m.svc == nil {
		// fail-closed: svc should never be nil, but guard defensively.
		blocked := func(c *gin.Context) {
			response.Fail(c, http.StatusForbidden, 40300, "IAM service unavailable")
		}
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
		return
	}

	// Platform IAM routes use platform-only permission checks.
	// No tenant membership required; super-admins always pass.
	rp := func(code string) gin.HandlerFunc {
		return middleware.RequirePlatformPermission(m.svc, code)
	}

	// Resources
	g.GET("/resources", rp("platform:iam:resource:read"), m.h.ListResources)
	g.GET("/resources/tree", rp("platform:iam:resource:read"), m.h.GetResourceTree)
	g.POST("/resources", rp("platform:iam:resource:create"), m.h.CreateResource)
	g.PATCH("/resources/:id", rp("platform:iam:resource:update"), m.h.UpdateResource)
	g.DELETE("/resources/:id", rp("platform:iam:resource:delete"), m.h.DeleteResource)

	// Roles
	g.GET("/roles", rp("platform:iam:role:read"), m.h.ListRoles)
	g.POST("/roles", rp("platform:iam:role:create"), m.h.CreateRole)
	g.PATCH("/roles/:id", rp("platform:iam:role:update"), m.h.UpdateRole)
	g.DELETE("/roles/:id", rp("platform:iam:role:delete"), m.h.DeleteRole)
	g.GET("/roles/:id/resources", rp("platform:iam:role:resource:read"), m.h.GetRoleResources)
	g.PUT("/roles/:id/resources", rp("platform:iam:role:resource:assign"), m.h.SetRoleResources)

	// Users
	g.GET("/users", rp("platform:iam:user:read"), m.h.ListUsers)
	g.GET("/users/:id/roles", rp("platform:iam:user:role:read"), m.h.GetUserRoles)
	g.PUT("/users/:id/roles", rp("platform:iam:user:role:assign"), m.h.SetUserRoles)
}

// Svc exposes the IAM service so other modules can use permission middleware.
func (m *Module) Svc() *service.Service { return m.svc }
