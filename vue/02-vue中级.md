# Vue 中级

> 基础篇掌握了组件和响应式，中级深入 Composition API、路由、状态管理、插槽和组合式函数——这些是真实项目的主力技能。

## Composition API 深入

### setup 函数 vs \<script setup\>

```vue
<!-- 推荐（语法糖） -->
<script setup>
import { ref, onMounted } from "vue";
const count = ref(0);
onMounted(() => console.log("mounted"));
</script>
```

> `<script setup>` 省去 `return`、顶层的 import/变量/函数直接在模板中使用，是 Vue 3 组件的标准写法。

### 响应式工具函数

```javascript
import { ref, reactive, toRefs, toRef, unref, isRef } from "vue";

// toRefs — 解构 reactive 不丢失响应性
const state = reactive({ x: 0, y: 0 });
const { x, y } = toRefs(state);    // x.value / y.value 保持响应

// toRef — 单个属性转为 ref
const xRef = toRef(state, "x");

// unref — 内部自动 .value（ref 取 value，非 ref 原样返回）
const val = unref(maybeRef);       // 等价于 isRef(maybeRef) ? maybeRef.value : maybeRef

// isRef / isReactive / isProxy — 类型判断
```

### shallowRef / shallowReactive

```javascript
const shallow = shallowRef({ a: 1, b: { c: 2 } });
shallow.value.a = 2;              // 不触发更新！shallowRef 只追踪 .value 变化
shallow.value = { a: 3, b: { } }; // 触发更新（整体替换）
```

> 性能场景：大对象只关心顶层引用变化，内部字段不变更时用 shallowRef 避免深层次追踪开销。

### triggerRef

```javascript
const data = shallowRef([1, 2, 3]);
data.value.push(4);               // shallowRef 不追踪数组内变化
triggerRef(data);                 // 手动触发更新
```

## Vue Router

### 路由配置

```javascript
import { createRouter, createWebHistory } from "vue-router";

const routes = [
  { path: "/", component: Home },
  { path: "/users/:id", component: UserDetail, props: true },
  {
    path: "/admin",
    component: AdminLayout,
    children: [
      { path: "", component: Dashboard },           // /admin
      { path: "users", component: AdminUsers },     // /admin/users
    ],
  },
  { path: "/:pathMatch(.*)*", component: NotFound }, // 404
];

const router = createRouter({
  history: createWebHistory(),
  routes,
});
```

### 路由传参

```vue
// 1. params（路径参数）
router.push({ name: "User", params: { id: 1 } });

// 2. query（查询字符串）
router.push({ path: "/search", query: { q: "vue" } });

// 3. props 传递（推荐）
// 路由配置: { path: "/users/:id", component: UserDetail, props: true }
// UserDetail 中 defineProps(["id"]) 直接接收
```

### 导航守卫

```javascript
// 全局前置守卫
router.beforeEach((to, from) => {
  const isAuthenticated = localStorage.getItem("token");
  if (to.meta.requiresAuth && !isAuthenticated) {
    return "/login";                    // 重定向
  }
});

// 独享守卫
const routes = [
  {
    path: "/admin",
    component: Admin,
    beforeEnter: (to, from) => { /* ... */ },
  },
];

// 组件内守卫
onBeforeRouteLeave((to, from) => {
  // 离开确认弹窗
});
```

### 路由模式

```javascript
createWebHistory()    // History 模式（推荐），需服务端配置 fallback
createWebHashHistory() // Hash 模式，兼容旧浏览器
createMemoryHistory()  // 内存路由，SSR 场景
```

## Pinia — 状态管理

Pinia 是 Vue 官方推荐的状态管理库，替代 Vuex：

```javascript
// stores/user.js
import { defineStore } from "pinia";

export const useUserStore = defineStore("user", {
  // Option API 风格
  state: () => ({
    name: "",
    token: null,
    roles: [],
  }),
  getters: {
    isAdmin: (state) => state.roles.includes("admin"),
    displayName: (state) => state.name || "匿名用户",
  },
  actions: {
    async login(username, password) {
      const res = await api.login(username, password);
      this.token = res.token;
      this.name = res.name;
      this.roles = res.roles;
    },
    logout() {
      this.$reset();           // 重置到初始状态
    },
  },
});
```

### Setup Store（推荐）

```javascript
export const useCounterStore = defineStore("counter", () => {
  const count = ref(0);
  const double = computed(() => count.value * 2);

  function increment() {
    count.value++;
  }

  return { count, double, increment };
});
```

### 在组件中使用

```vue
<script setup>
import { useUserStore } from "@/stores/user";
import { storeToRefs } from "pinia";

const userStore = useUserStore();
const { name, roles } = storeToRefs(userStore);  // 保持响应式解构
const { login } = userStore;                      // actions 直接解构
</script>
```

### Pinia vs Vuex

| 对比 | Pinia | Vuex |
|------|-------|------|
| **TypeScript** | 原生支持 | 需额外类型声明 |
| **DevTools** | 完整支持 | 完整支持 |
| **mutation** | **无**（直接修改 state） | 需要 mutation |
| **模块** | 扁平化（每个 store 独立） | 嵌套 modules |
| **代码体积** | ~1KB | ~9KB |
| **适用版本** | Vue 3 首选 | Vue 2 / Vue 3 兼容 |

## Slot — 插槽

### 默认插槽

```vue
<!-- Card.vue -->
<div class="card">
  <slot />
</div>

<!-- 使用 -->
<Card>
  <p>这是卡片内容</p>
</Card>
```

### 具名插槽

```vue
<!-- Layout.vue -->
<header><slot name="header" /></header>
<main><slot /></main>
<footer><slot name="footer" /></footer>

<!-- 使用 -->
<Layout>
  <template #header>Logo</template>
  <p>正文</p>
  <template #footer>版权信息</template>
</Layout>
```

### 作用域插槽

```vue
<!-- List.vue —— 把数据暴露给父组件 -->
<ul>
  <li v-for="item in items" :key="item.id">
    <slot :item="item" :index="index" />
  </li>
</ul>

<!-- 使用 -->
<List :items="users">
  <template #default="{ item, index }">
    {{ index }}: {{ item.name }}
  </template>
</List>
```

## Teleport — 传送门

```vue
<!-- 把模态框传送到 body 下，避免父组件的 overflow: hidden / z-index 影响 -->
<Teleport to="body">
  <div class="modal-overlay">
    <div class="modal">...</div>
  </div>
</Teleport>
```

## 组合式函数（Composables）

Vue 3 把组件逻辑提取为可复用的函数：

```javascript
// useMouse.js
import { ref, onMounted, onUnmounted } from "vue";

export function useMouse() {
  const x = ref(0);
  const y = ref(0);

  function update(e) {
    x.value = e.pageX;
    y.value = e.pageY;
  }

  onMounted(() => window.addEventListener("mousemove", update));
  onUnmounted(() => window.removeEventListener("mousemove", update));

  return { x, y };
}
```

```vue
<script setup>
import { useMouse } from "./useMouse";
const { x, y } = useMouse();   // 直接复用状态和逻辑
</script>
```

> Composables = React Hooks 的 Vue 等价物——带状态的逻辑复用单元。

## 面试高频题

| 问题 | 核心回答 |
|------|---------|
| **Composition API vs Options API** | Composition 按逻辑组织（功能内聚），Options 按选项类型分散（data/methods 分离） |
| **\<script setup\> 好处** | 省 return、类型推断更好、更少样板代码 |
| **Pinia 为什么淘汰 Vuex** | TS 原生、无 mutation、扁平 store、Tree-shaking 友好 |
| **导航守卫的应用场景** | 鉴权跳转（beforeEach）、页面离开确认（onBeforeRouteLeave）、动态路由权限 |
| **slot 有什么场景** | 布局组件（Layout）、列表渲染（作用域插槽暴露数据）、组件扩展 |
| **Composables 解决了什么** | 逻辑复用（替代 mixin 的命名冲突和来源不明问题） |

## 笔记
