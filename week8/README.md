# 第 8 周：后台登录和动态配置

> 前置：前台菜单和文章已经能从 `studio` 库读出来。
> 这周加上「谁可以改配置」。前台登录先不做。dx111 的前台登录和后台 JWT 不是同一条。

## 四天

| 课 | 文件 | 做完能看到什么 |
| --- | --- | --- |
| 43 | [后台 JWT](./day43-jwt.md) | 没有 token 改不了配置，登录后可以访问 `/admin/api/me` |
| 44 | [配置进内存](./day44-setting.md) | 站名从 `sq_setting` 读，不在请求里查这张表 |
| 45 | [写完立刻失效](./day45-admin-write.md) | 改完 `site_name`，下一次读取就是新值 |
| 46 | [回到真仓库走一遍](./day46-read-dx111.md) | 用你自己的文件对照 dx111 的同一条链路 |

## 和真仓库的对应

| 练习 | dx111 |
| --- | --- |
| `pkg/ginmw/admin_auth.go` | 同路径 |
| `internal/middleware/admin` | 同路径，真仓库的抄写在 `adapter.go` |
| `pkg/setting` | 同路径 |
| 后台改配置 | `internal/handler/admin` 写完调用 `setting.Invalidate()` |
