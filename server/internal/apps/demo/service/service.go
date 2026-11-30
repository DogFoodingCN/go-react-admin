package service

import (
	"context"
	"errors"

	"Go-React-Admin/server/internal/apps/demo/dto"
	"Go-React-Admin/server/internal/apps/demo/repo"
	apctx "Go-React-Admin/server/internal/shared/ctx"
)

var ErrNotFound = errors.New("not found")

type Service struct {
	repo *repo.Repo
}

func New(r *repo.Repo) *Service {
	return &Service{repo: r}
}

func (s *Service) ListItems(ctx context.Context) ([]dto.Item, error) {
	tenantID := apctx.TenantID(ctx)
	rows, err := s.repo.ListExample(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	out := make([]dto.Item, 0, len(rows))
	for _, row := range rows {
		out = append(out, dto.Item{ID: row.ID, Title: row.Title, Remark: row.Remark})
	}
	return out, nil
}

func (s *Service) CreateItem(ctx context.Context, req dto.CreateItemRequest) (*dto.Item, error) {
	tenantID := apctx.TenantID(ctx)
	item, err := s.repo.CreateItem(ctx, tenantID, req.Title, req.Remark)
	if err != nil {
		return nil, err
	}
	return &dto.Item{ID: item.ID, Title: item.Title, Remark: item.Remark}, nil
}

func (s *Service) UpdateItem(ctx context.Context, id string, req dto.UpdateItemRequest) (*dto.Item, error) {
	tenantID := apctx.TenantID(ctx)
	item, err := s.repo.UpdateItem(ctx, tenantID, id, req.Title, req.Remark)
	if err != nil {
		if errors.Is(err, repo.ErrNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &dto.Item{ID: item.ID, Title: item.Title, Remark: item.Remark}, nil
}

func (s *Service) DeleteItem(ctx context.Context, id string) error {
	tenantID := apctx.TenantID(ctx)
	if err := s.repo.DeleteItem(ctx, tenantID, id); err != nil {
		if errors.Is(err, repo.ErrNotFound) {
			return ErrNotFound
		}
		return err
	}
	return nil
}
