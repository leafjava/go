# 第 6 周：一个进程先跑起来

> 前置：第 1–12 课。第 13 课之后的 Web3、第 5 周的对话服务，和这套课平行，不必先做完。
> 每天 2–4 小时。每天的验收写在该课最后，没达到不要往下翻。

## 这周结束时你要能讲清楚的事

dx111 不是「一个 main.go 里写完所有路由」。它是一个进程，按固定顺序挂上三组路由，失败时 HTTP 仍是 200，`data` 不能是 `null`。

这周只建立一个很小的服务，让这三件事眼见为实。数据库从第 7 周才接。

## 两套目录

| 目录 | 用途 |
| --- | --- |
| `D:\webProject\go\studio-mine` | 你自己写。从第 35 课开始建 |
| `D:\webProject\go\studio` | 第 9 周结束时的整棵树。这周的代码都在课文里，先不要对照成品 |

不要在 `D:\webProject\work\xn_dx111` 里做练习，也不要把练习库指到 `dx111`。

## 四天

| 课 | 文件 | 做完能看到什么 |
| --- | --- | --- |
| 35 | [目录和三条路由](./day35-layout.md) | `/health` 和三条域都有响应 |
| 36 | [配置和日志](./day36-config-log.md) | 端口从 yaml 读出来，启动有日志 |
| 37 | [统一响应](./day37-response.md) | 失败也是 HTTP 200，`data` 是 `[]` |
| 38 | [分层怎么接线](./day38-layers.md) | 菜单接口穿过 handler → service，而不是在路由里查数据 |

## 和真仓库的对应

读项目时用的说明在 `D:\webProject\work\doc_xn_dx111`。这周先记住这份表，细节到第 46 课再跟着点「转到定义」。

| 练习里 | dx111 |
| --- | --- |
| `cmd/server` | `cmd/server/main.go` |
| 后台路由 | `internal/router/admin` |
| 对接外部系统 | `internal/router/transfer` |
| 前台路由，最后注册 | `internal/router/web` |
| `pkg/response` | `pkg/response` |
| 配置 | `internal/config` |
| 启动日志 | `internal/logger` |
