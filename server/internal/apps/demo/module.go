package demo

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"Go-React-Admin/server/internal/apps/demo/handler"
	"Go-React-Admin/server/internal/apps/demo/repo"
	"Go-React-Admin/server/internal/apps/demo/service"
	"Go-React-Admin/server/internal/module"
	"Go-React-Admin/server/internal/shared/middleware"
	"Go-React-Admin/server/internal/shared/response"
)

type Module struct {
	h    *handler.Handler
	deps module.Deps
}

func NewModule(deps module.Deps) *Module {
	r := repo.New(deps.DB)
	return &Module{h: handler.New(service.New(r)), deps: deps}
}

func (m *Module) Name() string { return "apps.demo" }

func (m *Module) RegisterHTTP(mp module.MountPoints, _ module.Deps) {
	g := mp.Secured.Group("/apps/demo")

	if m.deps.IAMChecker == nil {
		// IAM checker not available: fail-closed on all routes.
		// Routes must be explicitly registered (a bare g.Use would leave them 404).
		blocked := func(c *gin.Context) {
			response.Fail(c, http.StatusForbidden, 40300, "IAM checker unavailable")
		}
		g.GET("/items", blocked)
		g.POST("/items", blocked)
		g.PATCH("/items/:id", blocked)
		g.DELETE("/items/:id", blocked)
		return
	}

	rp := func(code string) gin.HandlerFunc {
		return middleware.RequirePermission(m.deps.IAMChecker, code)
	}
	// All demo routes require the caller to have an active role in the target
	// tenant (X-Tenant-Id) in addition to the specific resource permission.
	rt := middleware.RequireTenantRole(m.deps.IAMChecker)

	g.GET("/items", rt, rp("demo:item:read"), m.h.List)
	g.POST("/items", rt, rp("demo:item:create"), m.h.Create)
	g.PATCH("/items/:id", rt, rp("demo:item:update"), m.h.Update)
	g.DELETE("/items/:id", rt, rp("demo:item:delete"), m.h.Delete)
}
