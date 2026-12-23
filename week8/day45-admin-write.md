# 第45课：写完必须 Invalidate

> 学习时间：2小时 | 难度：⭐⭐⭐

## 本课目标

- 登录后的接口可以改 `sq_setting`
- 写入成功后立刻重新加载内存
- 没登录时这个接口失败

## 先画出保存的三种结果（15 分钟）

先在 [后台 Handler](../studio/internal/handler/admin/handler.go) 找到 settings 字段和 NewHandler 的初始化，再给第 44 课的仓储接口和实现补 Upsert。在第 43 课的 priv 组加 `priv.PUT("/settings", h.UpdateSetting)`。

| 在哪一步停下 | 数据库 | 当前进程读到的值 | 对外结果 |
| --- | --- | --- | --- |
| 请求缺少 token | 旧值 | 旧值 | 鉴权失败 |
| 写入成功，重载失败 | 新值 | 旧值 | 提示已写入但重载失败 |
| 写入和重载都成功 | 新值 | 新值 | 返回新值 |

先预测每一行，再做第 3 节实验。加一道口述题，另一个已经启动的进程会自动换成新值吗？提示：每个进程有自己的内存。

## 这课在 dx111 的哪

后台保存配置的 handler 写完仓储，接着调用 `setting.Invalidate()`。业务之后所有 `Setting()` 都看见新值。漏掉这一步的表现是：后台提示保存成功，前台要等进程重启才变。

## 1. 仓储的 Upsert

按 `var_name` 唯一键写入。有则更新 `value`，无则插入，`status` 用 `yes`。

GORM 的写法是 `clause.OnConflict`，冲突列 `var_name`，更新列 `value`。不要先 `SELECT` 再决定插入还是更新。两次请求卡在中间会插入两行，然后撞上唯一键。

没这张表时返回错误。这是写操作，不能假装成功。读操作才返回空。

## 2. handler

```go
type settingReq struct {
    VarName string `json:"var_name" binding:"required"`
    Value   string `json:"value" binding:"required"`
}
```

顺序固定：

1. 绑定失败 → 「参数错误」
2. `Upsert`
3. `setting.Invalidate(ctx)`
4. `writeOK`，data 里放回 `setting.Setting` 刚读到的值

第 3 步失败时，库里已经是新值，内存还是旧的。这时要 `writeFail`，并把错误打进日志。不要告诉客户端保存成功。

这个 handler 挂在第 43 课的 `priv` 组上：`PUT /admin/api/settings`。

## 3. 跑通

启动网站。在第二个 PowerShell 窗口先运行 [第 43 课](./day43-jwt.md) 第 5 节的登录请求，在同一窗口继续。下面先验证未登录，再用登录得到的 $headers 写入。只对本地练习站执行。

~~~powershell
$url = "$base/admin/api/settings"
$read = "$base/api/site/config"
$old = (Invoke-RestMethod $read).data.site_name
if (!$old -or $old -eq '新站名') { throw '请先确认原站名，并选用不同的测试值' }
function Set-PracticeSiteName($name, $auth) {
    $json = @{var_name='site_name'; value=$name} | ConvertTo-Json
    Invoke-RestMethod $url -Method Put -Headers $auth -ContentType 'application/json; charset=utf-8' -Body ([Text.Encoding]::UTF8.GetBytes($json))
}
Set-PracticeSiteName '新站名' @{}
Set-PracticeSiteName '新站名' $headers
(Invoke-RestMethod $read).data.site_name
~~~

前两次 status 应依次为 0、1，最后应显示“新站名”。完成观察后在同一窗口恢复并复查。

~~~powershell
Set-PracticeSiteName $old $headers
(Invoke-RestMethod $read).data.site_name
~~~

## 作业

在纸上推演跳过 Invalidate 后 PUT 和 GET 各读到什么。用假加载函数模拟重载失败，断言内存保留旧值。

## 检查点

- 未登录的 PUT 失败
- 登录后的 PUT 不需要重启就能被公开接口看见
- 能解释重载失败时数据库和内存的差异

## 下一课

[第46课：回到真仓库走一遍](./day46-read-dx111.md)
