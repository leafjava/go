# 第 11 周：MySQL 指令，先看会不会伤库

> 前置：第 40 课已经在 `studio` 库上跑通过 `migrate up`。
> 这周不写新功能。学会在执行之前读一条 SQL，说出它会改多少行、改哪一列、连的是哪个库。

领导说「这条指令一看就容易出问题，怎么能上线」，指的通常不是语法错。语句能执行，但会改错库、改太多行，或者改到这套库里根本不存在的列。

## 只在练习库上动手

练习库是本机的 `studio`。`xn_dx111` 和名叫 `dx111` 的库这周只拿来读迁移文件，不在里面执行任何语句。

连上之后第一句永远是：

```sql
SELECT DATABASE();
```

结果不是 `studio` 就停下。`studio` 的启动代码只拒绝库名 `dx111`，挡不住 `xn_dx111`。这个字符串不是上线保护。

## 四天

| 课 | 文件 | 做完能做什么 |
| --- | --- | --- |
| 53 | [先看连的是哪个库](./day53-which-database.md) | 用只读语句确认库、表、列 |
| 54 | [改数据的语句](./day54-change-rows.md) | 看出 `UPDATE` / `DELETE` 会动多少行，并在事务里撤回 |
| 55 | [改表结构的语句](./day55-change-schema.md) | 说出为什么这套库禁止随手 `ALTER` |
| 56 | [迁移怎么才算能上线](./day56-migrate-release.md) | 读 `database/migrations` 里的一个文件，先写检查再执行 |

## 和真仓库的对应

| 练习里看到的 | dx111 里的规矩 |
| --- | --- |
| `SELECT DATABASE()` | 配置里的库名。本地练习用 `studio`，不要指到业务库 |
| `migrate up` | `go run ./cmd/server migrate up`。服务启动不会自动执行 |
| `CREATE TABLE IF NOT EXISTS` | 新迁移的模板约定，见 `internal/datasource/migrate.go` 的 `newMigrationTemplate` |
| 缺列就不要 `ALTER` | `AGENTS.md`：缺表缺列跳过，不为了功能去改这套库 |
