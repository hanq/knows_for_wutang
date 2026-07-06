# React 中级

> 基础篇掌握了 JSX 和常用 Hooks，中级深入高级 Hooks、自定义 Hooks、Context、React Router、状态管理和性能优化基础。

## 深入 Hooks

### useReducer — 复杂状态

```jsx
import { useReducer } from "react";

const initialState = { count: 0 };

function reducer(state, action) {
  switch (action.type) {
    case "increment": return { count: state.count + 1 };
    case "decrement": return { count: state.count - 1 };
    case "reset":     return { count: action.payload };
    default:          throw new Error("Unknown action");
  }
}

function Counter() {
  const [state, dispatch] = useReducer(reducer, initialState);
  return (
    <>
      <p>{state.count}</p>
      <button onClick={() => dispatch({ type: "increment" })}>+</button>
      <button onClick={() => dispatch({ type: "decrement" })}>-</button>
      <button onClick={() => dispatch({ type: "reset", payload: 0 })}>重置</button>
    </>
  );
}
```

> `useState` 的底层就是 `useReducer`。多个状态关联变化或逻辑复杂时用 `useReducer`。

### useRef — 引用与可变值

```jsx
import { useRef } from "react";

function TextInput() {
  const inputRef = useRef(null);           // DOM 引用

  function focus() {
    inputRef.current.focus();
  }

  return <input ref={inputRef} />;
}

// 保存跨渲染周期的可变值（不触发重渲染）
function Timer() {
  const intervalRef = useRef(null);

  function start() {
    intervalRef.current = setInterval(tick, 1000);
  }

  function stop() {
    clearInterval(intervalRef.current);
  }

  useEffect(() => () => clearInterval(intervalRef.current), []);
}
```

> `useRef` 返回的对象在组件整个生命周期内保持不变。修改 `.current` 不触发重渲染。

### useContext — 跨层级共享

```jsx
import { createContext, useContext, useState } from "react";

// 1. 创建 Context
const ThemeContext = createContext("light");

// 2. Provider 提供值
function App() {
  const [theme, setTheme] = useState("light");
  return (
    <ThemeContext.Provider value={{ theme, setTheme }}>
      <Toolbar />
    </ThemeContext.Provider>
  );
}

// 3. 任意后代组件消费
function Toolbar() {
  const { theme, setTheme } = useContext(ThemeContext);
  return (
    <button onClick={() => setTheme(theme === "light" ? "dark" : "light")}>
      Current: {theme}
    </button>
  );
}
```

### useMemo — 记忆化值

```jsx
const sortedList = useMemo(() => {
  return items.sort((a, b) => a.name.localeCompare(b.name));
}, [items]);                          // items 不变就不重算
```

### useCallback — 记忆化函数

```jsx
const handleClick = useCallback(() => {
  doSomething(id);
}, [id]);                             // id 不变，函数引用不变
```

> `useMemo` 缓存值，`useCallback` 缓存函数。两者都是性能优化手段，**不要默认使用**——只在子组件依赖引用相等性（如 `React.memo` 包裹的组件）时才有收益。

### useDeferredValue — 延迟更新

```jsx
const [query, setQuery] = useState("");
const deferredQuery = useDeferredValue(query);   // 延迟更新，优先保证 UI 响应

const suggestions = useMemo(() => {
  return filterList(deferredQuery);
}, [deferredQuery]);
```

> 适用于输入框 + 大列表过滤的场景，让输入保持流畅，过滤结果稍后渲染。

## React Router

```jsx
import { createBrowserRouter, RouterProvider, useParams, useNavigate, Link, Outlet } from "react-router-dom";

const router = createBrowserRouter([
  { path: "/", element: <Layout />,              // Layout 含 <Outlet />
    children: [
      { index: true, element: <Home /> },
      { path: "users", element: <UserList /> },
      { path: "users/:id", element: <UserDetail /> },
    ],
  },
  { path: "*", element: <NotFound /> },
]);

function App() { return <RouterProvider router={router} />; }

// 组件内
function UserDetail() {
  const { id } = useParams();
  const navigate = useNavigate();
  return (
    <div>
      <p>User: {id}</p>
      <button onClick={() => navigate("/users")}>返回</button>
    </div>
  );
}
```

### loader / action（v6.4+）

```jsx
const router = createBrowserRouter([
  {
    path: "/users/:id",
    loader: async ({ params }) => {
      const res = await fetch(`/api/users/${params.id}`);
      return res.json();
    },
    Component: UserDetail,
  },
]);

function UserDetail() {
  const user = useLoaderData();     // 路由加载的数据，无需 useEffect
  // ...
}
```

## Context + useReducer = 轻量状态管理

```jsx
// store.js
const TodoContext = createContext(null);

function todoReducer(state, action) {
  switch (action.type) {
    case "add":    return [...state, action.payload];
    case "toggle": return state.map(t => t.id === action.id ? { ...t, done: !t.done } : t);
    case "delete": return state.filter(t => t.id !== action.id);
    default:       return state;
  }
}

export function TodoProvider({ children }) {
  const [todos, dispatch] = useReducer(todoReducer, []);
  return (
    <TodoContext.Provider value={{ todos, dispatch }}>
      {children}
    </TodoContext.Provider>
  );
}

export function useTodos() {
  return useContext(TodoContext);
}
```

> 简单应用不需要 Redux——Context + useReducer 足够。只有当 Context 导致频繁重渲染时才考虑 Zustand / Redux Toolkit。

## 自定义 Hooks

```jsx
// useFetch.js
import { useState, useEffect } from "react";

export function useFetch(url) {
  const [data, setData] = useState(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);

  useEffect(() => {
    let cancelled = false;
    setLoading(true);

    fetch(url)
      .then(res => res.json())
      .then(d => { if (!cancelled) setData(d); })
      .catch(e => { if (!cancelled) setError(e); })
      .finally(() => { if (!cancelled) setLoading(false); });

    return () => { cancelled = true; };    // 防止竞态
  }, [url]);

  return { data, loading, error };
}

// 使用
function UserList() {
  const { data, loading } = useFetch("/api/users");
  if (loading) return <Spinner />;
  return <List data={data} />;
}
```

> 自定义 Hook 以 `use` 开头，内部可以调用其他 Hooks，是实现逻辑复用的首选方式。

## 受控 vs 非受控组件

```jsx
// 受控——数据由 React 控制
function Controlled() {
  const [value, setValue] = useState("");
  return <input value={value} onChange={e => setValue(e.target.value)} />;
}

// 非受控——DOM 自己维护状态
function Uncontrolled() {
  const ref = useRef(null);
  function handleSubmit() {
    console.log(ref.current.value);
  }
  return <input ref={ref} />;
}
```

> 受控组件可预测、易调试；非受控组件性能好、适合表单很少交互的场景。React 多数场景推荐受控。

## 面试高频题

| 问题 | 核心回答 |
|------|---------|
| **useReducer 何时用** | 状态逻辑复杂、多个状态关联变化、或下一个状态依赖前一个状态 |
| **useRef 与 useState 区别** | useRef 修改不触发重渲染，适合 DOM 引用/定时器 id |
| **Context 的缺点** | Provider 值变化时所有消费组件都重渲染，需配合 useMemo 或拆分 Context |
| **React.memo 原理** | 浅比较 props，值不变跳过渲染。配合 useCallback/useMemo 使用 |
| **自定义 Hook 解决的问题** | 组件间带状态逻辑复用（避免 HOC / render props 嵌套地狱） |
| **受控 vs 非受控** | 受控：React 控制输入值；非受控：DOM 自己管理，通过 ref 读取 |

## 笔记
