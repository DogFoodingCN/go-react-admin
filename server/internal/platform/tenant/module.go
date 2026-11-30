package tenant

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"Go-React-Admin/server/internal/module"
	"Go-React-Admin/server/internal/platform/tenant/handler"
	"Go-React-Admin/server/internal/platform/tenant/repo"
	"Go-React-Admin/server/internal/platform/tenant/service"
	"Go-React-Admin/server/internal/shared/middleware"
	"Go-React-Admin/server/internal/shared/response"
)

type Module struct {
	h    *handler.Handler
	deps module.Deps
}

func NewModule(deps module.Deps) *Module {
	r := repo.New(deps.DB)
	svc := service.New(r)
	return &Module{h: handler.New(svc), deps: deps}
}

func (m *Module) Name() string { return "platform.tenant" }

func (m *Module) RegisterHTTP(mp module.MountPoints, _ module.Deps) {
	g := mp.Secured.Group("/platform/tenants")

	if m.deps.IAMChecker == nil {
		// fail-closed: register blocked handlers so routes are protected.
		blocked := func(c *gin.Context) {
			response.Fail(c, http.StatusForbidden, 40300, "IAM checker unavailable")
		}
		g.GET("", blocked)
		g.GET("/:id", blocked)
		g.POST("", blocked)
		g.PATCH("/:id", blocked)
		return
	}

	// Platform tenant routes: check platform-only permissions, no tenant membership required.
	rp := func(code string) gin.HandlerFunc {
		return middleware.RequirePlatformPermission(m.deps.IAMChecker, code)
	}
	g.GET("", rp("platform:tenant:read"), m.h.List)
	g.GET("/:id", rp("platform:tenant:read"), m.h.Get)
	g.POST("", rp("platform:tenant:create"), m.h.Create)
	g.PATCH("/:id", rp("platform:tenant:update"), m.h.Update)
}
