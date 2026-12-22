package config

import (
	"fmt"
	"strings"

	"github.com/spf13/viper"
)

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
		Secret string `mapstructure:"addr"`
		Prefix string `mapstructure:"prefix"`
	} `mapstructure:"jwt"`

	Log struct {
		Level string `mapstructure:"level"`
	} `mapstructure:"log"`

	Scheduler struct {
		Enabled bool `mapstructure:"enabled"`
	} `mapstructure:"scheduler"`
}

var current *Config

func Load() (Config, error) {
	v := viper.New()
	v.SetConfigType("yaml")
	v.AddConfigPath("config")
	v.SetConfigName("config")
	if err := v.ReadInConfig(); err != nil {
		v.SetConfigName("config.example")
		if err2 := v.ReadInConfig(); err2 != nil {
			return Config{}, fmt.Errorf("读取配置:%w", err)
		}
	}
	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return Config{}, fmt.Errorf("解析配置:%w", err)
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

func GetConfig() Config {
	if current == nil {
		panic("config.Load 尚未调用")
	}
	return *current
}
