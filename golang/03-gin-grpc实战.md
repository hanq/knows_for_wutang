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
