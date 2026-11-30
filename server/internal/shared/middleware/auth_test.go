package middleware_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"Go-React-Admin/server/internal/shared/authjwt"
	apctx "Go-React-Admin/server/internal/shared/ctx"
	"Go-React-Admin/server/internal/shared/middleware"
	"Go-React-Admin/server/internal/shared/response"
)

// buildAuthRouter creates a simple test router with AuthJWT middleware.
func buildAuthRouter(mgr *authjwt.Manager, allowDevToken bool) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(middleware.AuthJWT(mgr, allowDevToken))
	r.GET("/me", func(c *gin.Context) {
		ctx := c.Request.Context()
		response.OK(c, gin.H{
			"user_id":   apctx.UserID(ctx),
			"tenant_id": apctx.TenantID(ctx),
		})
	})
	return r
}

// TestAuthJWT_DevToken_Allowed verifies dev-token is accepted when allowDevToken=true.
func TestAuthJWT_DevToken_Allowed(t *testing.T) {
	r := buildAuthRouter(authjwt.NewManager("secret", 1), true)
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/me", nil)
	req.Header.Set("Authorization", "Bearer dev-token")
	req.Header.Set("X-Tenant-Id", "tenant-x")
	r.ServeHTTP(w, req)
	t.Log(w.Body.String())
	if w.Code != 200 {
		t.Fatalf("dev-token should be allowed in debug mode; code=%d body=%s", w.Code, w.Body.String())
	}
}

// TestAuthJWT_DevToken_Rejected_NonDebug verifies dev-token is rejected when allowDevToken=false.
func TestAuthJWT_DevToken_Rejected_NonDebug(t *testing.T) {
	r := buildAuthRouter(authjwt.NewManager("secret", 1), false)
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/me", nil)
	req.Header.Set("Authorization", "Bearer dev-token")
	r.ServeHTTP(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("dev-token must be rejected (non-debug mode); code=%d body=%s", w.Code, w.Body.String())
	}
}

// TestAuthJWT_RealToken_NoTenant_EmptyTenantInCtx verifies that a real JWT
// without an X-Tenant-Id header results in an empty tenant in context
// (platform view), NOT the JWT tenant claim.
func TestAuthJWT_RealToken_NoTenant_EmptyTenantInCtx(t *testing.T) {
	gin.SetMode(gin.ReleaseMode)
	mgr := authjwt.NewManager("secret", 1)
	// Sign token WITH a tenant claim.
	token, err := mgr.Sign("user-platform", "platform-user", "tenant-from-jwt")
	if err != nil {
		t.Fatalf("failed to sign token: %v", err)
	}

	r := gin.New()
	r.Use(middleware.AuthJWT(mgr, false))
	r.GET("/test", func(c *gin.Context) {
		ctx := c.Request.Context()
		response.OK(c, gin.H{
			"user_id":   apctx.UserID(ctx),
			"tenant_id": apctx.TenantID(ctx),
		})
	})
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	// No X-Tenant-Id header intentionally.
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("real token without tenant header should pass AuthJWT; got %d body=%s",
			w.Code, w.Body.String())
	}
	body := w.Body.String()
	// tenant_id in context must be "" (not "tenant-from-jwt")
	if containsString(body, "tenant-from-jwt") {
		t.Fatalf("JWT tenant claim must NOT be written to context (ADR-0005); body=%s", body)
	}
}

// TestAuthJWT_RealToken_WithTenantHeader verifies that X-Tenant-Id header is written to context.
func TestAuthJWT_RealToken_WithTenantHeader(t *testing.T) {
	gin.SetMode(gin.ReleaseMode)
	mgr := authjwt.NewManager("secret", 1)
	token, err := mgr.Sign("user-1", "user1", "")
	if err != nil {
		t.Fatalf("failed to sign token: %v", err)
	}

	r := gin.New()
	r.Use(middleware.AuthJWT(mgr, false))
	r.GET("/test", func(c *gin.Context) {
		ctx := c.Request.Context()
		response.OK(c, gin.H{
			"tenant_id": apctx.TenantID(ctx),
		})
	})
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("X-Tenant-Id", "tenant-abc")
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200; got %d body=%s", w.Code, w.Body.String())
	}
	if !containsString(w.Body.String(), "tenant-abc") {
		t.Fatalf("expected tenant-abc in context; body=%s", w.Body.String())
	}
}

// TestAuthJWT_MissingAuthorization_401 verifies missing Authorization header returns 401.
func TestAuthJWT_MissingAuthorization_401(t *testing.T) {
	r := buildAuthRouter(authjwt.NewManager("secret", 1), false)
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/me", nil)
	r.ServeHTTP(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("missing auth should return 401; got %d", w.Code)
	}
}

// TestAuthJWT_InvalidToken_401 verifies a bad JWT returns 401.
func TestAuthJWT_InvalidToken_401(t *testing.T) {
	r := buildAuthRouter(authjwt.NewManager("secret", 1), false)
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/me", nil)
	req.Header.Set("Authorization", "Bearer bad-token-not-jwt")
	r.ServeHTTP(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("invalid token should return 401; got %d", w.Code)
	}
}

func containsString(s, sub string) bool {
	return len(s) > 0 && len(sub) > 0 && (func() bool {
		for i := 0; i <= len(s)-len(sub); i++ {
			if s[i:i+len(sub)] == sub {
				return true
			}
		}
		return false
	})()
}
