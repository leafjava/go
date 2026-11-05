# 第 9 周：页面、缓存、回写

> 前置：JSON、登录、动态配置已经在 `studio-mine` 里跑通。
> 这周补上 dx111 前台真正花时间的三块：HTML 模板、热点读缓存、浏览量先记在 Redis 再回写。

## 四天

| 课 | 文件 | 做完能看到什么 |
| --- | --- | --- |
| 47 | [模板页面](./day47-templates.md) | 浏览器打开首页和文章页 |
| 48 | [热点读](./day48-hotcache.md) | 同一条列表在缓存有效期内不再查库 |
| 49 | [浏览量](./day49-views.md) | 刷新文章页，数字增加，但列表缓存里的正文不变 |
| 50 | [worker](./day50-worker.md) | 可以只跑定时任务，不开网站 |

从第 48 课起，`internal/service/api`、`internal/hotcache`、`pkg/cache`、`internal/hotrank`、`internal/scheduler` 与 `D:\webProject\go\studio` 里的同名文件对齐。写完可以用 diff 对一下。第 47 课之前的 service 比成品短，这是故意的。

## 和真仓库的对应

| 练习 | dx111 |
| --- | --- |
| `web/templates/*.tpl` | `web/templates/**/*.tpl` |
| `htmlsafe.Sanitize` | `internal/handler/web/cyber_post.go` 的 `sanitizePostHTML` |
| `hotcache.Fetch` | `internal/hotcache/hotcache.go` |
| `pkg/cache.Fetch` | `pkg/cache/generic.go` 的 `FetchPhp` |
| `hotrank` | `internal/hotrank` |
| `scheduler.Jobs` | `internal/scheduler/registry.go` |
