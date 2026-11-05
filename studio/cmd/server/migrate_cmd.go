package main

import (
	"context"
	"fmt"

	"studio/internal/datasource"
)

func runMigrate(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("用法: go run ./cmd/server migrate up|status")
	}
	cfg, err := bootConfig()
	if err != nil {
		return err
	}
	db, err := bootDB(cfg)
	if err != nil {
		return err
	}
	ctx := context.Background()
	switch args[0] {
	case "up":
		if err := datasource.Up(ctx, db, "database/migrations"); err != nil {
			return err
		}
		fmt.Println("迁移完成")
		return nil
	case "status":
		names, err := datasource.Status(ctx, db)
		if err != nil {
			return err
		}
		if len(names) == 0 {
			fmt.Println("还没有执行过迁移")
			return nil
		}
		for _, name := range names {
			fmt.Println(name)
		}
		return nil
	default:
		return fmt.Errorf("不认识的迁移动作 %s", args[0])
	}
}
