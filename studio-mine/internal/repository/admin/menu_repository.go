package admin

import (
	"context"
	"fmt"
	"studio/internal/datasource"
	"studio/internal/model"
)

type MenuRepository interface {
	All(ctx context.Context) ([]model.Menu, error)
}

type menuRepository struct{}

func NewMenuRepository() MenuRepository {
	return &menuRepository{}
}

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
		return nil, fmt.Errorf("查询菜单:%w", err)
	}
	if rows == nil {
		rows = []model.Menu{}
	}
	return rows, nil
}
