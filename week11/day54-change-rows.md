# 第54课：改数据的语句

> 学习时间：2–3小时 | 难度：⭐⭐⭐

## 本课目标

- 同一条 `WHERE` 先 `SELECT` 再 `UPDATE`
- 看「影响行数」，不要只看「成功了」
- 在事务里改完先核对，不对就 `ROLLBACK`

## 把事务分开执行，观察四个时刻（20 分钟）

先停掉写浏览量的 worker 和内置调度。确认当前实例和库为本地 studio，并用 `SHOW CREATE TABLE sq_post;` 核对引擎为 InnoDB。全程用同一连接，逐行执行第 1 节，避免一次运行后只看见最后一个结果。

| 时刻 | 需要记录 |
| --- | --- |
| 开始前 | 原始标题、匹配行数。预期一行且新旧标题不同 |
| UPDATE 后 | 紧接着执行 SELECT ROW_COUNT(); 记录本次影响行数 |
| 回滚前 | 当前连接查到的新标题 |
| 回滚后 | 再查同一 ID，和原始标题逐字核对 |

结果与预期不符时，先在原连接执行 ROLLBACK，再检查条件、连接和初值。匹配到相同值时，实际改变行数也可能为零。

## 这课在 dx111 的哪

仓储里改计数用 `gorm.Expr("hot_num + ?", delta)`，加法发生在数据库里，并且带 `WHERE id = ?`。迁移文件里的 `UPDATE` 也要能重复执行：条件不成立时影响 0 行。`database/migrations/2026-11-05_002_fix_broken_video_cdn_setting.sql` 就是这种写法，只改仍然指向旧地址的那几行配置。

另一条迁移 `2026-11-03_001_takedown_minor_titles.sql` 用标题规则批量改上架状态。它写了「只处理当前上架行，重复执行没有副作用」，但仍然是一批 `UPDATE`。上线前要先用同一条 `WHERE` 做 `SELECT COUNT(*)`，并确认列名在这套库里存在。视频表在这套库里没有 `status`，上架看的是 `progress_status`。列名照另一套库抄过去，要么报错，要么改错列。

## 1. 先数行，再改一行

确认 `SELECT DATABASE()` 是 `studio` 之后：

```sql
SELECT id, title FROM sq_post WHERE id = 1;

START TRANSACTION;
UPDATE sq_post SET title = '练习改名' WHERE id = 1;
SELECT id, title FROM sq_post WHERE id = 1;
ROLLBACK;

SELECT id, title FROM sq_post WHERE id = 1;
```

`UPDATE` 成功时，客户端会给出影响行数。这里应该是 1。`ROLLBACK` 之后最后一条 `SELECT` 要回到原来的标题。影响行数为 0 时，检查条件和新旧值。

`START TRANSACTION` 到 `ROLLBACK` 之间别关掉窗口。有的客户端是自动提交，没开事务的 `UPDATE` 发出去就已经写进库了。

## 2. 没有 WHERE 的样子

先预测省略 WHERE 的范围，只执行下面的计数查询。

```sql
SELECT COUNT(*) AS matched_rows FROM sq_post;
```

如果给所有文章加一次浏览量，上面的数字就是当前匹配行数。即使只有一行，范围也是全表。

`DELETE FROM sq_post` 同样没有 `WHERE`，删的是整张表的行，表还在。`TRUNCATE TABLE sq_post` 也是清空，而且通常不能靠事务撤回。这两句这周不要执行，包括不要在 `studio` 里执行。

## 3. 和代码里的写库对上

以下两组 SQL 只读推演。一次回写增量为 1 时等价于

```sql
UPDATE sq_post SET hot_num = hot_num + 1 WHERE id = 1;
```

危险升级的写法是先查出来再在程序里加：

```sql
SELECT hot_num FROM sq_post WHERE id = 1;
UPDATE sq_post SET hot_num = 12 WHERE id = 1;
```

两次请求同时做，后一次会把前一次的增量盖掉。所以项目里用 `hot_num + ?`，不把算好的整数写回去。

`WHERE` 里用用户输入拼接字符串，还会变成注入。GORM 的 `Where("id = ?", id)` 把值交给参数，不要写成 `fmt.Sprintf("WHERE id = %s", id)`。

## 作业

在 `studio` 里用事务把 `id = 1` 的 `hot_num` 加 1，`SELECT` 看到新值后 `ROLLBACK`，再 `SELECT` 确认恢复原值。把两次 `hot_num` 和影响行数记下来。

然后打开 `2026-11-05_002_fix_broken_video_cdn_setting.sql`，用一句话写出：它的 `WHERE` 不成立时会改几行。不要执行这个文件。

## 检查点

- 能指出一条 `UPDATE` 的影响行数从哪看
- `ROLLBACK` 之后 `studio` 的标题和原来一样
- 能认出没有 `WHERE` 的 `UPDATE`、`DELETE`

## 下一课

[第55课：改表结构的语句](./day55-change-schema.md)
