# ASP.NET Core 中级

> 01 篇覆盖了 IOC / AOP 核心，这篇补上日常开发必备的 Middleware Pipeline、Configuration 体系和 EF Core。

## Middleware Pipeline — 中间件管道

ASP.NET Core 的请求处理管道由中间件按顺序组成，每个中间件可以：
- 处理请求并短路返回（`app.Run`）
- 处理请求后传给下一个（`app.Use`）
- 按路径分支（`app.Map`）

### 管道模型

```
Request → Middleware1 → Middleware2 → Middleware3 → Controller
            ↓              ↓              ↓
         Response ←  ← Response ←  ← Response
```

### 三种注册方式

```csharp
// Use — 可以继续往下传
app.Use(async (context, next) =>
{
    Console.WriteLine("Before");
    await next(context);
    Console.WriteLine("After");
});

// Run — 终点中间件，不传下一个
app.Run(async context =>
{
    await context.Response.WriteAsync("Terminal");
});

// Map — 路径分支
app.Map("/health", healthApp =>
{
    healthApp.Run(async ctx =>
    {
        await ctx.Response.WriteAsync("Healthy");
    });
});
```

### 中间件顺序（重要）

注册顺序 = 执行顺序。反转顺序可能导致 bug：

```csharp
var app = builder.Build();

app.UseExceptionHandler();      // 1. 异常处理（最外层）
app.UseHttpsRedirection();      // 2. HTTPS
app.UseStaticFiles();           // 3. 静态文件
app.UseRouting();               // 4. 路由
app.UseCors();                  // 5. CORS
app.UseAuthentication();        // 6. 身份认证
app.UseAuthorization();         // 7. 授权
app.MapControllers();           // 8. 控制器
```

> **原则**：异常处理放最前面，终结点放最后面。调错顺序是 ASP.NET Core 最常见的 bug 之一。

### 自定义中间件类

```csharp
public class RequestTimingMiddleware
{
    private readonly RequestDelegate _next;

    public RequestTimingMiddleware(RequestDelegate next)
    {
        _next = next;
    }

    public async Task InvokeAsync(HttpContext context)
    {
        var sw = Stopwatch.StartNew();
        await _next(context);
        sw.Stop();

        var logger = context.RequestServices.GetRequiredService<ILogger<RequestTimingMiddleware>>();
        logger.LogInformation("{Path} 耗时 {Elapsed}ms",
            context.Request.Path, sw.ElapsedMilliseconds);
    }
}

// 注册
app.UseMiddleware<RequestTimingMiddleware>();
```


## Configuration — 配置体系

### 多数据源

ASP.NET Core 按优先级从多个源读取配置，后添加的覆盖先添加的：

```csharp
var builder = WebApplication.CreateBuilder(args);

builder.Configuration
    .SetBasePath(Directory.GetCurrentDirectory())
    .AddJsonFile("appsettings.json", optional: false)
    .AddJsonFile($"appsettings.{builder.Environment.EnvironmentName}.json", optional: true)
    .AddEnvironmentVariables()
    .AddCommandLine(args);
```

> 最终优先级：命令行 > 环境变量 > `appsettings.{env}.json` > `appsettings.json` > 默认值

### Options 模式

```csharp
// 1. 定义配置类
public class DatabaseOptions
{
    public const string SectionName = "Database";

    public string ConnectionString { get; set; } = "";
    public int MaxRetryCount { get; set; } = 3;
    public bool EnableLogging { get; set; } = false;
}

// 2. 注册
builder.Services.Configure<DatabaseOptions>(
    builder.Configuration.GetSection(DatabaseOptions.SectionName));

// 3. 注入使用
public class UserService
{
    private readonly DatabaseOptions _dbOptions;

    public UserService(IOptions<DatabaseOptions> dbOptions)
    {
        _dbOptions = dbOptions.Value;
    }
}
```

### 三种 Options 接口

| 接口 | 生命周期 | 是否热更新 | 示例 |
|------|----------|-----------|------|
| `IOptions<T>` | Singleton | 否 | 启动时读取一次 |
| `IOptionsSnapshot<T>` | Scoped | 是（每个请求重新读取） | 需要热更新的配置 |
| `IOptionsMonitor<T>` | Singleton | 是（变更通知） | 后台服务使用 |

```json
{
  "Database": {
    "ConnectionString": "Server=localhost;Database=mydb",
    "MaxRetryCount": 5
  }
}
```


## Entity Framework Core — ORM 框架

### DbContext 与模型定义

```csharp
public class AppDbContext : DbContext
{
    public DbSet<User> Users => Set<User>();
    public DbSet<Order> Orders => Set<Order>();

    protected override void OnConfiguring(DbContextOptionsBuilder options)
    {
        options.UseSqlServer(
            "Server=localhost;Database=mydb;Trusted_Connection=True");
    }

    protected override void OnModelCreating(ModelBuilder modelBuilder)
    {
        modelBuilder.Entity<User>(entity =>
        {
            entity.HasKey(e => e.Id);
            entity.Property(e => e.Name).HasMaxLength(100).IsRequired();
            entity.HasIndex(e => e.Email).IsUnique();
        });
    }
}

public class User
{
    public int Id { get; set; }
    public string Name { get; set; } = "";
    public string Email { get; set; } = "";
    public List<Order> Orders { get; set; } = new();
}
```

### 通过 DI 注册

```csharp
builder.Services.AddDbContext<AppDbContext>(options =>
    options.UseSqlServer(builder.Configuration.GetConnectionString("Default")));
```

### CRUD

```csharp
public class UserService
{
    private readonly AppDbContext _db;

    public UserService(AppDbContext db) => _db = db;

    // 创建
    public async Task<User> CreateAsync(string name, string email)
    {
        var user = new User { Name = name, Email = email };
        _db.Users.Add(user);
        await _db.SaveChangesAsync();
        return user;
    }

    // 查询
    public async Task<User?> GetByIdAsync(int id) =>
        await _db.Users.FindAsync(id);

    // 更新
    public async Task UpdateEmailAsync(int id, string email)
    {
        var user = await _db.Users.FindAsync(id);
        if (user is null) return;
        user.Email = email;
        await _db.SaveChangesAsync();
    }

    // 删除
    public async Task DeleteAsync(int id)
    {
        var user = await _db.Users.FindAsync(id);
        if (user is not null)
        {
            _db.Users.Remove(user);
            await _db.SaveChangesAsync();
        }
    }
}
```

### 关联查询

```csharp
// 延迟加载（需配置）
var user = await _db.Users.FindAsync(1);
Console.WriteLine(user.Orders.Count);  // 触发额外查询

// 预加载（Eager Loading）
var users = await _db.Users
    .Include(u => u.Orders)
    .ThenInclude(o => o.Items)
    .ToListAsync();

// 投影
var result = await _db.Users
    .Where(u => u.Age > 18)
    .Select(u => new { u.Name, OrderCount = u.Orders.Count })
    .ToListAsync();
```

### 迁移

```bash
# 安装 CLI 工具
dotnet tool install --global dotnet-ef

# 创建迁移
dotnet ef migrations Add InitialCreate

# 更新数据库
dotnet ef database update

# 生成 SQL 脚本（上线审核用）
dotnet ef migrations script
```

### EF Core 对照 GORM

| 概念 | EF Core | GORM |
|------|---------|------|
| **上下文** | `DbContext` | `*gorm.DB` |
| **模型配置** | Fluent API / Data Annotation | 结构体标签 (`gorm:"..."`) |
| **迁移** | `dotnet ef migrations` | `AutoMigrate(&Model{})` |
| **预加载** | `.Include(x => x.Orders)` | `.Preload("Orders")` |
| **变更追踪** | 自动追踪（`ChangeTracker`） | 手动 `Save` |
| **生命周期** | `AddDbContext` 注册 | 手动创建 `gorm.Open` |


## 笔记
（在此记录学习和实践中的理解）
