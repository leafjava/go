# 第47课：页面走模板，不走 JSON

> 学习时间：3小时 | 难度：⭐⭐⭐

## 本课目标

- `GET /` 和 `GET /post/:id/` 返回 HTML
- 正文里的脚本和事件属性在渲染前去掉
- 找不到页面时 HTTP 是 404。这件事和 JSON 接口不同

## 这课在 dx111 的哪

页面在 `internal/handler/web`，模板在 `web/templates`，扩展名 `.tpl`。首页实际渲染函数是 `renderPHPHome`。练习只做两张简单页，不复制那套版式。

JSON 继续留在 `internal/handler/api`。一个 handler 包不要又写 JSON 又写模板。

## 1. 两张模板

`web/templates/home.tpl` 用 `{{define "home"}}` 包起来。里面有站名、菜单循环、文章循环。文章链接写成 `/post/{{.ID}}/`。

`web/templates/post.tpl` 用 `{{define "post"}}`。标题和浏览数用普通输出。正文放在 `{{.Body}}`。

`html/template` 会按上下文转义。`{{.Title}}` 里的 `<` 会变成文字，这是对的。正文如果也转义，`<p>` 会显示成源码。所以只有过滤之后的正文，才用 `template.HTML` 送进模板。

## 2. 过滤

`internal/htmlsafe/htmlsafe.go` 去掉 `<script>...</script>`，再去掉 `on` 开头的属性。写一个测试：输入里有 `onclick` 和 `<script>alert(1)</script>`，输出里还有正文，没有 `script`、`onclick`、`alert`。

这是练习用的过滤器。真仓库的 `sanitizePostHTML` 更严。不要把这一份抄回去替换真仓库。

过滤放在 service，在放进缓存之前做。第 48 课缓存的就是过滤后的 HTML。详情页不要进那种给所有访客共用的整页缓存，因为以后页面上会有和当前用户有关的块。练习的详情只缓存正文数据，不缓存整页 HTML。

## 3. web handler

`internal/handler/web` 在启动时拿到 `template.ParseGlob("web/templates/*.tpl")`。解析失败就不要听端口。

`Home` 调 service，渲染 `home`。`Post` 解析 id，`ErrNotFound` 时 `c.String(404, "页面不存在")`。其他错误用 500 的一行字，同样不要把 SQL 写出去。

`NoRoute` 也指向这个「页面不存在」。它必须在 web 的 `Register` 里、并且 web 的 `Register` 最后调用。否则后台和 remote 的路径会被它兜住。

站名用 `setting.Setting("site_name", "Studio")`。可以放在 service 返回的页面结构里，避免模板包再去碰配置。

## 4. 跑通

```powershell
go run ./cmd/server
```

浏览器打开：

- `http://127.0.0.1:18160/`
- `http://127.0.0.1:18160/post/1/`
- `http://127.0.0.1:18160/no-such`

第三条应是 404。第一条应能看到「第一篇」和站名。

把文章正文在数据库里改成 `<p onclick="alert(1)">可见</p><script>alert(1)</script>`，刷新详情。页面上要有「可见」，查看源码时不应有 `script` 或 `onclick`。看完把正文改回迁移里的那句。

JSON 的 `/api/posts/1` 也要是过滤后的正文。过滤在 service，两条路共用。

## 作业

把 `NoRoute` 临时挪到 `adminrouter.Register` 之前，访问 `/admin/api/me`，看它是不是变成了「页面不存在」。然后挪回去。这就是 web 必须最后注册的原因。

## 检查点

- 首页是 HTML，菜单接口仍然是 JSON
- 文章页的 HTTP 404 和文章 JSON 的 HTTP 200 同时成立
- 过滤测试通过

## 下一课

[第48课：热点读](./day48-hotcache.md)
