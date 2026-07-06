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
