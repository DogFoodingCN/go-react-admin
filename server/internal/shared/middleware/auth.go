package middleware

import (
	"strings"

	"github.com/gin-gonic/gin"

	"Go-React-Admin/server/internal/shared/authjwt"
	apctx "Go-React-Admin/server/internal/shared/ctx"
	"Go-React-Admin/server/internal/shared/response"
)

const HeaderTenantID = "X-Tenant-Id"

// AuthJWT validates Bearer token and injects user/tenant into request context.
//
// allowDevToken: when true (server.mode=="debug") the stub "dev-token" is accepted.
// When allowDevToken is false, "dev-token" is rejected with 401 like any invalid token.
//
// Tenant context: only the X-Tenant-Id request header is used. JWT tenant claims are
// intentionally NOT written to context (ADR-0005: JWT tenant is login hint only).
// A missing X-Tenant-Id header results in an empty tenant in context (platform view).
func AuthJWT(jwtMgr *authjwt.Manager, allowDevToken bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if header == "" {
			response.Unauthorized(c, "missing authorization")
			return
		}

		token := strings.TrimSpace(strings.TrimPrefix(header, "Bearer"))
		token = strings.TrimSpace(token)
		if token == "" {
			response.Unauthorized(c, "invalid authorization")
			return
		}

		var (
			userID   string
			userName string
		)

		if token == "dev-token" {
			if !allowDevToken {
				response.Unauthorized(c, "dev-token not allowed in this mode")
				return
			}
			userID = "user-dev"
			userName = "admin"
		} else {
			claims, err := jwtMgr.Parse(token)
			if err != nil {
				response.Unauthorized(c, "invalid token")
				return
			}
			userID = claims.UserID
			userName = claims.UserName
			// JWT tenant claim is NOT written to context (ADR-0005).
		}

		// Only X-Tenant-Id header contributes to tenant context.
		// Empty header → empty string → platform view.
		tenantID := c.GetHeader(HeaderTenantID)

		ctx := apctx.WithUser(c.Request.Context(), userID, userName)
		ctx = apctx.WithTenant(ctx, tenantID)
		c.Request = c.Request.WithContext(ctx)
		c.Next()
	}
}
