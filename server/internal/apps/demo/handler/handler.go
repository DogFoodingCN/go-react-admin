package handler

import (
	"errors"

	"github.com/gin-gonic/gin"

	"Go-React-Admin/server/internal/apps/demo/dto"
	"Go-React-Admin/server/internal/apps/demo/service"
	"Go-React-Admin/server/internal/shared/pagination"
	"Go-React-Admin/server/internal/shared/response"
)

type Handler struct {
	svc *service.Service
}

func New(svc *service.Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) List(c *gin.Context) {
	var q pagination.Query
	_ = c.ShouldBindQuery(&q)
	q.Normalize()

	list, err := h.svc.ListItems(c.Request.Context())
	if err != nil {
		response.Internal(c, "list demo items failed")
		return
	}
	response.OK(c, pagination.Result[dto.Item]{
		List:     list,
		Total:    int64(len(list)),
		Page:     q.Page,
		PageSize: q.PageSize,
	})
}

func (h *Handler) Create(c *gin.Context) {
	var req dto.CreateItemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	item, err := h.svc.CreateItem(c.Request.Context(), req)
	if err != nil {
		response.Internal(c, "create demo item failed")
		return
	}
	response.OK(c, item)
}

func (h *Handler) Update(c *gin.Context) {
	var req dto.UpdateItemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	item, err := h.svc.UpdateItem(c.Request.Context(), c.Param("id"), req)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			response.NotFound(c, "demo item not found")
			return
		}
		response.Internal(c, "update demo item failed")
		return
	}
	response.OK(c, item)
}

func (h *Handler) Delete(c *gin.Context) {
	if err := h.svc.DeleteItem(c.Request.Context(), c.Param("id")); err != nil {
		if errors.Is(err, service.ErrNotFound) {
			response.NotFound(c, "demo item not found")
			return
		}
		response.Internal(c, "delete demo item failed")
		return
	}
	response.OK(c, gin.H{"deleted": true})
}

func (h *Handler) Register(r gin.IRoutes) {
	r.GET("/items", h.List)
}
