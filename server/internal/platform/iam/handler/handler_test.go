package handler_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"Go-React-Admin/server/internal/platform/iam/handler"
	"Go-React-Admin/server/internal/platform/iam/repo"
	"Go-React-Admin/server/internal/platform/iam/service"
	apctx "Go-React-Admin/server/internal/shared/ctx"
	"Go-React-Admin/server/internal/shared/db"
)

func init() {
	gin.SetMode(gin.TestMode)
}

func newTestHandler() *handler.Handler {
	holder := db.NewHolder(nil)
	r := repo.New(holder)
	svc := service.New(r)
	return handler.New(svc)
}

func buildSetUserRolesRouter(h *handler.Handler) *gin.Engine {
	r := gin.New()
	r.PUT("/users/:id/roles", h.SetUserRoles)
	return r
}

func doJSON(r *gin.Engine, method, path string, body interface{}, userID string) *httptest.ResponseRecorder {
	b, _ := json.Marshal(body)
	req, _ := http.NewRequest(method, path, bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	if userID != "" {
		ctx := apctx.WithUser(req.Context(), userID, "testuser")
		req = req.WithContext(ctx)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

// TestSetUserRoles_MissingScopeType returns 400 when scope_type is absent.
func TestSetUserRoles_MissingScopeType_400(t *testing.T) {
	r := buildSetUserRolesRouter(newTestHandler())
	w := doJSON(r, http.MethodPut, "/users/u-1/roles",
		map[string]interface{}{"role_ids": []string{}}, "caller-1")
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for missing scope_type, got %d", w.Code)
	}
}

// TestSetUserRoles_InvalidScopeType returns 400 for unrecognised scope_type.
func TestSetUserRoles_InvalidScopeType_400(t *testing.T) {
	r := buildSetUserRolesRouter(newTestHandler())
	w := doJSON(r, http.MethodPut, "/users/u-1/roles",
		map[string]interface{}{"scope_type": "superadmin", "role_ids": []string{}}, "caller-1")
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid scope_type, got %d (body: %s)", w.Code, w.Body.String())
	}
}

// TestSetUserRoles_PlatformScope_EmptyRoles passes binding validation and
// then hits "database not ready" (500) — confirming the binding layer accepts
// scope_type=platform with empty role_ids.
func TestSetUserRoles_PlatformScope_EmptyRoles_BindsOK(t *testing.T) {
	r := buildSetUserRolesRouter(newTestHandler())
	w := doJSON(r, http.MethodPut, "/users/u-1/roles",
		map[string]interface{}{"scope_type": "platform", "role_ids": []string{}}, "caller-1")
	// Binding passes; DB is nil so we expect 400 (ErrBadRequest from service tenant check
	// doesn't apply here) or 500 from nil DB. Either way, NOT 400 from binding.
	if w.Code == http.StatusBadRequest {
		t.Fatalf("binding should accept platform scope with empty roles, got 400: %s", w.Body.String())
	}
}

// ─── SetRoleResources handler error mapping ───────────────────────────────────

func buildSetRoleResourcesRouter(h *handler.Handler) *gin.Engine {
	r := gin.New()
	r.PUT("/roles/:id/resources", h.SetRoleResources)
	return r
}

// TestSetRoleResources_MissingResourceIDs returns 400 for missing binding field.
func TestSetRoleResources_MissingBody_400(t *testing.T) {
	r := buildSetRoleResourcesRouter(newTestHandler())
	req, _ := http.NewRequest(http.MethodPut, "/roles/r-1/resources", nil)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for missing body, got %d", w.Code)
	}
}

// ─── UpdateResource handler error mapping ─────────────────────────────────────

func buildUpdateResourceRouter(h *handler.Handler) *gin.Engine {
	r := gin.New()
	r.PUT("/resources/:id", h.UpdateResource)
	return r
}

// TestUpdateResource_ValidPayload_NotFound returns non-200 when DB is nil
// (not 400 from binding — the payload is valid).
func TestUpdateResource_ValidPayload_NotInternalFromBinding(t *testing.T) {
	r := buildUpdateResourceRouter(newTestHandler())
	w := doJSON(r, http.MethodPut, "/resources/some-id",
		map[string]interface{}{"name": "new name"}, "caller-1")
	// DB is nil → 500 from service, not 400 from binding.
	if w.Code == http.StatusBadRequest {
		t.Fatalf("valid payload should not return 400 from binding, got: %s", w.Body.String())
	}
}

// ─── mapError: ErrForbidden → 403, not 500 ───────────────────────────────────

func buildListRolesRouter(h *handler.Handler) *gin.Engine {
	r := gin.New()
	r.GET("/roles", h.ListRoles)
	return r
}

func buildListUsersRouter(h *handler.Handler) *gin.Engine {
	r := gin.New()
	r.GET("/users", h.ListUsers)
	return r
}

func buildGetUserRolesRouter(h *handler.Handler) *gin.Engine {
	r := gin.New()
	r.GET("/users/:id/roles", h.GetUserRoles)
	return r
}

func buildUpdateRoleRouter(h *handler.Handler) *gin.Engine {
	r := gin.New()
	r.PATCH("/roles/:id", h.UpdateRole)
	return r
}

func buildDeleteRoleRouter(h *handler.Handler) *gin.Engine {
	r := gin.New()
	r.DELETE("/roles/:id", h.DeleteRole)
	return r
}

// doRequest performs an HTTP request on the router without a JSON body.
func doRequest(r *gin.Engine, method, path, userID string) *httptest.ResponseRecorder {
	req, _ := http.NewRequest(method, path, nil)
	if userID != "" {
		ctx := apctx.WithUser(req.Context(), userID, "testuser")
		req = req.WithContext(ctx)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

// TestListRoles_NoTenantCtx_Returns403 verifies handler returns 403 (not 500)
// when non-SA has no tenant context (service returns ErrForbidden).
func TestListRoles_NoTenantCtx_Returns403(t *testing.T) {
	r := buildListRolesRouter(newTestHandler())
	// No tenant context → non-SA → ErrForbidden → handler must return 403.
	w := doRequest(r, http.MethodGet, "/roles", "caller-1")
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for non-SA with no tenant ctx, got %d: %s", w.Code, w.Body.String())
	}
}

// TestListUsers_NoTenantCtx_Returns403 verifies handler returns 403 (not 500)
// when non-SA has no tenant context.
func TestListUsers_NoTenantCtx_Returns403(t *testing.T) {
	r := buildListUsersRouter(newTestHandler())
	w := doRequest(r, http.MethodGet, "/users", "caller-1")
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for non-SA with no tenant ctx, got %d: %s", w.Code, w.Body.String())
	}
}

// TestGetUserRoles_NoTenantCtx_Returns403 verifies handler returns 403 (not 500)
// when non-SA has no tenant context.
func TestGetUserRoles_NoTenantCtx_Returns403(t *testing.T) {
	r := buildGetUserRolesRouter(newTestHandler())
	w := doRequest(r, http.MethodGet, "/users/u-1/roles", "caller-1")
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for non-SA with no tenant ctx, got %d: %s", w.Code, w.Body.String())
	}
}

// TestUpdateRole_ErrForbidden_Returns403 verifies that UpdateRole returns 403
// when non-SA tries to update a platform role (service returns ErrForbidden via
// "database not ready" for nil DB → may be 500; but ErrForbidden from role scope
// check would be 403). With nil DB, GetRole errors first → 500 is acceptable here.
// The important thing: binding failure is NOT confusing 403 with 400.
func TestUpdateRole_ValidPayload_NotBadRequest(t *testing.T) {
	r := buildUpdateRoleRouter(newTestHandler())
	w := doJSON(r, http.MethodPatch, "/roles/some-id",
		map[string]interface{}{"name": "new name"}, "caller-1")
	// DB is nil → GetRole errors → 500. NOT 400 from binding.
	if w.Code == http.StatusBadRequest {
		t.Fatalf("valid payload should not return 400 from binding, got: %s", w.Body.String())
	}
}

// TestSetUserRoles_PlatformScope_Returns403_ForNonSA verifies that platform scope
// assignment by non-SA returns 403 (ErrForbidden → handler must map to 403).
func TestSetUserRoles_PlatformScope_Returns403_ForNonSA(t *testing.T) {
	r := buildSetUserRolesRouter(newTestHandler())
	w := doJSON(r, http.MethodPut, "/users/u-1/roles",
		map[string]interface{}{"scope_type": "platform", "role_ids": []string{}}, "caller-1")
	// Non-SA + platform scope → ErrForbidden → 403.
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for non-SA platform scope, got %d: %s", w.Code, w.Body.String())
	}
}
