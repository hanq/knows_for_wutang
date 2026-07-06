# React 进阶

> 中级篇掌握了 Hooks 和路由，进阶深入 Suspense、性能优化、状态管理方案、Next.js 和测试——面试高级岗位的核心竞争力。

## Suspense — 异步加载

### React.lazy + Suspense（代码分割）

```jsx
import { lazy, Suspense } from "react";

const AdminPanel = lazy(() => import("./AdminPanel"));

function App() {
  return (
    <Suspense fallback={<Spinner />}>
      <AdminPanel />
    </Suspense>
  );
}
```

### Suspense 数据获取（React 18+）

```jsx
// 配合 use + Suspense（未来范式）
function UserProfile() {
  const user = use(fetchUser(1));   // Suspense 边界自动处理 loading
  return <div>{user.name}</div>;
}

function App() {
  return (
    <Suspense fallback={<Skeleton />}>
      <UserProfile />
    </Suspense>
  );
}
```

> Suspense 让数据获取和代码分割使用同一套 loading 机制，避免手动管理 `isLoading`。

### Suspense 嵌套

```jsx
<Suspense fallback={<LayoutSkeleton />}>
  <Layout>
    <Suspense fallback={<SidebarSkeleton />}>
      <Sidebar />
    </Suspense>
    <Suspense fallback={<ContentSkeleton />}>
      <Content />
    </Suspense>
  </Layout>
</Suspense>
```

## useTransition — 过渡优先级

```jsx
import { useState, useTransition } from "react";

function SearchPage() {
  const [query, setQuery] = useState("");
  const [isPending, startTransition] = useTransition();

  function handleChange(e) {
    // 紧急更新——输入框实时响应
    setQuery(e.target.value);

    // 非紧急更新——结果列表延迟
    startTransition(() => {
      setSearchResults(filterList(e.target.value));
    });
  }

  return (
    <div>
      <input value={query} onChange={handleChange} />
      {isPending && <Spinner />}
      <Results list={searchResults} />
    </div>
  );
}
```

> `useTransition` 标记非紧急更新，React 在确保 UI 响应之后才执行它，避免输入卡顿。

## 性能优化方案

### React.memo + useMemo + useCallback

```jsx
// 子组件——props 不变就不重渲染
const UserCard = React.memo(function UserCard({ user, onSelect }) {
  return (
    <div onClick={() => onSelect(user.id)}>
      {user.name}
    </div>
  );
});

function UserList({ users }) {
  const handleSelect = useCallback((id) => {
    navigate(`/users/${id}`);
  }, [navigate]);

  const sorted = useMemo(() =>
    [...users].sort((a, b) => a.name.localeCompare(b.name)),
    [users]
  );

  return sorted.map(u => (
    <UserCard key={u.id} user={u} onSelect={handleSelect} />
  ));
}
```

### useDeferredValue

```jsx
const [text, setText] = useState("");
const deferredText = useDeferredValue(text);    // 延迟值

const list = useMemo(() => {
  return bigList.filter(item => item.includes(deferredText));
}, [deferredText]);

return (
  <>
    <input value={text} onChange={e => setText(e.target.value)} />
    <SlowList items={list} />
  </>
);
```

### virtualization（虚拟列表）

```jsx
import { useVirtualizer } from "@tanstack/react-virtual";

function VirtualList({ items }) {
  const parentRef = useRef(null);

  const virtualizer = useVirtualizer({
    count: items.length,
    getScrollElement: () => parentRef.current,
    estimateSize: () => 50,
  });

  return (
    <div ref={parentRef} style={{ height: "400px", overflow: "auto" }}>
      <div style={{ height: virtualizer.getTotalSize() }}>
        {virtualizer.getVirtualItems().map(virtualItem => (
          <div
            key={virtualItem.key}
            style={{
              position: "absolute",
              top: 0,
              transform: `translateY(${virtualItem.start}px)`,
            }}
          >
            {items[virtualItem.index].name}
          </div>
        ))}
      </div>
    </div>
  );
}
```

## 状态管理方案

### Zustand（轻量推荐）

```javascript
import { create } from "zustand";

const useStore = create((set) => ({
  user: null,
  token: null,
  login: async (username, password) => {
    const res = await api.login(username, password);
    set({ user: res.user, token: res.token });
  },
  logout: () => set({ user: null, token: null }),
}));

// 组件中使用
function UserPanel() {
  const user = useStore((state) => state.user);
  const login = useStore((state) => state.login);
  // ...
}
```

### Redux Toolkit（大型项目）

```javascript
import { createSlice, configureStore } from "@reduxjs/toolkit";

const userSlice = createSlice({
  name: "user",
  initialState: { name: "", token: null },
  reducers: {
    setUser: (state, action) => {
      state.name = action.payload.name;
      state.token = action.payload.token;
    },
    logout: (state) => {
      state.name = "";
      state.token = null;
    },
  },
});

const store = configureStore({ reducer: { user: userSlice.reducer } });
```

| 对比 | Zustand | Redux Toolkit | Context |
|------|---------|---------------|---------|
| **体积** | ~1KB | ~12KB | 0（内置） |
| **样板代码** | 极少 | 中等 | 少 |
| **中间件** | 插件式 | 内置 | 无 |
| **性能** | 选择器避免重渲染 | 选择器避免 | 值变全重渲染 |
| **适用** | 中小项目 | 大项目 / 团队规范 | 简单跨层级传值 |

## Next.js 核心

### App Router

```jsx
// app/page.js → /
export default function Home() {
  return <div>Home</div>;
}

// app/users/[id]/page.js → /users/xxx
export default async function UserPage({ params }) {
  const user = await fetch(`/api/users/${params.id}`).then(r => r.json());

  return <div>{user.name}</div>;    // 服务端组件，默认 SSR
}
```

### 渲染策略

```javascript
// app/page.js
export default async function Page() {
  // 默认服务端组件——SSR
}

// "use client" 标记客户端组件
// app/components/SearchBar.js
"use client";
export default function SearchBar() {
  const [query, setQuery] = useState("");
  // ...
}
```

### 数据获取

```jsx
// 服务端组件——直接 fetch（缓存 + 去重）
export default async function Page() {
  const data = await fetch("https://api.example.com/data");

  // 重新验证（ISR）
  fetch("https://api.example.com/static", { next: { revalidate: 60 } });

  // 不缓存
  fetch("https://api.example.com/dynamic", { cache: "no-store" });
}
```

## Testing

```jsx
import { render, screen, fireEvent } from "@testing-library/react";
import userEvent from "@testing-library/user-event";

test("点击计数器按钮增加数值", async () => {
  render(<Counter />);

  const button = screen.getByRole("button", { name: /increment/i });
  await userEvent.click(button);

  expect(screen.getByText("1")).toBeInTheDocument();
});

// 异步组件测试
test("加载用户数据", async () => {
  render(<UserProfile userId={1} />);

  expect(screen.getByText(/loading/i)).toBeInTheDocument();

  // 等待异步完成
  expect(await screen.findByText("Alice")).toBeInTheDocument();
});
```

## 面试高频题

| 问题 | 核心回答 |
|------|---------|
| **Suspense 做了什么？** | 声明式 loading 边界，统一代码分割和数据加载的等待状态 |
| **useTransition vs useDeferredValue** | useTransition 标记过渡更新优先级；useDeferredValue 延迟某个值 |
| **React.memo 什么时候没用？** | props 每次都新建对象/函数时（配合 useCallback/useMemo） |
| **Redux Toolkit 比 Redux 好在哪？** | 内置 immer（直接修改 state）、createSlice 减少样板、createAsyncThunk |
| **Zustand vs Redux** | Zustand 轻量+零样板适合中小项目，Redux Toolkit 中间件+规范适合大型团队 |
| **Next.js App Router vs Pages Router** | App Router 服务端组件默认、layout 嵌套、streaming、更现代的 API |

## 笔记
