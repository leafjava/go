# 第 7 周：表、迁移、仓储

> 前置：第 38 课的菜单接口已经穿过 handler 和 service。
> 这周把空列表换成 MySQL 里的行。服务启动仍然不改表。

## 这周结束时的接口

`GET /api/site/menus` 返回迁移里插入的「首页」。表不存在时返回空数组，而不是 500。

## 四天

| 课 | 文件 | 做完能看到什么 |
| --- | --- | --- |
| 39 | [模型](./day39-models.md) | 四张表在 Go 里有结构体，`TableName()` 带 `sq_` |
| 40 | [迁移命令](./day40-migrate.md) | `migrate up` 建表，直接 `go run` 不会建表 |
| 41 | [仓储](./day41-repository.md) | 菜单和文章从库里读出来 |
| 42 | [缺表就跳过](./day42-hastable.md) | 目录未加载时单测不误判；缺表返回空切片 |

## 数据库

用你本机已有的 MySQL 即可。dx111 本地是 `127.0.0.1:3311`。新建一个库，名字就叫 `studio`：

```sql
CREATE DATABASE IF NOT EXISTS studio DEFAULT CHARSET utf8mb4;
```

把 `config/config.yaml` 里的账号改成你的，库名保持 `studio`。服务如果发现当前库是 `dx111`，会拒绝启动。这是练习代码里故意写的，避免迁移跑到那套库上。

## 和真仓库的对应

| 练习 | dx111 |
| --- | --- |
| `internal/model` | `internal/model/admin` |
| `database/migrations/*.up.sql` | `database/migrations` |
| `go run ./cmd/server migrate up` | 同一个命令。启动不会自动迁移 |
| `datasource.HasTable` / `HasColumn` | `internal/datasource/tables.go` |
| `internal/repository/admin` | 同路径 |
