package admin

import (
	"context"
	"fmt"

	"studio/internal/datasource"
	"studio/internal/model"
)

// MenuRepository 读取前台菜单。
type MenuRepository interface {
	All(ctx context.Context) ([]model.Menu, error)
}

type menuRepository struct{}

// NewMenuRepository 返回接口，调用方不依赖具体结构体。
func NewMenuRepository() MenuRepository {
	return &menuRepository{}
}

// All 返回启用的菜单。表不存在时返回空切片，不返回 500。
func (r *menuRepository) All(ctx context.Context) ([]model.Menu, error) {
	if !datasource.HasTable(model.Menu{}.TableName()) {
		return []model.Menu{}, nil
	}
	var rows []model.Menu
	err := datasource.GetDB().WithContext(ctx).
		Where("status = ?", 1).
		Order("sort ASC, id ASC").
		Find(&rows).Error
	if err != nil {
		return nil, fmt.Errorf("查询菜单: %w", err)
	}
	if rows == nil {
		rows = []model.Menu{}
	}
	return rows, nil
}
