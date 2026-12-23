package datasource

import (
	"context"
	"fmt"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var db *gorm.DB

// InitMySQL 连接 MySQL。第 42 课再刷新表目录。
func InitMySQL(dsn string) (*gorm.DB, error) {
	opened, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("连接 MySQL: %w", err)
	}
	sqlDB, err := opened.DB()
	if err != nil {
		return nil, fmt.Errorf("取出连接池: %w", err)
	}
	sqlDB.SetMaxOpenConns(20)
	sqlDB.SetMaxIdleConns(5)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := sqlDB.PingContext(ctx); err != nil {
		return nil, fmt.Errorf("MySQL Ping: %w", err)
	}
	if err := RefreshCatalog(ctx, opened); err != nil {
		return nil, err
	}
	db = opened
	return opened, nil
}

// GetDB 返回已连接的库。未初始化时 panic，和 GetConfig 同一规矩。
func GetDB() *gorm.DB {
	if db == nil {
		panic("datasource.InitMySQL 尚未调用")
	}
	return db
}
