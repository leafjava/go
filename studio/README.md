# Studio：第 6 到第 9 周的成品

这是课写完之后的对照实现，不是第一天的起点。

请从 [第35课](../week6/day35-layout.md) 开始，在另一个目录 `studio-mine` 里自己写。写不下去时再打开这里对文件。不要把数据库指到 `dx111`。

在本目录、并且已经准备好 `config/config.yaml` 和库 `studio` 之后：

```powershell
go run ./cmd/server migrate up
go run ./cmd/server seed-admin
go run ./cmd/server
```

只跑定时任务、不启动网站：

```powershell
go run ./cmd/server worker
```
