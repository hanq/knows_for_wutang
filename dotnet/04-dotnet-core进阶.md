# .NET Core 进阶

> 01 篇打基础、03 篇补中级，这篇深入高性能、Native AOT、gRPC、Polly 弹性和 Minimal API——生产环境中真正拉开差距的能力。

## Span\<T\> 与高性能内存

`Span<T>` 和 `Memory<T>` 是 .NET Core 2.1+ 引入的零分配内存抽象，让 C# 可以在不 GC 分配的前提下操作连续内存：

```csharp
// Span<T> — 栈上分配，不能装箱，不能作为字段（ref struct）
Span<byte> buffer = stackalloc byte[256];

// 切片零分配
Span<byte> slice = buffer.Slice(10, 100);

// 解析字符串无分配
ReadOnlySpan<char> text = "GET /api/users HTTP/1.1".AsSpan();
ReadOnlySpan<char> method = text.Slice(0, 3);  // "GET"
ReadOnlySpan<char> path = text.Slice(4, 10);   // "/api/users"
```

### 常用高性能 API

```csharp
// 字符串解析
int.TryParse("42".AsSpan(), out int value);

// 编码解码
Base64Url.Decode("dXNlcjpwYXNz".AsSpan());

// 搜索
ReadOnlySpan<char> data = "hello world";
int idx = data.IndexOf("world".AsSpan());

// JSON 序列化（零分配路径）
Utf8JsonReader reader = new Utf8JsonReader(jsonBytes);
```

### 何时用

| 场景 | 替代前 | 用 Span 后 |
|------|--------|-----------|
| 解析 HTTP 请求行 | `string.Substring()` 产生临时字符串 | `Slice()` 零 GC 分配 |
| 处理大文件 | `byte[]` 多次分配 | `Span<byte>` 复用缓冲区 |
| 序列化/反序列化 | 字符串中间表示 | 直接操作 `ReadOnlySpan<byte>` |

> **原则**：热点路径用 `Span<T>` 消除临时分配，业务代码保持可读性优先。

### ArrayPool — 数组池

```csharp
byte[] buffer = ArrayPool<byte>.Shared.Rent(4096);
try
{
    // 使用 buffer
}
finally
{
    ArrayPool<byte>.Shared.Return(buffer, clearArray: false);
}
```


## Native AOT — 原生编译

.NET 7+ 支持将 C# 直接编译为原生机器码，无需运行时 JIT，结果和 Go 一样是单二进制：

```csharp
// .csproj
<PropertyGroup>
    <PublishAot>true</PublishAot>
</PropertyGroup>
```

```bash
dotnet publish -c Release -r win-x64
# 输出：bin/Release/net8.0/win-x64/publish/app.exe（~10MB）
```

### 与 Go 编译对比

| 对比 | .NET Native AOT | Go |
|------|-----------------|----|
| **二进制大小** | ~5-15MB（含 runtime） | ~5-20MB |
| **启动时间** | < 10ms（无需 JIT） | < 1ms |
| **内存占用** | ~5-15MB | ~3-10MB |
| **反射限制** | 不支持动态反射（需 RD.xml 或 Source Gen） | 运行时反射完整 |
| **动态加载** | 不支持 `Assembly.LoadFile` | 不支持插件式加载 |
| **适用场景** | CLI 工具、FaaS、容器化微服务 | CLI 工具、FaaS、容器化微服务 |

### 限制

```csharp
// 以下代码在 AOT 下可能不工作
var type = Type.GetType("SomeType");       // 类型可能被裁剪掉
Activator.CreateInstance(type);            // 运行时创建失败
JsonSerializer.Serialize(obj);             // 需 Source Generator 模式
```

### AOT 最佳实践

```csharp
// JSON 序列化用 Source Generator
[JsonSerializable(typeof(MyResponse))]
partial class AppJsonContext : JsonSerializerContext { }

// 配置修剪（Trimming）白名单
// 在 .csproj 中添加：
// <TrimmerRootAssembly Include="MyAssembly" />
```

> **选型建议**：新项目/CLI 工具直接用 AOT；已有反射依赖的旧项目先评估兼容性。


## gRPC — 高性能 RPC

与 Go 的 gRPC 生态对齐，.NET 的 `grpc-dotnet` 是官方原生实现：

### 定义 Proto

```protobuf
syntax = "proto3";

service UserService {
    rpc GetUser (GetUserRequest) returns (User);
    rpc ListUsers (ListUsersRequest) returns (stream User);
}

message GetUserRequest {
    int32 id = 1;
}
message User {
    int32 id = 1;
    string name = 2;
    string email = 3;
}
```

### 服务端

```csharp
public class UserServiceImpl : UserService.UserServiceBase
{
    private readonly AppDbContext _db;

    public UserServiceImpl(AppDbContext db) => _db = db;

    public override async Task<User> GetUser(GetUserRequest request,
        ServerCallContext context)
    {
        var user = await _db.Users.FindAsync(request.Id);
        if (user is null)
            throw new RpcException(new Status(StatusCode.NotFound, "用户不存在"));

        return new User
        {
            Id = user.Id,
            Name = user.Name,
            Email = user.Email
        };
    }

    // 服务端流式
    public override async Task ListUsers(ListUsersRequest request,
        IServerStreamWriter<User> responseStream,
        ServerCallContext context)
    {
        await foreach (var user in _db.Users.AsAsyncEnumerable())
        {
            await responseStream.WriteAsync(user.ToProto());
        }
    }
}
```

### 注册

```csharp
builder.Services.AddGrpc();

var app = builder.Build();
app.MapGrpcService<UserServiceImpl>();
app.Run();
```

> .NET 的 gRPC 支持 HTTP/2 和 HTTP/3，与 Go 的 `protoc-gen-go-grpc` 完全互操作。


## Polly — 弹性策略

Polly 是 .NET 社区的标准弹性库，处理重试、熔断、超时、舱壁隔离：

```csharp
// 安装：dotnet add package Microsoft.Extensions.Http.Resilience

builder.Services.AddHttpClient("ExternalApi")
    .AddStandardResilienceHandler(options =>
    {
        // 重试：最多 3 次，指数退避
        options.Retry.MaxRetryAttempts = 3;
        options.Retry.DelayGenerator = args =>
            ValueTask.FromResult<TimeSpan?>(TimeSpan.FromMilliseconds(200 * Math.Pow(2, args.AttemptNumber)));

        // 熔断：10 秒内 50% 失败则熔断 30 秒
        options.CircuitBreaker.SamplingDuration = TimeSpan.FromSeconds(10);
        options.CircuitBreaker.FailureThreshold = 0.5;
        options.CircuitBreaker.BreakDuration = TimeSpan.FromSeconds(30);

        // 超时：单次请求上限
        options.TotalRequestTimeout.Timeout = TimeSpan.FromSeconds(15);
    });
```

### 手动使用 Polly

```csharp
// 重试策略
var retryPolicy = Policy
    .Handle<SqlException>(ex => ex.Number == 1205)  // 死锁
    .WaitAndRetryAsync(3, retryAttempt =>
        TimeSpan.FromMilliseconds(100 * Math.Pow(2, retryAttempt)));

await retryPolicy.ExecuteAsync(() => db.SaveChangesAsync());

// 熔断
var circuitBreaker = Policy
    .Handle<HttpRequestException>()
    .CircuitBreakerAsync(5, TimeSpan.FromSeconds(30));

// 超时
var timeoutPolicy = Policy.TimeoutAsync(10);
```

### 与 Go 生态对照

| 能力 | .NET | Go |
|------|------|----|
| **重试+退避** | Polly / `HttpClientFactory` | `go-resiliency` / `backoff` |
| **熔断** | Polly CircuitBreaker | `sony/gobreaker` |
| **限流** | `System.Threading.RateLimiting` | `rate` (golang.org/x/time) |
| **超时** | `CancellationToken` | `context.WithTimeout` |


## Minimal API — 轻量 API

.NET 6+ 的 Minimal API 让 C# 写 API 的体验接近 Gin / Express：

```csharp
var builder = WebApplication.CreateBuilder(args);
var app = builder.Build();

// 路由
app.MapGet("/users/{id}", async (int id, AppDbContext db) =>
{
    var user = await db.Users.FindAsync(id);
    return user is not null ? Results.Ok(user) : Results.NotFound();
});

app.MapPost("/users", async (CreateUserRequest req, AppDbContext db) =>
{
    var user = new User { Name = req.Name, Email = req.Email };
    db.Users.Add(user);
    await db.SaveChangesAsync();
    return Results.Created($"/users/{user.Id}", user);
});

// 分组
var api = app.MapGroup("/api")
    .RequireAuthorization();

api.MapGet("/stats", StatsHandler);
api.MapPost("/batch", BatchHandler);

app.Run();
```

### Minimal API vs Controller

| 对比 | Minimal API | Controller |
|------|-------------|------------|
| **定义方式** | 委托/lambda | 类 + 属性 |
| **DI 注入** | 参数自动注入 | 构造函数 + `[FromServices]` |
| **参数绑定** | 自动绑定 | `[FromBody]` / `[FromQuery]` 显式标注 |
| **单元测试** | 集成测试为主 | 可独立 Mock Controller |
| **适用** | 小 API / 原型 / 简单微服务 | 复杂业务 / 团队规范 |

> **建议**：新项目中简单 CRUD 用 Minimal API，复杂逻辑用 Controller，互不冲突。


## 对照：N 层架构的 .NET 写法

把本篇所有进阶能力组合在一个典型微服务中：

```csharp
// 1. Minimal API 入口
var app = builder.Build();
app.MapPost("/api/orders", async (
    CreateOrderRequest req,
    OrderService service,
    CancellationToken ct) =>
{
    var order = await service.CreateAsync(req, ct);
    return Results.Created($"/api/orders/{order.Id}", order);
});

// 2. Service 中用 Polly 弹性策略
public class OrderService
{
    private readonly IAsyncPolicy _resiliencePolicy;

    public async Task<Order> CreateAsync(CreateOrderRequest req, CancellationToken ct)
    {
        return await _resiliencePolicy.ExecuteAsync(async () =>
        {
            // 3. EF Core + Span 高性能路径
            var order = new Order { /* ... */ };

            // 4. 发布事件到 Redis Stream / gRPC
            await _eventBus.PublishAsync(order, ct);

            return order;
        });
    }
}

// 5. Native AOT 发布
// dotnet publish -c Release -r linux-x64 --self-contained -p:PublishAot=true
```


## 笔记
（在此记录学习和实践中的理解）
