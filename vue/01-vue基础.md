# Vue 基础

> Vue 的核心哲学是"渐进式"——可以从一个 script 标签开始，逐渐扩展到完整的 SPA 工程。面试重点在响应式原理、组件通信和生命周期。

## 核心概念

| 概念 | 说明 |
|------|------|
| **响应式** | 数据变化自动驱动视图更新，Vue 3 基于 Proxy |
| **模板** | HTML 扩展语法 + `v-` 指令，编译时做静态提升 |
| **组件** | 可复用的 UI 单元，`.vue` 单文件组件（SFC） |
| **MVVM** | ViewModel 即组件实例，数据绑定自动同步 View 和 Model |

## 创建应用

```javascript
// Vue 3
import { createApp } from "vue";
import App from "./App.vue";

const app = createApp(App);
app.mount("#app");
```

## 模板语法

### 插值

```vue
<template>
  <p>{{ message }}</p>
  <p v-text="message"></p>
  <p v-html="rawHtml"></p>
</template>
```

### 指令

| 指令 | 用途 | 示例 |
|------|------|------|
| `v-bind` / `:` | 动态绑定属性 | `:src="url"` |
| `v-model` | 双向绑定 | `v-model="name"` |
| `v-if` / `v-else-if` / `v-else` | 条件渲染（惰性） | — |
| `v-show` | 条件显示（CSS display） | — |
| `v-for` | 列表渲染 | `v-for="item in list" :key="item.id"` |
| `v-on` / `@` | 事件绑定 | `@click="handle"` |

### v-for + :key

```vue
<li v-for="(item, index) in items" :key="item.id">
  {{ index }}: {{ item.name }}
</li>
```

> **必须绑定 `:key`** ，Vue 用 key 进行 DOM 复用优化，不用 key 会导致状态错乱。优先用唯一 id，不用 index。

## 响应式基础

### ref — 基本类型

```javascript
import { ref } from "vue";

const count = ref(0);
count.value++;              // 取值/赋值必须 .value
```

### reactive — 对象

```javascript
import { reactive } from "vue";

const state = reactive({ count: 0, name: "Alice" });
state.count++;              // 直接属性访问，不需要 .value
state.name = "Bob";
```

### ref vs reactive

| 对比 | ref | reactive |
|------|-----|----------|
| **类型** | 任意（基本类型+对象） | 仅对象 |
| **访问** | `.value` | 直接访问属性 |
| **解构** | 会丢失响应性（需 `toRefs`） | 会丢失响应性 |
| **替换** | 可以整体替换 | 不可整体替换（用 `Object.assign`） |

## 计算属性与侦听器

### computed

```javascript
const fullName = computed(() => `${firstName.value} ${lastName.value}`);

// 可写
const fullName = computed({
  get: () => `${first.value} ${last.value}`,
  set: (val) => { /* 拆分赋值 */ },
});
```

> computed 惰性求值 + 缓存（依赖不变不重算），methods 每次渲染都执行。

### watch

```javascript
watch(count, (newVal, oldVal) => {
  console.log(`count: ${oldVal} → ${newVal}`);
});

// 深度监听
watch(() => state.obj, handler, { deep: true });

// 立即执行
watch(source, handler, { immediate: true });

// 多源
watch([count, name], ([newC, newN]) => { /* ... */ });
```

### watch vs computed

| 对比 | computed | watch |
|------|----------|-------|
| **语义** | 派生值 | 副作用 |
| **缓存** | 是 | 否 |
| **异步** | 不支持 | 支持 |
| **返回值** | 必须 return | 不需要 |

## 生命周期

```javascript
// Vue 3 Composition API
onBeforeMount(() => { /* 挂载前 */ });
onMounted(() => { /* DOM 已创建 */ });
onBeforeUpdate(() => { /* 更新前 */ });
onUpdated(() => { /* 更新完成 */ });
onBeforeUnmount(() => { /* 卸载前——清理定时器/订阅 */ });
onUnmounted(() => { /* 已卸载 */ });
```

```
创建 → setup()
  ↓
挂载 → onBeforeMount → onMounted
  ↓
更新 → onBeforeUpdate ↔ onUpdated
  ↓
卸载 → onBeforeUnmount → onUnmounted
```

> 面试常见问：`onMounted` 里发请求、`onUnmounted` 里清除副作用。

## 组件通信

| 方式 | 方向 | 说明 |
|------|------|------|
| **props** | 父 → 子 | `defineProps` 声明 |
| **emit** | 子 → 父 | `defineEmits` 声明自定义事件 |
| **v-model** | 双向 | 父子双向绑定，语法糖 |
| **provide/inject** | 祖先 → 后代 | 深度传递不逐层 props |
| **slot** | 父 → 子（内容） | 插槽分发内容 |
| **pinia / vuex** | 全局 | 全局状态管理 |

### Props

```vue
<!-- Child.vue -->
<script setup>
const props = defineProps({
  title: String,
  count: { type: Number, default: 0 },
});
</script>
```

### Emit

```vue
<script setup>
const emit = defineEmits(["update"]);
emit("update", newValue);
</script>
```

### 事件冒泡

Vue 事件不冒泡，子传父只能通过 `emit`。

## 条件与列表

```vue
<template v-if="loading">
  <Spinner />
</template>
<template v-else>
  <Item v-for="item in list" :key="item.id" :item="item" />
</template>
```

> `v-if` 和 `v-for` 不能同时用在同一个元素上（Vue 3 中 `v-if` 优先级高于 `v-for`）。

## 面试高频题

| 问题 | 核心回答 |
|------|---------|
| **Vue 2 vs Vue 3 区别** | Composition API、Proxy 替代 defineProperty、Fragment、Teleport、Suspense、Tree-shaking |
| **响应式原理** | Vue 2 `Object.defineProperty`（无法监听新增/删除属性）→ Vue 3 `Proxy`（拦截全部操作） |
| **为什么 :key 是必须的** | 虚拟 DOM diff 时用 key 标识节点复用，不用 key 可能导致状态错乱 |
| **v-if vs v-show** | v-if 惰性（条件渲染），v-show 始终渲染（CSS display）；高频切换用 v-show |
| **computed vs methods vs watch** | computed 缓存+派生值、methods 不缓存、watch 异步副作用 |

## 笔记
