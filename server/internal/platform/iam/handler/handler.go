package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"Go-React-Admin/server/internal/platform/iam/dto"
	"Go-React-Admin/server/internal/platform/iam/service"
	"Go-React-Admin/server/internal/shared/pagination"
	"Go-React-Admin/server/internal/shared/response"
)

type Handler struct {
	svc *service.Service
}

func New(svc *service.Service) *Handler {
	return &Handler{svc: svc}
}

// mapError translates service errors to the appropriate HTTP response.
// All IAM write/read handlers must use this to ensure ErrForbidden → 403, not 500.
func mapError(c *gin.Context, err error, operation string) {
	switch {
	case errors.Is(err, service.ErrNotFound):
		response.NotFound(c, err.Error())
	case errors.Is(err, service.ErrBadRequest):
		response.BadRequest(c, err.Error())
	case errors.Is(err, service.ErrForbidden):
		response.Forbidden(c, err.Error())
	case errors.Is(err, service.ErrConflict):
		response.Conflict(c, err.Error())
	default:
		response.Internal(c, operation+" failed")
	}
}

// ─── /me ─────────────────────────────────────────────────────────────────────

func (h *Handler) Me(c *gin.Context) {
	out, err := h.svc.Me(c.Request.Context())
	if err != nil {
		switch {
		case errors.Is(err, service.ErrMissingTenantHeader):
			response.Fail(c, http.StatusForbidden, 40310, err.Error())
		case errors.Is(err, service.ErrTenantDisabled):
			response.Fail(c, http.StatusForbidden, 40311, err.Error())
		case errors.Is(err, service.ErrNoTenantRole):
			response.Fail(c, http.StatusForbidden, 40312, err.Error())
		default:
			mapError(c, err, "fetch me")
		}
		return
	}
	response.OK(c, out)
}

// ─── Resources ───────────────────────────────────────────────────────────────

func (h *Handler) ListResources(c *gin.Context) {
	var q dto.ResourceListQuery
	_ = c.ShouldBindQuery(&q)

	list, err := h.svc.ListResources(c.Request.Context(), q)
	if err != nil {
		mapError(c, err, "list resources")
		return
	}
	response.OK(c, pagination.Result[dto.ResourceItem]{
		List:  list,
		Total: int64(len(list)),
	})
}

func (h *Handler) GetResourceTree(c *gin.Context) {
	tree, err := h.svc.GetResourceTree(c.Request.Context())
	if err != nil {
		mapError(c, err, "get resource tree")
		return
	}
	response.OK(c, tree)
}

func (h *Handler) CreateResource(c *gin.Context) {
	var req dto.CreateResourceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	item, err := h.svc.CreateResource(c.Request.Context(), req)
	if err != nil {
		mapError(c, err, "create resource")
		return
	}
	response.OK(c, item)
}

func (h *Handler) UpdateResource(c *gin.Context) {
	var req dto.UpdateResourceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	item, err := h.svc.UpdateResource(c.Request.Context(), c.Param("id"), req)
	if err != nil {
		mapError(c, err, "update resource")
		return
	}
	response.OK(c, item)
}

func (h *Handler) DeleteResource(c *gin.Context) {
	err := h.svc.DeleteResource(c.Request.Context(), c.Param("id"))
	if err != nil {
		mapError(c, err, "delete resource")
		return
	}
	response.OK(c, gin.H{"deleted": true})
}

// ─── Roles ────────────────────────────────────────────────────────────────────

func (h *Handler) GetRoleByID(c *gin.Context) {
	role, err := h.svc.GetRole(c.Request.Context(), c.Param("id"))
	if err != nil {
		mapError(c, err, "get role")
		return
	}
	response.OK(c, role)
}

func (h *Handler) ListRoles(c *gin.Context) {
	var q dto.RoleListQuery
	_ = c.ShouldBindQuery(&q)

	list, err := h.svc.ListRoles(c.Request.Context(), q)
	if err != nil {
		mapError(c, err, "list roles")
		return
	}
	response.OK(c, pagination.Result[dto.RoleItem]{
		List:  list,
		Total: int64(len(list)),
	})
}

func (h *Handler) CreateRole(c *gin.Context) {
	var req dto.CreateRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	item, err := h.svc.CreateRole(c.Request.Context(), req)
	if err != nil {
		mapError(c, err, "create role")
		return
	}
	response.OK(c, item)
}

func (h *Handler) UpdateRole(c *gin.Context) {
	var req dto.UpdateRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	item, err := h.svc.UpdateRole(c.Request.Context(), c.Param("id"), req)
	if err != nil {
		mapError(c, err, "update role")
		return
	}
	response.OK(c, item)
}

func (h *Handler) DeleteRole(c *gin.Context) {
	err := h.svc.DeleteRole(c.Request.Context(), c.Param("id"))
	if err != nil {
		mapError(c, err, "delete role")
		return
	}
	response.OK(c, gin.H{"deleted": true})
}

func (h *Handler) GetRoleResources(c *gin.Context) {
	list, err := h.svc.GetRoleResources(c.Request.Context(), c.Param("id"))
	if err != nil {
		mapError(c, err, "get role resources")
		return
	}
	response.OK(c, list)
}

func (h *Handler) SetRoleResources(c *gin.Context) {
	var req dto.SetRoleResourcesRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	if err := h.svc.SetRoleResources(c.Request.Context(), c.Param("id"), req.ResourceIDs); err != nil {
		mapError(c, err, "set role resources")
		return
	}
	response.OK(c, gin.H{"ok": true})
}

// ─── Users ───────────────────────────────────────────────────────────────────

func (h *Handler) ListUsers(c *gin.Context) {
	var q dto.UserListQuery
	_ = c.ShouldBindQuery(&q)

	list, err := h.svc.ListUsers(c.Request.Context(), q)
	if err != nil {
		mapError(c, err, "list users")
		return
	}
	response.OK(c, pagination.Result[dto.UserItem]{
		List:  list,
		Total: int64(len(list)),
	})
}

func (h *Handler) GetUserRoles(c *gin.Context) {
	list, err := h.svc.GetUserRoles(c.Request.Context(), c.Param("id"))
	if err != nil {
		mapError(c, err, "get user roles")
		return
	}
	response.OK(c, list)
}

func (h *Handler) SetUserRoles(c *gin.Context) {
	var req dto.SetUserRolesRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	if err := h.svc.SetUserRoles(c.Request.Context(), c.Param("id"), req); err != nil {
		mapError(c, err, "set user roles")
		return
	}
	response.OK(c, gin.H{"ok": true})
}
