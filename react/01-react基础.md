# React 基础

> React 的核心哲学是"声明式 UI"——UI 是状态的函数（UI = f(state)）。面试重点在 JSX、组件、Hooks 和状态管理。

## 核心概念

| 概念 | 说明 |
|------|------|
| **JSX** | JavaScript XML 语法扩展，编译为 `React.createElement` 调用 |
| **虚拟 DOM** | JS 对象描述真实 DOM，通过 diff 算法最小化更新 |
| **单向数据流** | 数据从父组件流向子组件（props 不可变） |
| **声明式** | 描述"UI 应该长什么样"，不关心"怎么操作 DOM" |

## 创建应用

```jsx
import React from "react";
import { createRoot } from "react-dom/client";
import App from "./App";

const root = createRoot(document.getElementById("root"));
root.render(<App />);
```

## JSX 规则

```jsx
// 1. 单根节点（或 Fragment）
return (
  <>
    <h1>Title</h1>
    <p>Content</p>
  </>
);

// 2. 表达式用 {} 包裹
const name = "Alice";
return <p>Hello, {name}</p>;

// 3. 属性名驼峰
<div className="container" onClick={handleClick} style={{ color: "red" }} />

// 4. 条件渲染
{isLoggedIn ? <UserPanel /> : <LoginButton />}

// 5. 列表渲染 + key
{items.map(item => <li key={item.id}>{item.name}</li>)}
```

## 组件

### 函数组件（推荐，16.8+）

```jsx
function Greeting({ name, age = 18 }) {
  return <p>Hello, {name} (age: {age})</p>;
}
```

### Props

```jsx
// 父传子
<UserCard name="Alice" email="alice@example.com" />

// 子组件接收
function UserCard({ name, email, children }) {
  return (
    <div>
      <h2>{name}</h2>
      <p>{email}</p>
      {children}   {/* 插槽内容 */}
    </div>
  );
}
```

## 状态管理

### useState

```jsx
import { useState } from "react";

function Counter() {
  const [count, setCount] = useState(0);

  return (
    <div>
      <p>{count}</p>
      <button onClick={() => setCount(count + 1)}>+1</button>
      {/* 函数式更新（依赖前值） */}
      <button onClick={() => setCount(prev => prev + 1)}>+1</button>
    </div>
  );
}
```

> **状态不可直接修改**：`setCount(count + 1)` 而不是 `count++`。状态更新是异步批处理的。

### 状态提升

```jsx
function Parent() {
  const [value, setValue] = useState("");
  return (
    <>
      <Input value={value} onChange={setValue} />
      <Display text={value} />
    </>
  );
}

function Input({ value, onChange }) {
  return <input value={value} onChange={e => onChange(e.target.value)} />;
}
```

> 多个子组件共享状态时，把状态提升到最近的共同父组件。

## useEffect — 副作用

```jsx
import { useEffect } from "react";

function UserProfile({ userId }) {
  const [user, setUser] = useState(null);

  useEffect(() => {
    // 挂载 / userId 变化时执行
    fetch(`/api/users/${userId}`)
      .then(res => res.json())
      .then(setUser);

    // 清理函数——组件卸载或 userId 变化前执行
    return () => console.log("cleanup");
  }, [userId]);  // 依赖数组

  return <div>{user?.name}</div>;
}
```

### 依赖数组

| 写法 | 执行时机 |
|------|----------|
| `useEffect(fn)` | 每次渲染后执行 |
| `useEffect(fn, [])` | 仅挂载时执行一次 |
| `useEffect(fn, [a, b])` | a 或 b 变化时执行 |

### 常见用法

```jsx
// 获取数据
useEffect(() => {
  fetchData().then(setData);
}, []);

// 订阅/事件
useEffect(() => {
  window.addEventListener("resize", handler);
  return () => window.removeEventListener("resize", handler);
}, []);

// 更新标题
useEffect(() => {
  document.title = title;
}, [title]);
```

## 事件处理

```jsx
function Form() {
  const [text, setText] = useState("");

  function handleSubmit(e) {
    e.preventDefault();    // 阻止默认行为
    console.log(text);
  }

  return (
    <form onSubmit={handleSubmit}>
      <input value={text} onChange={e => setText(e.target.value)} />
      <button type="submit">提交</button>
    </form>
  );
}
```

## 条件渲染

```jsx
function Status({ isLoading, error, data }) {
  if (isLoading) return <Spinner />;
  if (error) return <Error msg={error.message} />;
  return <DataView data={data} />;
}
```

## 列表与 key

```jsx
function TodoList({ todos }) {
  return (
    <ul>
      {todos.map(todo => (
        <li key={todo.id}>
          {todo.text}
        </li>
      ))}
    </ul>
  );
}
```

> **key 必须唯一且稳定**：用数据 id，不要用 index（会导致子组件状态错乱）。

## 组件生命周期（Hooks 映射）

| 类组件 | Hooks 等价 |
|--------|-----------|
| `componentDidMount` | `useEffect(fn, [])` |
| `componentDidUpdate` | `useEffect(fn, [deps])` |
| `componentWillUnmount` | `useEffect(() => fn => fn, [])` 的清理函数 |
| `shouldComponentUpdate` | `React.memo` / `useMemo` |
| `constructor` | `useState` / `useRef` 初始化 |

## 面试高频题

| 问题 | 核心回答 |
|------|---------|
| **JSX 是什么？** | 语法糖，编译为 `React.createElement(type, props, ...children)` |
| **虚拟 DOM 比真实 DOM 快吗？** | 不一定，但能让开发者声明式编程 + 批量更新减少 DOM 操作 |
| **为什么 state 不能直接修改？** | 不可变性的需要——React 靠引用比较决定是否重渲染 |
| **useEffect 依赖数组为空 vs 不传 vs 有值** | `[]` 挂载一次、不传每次都执行、有值依赖变化执行 |
| **setState 是同步还是异步？** | 批处理——事件处理中异步，`setTimeout` / 原生事件中同步 |
| **为什么不要用 index 做 key？** | 列表插入/删除/重排时 index 变化，导致状态复用错乱 |

## 笔记
