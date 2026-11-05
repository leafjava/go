# 第45课：写完必须 Invalidate

> 学习时间：2小时 | 难度：⭐⭐⭐

## 本课目标

- 登录后的接口可以改 `sq_setting`
- 写入成功后立刻重新加载内存
- 没登录时这个接口失败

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

先不带 token：

```powershell
curl.exe -X PUT http://127.0.0.1:18160/admin/api/settings -H "Content-Type: application/json" -d "{\"var_name\":\"site_name\",\"value\":\"新站名\"}"
```

应失败。登录拿到 token 后再 PUT。然后立刻：

```powershell
curl.exe http://127.0.0.1:18160/api/site/config
```

站名应是「新站名」，中间没有重启进程。

再把值改回 `Studio`，避免后面页面课的截图和说明对不上。

## 作业

把 `Invalidate` 那一行注释掉，重复上面的 PUT 和 GET。GET 应仍是旧值。把这个现象用一句话写进 `UpdateSetting` 旁边的注释，然后恢复那一行，再请求一次确认新值出现。

## 检查点

- 未登录的 PUT 失败
- 登录后的 PUT 不需要重启就能被公开接口看见
- 注释掉 `Invalidate` 时，公开接口仍是旧值

## 下一课

[第46课：回到真仓库走一遍](./day46-read-dx111.md)
