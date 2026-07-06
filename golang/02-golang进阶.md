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
