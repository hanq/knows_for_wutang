# Vue 进阶

> 中级篇掌握了 Composition API 和路由，进阶深入 SSR、性能优化、组合式函数设计模式和源码级理解——应对高级面试和复杂项目。

## SSR — 服务端渲染

### CSR vs SSR vs SSG

| 对比 | CSR | SSR | SSG |
|------|-----|-----|-----|
| **渲染位置** | 浏览器 | 每次请求服务端 | 构建时 |
| **首次内容 (FCP)** | 慢 | 快 | 最快 |
| **SEO** | 差 | 好 | 好 |
| **动态数据** | 实时 | 实时 | 静态 |
| **服务器负载** | 无 | 有 | 无 |

### Nuxt 3 基础

```javascript
// nuxt.config.ts
export default defineNuxtConfig({
  ssr: true,                   // 开启 SSR
  modules: ["@nuxt/ui"],
  app: {
    head: { title: "My App" },
  },
});
```

```vue
<script setup>
// useFetch 自动处理 CSR/SSR
const { data: users, pending } = await useFetch("/api/users");
</script>

<template>
  <div v-if="pending">Loading...</div>
  <div v-else>
    <div v-for="user in users" :key="user.id">{{ user.name }}</div>
  </div>
</template>
```

### Nuxt 页面与路由（文件系统路由）

```vue
<!-- pages/index.vue → / -->
<!-- pages/users/[id].vue → /users/:id -->
<script setup>
const route = useRoute();
const { data: user } = await useFetch(`/api/users/${route.params.id}`);
</script>
```

### 渲染模式选择

```javascript
// 整个站点 SSG
export default defineNuxtConfig({ ssr: false, target: "static" });

// 混合——某些路由 SSG，某些 SSR
export default defineNuxtConfig({
  routeRules: {
    "/": { prerender: true },                          // SSG
    "/admin/**": { ssr: false },                       // SPA
    "/users/**": { swr: true },                        // ISR
  },
});
```

### 数据获取策略

| 方式 | 说明 |
|------|------|
| `useFetch` | 最简方案，自动处理 CSR/SSR 双端 |
| `useAsyncData` | 复杂逻辑（自定义缓存/转换） |
| `$fetch` | 仅客户端请求 |
| `useLazyFetch` | 非阻塞渲染（先显示 fallback） |

## 性能优化

### 虚拟列表

```vue
<script setup>
import { ref, computed, onMounted } from "vue";

const items = ref([]);
const visibleCount = 10;
const startOffset = ref(0);
const containerRef = ref(null);

const visibleItems = computed(() =>
  items.value.slice(startOffset.value, startOffset.value + visibleCount)
);

function onScroll() {
  const scrollTop = containerRef.value.scrollTop;
  startOffset.value = Math.floor(scrollTop / itemHeight);
}
</script>
```

### 异步组件 + 代码分割

```vue
<script setup>
import { defineAsyncComponent } from "vue";

// 按需加载——大组件才分割（超过 2KB 压缩后）
const AdminPanel = defineAsyncComponent(() => import("./AdminPanel.vue"));

// 加载状态
const AdminPanel = defineAsyncComponent({
  loader: () => import("./AdminPanel.vue"),
  loadingComponent: Spinner,
  delay: 200,               // 200ms 内加载完就不显示 loading
  errorComponent: ErrorComp,
  timeout: 3000,
});
</script>
```

### keep-alive

```vue
<!-- 缓存组件状态，切换回来不重新创建 -->
<KeepAlive :max="5">
  <component :is="currentTab" />
</KeepAlive>
```

> 场景：Tab 切换、列表页→详情页→返回列表保持滚动位置。

### defineAsyncComponent 分组

```javascript
// vite.config.js 配置 chunk 名称
export default defineConfig({
  build: {
    rollupOptions: {
      output: {
        manualChunks(id) {
          if (id.includes("node_modules")) {
            return "vendor";
          }
        },
      },
    },
  },
});
```

## 组合式函数设计模式

### 状态工厂模式

```javascript
// useCounter.js — 可创建多个独立实例
export function useCounter(initialValue = 0) {
  const count = ref(initialValue);
  const double = computed(() => count.value * 2);

  function increment() { count.value++; }
  function reset() { count.value = initialValue; }

  return { count, double, increment, reset };
}

// 使用——每个组件有自己的独立 counter
const counter1 = useCounter(0);
const counter2 = useCounter(100);
```

### 单例模式（全局状态）

```javascript
// useGlobalCounter.js — 全局唯一实例
import { ref, computed } from "vue";

const globalCount = ref(0);     // 模块外声明，全局单例

export function useGlobalCounter() {
  const double = computed(() => globalCount.value * 2);

  function increment() { globalCount.value++; }

  return { count: globalCount, double, increment };
}
```

## Teleport + Suspense + Transition

### Suspense

```vue
<template>
  <Suspense>
    <template #default>
      <AsyncComponent />        <!-- 等待异步 setup 完成 -->
    </template>
    <template #fallback>
      <Spinner />
    </template>
  </Suspense>
</template>

<script setup>
// 异步组件内
const data = await fetchData();  // setup 顶层 await
</script>
```

### Transition

```vue
<Transition name="fade" mode="out-in">
  <component :is="currentView" :key="currentView" />
</Transition>

<style>
.fade-enter-active, .fade-leave-active {
  transition: opacity 0.3s;
}
.fade-enter-from, .fade-leave-to {
  opacity: 0;
}
</style>
```

## 面试高频题

| 问题 | 核心回答 |
|------|---------|
| **SSR 解决了什么问题？** | SEO 差、首屏白屏时间长 |
| **Nuxt 数据获取 useFetch vs $fetch** | useFetch 双端（SSR 时在服务端请求），$fetch 仅客户端 |
| **虚拟列表为什么快？** | 只渲染可视区域 DOM，减少 DOM 节点和 diff 开销 |
| **defineAsyncComponent 的原理？** | Webpack/Rollup 代码分割 + 异步加载 chunk + 加载状态管理 |
| **KeepAlive 怎么撤销？** | include/exclude 控制哪些组件缓存，max 限制最大缓存数 |

## 笔记
