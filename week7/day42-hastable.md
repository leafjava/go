# 第42课：缺表缺列就跳过

> 学习时间：2–3小时 | 难度：⭐⭐⭐

## 本课目标

- 从 `information_schema` 建立表和列的目录
- 目录还没加载时，`HasTable` / `HasColumn` 返回 true
- 目录加载之后，不存在的表让查询返回空结果，而不是 500

## 这课在 dx111 的哪

`internal/datasource/tables.go`。连接 MySQL 成功后立刻刷新目录。dx111 当前库和另一套源码假设不完全一样：没有的表就不查。练习库是你建的，四张表都在。这个机制是为了读真仓库时知道那些 `if !HasTable` 在干什么，不是为了给你的练习库删表。

## 先把编辑器打开（10 分钟）

左边放这篇课文，右边打开 **`studio-mine`**。下文路径都从这个目录算起。`studio` 是对答案用的参考项目。今天只动三个文件。

| 顺序 | 文件 | 怎么动手 |
| --- | --- | --- |
| 1 | [tables.go](../studio-mine/internal/datasource/tables.go) | 整个替换第 41 课的占位代码，按下面 A、B、C、D 依次抄到同一个文件 |
| 2 | `internal/datasource/tables_test.go` | 新建，抄完测试先跑一次 |
| 3 | [mysql.go](../studio-mine/internal/datasource/mysql.go) | 在 `InitMySQL` 里插入三行 |

先打开 [menu_repository.go](../studio-mine/internal/repository/admin/menu_repository.go)，找到 `All`。这几行**只读，不抄**。

```go
if !datasource.HasTable(model.Menu{}.TableName()) {
    return []model.Menu{}, nil
}
```

把 `HasTable` 在脑子里换成 `false`，再读一遍前面的 `!`。此时函数已经返回，后面的查库代码根本走不到。现在按 F12 跳到 `HasTable`，你会发现它永远返回 `true`。今天就把这个开关接到数据库上。

## 1. 手抄 tables.go（50 分钟）

### A. 清空占位文件，先抄变量


```go
package datasource

import (
	"context"
	"fmt"
	"strings"
	"sync"

	"gorm.io/gorm"
)

// 目录没加载时 HasTable / HasColumn 返回 true。
// 单测经常不连库。若默认当成「缺表」，正常查询会被跳过，测试就失去意义。
var (
	catalogMu sync.RWMutex
	loaded    bool
	tables    map[string]struct{}
	columns   map[string]struct{}
)
```

先在纸上写两行数据库返回的样例。左边是表名，右边是列名。

```text
sq_menu    id
sq_menu    title
```

试着把这两行塞进两个集合。`tables` 最后只有一个键 `sq_menu`，`columns` 有 `sq_menu.id` 和 `sq_menu.title` 两个键。`struct{}{}` 只占个位置，我们只关心键在不在。

**停一下**。如果两个集合都为空，你能看出来是「还没查过」还是「查过了，库里确实没表」吗？这就是单独留一个 `loaded` 的原因。

### B. 在下面接着抄 HasTable


```go
// HasTable 报告表是否存在。目录未加载时返回 true。
func HasTable(name string) bool {
	catalogMu.RLock()
	defer catalogMu.RUnlock()
	if !loaded {
		return true
	}
	_, ok := tables[strings.ToLower(name)]
	return ok
}
```

把 `_, ok := ...` 读成「值我不要，只拿键是否存在」。`RLock` 允许多个请求一起读，`defer` 保证两条返回路径都会解锁。

盖住代码，自己推一遍，再对答案。

| loaded | tables 里有 sq_menu 吗 | HasTable("SQ_MENU") | All 下一步 |
| --- | --- | --- | --- |
| false | 未知 | true | 继续查询 |
| true | 有 | true | 继续查询 |
| true | 没有 | false | 返回空切片 |

### C. 先仿写 HasColumn，再看答案

在同一文件里写 `func HasColumn(table, column string) bool`。照着 B 写锁和未加载分支，最后把两个参数都转成小写，用点号拼起来，去 `columns` 查。写完再往下看。


```go
// HasColumn 报告列是否存在。目录未加载时返回 true。
func HasColumn(table, column string) bool {
	catalogMu.RLock()
	defer catalogMu.RUnlock()
	if !loaded {
		return true
	}
	_, ok := columns[strings.ToLower(table)+"."+strings.ToLower(column)]
	return ok
}
```

自查：假如只有 `sq_menu.id`，查 `HasColumn("sq_post", "id")` 应该返回什么？如果你只拿 `id` 当键，两张表就会串起来。

### D. 最后抄 RefreshCatalog，给两个集合填数据

这段分三遍读。第一遍只看 SQL，第二遍只看循环，第三遍只看最后加锁的几行。把整个函数接在 C 后面。到这里 A 中的 import 才都用上。


```go
// RefreshCatalog 从 information_schema 重建表、列目录。
// 不用结构体 Scan：MySQL 返回的列名是 TABLE_NAME、COLUMN_NAME，GORM 对不上标签，字段会全空。
func RefreshCatalog(ctx context.Context, gdb *gorm.DB) error {
	rows, err := gdb.WithContext(ctx).Raw(`
SELECT table_name, column_name
FROM information_schema.columns
WHERE table_schema = DATABASE()`).Rows()
	if err != nil {
		return fmt.Errorf("刷新表目录: %w", err)
	}
	defer rows.Close()
	nextTables := make(map[string]struct{})
	nextColumns := make(map[string]struct{})
	for rows.Next() {
		var table, column string
		if err := rows.Scan(&table, &column); err != nil {
			return fmt.Errorf("读取表目录: %w", err)
		}
		table = strings.ToLower(table)
		column = strings.ToLower(column)
		nextTables[table] = struct{}{}
		nextColumns[table+"."+column] = struct{}{}
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("读取表目录: %w", err)
	}
	catalogMu.Lock()
	tables = nextTables
	columns = nextColumns
	loaded = true
	catalogMu.Unlock()
	return nil
}
```

抄完用手指沿着上面两行样例走一遍。

1. `DATABASE()` 限定当前连接选中的库。`rows.Scan` 按 SELECT 的顺序把两个值分别写进变量。
2. 循环第二次碰到 `sq_menu` 时，表名覆盖同一个键，列名新增一个键。找出做这两件事的两行代码。
3. 假设读到第二行断网，`rows.Err()` 返回错误。此时函数还没替换旧目录。若直接往全局 map 里写，请求就可能读到半份目录。
4. 成功读完才拿写锁，一起换掉两张 map 并标记已加载。空库也能成功读完，循环执行零次，`loaded` 仍然变成 `true`。

## 2. 新建测试文件，先测未加载（15 分钟）

把下面整段写进 `internal/datasource/tables_test.go`。这里不要连库，也不要调用 `RefreshCatalog`。


```go
package datasource

import "testing"

func TestCatalogDefaultsToPresent(t *testing.T) {
	if !HasTable("sq_menu") {
		t.Fatal("目录未加载时不能把表判成缺失")
	}
	if !HasColumn("sq_post", "hot_num") {
		t.Fatal("目录未加载时不能把列判成缺失")
	}
}
```

在 PowerShell 运行：

```powershell
Set-Location D:\webProject\go\studio-mine
go fmt ./internal/datasource
go test ./internal/datasource -run TestCatalogDefaultsToPresent -count=1 -v
```

看到 `PASS` 后，故意把 B 里未加载时的返回值改为 `false`，重跑，确认看见「目录未加载时不能把表判成缺失」。马上改回 `true` 再跑一次。这个测试只能证明默认行为，连第 41 课的占位函数也能通过表名检查，所以还要做第 4 步。

## 3. 接到启动流程（10 分钟）

打开 `internal/datasource/mysql.go`，搜 `db = opened`。在它**上面**、`PingContext` 的右花括号**后面**只插入这三行。

```go
if err := RefreshCatalog(ctx, opened); err != nil {
    return nil, err
}
```

把函数上方「第 42 课再刷新表目录」的旧注释改成「连接 MySQL 并加载表列目录」。这里传刚打开的 `opened`，此时全局 `db` 还没赋值，调 `GetDB()` 会 panic。刷新失败就把错误交给启动流程。

```powershell
go fmt ./internal/datasource
go test ./internal/datasource -count=1
go run ./cmd/server
```

## 4. 用同一个请求做两次对照（25 分钟）

保持服务运行，另开一个 PowerShell 窗口执行：

```powershell
curl.exe -i http://127.0.0.1:18160/api/site/menus
```

1. **原库**。先确认能看到第 41 课的「首页」。如果已经是空数组，先检查连接的库和种子数据，否则两次结果没法比较。
2. **准备空库**。在服务窗口按 Ctrl+C。用 MySQL 客户端连到练习项目同一个实例，执行下面的 SQL。若库名已被占用，换一个新名字，不要清空旧库。

```sql
CREATE DATABASE studio_empty;
SHOW TABLES FROM studio_empty;
```

3. **切换**。打开 `config/config.yaml`，记下原来的 DSN，只把 `/studio?` 改成 `/studio_empty?`。保留账号、端口和其他参数。不要运行迁移。重新执行 `go run ./cmd/server`，再发一次上面的请求。
4. **核对**。预期 HTTP 200、`"data":[]`，日志没有 `sq_menu` 不存在的 SQL 错误。若报缺表，检查启动时有没有调用刷新、仓储入口有没有 `!`。若仍看到「首页」，检查是否重启了正确的服务。
5. **恢复**。Ctrl+C 停服，把 DSN 改回原值，再启动并请求一次，确认「首页」回来了。目录在启动时读取，只改配置文件不会更新运行中的目录。

## 5. 合上课文复习（10 分钟）

在纸上默写 `HasTable`，然后只改参数和查键那一行，写出 `HasColumn`。再从 `InitMySQL` 开始，讲清楚空库为什么会返回空数组。卡在哪一步，就只回看对应的小节。

第 49 课回写浏览量前会用到 `HasColumn("sq_post", "hot_num")`。缺列就跳过那条 UPDATE。今天写到函数和测试即可。真仓库里 `sq_permissions` 缺 `sort` 和 `status` 时，读用固定值兜底，写跳过这两列。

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
