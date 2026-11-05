# 第35课：目录和三条路由

> 学习时间：2小时 | 难度：⭐⭐

## 本课目标

- 用 `cmd/server` 作为唯一入口，而不是在仓库根放一个 `main.go`
- 一个进程挂上三组路由，前台最后注册
- 用 Gin 的 `New`，自己挂恢复和日志，不用 `Default` 把这两件事藏起来

## 这课在 dx111 的哪

`cmd/server/main.go` 先看命令行。没有子命令时才 `gin.New()`，然后按 admin、transfer、web 的顺序 `Register`。web 最后装，因为它会兜住找不到的路径。练习里这周先不装兜底，第 47 课再加。

## 1. 建模块

PowerShell：

```powershell
cd D:\webProject\go
mkdir studio-mine
cd studio-mine
go mod init studio
go get github.com/gin-gonic/gin@v1.10.0
```

模块名是 `studio`，后面的 import 都从 `studio/` 起。目录叫 `studio-mine`，避免和成品目录 `studio` 撞名。

## 2. 三条路由各自一个包

先建空目录：

```powershell
mkdir cmd\server, internal\router\admin, internal\router\transfer, internal\router\web, internal\handler\remote
```

`internal/router/admin/router.go`：

```go
package admin

import "github.com/gin-gonic/gin"

func Register(r *gin.Engine) {
    r.GET("/admin/api/ping", func(c *gin.Context) {
        c.JSON(200, gin.H{"area": "admin"})
    })
}
```

`internal/router/transfer/router.go`：

```go
package transfer

import "github.com/gin-gonic/gin"

func Register(r *gin.Engine) {
    r.GET("/api/remote/ping", func(c *gin.Context) {
        c.JSON(200, gin.H{"area": "transfer"})
    })
}
```

`internal/router/web/router.go`：

```go
package web

import "github.com/gin-gonic/gin"

func Register(r *gin.Engine) {
    r.GET("/api/site/menus", func(c *gin.Context) {
        c.JSON(200, gin.H{"area": "web"})
    })
}
```

路由函数先写在路由文件里。第 38 课会把它们挪进 handler。现在先把「谁挂在哪个前缀」看清楚。

## 3. 入口

`cmd/server/main.go`：

```go
package main

import (
    "net/http"

    "github.com/gin-gonic/gin"

    adminrouter "studio/internal/router/admin"
    transferrouter "studio/internal/router/transfer"
    webrouter "studio/internal/router/web"
)

func main() {
    r := gin.New()
    r.Use(gin.Recovery(), gin.Logger())
    r.GET("/health", func(c *gin.Context) {
        c.JSON(http.StatusOK, gin.H{"status": "ok"})
    })
    adminrouter.Register(r)
    transferrouter.Register(r)
    webrouter.Register(r)
    r.Run(":18160")
}
```

端口用 18160，避开 dx111 本地的 18113。

`gin.New()` 是空引擎。`gin.Default()` 会自动加上 Logger 和 Recovery，真仓库不用它，因为恢复和访问日志要换成自己的实现。练习先用 Gin 自带的两个，挂载顺序和真仓库一样：先恢复，再日志。

## 4. 跑通

在 `studio-mine` 根目录：

```powershell
go run ./cmd/server
```

另开一个终端：

```powershell
curl.exe http://127.0.0.1:18160/health
curl.exe http://127.0.0.1:18160/admin/api/ping
curl.exe http://127.0.0.1:18160/api/remote/ping
curl.exe http://127.0.0.1:18160/api/site/menus
```

PowerShell 里的 `curl` 是 `Invoke-WebRequest` 的别名，所以写 `curl.exe`。

四条都应该有 JSON。注册顺序换一下也能跑，因为路径不重叠。真仓库里 web 必须最后：它会注册「找不到路由」的处理，早注册会把后面的路径一起兜走。

## 作业

把三行 `Register` 的顺序改成 web 在最前，确认四条仍然能打开。然后改回去，并在 `main` 里用一行注释写下为什么要改回去。

## 检查点

- 入口在 `cmd/server`，不在仓库根的 `main.go`
- 用的是 `gin.New()`
- 三组路由分三个包
- 四条 curl 都有响应

## 下一课

[第36课：配置和日志](./day36-config-log.md)
