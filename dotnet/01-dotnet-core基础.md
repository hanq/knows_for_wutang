# .NET Core 基础

## 为什么需要掌握 .NET Core

> .NET Core 是跨平台、高性能的托管运行时，广泛应用于微服务、云原生和 DevOps 工具链开发。理解其核心机制，才能写出高效、可维护的 .NET 应用。

## 核心概念

| 概念 | 说明 |
|------|------|
| **CLR** | Common Language Runtime，负责 JIT 编译、GC 内存管理、异常处理 |
| **BCL** | Base Class Library，基础类库，提供集合、IO、线程等 |
| **IL** | Intermediate Language，C#/VB 编译后的中间码，运行时 JIT 为机器码 |
| **GC** | 分代垃圾回收（Gen 0/1/2），自动管理托管堆内存 |
| **Kestrel** | 跨平台的 ASP.NET Core Web 服务器 |
| **DI** | 内置依赖注入容器，管理对象的创建和生命周期 |

## IOC — 控制反转 / 依赖注入

### 为什么需要 IOC

写紧耦合代码容易测试难、扩展难。IOC（Inversion of Control）把对象创建的控制权交给容器，上层只声明"我需要什么"，不关心"谁来实现"。

### .NET Core 内置 DI 容器

ASP.NET Core 在 `Program.cs` 中通过 `builder.Services` 注册服务：

```csharp
var builder = WebApplication.CreateBuilder(args);

// 注册服务到 DI 容器
builder.Services.AddScoped<IUserRepository, UserRepository>();
builder.Services.AddTransient<ILogger, ConsoleLogger>();
builder.Services.AddSingleton<ICache, RedisCache>();

var app = builder.Build();
```

### 三种生命周期

| 生命周期 | 方法 | 说明 |
|----------|------|------|
| **Singleton** | `AddSingleton<T>()` | 整个应用生命周期内只创建一个实例 |
| **Scoped** | `AddScoped<T>()` | 每个请求（Scope）内共享一个实例 |
| **Transient** | `AddTransient<T>()` | 每次请求都创建新实例 |

### 构造函数注入

```csharp
public class UserService
{
    private readonly IUserRepository _repo;
    private readonly ILogger<UserService> _logger;

    // 由 DI 容器自动解析依赖
    public UserService(IUserRepository repo, ILogger<UserService> logger)
    {
        _repo = repo;
        _logger = logger;
    }
}
```

### 手动解析（服务定位器模式，慎用）

```csharp
var service = app.Services.GetRequiredService<IUserRepository>();
```

> **原则**：构造函数注入 > `IServiceProvider` 手动解析，后者容易导致隐式依赖。

## AOP — 面向切面编程

### 为什么需要 AOP

横切关注点（日志、缓存、鉴权、事务、异常处理）分散在每个业务方法中，重复且耦合。AOP（Aspect Oriented Programming）把这些逻辑抽取到"切面"中统一管理。

### .NET 中实现 AOP 的方式

| 方式 | 原理 | 适用场景 |
|------|------|----------|
| **过滤器（Filter）** | ASP.NET Core 管道中的 ActionFilter / ExceptionFilter | Web API 层横切逻辑 |
| **中间件（Middleware）** | ASP.NET Core 请求管道 | 请求/响应全局处理 |
| **动态代理（Castle.Core）** | 运行时生成代理类，拦截方法调用 | 业务层 AOP（如事务） |
| **Source Generator** | 编译时生成代码 | 性能敏感场景 |

### 1. 过滤器（Filter）

```csharp
public class LoggingActionFilter : IActionFilter
{
    public void OnActionExecuting(ActionExecutingContext context)
    {
        Console.WriteLine($"[AOP] 执行 {context.ActionDescriptor.DisplayName}");
    }

    public void OnActionExecuted(ActionExecutedContext context)
    {
        Console.WriteLine($"[AOP] 完成 {context.ActionDescriptor.DisplayName}");
    }
}

// 注册
builder.Services.AddControllers(options =>
{
    options.Filters.Add<LoggingActionFilter>();
});
```

### 2. 中间件（Middleware）

```csharp
app.Use(async (context, next) =>
{
    var sw = Stopwatch.StartNew();
    await next(context);
    sw.Stop();
    Console.WriteLine($"[AOP] {context.Request.Path} 耗时 {sw.ElapsedMilliseconds}ms");
});
```

### 3. 动态代理（Castle.Core）

```csharp
// 安装：dotnet add package Castle.Core
public class LoggingInterceptor : IInterceptor
{
    public void Intercept(IInvocation invocation)
    {
        Console.WriteLine($"[AOP] 调用 {invocation.Method.Name}");
        invocation.Proceed();
        Console.WriteLine($"[AOP] 返回 {invocation.Method.Name}");
    }
}

// 使用
var generator = new ProxyGenerator();
var proxy = generator.CreateInterfaceProxyWithTarget<IRepository>(realRepo, new LoggingInterceptor());
```

## IOC + AOP 实战组合

典型的场景：**使用 DI 注入服务，在服务上叠加 AOP 切面**。

```csharp
// 1. 定义接口和实现
public interface IOrderService
{
    Task<Order> CreateOrderAsync(CreateOrderRequest request);
}

public class OrderService : IOrderService
{
    public async Task<Order> CreateOrderAsync(CreateOrderRequest request)
    {
        // 业务逻辑
    }
}

// 2. 注册（Scoped 生命周期）
builder.Services.AddScoped<IOrderService, OrderService>();

// 3. 通过 Filter / Middleware / Castle 切面统一处理日志、事务、鉴权
```

## 笔记
（在此记录学习和实践中的理解）
