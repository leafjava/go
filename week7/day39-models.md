# 第39课：模型只描述表

> 学习时间：2小时 | 难度：⭐⭐

## 本课目标

- 为菜单、文章、动态配置、管理员各写一个结构体
- `TableName()` 返回物理表名
- 不嵌入 `gorm.Model`

## 这课在 dx111 的哪

`internal/model/admin/site_menu.go`、`video.go`、`setting.go`、`manager.go`。模型文件只有字段和表名。查询不写在这里。

真仓库有两处和「自己建一张理想表」不一样，写模型时就要记住：

- `sq_video` 没有 `status`。已发布是 `progress_status = 3`。
- 练习里的 `sq_post` 是你自己建的，可以用 `status = 1`。真仓库的文章也在 `sq_post`，但列以那套库为准，缺列就跳过，不为了练习去改它。

## 1. 为什么不用 gorm.Model

`gorm.Model` 会带上 `ID`、`CreatedAt`、`UpdatedAt`、`DeletedAt`。带上 `DeletedAt` 之后，GORM 的查询会自动加 `deleted_at IS NULL`。练习表和 dx111 的多数表没有这一列，查询会直接报错。主键和时间列有需要再自己写。

## 2. 四个文件

都在 `internal/model`。字段名用导出形式，列名和 Go 的蛇形不一致时加 `gorm` 标签。

`menu.go`：`sq_menu`。字段 `ID`、`Name`、`URL`（列 `url`）、`Sort`、`Status int8`。

`post.go`：`sq_post`。字段 `Title`、`Body`、`HotNum`（列 `hot_num`）、`Status int8`、`CreatedAt`。在类型注释里写明：这张表的已发布是 `status = 1`；视频表不是这个规则。

`setting.go`：`sq_setting`。字段 `VarName`、`Value`、`Status string`。这张表给第 44 课的内存配置用，业务页面不要自己查它。

`manager.go`：`sq_managers`。`Password` 的 json 标签是 `-`，避免哪天被响应带出去。`RoleID` 列名 `role_id`。

`TableName` 写成值接收者：

```go
func (Menu) TableName() string { return "sq_menu" }
```

值接收者表示不需要实例上的数据。指针接收者也能用，这里没有要改的字段，值接收者更短。

## 3. 跑通

这课没有新的 HTTP 行为。

```powershell
go test ./internal/model
```

没有测试文件时，Go 会编译这个包并提示没有测试。能编译就说明标签和语法没问题。

## 作业

打开 dx111 的 `internal/model/admin/video.go`，找出「已发布」用的是哪一列。把列名写在你的 `post.go` 注释里，和练习表的 `status` 并排放着。以后读视频查询时不会把两个规则混成一个。

## 检查点

- 四个类型都有 `TableName`
- 没有任何一个嵌入 `gorm.Model`
- `Password` 不会进 JSON

## 下一课

[第40课：迁移命令](./day40-migrate.md)
