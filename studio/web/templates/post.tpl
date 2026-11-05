{{define "post"}}
<!DOCTYPE html>
<html lang="zh-CN">
<head>
  <meta charset="utf-8">
  <title>{{.Title}} - {{.SiteName}}</title>
</head>
<body>
  <p><a href="/">返回</a></p>
  <h1>{{.Title}}</h1>
  <p>浏览 {{.Views}}</p>
  <article>{{.Body}}</article>
</body>
</html>
{{end}}
