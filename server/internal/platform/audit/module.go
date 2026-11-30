package audit

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"Go-React-Admin/server/internal/module"
	"Go-React-Admin/server/internal/platform/audit/handler"
	"Go-React-Admin/server/internal/platform/audit/repo"
	"Go-React-Admin/server/internal/platform/audit/service"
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

func (m *Module) Name() string { return "platform.audit" }

func (m *Module) RegisterHTTP(mp module.MountPoints, _ module.Deps) {
	g := mp.Secured.Group("/platform/audit")

	if m.deps.IAMChecker == nil {
		// fail-closed: register blocked handlers so routes are protected.
		blocked := func(c *gin.Context) {
			response.Fail(c, http.StatusForbidden, 40300, "IAM checker unavailable")
		}
		g.GET("", blocked)
		return
	}

	// Platform audit routes: check platform-only permissions, no tenant membership required.
	rp := func(code string) gin.HandlerFunc {
		return middleware.RequirePlatformPermission(m.deps.IAMChecker, code)
	}
	g.GET("", rp("platform:audit:read"), m.h.List)
}
