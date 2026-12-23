# 第55课：改表结构的语句

> 学习时间：2小时 | 难度：⭐⭐⭐

## 本课目标

- 分清改一行数据和改表结构
- 在练习表上建表、删表，不碰已经在用的四张业务表
- 对上 dx111「缺列就跳过，不要 ALTER」的原因

## 先判断操作对象（15 分钟）

把第 54 课的 UPDATE 和今天的 CREATE、DROP 写成三行，分别补全“改了哪行数据或哪个对象”“如何确认结果”“能否靠 ROLLBACK 恢复”。MySQL 普通建表和删表通常会隐式提交，单独打开练习连接，先结束上节课事务。

今天使用会话临时表。它只在当前连接中可见，换窗口可能找不到。用 SHOW CREATE TABLE 核对定义。若某步失败，先停下核对连接，尤其不要改用普通 DROP TABLE 重试。

## 这课在 dx111 的哪

`AGENTS.md` 写明：不要改这套库的表结构，不要为了还没做的功能提前加迁移。`sq_permissions` 没有 `sort`、`status`，`sq_managers` 没有 `auth`，`sq_video` 没有 `status`。代码用 `HasTable` / `HasColumn` 跳过，而不是发 `ALTER TABLE` 把列补上。

补列看起来只是「让程序能跑」。在已经有数据的大表上，`ALTER` 可能锁表、拷贝整张表，站点在这段时间里写不进去。列的含义一旦和旧数据不一致，后面的查询会把旧行算错。所以领导拒绝的是「为了新代码去改旧库」，不是拒绝所有 SQL。

## 1. 结构语句会留下什么

| 语句 | 留下的结果 |
| --- | --- |
| `CREATE TABLE` | 多一张表。已存在时会失败，除非写成 `IF NOT EXISTS` |
| `ALTER TABLE ... ADD COLUMN` | 多一列。大表上可能锁很久 |
| `ALTER TABLE ... DROP COLUMN` | 这一列的数据没了 |
| `DROP TABLE` | 表和里面的行一起没了 |
| `TRUNCATE` | 行没了，表还在，一般撤不回 |

`DROP DATABASE` 会删掉整个库。这周不要写出来执行。客户端里看到这四个字就停。

## 2. 只动一张练习表

再次确认当前库是 `studio`：

```sql
SELECT DATABASE();

CREATE TEMPORARY TABLE sq_scratch (
  id BIGINT NOT NULL AUTO_INCREMENT,
  name VARCHAR(64) NOT NULL DEFAULT '',
  PRIMARY KEY (id)
);

INSERT INTO sq_scratch (name) VALUES ('只在这张表里');
SELECT id, name FROM sq_scratch;

SHOW CREATE TABLE sq_scratch;
DROP TEMPORARY TABLE sq_scratch;
SHOW TABLES;
```

SHOW TABLES 用于检查原有业务表，通常不列出会话临时表。核对 DROP TEMPORARY TABLE 执行成功的消息。

后文的普通 DROP 和迁移建表语句仅作阅读。普通 DROP 会删除持久表及数据。

## 3. 建表要能重复执行

迁移模板要求建表写成 `CREATE TABLE IF NOT EXISTS`。不加 `IF NOT EXISTS` 时，第二次 `migrate up` 如果账本没挡住，会因为表已存在而失败。删表写成 `DROP TABLE IF EXISTS`，避免「表已经没了」变成一次失败。

加列不能写成 MySQL 不支持的 `ADD COLUMN IF NOT EXISTS`。模板用 `information_schema` 先判断列在不在，在就执行 `SELECT 1`，不在才 `ALTER`。这段在 `internal/datasource/migrate.go` 的 `newMigrationTemplate` 里。读新迁移时，加列却没有这段判断，就还不能当上线语句。

种子数据用 `INSERT IGNORE` 或 `ON DUPLICATE KEY UPDATE`。普通 `INSERT` 再跑一次会因为主键或唯一键重复而失败，失败处之后的语句也不会再执行。

## 4. 和 HasColumn 的关系

程序发现没有 `hot_num` 时，回写直接返回，不发 `ALTER TABLE sq_post ADD COLUMN hot_num ...`。缺列是这套库的事实，修法是改查询，让它不要读这列。改表要单独评审，并且明确知道目标库是哪一个、锁表能不能接受。

## 作业

在 `studio` 里把 `sq_scratch` 的创建、插入、删除再做一遍。然后写三行笔记：

1. `DROP TEMPORARY TABLE sq_scratch` 影响哪个连接。
2. 如果当前库是 `xn_dx111`，同一句 `DROP TABLE sq_post` 会怎样。
3. 为什么 `sq_video` 没有 `status` 时，不能用 `ALTER` 给它补上再上线。

## 检查点

- `sq_scratch` 已经删掉，原有练习业务表还在
- 能把 `DROP`、`TRUNCATE`、`ALTER ... DROP COLUMN` 认成不可当普通清理的语句
- 能说出缺列时代码该跳过，而不是改表

## 下一课

[第56课：迁移怎么才算能上线](./day56-migrate-release.md)
