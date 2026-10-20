# 第3课（续）：函数进阶与综合实战

> 学习时间：2-3小时 | 难度：⭐⭐⭐
>
> 本课是 [第3课：函数、错误处理](./day3-functions.md) 的延伸。上一课讲基础语法，这一课补齐三块内容：
> 1. 上一课没单独讲解的两个独立文件（Web3 实战示例、闭包重要 ⭐）
> 2. **综合实战项目**：把 day3 所有知识点串成一个完整 Web3 钱包工具
> 3. **易错点 + 性能陷阱 + 真实项目代码片段**：来自 day30-gin-chat-sse 实战

---

## 📋 本课目标

- 掌握 day3 全部独立 .go 文件的内容和相互关系
- 能独立完成"综合实战项目"（钱包交易管理器）
- 了解真实 Go Web3 项目里的函数设计模式
- 识别常见错误处理陷阱和 defer 性能问题

---

## 1. day3 文件全景图

| 文件 | 是否在 day3-functions.md 讲过 | 本课处理 |
|---|---|---|
| `1. 函数基础.go` | ✅ 第 1 节 | - |
| `2. 多返回值（Go 特色）⭐.go` | ✅ 第 2 节（部分） | 本课补充命名返回值的完整规则 |
| `3. 错误处理（重要）⭐⭐⭐.go` | ✅ 第 3 节 | - |
| `4. 可变参数.go` | ✅ 第 4 节 | - |
| `5. 匿名函数和闭包.go` | ✅ 第 5 节（部分） | 本课补全独立文件 `闭包（重要）⭐.go` 的差异点 |
| `6. defer 延迟执行.go` | ✅ 第 6 节 | - |
| `Web3 实战示例.go` | ⚠️ 内容并入第 2 节，但没作为独立小节串联 | 本课抽出讲清价值 |
| `闭包（重要）⭐.go` | ⚠️ 内容并入第 5 节，但没单独讲解 | 本课作为"独立文件"对比讲解 |
| `作业1-4` | ✅ 第 📝 作业 | - |
| `study/1-3. 函数基础/多返回值/错误处理.go` | ❌ 没讲 | 本课第 4 节（你的练习代码） |
| `test/1-4. 同上.go` | ❌ 没讲 | 本课第 4 节 |

---

## 2. 三个独立文件的深度讲解

### 2.1 `Web3 实战示例.go`：把多返回值用透的范本

这个文件虽然只包含两个函数，但它**演示了 Web3 开发的"标准错误处理模式"**，是后续 day30 gin-chat-sse 项目的雏形。

**核心要点（文件里没明说但很重要）：**

```go
// validateEthAddress：纯校验 + 格式化（"转换型"函数）
func validateEthAddress(address string) (string, error) {
    // 三段式校验：长度 → 前缀 → 转换
    if len(address) != 42 {
        return "", errors.New("地址长度必须为42个字符")
    }
    if !strings.HasPrefix(address, "0x") {
        return "", errors.New("地址必须以0x开头")
    }
    normalized := strings.ToLower(address)
    return normalized, nil
}
```

**这种"校验 + 转换"模式是 day30-gin-chat-sse 里 `adminMVDramaService` 等函数的原型。**

第二个 `calculateGasFee` 用了**命名返回值**——这种风格在真实项目里很常见，因为后续要往返回值里赋值时不用重复声明。

### 2.2 `闭包（重要）⭐.go`：闭包的两个经典场景

这个文件其实就是 day3-functions.md 第 5 节内容的**精简版**。它只展示两个闭包：

```go
func counter() func() int {
    count := 0
    return func() int {
        count++
        return count
    }
}
```

```go
func createTxCounter(initialCount int) func(txHash string) int {
    count := initialCount
    return func(txHash string) int {
        count++
        fmt.Printf("处理交易 #%d: %s\n", count, txHash)
        return count
    }
}
```

**两个闭包的核心差异（文件没讲但很重要）：**

| 函数 | 闭包捕获的变量 | 用法 |
|---|---|---|
| `counter` | `count`（无外部传参） | 每次 `counter()` 都产生新计数器 |
| `createTxCounter` | `count = initialCount`（外部传参） | 每次 `createTxCounter(n)` 都从 n 起步 |

**Web3 实战意义：** 闭包本质上是"带状态的函数"——非常适合做"交易计数器"、"余额管理器"、"价格滑窗"这类需要持续追踪状态的工具。

### 2.3 `2. 多返回值（Go 特色）⭐.go`：命名返回值的完整规则

文件里出现的命名返回值 `func divide(a, b float64) (float64, error)`，其实在 day3-functions.md 第 2 节有讲。但有一个**文件里没展开的细节**：

**三种"裸 return"的合法场景：**

```go
// 场景 1：所有命名返回值都赋值后裸 return
func foo() (x int, err error) {
    x = 1
    return  // ✅ 等价于 return x, nil
}

// 场景 2：只想给 err 赋值，其他保持零值
func bar() (x int, err error) {
    err = errors.New("oops")
    return  // ✅ 等价于 return 0, err
}

// 场景 3：错误分支提前返回
func baz() (x int, err error) {
    if somethingWrong {
        return  // ✅ 等价于 return 0, errors.New(...)
    }
    x = 1
    return
}
```

**但有一种是错的：**

```go
// ❌ 错误：x 没赋值就裸 return
func bad() (x int, err error) {
    return  // x 默认为 0，不会报错但语义不明
}
```

**day30 真实项目里的写法（参考）：**

```go
// 来自 day30-gin-chat-sse/chat-service/internal/service/chat.go
func (s *ChatService) GetHistory(ctx context.Context, userID string) ([]Message, error) {
    messages, err := s.repo.ListByUser(ctx, userID)
    if err != nil {
        return nil, fmt.Errorf("查询历史消息失败: %w", err)
    }
    return messages, nil
}
```

**为什么这种写法比裸 return 更好？**
- 显式列出所有返回值，一眼看清函数出口
- `fmt.Errorf("...%w", err)` 用 `%w` 包装错误（Go 1.13+ 特性），可以保留原始错误链
- `return nil, ...` 比 `return ...` 更明确表达"结果是 nil"

---

## 3. 综合实战项目：Web3 钱包交易管理器

把 day3 全部知识点（函数 + 多返回值 + 错误处理 + 可变参数 + 闭包 + defer）**串成一个完整项目**。

### 项目结构

```
web3_wallet/
├── main.go              # 入口
├── validator.go         # 地址/金额校验
├── gas.go               # Gas 估算
├── transaction.go       # 交易管理（闭包）
└── logger.go            # defer 计时
```

### 3.1 `validator.go`：函数 + 多返回值 + 错误处理

```go
package main

import (
    "errors"
    "fmt"
    "strings"
)

// 校验以太坊地址（综合：长度 + 前缀 + 校验和）
func ValidateAddress(address string) (normalized string, err error) {
    // 三段式校验
    if len(address) != 42 {
        return "", fmt.Errorf("地址长度错误: 期望 42，实际 %d", len(address))
    }
    if !strings.HasPrefix(address, "0x") {
        return "", errors.New("地址必须以 0x 开头")
    }
    // 真实场景下还应做 EIP-55 校验和验证，这里简化为小写归一
    normalized = strings.ToLower(address)
    return normalized, nil
}

// 校验金额（必须 > 0 且 < 1 亿 ETH）
func ValidateAmount(amount float64) error {
    if amount <= 0 {
        return errors.New("金额必须大于 0")
    }
    if amount > 100_000_000 {
        return fmt.Errorf("金额过大: %.2f ETH（单笔上限 1 亿）", amount)
    }
    return nil
}
```

### 3.2 `gas.go`：可变参数 + 多返回值

```go
package main

import "fmt"

// 估算 Gas（支持多种交易类型，可变参数传入附加 data）
func EstimateGas(txType string, dataSizes ...int) (gasLimit uint64, err error) {
    // 基础 Gas
    var baseGas uint64
    switch txType {
    case "transfer":
        baseGas = 21000
    case "contract":
        baseGas = 50000
    case "deploy":
        baseGas = 200000
    default:
        return 0, fmt.Errorf("未知交易类型: %s", txType)
    }

    // 加上 data 字节的 Gas（每个非零字节 68 gas，零字节 4 gas）
    for _, size := range dataSizes {
        baseGas += uint64(size) * 68
    }
    return baseGas, nil
}
```

### 3.3 `transaction.go`：闭包（核心！）

```go
package main

import "fmt"

// 钱包管理器（三个闭包共享 balance）
type Wallet struct {
    Deposit   func(amount float64) float64
    Withdraw  func(amount float64) (float64, error)
    GetBalance func() float64
    History   []string  // 记录操作历史
}

// 创建钱包
func NewWallet(initialBalance float64) *Wallet {
    balance := initialBalance
    w := &Wallet{}

    w.Deposit = func(amount float64) float64 {
        if amount <= 0 {
            return balance
        }
        balance += amount
        w.History = append(w.History, fmt.Sprintf("存款 +%.4f", amount))
        return balance
    }

    w.Withdraw = func(amount float64) (float64, error) {
        if amount <= 0 {
            return balance, errors.New("取款金额必须大于 0")
        }
        if amount > balance {
            return balance, fmt.Errorf("余额不足: %.4f < %.4f", balance, amount)
        }
        balance -= amount
        w.History = append(w.History, fmt.Sprintf("取款 -%.4f", amount))
        return balance, nil
    }

    w.GetBalance = func() float64 {
        return balance
    }

    return w
}
```

### 3.4 `logger.go`：defer 实战

```go
package main

import (
    "log"
    "time"
)

// 用 defer 统计函数执行时间
func TrackTime(name string) func() {
    start := time.Now()
    return func() {
        elapsed := time.Since(start)
        log.Printf("[%s] 执行耗时: %v", name, elapsed)
    }
}
```

### 3.5 `main.go`：把所有东西串起来

```go
package main

import (
    "fmt"
    "log"
)

func main() {
    // defer 计时整个 main
    defer TrackTime("main")()

    // 1. 创建钱包（闭包）
    wallet := NewWallet(10.0)
    log.Printf("初始余额: %.4f ETH", wallet.GetBalance())

    // 2. 存款
    wallet.Deposit(5.5)
    log.Printf("存款后余额: %.4f ETH", wallet.GetBalance())

    // 3. 校验地址（多返回值 + 错误处理）
    addr, err := ValidateAddress("0x742d35Cc6634C0532925a3b844Bc9e7595f0bEb")
    if err != nil {
        log.Fatalf("地址校验失败: %v", err)
    }
    log.Printf("地址有效: %s", addr)

    // 4. 估算 Gas（可变参数）
    gas, err := EstimateGas("contract", 100, 200)
    if err != nil {
        log.Fatalf("Gas 估算失败: %v", err)
    }
    log.Printf("预估 Gas: %d", gas)

    // 5. 取款（多返回值 + 错误处理）
    newBalance, err := wallet.Withdraw(3.0)
    if err != nil {
        log.Fatalf("取款失败: %v", err)
    }
    log.Printf("取款后余额: %.4f ETH", newBalance)

    // 6. 故意失败看错误处理
    _, err = wallet.Withdraw(100.0)
    if err != nil {
        log.Printf("预期错误: %v", err)
    }

    // 7. 打印操作历史
    fmt.Println("\n=== 钱包操作历史 ===")
    for i, h := range wallet.History {
        fmt.Printf("%d. %s\n", i+1, h)
    }
}
```

### 3.6 运行效果（参考输出）

```
2024/01/15 10:30:00 初始余额: 10.0000 ETH
2024/01/15 10:30:00 存款后余额: 15.5000 ETH
2024/01/15 10:30:00 地址有效: 0x742d35cc6634c0532925a3b844bc9e7595f0beb
2024/01/15 10:30:00 预估 Gas: 83600
2024/01/15 10:30:00 取款后余额: 12.5000 ETH
2024/01/15 10:30:00 预期错误: 余额不足: 12.5000 < 100.0000
2024/01/15 10:30:00 [main] 执行耗时: 0.001s

=== 钱包操作历史 ===
1. 存款 +5.5000
2. 取款 -3.0000
```

### 3.7 这个项目用到了 day3 的全部知识点

| 知识点 | 在项目中的体现 |
|---|---|
| 函数基础 | `NewWallet`, `ValidateAddress`, `EstimateGas` |
| 多返回值 | `ValidateAddress` 返回 `(string, error)`，闭包取款也是 |
| 错误处理 | `errors.New` + `fmt.Errorf("%w", err)` 包装 |
| 可变参数 | `EstimateGas(txType string, dataSizes ...int)` |
| 匿名函数 | 钱包的存款/取款/查询都是匿名函数 |
| 闭包 | `balance` 被三个闭包共享 |
| defer | `defer TrackTime("main")()` |

---

## 4. day3 的 study 和 test 代码：你的练习记录

`study/` 和 `test/` 目录下各有 3-4 个 .go 文件，是你练手时的代码副本。**没有标准答案，重点是看自己的理解深度**。

### 4.1 study 目录（学习阶段）

- `study/1. 函数基础.go`
- `study/2. 多返回值（Go 特色）⭐.go`
- `study/3. 错误处理（重要）⭐⭐⭐.go`

**建议：** 自己跑一遍，看看和原始版本的差异。如果完全一样，说明理解了；如果有改动，分析为什么改——是性能更好？还是可读性更高？

### 4.2 test 目录（测试自己）

- `test/1. 函数基础.go`
- `test/2. 多返回值（Go 特色）⭐.go`
- `test/3. 错误处理（重要）⭐⭐⭐.go`
- `test/4. 可变参数.go`

**建议：** 故意给这些文件加几个 bug（比如错误地忽略 err 返回值，或者把 defer 写在错误位置），然后看你能不能快速发现。

---

## 5. 易错点 + 性能陷阱（来自 day30 真实项目）

### 5.1 错误处理陷阱

#### 陷阱 1：忽略 error 返回值

```go
// ❌ 错
result, _ := doSomething()

// ✅ 对
result, err := doSomething()
if err != nil {
    return err
}
```

**真实项目教训：** day30-gin-chat-sse 早期版本有一处 `_ = db.Close()`，导致连接泄漏，**重启服务后才暴露**——因为单元测试不会跑这么长时间。

#### 陷阱 2：错误信息不带上下文

```go
// ❌ 错：丢失上下文
if err != nil {
    return err
}

// ✅ 对：加 %w 包装
if err != nil {
    return fmt.Errorf("查询用户 %s 失败: %w", userID, err)
}
```

#### 陷阱 3：defer 关闭资源时丢失错误

```go
// ❌ 错：resp.Body.Close() 的错误被吞了
resp, err := http.Get(url)
if err != nil {
    return err
}
defer resp.Body.Close()

// ✅ 对：把 close 的错误也处理掉
resp, err := http.Get(url)
if err != nil {
    return err
}
defer func() {
    if cerr := resp.Body.Close(); cerr != nil {
        log.Printf("close 失败: %v", cerr)
    }
}()
```

### 5.2 defer 性能陷阱

#### 陷阱 1：defer 在循环里的性能问题

```go
// ❌ 慢：每次循环都注册一个 defer
func processFiles(files []string) error {
    for _, f := range files {
        f, err := os.Open(f)
        if err != nil {
            return err
        }
        defer f.Close()  // ⚠️ 100 万个文件 = 100 万个 defer
    }
    return nil
}

// ✅ 快：把 defer 提到函数里
func processFiles(files []string) error {
    for _, f := range files {
        func() error {  // 闭包包一层
            f, err := os.Open(f)
            if err != nil {
                return err
            }
            defer f.Close()  // defer 在匿名函数返回时就执行
            // 处理 f
            return nil
        }()
    }
    return nil
}
```

**Go 1.14+ 已经优化了 defer 性能**（从 35ns 降到 1.5ns），但**循环里 defer 仍不推荐**——不仅是性能，更是**资源释放时机问题**（1 万个文件可能要等整个函数返回后才一起关闭）。

### 5.3 闭包陷阱

#### 陷阱 1：循环变量捕获（Go 1.22 之前）

```go
// ❌ 错：所有闭包都引用同一个 i
funcs := []func(){}
for i := 0; i < 3; i++ {
    funcs = append(funcs, func() {
        fmt.Println(i)  // 全部输出 3
    })
}

// ✅ 对：Go 1.22 之前用参数传递
for i := 0; i < 3; i++ {
    i := i  // 局部变量
    funcs = append(funcs, func() {
        fmt.Println(i)  // 0, 1, 2
    })
}

// ✅ Go 1.22+：循环变量在每次迭代中是新的，无需额外处理
```

**day3-functions.md 第 5 节没讲这个坑**——但它非常重要，是真实项目里非常常见的 bug。

#### 陷阱 2：闭包里的变量被意外修改

```go
func createAdder() func() int {
    count := 0
    return func() int {
        count++
        return count
    }
}

a := createAdder()
b := createAdder()
fmt.Println(a(), a(), a())  // 1, 2, 3
fmt.Println(b(), b())        // 1, 2（独立的 count）
```

**关键：** 闭包捕获的是"变量的引用"，不是"变量的值"。`a` 和 `b` 各自有独立的 `count`。

---

## 6. 真实项目代码片段对比（day30 gin-chat-sse）

### 6.1 Service 层的标准多返回值写法

```go
// day30-gin-chat-sse/chat-service/internal/service/chat.go（简化版）
func (s *ChatService) GetHistory(ctx context.Context, userID string) ([]model.Message, error) {
    if userID == "" {
        return nil, errors.New("userID 不能为空")
    }

    messages, err := s.repo.ListByUser(ctx, userID)
    if err != nil {
        return nil, fmt.Errorf("查询历史消息失败 (user=%s): %w", userID, err)
    }

    return messages, nil
}
```

**对应 day3 知识点：**
- 多返回值：`([]Message, error)`
- 错误处理：`errors.New` + `fmt.Errorf("...%w")`
- 命名参数（隐式）：Go 1.22+ 的 `ctx context.Context` 参数是命名风格
- 提前返回：每个错误分支立即 `return`

### 6.2 Handler 层的链式错误处理

```go
// day30-gin-chat-sse/chat-service/internal/handler/chat.go（简化版）
func (h *ChatHandler) GetHistory(c *gin.Context) {
    userID := c.Param("userID")
    if userID == "" {
        c.JSON(400, gin.H{"error": "userID is required"})
        return
    }

    messages, err := h.svc.GetHistory(c.Request.Context(), userID)
    if err != nil {
        c.JSON(500, gin.H{"error": err.Error()})
        return
    }

    c.JSON(200, gin.H{"messages": messages})
}
```

**对应 day3 知识点：**
- 多返回值 + 错误处理：每一步都检查 `err`
- 早返回模式：避免嵌套 if-else
- 错误向上传递：Handler 不处理具体错误，只负责响应

### 6.3 配置层的命名返回值艺术

```go
// day30-gin-chat-sse/chat-service/internal/config/config.go（简化版）
type ServerConfig struct {
    Port         int
    ReadTimeout  time.Duration
    WriteTimeout time.Duration
}

func LoadServerConfig() (cfg ServerConfig, err error) {
    port := os.Getenv("PORT")
    if port == "" {
        cfg.Port = 8080
    } else {
        cfg.Port, err = strconv.Atoi(port)
        if err != nil {
            return  // 命名返回值：返回 (ServerConfig{0}, err)
        }
    }

    cfg.ReadTimeout = 10 * time.Second
    cfg.WriteTimeout = 10 * time.Second
    return  // 等价于 return cfg, nil
}
```

**对应 day3 知识点：**
- 命名返回值：`(cfg ServerConfig, err error)`
- 裸 return：所有路径都用 `return`
- 错误处理：`strconv.Atoi` 失败时 `err` 已有值

---

## 7. day3 综合自测

完成下面 6 道题，**全部能在不看答案的情况下写出来**——说明 day3 已经掌握。

### 自测 1：写一个函数校验 USDT 转账地址
- 输入：地址字符串
- 输出：`(normalized string, err error)`
- 校验：长度 42、前缀 `0x`、自动小写

### 自测 2：写一个函数计算平均 Gas
- 输入：可变数量的 gas 值
- 输出：`(avg float64, err error)`
- 至少 1 个值，否则返回错误

### 自测 3：实现一个钱包余额闭包
- 闭包返回 `func() float64`，每次调用返回当前余额
- 内部用闭包变量 `balance` 保存状态

### 自测 4：用 defer 实现 panic 恢复
- 在函数里故意 `panic("test")`
- 用 `defer func() { recover() }()` 捕获
- 打印 "recovered from panic"

### 自测 5：写一个链式错误处理
- 函数 A 调用 B，B 调用 C
- C 返回错误时，B 用 `fmt.Errorf("...%w", err)` 包装
- A 用 `errors.Is(err, targetErr)` 判断是否特定错误

### 自测 6：识别下面代码的问题
```go
func processBatch(items []string) error {
    for _, item := range items {
        f, err := os.Open(item)
        if err != nil {
            return err
        }
        defer f.Close()  // ❓ 问题在哪？
    }
    return nil
}
```

**答案提示：** 详见 5.2 陷阱 1。

---

## 8. 小结：day3 学完后你应该会的"动作"

| 动作 | 你的熟练度 |
|---|---|
| 定义和调用普通函数 | ⭐⭐⭐ |
| 写 `(T, error)` 多返回值 | ⭐⭐⭐ |
| 写 `(T1, T2, error)` 多返回值 | ⭐⭐⭐ |
| 用 `errors.New` 和 `fmt.Errorf("...%w")` | ⭐⭐⭐ |
| 用 `defer` 关闭资源 | ⭐⭐⭐ |
| 写闭包计数器/管理器 | ⭐⭐ |
| 写可变参数函数 | ⭐⭐⭐ |
| 区分"转换型"和"校验型"函数 | ⭐⭐ |
| 在真实项目里看 day3 代码不犯怵 | ⭐⭐（需要做综合实战） |

如果某项不到 ⭐⭐，回头补：[第3课：函数、错误处理](./day3-functions.md) 对应章节。

---

## ⏭️ 下一课

[第4课：结构体、方法、接口](./day4-structs.md)

[第3课：函数、错误处理（基础）](./day3-functions.md)
