package admin

import (
	"context"
	"fmt"

	"gorm.io/gorm/clause"

	"studio/internal/datasource"
	"studio/internal/model"
)

// SettingRepository 读写 sq_setting。业务展示不要走这里，走 pkg/setting。
type SettingRepository interface {
	LoadEnabled(ctx context.Context) (map[string]string, error)
	Upsert(ctx context.Context, name, value string) error
}

type settingRepository struct{}

// NewSettingRepository 返回接口。
func NewSettingRepository() SettingRepository {
	return &settingRepository{}
}

// LoadEnabled 读出 status=yes 的全部配置。
func (r *settingRepository) LoadEnabled(ctx context.Context) (map[string]string, error) {
	if !datasource.HasTable(model.Setting{}.TableName()) {
		return map[string]string{}, nil
	}
	var rows []model.Setting
	err := datasource.GetDB().WithContext(ctx).
		Where("status = ?", "yes").
		Find(&rows).Error
	if err != nil {
		return nil, fmt.Errorf("读取配置表: %w", err)
	}
	out := make(map[string]string, len(rows))
	for _, row := range rows {
		out[row.VarName] = row.Value
	}
	return out, nil
}

// Upsert 按 var_name 写入。有则更新，无则插入。
func (r *settingRepository) Upsert(ctx context.Context, name, value string) error {
	if !datasource.HasTable(model.Setting{}.TableName()) {
		return fmt.Errorf("sq_setting 不存在")
	}
	row := model.Setting{VarName: name, Value: value, Status: "yes"}
	err := datasource.GetDB().WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "var_name"}},
		DoUpdates: clause.AssignmentColumns([]string{"value"}),
	}).Create(&row).Error
	if err != nil {
		return fmt.Errorf("写入配置 %s: %w", name, err)
	}
	return nil
}
