package admin

import (
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"

	"studio/internal/datasource"
	"studio/internal/model"
)

// ManagerRepository 读写后台账号。
type ManagerRepository interface {
	FindByUsername(ctx context.Context, username string) (model.Manager, error)
	Create(ctx context.Context, m model.Manager) error
}

type managerRepository struct{}

// NewManagerRepository 返回接口。
func NewManagerRepository() ManagerRepository {
	return &managerRepository{}
}

// FindByUsername 按用户名查找管理员。
func (r *managerRepository) FindByUsername(ctx context.Context, username string) (model.Manager, error) {
	if !datasource.HasTable(model.Manager{}.TableName()) {
		return model.Manager{}, ErrNotFound
	}
	var row model.Manager
	err := datasource.GetDB().WithContext(ctx).
		Where("username = ?", username).
		First(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return model.Manager{}, ErrNotFound
	}
	if err != nil {
		return model.Manager{}, fmt.Errorf("查询管理员: %w", err)
	}
	return row, nil
}

// Create 新增管理员。
func (r *managerRepository) Create(ctx context.Context, m model.Manager) error {
	if !datasource.HasTable(model.Manager{}.TableName()) {
		return fmt.Errorf("sq_managers 不存在")
	}
	if err := datasource.GetDB().WithContext(ctx).Create(&m).Error; err != nil {
		return fmt.Errorf("创建管理员: %w", err)
	}
	return nil
}
