package admin

import (
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"

	"studio/internal/datasource"
	"studio/internal/model"
)

// PostRepository 读取已发布文章。
type PostRepository interface {
	ListPublished(ctx context.Context) ([]model.Post, error)
	Find(ctx context.Context, id int64) (model.Post, error)
}

type postRepository struct{}

// NewPostRepository 返回接口。
func NewPostRepository() PostRepository {
	return &postRepository{}
}

// ListPublished 返回已发布文章，最多 20 条。
func (r *postRepository) ListPublished(ctx context.Context) ([]model.Post, error) {
	if !datasource.HasTable(model.Post{}.TableName()) {
		return []model.Post{}, nil
	}
	var rows []model.Post
	err := datasource.GetDB().WithContext(ctx).
		Where("status = ?", 1).
		Order("id DESC").
		Limit(20).
		Find(&rows).Error
	if err != nil {
		return nil, fmt.Errorf("查询文章: %w", err)
	}
	if rows == nil {
		rows = []model.Post{}
	}
	return rows, nil
}

// Find 按主键读取一篇已发布文章。
func (r *postRepository) Find(ctx context.Context, id int64) (model.Post, error) {
	if !datasource.HasTable(model.Post{}.TableName()) {
		return model.Post{}, ErrNotFound
	}
	var row model.Post
	err := datasource.GetDB().WithContext(ctx).
		Where("id = ? AND status = ?", id, 1).
		First(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return model.Post{}, ErrNotFound
	}
	if err != nil {
		return model.Post{}, fmt.Errorf("查询文章 %d: %w", id, err)
	}
	return row, nil
}
