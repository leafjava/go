# 第51课：按同一条链路加公告

> 学习时间：4小时 | 难度：⭐⭐⭐⭐
> 成品 `studio/` 里没有这一课的代码。菜单、文章、配置是可以看的样板。

## 本课目标

不看新的讲解，自己加一块「公告」：

- 表 `sq_notice`，列至少有 `id`、`text`、`status`
- 迁移文件 `002_notice.up.sql`，插入一条启用的公告
- 模型、仓储、service、`GET /api/site/notices`
- 首页模板多一行公告文字
- 缺表时接口是空数组，不是 500

## 分三次交作业，每次只验证一件事

1. **先让数据库有数据**。参考 [初始迁移](../studio-mine/database/migrations/001_init.up.sql)，用新文件加一条启用、一条停用的公告。给种子记录固定主键，重复执行时避免重复插入。在 studio 练习库迁移后，用 `SELECT id, text, status FROM sq_notice ORDER BY id;` 核对两行。重启网站，让表目录包含新表。
2. **再让接口只返回启用项**。照菜单走完仓储、服务、Handler 和路由。记得在 Handler 构造函数初始化公告仓储。先不加缓存，用下方命令确认只出现启用项。若返回空数组，先查当前库、目录刷新和 status。
3. **最后接缓存和首页**。给首页数据增加 Notices，模板用 `{{range .Notices}}{{.Text}}{{end}}`。用包含尖括号的普通文本检验转义。切空库前使用独立的练习 Redis 前缀，防止读到原库缓存。恢复时同时还原 DSN 和前缀并重启。

验收时讲清楚：有表但没有启用公告，与完全缺表，哪一种会执行公告查询？

## 按这个顺序写

和菜单同一条，不要换顺序：

1. SQL。注释里不要写分号。`migrate up` 之后 `status` 能看见两个文件。
2. `model.Notice`，`TableName` 返回 `sq_notice`。不要用 `gorm.Model`。
3. `NoticeRepository.ListEnabled`。先 `HasTable`。只查 `status = 1`。错误包一层。
4. service 函数只做字段裁剪，返回 `text`。缓存键用 `site:notices`，TTL 沿用 30 秒。
5. handler 的 `SiteNotices`，失败文案固定，不返回 SQL。
6. 路由挂在 `/api` 组，不要挂进后台登录组。
7. 首页数据里加公告。模板用普通 `{{.Text}}`，不要用 `template.HTML`。公告不需要渲染后台 HTML。

## 验收

```powershell
go test ./...
go run ./cmd/server migrate up
go run ./cmd/server
```

另开终端发请求。

```powershell
curl.exe http://127.0.0.1:18160/api/site/notices
```

浏览器首页能看到那条公告。

再做一个缺表实验：在一个空库上启动（不要删 `studio` 里已经有的表，换 DSN 指向空库，并且不要在空库上执行迁移）。`/api/site/notices` 是 `"data":[]`，`status` 为 1。实验完把 DSN 指回 `studio`。

## 做完再问自己的三句

1. 查询出现在哪个文件？handler 里搜 `sq_notice` 应该没有结果。
2. 公告如果写进了文章列表的缓存结构，改公告会不会要等文章缓存过期？应该不会。两个键要分开。
3. 首页用 `template.HTML` 输出公告时，谁可以往页面里塞脚本？所以这里保持转义。

## 下一课

[第52课：回到仓库能改什么](./day52-map.md)
