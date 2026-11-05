# 第37课：统一响应

> 学习时间：2小时 | 难度：⭐⭐

## 本课目标

- JSON 接口的 HTTP 状态码保持 200
- 成败看 body 里的 `status`：1 成功，0 失败
- 失败时 `data` 是空数组，不能是 `null`

## 这课在 dx111 的哪

`pkg/response/response.go` 的 `OK` 和 `Fail`。handler 不直接拼这个结构，而是调用 `writeOK` / `writeFail`，里面再转到 `response.Success` / `response.Error`。前台这条在 `internal/handler/api/helpers.go`。

页面不是这个形状。HTML 该 404 就 404。这件事第 47 课再分开。今天只改 JSON。

## 1. 响应包

`pkg` 里的代码以后任何层都能用，但 `pkg` 不能 import `internal`。响应结构没有表名、没有业务类型，所以放在 `pkg/response`。

`pkg/response/response.go`：

```go
package response

import (
    "net/http"
    "time"

    "github.com/gin-gonic/gin"
)

type Body struct {
    Data    any    `json:"data"`
    Status  int    `json:"status"`
    Msg     string `json:"msg"`
    ReqTime int64  `json:"req_time,omitempty"`
}

func OK(data any) Body {
    return Body{Data: data, Status: 1, Msg: "", ReqTime: time.Now().Unix()}
}

func Fail(code int, msg string) Body {
    _ = code
    return Body{Data: []any{}, Status: 0, Msg: msg, ReqTime: time.Now().Unix()}
}

func Success(c *gin.Context, data any) {
    c.JSON(http.StatusOK, OK(data))
}

func Error(c *gin.Context, code int, msg string) {
    c.JSON(http.StatusOK, Fail(code, msg))
}
```

`Fail` 里 `[]any{}` 序列化后是 `[]`。写成 `nil` 会变成 `null`。旧前端和 PHP 客户端按数组读 `data`，`null` 会让它们出错。`code` 先占着参数位置。真仓库按业务域扩展错误码，练习里还不用。

## 2. 用测试锁住这个形状

`pkg/response/response_test.go`：

```go
package response

import (
    "bytes"
    "encoding/json"
    "testing"
)

func TestFailDataIsEmptyArray(t *testing.T) {
    raw, err := json.Marshal(Fail(0, "失败"))
    if err != nil {
        t.Fatal(err)
    }
    if !bytes.Contains(raw, []byte(`"data":[]`)) {
        t.Fatalf("得到 %s", raw)
    }
    if bytes.Contains(raw, []byte(`"data":null`)) {
        t.Fatalf("data 不能是 null，得到 %s", raw)
    }
}
```

```powershell
go test ./pkg/response
```

## 3. 三条探活改走这个包

把第 35 课路由里的 `c.JSON(200, gin.H{...})` 换成 `response.Success`。失败分支写一个出来，方便你看见 `status: 0`。

例如 web 路由：

```go
func Register(r *gin.Engine) {
    g := r.Group("/api")
    g.GET("/site/menus", func(c *gin.Context) {
        response.Success(c, []any{})
    })
    g.GET("/site/menus/missing", func(c *gin.Context) {
        response.Error(c, 0, "菜单不存在")
    })
}
```

成功时 `data` 用空切片，不用 `nil`。菜单还没有数据，空数组就是诚实的结果。

## 4. 跑通

```powershell
go run ./cmd/server
```

```powershell
curl.exe http://127.0.0.1:18160/api/site/menus
curl.exe -D - http://127.0.0.1:18160/api/site/menus/missing
```

第二条的 HTTP 状态码是 200，body 里 `status` 是 0，`data` 是 `[]`。`-D -` 把响应头打出来，用来确认状态码不是 404 或 500。

## 作业

把 `Fail` 里的 `[]any{}` 临时改成 `nil`，跑测试，看它怎么失败。然后改回去。这个失败就是以后审查 JSON 时要找的那一种。

## 检查点

- `go test ./pkg/response` 通过
- 失败接口的 HTTP 状态码是 200
- 失败 body 里能看到 `"data":[]`

## 下一课

[第38课：分层怎么接线](./day38-layers.md)
