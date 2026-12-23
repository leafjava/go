# 第50课：网站和定时任务拆开

> 学习时间：2–3小时 | 难度：⭐⭐⭐

## 本课目标

- 任务名单只出现在一个文件里
- 网站进程可以顺带跑任务
- `worker` 子命令只跑任务，不监听端口

## 用上一课的三次点击验收（30 分钟）

1. 打开 [任务名单](../studio/internal/scheduler/registry.go)，先只注册 FlushPostViews。画出 ticker 到点和 ctx.Done() 两条路径。用 `go test ./...` 确认编译通过。
2. 参考 [worker 入口](../studio/cmd/server/worker.go) 补 runWorker、[中断处理](../studio/cmd/server/boot.go) 和 dispatch 的 worker 分支。复用已有初始化函数。设置本地 scheduler.enabled 为 false，启动网站。先确认上一课的待回写数量，再启动一个 worker。
3. 等一个周期查 `SELECT hot_num FROM sq_post WHERE id = 1;`。若起点是 N 且只有三次点击，应为 N + 3。等待第二轮，期间只访问列表，预期仍为 N + 3。按 Ctrl+C 停 worker，网站应仍可访问。

如果数字没变，按顺序查 Redis 连接与前缀、任务注册、HasColumn、回写日志。如果多加了一次，检查是否有两个执行者或上轮清理失败。

## 这课在 dx111 的哪

名单在 `internal/scheduler/registry.go`。生产上 Web 和定时任务是两个进程：网站用默认启动，定时任务用 `worker`。手动补跑某一个任务用 `pushtask`。练习不做 `pushtask`，把「名单集中」和「可以不启动 HTTP」做出来即可。

## 1. 名单

```go
type Job struct {
    Name  string
    Every time.Duration
    Run   func(ctx context.Context) error
}

func Jobs() []Job {
    return []Job{{
        Name:  "flush-post-views",
        Every: time.Minute,
        Run:   func(ctx context.Context) error { return FlushPostViews(ctx) },
    }}
}
```

新增任务只改 `Jobs`。不要在 `main` 里再写一个 `time.Ticker`。真仓库的任务比这一条多得多，分散在入口里就会有人漏掉。

`Run` 为每个任务起一个 goroutine，`select` 在 `ctx.Done()` 和 ticker 之间。任务返回的错误打日志，不要让一个任务的错误把进程退出。

## 2. 两种启动

网站：配置 `scheduler.enabled` 为 true 时，`go scheduler.Run(context.Background(), scheduler.Jobs())`，然后照常 `r.Run`。这里不要占用 Ctrl+C 信号。信号被拿走之后，网站进程会关不掉。

`worker`：同样的配置、数据库、Redis、动态配置预热，然后 `scheduler.Run` 阻塞到收到中断。不要创建 Gin。

日志里写明 worker 没有在监听 HTTP。

## 3. 和成品对一下

到这里，`studio-mine` 应能对上 `D:\webProject\go\studio` 的这些部分：

- 模型、迁移、仓储
- 响应、配置内存、后台登录
- 模板、过滤、热点读、浏览量、调度

对不上的地方以课为准先复查，再看成品。成品是第 9 周结束时的样子，不是第 35 课的样子。

```powershell
go test ./...
go run ./cmd/server migrate status
go run ./cmd/server
```

网站关闭内置调度后，另开终端进入 studio-mine，只启动一个 worker。数据库原子加法能避免覆盖增量，两个执行者仍可能读到同一批待回写数据并重复累加。

```powershell
go run ./cmd/server worker
```

worker 的日志里不应出现「开始监听」。

## 作业

把 `Every` 临时改成 10 秒，打开文章页，等一轮任务，确认 `hot_num` 变了。然后改回 1 分钟。

## 检查点

- `go test ./...` 通过
- `worker` 不监听 18160
- 任务名能在 `Jobs` 里一次看完

## 下一课

[第10周：自己加一块](../week10/README.md)
