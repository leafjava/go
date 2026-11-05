# 第48课：列表的读顺序

> 学习时间：3小时 | 难度：⭐⭐⭐⭐

## 本课目标

- 业务只调用 `hotcache.Fetch`
- 底层缓存负责：命中直接返回、失败不缓存、同一个 key 并发未命中只查一次库
- 没有 Redis 时仍然能打开页面

## 这课在 dx111 的哪

前台列表的顺序是 Redis → Elasticsearch → MySQL。

- 业务入口：`internal/hotcache.Fetch`
- 底层：`pkg/cache.FetchPhp`，单 key 加锁，空结果也缓存，失败不缓存
- 练习没有搜索引擎。`hotcache.Fetch` 的 loader 里直接查 MySQL。注释里写明真仓库在 loader 之前还会问 Elasticsearch。以后要加那一层，只改 `hotcache`，不改 handler。

含签名的图片地址如果放进缓存，过期时间必须短于签名有效期。练习的文章没有签名，TTL 仍用 30 秒，养成「内容缓存是短的」这个习惯。

## 1. 安装 Redis 客户端

```powershell
go get github.com/redis/go-redis/v9@v9.7.0
```

`datasource.InitRedis` Ping 失败时打警告，服务继续启动，`pkg/cache` 的客户端保持 nil。`Fetch` 看到 nil 就直接调用 loader。本机 Redis 没开时，第 41 课的行为还在。

地址用配置里的 `127.0.0.1:6379`。键前面加 `studio:`，避免和本机上 dx111 的键混在一起。

## 2. 两层函数

`pkg/cache.Fetch`：

1. 没有客户端：调用 loader
2. `GET` 命中且 JSON 能解开：返回
3. 按完整 key 加锁，再 `GET` 一次（等锁的人可能已经被别人填上了）
4. 调用 loader。出错就返回错误，不 `SET`
5. `SET` 失败只当缓存没写成，数据仍然返回给请求

空切片要缓存。不缓存的话，真的没有数据时每个请求都会打到数据库。

锁用 `sync.Map` 存 `*sync.Mutex` 是练习的简化。进程活得久了，不同 key 的锁不会删。真仓库的实现更仔细。知道这个差别即可。

`hotcache.Fetch` 只是把调用转给 `pkg/cache.Fetch`。业务 import `hotcache`，不要 import `pkg/cache`。搜索一下 service 的 import，出现 `pkg/cache` 就改掉。

## 3. 放进菜单和文章

`BuildSidebar` 的缓存键用 `site:menus`。`ListPosts` 用 `post:list`。详情用 `post:` 加 id。

缓存里的结构不要带「给页面看的浏览量」。浏览量是第 49 课的事。今天缓存标题、库里的 `hot_num`、过滤后的正文。

`ErrNotFound` 不要缓存。loader 返回错误时 `Fetch` 本来就不会 `SET`。副作用是不存在的 id 每次都查库。真仓库会把空结果缓存一小会儿，用来挡住乱猜的 id。练习先不做。

## 4. 跑通

先不开 Redis，启动，首页仍能打开。日志里有 Redis 不可用的警告。

再启动本机 Redis，重启服务。打开首页两次。在 30 秒内改数据库里的文章标题，刷新，标题应还是旧的。30 秒后再刷新，变成新的。

用 Redis 客户端看键，前缀应是 `studio:`。如果看到 `dx111` 或别的项目前缀，说明写错了配置，把那个键删掉，不要继续往别人的键空间里写。

## 作业

给 `pkg/cache` 写一个不连 Redis 的测试：客户端是 nil 时，loader 的返回值原样出来。成品里有这个测试。

再口头回答：两个请求同时错过同一个 key 时，不加锁会发生什么？加上第 3 步的第二次 `GET` 又挡住了什么？

## 检查点

- 没有 Redis 时网站仍能读库
- 有 Redis 时，30 秒内改库不会马上出现在列表上
- service 不 import `pkg/cache`

## 下一课

[第49课：浏览量不进内容缓存](./day49-views.md)
