# 第56课：迁移怎么才算能上线

> 学习时间：2–3小时 | 难度：⭐⭐⭐⭐

## 本课目标

- 把 `migrate up` 看成一次上线，而不是一条学习命令
- 读迁移文件时先回答六个问题，再决定能不能执行
- 确认网站进程启动时不会顺带改表

## 用自己的公告迁移做一次发布演练（30 分钟）

1. 在 [迁移实现](../studio-mine/internal/datasource/migrate.go) 找到 Up、Status、applySQL。记录文件何时进入账本。挑出一条已经成功的 SQL，预测下一条报错时，前一条是否仍可能留在库里。
2. 对照第 51 课的 002_notice.up.sql，填完下方六问。缺少外部仓库时，直接用本地 001 和 002 代替第 3 节的两个文件，分别分析建表与种子数据。
3. 只在确认过的本地 studio 练习库执行第 2 节。先记录账本和公告数量，复跑后再次核对。已经登记的文件会被跳过，单靠这次复跑无法证明文件中的每条 SQL 都能重复执行。

**结课口述**　如果表已经创建，种子插入失败，账本里没有对应文件，你先查哪三处？先自己回答，再对照表结构、已有数据和迁移记录。写下恢复步骤和复测请求 `GET /api/site/notices`。

## 这课在 dx111 的哪

迁移文件在 `database/migrations/`。只有显式执行 `go run ./cmd/server migrate up` 才会跑。启动 HTTP 的那条路径里没有 `Up`。色花堂那套库不要自动 `migrate up`。执行器按分号切开语句，所以注释和字符串里不能再写分号，否则会把半句送进数据库。

工作目录必须是仓库根。目录找不到时，旧的实现曾经打印「已是最新」并且退出码是 0，实际上一个文件都没执行。这种「看起来成功」比报错更难查。现在的代码会先检查目录在不在。

## 1. 上线前六个问题

打开一个迁移文件，先写答案，不要先执行：

1. 当前 `SELECT DATABASE()` 是哪个库？配置文件里的主机和端口是哪一个？
2. `migrate status` 里这个文件是不是已经执行过？
3. 文件里有没有 `UPDATE`、`DELETE`、`ALTER`、`DROP`、`TRUNCATE`？有的话，`WHERE` 是什么？
4. 这些表和列在这个库的 `DESCRIBE` 里是否存在？列名是不是和另一套库抄混了？
5. 再执行一次会怎样？建表有没有 `IF NOT EXISTS`，更新条件不成立时是不是 0 行？
6. 语句执行到一半失败，前面已经提交的部分能不能接受？MySQL 里一条条 DDL 往往不能整文件回滚。

六个问题有一个答不出，这条迁移就还不能上线。学习库 `studio` 上可以用来核对答案。业务库上只读文件，不执行。

## 2. 用 studio 练状态，不练业务库

在 `D:\webProject\go\studio-mine`：

```powershell
go run ./cmd/server migrate status
```

完成第 51 课后，预期已有 001_init.up.sql 和 002_notice.up.sql。先比对本地迁移目录，若存在待执行文件，先审阅。确认全部已登记后运行 `go run ./cmd/server migrate up`，再查 status 和公告条数。程序只打印“迁移完成”，用前后数据判断是否重复执行。

然后全局搜索你的 `cmd/server` 启动函数，确认 `serve` 那条路径没有调用 `datasource.Up`。`migrate` 子命令里才有。dx111 的 `main` 也是先看参数，是 `migrate` 就执行完退出，不会顺带开网站。

## 3. 读仓库里的两个真实文件

只打开，不执行。

`database/migrations/2026-11-06_001_message_tables.sql`：建表用 `IF NOT EXISTS`，菜单插入避开这套库可能没有的 `sort`、`status` 列。这是「知道这套库和源码假设不一致」的写法。

`database/migrations/2026-11-05_002_fix_broken_video_cdn_setting.sql`：改的是 `sq_setting` 里少数几行，条件里带了旧地址。要问的是：这个条件在目标环境是否仍然成立，改完配置缓存要不要 `Invalidate` 或重启。文件注释里写了缓存大约 300 秒。

看到批量 `UPDATE` 时，先把 `UPDATE ... SET` 在纸上换成 `SELECT COUNT(*)`，条件原样保留。这个数量就是上线时会被动到的行数。数量说不清，就不要上。

## 4. 可以执行和停下来的命令

查看可以在确认库名之后做：

```sql
SELECT DATABASE();
SHOW TABLES;
DESCRIBE 表名;
SELECT 需要的列 FROM 表名 WHERE 条件 LIMIT 20;
EXPLAIN SELECT ...;
```

下面这些要先有人和检查清单，再在明确的库上执行：

```text
go run ./cmd/server migrate up
UPDATE / DELETE（必须先有同一条 WHERE 的 SELECT）
ALTER TABLE
```

下面这些看到就停，不拿来「试一下」：

```text
DROP DATABASE
DROP TABLE 业务表
TRUNCATE
DELETE FROM 表;
UPDATE 表 SET ...;      -- 没有 WHERE
```

`studio` 启动时拒绝库名 `dx111`，只是练习护栏。它不认识生产主机，也不拒绝 `xn_dx111`。上线靠第 1 步的库名和主机，不靠这段判断。

## 作业

选 `2026-11-06_001_message_tables.sql`，按六个问题写一份笔记。第 4 问用「这套库可能没有哪些列」回答，不要去业务库 `DESCRIBE`。第 5 问指出哪一句保证重复执行不会再建一次表。

## 检查点

- 能把 `migrate up` 和「启动网站」分成两件不同的事
- 能用六个问题挡住一条还没看完的 SQL
- 没有在 `xn_dx111` 或 `dx111` 里执行本周任何改动语句
