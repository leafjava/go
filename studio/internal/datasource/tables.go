package datasource

import (
	"context"
	"fmt"
	"strings"
	"sync"

	"gorm.io/gorm"
)

// 目录没加载时 HasTable / HasColumn 返回 true。
// 单测经常不连库。若默认当成「缺表」，正常查询会被跳过，测试就失去意义。
var (
	catalogMu sync.RWMutex
	loaded    bool
	tables    map[string]struct{}
	columns   map[string]struct{}
)

type catalogRow struct {
	TableName  string `gorm:"column:table_name"`
	ColumnName string `gorm:"column:column_name"`
}

// RefreshCatalog 从 information_schema 重建表、列目录。
func RefreshCatalog(ctx context.Context, gdb *gorm.DB) error {
	var rows []catalogRow
	err := gdb.WithContext(ctx).Raw(`
SELECT table_name, column_name
FROM information_schema.columns
WHERE table_schema = DATABASE()`).Scan(&rows).Error
	if err != nil {
		return fmt.Errorf("刷新表目录: %w", err)
	}
	nextTables := make(map[string]struct{})
	nextColumns := make(map[string]struct{}, len(rows))
	for _, row := range rows {
		table := strings.ToLower(row.TableName)
		column := strings.ToLower(row.ColumnName)
		nextTables[table] = struct{}{}
		nextColumns[table+"."+column] = struct{}{}
	}
	catalogMu.Lock()
	tables = nextTables
	columns = nextColumns
	loaded = true
	catalogMu.Unlock()
	return nil
}

// HasTable 报告表是否存在。目录未加载时返回 true。
func HasTable(name string) bool {
	catalogMu.RLock()
	defer catalogMu.RUnlock()
	if !loaded {
		return true
	}
	_, ok := tables[strings.ToLower(name)]
	return ok
}

// HasColumn 报告列是否存在。目录未加载时返回 true。
func HasColumn(table, column string) bool {
	catalogMu.RLock()
	defer catalogMu.RUnlock()
	if !loaded {
		return true
	}
	_, ok := columns[strings.ToLower(table)+"."+strings.ToLower(column)]
	return ok
}
