# Go 语言知识点全解

> 从基础到微服务，每个知识点按 **基础知识 → Demo 代码 → 原理拆解** 三层展开。

---

**大纲目录**

1. [基础篇：变量类型、控制流、函数、集合、struct、interface、错误处理、包管理](#一基础篇)
2. [中级篇：goroutine、channel、select、并发模式、sync、defer/panic、context](#二中级篇)
3. [进阶篇：反射、GC、GPM 调度、pprof、测试](#三进阶篇)
4. [框架篇：Gin、GORM、GoFrame、Kratos](#四框架篇)
5. [中间件篇：Redis、etcd](#五中间件篇)
6. [微服务篇：gRPC、go-zero、服务治理](#六微服务篇)
7. [中间件与分布式生态：Consul / Nacos / Sentinel / Kafka / Jaeger / EMQX / RabbitMQ / RocketMQ](#七中间件与分布式生态)

---

<div style="page-break-after: always;"></div>

# Go 基础

## 为什么需要掌握 Go

> Go 是云原生时代的系统编程语言，Docker、Kubernetes、etcd 等核心基础设施都用它构建。并发模型简洁、编译速度快、部署方便，是 DevOps 和微服务开发的利器。

## 核心概念

| 概念 | 说明 |
|------|------|
| **Goroutine** | 轻量级线程，由 Go 运行时调度，栈初始仅几 KB |
| **Channel** | 通信原语，goroutine 间通过 channel 传递数据（"Do not communicate by sharing memory"） |
| **Interface** | 隐式接口，只要类型实现了全部方法就自动满足接口 |
| **反射** | `reflect` 包，运行时检查类型和值 |
| **GC** | 非分代并发 GC，三色标记清除 + 写屏障，低延迟 |


## Goroutine

Go 的并发单元，由 Go 运行时（而非 OS）调度，`go` 关键字直接启动：

```go
func main() {
    go sayHello()        // 启动 goroutine，不会阻塞
    time.Sleep(time.Second)
}

func sayHello() {
    fmt.Println("Hello from goroutine")
}
```

### GPM 调度模型

| 角色 | 说明 |
|------|------|
| **G** | Goroutine，存放栈、上下文等 |
| **P** | Processor，逻辑处理器（默认 = CPU 核数） |
| **M** | Machine，OS 线程 |
| 调度 | P 从队列取 G 放到 M 上执行；阻塞时 M 挂起，P 找新 M 继续 |

### 非阻塞与抢占

Go 1.14+ 支持基于信号的异步抢占，避免长时间计算堵塞其他 goroutine。


## Channel

channel 是 goroutine 间的通信管道，有缓冲和无缓冲两种：

```go
ch := make(chan int)       // 无缓冲：发送阻塞直到接收方就绪
bufCh := make(chan int, 5) // 有缓冲：缓冲满才阻塞

// 发送
ch <- 42

// 接收
val := <-ch

// 关闭
close(ch)

// 遍历
for v := range ch {
    fmt.Println(v)
}
```

### 典型模式

**生产者-消费者：**
```go
func producer(ch chan<- int) {
    for i := 0; i < 10; i++ {
        ch <- i
    }
    close(ch)
}

func consumer(ch <-chan int) {
    for v := range ch {
        fmt.Println("消费:", v)
    }
}
```

**select 多路复用：**
```go
select {
case v := <-ch1:
    fmt.Println(v)
case <-time.After(1 * time.Second):
    fmt.Println("超时")
default:
    // 非阻塞
}
```


## Interface

Go 的接口是隐式的，类型只需实现接口的全部方法即满足接口：

```go
type Reader interface {
    Read(p []byte) (n int, err error)
}

// os.File 自动满足 Reader，不需要声明 implements
var r Reader = os.Stdin
```

### 空接口 `interface{}`

任何类型都满足空接口，泛型出现前用它做泛型容器。Go 1.18+ 建议用泛型替代：

```go
func PrintAny(v interface{}) {  // 等价于 any
    fmt.Println(v)
}
```

### 接口值结构

接口值内部是一对 `(type, value)` 指针，所以接口比较时类型和值必须都相等。`nil` 接口 vs 值为 nil 的非空接口要注意：

```go
var r io.Reader = (*os.File)(nil)
r == nil // false，因为接口的 type 字段不为 nil
```


## 反射

`reflect` 包提供运行时类型检视：

```go
var x float64 = 3.14
v := reflect.ValueOf(x)
t := reflect.TypeOf(x)

fmt.Println(t.Name())       // float64
fmt.Println(v.Kind())       // reflect.Float64
fmt.Println(v.Float())      // 3.14

// 修改值（必须传指针）
v = reflect.ValueOf(&x).Elem()
v.SetFloat(2.71)
```

> 反射性能差，且编译时不检查类型错误，尽量在框架/序列化层使用，业务代码少用。


## GC — 垃圾回收

Go 的 GC 是非分代、并发、三色标记清除：

| 特性 | 说明 |
|------|------|
| **三色标记** | 白（未扫描）→ 灰（待扫描）→ 黑（已扫描） |
| **并发** | 标记阶段与应用 goroutine 并行执行 |
| **写屏障** | 插入写屏障（混合屏障），保证并发标记正确性 |
| **非分代** | 新一代对象不分离，简化实现 |
| **触发** | 堆内存增长到一定比例时触发，也可手动 `runtime.GC()` |

### 调优

```bash
# 调整 GC 目标 CPU 占比（默认 100，越小越激进）
export GOGC=50

# 查看 GC 日志
export GODEBUG=gctrace=1
```

> 默认 `GOGC=100`：堆大小翻倍时触发 GC。绝大部分场景不需要调优。


## 并发模型

| 模型 | 说明 | Go 实现 |
|------|------|--------|
| **CSP** | Communicating Sequential Processes，通过通信共享数据 | channel（goroutine + channel） |
| **共享内存** | 通过锁共享数据 | `sync.Mutex`、`sync.RWMutex`、`sync.WaitGroup` |
| **Actor** | 每个 actor 有独立状态，通过消息通信 | 无原生 Actor，可通过 goroutine + channel 模拟 |

```go
// CSP 风格
func worker(id int, jobs <-chan int, results chan<- int) {
    for j := range jobs {
        results <- j * 2
    }
}

// 共享内存风格
var counter int
var mu sync.Mutex
// goroutine 中
mu.Lock()
counter++
mu.Unlock()
```

### 常用同步原语

```go
var wg sync.WaitGroup
for i := 0; i < 10; i++ {
    wg.Add(1)
    go func(n int) {
        defer wg.Done()
        fmt.Println(n)
    }(i)
}
wg.Wait() // 等待所有 goroutine 结束
```

> **Go 的哲学**：尽量用 channel + goroutine 组合；性能瓶颈或保护内部状态时用 Mutex；不要用共享内存通信，以通信共享内存。


## Gin — HTTP 框架

轻量高性能 Web 框架，基于 `httprouter`：

```go
r := gin.Default()

r.GET("/ping", func(c *gin.Context) {
    c.JSON(200, gin.H{"message": "pong"})
})

r.GET("/user/:name", func(c *gin.Context) {
    name := c.Param("name")
    c.String(200, "Hello %s", name)
})

// 分组路由 + 中间件
api := r.Group("/api")
api.Use(gin.Logger())
{
    api.GET("/users", getUsers)
    api.POST("/users", createUser)
}

r.Run(":8080")
```

### 中间件

```go
func AuthMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        token := c.GetHeader("Authorization")
        if token == "" {
            c.AbortWithStatusJSON(401, gin.H{"error": "unauthorized"})
            return
        }
        c.Set("user", token)
        c.Next()
    }
}
```


## GORM — ORM 框架

```go
type User struct {
    ID        uint      `gorm:"primaryKey"`
    Name      string    `gorm:"size:100;not null"`
    Email     string    `gorm:"uniqueIndex"`
    Age       int
    CreatedAt time.Time
}

// 自动迁移
db.AutoMigrate(&User{})

// CRUD
db.Create(&User{Name: "Alice", Email: "alice@example.com"})

var user User
db.First(&user, 1)                      // 按主键
db.Where("email = ?", "alice@example.com").First(&user)

db.Model(&user).Update("age", 30)

db.Delete(&user)
```

### 关联

```go
type Order struct {
    ID       uint
    UserID   uint
    User     User     `gorm:"foreignKey:UserID"`
    Products []Product `gorm:"many2many:order_products"`
}
```

### Hook

```go
func (u *User) BeforeCreate(tx *gorm.DB) error {
    u.Password = hashPassword(u.Password)
    return nil
}
```


## go-zero — 微服务框架

字节跳动出品的微服务框架，内置代码生成、服务治理：

```go
// 定义 API（.api 文件）
type Request struct {
    Name string `form:"name"`
}

type Response struct {
    Message string `json:"message"`
}

service user-api {
    @handler GetUserHandler
    get /user/:id (Request) returns (Response)
}

// 自动生成 handler/logic/svc 代码
// goctl api go -api user.api -dir .

// RPC 定义（.proto 文件）
service User {
    rpc GetUser(GetUserReq) returns (GetUserResp);
}
// goctl rpc proto -src user.proto -dir .
```

### 内置能力

| 能力 | 说明 |
|------|------|
| **服务注册发现** | 集成 etcd |
| **熔断限流** | 自适应熔断、令牌桶限流 |
| **链路追踪** | 集成 OpenTelemetry |
| **超时重试** | 内置超时控制、重试策略 |
## GoFrame — 全栈开发框架

GoFrame（gf）是雨痕出品的全功能 Go 应用框架，ORM、缓存、日志、配置、验证、IOC 一体内置，不依赖第三方库：

```go
package main

import (
    "github.com/gogf/gf/v2/frame/g"
    "github.com/gogf/gf/v2/net/ghttp"
)

func main() {
    s := g.Server()

    s.BindHandler("/hello", func(r *ghttp.Request) {
        r.Response.Write("Hello GoFrame")
    })

    s.Run()
}
```

### 核心能力

| 模块 | 说明 |
|------|------|
| **gdb** | 内置 ORM，支持 MySQL / PostgreSQL / SQLite / SQL Server |
| **gredis** | Redis 客户端封装，单例 + 集群模式 |
| **gcfg** | 配置管理，支持 yaml / toml / json / xml / ini |
| **glog** | 日志模块，分级、异步、滚动 |
| **gcache** | 内存缓存，支持 LRU 淘汰 |
| **gview** | 模板引擎，类似 PHP 的 Blade |
| **gvalid** | 数据验证，结构体标签驱动 |

### 路由注册方式

```go
s := g.Server()

// 函数注册
s.BindHandler("/user", func(r *ghttp.Request) { })

// 对象注册（自动路由）
type UserController struct{}
func (c *UserController) Index(r *ghttp.Request) {   // /user/index
    r.Response.Write("User Index")
}
func (c *UserController) Info(r *ghttp.Request) {     // /user/info
    r.Response.Write("User Info")
}
s.BindObject("/user", new(UserController))

// 分组路由 + 中间件
s.Group("/api", func(group *ghttp.RouterGroup) {
    group.Middleware(AuthMiddleware)
    group.GET("/users", handler.List)
    group.POST("/user", handler.Create)
})
```

### IOC / DI — 内建容器

GoFrame 是 Go 生态里极少数自带 DI 容器的框架：

```go
// 注册
g.DB().SetDebug(true)

// 通过 g 对象获取
db := g.DB()
redis := g.Redis()
cfg := g.Cfg()

// 自定义结构注入（garray 风格管理）
type UserService struct {
    DB    *gdb.Model  `inject:""`
    Cache *gcache.Cache `inject:""`
}
```

> 注意：GoFrame 的 DI 比 .NET 简陋，主要面向框架内置组件（DB/Redis/配置）的获取，业务层的 DI 建议结合 dig/wire 使用。

### ORM — gdb

```go
// 链式操作
g.Model("user").Where("id", 1).One()

g.Model("user").Data(g.Map{
    "name": "Bob",
    "age":  25,
}).Insert()

// 事务
g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
    tx.Model("order").Insert(order)
    tx.Model("inventory").Where("id", productId).Decrement("stock", 1)
    return nil
})
```

### 和 Gin / go-zero 对比

| 对比维度 | Gin | go-zero | GoFrame |
|----------|-----|---------|---------|
| **定位** | 轻量 HTTP 框架 | 微服务框架 | 全栈开发框架 |
| **ORM** | 无（需要 GORM） | 无（需要 GORM） | 内置 gdb |
| **DI** | 无 | 无 | 内置简易 DI |
| **代码生成** | 无 | goctl 代码生成 | gf gen 代码生成 |
| **学习成本** | 低 | 中 | 中高（全家桶） |
| **适用项目** | API / 微服务 | 大型微服务 | 单体 / 全栈 / 快速开发 |

### 最佳实践

```bash
# 安装 CLI 工具
go install github.com/gogf/gf/v2/cmd/gf@latest

# 创建新项目
gf init my-project
cd my-project

# 生成 dao / model / controller
gf gen dao
gf gen service
```

> 选择建议：小型 API 用 Gin，大微服务用 go-zero，全栈单体或快速原型用 GoFrame——它内置了从 ORM 到权限到定时任务的所有东西，一个包都不用额外找。



## AOP — 面向切面编程

Go 没有内置 AOP，常见实现方式：

| 方式 | 说明 | 适用 |
|------|------|------|
| **Gin 中间件** | HTTP 层拦截 | Web 请求日志、鉴权 |
| **装饰器模式** | 包装接口，函数组合 | 业务层日志、重试 |
| **代码生成** | go generate + 模板 | 编译期织入 |
| **反射代理** | `reflect` 动态调用 | 通用拦截（性能牺牲大） |

```go
// 装饰器模式实现 AOP
type UserService interface {
    GetUser(id int) (User, error)
}

type loggingMiddleware struct {
    next UserService
}

func (m *loggingMiddleware) GetUser(id int) (User, error) {
    log.Printf("[AOP] 调用 GetUser id=%d", id)
    user, err := m.next.GetUser(id)
    log.Printf("[AOP] 返回 err=%v", err)
    return user, err
}

// 使用
var svc UserService = &userServiceImpl{}
svc = &loggingMiddleware{next: svc}
```


## IOC — 控制反转 / 依赖注入

Go 没有官方的 DI 库，常用方案：

```go
// 1. 手动注入（最简单的 IOC）
type UserHandler struct {
    svc UserService
}

func NewUserHandler(svc UserService) *UserHandler {
    return &UserHandler{svc: svc}
}

// 2. dig / wire — 自动 DI
// go get go.uber.org/dig
container := dig.New()
container.Provide(NewUserService)
container.Provide(NewUserHandler)
container.Invoke(func(h *UserHandler) {
    h.ServeHTTP()
})

// Google Wire — 编译期注入
// wire.Build(NewUserService, NewUserHandler)
```


## etcd — 分布式键值存储

```go
import "go.etcd.io/etcd/client/v3"

cli, _ := clientv3.New(clientv3.Config{
    Endpoints:   []string{"localhost:2379"},
    DialTimeout: 5 * time.Second,
})
defer cli.Close()

// Put / Get
cli.Put(ctx, "/config/db", "postgres://...")
resp, _ := cli.Get(ctx, "/config/db")
fmt.Println(string(resp.Kvs[0].Value))

// Watch
ch := cli.Watch(ctx, "/config/db")
for wresp := range ch {
    for _, ev := range wresp.Events {
        fmt.Printf("Type: %s Key: %s Value: %s\n", ev.Type, ev.Kv.Key, ev.Kv.Value)
    }
}

// Lease — 分布式锁
lease, _ := cli.Grant(ctx, 10)
cli.Put(ctx, "/lock/mytask", "holder", clientv3.WithLease(lease.ID))
```


## Redis — Go 操作

```go
import "github.com/redis/go-redis/v9"

rdb := redis.NewClient(&redis.Options{
    Addr:     "localhost:6379",
    Password: "",
    DB:       0,
})

ctx := context.Background()

// String
rdb.Set(ctx, "key", "value", 0)
val, _ := rdb.Get(ctx, "key").Result()

// Hash
rdb.HSet(ctx, "user:1", "name", "Alice", "age", 30)

// List
rdb.LPush(ctx, "queue", "task1")

// Pub/Sub
pubsub := rdb.Subscribe(ctx, "events")
ch := pubsub.Channel()
for msg := range ch {
    fmt.Println(msg.Payload)
}
```


## 笔记
（在此记录学习和实践中的理解）



<div style="page-break-after: always;"></div>


# Go 进阶

> 01 篇覆盖了语言基础，这篇深入日常开发绕不开的核心能力：context、测试、defer/panic/recover、sync 原语、stdlib 路由和 Kratos 微服务框架。

## Context — 上下文

`context.Context` 是 Go 最核心的接口之一，贯穿 goroutine 的整个生命周期：

```go
type Context interface {
    Deadline() (deadline time.Time, ok bool)
    Done() <-chan struct{}
    Err() error
    Value(key any) any
}
```

### 三大用途

| 用途 | 说明 | 示例 |
|------|------|------|
| **取消传播** | 父 goroutine 取消时，所有子 goroutine 自动取消 | `ctx, cancel := context.WithCancel(parent)` |
| **超时控制** | 指定时间后自动取消 | `context.WithTimeout(ctx, 5*time.Second)` |
| **传值** | 携带请求级数据（建议只传 trace ID 等元信息） | `context.WithValue(ctx, "traceId", "abc")` |

### 标准用法模式

```go
func handleRequest(ctx context.Context, req Request) (Response, error) {
    // 1. 超时控制
    ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
    defer cancel()

    // 2. 调用下游服务——传递 ctx
    result, err := fetchData(ctx, req.ID)
    if err != nil {
        return Response{}, err
    }

    return result, nil
}

func fetchData(ctx context.Context, id string) (Result, error) {
    // 3. 检查是否已取消
    select {
    case <-ctx.Done():
        return Result{}, ctx.Err()
    default:
    }

    // 4. 实际业务逻辑...
}
```

### 原则

> 1. Context 是函数第一个参数
> 2. 不把 Context 存在 struct 里（除非框架/标准库惯例）
> 3. `context.WithValue` 只传请求范围的元数据，不传可选参数
> 4. `cancel()` 必须 defer 调用，防止资源泄漏


## defer / panic / recover

### defer — 延迟调用

```go
func readFile(path string) error {
    f, err := os.Open(path)
    if err != nil {
        return err
    }
    defer f.Close()        // 函数返回时执行，即使中间 panic
    defer func() {
        if r := recover(); r != nil {
            log.Printf("recovered: %v", r)
        }
    }()

    // 业务逻辑...
    return nil
}
```

> defer 是 LIFO 栈，参数在 defer 声明时求值（不是执行时）。

### panic / recover — 异常兜底

```go
// recover 只在 defer 中有用
func safeCall(fn func()) (err error) {
    defer func() {
        if r := recover(); r != nil {
            err = fmt.Errorf("panic recovered: %v", r)
        }
    }()
    fn()
    return nil
}
```

> **原则**：panic 表示程序无法继续（如数组越界、空指针），不要用 panic 替代 error 做常规错误处理。goroutine 里的 panic 会崩溃整个程序，每个入口 goroutine 都应该 recover。


## Testing — 测试

### 表驱动测试

Go 的测试风格以表驱动为核心：

```go
func TestAdd(t *testing.T) {
    tests := []struct {
        name string
        a, b int
        want int
    }{
        {"正数", 1, 2, 3},
        {"负数", -1, -2, -3},
        {"零", 0, 0, 0},
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            got := Add(tt.a, tt.b)
            if got != tt.want {
                t.Errorf("Add(%d, %d) = %d, want %d", tt.a, tt.b, got, tt.want)
            }
        })
    }
}
```

### Mock 接口

```go
// 被测试的接口
type UserStore interface {
    GetUser(id string) (User, error)
}

type UserService struct {
    store UserStore
}

// 测试 mock
type mockStore struct {
    users map[string]User
}

func (m *mockStore) GetUser(id string) (User, error) {
    u, ok := m.users[id]
    if !ok {
        return User{}, fmt.Errorf("not found")
    }
    return u, nil
}

func TestUserService_GetUser(t *testing.T) {
    svc := &UserService{store: &mockStore{
        users: map[string]User{"1": {Name: "Alice"}},
    }}
    u, err := svc.GetUser("1")
    // assert...
}
```

### Benchmark

```go
func BenchmarkAdd(b *testing.B) {
    for i := 0; i < b.N; i++ {
        Add(1, 2)
    }
}
```

```bash
go test ./...               # 全部测试
go test -v -run TestAdd     # 运行特定测试
go test -bench=.            # 基准测试
go test -cover              # 覆盖率
```


## sync 原语补充

### RWMutex — 读写锁

```go
var mu sync.RWMutex
var cache = make(map[string]Data)

func Get(key string) Data {
    mu.RLock()              // 读锁，可并发
    defer mu.RUnlock()
    return cache[key]
}

func Set(key string, val Data) {
    mu.Lock()               // 写锁，互斥
    defer mu.Unlock()
    cache[key] = val
}
```

### Once — 只执行一次

```go
var once sync.Once
var conn *sql.DB

func getDB() *sql.DB {
    once.Do(func() {
        var err error
        conn, err = sql.Open("postgres", dsn)
        if err != nil {
            panic(err)
        }
    })
    return conn
}
```

### Pool — 对象池

```go
var bufPool = sync.Pool{
    New: func() any {
        return new(bytes.Buffer)
    },
}

func process() {
    buf := bufPool.Get().(*bytes.Buffer)
    defer bufPool.Put(buf)
    buf.Reset()
    // 使用 buf...
}
```

### Map — 并发安全 map（适合读多写少）

```go
var m sync.Map
m.Store("key", "value")
v, ok := m.Load("key")
m.Delete("key")
m.Range(func(k, v any) bool {
    fmt.Println(k, v)
    return true    // 继续遍历
})
```


## Go 1.22+ 标准库路由

Go 1.22 在 `net/http` 原生支持模式路由，不需要第三方框架就能写 REST API：

```go
package main

import (
    "fmt"
    "log"
    "net/http"
)

func main() {
    mux := http.NewServeMux()

    // 路径参数
    mux.HandleFunc("GET /api/users/{id}", func(w http.ResponseWriter, r *http.Request) {
        id := r.PathValue("id")
        fmt.Fprintf(w, "User ID: %s", id)
    })

    // 通配符后缀
    mux.HandleFunc("GET /files/{path...}", func(w http.ResponseWriter, r *http.Request) {
        path := r.PathValue("path")
        fmt.Fprintf(w, "File: %s", path)
    })

    // 方法匹配
    mux.HandleFunc("POST /api/users", createUser)
    mux.HandleFunc("DELETE /api/users/{id}", deleteUser)

    // 子路由
    admin := http.NewServeMux()
    admin.HandleFunc("GET /admin/stats", statsHandler)
    mux.Handle("/admin/", admin)

    log.Fatal(http.ListenAndServe(":8080", mux))
}
```

> **适用场景**：小项目或不需要 Gin 中间件生态的 API 可以直接用 stdlib。大型项目仍推荐 Gin / Echo 的中间件链和参数校验。


## Kratos — 微服务框架

B 站出品的微服务框架，核心是 transport（HTTP/gRPC）和 middleware 的解耦：

```go
// 1. 定义 Service
type UserService struct {
    uc *biz.UserUsecase
}

func (s *UserService) GetUser(ctx context.Context, req *pb.GetUserRequest) (*pb.GetUserResponse, error) {
    user, err := s.uc.Get(ctx, req.Id)
    if err != nil {
        return nil, err
    }
    return &pb.GetUserResponse{User: user.ToProto()}, nil
}

// 2. 注册到 HTTP + gRPC 双协议
httpSrv := http.NewServer(http.Address(":8000"))
grpcSrv := grpc.NewServer(grpc.Address(":9000"))

pb.RegisterUserHTTPServer(httpSrv, svc)
pb.RegisterUserServer(grpcSrv, svc)

// 3. 启动
app := kratos.New(
    kratos.Name("user-service"),
    kratos.Server(httpSrv, grpcSrv),
)
app.Run()
```

### 四层架构

```go
// api/     — protobuf 定义 + 生成代码
// service/ — transport 层，参数校验、HTTP/gRPC 适配
// biz/     — 业务逻辑层（依赖 repo 接口）
// data/    — 数据层（DB / 缓存 / 外部 API 实现）
```

### 与 go-zero / GoFrame 对比

| 对比维度 | go-zero | GoFrame | Kratos |
|----------|---------|---------|--------|
| **传输协议** | HTTP 优先 | HTTP 优先 | HTTP + gRPC 双协议 |
| **架构** | handler/logic/svc 三层 | MVC 风格 | service/biz/data 四层 |
| **代码生成** | goctl | gf gen | protoc + kratos proto |
| **注册发现** | 内置 etcd | 无 | 接口化，可接入 etcd/consul/nacos |
| **适用团队** | 中小团队 | 全栈单体 | 中大型微服务团队 |

### 使用方式

```bash
# 安装 CLI
go install github.com/go-kratos/kratos/cmd/kratos/v2@latest

# 创建项目
kratos new user-service

# 生成 proto 代码
kratos proto add api/user/v1/user.proto
kratos proto client api/user/v1/user.proto
```

> 选择建议：go-zero 适合 HTTP 优先 + goctl 代码生成的项目；GoFrame 适合全栈单体快速交付；Kratos 适合正统微服务 + gRPC 通信 + 分层清晰的团队。


## 笔记
（在此记录学习和实践中的理解）



<div style="page-break-after: always;"></div>


# Go 实战：Gin + gRPC 项目

> 基础篇学了概念，进阶篇学了工具，这篇把它们串起来——从 Gin 的中间件链到 gRPC 双协议服务，模拟真实微服务的完整链路。

## Gin 中间件链与错误处理

### 自定义中间件

```go
package middleware

import (
    "net/http"
    "strings"
    "github.com/gin-gonic/gin"
)

func Auth(validTokens map[string]string) gin.HandlerFunc {
    return func(c *gin.Context) {
        token := c.GetHeader("Authorization")
        token = strings.TrimPrefix(token, "Bearer ")

        if user, ok := validTokens[token]; ok {
            c.Set("user", user)
            c.Next()
            return
        }

        c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
            "error": "invalid token",
        })
    }
}

func Logger() gin.HandlerFunc {
    return func(c *gin.Context) {
        // 请求前
        path := c.Request.URL.Path

        // 请求后
        c.Next()

        status := c.Writer.Status()
        if status >= 400 {
            gin.DefaultWriter.Write([]byte(path + " → " + http.StatusText(status) + "\n"))
        }
    }
}
```

### 路由分组 + 中间件组合

```go
r := gin.Default()

// 公开路由
r.GET("/health", healthCheck)

// API v1——需要认证
v1 := r.Group("/api/v1")
v1.Use(Logger(), Auth(validTokens))
{
    v1.GET("/users", listUsers)
    v1.POST("/users", createUser)
    v1.GET("/users/:id", getUserByID)
}

// API v2——不同认证策略
v2 := r.Group("/api/v2")
v2.Use(Logger())
{
    v2.GET("/users", listUsersV2)
}
```

### 统一错误格式

```go
type APIError struct {
    Code    int    `json:"code"`
    Message string `json:"message"`
    Detail  string `json:"detail,omitempty"`
}

func ErrorResponse(c *gin.Context, status int, msg string) {
    c.AbortWithStatusJSON(status, APIError{
        Code:    status,
        Message: msg,
    })
}

// 使用
func getUserByID(c *gin.Context) {
    id := c.Param("id")
    user, err := service.GetUser(id)
    if err != nil {
        ErrorResponse(c, http.StatusNotFound, "用户不存在")
        return
    }
    c.JSON(http.StatusOK, user)
}
```

## GORM 与事务

```go
type User struct {
    ID        uint           `gorm:"primaryKey"`
    Name      string         `gorm:"size:100;not null"`
    Email     string         `gorm:"uniqueIndex;size:100"`
    Age       int
    Orders    []Order        `gorm:"foreignKey:UserID"`
    CreatedAt time.Time
}

type Order struct {
    ID        uint    `gorm:"primaryKey"`
    UserID    uint
    Product   string  `gorm:"size:200"`
    Amount    float64
    Status    string  `gorm:"default:pending"`
}

// 事务——创建用户 + 初始订单
func CreateUserWithOrder(db *gorm.DB, name, email, product string, amount float64) error {
    return db.Transaction(func(tx *gorm.DB) error {
        user := User{Name: name, Email: email}
        if err := tx.Create(&user).Error; err != nil {
            return err
        }

        order := Order{UserID: user.ID, Product: product, Amount: amount}
        if err := tx.Create(&order).Error; err != nil {
            return err
        }

        return nil
    })
}
```

## gRPC 服务端 + 客户端

### 定义 proto

```protobuf
syntax = "proto3";
package user;

service UserService {
    rpc GetUser(GetUserRequest) returns (User);
    rpc ListUsers(ListUsersRequest) returns (stream User);
    rpc CreateUser(CreateUserRequest) returns (User);
}

message GetUserRequest { int32 id = 1; }
message ListUsersRequest { string keyword = 1; }
message CreateUserRequest { string name = 1; string email = 2; int32 age = 3; }

message User {
    int32 id = 1;
    string name = 2;
    string email = 3;
    int32 age = 4;
}
```

```bash
protoc --go_out=. --go-grpc_out=. user.proto
```

### 服务端

```go
type userServer struct {
    pb.UnimplementedUserServiceServer
    db *gorm.DB
}

func (s *userServer) GetUser(ctx context.Context, req *pb.GetUserRequest) (*pb.User, error) {
    var user User
    if err := s.db.First(&user, req.Id).Error; err != nil {
        return nil, status.Errorf(codes.NotFound, "user not found")
    }
    return user.ToProto(), nil
}

func (s *userServer) ListUsers(req *pb.ListUsersRequest, stream pb.UserService_ListUsersServer) error {
    var users []User
    query := s.db.Model(&User{})
    if req.Keyword != "" {
        query = query.Where("name LIKE ?", "%"+req.Keyword+"%")
    }

    rows, err := query.Rows()
    if err != nil {
        return err
    }
    defer rows.Close()

    for rows.Next() {
        var user User
        s.db.ScanRows(rows, &user)
        if err := stream.Send(user.ToProto()); err != nil {
            return err
        }
    }
    return nil
}
```

### 客户端

```go
func main() {
    conn, _ := grpc.Dial("localhost:50051", grpc.WithInsecure())
    defer conn.Close()

    client := pb.NewUserServiceClient(conn)

    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()

    // Unary
    user, _ := client.GetUser(ctx, &pb.GetUserRequest{Id: 1})
    fmt.Println(user.Name)

    // Server Stream
    stream, _ := client.ListUsers(ctx, &pb.ListUsersRequest{Keyword: "A"})
    for {
        u, err := stream.Recv()
        if err == io.EOF { break }
        fmt.Println(u.Name)
    }
}
```

## Kratos 微服务

### 项目结构

```
user-service/
├── api/          # proto 定义 + 生成代码
│   └── user/v1/
│       ├── user.proto
│       ├── user.pb.go
│       └── user_grpc.pb.go
├── cmd/          # 入口
│   └── server/
│       ├── main.go
│       ├── wire.go
│       └── wire_gen.go
├── internal/
│   ├── service/  # transport 层
│   ├── biz/      # 业务逻辑
│   └── data/     # 数据访问
└── configs/      # 配置文件
```

### main.go

```go
func main() {
    // kratos 自动注入依赖
    app, cleanup, err := wireApp()
    if err != nil {
        panic(err)
    }
    defer cleanup()

    if err := app.Run(); err != nil {
        panic(err)
    }
}
```

### biz 层（业务逻辑）

```go
package biz

type User struct {
    ID    int32
    Name  string
    Email string
}

type UserRepo interface {
    GetUser(ctx context.Context, id int32) (*User, error)
    CreateUser(ctx context.Context, u *User) (*User, error)
}

type UserUsecase struct {
    repo UserRepo
}

func NewUserUsecase(repo UserRepo) *UserUsecase {
    return &UserUsecase{repo: repo}
}

func (uc *UserUsecase) Get(ctx context.Context, id int32) (*User, error) {
    return uc.repo.GetUser(ctx, id)
}
```

### data 层

```go
package data

type userRepo struct {
    data *Data
    log  *log.Helper
}

func (r *userRepo) GetUser(ctx context.Context, id int32) (*biz.User, error) {
    var u UserModel
    if err := r.data.db.Where("id = ?", id).First(&u).Error; err != nil {
        return nil, err
    }
    return &biz.User{ID: u.ID, Name: u.Name, Email: u.Email}, nil
}
```

## 笔记



<div style="page-break-after: always;"></div>


# 七、中间件与分布式生态

> 微服务拆分后，需要一整套中间件来解决服务发现、配置管理、流量控制、异步通信、链路追踪等问题。本章总览各中间件的定位，详细内容见独立文件。

## 中间件分层总览

| 中间件 | 职责 | 替代方案 |
|--------|------|----------|
| **Consul / Nacos** | 注册中心 + 配置中心 | etcd / ZooKeeper |
| **Sentinel** | 限流 / 熔断降级 | Hystrix（已停维）、Resilience4j |
| **Kafka** | 高吞吐消息队列、事件溯源、流式管道 | Pulsar、Redpanda |
| **RocketMQ** | 事务消息、金融级消息 | - |
| **RabbitMQ** | 轻量消息路由、业务解耦 | ActiveMQ |
| **EMQX** | MQTT IoT 接入 | Mosquitto、VerneMQ |
| **Jaeger** | 分布式链路追踪 | Zipkin、SkyWalking |

## 各中间件 Go 集成速查

详见独立文件 ⇒ [`04-中间件与微服务生态.md`](04-中间件与微服务生态.md)，包含：

- Consul / Nacos 服务注册发现与本地缓存兜底
- Sentinel-golang 限流熔断集成 gRPC
- Kafka / RocketMQ / RabbitMQ 生产者消费者最佳实践（acks、手动 ACK、死信队列）
- EMQX MQTT 接入与规则引擎桥接
- Jaeger + OpenTelemetry 全链路追踪
- 多活容灾架构
- SRE 检查清单
- 面试题速查

---

<div style="page-break-after: always;"></div>



---

# 附录：高频面试题速查

| 问题 | 核心要点 |
|------|----------|
| Goroutine 和线程的区别 | 用户态 / 栈小(2KB) / 调度成本低 |
| Channel 有/无缓冲区别 | 无缓冲同步 / 有缓冲异步 / 满则阻塞 |
| GMP 模型 P 的作用 | 限制并发 goroutine 数 / 本地队列 |
| GC 为什么是非分代 | 简化实现 / 目标低 STW |
| Context 的作用 | 取消传播 / 超时控制 / 传值 |
| defer 执行时机 | 函数返回前 / LIFO / 参数声明时求值 |
| interface nil 陷阱 | 接口值 = (type, value) |
| 切片扩容策略 | <256 翻倍 / >=256 +25% |
| Go 1.22 新特性 | for 变量不再共享 / stdlib 路由 |

---

## 速查命令

```bash
go test ./...
go test -bench=.
go tool pprof -http=:8080 .../profile?seconds=30
protoc --go_out=. --go-grpc_out=. user.proto
goctl api go -api user.api -dir .
```
