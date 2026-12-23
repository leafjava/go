# 第52课：现在可以改仓库里的哪一类事

> 学习时间：2–3小时 | 难度：⭐⭐⭐
> 今天仍然不改 `D:\webProject\work\xn_dx111` 的业务，除非你本来就在做那个仓库的任务。这课是一张地图。

## 模拟接到一个需求（30 分钟）

需求是“后台已经改了站名，首页还显示旧值”。先盖住下方对照表，自己排查 10 分钟。

1. 请求 /api/site/config 并刷新首页，记录两处站名。在本地练习库读取 site_name，组成数据库、接口、页面三列记录。
2. 库新、接口旧时，沿 UpdateSetting → Invalidate → LoadEnabled 检查重载日志和请求访问的进程。接口新、页面旧时，检查 Home 传入的 SiteName 和模板字段。
3. 写一段交接说明，包含复现请求、实际结果、下一处要看的函数和修复后的两次复测。没有真实故障时，用第 45 课的重载失败场景口述推演。

面试练习：限时两分钟解释一次配置写入如何影响网页，再说出进程重启后配置从哪里来。

## 你已经会顺着走的需求

下面每一种，在 dx111 里都有和练习相同的目录。改之前先点到对应的那一层，不要从 `main.go` 重新滑一遍。

| 需求 | 先打开 |
| --- | --- |
| 给前台加一个不用登录的 JSON | `internal/router/web` 里的 `/api` 组，然后 handler → service → repository |
| 响应形状不对，前端说 `data` 是 null | `pkg/response` 的失败分支，以及你是不是把 nil 切片传了进去 |
| 后台某个写接口要登录 | `internal/router/admin` 里它挂在哪一组，中间件是不是 `pkg/ginmw` 的后台 JWT |
| 后台改了配置，前台没变 | 那个写操作后面有没有 `setting.Invalidate()`。读的地方是不是 `setting.Setting`，而不是自己查表 |
| 列表改了库却要等一会儿 | `hotcache.Fetch` 的键和 TTL。确认要立刻变的计数没有写进这个键 |
| 页面 404，JSON 却是 200 | 这是两套约定。页面在 `internal/handler/web`，JSON 在 `internal/handler/api` |
| 启动去建表了 | 启动路径里不该有 `migrate up`。迁移只在命令行 |
| 某张表在这套库里不存在 | 仓储先 `HasTable` / `HasColumn`，缺了就空结果或明确的「暂不可用」，不要 `ALTER` |

## 仍然不要独自改的部分

这些目录依赖的表、外部服务或兼容规则，超出了这 18 课：

- `internal/searchprovider`、`internal/searchsync`、`internal/searchcache`
- `internal/videosync`、`internal/comicsync`
- `php_*.go` 和 `php_adapter.go` 里的旧地址
- 播放地址签名、`ImageURL` / `ShareImageURL`
- `deploy/` 里的发布脚本

读它们的时机是：你的任务明确落在那个目录，并且旁边有人能告诉你这套库有没有那张表。没有表就跳过，不要为了对齐另一套源码去建表。

## 建议的下一次阅读

打开 `doc_xn_dx111` 的 README，只读第 2 节「一次请求怎么走」和第 9 节目录。然后选一个你工作里真正要动的接口，按第 46 课的表走一遍。走不通的那一层，就是下一块要补的课，而不是再把第 1 周的语法过一遍。

## 检查点

- 能把「加一个公开 JSON」落到四个目录名：router、handler、service、repository
- 能说出浏览量和文章正文为什么不在同一个缓存键里
- 能说出为什么练习代码拒绝连接名为 `dx111` 的库

## 下一课

[第53课：先看连的是哪个库](../week11/day53-which-database.md)
