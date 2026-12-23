# 第49课：浏览量记在缓存外面

> 学习时间：3小时 | 难度：⭐⭐⭐⭐

## 本课目标

- 打开详情时浏览量马上加一
- 这个增量不写进文章内容的缓存
- 用 `gorm.Expr` 把增量加回 `hot_num`，不要先查再改

## 拿一篇文章算账（25 分钟）

先关掉练习站内置调度，保持 worker 停止。确认本地 Redis 可用。查 `SELECT id, hot_num FROM sq_post WHERE id = 1;`，把原数记作 N。使用没有待回写量的练习数据。

| 动作 | MySQL | Redis 待回写 | 展示值 |
| --- | --- | --- | --- |
| 连续请求两次列表 | N | 0 | N |
| 请求三次详情 | N | 3 | N + 3 |
| 再请求一次列表 | N | 3 | N + 3 |

先写 [IncrPost 和 Pending](../studio/internal/hotrank/views.go)，再接 [展示逻辑](../studio/internal/service/api/views.go)。在 PostCard 增加 Views，缓存命中后再计算。页面和 JSON 都走同一条详情逻辑，检查一次请求只累加一次。

最后对照 [回写函数](../studio/internal/scheduler/flush_views.go) 找出第 42 课的缺列判断。今天先验证上表，第 50 课再验证落库。回写后旧内容缓存中的 HotNum 可能暂时落后，等 TTL 到期再核对。

## 这课在 dx111 的哪

点赞、收藏、播放、浏览要立刻变化，所以写 Redis，展示时在缓存外加上，定时任务再批量回写。这些数不放进内容缓存。放进去的话，不是数字不准，就是缓存一分钟就失效，第 48 课就白做了。

文章浏览量最终回到 `sq_post.hot_num`。真仓库还有播放日桶、广告点击等好几条哈希，名字都在 `internal/scheduler/registry.go`。练习只做文章这一条。

## 1. 写入

`internal/hotrank`：

- 键：`配置前缀 + "post:views"`
- 字段：文章 id
- `HINCRBY` 加 1

Redis 不可用时返回 nil，页面照常打开。写入失败打警告，不要让详情接口失败。

`Pending` 用 `HGET` 取出还没回写的数。没有这个字段时当 0。

详情在取出缓存之后调用 `IncrPost`，再把 `HotNum + Pending` 放进展示结构。列表只加 `Pending`，不要每展示一次列表就加浏览。

展示用的 `Views` 字段不要出现在 `hotcache.Fetch` 的 loader 返回值里。可以在取到缓存之后循环填上。

## 2. 回写

`FlushPostViews`：

1. 没有 Redis、没有表、或没有 `hot_num` 列，直接返回
2. 如果上次失败留下了 `post:views:flushing`，先处理它
3. 否则把 `post:views` 改名为临时键。改名之后新的点击会写到原来的键上，不会和这次回写搅在一起
4. 对临时键里的每个字段：`Update("hot_num", gorm.Expr("hot_num + ?", delta))`
5. 这一条更新成功，再 `HDEL` 这个字段

不要 `SELECT hot_num` 然后在 Go 里加。并发回写会丢增量。`gorm.Expr` 让加法发生在数据库里。

更新成功但 `HDEL` 失败时，下次可能再加一次。练习接受这个窗口。注释里写上即可。

回写先做成一个普通函数。下一课把它放进每分钟跑一次的任务。

## 3. 跑通

Redis 开着，打开 `/post/1/` 三次。页面上的浏览数应一次比一次大。

再看 `GET /api/posts`。列表上的浏览数也应变大，但标题仍可以是缓存里的旧标题。如果标题也跟着浏览量一起无法缓存，说明你把 `Views` 写进了缓存结构。

在数据库里看 `hot_num`，这时应还是 0 或旧值。增量还在 Redis 哈希里。手动调用一次 `FlushPostViews`（测试里调用，或临时在启动后调一次），`hot_num` 增加，Redis 里对应字段消失。页面上的数字仍然连续，因为它是库里的数加剩余增量。

## 作业

把 `Views` 临时放进缓存结构，重复「改标题」和「刷新详情」。你会看到要么浏览量卡住，要么标题也卡住。然后把 `Views` 移出缓存，再做一次。

## 检查点

- 三次打开详情，页面数字增加 3
- 回写前 `hot_num` 不变
- 回写用的是 `gorm.Expr`，源码里没有「先查出 hot_num 再 Update 成一个算好的整数」

## 下一课

[第50课：网站和定时任务拆开](./day50-worker.md)
