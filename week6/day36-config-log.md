# 第36课：配置和日志

> 学习时间：2–3小时 | 难度：⭐⭐

## 本课目标

- 端口、以后的数据库地址，放进 yaml，不写死在 `main`
- 没有 `config.yaml` 时回退到 `config.example.yaml`
- `GetConfig()` 在加载之前被调用就 panic，避免带着零值连错库
- 启动过程用 zap 打日志

## 这课在 dx111 的哪

| 练习 | dx111 |
| --- | --- |
| `internal/config/config.go` | `internal/config/config.go` |
| `internal/logger/logger.go` | `internal/logger/logger.go` |
| `config/config.example.yaml` | `config/config.example.yaml` |

真仓库的业务日志在 `pkg/zlog`，带上请求上下文里的字段。启动和没有请求上下文的地方才用 `internal/logger`。练习这周先只用后者。网站进程和 worker 在真仓库里分别写 `app.log`、`worker.log`。练习先打到终端，第 50 课再把进程拆开。

## 1. 安装

在 `studio-mine`：

```powershell
go get github.com/spf13/viper@v1.19.0
go get go.uber.org/zap@v1.27.0
```

## 2. 配置文件

`config/config.example.yaml`：

```yaml
server:
  port: 18160
  mode: debug

database:
  dsn: "root:password@tcp(127.0.0.1:3311)/studio?charset=utf8mb4&parseTime=True&loc=UTC"

redis:
  addr: "127.0.0.1:6379"
  prefix: "studio:"

jwt:
  secret: "studio-dev-secret-please-change-01"

log:
  level: debug

scheduler:
  enabled: true
```

数据库这几行这周还不会用。提前写上，是为了和第 7 周的文件保持同一份。库名写成 `studio`。不要写成 `dx111`。

本地要改账号时，复制成 `config/config.yaml`。加载顺序是：有 `config.yaml` 用它，没有再用 example。`config.yaml` 不要提交。

## 3. 读配置

`internal/config/config.go`：

```go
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

func GetConfig() Config {
    if current == nil {
        panic("config.Load 尚未调用")
    }
    return *current
}
```

三点不要改掉：

1. `AddConfigPath("config")`，所以必须在模块根目录执行 `go run`。在 `cmd/server` 里执行会找不到文件。
2. 先读 `config`，失败再读 `config.example`。
3. `GetConfig` 在 `current == nil` 时 panic。

结构体用 `mapstructure` 标签，不是 `json` 标签。Viper 靠这个把 yaml 填进去。密钥长度这周先不检查。第 43 课启动时会拒绝短于 32 字符的 `jwt.secret`。

## 4. 日志

`internal/logger/logger.go`：

```go
package logger

import (
    "fmt"

    "go.uber.org/zap"
    "go.uber.org/zap/zapcore"
)

var lg *zap.Logger

func Init(level string) error {
    cfg := zap.NewDevelopmentConfig()
    cfg.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
    if level != "debug" {
        cfg.Level = zap.NewAtomicLevelAt(zap.InfoLevel)
    }
    l, err := cfg.Build()
    if err != nil {
        return fmt.Errorf("初始化日志: %w", err)
    }
    lg = l
    return nil
}

func L() *zap.Logger {
    if lg == nil {
        return zap.NewNop()
    }
    return lg
}
```

业务代码用 `logger.L().Info("开始监听", zap.String("addr", addr))` 这种带字段的写法，不要把变量拼进句子里。拼进句子以后没法按字段检索。

## 5. 改入口

`main` 改成：

```go
func main() {
    cfg, err := config.Load()
    if err != nil {
        fmt.Fprintf(os.Stderr, "%v\n", err)
        os.Exit(1)
    }
    if err := logger.Init(cfg.Log.Level); err != nil {
        fmt.Fprintf(os.Stderr, "%v\n", err)
        os.Exit(1)
    }
    logger.L().Info("配置已加载", zap.Int("port", cfg.Server.Port))

    if cfg.Server.Mode == "release" {
        gin.SetMode(gin.ReleaseMode)
    }
    r := gin.New()
    r.Use(gin.Recovery(), gin.Logger())
    r.GET("/health", func(c *gin.Context) {
        c.JSON(http.StatusOK, gin.H{"status": "ok"})
    })
    adminrouter.Register(r)
    transferrouter.Register(r)
    webrouter.Register(r)

    addr := fmt.Sprintf(":%d", cfg.Server.Port)
    logger.L().Info("开始监听", zap.String("addr", addr))
    if err := r.Run(addr); err != nil {
        logger.L().Fatal("监听失败", zap.Error(err))
    }
}
```

`logger.Init` 失败时还没有 logger，所以错误写到 `os.Stderr`。这和真仓库「日志还没起来之前不能靠日志报错」是同一件事。

## 6. 跑通

仍在 `studio-mine` 根目录：

```powershell
go run ./cmd/server
```

终端里应能看到 `port` 为 18160 的日志。再访问一次 `/health`。

然后故意把命令改到错误目录，确认它失败：

```powershell
cd cmd\server
go run .
```

应当报读取配置失败。回到模块根再启动。这个失败值得留着记住：以后「找不到 yaml」几乎都是工作目录错了。

## 作业

把 `server.port` 改成 18161，重启，用新端口访问 `/health`。改完改回 18160，避免和第 7 周的说明对不上。

## 检查点

- 删掉源码里的 `":18160"` 字面量，端口只来自配置
- 没有 `config.yaml` 时 example 能把服务拉起来
- 不在模块根目录启动时，错误出现在连上端口之前

## 下一课

[第37课：统一响应](./day37-response.md)
