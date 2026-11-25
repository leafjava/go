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

// RefreshCatalog 从 information_schema 重建表、列目录。
// 不用结构体 Scan：MySQL 返回的列名是 TABLE_NAME、COLUMN_NAME，GORM 对不上标签，字段会全空。
func RefreshCatalog(ctx context.Context, gdb *gorm.DB) error {
	rows, err := gdb.WithContext(ctx).Raw(`
SELECT table_name, column_name
FROM information_schema.columns
WHERE table_schema = DATABASE()`).Rows()
	if err != nil {
		return fmt.Errorf("刷新表目录: %w", err)
	}
	defer rows.Close()
	nextTables := make(map[string]struct{})
	nextColumns := make(map[string]struct{})
	for rows.Next() {
		var table, column string
		if err := rows.Scan(&table, &column); err != nil {
			return fmt.Errorf("读取表目录: %w", err)
		}
		table = strings.ToLower(table)
		column = strings.ToLower(column)
		nextTables[table] = struct{}{}
		nextColumns[table+"."+column] = struct{}{}
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("读取表目录: %w", err)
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
