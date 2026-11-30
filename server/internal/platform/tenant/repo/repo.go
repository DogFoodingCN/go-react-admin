package repo

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"Go-React-Admin/server/internal/platform/tenant/model"
)

var ErrNotFound = errors.New("tenant not found")

type Repo struct {
	db *gorm.DB
}

func New(db *gorm.DB) *Repo {
	return &Repo{db: db}
}

func (r *Repo) List(ctx context.Context) ([]model.Tenant, error) {
	if r.db == nil {
		return []model.Tenant{
			{ID: "tenant-demo", Name: "Demo 租户", Status: "active"},
		}, nil
	}
	var rows []model.Tenant
	if err := r.db.WithContext(ctx).Order("created_at desc").Find(&rows).Error; err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return []model.Tenant{}, nil
	}
	return rows, nil
}

func (r *Repo) Get(ctx context.Context, id string) (*model.Tenant, error) {
	if r.db == nil {
		if id == "tenant-demo" {
			return &model.Tenant{ID: id, Name: "Demo 租户", Status: "active"}, nil
		}
		return nil, ErrNotFound
	}
	var row model.Tenant
	if err := r.db.WithContext(ctx).First(&row, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &row, nil
}

func (r *Repo) Create(ctx context.Context, name, status string) (*model.Tenant, error) {
	if status == "" {
		status = "active"
	}
	row := model.Tenant{
		ID:        uuid.NewString(),
		Name:      name,
		Status:    status,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	if r.db == nil {
		return &row, nil
	}
	if err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&row).Error; err != nil {
			return err
		}
		return createDefaultTenantRoles(ctx, tx, row.ID, row.Name)
	}); err != nil {
		return nil, err
	}
	return &row, nil
}

// createDefaultTenantRoles creates tenant_admin and tenant_reader roles for a new tenant
// and assigns them the appropriate non-platform active resources, all within the given transaction.
func createDefaultTenantRoles(ctx context.Context, tx *gorm.DB, tenantID, _ string) error {
	now := time.Now().UTC()

	// Fetch all active non-platform resources.
	type resRow struct {
		ID   string
		Code string
		Type string
	}
	var allResources []resRow
	if err := tx.WithContext(ctx).Table("iam_resources").
		Select("id, code, type").
		Where("status = 'active' AND code NOT LIKE 'platform:%'").
		Scan(&allResources).Error; err != nil {
		return err
	}

	// tenant_admin: all non-platform active resources.
	adminRoleID := uuid.NewString()
	adminRole := map[string]interface{}{
		"id":          adminRoleID,
		"scope_type":  "tenant",
		"tenant_id":   tenantID,
		"name":        "租户管理员",
		"code":        "tenant_admin",
		"description": "内置租户管理员，自动拥有全部租户资源",
		"status":      "active",
		"built_in":    true,
		"created_at":  now,
		"updated_at":  now,
	}
	if err := tx.WithContext(ctx).Table("roles").Create(adminRole).Error; err != nil {
		return err
	}
	for _, res := range allResources {
		if err := tx.WithContext(ctx).Table("role_resources").Create(map[string]interface{}{
			"role_id":     adminRoleID,
			"resource_id": res.ID,
		}).Error; err != nil {
			return err
		}
	}

	// tenant_reader: non-platform menus + non-platform apis ending in :read.
	readerRoleID := uuid.NewString()
	readerRole := map[string]interface{}{
		"id":          readerRoleID,
		"scope_type":  "tenant",
		"tenant_id":   tenantID,
		"name":        "租户只读",
		"code":        "tenant_reader",
		"description": "内置租户只读角色，只能访问菜单和只读接口",
		"status":      "active",
		"built_in":    true,
		"created_at":  now,
		"updated_at":  now,
	}
	if err := tx.WithContext(ctx).Table("roles").Create(readerRole).Error; err != nil {
		return err
	}
	for _, res := range allResources {
		if res.Type == "menu" || (res.Type == "api" && strings.HasSuffix(res.Code, ":read")) {
			if err := tx.WithContext(ctx).Table("role_resources").Create(map[string]interface{}{
				"role_id":     readerRoleID,
				"resource_id": res.ID,
			}).Error; err != nil {
				return err
			}
		}
	}
	return nil
}

func (r *Repo) Update(ctx context.Context, id, name, status string) (*model.Tenant, error) {
	row, err := r.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	row.Name = name
	row.Status = status
	row.UpdatedAt = time.Now()
	if r.db == nil {
		return row, nil
	}
	if err := r.db.WithContext(ctx).Save(row).Error; err != nil {
		return nil, err
	}
	return row, nil
}
