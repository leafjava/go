# 第4.1课：结构体 Tag 与 JSON 序列化

> 学习时间：1-2小时 | 难度：⭐⭐

## 📋 本课目标

- 理解结构体 tag 的作用
- 掌握 `json.Marshal` / `json.Unmarshal` 用法
- 学会常用的 tag 选项（`omitempty`、`-`、嵌套等）
- 能在 Web3 场景中处理 RPC 响应、配置文件、缓存

## 1. 为什么需要 JSON 序列化？

在 Web3 开发中，**结构体和 JSON 字符串的互相转换**几乎无处不在：

- 调用以太坊/TON RPC 节点，返回的是 **JSON 字符串**
- 配置文件（`config.json`）需要解析成结构体
- Redis 缓存、HTTP 接口、消息队列传输的都是 **JSON 字节**
- 私钥、助记词等数据有时也需要 JSON 持久化

Go 的 `encoding/json` 标准库帮我们完成这件事，关键是靠**结构体 tag**来控制映射关系。

## 2. 结构体 Tag 基础

### 什么是 Tag？

Tag 是结构体字段后面的**反引号字符串**，给反射（reflect）包用的"元数据"。

```go
package main

import "fmt"

type Wallet struct {
    Address  string  `json:"address"`
    Balance  float64 `json:"balance"`
    Network  string  `json:"network,omitempty"`
    Internal string  `json:"-"` // 密码、私钥常用：完全不参与序列化
}

func main() {
    w := Wallet{
        Address:  "0x742d35Cc6634C0532925a3b844Bc9e7595f0bEb",
        Balance:  1.5,
        Network:  "Ethereum",
        Internal: "my-secret-key", // 不会出现在 JSON 里
    }

    fmt.Printf("%+v\n", w)
}
```

### 常用 Tag 选项

| Tag 写法 | 作用 | 典型场景 |
|---------|------|----------|
| `` `json:"address"` `` | 序列化为指定字段名（小写更通用） | 对接外部 API |
| `` `json:"balance,omitempty"` `` | 零值时不输出该字段 | 节省字节、避免误判 |
| `` `json:"-"` `` | 完全不参与序列化 | 密码、私钥、缓存 key |
| `` `json:"network,omitempty"` `` | omitempty + 字段名 | 默认值不传 |

## 3. Marshal：结构体 → JSON

```go
package main

import (
    "encoding/json"
    "fmt"
)

type Wallet struct {
    Address string  `json:"address"`
    Balance float64 `json:"balance"`
    Network string  `json:"network,omitempty"` // 空字符串不输出
    Private string  `json:"-"`                 // 永远不输出
}

func main() {
    w := Wallet{
        Address: "0x742d35Cc6634C0532925a3b844Bc9e7595f0bEb",
        Balance: 1.5,
        Network: "Ethereum",
        Private: "do-not-leak",
    }

    // ① 紧凑输出（适合网络传输）
    data, err := json.Marshal(w)
    if err != nil {
        panic(err)
    }
    fmt.Println("Marshal:", string(data))
    // 输出: {"address":"0x742d35Cc...","balance":1.5,"network":"Ethereum"}
    //        ↑ Private 字段不见了

    // ② 格式化输出（适合调试、日志）
    pretty, _ := json.MarshalIndent(w, "", "  ")
    fmt.Println("MarshalIndent:")
    fmt.Println(string(pretty))
}
```

## 4. Unmarshal：JSON → 结构体

```go
package main

import (
    "encoding/json"
    "fmt"
)

type Wallet struct {
    Address string  `json:"address"`
    Balance float64 `json:"balance"`
    Network string  `json:"network,omitempty"`
}

func main() {
    // 场景1：来自 RPC 节点 / HTTP 接口的 JSON 字符串
    jsonStr := `{"address":"0xabc123","balance":2.5,"network":"TON"}`

    var w Wallet
    // ⚠️ 必须传指针 &w，否则只是修改副本
    if err := json.Unmarshal([]byte(jsonStr), &w); err != nil {
        panic(err)
    }
    fmt.Printf("解析结果: %+v\n", w)
    // 输出: 解析结果: {Address:0xabc123 Balance:2.5 Network:TON}

    // 场景2：字段缺失时使用零值
    jsonStr2 := `{"address":"0xdef456"}`
    var w2 Wallet
    json.Unmarshal([]byte(jsonStr2), &w2)
    fmt.Printf("部分字段: %+v\n", w2)
    // 输出: 部分字段: {Address:0xdef456 Balance:0 Network:}
}
```

## 5. Web3 实战

### 实战1：解析以太坊 RPC 响应

```go
package main

import (
    "encoding/json"
    "fmt"
)

// 以太坊 JSON-RPC 标准响应
type EthRPCResponse struct {
    JSONRPC string `json:"jsonrpc"`
    ID      int    `json:"id"`
    Result  string `json:"result"` // 余额通常是 16 进制字符串
}

type BalanceRequest struct {
    JSONRPC string  `json:"jsonrpc"`
    Method  string  `json:"method"`
    Params  []interface{} `json:"params"`
    ID      int     `json:"id"`
}

func main() {
    // ① 构造请求（结构体 → JSON）
    req := BalanceRequest{
        JSONRPC: "2.0",
        Method:  "eth_getBalance",
        Params:  []interface{}{"0x742d35Cc6634C0532925a3b844Bc9e7595f0bEb", "latest"},
        ID:      1,
    }
    reqJSON, _ := json.Marshal(req)
    fmt.Println("请求体:", string(reqJSON))

    // ② 模拟服务器返回的 JSON
    respJSON := `{"jsonrpc":"2.0","id":1,"result":"0x15af1d78b58c40000"}`

    var resp EthRPCResponse
    json.Unmarshal([]byte(respJSON), &resp)
    fmt.Printf("解析: %+v\n", resp)
    fmt.Println("原始 hex 结果:", resp.Result)
}
```

### 实战2：NFT 元数据互转

```go
package main

import (
    "encoding/json"
    "fmt"
)

type NFT struct {
    TokenID     int    `json:"token_id"`
    Name        string `json:"name"`
    Description string `json:"description,omitempty"`
    ImageURL    string `json:"image_url"`
    Owner       string `json:"owner"`
    Contract    string `json:"contract"`
}

func main() {
    // ① 序列化（写入文件 / 缓存 / 响应给前端）
    nft := NFT{
        TokenID:  1234,
        Name:     "Cool Ape #1234",
        ImageURL: "ipfs://QmXxx...",
        Owner:    "0xabc...",
        Contract: "0xBC4CA0EdA7647A8aB7C2061c2E118A18a936f13D",
    }
    data, _ := json.MarshalIndent(nft, "", "  ")
    fmt.Println("NFT JSON:")
    fmt.Println(string(data))

    // ② 反序列化（从链上 / IPFS 读到的元数据）
    rawJSON := `{
        "token_id": 5678,
        "name": "Punk #5678",
        "image_url": "ipfs://QmYyy...",
        "owner": "0xdef...",
        "contract": "0xb47e3cd837dDF8e4c57F05d70Ab865de6e193BBB"
    }`
    var loaded NFT
    if err := json.Unmarshal([]byte(rawJSON), &loaded); err != nil {
        panic(err)
    }
    fmt.Printf("\n加载成功: %+v\n", loaded)
}
```

### 实战3：配置文件加载

```go
package main

import (
    "encoding/json"
    "fmt"
    "os"
)

type Config struct {
    Server   ServerConfig   `json:"server"`
    Database DatabaseConfig `json:"database"`
    LogLevel string         `json:"log_level,omitempty"`
}

type ServerConfig struct {
    Host string `json:"host"`
    Port int    `json:"port"`
}

type DatabaseConfig struct {
    DSN      string `json:"dsn"`
    MaxConns int    `json:"max_conns"`
}

func main() {
    // 模拟从文件读取
    configJSON := `{
        "server": {"host": "0.0.0.0", "port": 8080},
        "database": {"dsn": "postgres://localhost:5432/web3", "max_conns": 100}
    }`

    var cfg Config
    if err := json.Unmarshal([]byte(configJSON), &cfg); err != nil {
        panic(err)
    }
    fmt.Printf("配置: %+v\n", cfg)
    fmt.Printf("服务将启动在 %s:%d\n", cfg.Server.Host, cfg.Server.Port)

    // 实际项目用 os.ReadFile
    _ = os.ReadFile // 假装读了
}
```

## 6. 嵌套与复杂结构

```go
package main

import (
    "encoding/json"
    "fmt"
)

// 嵌套结构体：JSON 字段也是对象
type Transaction struct {
    Hash     string  `json:"hash"`
    From     string  `json:"from"`
    To       string  `json:"to"`
    Amount   float64 `json:"amount"`
    GasUsed  int64   `json:"gas_used,omitempty"`
    Metadata Meta    `json:"metadata"` // 嵌套
}

type Meta struct {
    Network   string `json:"network"`
    Timestamp int64  `json:"timestamp"`
}

func main() {
    tx := Transaction{
        Hash:     "0xabc123",
        From:     "0x111...",
        To:       "0x222...",
        Amount:   0.5,
        GasUsed:  21000,
        Metadata: Meta{Network: "Ethereum", Timestamp: 1704067200},
    }

    data, _ := json.MarshalIndent(tx, "", "  ")
    fmt.Println(string(data))
    // 嵌套会被展开为 JSON 对象
}
```

## 7. 常见坑

### 坑1：Unmarshal 必须传指针 ❌

```go
var w Wallet
json.Unmarshal(data, w)    // ❌ 错误：值传递，反序列化无效
json.Unmarshal(data, &w)   // ✅ 正确：传指针
```

### 坑2：未导出字段无法序列化

```go
type Wallet struct {
    Address string `json:"address"` // ✅ 可序列化
    private string `json:"private"` // ❌ 小写开头，无法被 json 包访问
}
```

### 坑3：忽略未知字段（默认行为）

```go
// JSON 中多出的字段会被默默忽略
jsonStr := `{"address":"0xabc","balance":1.0,"unknown_field":"xxx"}`
// 不会报错，unknown_field 直接被丢弃
```

### 坑4：数字精度丢失

```go
// 金额很大的 wei（整数）用 float64 解析会丢精度
amount := 1000000000000000000 // 1 ETH = 10^18 wei
// ❌ float64: 1e+18（精度已丢）
// ✅ 解决方案：用 string 或 math/big.Int
type Balance struct {
    Wei string `json:"wei"` // 保留为字符串
}
```

## 8. Go vs 其他语言对比

```go
// Java 方式（用 Jackson / Gson）
/*
@JsonProperty("user_name")
private String userName;

@JsonIgnore
private String password;
*/

// Go 方式
type User struct {
    UserName string `json:"user_name"`
    Password string `json:"-"` // 同样能忽略
}
```

## 9. 实用工具函数

```go
package main

import (
    "encoding/json"
    "fmt"
)

// 通用方法：把任意结构体转成 map（常用于调试）
func toMap(v interface{}) map[string]interface{} {
    data, _ := json.Marshal(v)
    var m map[string]interface{}
    json.Unmarshal(data, &m)
    return m
}

// 通用方法：深拷贝（基于 JSON 序列化）
func deepCopy(src, dst interface{}) error {
    data, err := json.Marshal(src)
    if err != nil {
        return err
    }
    return json.Unmarshal(data, dst)
}

type Wallet struct {
    Address string  `json:"address"`
    Balance float64 `json:"balance"`
}

func main() {
    w1 := Wallet{Address: "0xabc", Balance: 1.0}

    m := toMap(w1)
    fmt.Println("map:", m) // map[address:0xabc balance:1]

    w2 := Wallet{}
    deepCopy(w1, &w2)
    fmt.Printf("深拷贝: %+v\n", w2)
}
```

## 📝 作业

### 作业1：RPC 响应解析器

创建 `homework/day4.1/rpc_parser.go`，解析以下 JSON 并提取关键字段：

```go
// 输入 JSON
const ethBlockJSON = `{
    "jsonrpc": "2.0",
    "id": 1,
    "result": {
        "number": "0x11e1d30",
        "hash": "0xabc123...",
        "timestamp": "0x6553c8a0",
        "transactions": ["0xtx1...", "0xtx2..."]
    }
}`

// TODO: 定义结构体解析 result
// TODO: 提取区块号（hex 转 int）、交易数量
```

### 作业2：钱包导出/导入

```go
// TODO: 定义 WalletExport 结构体
//  - Address (json: "address")
//  - Balance (json: "balance")
//  - Version (json: "version", omitempty)
//
// TODO: 实现 Export() ([]byte, error) 方法
// TODO: 实现 Import(data []byte) error 方法
```

### 作业3：缓存层封装

```go
// TODO: 写一个 CacheStore 泛用缓存
// Set(key string, value interface{}) error    // 序列化为 JSON 存内存 map
// Get(key string, dst interface{}) error      // 取出并反序列化到 dst
```

## 🎯 检查点

完成本课后，你应该能够：
- ✅ 解释结构体 tag 的作用
- ✅ 使用 `json.Marshal` 把结构体转 JSON
- ✅ 使用 `json.Unmarshal` 把 JSON 转结构体（记住传指针）
- ✅ 熟练使用 `omitempty` 和 `-`
- ✅ 处理 Web3 场景的 RPC 响应、配置、缓存

## 💡 重点提示

1. **Unmarshal 必须传指针**：传值是无效操作
2. **未导出字段（小写）无法序列化**：`json` 包访问不到
3. **`omitempty` 用于零值判断**：0、""、false、nil 都会被视为"空"
4. **大数字用 string**：避免 `float64` 精度丢失（web3 金额常用 wei 字符串）
5. **未知字段默认忽略**：如果想严格校验，用 `json.Decoder` + `DisallowUnknownFields()`

## 📚 扩展阅读

- [Go 官方文档 - encoding/json](https://pkg.go.dev/encoding/json)
- [Go by Example - JSON](https://gobyexample.com/json)
- [Go 语言圣经 - 第4.7节 JSON](https://gopl-zh.github.io/ch4/ch4-05.html)

## ⏭️ 下一课

[第5课：指针（重点）](./day5-pointers.md)
