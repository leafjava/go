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

都在 `internal/model`。字段名用导出形式，列名和 Go 的蛇形不一致时加 `gorm` 标签。标签只是字符串，这课还不用 `go get gorm`。

先建目录：

```powershell
mkdir internal\model
```

`internal/model/menu.go`：`sq_menu`。字段 `ID`、`Name`、`URL`（列 `url`）、`Sort`、`Status int8`。

```go
package model

// Menu 对应 sq_menu，前台导航，不是后台侧栏。
type Menu struct {
    ID     int64  `gorm:"primaryKey" json:"id"`
    Name   string `json:"name"`
    URL    string `gorm:"column:url" json:"url"`
    Sort   int    `json:"sort"`
    Status int8   `json:"status"`
}

func (Menu) TableName() string { return "sq_menu" }
```

`URL` 要写 `column:url`。GORM 默认不会把 `URL` 对到列 `url`。

`internal/model/post.go`：`sq_post`。字段 `ID`、`Title`、`Body`、`HotNum`（列 `hot_num`）、`Status int8`、`CreatedAt`。类型注释里写明：这张表的已发布是 `status = 1`；视频表不是这个规则。

```go
package model

import "time"

// Post 对应练习库的 sq_post。
// 这张表的已发布是 status = 1。视频表不是这个规则。
type Post struct {
    ID        int64     `gorm:"primaryKey" json:"id"`
    Title     string    `json:"title"`
    Body      string    `json:"body"`
    HotNum    int       `gorm:"column:hot_num" json:"hot_num"`
    Status    int8      `json:"status"`
    CreatedAt time.Time `gorm:"column:created_at" json:"created_at"`
}

func (Post) TableName() string { return "sq_post" }
```

`internal/model/setting.go`：`sq_setting`。字段 `ID`、`VarName`、`Value`、`Status string`。这张表给第 44 课的内存配置用，业务页面不要自己查它。

```go
package model

// Setting 对应 sq_setting。业务不要直接查这张表，走 pkg/setting。
type Setting struct {
    ID      int64  `gorm:"primaryKey"`
    VarName string `gorm:"column:var_name"`
    Value   string `gorm:"column:value"`
    Status  string `gorm:"column:status"`
}

func (Setting) TableName() string { return "sq_setting" }
```

`internal/model/manager.go`：`sq_managers`。`Password` 的 json 标签是 `-`，避免哪天被响应带出去。`RoleID` 列名 `role_id`。

```go
package model

// Manager 对应 sq_managers。Password 不出现在 JSON 里。
type Manager struct {
    ID       int64  `gorm:"primaryKey" json:"id"`
    Username string `json:"username"`
    Password string `json:"-"`
    RoleID   int64  `gorm:"column:role_id" json:"role_id"`
}

func (Manager) TableName() string { return "sq_managers" }
```

`TableName` 写成值接收者。值接收者表示不需要实例上的数据。指针接收者也能用，这里没有要改的字段，值接收者更短。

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
