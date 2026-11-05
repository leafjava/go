# 第50课：网站和定时任务拆开

> 学习时间：2–3小时 | 难度：⭐⭐⭐

## 本课目标

- 任务名单只出现在一个文件里
- 网站进程可以顺带跑任务
- `worker` 子命令只跑任务，不监听端口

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

另开终端只看任务能不能单独起来。先停掉网站，避免两个进程一起回写也可以，一起回写在这个练习里是安全的（加法在数据库里做），但日志会混。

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
