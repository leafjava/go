# 第53课：先看连的是哪个库

> 学习时间：2小时 | 难度：⭐⭐

## 本课目标

- 分清「查看」和「改动」
- 每次打开客户端，先确认当前库、端口、表和列
- 查询带 `LIMIT`，避免把整张大表拉出来

## 从今天开始换到 MySQL 查询窗口（15 分钟）

先读本地 config/config.yaml 中的连接地址与库名，笔记只记主机、端口和库名。确认是自己的练习实例后，在执行后续 SQL 的同一连接运行：

~~~sql
SELECT DATABASE() AS db_name, @@hostname AS server_host,
       @@port AS server_port, CONNECTION_ID() AS session_id;
~~~

1. 库名应为 studio。端口映射或隧道可能导致服务端端口和客户端入口不同，结合连接配置核对实例。
2. 完成第 51 课后还应看到 sq_notice。若缺少，回查迁移记录和当前库。后面几课每次换窗口都重新确认连接。
3. 做第 3 节时并排抄下两条 EXPLAIN 的 type、key、rows。rows 是估算值，小表的两次估算可能很接近。先解释 key，再解释预计扫描范围。

## 这课在 dx111 的哪

业务库名写在 `config/config.yaml` 的数据库段。`studio` 启动时会打一行日志「已连接数据库」，并在库名是 `dx111` 时退出。看日志只能证明这一次进程连的是哪，不能证明你在 MySQL 客户端里接下来敲的语句也在同一个库。

## 1. 两类指令

| 你要做的事 | 语句开头 | 执行后数据还在不在 |
| --- | --- | --- |
| 看当前库、表、列、几行样例 | `SELECT`、`SHOW`、`DESCRIBE`、`EXPLAIN` | 还在 |
| 改行、改表、删表 | `INSERT`、`UPDATE`、`DELETE`、`ALTER`、`DROP`、`TRUNCATE` | 已经变了 |

`SELECT` 不改行，但没有 `WHERE`、没有 `LIMIT` 时，仍可能把线上库扫满、拖慢正在访问的站点。所以「只读」不等于「随便执行」。

## 2. 在 studio 上做一遍

用 MySQL 客户端连本机 3306，账号用你本地已有的那个。不要把密码写进会提交的文件，也不要贴到聊天里。

```sql
SELECT DATABASE();
SELECT @@hostname, @@port;
SHOW TABLES;
DESCRIBE sq_post;
SELECT id, title, status, hot_num FROM sq_post ORDER BY id LIMIT 20;
```

`SELECT DATABASE()` 必须是 `studio`。`SHOW TABLES` 里应能看到 `sq_menu`、`sq_post`、`sq_setting`、`sq_managers`、`schema_migrations`。

`DESCRIBE` 的结果是这张表真实有的列。后面任何 `UPDATE` 用到的列，都要先在这里出现过。源码里写了某列，不代表当前库有这一列。

## 3. 看执行计划，先不要改

```sql
EXPLAIN SELECT id, title FROM sq_post WHERE id = 1;
EXPLAIN SELECT id, title FROM sq_post WHERE title LIKE '%第一%';
```

第一句通常走主键。第二句开头的 % 使普通 B 树索引难以按前缀定位，可能扫描全表或整个索引。以练习库实际计划为准。

## 4. 客户端里最容易连错的一步

图形工具和 `mysql` 命令行都有「当前库」。你昨天选中了 `xn_dx111`，今天新开一个查询窗口，窗口可能还停在那个库上。语句本身没有写库名时，就改到当前库。

所以看一条没有库名前缀的 `UPDATE sq_post ...`，危险不在拼写，在于它会落在「这个窗口当前选中的库」。

## 作业

把上面五条查看语句的结果留在自己的笔记里，每条一行：当前库名、端口、表的数量、`sq_post` 有没有 `status` 列、`LIMIT 20` 返回了几行。

然后故意在客户端里不选中任何库，再执行 `SHOW TABLES`。确认它失败或列出的不是 `studio`。之后重新 `USE studio;`，再跑一次 `SELECT DATABASE();`。

## 检查点

- 能在执行前说出当前库名
- `sq_post` 的列来自 `DESCRIBE`，不是凭记忆
- 样例查询都有 `LIMIT`

## 下一课

[第54课：改数据的语句](./day54-change-rows.md)
