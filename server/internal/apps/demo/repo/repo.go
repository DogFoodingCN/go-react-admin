package repo

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"Go-React-Admin/server/internal/apps/demo/model"
)

var ErrNotFound = errors.New("not found")

type Repo struct {
	db *gorm.DB
}

func New(gdb *gorm.DB) *Repo {
	return &Repo{db: gdb}
}

// ListExample returns stubs.
// Real implementation should query demo_items via tenantID filter.
func (r *Repo) ListExample(_ context.Context, tenantID string) ([]model.Item, error) {
	_ = r.db
	return []model.Item{
		{
			ID:       "1",
			TenantID: tenantID,
			Title:    "首个业务应用切片",
			Remark:   "tenant=" + tenantID + "; replace with repo query later",
		},
	}, nil
}

// CreateItem is a stub for creating a demo item.
func (r *Repo) CreateItem(_ context.Context, tenantID, title, remark string) (*model.Item, error) {
	_ = r.db
	return &model.Item{
		ID:       uuid.NewString(),
		TenantID: tenantID,
		Title:    title,
		Remark:   remark,
	}, nil
}

// UpdateItem is a stub for updating a demo item.
func (r *Repo) UpdateItem(_ context.Context, tenantID, id string, title, remark *string) (*model.Item, error) {
	_ = r.db
	item := &model.Item{ID: id, TenantID: tenantID, Title: "updated", Remark: ""}
	if title != nil {
		item.Title = *title
	}
	if remark != nil {
		item.Remark = *remark
	}
	return item, nil
}

// DeleteItem is a stub for deleting a demo item.
func (r *Repo) DeleteItem(_ context.Context, tenantID, id string) error {
	_ = r.db
	_ = tenantID
	_ = id
	return nil
}
