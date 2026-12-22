package datasource

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"gorm.io/gorm"
)

// Up 按文件名顺序执行 database/migrations 里尚未记过账的 *.up.sql。
// 服务启动不会调用它。和真仓库一样，只有命令行 migrate up 才改表。
func Up(ctx context.Context, gdb *gorm.DB, dir string) error {
	if err := gdb.WithContext(ctx).Exec(`
CREATE TABLE IF NOT EXISTS schema_migrations (
  name VARCHAR(255) PRIMARY KEY,
  applied_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
)`).Error; err != nil {
		return fmt.Errorf("创建迁移表: %w", err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return fmt.Errorf("读取迁移目录: %w", err)
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].Name() < entries[j].Name() })
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".up.sql") {
			continue
		}
		var n int64
		if err := gdb.WithContext(ctx).Raw(
			"SELECT COUNT(*) FROM schema_migrations WHERE name = ?", name,
		).Scan(&n).Error; err != nil {
			return fmt.Errorf("查询迁移记录 %s: %w", name, err)
		}
		if n > 0 {
			continue
		}
		body, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			return fmt.Errorf("读取 %s: %w", name, err)
		}
		if err := applySQL(ctx, gdb, string(body)); err != nil {
			return fmt.Errorf("执行 %s: %w", name, err)
		}
		if err := gdb.WithContext(ctx).Exec(
			"INSERT INTO schema_migrations (name) VALUES (?)", name,
		).Error; err != nil {
			return fmt.Errorf("记录 %s: %w", name, err)
		}
	}
	return nil
}

// Status 返回已执行的迁移文件名。账本表还不存在时当作还没迁过。
func Status(ctx context.Context, gdb *gorm.DB) ([]string, error) {
	if !gdb.WithContext(ctx).Migrator().HasTable("schema_migrations") {
		return []string{}, nil
	}
	var names []string
	err := gdb.WithContext(ctx).Raw(
		"SELECT name FROM schema_migrations ORDER BY name",
	).Scan(&names).Error
	if err != nil {
		return nil, fmt.Errorf("查询迁移状态: %w", err)
	}
	return names, nil
}

func applySQL(ctx context.Context, gdb *gorm.DB, body string) error {
	for _, stmt := range splitSQL(body) {
		if err := gdb.WithContext(ctx).Exec(stmt).Error; err != nil {
			return fmt.Errorf("语句失败: %w", err)
		}
	}
	return nil
}

// splitSQL 按分号切开语句。练习用的迁移文件约定：字符串和注释里不写分号。
func splitSQL(body string) []string {
	parts := strings.Split(body, ";")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		stmt := strings.TrimSpace(part)
		if stmt == "" {
			continue
		}
		out = append(out, stmt)
	}
	return out
}
