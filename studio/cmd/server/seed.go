package main

import (
	"context"
	"errors"
	"fmt"

	"golang.org/x/crypto/bcrypt"

	"studio/internal/model"
	repoadmin "studio/internal/repository/admin"
)

func runSeedAdmin() error {
	cfg, err := bootConfig()
	if err != nil {
		return err
	}
	if _, err := bootDB(cfg); err != nil {
		return err
	}
	ctx := context.Background()
	managers := repoadmin.NewManagerRepository()
	_, err = managers.FindByUsername(ctx, "admin")
	if err == nil {
		fmt.Println("管理员已存在")
		return nil
	}
	if !errors.Is(err, repoadmin.ErrNotFound) {
		return err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("生成密码: %w", err)
	}
	err = managers.Create(ctx, model.Manager{
		Username: "admin",
		Password: string(hash),
		RoleID:   1,
	})
	if err != nil {
		return err
	}
	fmt.Println("已创建管理员 admin，密码 admin123。只在本地练习使用。")
	return nil
}
