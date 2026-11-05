# 第38课：分层怎么接线

> 学习时间：2–3小时 | 难度：⭐⭐⭐

## 本课目标

- 请求穿过路由、handler、service，而不是在路由闭包里写完
- handler 只取参数、调下一层、写响应
- 构造函数返回接口。今天 service 先返回空列表，第 41 课再把它接到数据库

## 这课在 dx111 的哪

`GET /api/site/menus` 的真实顺序：

1. `internal/router/web` 挂上 `/api`
2. `internal/handler/api/site.go` 的 `SiteMenus`
3. `internal/service/api/sidebar.go` 的 `BuildSidebar`
4. 仓储再去查 `sq_menu`

今天做到第 3 步。第 4 步要等表。

依赖只能向下：

```text
cmd/server
  -> router
    -> handler      不写 SQL，不 import gorm
      -> service    不 import handler
        -> repository
          -> model、datasource

pkg 谁都能用，pkg 不能 import internal
```

第 9 课的 controller 在这里叫 handler，业务类叫 service，数据库访问叫 repository，表结构叫 model。

## 1. 一个还没接数据库的 service

`internal/service/api/sidebar.go`：

```go
package api

import "context"

type MenuItem struct {
    Name string `json:"name"`
    URL  string `json:"url"`
}

type MenuReader interface {
    All(ctx context.Context) ([]MenuItem, error)
}

func BuildSidebar(ctx context.Context, menus MenuReader) ([]MenuItem, error) {
    return menus.All(ctx)
}
```

接口放在使用它的这一侧。今天的实现可以是一个返回空切片的假对象，第 41 课换成仓储，handler 和路由都不用改。

空切片用 `[]MenuItem{}`，不要 `return nil, nil`。`nil` 切片进 JSON 会变成 `null`，第 37 课刚把这件事堵上。

## 2. handler

`internal/handler/api/site.go`：

```go
package api

import (
    "github.com/gin-gonic/gin"
    "go.uber.org/zap"

    "studio/internal/logger"
    apisvc "studio/internal/service/api"
    "studio/pkg/response"
)

type Handler struct {
    menus apisvc.MenuReader
}

func NewHandler(menus apisvc.MenuReader) *Handler {
    return &Handler{menus: menus}
}

func (h *Handler) writeOK(c *gin.Context, data any) {
    response.Success(c, data)
}

func (h *Handler) writeFail(c *gin.Context, msg string) {
    response.Error(c, 0, msg)
}

func (h *Handler) SiteMenus(c *gin.Context) {
    items, err := apisvc.BuildSidebar(c.Request.Context(), h.menus)
    if err != nil {
        logger.L().Error("菜单加载失败", zap.Error(err))
        h.writeFail(c, "菜单加载失败")
        return
    }
    h.writeOK(c, items)
}
```

注意三件事：

- 第一个业务参数是 `c.Request.Context()`，不是自己 `context.Background()`。取消请求时，后面的查询要能停。
- 失败只给客户端一句固定的话。SQL 错误写进日志，不写进 `msg`。
- handler 的方法接收者是指针 `*Handler`，和第 5 课一样。Gin 传进来的也是 `*gin.Context`。

## 3. 假的读取器先放在 cmd 里

等仓储出现之前，`main` 里写一个只活在入口的实现：

```go
type emptyMenus struct{}

func (emptyMenus) All(ctx context.Context) ([]apisvc.MenuItem, error) {
    return []apisvc.MenuItem{}, nil
}
```

web 路由改成接收 handler：

```go
func Register(r *gin.Engine, apiH *api.Handler) {
    r.Group("/api").GET("/site/menus", apiH.SiteMenus)
}
```

`main` 里 `webrouter.Register(r, apihandler.NewHandler(emptyMenus{}))`。

admin 和 transfer 的探活先留着。它们提醒你这个进程不止前台。

## 4. 跑通

```powershell
go run ./cmd/server
curl.exe http://127.0.0.1:18160/api/site/menus
```

应看到 `"status":1` 和 `"data":[]`。

再临时让 `All` 返回 `fmt.Errorf("查询菜单: 练习错误")`。响应里的 `msg` 应是「菜单加载失败」，不能出现「练习错误」。日志里要有那句练习错误。验证完改回去。

## 作业

用编辑器的「转到定义」，从 `Register` 点到 `SiteMenus`，再点到 `BuildSidebar`，再点到 `All`。这条链上不允许出现 `gorm` 或 SQL 字符串。如果出现了，说明查询写高了一层。

## 检查点

- `/api/site/menus` 不再是路由文件里的闭包
- handler 文件的 import 里没有 `gorm.io`
- 失败响应不带内部错误原文

## 下一课

[第7周：表、迁移、仓储](../week7/README.md)
