# 第43课：后台 JWT 放在 pkg，解析放在 internal

> 学习时间：3小时 | 难度：⭐⭐⭐

## 本课目标

- `POST /admin/api/login` 签发 token
- 需要登录的路由单独一组，挂上中间件
- `pkg` 不 import `internal`，所以校验函数由入口注入

## 这课在 dx111 的哪

后台登录看 `pkg/ginmw/admin_auth.go`，不要看前台用户登录。中间件从 `Authorization: Bearer` 取出 token，解析失败就 `Abort`，响应仍走统一的失败 JSON。

真仓库还有角色权限、IP 白名单、Telegram 二次认证。这课只做「登录过没有」。角色字段先放进 token，第 10 周的作业可以拿它做一道拒绝。

## 1. 为什么要抄一遍字段

`pkg/ginmw` 不能 import `internal/service`。service 里的 `Claims` 和中间件里的 `AdminClaims` 是两个类型，字段一样。中间件适配器负责抄：

```text
token 字符串
  -> service.Parse 得到 Claims
  -> 抄成 ginmw.AdminClaims
  -> 放进 Gin 的上下文
```

真仓库这段抄写在 `internal/middleware/admin/adapter.go`。练习放在 `internal/middleware/admin/auth.go` 的 `RequireLogin`。

## 2. 签发

安装：

```powershell
go get github.com/golang-jwt/jwt/v5@v5.2.1
go get golang.org/x/crypto@v0.31.0
```

`internal/service/admin/auth.go`：

- `Login` 按用户名查 `sq_managers`。没有这个人或密码不对，都返回同一个 `ErrBadLogin`。客户端看不出是哪一个错了。
- `Sign` 用 HS256，载荷里放 `uid`、`username`、`role_id`、`exp`（24 小时）。
- `Parse` 拒绝非 HS256 的算法。只检查签名、不检查算法，是这类库最常见的误用。

`Sign` 和 `Parse` 的密钥由参数传入，不要在函数里读全局配置。单测就可以不加载 yaml。成品的 `auth_test.go` 覆盖三件事：正常解析、篡改后的字符串失败、过期失败。

启动时如果 `jwt.secret` 短于 32 个字符，直接退出。example 里那条密钥刚好够长。

## 3. 种子账号

`go run ./cmd/server seed-admin`：

- 已经有 `admin` 就打印「管理员已存在」并退出
- 没有就用 bcrypt 把 `admin123` 写进 `sq_managers`

这是本地练习口令。不要把它写进 dx111 的库，也不要拿到别的环境用。

## 4. 路由分成两组

```go
pub := r.Group("/admin/api")
pub.POST("/login", h.Login)

priv := r.Group("/admin/api")
priv.Use(adminmw.RequireLogin())
priv.GET("/me", h.Me)
```

两组前缀相同没有关系。中间件只挂在第二组。如果挂到 `Engine` 上，登录接口也会要求 token。

`RequireLogin` 失败时调用 `c.Abort()`。不 Abort 的话，后面的 handler 还会执行。

## 5. 跑通

```powershell
go run ./cmd/server seed-admin
go run ./cmd/server
```

```powershell
curl.exe http://127.0.0.1:18160/admin/api/me
curl.exe -X POST http://127.0.0.1:18160/admin/api/login -H "Content-Type: application/json" -d "{\"username\":\"admin\",\"password\":\"admin123\"}"
```

第一条 `status` 为 0。第二条的 `data.token` 复制下来：

```powershell
curl.exe http://127.0.0.1:18160/admin/api/me -H "Authorization: Bearer 这里换成token"
```

应看到 `username` 为 `admin`。再把密码改错试一次，`msg` 不要出现「用户不存在」或「密码错误」这种能区分原因的句子。

## 作业

`go test ./internal/service/admin`。然后把 `Parse` 里检查算法的那一行临时删掉，看测试还在不在。改回去。你要能说出删掉之后危险在哪里：调用方可以自己选一个不需要你的密钥的算法。

## 检查点

- 无 token 访问 `/admin/api/me` 失败，HTTP 仍是 200
- 登录接口本身不要求 token
- `pkg/ginmw` 的 import 里没有 `studio/internal`

## 下一课

[第44课：配置进内存](./day44-setting.md)
