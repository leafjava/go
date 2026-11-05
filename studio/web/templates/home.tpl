{{define "home"}}
<!DOCTYPE html>
<html lang="zh-CN">
<head>
  <meta charset="utf-8">
  <title>{{.SiteName}}</title>
</head>
<body>
  <h1>{{.SiteName}}</h1>
  <nav>
    {{range .Menus}}<a href="{{.URL}}">{{.Name}}</a> {{end}}
  </nav>
  <ul>
    {{range .Posts}}
    <li><a href="/post/{{.ID}}/">{{.Title}}</a>（浏览 {{.Views}}）</li>
    {{end}}
  </ul>
</body>
</html>
{{end}}
