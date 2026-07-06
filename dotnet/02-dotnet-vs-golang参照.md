# .NET Core × Go 技术点对照与互相借鉴

> 同一根光谱的两端：.NET Core 厚重完善、体系成熟；Go 简洁克制、并发原生。对照不是为了分优劣，而是让两边开发者都看到"另一种写法"的可能。

## 总览对照表

| 维度 | .NET Core | Go | 互相借鉴 |
|------|-----------|----|----------|
| **并发模型** | Task + async/await + TPL | goroutine + channel + select | .NET 学 CSP 通信风格；Go 学结构化并发编排 |
| **依赖注入** | 内置 DI 容器，构造函数注入 | 手动注入 / dig / wire | Go 学内置容器的生命周期管理；.NET 学 wire 的编译期注入思路 |
| **AOP** | Filter / Middleware / Castle 动态代理 | Gin 中间件 / 装饰器模式 | .NET 学装饰器链的简洁性；Go 学动态代理的统一拦截能力 |
| **GC** | 分代 GC（Gen 0/1/2），工作站/服务器模式 | 非分代并发三色标记 GC | .NET 关注 STW 延迟，学 Go 的并发标记设计 |
| **接口系统** | 显式 implements | 隐式满足（duck typing） | .NET 的显式接口冲突解决更精确；Go 的隐式接口更灵活、测试更友好 |
| **反射** | `System.Reflection`，API 丰富 | `reflect` 包，功能精炼 | .NET 反射太容易滥用，学 Go 的克制原则；Go 学 .NET 的 Emit 做高性能动态代码生成 |
| **泛型** | 1.0 就有的真泛型（reified） | Go 1.18 引入，约束较严格 | Go 学 .NET 的协变/逆变和运行时类型保留 |
| **错误处理** | try-catch 异常模型 | 多返回值 + error 接口 | .NET 学 error 作为值显式处理；Go 学 panic-recover 的异常兜底机制 |
| **Http 框架** | ASP.NET Core Middleware 管道 | Gin / Echo 中间件链 | 设计惊人地相似，差异在生态丰富度 |


## 1. 并发模型：Task ⇄ goroutine

### Go 的 CSP 风格

goroutine 和 channel 的思想是 **"Do not communicate by sharing memory; instead, share memory by communicating"**：

```go
func worker(tasks <-chan Task, results chan<- Result) {
    for task := range tasks {          // 从 channel 拿任务
        results <- process(task)       // 结果送回 channel
    }
}
```

### .NET 的 Task 风格

```csharp
await Task.WhenAll(
    Enumerable.Range(0, 10).Select(i => ProcessAsync(i))
);
```

### .NET 可以学习 Go 的

**CSP 通信风格**：.NET 也有 `Channel<T>`（System.Threading.Channels），但大多数 .NET 开发者习惯用共享内存 + 锁或 TPL Dataflow。引入 channel 能写出更清晰的生产者-消费者模型：

```csharp
// .NET 的 System.Threading.Channels，和 Go channel 思路一致
var channel = Channel.CreateUnbounded<Task>();

// 生产者
await channel.Writer.WriteAsync(newTask);

// 消费者
await foreach (var task in channel.Reader.ReadAllAsync())
{
    await processTask(task);
}
```

**结构化并发**：Go 的 `errgroup` / `sync.WaitGroup` 让 .NET 开发者看到"没有 async/await 冒泡"的并发编排：

```go
g, ctx := errgroup.WithContext(ctx)
g.Go(func() error { return fetchData(ctx) })
g.Go(func() error { return processData(ctx) })
if err := g.Wait(); err != nil { ... }
```

### Go 可以学习 .NET 的

**结构化并发编排**：.NET 的 `Task.WhenAll` / `Task.WhenAny` 和 CancellationToken 集成比 Go 的 channel + select 更直观：

```csharp
// 超时 + 多个任务任意一个完成
var completed = await Task.WhenAny(
    ProcessAsync(ct),
    Task.Delay(TimeSpan.FromSeconds(5), ct)
);
```

Go 的 `context.WithTimeout` + `select` 能达到相同效果，但多了样板：

```go
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()

select {
case result := <-processAsync(ctx):
    // 完成
case <-ctx.Done():
    // 超时
}
```

**IAsyncEnumerable<T>**：.NET 的 `await foreach` 让流式消费非常自然：

```csharp
await foreach (var item in GetDataStreamAsync(ct))
{
    Process(item);
}
```
Go 的 channel + `for range` 语义等价，但 .NET 的 `CancellationToken` 不需要在 channel 里传递，框架层面自动中止。


## 2. IOC / DI

| 建议 | 说明 |
|------|------|
| **Go → 学生命周期管理** | .NET 的 `Singleton/Scoped/Transient` 三态是实用总结，Go 的 DI 方案（dig/wire）缺少类似的生命周期控制，可以通过 `sync.Pool` 或手搓实现 |
| **Go → 学构造函数注入风格** | 约定优于配置，构造函数参数就是依赖清单，一目了然 |
| **.NET → 学编译期 DI** | .NET 的 `IServiceProvider` 运行时解析，Go 的 wire 在编译期生成注入代码，跑起来之前就能发现缺失依赖。.NET 社区的 `StrongInject` 已经在走这条路线 |

### 结构对比

```go
// Go（wire 编译期注入）
func InitializeApp() (*App, error) {
    wire.Build(NewConfig, NewDB, NewUserService, NewHandler)
    return nil, nil
}

// 编译后 wire_gen.go
func InitializeApp() (*App, error) {
    config := NewConfig()
    db := NewDB(config)
    svc := NewUserService(db)
    handler := NewHandler(svc)
    return &App{Handler: handler}, nil
}
```

```csharp
// .NET（运行时注入）
builder.Services.AddScoped<IUserService, UserService>();
builder.Services.AddSingleton<IDbConnection>(sp =>
{
    var config = sp.GetRequiredService<IConfig>();
    return new SqlConnection(config.ConnectionString);
});
```


## 3. AOP

### 结构对比

| 层 | .NET | Go |
|----|------|----|
| **HTTP 层** | `IActionFilter` / `IExceptionFilter` | Gin / Echo 中间件 |
| **管道层** | `app.Use(...)` Middleware | Gin `r.Use(...)` |
| **业务层** | Castle.Core 动态代理 | 装饰器模式 |
| **编译期** | Source Generator | `go generate` + 代码生成 |

### Go 的装饰器链值得 .NET 学习

```go
func Logging(logger *slog.Logger) Decorator {
    return func(f AnyFunc) AnyFunc {
        return func(args ...any) ([]any, error) {
            logger.Info("call", "args", args)
            result, err := f(args...)
            logger.Info("return", "result", result, "err", err)
            return result, err
        }
    }
}

// 使用
handler = Logging(logger)(Metrics(monitor)(handler))
```

Go 没有动态代理（接口 + 反射做代价很高），但**装饰器链**的显式组合在可读性和调试上都比 Castle 的黑盒拦截要可控——.NET 可以借鉴这种"显式大于隐式"的 AOP 理念。

### .NET 的动态代理值得 Go 学习

Go 社区目前在尝试用 `reflect` 做通用方法拦截，但性能差且 API 丑陋。.NET 的 `DispatchProxy` / Castle `IInterceptor` 展示了如何用动态代理**统一处理所有横切关注点**，Go 的 `go:generate` + 模板可以在编译期达到类似效果（如 Kratos 的中间件生成器）。


## 4. GC

| 特性 | .NET | Go |
|------|------|----|
| **分代** | Gen 0/1/2 + 大对象堆 (LOH) | 非分代 |
| **算法** | Mark-Compact + 并发标记 | 三色标记清除 |
| **写屏障** | 卡片表 / SATB（快照） | 混合写屏障 |
| **STW 时间** | 工作站模式侧重延迟，服务器模式侧重吞吐 | 目标 < 500µs |
| **调优** | GC 模式 / 延迟级别 / 工作站 vs 服务器 | GOGC / `debug.SetGCPercent` |

### Go 的并发标记值得 .NET 学

Go 从 1.5 开始就做到几乎无 STW 的三色并发标记，.NET 到 .NET Core 3.0 才引入 Server GC 的并发标记，但 Gen 2 回收有时仍会触发 STW。Go 的**非分代 + 并发标记**思路说明：分代不是必须的，低延迟可以靠更好的并发算法实现。

### .NET 的分代 GC 值得 Go 学

Go 的 GC 每次扫描全堆，大堆（>10GB）时 CPU 开销明显。.NET 的分代策略（小对象在 Gen 0 就回收了大部分）说明：不是所有对象都需要全堆扫描。Go 社区讨论很久的分代 GC 方向（Go 1.24+ 已有实验性分代 GC），正是借鉴了 .NET 的分代思想。


## 5. 接口系统

| 特性 | .NET | Go |
|------|------|----|
| **声明方式** | `interface IReader { ... }` + `class File : IReader` | `type Reader interface { ... }`，类型隐式满足 |
| **显式实现** | `void IReader.Read() { }` 解决命名冲突 | 不支持，通过嵌入解决 |
| **空接口** | `object` / 泛型 | `interface{}`（1.18+ 的 `any` 等价）|
| **泛型约束** | `where T : IComparable` | `[T constraints.Comparable]` |

### Go 的隐式接口值得 .NET 学

Go 的隐式接口让**模拟和测试极其轻松**：

```go
// 不需要改动生产代码就能 mock
type mockStore struct{}
func (m *mockStore) Get(id string) (Item, error) {
    return Item{ID: id}, nil
}
var _ Store = (*mockStore)(nil) // 编译期检查
```

.NET 的 mock 需要接口或虚方法 + Moq/NSubstitute 运行时生成。Go 的方式更简单：定义一个接口，生产实现，测试用另一个实现替换。.NET 可以借鉴"接口属于使用者而非定义者"的思路——客户端代码定义自己需要的接口，而不是被动接受服务端定义的接口。

### .NET 的显式接口实现值得 Go 学

```csharp
interface IReader { int Read(); }
interface IDevice { int Read(); }

class UsbDrive : IReader, IDevice
{
    int IReader.Read() => 0;   // 不同接口的同名方法可分别实现
    int IDevice.Read() => 1;
}
```

Go 遇到同名方法冲突只能靠嵌入 + 重命名，比较繁琐。Go 可以学习 .NET 的显式接口实现来避免接口冲突时的 hack。


## 6. 错误处理

```go
// Go — error 是值
result, err := doSomething()
if err != nil {
    return fmt.Errorf("doSomething: %w", err)
}
```

```csharp
// .NET — 异常
try
{
    var result = await DoSomethingAsync();
}
catch (SqlException ex) when (ex.Number == 1205)
{
    _logger.LogWarning("死锁，重试");
    // 重试
}
```

### Go 的 error-as-value 值得 .NET 学

.NET 的异常开销大（展开调用栈、收集 StackTrace），不适合做常规流程控制。Go 显式检查 error 的思路，让 .NET 开发者思考：**哪些错误真的需要异常？** 验证错误、业务逻辑错误完全可以用 `Result<T, E>` 模式（OneOf / FluentResults）替代异常。

### .NET 的异常兜底值得 Go 学

Go 的原则是"处理每个 error"，但实际项目中很容易出现：

```go
err := doSomething()
if err != nil {
    log.Printf("something went wrong: %v", err)
    // 然后忘记 return
}
// 在 nil err 后继续执行...
```
.NET 的 `try-catch-finally` + `throw` 保证异常被全局捕获，不会"忘记处理"。Go 可以学 .NET 的全局 recover 兜底 + 更规范的 error 包装（已有 `errors.Is/As`，还可以补上类似异常过滤器的能力）。


## 7. 工程实践互鉴

| 建议 | 说明 |
|------|------|
| **Go → 学 DI 容器** | Go 生态（dig / wire）缺少类似 .NET 的 Scoped 生命周期管理，大型项目需要手动实现 |
| **Go → 学 Source Generator 做 AOP** | Go 的 `go generate` 可以更强，.NET 的 Roslyn Source Generator 给了编译期代码生成的范式 |
| **.NET → 学 build 速度** | Go 的毫秒级编译是工程优势，.NET 可以借鉴增量编译 / 模块化 |
| **.NET → 学并发原语** | channel + select + errgroup 的原生集成值得 .NET 的 `System.Threading.Channels` 推广和简化 |
| **Go → 学中间件规范** | .NET 的 `IApplicationBuilder` + `UseMiddleware<T>` 是有良好规范的管道模式，Go 的各框架中间件签名不统一 |
| **.NET → 学部署体积** | Go 单二进制部署比 .NET 的 runtime + dll 轻太多，.NET 的 Native AOT 正在追赶 |
| **Go → 学包管理成熟度** | .NET 的 NuGet 作为中央仓库 + 版本锁定比 Go Modules 的语义更明确、冲突更少 |

## 总结

```
.NET Core = 工程完备性                    Go = 语言简洁性
     |                                        |
     |-- 完善的 DI 容器                   |-- CSP 原生并发
     |-- 动态代理 AOP                     |-- 隐式接口
     |-- 分代 GC                          |-- error-as-value
     |-- 异常兜底                         |-- 编译速度
     |-- 丰富的反射 API                   |-- 单二进制部署
     |-- 泛型成熟度                       |-- 并发原语原生集成
```

**互相取经**：.NET 从 Go 学"少即是多"的克制，Go 从 .NET 学"体系完整"的工程化。两者都在向彼此靠拢——.NET 的 Native AOT、Go 的泛型和实验性分代 GC 就是最好的证明。

## 笔记
（在此记录学习中的理解和后续补充）
