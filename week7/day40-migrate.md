# 第40课：迁移是子命令，不是启动的副作用

> 学习时间：3小时 | 难度：⭐⭐⭐

## 本课目标

- 用 SQL 文件建表，不用 `AutoMigrate`
- `go run ./cmd/server` 只开网站
- `go run ./cmd/server migrate up` 才执行 SQL
- 连到名为 `dx111` 的库时拒绝继续

## 这课在 dx111 的哪

`cmd/server/main.go` 开头先看第一个参数。`migrate`、`worker`、`pushtask` 这些执行完就退出，不会监听端口。迁移实现在 `internal/datasource/migrate.go`。色花堂那套库不要随便 `migrate up`。练习库是 `studio`，可以迁。

## 1. SQL

`database/migrations/001_init.up.sql` 建四张表，并插入一行菜单、一行文章、一行 `site_name`。成品里的这个文件可以直接作为内容。写的时候守住一条：语句用分号隔开，注释和字符串里不要再写分号。执行器就是按分号切的，切错会把半句 SQL 送进数据库。

管理员先不要写进 SQL。密码哈希放在第 43 课的 `seed-admin` 里用 bcrypt 生成。

## 2. 执行器

`internal/datasource/migrate.go` 做三件事：

1. 自己建 `schema_migrations(name, applied_at)`，不把这张表写进业务迁移，避免「还没有账本就想记账」。
2. 按文件名排序，只跑还没记过的 `*.up.sql`。
3. `splitSQL` 按分号切开，丢掉空白段。

给 `splitSQL` 写一个不连数据库的测试：`"SELECT 1;\n\nSELECT 2;\n"` 得到两段。成品的 `migrate_test.go` 就是这个测试。

`Up` 和 `Status` 的第一个参数是 `context.Context`，查询用 `db.WithContext(ctx)`。

## 3. 入口改成先分发命令

从这一课起，`cmd/server` 向成品看齐。成品把入口拆成 `boot.go`、`http.go`、`migrate_cmd.go`。你也可以先挤在一个 `main.go` 里，但函数职责要相同：

```text
main
  有参数 -> migrate | 以后还有 seed-admin、worker
  没参数 -> 加载配置、连库、开 HTTP
```

连上库之后立刻查当前库名：

```go
var name string
if err := db.Raw("SELECT DATABASE()").Scan(&name).Error; err != nil {
    return nil, fmt.Errorf("读取当前库名: %w", err)
}
if strings.EqualFold(name, "dx111") {
    return nil, fmt.Errorf("拒绝连接 dx111 库，练习请使用 studio")
}
```

这不是 dx111 生产代码里的逻辑。这是练习的护栏。

`migrate` 只加载配置和数据库，不要预热 `sq_setting`。表还没建时预热会失败，迁移就跑不起来。

安装驱动：

```powershell
go get gorm.io/gorm@v1.25.12
go get gorm.io/driver/mysql@v1.5.7
```

## 4. 跑通

确认 `config.yaml` 的库名是 `studio`，然后在模块根：

```powershell
go run ./cmd/server migrate status
go run ./cmd/server migrate up
go run ./cmd/server migrate status
go run ./cmd/server migrate up
```

第一次 `status` 在账本表还不存在时会失败，这可以接受。你也可以让 `status` 在表不存在时打印「还没有执行过迁移」。成品是后一种。

`up` 跑两次，第二次不应再插入菜单。用数据库客户端看 `sq_menu` 只有一行。如果有两行，说明账本没挡住重复执行。

然后启动网站，确认 `/health` 仍在，并且日志里没有执行 `CREATE TABLE`。启动路径里搜不到 `datasource.Up` 的调用。

## 作业

把 DSN 临时改成一个不存在的库名，启动，确认失败发生在监听端口之前。改回 `studio`。不要改成 `dx111` 来做这个实验，除非你只是想看那句拒绝文案，并且确认没有执行 `up`。

## 检查点

- 建表只发生在 `migrate up`
- 第二次 `up` 不重复插入
- 当前库名是 `dx111` 时进程退出

## 下一课

[第41课：仓储](./day41-repository.md)
