# 第46课：带着自己的代码去读 dx111

> 学习时间：3小时 | 难度：⭐⭐⭐
> 今天不写新功能。打开 `D:\webProject\work\xn_dx111` 和 `D:\webProject\work\doc_xn_dx111\从课程走到项目.md`。

## 本课目标

- 用「转到定义」走通 `GET /api/site/menus`
- 每一步都能指回你 `studio-mine` 里的同一种文件
- 知道哪些目录今天仍然不要进

## 先在自己的项目走一遍（20 分钟）

1. 从 [前台路由](../studio-mine/internal/router/web/router.go) 找到菜单，按 F12 走到 SiteMenus、BuildSidebar、All。遇到接口声明时用“转到实现”，或搜索 `func (r *menuRepository) All`。
2. 给每一层写一句“接收什么，返回什么”。圈出缺表时提前返回的位置。再找出把空切片写成 JSON 的地方。
3. 回到后台路由，从 me 倒推到 RequireLogin。预测未登录时 Me 会执行几次，再看 Abort 所在分支。

没有 dx111 源码时，用 [参考前台路由](../studio/internal/router/web/router.go) 和 [参考后台路由](../studio/internal/router/admin/router.go) 完成对照。交一张四列表，列名为 URL、入口函数、首次访问数据库的位置、失败时的响应。

## 怎么走

只点被调用的那个函数，不要把文件从头滑到尾。dx111 的单文件比练习长很多，滑下去会把还没学的缓存、搜索、模板缠在一起。

| 顺序 | dx111 | 你的练习 | 看它是为了确认 |
| --- | --- | --- | --- |
| 1 | `cmd/server/main.go` 的 `main` | `cmd/server` | 先分发子命令，再加载配置、日志、MySQL，然后 `gin.New()`，注册顺序是 admin、transfer、web |
| 2 | `internal/router/web` 里的 `/api` 组 | `internal/router/web` | 路由组上有中间件。练习里前台中间件还很少，先认出 `Group` |
| 3 | `site_router.go` 的 `GET /site/menus` | 你的 `GET /site/menus` | URL 和函数名对得上 |
| 4 | `internal/handler/api/site.go` 的 `SiteMenus` | 你的 `SiteMenus` | 拿 `c.Request.Context()`，失败走 `writeFail` |
| 5 | `internal/service/api/sidebar.go` 的 `BuildSidebar` | 你的 `BuildSidebar` | 组合数据的地方在 service，不在 handler |
| 6 | `internal/model/admin/site_menu.go` | 你的 `model.Menu` | `TableName` 是 `sq_menu` |
| 7 | `site_menu_repository.go` 的 `All` | 你的 `All` | 真仓库这里先读缓存。你只需要看懂：缓存没有时才查库；没表时返回空切片 |

第 7 步里的 `cache.FetchPhp` 是第 48 课的内容。今天知道「没有缓存就查库」即可，不要展开锁和空值缓存。

## 再走一条要登录的

文档第二天的那条：后台改配置。

1. `pkg/ginmw/admin_auth.go` 对照你的同名文件。多出来的字段（TokenHash、过期时间）是 Telegram 二次认证用的，今天跳过。
2. `internal/router/admin/api_router.go` 里找出一组要登录、一组还要角色的路由。你只有「要登录」这一层。
3. 找一个写 `sq_setting` 的后台 handler，确认它写完调用了 `setting.Invalidate`。对照你的 `UpdateSetting`。

## 这些目录今天仍然不要进

| 目录 | 放到什么时候 |
| --- | --- |
| `internal/handler/web` 里成片的页面 | 第 47 课，先只看你自己的模板 |
| `php_*.go`、`php_adapter.go` | 旧地址兼容。主链路走通之后再看 |
| `internal/hotcache`、`pkg/cache` | 第 48 课 |
| `internal/scheduler` | 第 49、50 课 |
| `internal/searchprovider`、`videosync`、`comicsync` | 这套课不覆盖。那是外部搜索和内容同步 |

## 作业

用十行以内写下你刚走过的菜单接口。每行一个函数名，从 `main` 到 `All`。写不出某一步就回到那一步再点一次，不要靠回忆把空档补上。

把这十行留在 `studio-mine` 外面的笔记里即可，不要写进 dx111 仓库。

## 检查点

- 能不看文档说出注册顺序：admin、transfer、web
- 能指出真仓库菜单接口里哪一层在查库
- 没有在 `videosync` 或整页模板里停留

## 下一课

[第9周：页面、缓存、浏览量](../week9/README.md)
