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

## 1. 删掉第 38 课的临时接口

删除 `emptyMenus`，以及 service 里的 `MenuReader`。菜单从哪读，改由仓储接口表达。接口放在 `internal/repository/admin`，因为那是实现所在的包，也是 dx111 的放法。

`internal/repository/admin/errors.go`：

```go
var ErrNotFound = errors.New("记录不存在")
```

handler 后面用 `errors.Is` 判断它。不要用字符串比较错误。

## 2. 菜单仓储

```go
type MenuRepository interface {
    All(ctx context.Context) ([]model.Menu, error)
}

func NewMenuRepository() MenuRepository { return &menuRepository{} }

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

`HasTable` 第 42 课才把目录真正填上。目录还没加载时它返回 true，所以今天的查询会照常执行。先把调用写上，避免第 42 课再改仓储。

`GetDB()` 在没连接时 panic。这和 `GetConfig()` 同一条规矩：宁肯启动失败，也不要在请求里用一个空连接。

错误用 `fmt.Errorf("查询菜单: %w", err)` 包一层。`%w` 让外层还能 `errors.Is` / `errors.Unwrap`。日志里看得到「查询菜单」这个上下文，客户端仍然只看到「菜单加载失败」。

## 3. 文章仓储

`PostRepository` 两个方法：

- `ListPublished`：`status = 1`，按 `id DESC`，`Limit(20)`。没表就返回空切片。
- `Find`：`id` 加 `status = 1`。`gorm.ErrRecordNotFound` 换成 `ErrNotFound`，其他错误包上文章 id。

`Limit` 是这层就加上的。不要等 handler 想起才限制。公开接口的成本要在仓储里封住。

## 4. service 只做转换

`BuildSidebar` 调 `menus.All`，把 `model.Menu` 收成 `{name, url}`。不要把 `status`、`sort` 原样丢给前端，除非接口需要。

`ListPosts` 同样收成 `id`、`title`、`hot_num`。正文留给详情。

这课先不要包缓存。`studio/internal/service/api/post.go` 是第 48 课之后的样子，今天不要整文件抄它。抄了也能跑（没有 Redis 时缓存会直接查库），但你会跳过「先有一条能工作的查库路径」这一步。

## 5. 接上路由

`NewHandler` 内部自己 `NewMenuRepository()` 和 `NewPostRepository()`。`main` 不再把假对象注进来。dx111 的 `NewHandler` 也是在内部装仓储。

新增：

- `GET /api/posts` → `ListPosts`
- `GET /api/posts/:id` → `GetPost`

`GetPost` 里 id 解析失败就 `writeFail(c, "无效的 ID")`。`errors.Is(err, repoadmin.ErrNotFound)` 时 `writeFail(c, "文章不存在")`。两种失败的 HTTP 状态码都是 200。

## 6. 跑通

```powershell
go run ./cmd/server
curl.exe http://127.0.0.1:18160/api/site/menus
curl.exe http://127.0.0.1:18160/api/posts
curl.exe http://127.0.0.1:18160/api/posts/1
curl.exe http://127.0.0.1:18160/api/posts/99999
```

前三条的 `data` 里有迁移插入的内容。最后一条 `status` 为 0，`data` 为 `[]`。

## 作业

在 `ListPublished` 里把 `Limit(20)` 去掉再加回来。去掉之前先回答：谁能把这个接口打成一次扫全表？加上之后，这个上限挡在哪一层？

## 检查点

- handler 的 import 仍然没有 GORM
- 菜单接口的数据和 `sq_menu` 一致
- 不存在的文章不会变成 HTTP 500

## 下一课

[第42课：缺表就跳过](./day42-hastable.md)
