# 第44课：动态配置进内存

> 学习时间：2–3小时 | 难度：⭐⭐⭐

## 本课目标

- 启动时把 `sq_setting` 里 `status=yes` 的行读进内存
- 业务用 `setting.Setting("site_name", "Studio")` 读取
- handler 和 service 里不出现 `SELECT ... sq_setting`

## 先把三次读数记在纸上（30 分钟）

1. 打开 [配置包](../studio/pkg/setting/setting.go) 和 [测试](../studio/pkg/setting/setting_test.go)。先写读取和默认值测试，再写 Init、Invalidate。用假加载函数返回 site_name = 学习站，默认值传“未设置”。预期第一次读到“未设置”，刷新后读到“学习站”。
2. 让第二次加载返回错误。检查 Invalidate 把错误交给调用方，旧值仍为“学习站”。想想为什么要先加载成功再替换快照。运行 `go test ./pkg/setting -count=1 -v`。
3. 接入 [仓储](../studio/internal/repository/admin/setting_repository.go)，今天只写 LoadEnabled 和构造函数。将下文预热逻辑放在 serve 的 bootDB 成功之后、注册路由之前。给 API Handler 增加 SiteConfig，在 /api 组注册 `g.GET("/site/config", apiH.SiteConfig)`。

**容易误判的地方**　数据库种子值和默认值都叫 Studio。临时把默认值改成“未设置”，重启再查，仍能读到 Studio 才能证明加载成功。验证后恢复默认值。

## 这课在 dx111 的哪

`pkg/setting/setting.go`。真仓库用原子指针换整张 map，过期时用 singleflight 保证只有一个 goroutine 打数据库。练习先做成：启动时加载一次，写操作时整表再加载一次。读路径不加锁，因为换的是整张 map 的指针，读的人要么看见旧的，要么看见新的，不会看见写了一半的 map。

## 1. pkg 不能自己去查表

`pkg/setting` 如果 import 仓储，就违反了「pkg 不依赖 internal」。所以由 `cmd` 把加载函数注入进来：

```go
setting.Init(func(ctx context.Context) (map[string]string, error) {
    return repoadmin.NewSettingRepository().LoadEnabled(ctx)
})
if err := setting.Invalidate(context.Background()); err != nil {
    return fmt.Errorf("预热动态配置: %w", err)
}
```

`migrate` 子命令不要调用这段。表可能还没有。`serve` 要调用。没预热就听端口的话，站名会一直是默认值，而且没有错误。

`LoadEnabled` 放在仓储：没表就返回空 map；有表就 `Where("status = ?", "yes")`。

## 2. 读取

```go
func Setting(key, def string) string
```

快照是 nil、键不存在、或值是空字符串时，返回 `def`。不要在这个函数里查数据库。它会被页面渲染频繁调用。

给两件事写测试，都不连数据库：

- 一个从没写入的键返回默认值
- `Init` 一个固定的 map，`Invalidate` 之后 `Setting` 读到新值

## 3. 用在一个地方

详情或列表的 service 先不要为了这课大改。加一个只给首页用的函数，返回站名和菜单、文章。站名来自 `setting.Setting`，不要来自 handler 里的 SQL。

这课可以还没有 HTML。用一个临时的 `GET /api/site/config` 把站名放进 JSON，证明内存里有值：

```go
response.Success(c, gin.H{"site_name": setting.Setting("site_name", "Studio")})
```

这行允许出现在 handler 里，因为它没有查表。第 45 课改完数据库之后，这个接口应跟着变，并且中间没有重启。

## 4. 跑通

```powershell
go test ./pkg/setting
go run ./cmd/server
curl.exe http://127.0.0.1:18160/api/site/config
```

`site_name` 应是迁移插入的 `Studio`。把数据库里的值改成别的，不重启再请求一次，应仍然是 `Studio`。这不是 bug，这就是这课的边界：内存还不知道库变了。下一课专门处理它。改完把数据库改回 `Studio`，重启一次让内存跟上。

## 作业

在项目里搜索 `sq_setting`。允许出现的位置只有模型、仓储、迁移 SQL。handler、service、模板里如果出现这张表的名字，就挪走。

## 检查点

- `go test ./pkg/setting` 通过
- `/api/site/config` 的站名来自启动时加载的表
- 不重启时，手工改库不会反映到接口上

## 下一课

[第45课：写完立刻失效](./day45-admin-write.md)
