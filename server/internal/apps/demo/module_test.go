package demo_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"Go-React-Admin/server/internal/apps/demo"
	"Go-React-Admin/server/internal/module"
	"Go-React-Admin/server/internal/shared/authjwt"
)

func init() {
	gin.SetMode(gin.TestMode)
}

// TestDemoModule_NilChecker_FailClosed verifies that when IAMChecker is nil
// all demo routes return 403 (fail-closed), never 200 or 500.
func TestDemoModule_NilChecker_FailClosed(t *testing.T) {
	deps := module.Deps{
		IAMChecker: nil, // explicitly nil
		JWT:        authjwt.NewManager("secret", 1),
	}

	r := gin.New()
	mp := module.MountPoints{
		Public:  r.Group(""),
		Secured: r.Group(""),
	}

	mod := demo.NewModule(deps)
	mod.RegisterHTTP(mp, deps)

	endpoints := []struct {
		method string
		path   string
	}{
		{"GET", "/apps/demo/items"},
		{"POST", "/apps/demo/items"},
		{"PATCH", "/apps/demo/items/123"},
		{"DELETE", "/apps/demo/items/123"},
	}

	for _, ep := range endpoints {
		req, _ := http.NewRequest(ep.method, ep.path, nil)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != http.StatusForbidden {
			t.Errorf("%s %s: expected 403 for nil checker, got %d", ep.method, ep.path, w.Code)
		}
	}
}
