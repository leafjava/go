# 第42课：缺表缺列就跳过

> 学习时间：2–3小时 | 难度：⭐⭐⭐

## 本课目标

- 从 `information_schema` 建立表和列的目录
- 目录还没加载时，`HasTable` / `HasColumn` 返回 true
- 目录加载之后，不存在的表让查询返回空结果，而不是 500

## 这课在 dx111 的哪

`internal/datasource/tables.go`。连接 MySQL 成功后立刻刷新目录。dx111 当前库和另一套源码假设不完全一样：没有的表就不查。练习库是你建的，四张表都在。这个机制是为了读真仓库时知道那些 `if !HasTable` 在干什么，不是为了给你的练习库删表。

## 1. 目录

刷新语句：

```sql
SELECT table_name, column_name
FROM information_schema.columns
WHERE table_schema = DATABASE()
```

结果放进两个 map。表名、列名都 `ToLower`，避免不同系统返回大小写不一样。`HasColumn` 的键用 `表.列`。

用读写锁保护 map。`HasTable` 在请求里会并发读，刷新只在启动时写。

未加载时返回 true 的原因要写在注释里，不然三个月后会有人「修」成 false，单测就全部变成缺表：

```go
if !loaded {
    return true
}
```

单测不连数据库，也不会调用 `RefreshCatalog`。如果默认是 false，仓储会把每张表都当成不存在，测试就在测「跳过查询」，而不是在测业务。

`internal/datasource/tables_test.go` 只断言未加载时两张表和列都算存在。不要在这个测试里调用刷新。

## 2. 连库时刷新

`InitMySQL` 在 Ping 成功后调用 `RefreshCatalog`。失败就让启动失败。目录是半份的时候，后面的 `HasTable` 会撒谎。

## 3. 故意缺一张表来看行为

不要删 `studio` 里的业务表。另建一个空库 `studio_empty`，把 DSN 临时指过去，先 `migrate up` 以外的方式什么都不建。然后启动。

`HasTable("sq_menu")` 在目录加载后为 false，`All` 返回空切片，`/api/site/menus` 是成功响应加 `"data":[]`。日志里没有 `Table 'studio_empty.sq_menu' doesn't exist`。

看完把 DSN 指回 `studio`。

真仓库里同类情况是：没有专题表、没有漫画表时，对应列表为空，写操作告诉调用方暂不可用，而不是抛 500。站点地图也不要写出这些不存在的地址。

## 4. 列也要看

`HasColumn` 今天至少用在一个地方：回写浏览量之前如果没有 `hot_num`，就不要执行那条 `UPDATE`。回写本身是第 49 课。今天把函数写出来并测「未加载时返回 true」就够了。

真仓库的例子：`sq_permissions` 没有 `sort` 和 `status`，读的时候用固定值兜底，写的时候跳过这两列，不要 `ALTER`。

## 作业

在纸上或注释里写两行：

1. 目录未加载，`HasTable` 返回什么，为什么。
2. 目录已加载且没有这张表，仓储返回什么，HTTP 状态码是多少。

两行答案相反的那一半，就是这个函数最容易被改错的地方。

## 检查点

- `go test ./internal/datasource` 通过
- 空库上的菜单接口是空数组，不是 500
- DSN 已指回 `studio`

## 下一课

[第8周：后台登录和动态配置](../week8/README.md)
