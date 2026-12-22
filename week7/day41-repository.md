# 第41课：仓储查库，service 组合

> 学习时间：3小时 | 难度：⭐⭐⭐

## 本课目标

- 用仓储替换第 38 课的假 `MenuReader`
- handler 仍然不出现 SQL
- `GET /api/site/menus` 返回「首页」
- `GET /api/posts` 返回「第一篇」

## 这课在 dx111 的哪

`internal/repository/admin/site_menu_repository.go` 的 `All` 会先看缓存。今天只写 `All` 里面真正查库的那一段。缓存是第 48 课的事。

构造函数返回接口：`NewMenuRepository() MenuRepository`。调用方拿不到具体结构体，也就不能把 `*gorm.DB` 从仓储里掏出去。

请求顺序变成：

```text
router -> handler -> service -> repository -> MySQL
```

## 1. 删掉第 38 课的临时接口

删除 `cmd/server/main.go` 里的 `emptyMenus`，以及 `internal/service/api/sidebar.go` 里的 `MenuReader`。菜单从哪读，改由仓储接口表达。接口放在 `internal/repository/admin`，因为那是实现所在的包，也是 dx111 的放法。

先建目录：

```powershell
mkdir internal\repository\admin
```

`internal/repository/admin/errors.go`：

```go
package admin

import "errors"

// ErrNotFound 表示按主键或唯一键没有查到行。handler 用 errors.Is 判断。
var ErrNotFound = errors.New("记录不存在")
```

handler 后面用 `errors.Is` 判断它。不要用字符串比较错误。

`HasTable` 第 42 课才把目录真正填上。今天先放一个占位，目录还没加载时返回 true，查询会照常执行。先把调用写上，避免第 42 课再改仓储。

`internal/datasource/tables.go`：

```go
package datasource

// HasTable 报告表是否存在。第 42 课才加载目录；目录未加载时返回 true，查询照常执行。
func HasTable(name string) bool {
    _ = name
    return true
}
```

## 2. 菜单仓储

`internal/repository/admin/menu_repository.go`：

```go
package admin

import (
    "context"
    "fmt"

    "studio/internal/datasource"
    "studio/internal/model"
)

// MenuRepository 读取前台菜单。
type MenuRepository interface {
    All(ctx context.Context) ([]model.Menu, error)
}

type menuRepository struct{}

// NewMenuRepository 返回接口，调用方不依赖具体结构体。
func NewMenuRepository() MenuRepository {
    return &menuRepository{}
}

// All 返回启用的菜单。表不存在时返回空切片，不返回 500。
func (r *menuRepository) All(ctx context.Context) ([]model.Menu, error) {
    if !datasource.HasTable(model.Menu{}.TableName()) {
        return []model.Menu{}, nil
    }
    var rows []model.Menu
    err := datasource.GetDB().WithContext(ctx).
        Where("status = ?", 1).
        Order("sort ASC, id ASC").
        Find(&rows).Error
    if err != nil {
        return nil, fmt.Errorf("查询菜单: %w", err)
    }
    if rows == nil {
        rows = []model.Menu{}
    }
    return rows, nil
}
```

`GetDB()` 在没连接时 panic。这和 `GetConfig()` 同一条规矩：宁肯启动失败，也不要在请求里用一个空连接。

错误用 `fmt.Errorf("查询菜单: %w", err)` 包一层。`%w` 让外层还能 `errors.Is` / `errors.Unwrap`。日志里看得到「查询菜单」这个上下文，客户端仍然只看到「菜单加载失败」。

## 3. 文章仓储

`PostRepository` 两个方法：

- `ListPublished`：`status = 1`，按 `id DESC`，`Limit(20)`。没表就返回空切片。
- `Find`：`id` 加 `status = 1`。`gorm.ErrRecordNotFound` 换成 `ErrNotFound`，其他错误包上文章 id。

`Limit` 是这层就加上的。不要等 handler 想起才限制。公开接口的成本要在仓储里封住。

`internal/repository/admin/post_repository.go`：

```go
package admin

import (
    "context"
    "errors"
    "fmt"

    "gorm.io/gorm"

    "studio/internal/datasource"
    "studio/internal/model"
)

// PostRepository 读取已发布文章。
type PostRepository interface {
    ListPublished(ctx context.Context) ([]model.Post, error)
    Find(ctx context.Context, id int64) (model.Post, error)
}

type postRepository struct{}

// NewPostRepository 返回接口。
func NewPostRepository() PostRepository {
    return &postRepository{}
}

// ListPublished 返回已发布文章，最多 20 条。
func (r *postRepository) ListPublished(ctx context.Context) ([]model.Post, error) {
    if !datasource.HasTable(model.Post{}.TableName()) {
        return []model.Post{}, nil
    }
    var rows []model.Post
    err := datasource.GetDB().WithContext(ctx).
        Where("status = ?", 1).
        Order("id DESC").
        Limit(20).
        Find(&rows).Error
    if err != nil {
        return nil, fmt.Errorf("查询文章: %w", err)
    }
    if rows == nil {
        rows = []model.Post{}
    }
    return rows, nil
}

// Find 按主键读取一篇已发布文章。
func (r *postRepository) Find(ctx context.Context, id int64) (model.Post, error) {
    if !datasource.HasTable(model.Post{}.TableName()) {
        return model.Post{}, ErrNotFound
    }
    var row model.Post
    err := datasource.GetDB().WithContext(ctx).
        Where("id = ? AND status = ?", id, 1).
        First(&row).Error
    if errors.Is(err, gorm.ErrRecordNotFound) {
        return model.Post{}, ErrNotFound
    }
    if err != nil {
        return model.Post{}, fmt.Errorf("查询文章 %d: %w", id, err)
    }
    return row, nil
}
```

## 4. service 只做转换

`BuildSidebar` 调 `menus.All`，把 `model.Menu` 收成 `{name, url}`。不要把 `status`、`sort` 原样丢给前端，除非接口需要。

`ListPosts` 同样收成 `id`、`title`、`hot_num`。正文留给详情。

这课先不要包缓存。`studio/internal/service/api/post.go` 是第 48 课之后的样子，今天不要整文件抄它。抄了也能跑（没有 Redis 时缓存会直接查库），但你会跳过「先有一条能工作的查库路径」这一步。

`internal/service/api/sidebar.go` 整文件换成：

```go
package api

import (
    "context"

    repoadmin "studio/internal/repository/admin"
)

// MenuItem 是前台导航的一条。
type MenuItem struct {
    Name string `json:"name"`
    URL  string `json:"url"`
}

// BuildSidebar 把菜单行收成前台需要的 name 和 url。
func BuildSidebar(ctx context.Context, menus repoadmin.MenuRepository) ([]MenuItem, error) {
    rows, err := menus.All(ctx)
    if err != nil {
        return nil, err
    }
    items := make([]MenuItem, 0, len(rows))
    for _, row := range rows {
        items = append(items, MenuItem{Name: row.Name, URL: row.URL})
    }
    return items, nil
}
```

`internal/service/api/post.go`：

```go
package api

import (
    "context"

    repoadmin "studio/internal/repository/admin"
)

// PostCard 是列表上的一篇文章。正文留给详情。
type PostCard struct {
    ID     int64  `json:"id"`
    Title  string `json:"title"`
    HotNum int    `json:"hot_num"`
}

// PostDetail 是文章详情。
type PostDetail struct {
    PostCard
    Body string `json:"body"`
}

// ListPosts 返回已发布文章列表。
func ListPosts(ctx context.Context, posts repoadmin.PostRepository) ([]PostCard, error) {
    rows, err := posts.ListPublished(ctx)
    if err != nil {
        return nil, err
    }
    cards := make([]PostCard, 0, len(rows))
    for _, row := range rows {
        cards = append(cards, PostCard{ID: row.ID, Title: row.Title, HotNum: row.HotNum})
    }
    return cards, nil
}

// GetPost 返回一篇已发布文章的详情。
func GetPost(ctx context.Context, posts repoadmin.PostRepository, id int64) (PostDetail, error) {
    row, err := posts.Find(ctx, id)
    if err != nil {
        return PostDetail{}, err
    }
    return PostDetail{
        PostCard: PostCard{ID: row.ID, Title: row.Title, HotNum: row.HotNum},
        Body:     row.Body,
    }, nil
}
```

## 5. 接上路由

`NewHandler` 内部自己 `NewMenuRepository()` 和 `NewPostRepository()`。`main` 不再把假对象注进来。dx111 的 `NewHandler` 也是在内部装仓储。

新增：

- `GET /api/posts` → `ListPosts`
- `GET /api/posts/:id` → `GetPost`

`GetPost` 里 id 解析失败就 `writeFail(c, "无效的 ID")`。`errors.Is(err, repoadmin.ErrNotFound)` 时 `writeFail(c, "文章不存在")`。两种失败的 HTTP 状态码都是 200。

`internal/handler/api/site.go` 整文件换成：

```go
package api

import (
    "errors"
    "strconv"

    "github.com/gin-gonic/gin"
    "go.uber.org/zap"

    "studio/internal/logger"
    repoadmin "studio/internal/repository/admin"
    apisvc "studio/internal/service/api"
    "studio/pkg/response"
)

type Handler struct {
    menus repoadmin.MenuRepository
    posts repoadmin.PostRepository
}

func NewHandler() *Handler {
    return &Handler{
        menus: repoadmin.NewMenuRepository(),
        posts: repoadmin.NewPostRepository(),
    }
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

func (h *Handler) ListPosts(c *gin.Context) {
    cards, err := apisvc.ListPosts(c.Request.Context(), h.posts)
    if err != nil {
        logger.L().Error("文章列表失败", zap.Error(err))
        h.writeFail(c, "文章列表失败")
        return
    }
    h.writeOK(c, cards)
}

func (h *Handler) GetPost(c *gin.Context) {
    id, ok := parseID(c)
    if !ok {
        h.writeFail(c, "无效的 ID")
        return
    }
    detail, err := apisvc.GetPost(c.Request.Context(), h.posts, id)
    if errors.Is(err, repoadmin.ErrNotFound) {
        h.writeFail(c, "文章不存在")
        return
    }
    if err != nil {
        logger.L().Error("文章详情失败", zap.Error(err))
        h.writeFail(c, "文章详情失败")
        return
    }
    h.writeOK(c, detail)
}

func parseID(c *gin.Context) (int64, bool) {
    id, err := strconv.ParseInt(c.Param("id"), 10, 64)
    return id, err == nil && id > 0
}
```

`internal/router/web/router.go`：

```go
package web

import (
    "studio/internal/handler/api"

    "github.com/gin-gonic/gin"
)

func Register(r *gin.Engine, apiH *api.Handler) {
    g := r.Group("/api")
    g.GET("/site/menus", apiH.SiteMenus)
    g.GET("/posts", apiH.ListPosts)
    g.GET("/posts/:id", apiH.GetPost)
}
```

`cmd/server/main.go` 里有两处要改：

1. 删掉文件顶部的 `"studio/internal/service/api"`，以及文件末尾的 `emptyMenus`。
2. 注册路由改成：

```go
webrouter.Register(r, apihandler.NewHandler())
```

## 6. 跑通

```powershell
go run ./cmd/server
curl.exe http://127.0.0.1:18160/api/site/menus
curl.exe http://127.0.0.1:18160/api/posts
curl.exe http://127.0.0.1:18160/api/posts/1
curl.exe http://127.0.0.1:18160/api/posts/99999
```

前三条的 `data` 里有迁移插入的内容。最后一条 `status` 为 0，`data` 为 `[]`。

每写完一个文件，合上课文，用自己的话讲三句：这个文件属于哪一层，它调用谁，它不该做什么。

## 作业

在 `ListPublished` 里把 `Limit(20)` 去掉再加回来。去掉之前先回答：谁能把这个接口打成一次扫全表？加上之后，这个上限挡在哪一层？

## 检查点

- handler 的 import 仍然没有 GORM
- 菜单接口的数据和 `sq_menu` 一致
- 不存在的文章不会变成 HTTP 500

## 下一课

[第42课：缺表就跳过](./day42-hastable.md)
