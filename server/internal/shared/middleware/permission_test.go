package middleware_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	apctx "Go-React-Admin/server/internal/shared/ctx"
	"Go-React-Admin/server/internal/shared/middleware"
)

func init() {
	gin.SetMode(gin.TestMode)
}

// ─── mock checker ─────────────────────────────────────────────────────────────

// mockChecker implements middleware.PermissionChecker with per-call control.
type mockChecker struct {
	superAdmin      bool
	hasPlatformPerm bool
	hasTenantPerm   bool
	hasTenant       bool
	hasActiveTenant bool
}

func (m *mockChecker) IsSuperAdmin(_ context.Context, _ string) (bool, error) {
	return m.superAdmin, nil
}
func (m *mockChecker) HasPlatformPermission(_ context.Context, _, _ string) (bool, error) {
	return m.hasPlatformPerm, nil
}
func (m *mockChecker) HasTenantPermission(_ context.Context, _, _, _ string) (bool, error) {
	return m.hasTenantPerm, nil
}
func (m *mockChecker) HasTenantRole(_ context.Context, _, _ string) (bool, error) {
	return m.hasTenant, nil
}
func (m *mockChecker) HasActiveTenant(_ context.Context, _ string) (bool, error) {
	return m.hasActiveTenant, nil
}

// ─── helpers ──────────────────────────────────────────────────────────────────

// buildPlatformRouter builds a router using RequirePlatformPermission.
func buildPlatformRouter(checker middleware.PermissionChecker, code string) *gin.Engine {
	r := gin.New()
	r.GET("/test", middleware.RequirePlatformPermission(checker, code), func(c *gin.Context) {
		c.Status(http.StatusOK)
	})
	return r
}

// buildTenantPermRouter builds a router using RequirePermission (tenant-scoped).
func buildTenantPermRouter(checker middleware.PermissionChecker, code string) *gin.Engine {
	r := gin.New()
	r.GET("/test", middleware.RequirePermission(checker, code), func(c *gin.Context) {
		c.Status(http.StatusOK)
	})
	return r
}

func doGet(r *gin.Engine, userID, tenantID string) *httptest.ResponseRecorder {
	req, _ := http.NewRequest(http.MethodGet, "/test", nil)
	ctx := apctx.WithUser(req.Context(), userID, "testuser")
	if tenantID != "" {
		ctx = apctx.WithTenant(ctx, tenantID)
	}
	req = req.WithContext(ctx)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

// ─── RequirePlatformPermission tests ──────────────────────────────────────────

func TestRequirePlatformPermission_NoUserID_401(t *testing.T) {
	r := gin.New()
	r.GET("/test", middleware.RequirePlatformPermission(&mockChecker{}, "some:perm"), func(c *gin.Context) {
		c.Status(http.StatusOK)
	})
	req, _ := http.NewRequest(http.MethodGet, "/test", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", w.Code)
	}
}

func TestRequirePlatformPermission_SuperAdmin_Pass(t *testing.T) {
	checker := &mockChecker{superAdmin: true}
	r := buildPlatformRouter(checker, "platform:iam:role:read")
	w := doGet(r, "user-sa", "")
	if w.Code != http.StatusOK {
		t.Fatalf("super admin should pass without tenant; got %d", w.Code)
	}
}

func TestRequirePlatformPermission_NoPlatformPerm_403(t *testing.T) {
	checker := &mockChecker{hasPlatformPerm: false}
	r := buildPlatformRouter(checker, "platform:iam:role:create")
	w := doGet(r, "user-1", "")
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d", w.Code)
	}
}

func TestRequirePlatformPermission_HasPlatformPerm_200(t *testing.T) {
	checker := &mockChecker{hasPlatformPerm: true}
	r := buildPlatformRouter(checker, "platform:tenant:read")
	w := doGet(r, "user-1", "")
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
}

// ─── Spec requirement: platform role, no tenant → can access platform API ─────

// TestPlatformRole_NoTenant_CanAccessPlatformAPI verifies that a user with a
// platform role but NO X-Tenant-Id header can call a platform API (200).
func TestPlatformRole_NoTenant_CanAccessPlatformAPI(t *testing.T) {
	checker := &mockChecker{superAdmin: false, hasPlatformPerm: true, hasTenant: false}
	r := buildPlatformRouter(checker, "platform:iam:user:read")
	// No tenant header passed.
	w := doGet(r, "platform-user", "")
	if w.Code != http.StatusOK {
		t.Fatalf("platform role without tenant should access platform API; got %d", w.Code)
	}
}

// ─── Spec requirement: platform role cannot access tenant permission ───────────

// TestPlatformRole_CannotAccessTenantPermission verifies that a user with a
// platform role but WITHOUT a tenant role cannot access a tenant-scoped route
// (RequireTenantRole returns 403 before RequirePermission even runs).
func TestPlatformRole_CannotAccessTenantPermission(t *testing.T) {
	// hasPlatformPerm=true but hasTenant=false (no tenant membership).
	checker := &mockChecker{hasPlatformPerm: true, hasTenantPerm: false, hasTenant: false}
	r := gin.New()
	r.GET("/test",
		middleware.RequireTenantRole(checker),
		middleware.RequirePermission(checker, "demo:item:read"),
		func(c *gin.Context) { c.Status(http.StatusOK) },
	)
	w := doGet(r, "platform-user", "tenant-demo")
	if w.Code != http.StatusForbidden {
		t.Fatalf("platform role without tenant membership must not access tenant route; got %d", w.Code)
	}
}

// TestPlatformRole_CannotAccessTenantPermission_NoTenantPerm verifies that even
// if tenant membership passes, holding only a platform role (no tenant permission)
// results in 403 from RequirePermission (which checks HasTenantPermission only).
func TestPlatformRole_NoTenantPerm_403(t *testing.T) {
	// hasTenant=true (membership passes), hasTenantPerm=false (no tenant permission).
	checker := &mockChecker{hasTenant: true, hasTenantPerm: false}
	r := gin.New()
	r.GET("/test",
		middleware.RequireTenantRole(checker),
		middleware.RequirePermission(checker, "demo:item:read"),
		func(c *gin.Context) { c.Status(http.StatusOK) },
	)
	w := doGet(r, "user-1", "tenant-demo")
	if w.Code != http.StatusForbidden {
		t.Fatalf("platform role without tenant permission must not access tenant route; got %d", w.Code)
	}
}

// ─── Spec requirement: tenant role cannot access platform permission ──────────

// TestTenantRole_CannotAccessPlatformPermission verifies that a user with a
// tenant role but no platform role cannot access a platform API (403).
func TestTenantRole_CannotAccessPlatformPermission(t *testing.T) {
	// hasPlatformPerm=false (no platform role), hasTenantPerm=true, hasTenant=true.
	checker := &mockChecker{hasPlatformPerm: false, hasTenantPerm: true, hasTenant: true}
	r := buildPlatformRouter(checker, "platform:iam:role:read")
	w := doGet(r, "tenant-user", "tenant-demo")
	if w.Code != http.StatusForbidden {
		t.Fatalf("tenant role must not access platform API; got %d", w.Code)
	}
}

// ─── Spec requirement: cross-tenant denial ────────────────────────────────────

// TestCrossTenant_Denied verifies that RequireTenantRole denies a user who has
// a role in tenant-A when they attempt to access a route in tenant-B.
// hasTenant=false simulates: user has role in tenant-A, but current ctx is tenant-B.
func TestCrossTenant_Denied(t *testing.T) {
	checker := &mockChecker{hasTenant: false}
	r := gin.New()
	r.GET("/test", middleware.RequireTenantRole(checker), func(c *gin.Context) {
		c.Status(http.StatusOK)
	})
	w := doGet(r, "user-1", "tenant-B")
	if w.Code != http.StatusForbidden {
		t.Fatalf("cross-tenant access must be denied; got %d", w.Code)
	}
}

// TestCrossTenant_SuperAdmin_Passes verifies super-admins can cross tenant boundaries.
func TestCrossTenant_SuperAdmin_Passes(t *testing.T) {
	checker := &mockChecker{superAdmin: true, hasTenant: false}
	r := gin.New()
	r.GET("/test", middleware.RequireTenantRole(checker), func(c *gin.Context) {
		c.Status(http.StatusOK)
	})
	w := doGet(r, "super-user", "tenant-B")
	if w.Code != http.StatusOK {
		t.Fatalf("super admin should pass cross-tenant check; got %d", w.Code)
	}
}

// ─── RequireTenantRole tests ───────────────────────────────────────────────────

func buildTenantRouter(checker middleware.PermissionChecker) *gin.Engine {
	r := gin.New()
	r.GET("/test", middleware.RequireTenantRole(checker), func(c *gin.Context) {
		c.Status(http.StatusOK)
	})
	return r
}

func TestRequireTenantRole_NoTenant_403(t *testing.T) {
	checker := &mockChecker{superAdmin: false}
	r := buildTenantRouter(checker)
	w := doGet(r, "user-1", "")
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403 when no tenant, got %d", w.Code)
	}
}

func TestRequireTenantRole_NoRoleInTenant_403(t *testing.T) {
	checker := &mockChecker{superAdmin: false, hasTenant: false}
	r := buildTenantRouter(checker)
	w := doGet(r, "user-1", "tenant-x")
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403 when no tenant role, got %d", w.Code)
	}
}

func TestRequireTenantRole_SuperAdmin_Pass(t *testing.T) {
	checker := &mockChecker{superAdmin: true}
	r := buildTenantRouter(checker)
	w := doGet(r, "user-sa", "tenant-x")
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 for super admin, got %d", w.Code)
	}
}

func TestRequireTenantRole_HasTenantRole_200(t *testing.T) {
	checker := &mockChecker{superAdmin: false, hasTenant: true}
	r := buildTenantRouter(checker)
	w := doGet(r, "user-1", "tenant-x")
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 for user with tenant role, got %d", w.Code)
	}
}

// ─── RequirePermission (tenant-scoped) tests ───────────────────────────────────

func TestRequirePermission_NoUserID_401(t *testing.T) {
	r := gin.New()
	r.GET("/test", middleware.RequirePermission(&mockChecker{}, "some:perm"), func(c *gin.Context) {
		c.Status(http.StatusOK)
	})
	req, _ := http.NewRequest(http.MethodGet, "/test", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", w.Code)
	}
}

func TestRequirePermission_SuperAdmin_Pass(t *testing.T) {
	checker := &mockChecker{superAdmin: true}
	r := buildTenantPermRouter(checker, "demo:item:read")
	w := doGet(r, "user-sa", "tenant-x")
	if w.Code != http.StatusOK {
		t.Fatalf("super admin should pass; got %d", w.Code)
	}
}

func TestRequirePermission_NoTenantID_403(t *testing.T) {
	checker := &mockChecker{hasTenantPerm: true}
	r := buildTenantPermRouter(checker, "demo:item:read")
	// No tenant header → RequirePermission must 403 (not 401).
	w := doGet(r, "user-1", "")
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403 when no tenant header for tenant permission, got %d", w.Code)
	}
}

func TestRequirePermission_HasTenantPerm_200(t *testing.T) {
	checker := &mockChecker{hasTenantPerm: true}
	r := buildTenantPermRouter(checker, "demo:item:read")
	w := doGet(r, "user-1", "tenant-x")
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 when user has tenant permission, got %d", w.Code)
	}
}

func TestRequirePermission_NoTenantPerm_403(t *testing.T) {
	checker := &mockChecker{hasTenantPerm: false}
	r := buildTenantPermRouter(checker, "demo:item:read")
	w := doGet(r, "user-1", "tenant-x")
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403 when user lacks tenant permission, got %d", w.Code)
	}
}

// ─── nil checker fail-closed ──────────────────────────────────────────────────

func TestRequirePlatformPermission_NilChecker_403(t *testing.T) {
	r := gin.New()
	r.GET("/test", middleware.RequirePlatformPermission(nil, "platform:iam:role:read"), func(c *gin.Context) {
		c.Status(http.StatusOK)
	})
	req, _ := http.NewRequest(http.MethodGet, "/test", nil)
	ctx := apctx.WithUser(req.Context(), "user-1", "user1")
	req = req.WithContext(ctx)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusForbidden {
		t.Fatalf("nil checker should fail-closed with 403; got %d", w.Code)
	}
}

func TestRequirePermission_NilChecker_403(t *testing.T) {
	r := gin.New()
	r.GET("/test", middleware.RequirePermission(nil, "demo:item:read"), func(c *gin.Context) {
		c.Status(http.StatusOK)
	})
	req, _ := http.NewRequest(http.MethodGet, "/test", nil)
	ctx := apctx.WithUser(req.Context(), "user-1", "user1")
	req = req.WithContext(ctx)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusForbidden {
		t.Fatalf("nil checker should fail-closed with 403; got %d", w.Code)
	}
}

func TestRequireTenantRole_NilChecker_403(t *testing.T) {
	r := gin.New()
	r.GET("/test", middleware.RequireTenantRole(nil), func(c *gin.Context) {
		c.Status(http.StatusOK)
	})
	req, _ := http.NewRequest(http.MethodGet, "/test", nil)
	ctx := apctx.WithUser(req.Context(), "user-1", "user1")
	req = req.WithContext(ctx)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusForbidden {
		t.Fatalf("nil checker should fail-closed with 403; got %d", w.Code)
	}
}

// ─── RequireTenantContext tests ───────────────────────────────────────────────

func buildTenantContextRouter(checker middleware.PermissionChecker) *gin.Engine {
	r := gin.New()
	r.GET("/test", middleware.RequireTenantContext(checker), func(c *gin.Context) {
		c.Status(http.StatusOK)
	})
	return r
}

// TestRequireTenantContext_NoHeader_40310 verifies missing X-Tenant-Id → code 40310.
func TestRequireTenantContext_NoHeader_40310(t *testing.T) {
	checker := &mockChecker{superAdmin: false, hasActiveTenant: true, hasTenant: true}
	r := buildTenantContextRouter(checker)
	w := doGet(r, "user-1", "") // empty tenantID = no header
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d", w.Code)
	}
	if !containsCode(w.Body.String(), "40310") {
		t.Fatalf("expected code 40310; body=%s", w.Body.String())
	}
}

// TestRequireTenantContext_DisabledTenant_40311 verifies inactive tenant → code 40311.
func TestRequireTenantContext_DisabledTenant_40311(t *testing.T) {
	checker := &mockChecker{superAdmin: false, hasActiveTenant: false, hasTenant: true}
	r := buildTenantContextRouter(checker)
	w := doGet(r, "user-1", "tenant-disabled")
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d", w.Code)
	}
	if !containsCode(w.Body.String(), "40311") {
		t.Fatalf("expected code 40311; body=%s", w.Body.String())
	}
}

// TestRequireTenantContext_NoRole_40312 verifies non-SA with no tenant role → code 40312.
func TestRequireTenantContext_NoRole_40312(t *testing.T) {
	checker := &mockChecker{superAdmin: false, hasActiveTenant: true, hasTenant: false}
	r := buildTenantContextRouter(checker)
	w := doGet(r, "user-1", "tenant-active")
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d", w.Code)
	}
	if !containsCode(w.Body.String(), "40312") {
		t.Fatalf("expected code 40312; body=%s", w.Body.String())
	}
}

// TestRequireTenantContext_SuperAdmin_SkipsRoleCheck verifies SA bypasses 40312
// but must still pass 40310/40311.
func TestRequireTenantContext_SuperAdmin_SkipsRoleCheck(t *testing.T) {
	checker := &mockChecker{superAdmin: true, hasActiveTenant: true, hasTenant: false}
	r := buildTenantContextRouter(checker)
	w := doGet(r, "user-sa", "tenant-active")
	if w.Code != http.StatusOK {
		t.Fatalf("super admin should pass RequireTenantContext; got %d body=%s", w.Code, w.Body.String())
	}
}

// TestRequireTenantContext_SuperAdmin_DisabledTenant_40311 verifies SA still fails on 40311.
func TestRequireTenantContext_SuperAdmin_DisabledTenant_40311(t *testing.T) {
	checker := &mockChecker{superAdmin: true, hasActiveTenant: false}
	r := buildTenantContextRouter(checker)
	w := doGet(r, "user-sa", "tenant-disabled")
	if w.Code != http.StatusForbidden {
		t.Fatalf("super admin must fail on disabled tenant (40311); got %d", w.Code)
	}
	if !containsCode(w.Body.String(), "40311") {
		t.Fatalf("expected code 40311; body=%s", w.Body.String())
	}
}

// TestRequireTenantContext_ValidUser_Pass verifies non-SA with active tenant + role passes.
func TestRequireTenantContext_ValidUser_Pass(t *testing.T) {
	checker := &mockChecker{superAdmin: false, hasActiveTenant: true, hasTenant: true}
	r := buildTenantContextRouter(checker)
	w := doGet(r, "user-1", "tenant-active")
	if w.Code != http.StatusOK {
		t.Fatalf("valid tenant user should pass; got %d body=%s", w.Code, w.Body.String())
	}
}

// TestRequireTenantContext_NilChecker_403 verifies nil checker fails closed.
func TestRequireTenantContext_NilChecker_403(t *testing.T) {
	r := gin.New()
	r.GET("/test", middleware.RequireTenantContext(nil), func(c *gin.Context) {
		c.Status(http.StatusOK)
	})
	req, _ := http.NewRequest(http.MethodGet, "/test", nil)
	ctx := apctx.WithUser(req.Context(), "user-1", "user1")
	req = req.WithContext(ctx)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusForbidden {
		t.Fatalf("nil checker should fail-closed with 403; got %d", w.Code)
	}
}

// containsCode checks whether the JSON body contains the given numeric code value.
func containsCode(body, code string) bool {
	return len(body) > 0 && func() bool {
		for i := 0; i <= len(body)-len(code); i++ {
			if body[i:i+len(code)] == code {
				return true
			}
		}
		return false
	}()
}
