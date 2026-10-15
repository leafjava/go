# 第5课：指针（重点）

> 学习时间：2-3小时 | 难度：⭐⭐⭐

## 📋 本课目标

- 理解指针的概念和作用
- 掌握指针的声明和使用
- 理解值传递和指针传递的区别
- 避免常见的指针错误

## 1. 指针基础

### 什么是指针？

```go
package main

import "fmt"

func main() {
    // 普通变量
    age := 23
    fmt.Println("age 的值:", age)
    fmt.Println("age 的地址:", &age)  // & 取地址符
    
    // 指针变量（存储地址）
    var ptr *int = &age  // * 声明指针类型
    fmt.Println("ptr 的值（地址）:", ptr)
    fmt.Println("ptr 指向的值:", *ptr)  // * 解引用
    
    // 通过指针修改值
    *ptr = 24
    fmt.Println("修改后 age 的值:", age)  // 24
}
```

### 指针语法

```go
package main

import "fmt"

func main() {
    // 声明指针
    var p1 *int        // nil 指针
    var p2 *string
    var p3 *float64
    
    fmt.Println(p1, p2, p3)  // <nil> <nil> <nil>
    
    // 创建指针
    name := "林燊"
    p2 = &name
    
    balance := 100.5
    p3 = &balance
    
    // 使用 new 创建指针
    p1 = new(int)
    *p1 = 42
    
    fmt.Println(*p1, *p2, *p3)
}
```

## 2. 值传递 vs 指针传递

### 值传递（复制）

```go
package main

import "fmt"

type Wallet struct {
    Balance float64
}

// 值传递：不会修改原始数据
func depositValue(w Wallet, amount float64) {
    w.Balance += amount
    fmt.Println("函数内余额:", w.Balance)
}

func main() {
    wallet := Wallet{Balance: 100.0}
    
    depositValue(wallet, 50.0)
    fmt.Println("函数外余额:", wallet.Balance)  // 100.0（未改变）
}
```

### 指针传递（引用）⭐

```go
package main

import "fmt"

type Wallet struct {
    Balance float64
}

// 指针传递：会修改原始数据
func depositPointer(w *Wallet, amount float64) {
    w.Balance += amount  // 自动解引用，等价于 (*w).Balance
    fmt.Println("函数内余额:", w.Balance)
}

func main() {
    wallet := Wallet{Balance: 100.0}
    
    depositPointer(&wallet, 50.0)
    fmt.Println("函数外余额:", wallet.Balance)  // 150.0（已改变）
}
```

### Go vs Java 对比

```go
// Java 方式（对象默认是引用传递）
/*
public void deposit(Wallet wallet, double amount) {
    wallet.balance += amount;  // 会修改原对象
}
*/

// Go 方式（需要显式使用指针）
func deposit(w *Wallet, amount float64) {
    w.Balance += amount
}
```

### 2.3 指针符号速查：`&` 和 `*` 的配对（前端转 Go 必看）

> 如果你看到 `depositPointer(&wallet, 50.0)` 和 `func depositPointer(w *Wallet, ...)` 里的 `&` 和 `*` 不知道什么意思，这一节给你讲透。

#### 先把 `&` 和 `*` 的两种含义列出来

| 符号 | 在变量前 | 在类型前 |
|------|---------|---------|
| `&` | **取地址**（拿到变量的"门牌号"） | ❌ 不能用在类型前 |
| `*` | **解引用**（通过门牌号找到人） | **声明指针类型**（这是个"装门牌号"的盒子） |

#### 你的代码里这两个符号是怎么配合的

```go
wallet := Wallet{Balance: 100.0}        // wallet 是变量（一个真实的盒子）

depositPointer(&wallet, 50.0)            // 调用：&wallet → 拿地址

func depositPointer(w *Wallet, amount float64) {  // 声明：w *Wallet → w 装的是地址
    w.balance += amount                  // w 已经是地址，直接用 w.balance 改数据
}
```

**关键：`&wallet` 和 `w *Wallet` 是配对出现的：**

```
&wallet       →  把 wallet 的地址拿出来（变量 → 地址）
w *Wallet     →  w 装的是地址（声明参数类型）
```

#### 用"快递地址"比喻

```go
wallet := Wallet{Balance: 100.0}  // wallet 是你家，里面住着 100 元

// &wallet：抄下你家的地址（"广州市天河区xx路1号"）
addr := &wallet

// w *Wallet：把地址写在快递单上
// 快递员看地址就能找到你家
func depositPointer(w *Wallet, amount float64) {
    w.balance += amount  // 快递员按地址找到你家，往里加 50 元
}
```

**`&wallet` = 抄地址**
**`w *Wallet` = 快递员拿着地址**

#### 跟 JS 对比（前端友好版）

```javascript
// JavaScript：对象默认就是"引用传递"
const wallet = { balance: 100 }

function deposit(w, amount) {
    w.balance += amount  // 改的是原对象
}

deposit(wallet, 50)
console.log(wallet.balance)  // 150
```

```go
// Go：默认是"值传递"（复制一份）
wallet := Wallet{Balance: 100}

// ❌ 不用指针：传的是"复印件"
func depositValue(w Wallet, amount float64) {
    w.Balance += amount  // 改的是复印件，原件不变
}
depositValue(wallet, 50)
fmt.Println(wallet.Balance)  // 还是 100，没改到原件

// ✅ 用指针：传的是"地址"，能改原件
func depositPointer(w *Wallet, amount float64) {
    w.Balance += amount  // 通过地址改原件
}
depositPointer(&wallet, 50)
fmt.Println(wallet.Balance)  // 150，改到了
```

**Go 比 JS 严格：JS 默认就传引用，Go 必须显式写 `&` 和 `*` 才能"像 JS 一样"。**

#### 把那 4 行代码逐步拆解

```go
wallet := Wallet{Balance: 100.0}
//  ↑ wallet 是个变量，装着 {Balance: 100}
//  ↑ 在内存里有个地址，比如 0xc0000123
```

```go
depositPointer(&wallet, 50.0)
//              ↑
//              &wallet 拿到 wallet 的地址 = 0xc0000123
//              把这个地址传给函数
```

```go
func depositPointer(w *Wallet, amount float64) {
//               ↑
//               w 是个变量，类型是 *Wallet（指针类型）
//               w 里装的是地址 = 0xc0000123
//               *Wallet = "这是装 Wallet 地址的盒子"
    w.balance += amount
//    ↑
//    w 是个地址（0xc0000123），Go 自动"按图索骥"找到原 wallet
//    然后改它的 Balance 字段
}
```

#### 完整流程图

```
内存里的状态：

wallet 变量 (地址 0xc0000123)
┌──────────────────┐
│ Balance: 100     │  ← 原始数据
└──────────────────┘

&wallet
   ↓
拿到地址 0xc0000123


depositPointer(&wallet, 50.0)  →  w = 0xc0000123


func depositPointer(w *Wallet, ...) {
    w.balance += amount
    ↑       ↑
    │       └── amount = 50
    │
    └── w 是地址，自动找原数据 → 找到 wallet → 改它的 Balance
}

改完后：
wallet 变量 (地址 0xc0000123)
┌──────────────────┐
│ Balance: 150     │  ← 改了！
└──────────────────┘
```

#### 常见困惑：`&` 放哪、`*` 放哪？

| 场景 | 写法 | 你在哪一侧 |
|------|------|----------|
| 调用函数时 | `depositPointer(&wallet, 50.0)` | 调用方写 `&` |
| 函数声明参数 | `func depositPointer(w *Wallet, ...)` | 被调用方写 `*` |
| 函数内改字段 | `w.balance += amount` | 直接用 `w`，不用加 `*` |
| 赋值给指针变量 | `p := &wallet` | 右边写 `&` |
| 声明指针变量 | `var p *Wallet` | 左边写 `*` |
| 解引用取值 | `*p` | 变量前写 `*` |

**记不住就记一句：调用方写 `&`，被调用方写 `*`，成对出现。**

#### 一句话总结

| 写法 | 含义 | 你是谁 |
|------|------|--------|
| `&wallet` | **取地址**（抄门牌号） | 调用方：把地址交出去 |
| `w *Wallet` | **声明指针类型**（盒子装的是地址） | 被调用方：拿到地址 |
| `w.balance` | **自动解引用**（按地址找数据） | Go 帮你做的事 |

**对照 JS 一句话总结：JS 默认传引用，Go 必须显式写 `&` 和 `*` 才能"像 JS 一样"修改原数据。**

### 2.4 什么时候必须用 `&`？（判断流程）

> 看完 `&` 和 `*` 的语法后，最常见的疑问是："我能不能直接 `&wallet.Balance += 50`？"
> 这一节给你一个清晰的判断流程。

#### 核心原则

> **能直接访问变量 → 直接改，根本不用 `&`**
> **够不到原变量（跨函数）→ 才必须用 `&`**

#### 用代码演示三种场景

##### 场景 1：你能直接访问 wallet（最常见）

```go
wallet := Wallet{Balance: 100}

// ✅ 直接改，最简单
wallet.Balance += 50
fmt.Println(wallet.Balance)  // 150
```

**为什么不用 `&`？** 你就在 wallet 所在的作用域里，根本不需要绕一圈。

##### 场景 2：跨函数改数据（必须用 `&`）

```go
wallet := Wallet{Balance: 100}

// ✅ 跨函数时必须用 &，把地址交出去
deposit(&wallet, 50)
fmt.Println(wallet.Balance)  // 150

func deposit(w *Wallet, amount float64) {
    w.Balance += amount  // 函数里通过 w 改原数据
}
```

**为什么要用 `&`？** 因为函数里面够不到 main 里的 wallet，只能通过地址间接访问。

##### 场景 3：`&wallet.Balance` 能写吗？（多此一举）

```go
wallet := Wallet{Balance: 100}

// 这两个写法在 Go 里都是合法的（语法上）
addr := &wallet           // 整个 wallet 的地址（类型 *Wallet）
fieldAddr := &wallet.Balance  // Balance 字段的地址（类型 *float64）

// 但你**永远不需要这样写**：

// ❌ 方案 2：先取字段地址，再解引用改（多此一举）
fieldAddr := &wallet.Balance
*fieldAddr += 50

// ✅ 方案 1：直接改（推荐）
wallet.Balance += 50
```

**为什么不写 `&wallet.Balance += 50`？**

```go
// ❌ 语法错误：&wallet.Balance 不能直接 +=
&wallet.Balance += 50  // cannot take the address of wallet.Balance
```

即使语法允许，**也**不需要**这样写**——因为你就在 wallet 所在的作用域里，直接改就完事了。

#### 完整判断流程

```
你想"改原数据的某个字段"？
│
├─ 你能直接访问变量吗？（在同一个函数内）
│  │
│  ├─ ✅ 能（最常见）
│  │  └─ 直接改：wallet.Balance += 50
│  │     完全不用 & 也不用 *
│  │
│  └─ ❌ 不能（在别的函数里）
│     └─ 跨函数：deposit(&wallet, 50)
│        函数里：w.Balance += amount（w 是 *Wallet）
│
└─ 想存个引用以后用？
   └─ p := &wallet，以后 p.Balance += 50
```

#### 三种写法的对比

| 场景 | 写法 | 难度 | 推荐度 |
|------|------|------|--------|
| 同一作用域 | `wallet.Balance += 50` | ⭐ | ⭐⭐⭐⭐⭐ |
| 跨函数 | `f(&wallet)` + `w.Balance += 50` | ⭐⭐ | ⭐⭐⭐⭐ |
| 存引用备用 | `p := &wallet` + `p.Balance += 50` | ⭐⭐ | ⭐⭐ |
| 取字段地址 | `&wallet.Balance` + `*addr = 200` | ⭐⭐⭐ | ⭐（几乎用不到） |

#### 一句话

> **能直接 `wallet.Balance += 50`，就别折腾 `&` 了。**
> **`&` 是给"够不到原变量"时（跨函数）用的。**
> **`&wallet.Balance` 知道就行，永远用不到。**

#### JS 类比加深理解

```javascript
// JavaScript：你随时能访问 wallet
const wallet = { balance: 100 }
wallet.balance += 50  // 直接改，最简单
```

```javascript
// JavaScript：跨函数
function deposit(w, amount) {
    w.balance += amount  // JS 默认就是引用传，不用 &
}
deposit(wallet, 50)
```

```go
// Go：跨函数必须显式 &
deposit(&wallet, 50)

func deposit(w *Wallet, amount float64) {
    w.Balance += amount
}
```

**JS 默认就是引用，Go 必须显式写 `&`——这是 Go 严格的地方，也是 Go 安全的地方（你自己能控制传不传引用）。**

## 3. Web3 实战：指针应用

### 钱包操作

```go
package main

import (
    "errors"
    "fmt"
)

type Wallet struct {
    Address string
    Balance float64
}

// 存款（指针接收者）
func (w *Wallet) Deposit(amount float64) error {
    if amount <= 0 {
        return errors.New("存款金额必须大于0")
    }
    w.Balance += amount
    return nil
}

// 取款（指针接收者）
func (w *Wallet) Withdraw(amount float64) error {
    if amount <= 0 {
        return errors.New("取款金额必须大于0")
    }
    if amount > w.Balance {
        return fmt.Errorf("余额不足: 需要 %.2f, 当前 %.2f", amount, w.Balance)
    }
    w.Balance -= amount
    return nil
}

// 转账
func Transfer(from, to *Wallet, amount float64) error {
    if err := from.Withdraw(amount); err != nil {
        return err
    }
    if err := to.Deposit(amount); err != nil {
        // 回滚
        from.Deposit(amount)
        return err
    }
    fmt.Printf("转账成功: %.2f 从 %s 到 %s\n", amount, from.Address, to.Address)
    return nil
}

func main() {
    wallet1 := &Wallet{
        Address: "0x742d35Cc6634C0532925a3b844Bc9e7595f0bEb",
        Balance: 10.0,
    }
    
    wallet2 := &Wallet{
        Address: "0x8ba1f109551bD432803012645Ac136ddd64DBA72",
        Balance: 5.0,
    }
    
    fmt.Printf("转账前 - 钱包1: %.2f, 钱包2: %.2f\n", wallet1.Balance, wallet2.Balance)
    
    if err := Transfer(wallet1, wallet2, 3.0); err != nil {
        fmt.Println("转账失败:", err)
    }
    
    fmt.Printf("转账后 - 钱包1: %.2f, 钱包2: %.2f\n", wallet1.Balance, wallet2.Balance)
}
```

### 交易池管理

```go
package main

import "fmt"

type Transaction struct {
    Hash   string
    From   string
    To     string
    Amount float64
    Status string
}

type TransactionPool struct {
    Transactions []*Transaction  // 指针切片
    MaxSize      int
}

// 添加交易
func (tp *TransactionPool) AddTransaction(tx *Transaction) error {
    if len(tp.Transactions) >= tp.MaxSize {
        return fmt.Errorf("交易池已满: %d/%d", len(tp.Transactions), tp.MaxSize)
    }
    tp.Transactions = append(tp.Transactions, tx)
    return nil
}

// 确认交易
func (tp *TransactionPool) ConfirmTransaction(hash string) bool {
    for _, tx := range tp.Transactions {
        if tx.Hash == hash {
            tx.Status = "confirmed"  // 直接修改原交易
            return true
        }
    }
    return false
}

// 获取待处理交易
func (tp *TransactionPool) GetPendingTransactions() []*Transaction {
    var pending []*Transaction
    for _, tx := range tp.Transactions {
        if tx.Status == "pending" {
            pending = append(pending, tx)
        }
    }
    return pending
}

func main() {
    pool := &TransactionPool{
        Transactions: make([]*Transaction, 0),
        MaxSize:      100,
    }
    
    // 添加交易
    tx1 := &Transaction{
        Hash:   "0xabc123",
        From:   "0x742d35Cc6634C0532925a3b844Bc9e7595f0bEb",
        To:     "0x8ba1f109551bD432803012645Ac136ddd64DBA72",
        Amount: 1.5,
        Status: "pending",
    }
    
    pool.AddTransaction(tx1)
    
    // 确认交易
    pool.ConfirmTransaction("0xabc123")
    
    fmt.Println("交易状态:", tx1.Status)  // confirmed
}
```

## 4. 指针和切片、Map

### 切片中的指针

```go
package main

import "fmt"

type User struct {
    ID   int
    Name string
}

func main() {
    // 值切片
    users1 := []User{
        {ID: 1, Name: "Alice"},
        {ID: 2, Name: "Bob"},
    }
    
    // 修改切片元素（会修改原数据）
    users1[0].Name = "Alice Updated"
    fmt.Println(users1[0].Name)  // Alice Updated
    
    // 指针切片（更常用）⭐
    users2 := []*User{
        {ID: 1, Name: "Alice"},
        {ID: 2, Name: "Bob"},
    }
    
    // 修改指针指向的数据
    users2[0].Name = "Alice Updated"
    fmt.Println(users2[0].Name)  // Alice Updated
}
```

### Map 中的指针

```go
package main

import "fmt"

type Wallet struct {
    Address string
    Balance float64
}

func main() {
    // Map 的值是指针
    wallets := make(map[string]*Wallet)
    
    wallets["user1"] = &Wallet{
        Address: "0x742d35Cc6634C0532925a3b844Bc9e7595f0bEb",
        Balance: 10.0,
    }
    
    // 直接修改 Map 中的值
    wallets["user1"].Balance += 5.0
    fmt.Println("余额:", wallets["user1"].Balance)  // 15.0
}
```

## 5. 常见错误和注意事项

### 错误1：nil 指针解引用

```go
package main

import "fmt"

func main() {
    var p *int
    
    // 错误：nil 指针解引用会 panic
    // fmt.Println(*p)  // panic: runtime error
    
    // 正确：先检查是否为 nil
    if p != nil {
        fmt.Println(*p)
    } else {
        fmt.Println("指针为 nil")
    }
    
    // 使用 new 初始化
    p = new(int)
    *p = 42
    fmt.Println(*p)  // 42
}
```

### 错误2：返回局部变量的指针

```go
package main

import "fmt"

// 错误示例（在某些语言中）
func createWallet() *Wallet {
    wallet := Wallet{
        Address: "0x742d35Cc6634C0532925a3b844Bc9e7595f0bEb",
        Balance: 10.0,
    }
    return &wallet  // Go 中是安全的（逃逸分析）
}

type Wallet struct {
    Address string
    Balance float64
}

func main() {
    w := createWallet()
    fmt.Println(w.Balance)  // 10.0（Go 会自动处理）
}
```

### 错误3：指针比较

```go
package main

import "fmt"

type User struct {
    ID   int
    Name string
}

func main() {
    user1 := &User{ID: 1, Name: "Alice"}
    user2 := &User{ID: 1, Name: "Alice"}
    
    // 比较指针地址（不同）
    fmt.Println(user1 == user2)  // false
    
    // 比较指针指向的值（相同）
    fmt.Println(*user1 == *user2)  // true
}
```

## 6. 何时使用指针？⭐

### 使用指针的场景

1. **需要修改数据**
```go
func (w *Wallet) Deposit(amount float64) {
    w.Balance += amount
}
```

2. **避免大结构体复制**
```go
type LargeStruct struct {
    Data [1000000]int
}

func process(ls *LargeStruct) {  // 避免复制 1MB 数据
    // ...
}
```

3. **需要表示"不存在"**
```go
func findUser(id int) *User {
    // 找不到返回 nil
    return nil
}
```

### 不使用指针的场景

1. **小的不可变数据**
```go
func add(a, b int) int {  // int 很小，直接传值
    return a + b
}
```

2. **不需要修改的数据**
```go
func (w Wallet) GetBalance() float64 {  // 只读操作
    return w.Balance
}
```

## 📝 作业

### 作业1：钱包管理系统

创建 `homework/day5/wallet_system.go`：

```go
package main

import "fmt"

type Wallet struct {
    Address string
    Balance float64
}

// TODO: 实现以下方法（使用指针接收者）
// 1. Deposit(amount float64) error
// 2. Withdraw(amount float64) error
// 3. Transfer(to *Wallet, amount float64) error

// TODO: 实现批量转账函数
func BatchTransfer(from *Wallet, recipients []*Wallet, amount float64) error {
    // 从 from 向每个 recipient 转账 amount
    // 如果任何一笔失败，回滚所有已完成的转账
    return nil
}

func main() {
    // 测试你的代码
}
```

### 作业2：交易池优化

创建 `homework/day5/tx_pool.go`：

```go
package main

import "fmt"

type Transaction struct {
    Hash      string
    From      string
    To        string
    Amount    float64
    GasPrice  float64
    Status    string
}

type TxPool struct {
    Pending   []*Transaction
    Confirmed []*Transaction
    Failed    []*Transaction
}

// TODO: 实现以下方法
// 1. AddPending(tx *Transaction)
// 2. ConfirmTransaction(hash string) bool
// 3. FailTransaction(hash string) bool
// 4. GetHighestGasPriceTx() *Transaction
// 5. RemoveConfirmedTransactions()

func main() {
    // 测试交易池
}
```

### 作业3：NFT 所有权转移

创建 `homework/day5/nft_transfer.go`：

```go
package main

import "fmt"

type NFT struct {
    TokenID int
    Name    string
    Owner   *User  // 指针指向所有者
}

type User struct {
    Address string
    NFTs    []*NFT  // 用户拥有的 NFT
}

// TODO: 实现 NFT 转移函数
func TransferNFT(nft *NFT, from, to *User) error {
    // 1. 验证 from 是当前所有者
    // 2. 从 from.NFTs 中移除
    // 3. 添加到 to.NFTs
    // 4. 更新 nft.Owner
    return nil
}

// TODO: 实现批量转移函数
func BatchTransferNFTs(nfts []*NFT, from, to *User) error {
    // 转移多个 NFT
    return nil
}

func main() {
    // 测试 NFT 转移
}
```

### 作业4：内存优化对比

创建 `homework/day5/memory_comparison.go`：

```go
package main

import (
    "fmt"
    "time"
)

type LargeData struct {
    Data [100000]int
}

// 值传递
func processByValue(data LargeData) {
    // 模拟处理
    _ = data.Data[0]
}

// 指针传递
func processByPointer(data *LargeData) {
    // 模拟处理
    _ = data.Data[0]
}

func main() {
    data := LargeData{}
    
    // TODO: 测试值传递的时间
    start := time.Now()
    for i := 0; i < 1000; i++ {
        processByValue(data)
    }
    fmt.Println("值传递耗时:", time.Since(start))
    
    // TODO: 测试指针传递的时间
    start = time.Now()
    for i := 0; i < 1000; i++ {
        processByPointer(&data)
    }
    fmt.Println("指针传递耗时:", time.Since(start))
}
```

## 🎯 检查点

完成本课后，你应该能够：
- ✅ 理解指针的概念和作用
- ✅ 正确使用 & 和 * 操作符
- ✅ 区分值传递和指针传递
- ✅ 在合适的场景使用指针
- ✅ 避免常见的指针错误

## 💡 重点提示

1. **指针是 Go 的核心特性**，必须熟练掌握
2. **方法接收者优先使用指针**（除非有特殊原因）
3. **切片、Map、Channel 本身就是引用类型**，不需要额外使用指针
4. **nil 指针检查很重要**，避免 panic

## 📚 扩展阅读

- [Go by Example - Pointers](https://gobyexample.com/pointers)
- [Go 语言圣经 - 第2.3节](https://gopl-zh.github.io/ch2/ch2-03.html)
- [Effective Go - Pointers vs Values](https://go.dev/doc/effective_go#pointers_vs_values)

## ⏭️ 下一课

[第6课：Slice 和 Map](./day6-collections.md)
