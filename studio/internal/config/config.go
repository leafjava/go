// Package config 从 yaml 加载进程配置。GetConfig 在 Load 之前调用会 panic。
package config

import (
	"fmt"
	"strings"

	"github.com/spf13/viper"
)

// Config 是进程启动后只读的配置。业务上会变的项不放这里，放 sq_setting。
type Config struct {
	Server struct {
		Port int    `mapstructure:"port"`
		Mode string `mapstructure:"mode"`
	} `mapstructure:"server"`
	Database struct {
		DSN string `mapstructure:"dsn"`
	} `mapstructure:"database"`
	Redis struct {
		Addr   string `mapstructure:"addr"`
		Prefix string `mapstructure:"prefix"`
	} `mapstructure:"redis"`
	JWT struct {
		Secret string `mapstructure:"secret"`
	} `mapstructure:"jwt"`
	Log struct {
		Level string `mapstructure:"level"`
	} `mapstructure:"log"`
	Scheduler struct {
		Enabled bool `mapstructure:"enabled"`
	} `mapstructure:"scheduler"`
}

var current *Config

// Load 读取 config/config.yaml，没有则回退 config/config.example.yaml。
// 必须在模块根目录执行，Viper 才找得到 config 目录。
func Load() (Config, error) {
	v := viper.New()
	v.SetConfigType("yaml")
	v.AddConfigPath("config")
	v.SetConfigName("config")
	if err := v.ReadInConfig(); err != nil {
		v.SetConfigName("config.example")
		if err2 := v.ReadInConfig(); err2 != nil {
			return Config{}, fmt.Errorf("读取配置: %w", err)
		}
	}
	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return Config{}, fmt.Errorf("解析配置: %w", err)
	}
	if cfg.Server.Port == 0 {
		cfg.Server.Port = 18160
	}
	if strings.TrimSpace(cfg.Redis.Prefix) == "" {
		cfg.Redis.Prefix = "studio:"
	}
	current = &cfg
	return cfg, nil
}

// GetConfig 返回已加载的配置。未调用 Load 时 panic，避免带着零值把请求打到错误的库。
func GetConfig() Config {
	if current == nil {
		panic("config.Load 尚未调用")
	}
	return *current
}
