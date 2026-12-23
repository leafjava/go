# 第43课：后台 JWT 放在 pkg，解析放在 internal

> 学习时间：3小时 | 难度：⭐⭐⭐

## 本课目标

- `POST /admin/api/login` 签发 token
- 需要登录的路由单独一组，挂上中间件
- `pkg` 不 import `internal`，所以校验函数由入口注入

## 分三次做，每次约 40 分钟

在 PowerShell 进入 `D:\webProject\go\studio-mine`。后续课程也从这里运行 Go 命令。先看 [自己的入口](../studio-mine/cmd/server/main.go)，再按下面的顺序打开参考代码。参考项目已经写到第 50 课，只取当前用到的函数。

1. **签发和解析**。安装第 2 节的依赖。在 [auth.go](../studio/internal/service/admin/auth.go) 找到 Claims、Sign、Parse 和字段转换函数。先写这部分和 [对应测试](../studio/internal/service/admin/auth_test.go)，暂时跳过 Login。运行 `go test ./internal/service/admin -count=1 -v`。能从签发的 token 读回同一个用户 ID，就可以休息。
2. **让账号能登录**。按 [管理员仓储](../studio/internal/repository/admin/manager_repository.go) 实现 FindByUsername 和 Create，再补 Login。参考 [种子命令](../studio/cmd/server/seed.go) 新建同名文件，在 dispatch 增加 `case "seed-admin": return runSeedAdmin()`。确认连接本地 studio 练习库，连续运行两次种子命令，第二次应提示已存在。
3. **保护一个接口**。依次写 [通用中间件](../studio/pkg/ginmw/admin_auth.go)、[适配器](../studio/internal/middleware/admin/auth.go)、[后台 Handler](../studio/internal/handler/admin/handler.go)。Handler 只接 managers、响应方法、Login、Me 和 loginReq。settings、UpdateSetting 留到第 45 课。把后台 Register 改成接收 Handler，在 serve 中同步改成 `adminrouter.Register(r, adminhandler.NewHandler())`，导入别名 adminhandler 指向 studio/internal/handler/admin。

合上代码说一遍，登录时谁校验密码，访问 me 时谁校验 token，谁把用户名放进响应？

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
go get github.com/golang-jwt/jwt/v5
go get golang.org/x/crypto/bcrypt
```

`internal/service/admin/auth.go`：

- `Login` 按用户名查 `sq_managers`。没有这个人或密码不对，都返回同一个 `ErrBadLogin`。客户端看不出是哪一个错了。
- `Sign` 用 HS256，载荷里放 `uid`、`username`、`role_id`、`exp`（24 小时）。
- `Parse` 拒绝非 HS256 的算法。只检查签名、不检查算法，是这类库最常见的误用。

`Sign` 和 `Parse` 的密钥由参数传入，不要在函数里读全局配置。单测就可以不加载 yaml。成品的 `auth_test.go` 覆盖三件事：正常解析、篡改后的字符串失败、过期失败。

在 serve 启动前检查本地 jwt.secret，使用独立生成的随机密钥，至少 32 字节。示例配置中的公开值仅用于说明格式。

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

另开 PowerShell 窗口执行以下请求。

```powershell
$base = 'http://127.0.0.1:18160'
curl.exe -i "$base/admin/api/me"
$body = @{username='admin'; password='admin123'} | ConvertTo-Json
$login = Invoke-RestMethod "$base/admin/api/login" -Method Post -ContentType 'application/json' -Body $body
if ($login.status -ne 1 -or !$login.data.token) { throw $login.msg }
$headers = @{Authorization="Bearer $($login.data.token)"}
Invoke-RestMethod "$base/admin/api/me" -Headers $headers | ConvertTo-Json
```

第一次应看到 HTTP 200、业务 status 为 0。最后一次应看到 `username` 为 `admin`。再把密码改错试一次，`msg` 不要出现「用户不存在」或「密码错误」这种能区分原因的句子。

## 作业

保留算法校验。用测试密钥签发一枚 HS384 测试 token，断言仅接受 HS256 的 Parse 返回错误。运行 `go test ./internal/service/admin -count=1 -v`。解释签名错误、算法不符、过期三种失败的区别。

## 检查点

- 无 token 访问 `/admin/api/me` 失败，HTTP 仍是 200
- 登录接口本身不要求 token
- `pkg/ginmw` 的 import 里没有 `studio/internal`

## 下一课

[第44课：配置进内存](./day44-setting.md)
