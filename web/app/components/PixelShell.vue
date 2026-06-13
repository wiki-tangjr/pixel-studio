<template>
  <div class="pixel-shell" :class="[`pixel-shell--${variant}`, { 'is-focus': focusCollapsed, 'is-hovering': sidebarHovering }]">
    <PixelSidebar
      class="pixel-shell__sidebar-desktop"
      :brand-to="brandTo"
      :items="navItems"
      :logo="logo"
      :note="note"
      :subtitle="subtitle"
      :title="title"
      @mouseenter="sidebarHovering = true"
      @mouseleave="sidebarHovering = false"
    />

    <!-- 专注模式（桌面 /workspace）：左缘 hover 触发条，让收起的侧栏临时浮出 -->
    <div
      v-if="focusCollapsed"
      class="pixel-shell__edge"
      aria-hidden="true"
      @mouseenter="sidebarHovering = true"
    />

    <!-- 固定 / 收起侧栏切换（偏好持久化），随侧栏边缘移动 -->
    <button
      v-if="focusEligible"
      type="button"
      class="pixel-shell__pin"
      :aria-label="focusPinned ? '收起侧边栏，进入专注模式' : '固定侧边栏'"
      :title="focusPinned ? '收起侧边栏' : '固定侧边栏'"
      @click="toggleFocusPin"
      @mouseenter="sidebarHovering = true"
    >
      <PanelLeftClose v-if="focusPinned" :size="17" aria-hidden="true" />
      <PanelLeftOpen v-else :size="17" aria-hidden="true" />
    </button>

    <!-- 移动端顶栏（≤980px 显示）：品牌 + 汉堡，替代原先把整个侧栏堆在页顶的方案 -->
    <header class="pixel-shell__mbar">
      <NuxtLink :to="brandTo" class="pixel-shell__mbrand">
        <img :src="logo" alt="" />
        <strong>{{ title }}</strong>
      </NuxtLink>
      <button
        type="button"
        class="pixel-shell__mburger"
        :aria-label="drawerOpen ? '关闭导航菜单' : '打开导航菜单'"
        :aria-expanded="drawerOpen"
        @click="drawerOpen = !drawerOpen"
      >
        <X v-if="drawerOpen" :size="20" aria-hidden="true" />
        <Menu v-else :size="20" aria-hidden="true" />
      </button>
    </header>

    <!-- 移动端抽屉导航 -->
    <Transition name="pixel-drawer">
      <div v-if="drawerOpen" class="pixel-shell__drawer-layer">
        <div class="pixel-shell__scrim" aria-hidden="true" @click="drawerOpen = false" />
        <div
          ref="drawerEl"
          class="pixel-shell__drawer"
          role="dialog"
          aria-modal="true"
          aria-label="导航菜单"
          tabindex="-1"
        >
          <PixelSidebar
            drawer
            :brand-to="brandTo"
            :items="navItems"
            :logo="logo"
            :note="note"
            :subtitle="subtitle"
            :title="title"
          />
        </div>
      </div>
    </Transition>

    <main class="pixel-shell__main">
      <slot />
    </main>
  </div>
</template>

<script setup lang="ts">
import { Menu, PanelLeftClose, PanelLeftOpen, X } from 'lucide-vue-next'

withDefaults(defineProps<{
  title?: string
  subtitle?: string
  logo?: string
  brandTo?: string
  variant?: 'user' | 'admin' | 'agent'
  navItems: Array<{ label: string; to: string; icon?: string; group?: string }>
  note?: { eyebrow: string; title: string; text: string } | null
}>(), {
  title: '像素群岛',
  subtitle: 'AI 视觉工作台',
  logo: '/brand/pixel-islands-logo.svg',
  brandTo: '/',
  variant: 'user',
  note: null
})

const drawerOpen = ref(false)
const drawerEl = ref<HTMLElement | null>(null)
const route = useRoute()

// ── 桌面专注模式 ──────────────────────────────────────────
// /workspace 进入专注：侧栏默认收起、工作区更宽，鼠标移到左缘临时浮出；
// 可固定/取消固定，偏好用 useState 跨页面与刷新保留。
const focusPinned = useState('shell-focus-pinned', () => false)
const sidebarHovering = ref(false)
const focusEligible = computed(() => route.path === '/workspace')
const focusCollapsed = computed(() => focusEligible.value && !focusPinned.value)
function toggleFocusPin() {
  focusPinned.value = !focusPinned.value
  sidebarHovering.value = false
}

// 路由变化（含点击抽屉里的导航项）后自动关闭抽屉、复位浮出态
watch(() => route.fullPath, () => {
  drawerOpen.value = false
  sidebarHovering.value = false
})

function onKeydown(event: KeyboardEvent) {
  if (event.key === 'Escape') drawerOpen.value = false
}

watch(drawerOpen, (open) => {
  if (!import.meta.client) return
  if (open) {
    document.body.style.overflow = 'hidden'
    window.addEventListener('keydown', onKeydown)
    nextTick(() => drawerEl.value?.focus())
  } else {
    document.body.style.overflow = ''
    window.removeEventListener('keydown', onKeydown)
  }
})

// 抽屉开着时窗口被拉宽回桌面：自动关闭，避免滚动锁残留
let mq: MediaQueryList | null = null
function onMqChange(event: MediaQueryListEvent) {
  if (!event.matches) drawerOpen.value = false
}

onMounted(() => {
  mq = window.matchMedia('(max-width: 980px)')
  mq.addEventListener('change', onMqChange)
})

onBeforeUnmount(() => {
  if (!import.meta.client) return
  document.body.style.overflow = ''
  window.removeEventListener('keydown', onKeydown)
  mq?.removeEventListener('change', onMqChange)
})
</script>

<style scoped>
.pixel-shell {
  width: 100%;
  max-width: 100vw;
  min-height: 100vh;
  margin: 0;
  display: grid;
  grid-template-columns: 264px minmax(0, 1fr);
  gap: 0;
  padding: 0;
  background: var(--ds-bg);
  overflow-x: clip;
}

:global(body:has(.pixel-shell)) {
  background: var(--ds-bg);
}

.pixel-shell__main {
  min-width: 0;
  max-width: none;
  width: 100%;
  min-height: 100vh;
  display: grid;
  align-content: start;
  gap: 22px;
  padding: 28px 32px 40px;
  border-left: 1px solid var(--ds-border);
  background:
    linear-gradient(180deg, var(--ds-bg), var(--ds-bg-soft));
}

.pixel-shell--admin {
  background: var(--ds-bg);
}

.pixel-shell--agent {
  background: var(--ds-bg);
}

/* ---- 桌面专注模式（仅 ≥981px）：侧栏收起→工作区更宽，hover 左缘临时浮出 ---- */
.pixel-shell__edge {
  display: none;
}

.pixel-shell__pin {
  display: none;
}

@media (min-width: 981px) {
  /* 专注模式 grid 列宽在 legacy 层 08-auth-composition.css 处理（scoped !important 会被 legacy layer 压过） */
  .pixel-shell.is-focus .pixel-shell__main {
    border-left: 0;
  }

  /* 收起态：侧栏移出布局流、滑到屏外，hover 时整块浮出覆盖在内容左侧 */
  .pixel-shell.is-focus .pixel-shell__sidebar-desktop {
    position: fixed;
    left: 0;
    top: 0;
    bottom: 0;
    width: 264px;
    z-index: 70;
    transform: translateX(-100%);
    transition: transform 200ms var(--ds-ease), box-shadow 200ms var(--ds-ease);
  }

  .pixel-shell.is-focus.is-hovering .pixel-shell__sidebar-desktop {
    transform: translateX(0);
    box-shadow: var(--ds-shadow-xl);
  }

  /* 左缘 hover 热区：把鼠标靠近左边即可唤出侧栏 */
  .pixel-shell__edge {
    display: block;
    position: fixed;
    left: 0;
    top: 0;
    bottom: 0;
    width: 14px;
    z-index: 66;
  }

  /* 固定/收起切换按钮：跟随侧栏边缘移动（收起时贴最左作唤出提示，展开/浮出时移到侧栏右上） */
  .pixel-shell__pin {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    position: fixed;
    top: 16px;
    left: 218px;
    z-index: 80;
    width: 34px;
    height: 34px;
    border: 1px solid var(--ds-border);
    border-radius: var(--ds-radius-control);
    background: var(--ds-surface);
    color: var(--ds-muted);
    cursor: pointer;
    transition: left 200ms var(--ds-ease), color var(--ds-motion) var(--ds-ease), background var(--ds-motion) var(--ds-ease);
  }

  .pixel-shell__pin:hover {
    color: var(--ds-text);
    background: var(--ds-surface-2);
  }

  .pixel-shell.is-focus .pixel-shell__pin {
    left: 14px;
  }

  .pixel-shell.is-focus.is-hovering .pixel-shell__pin {
    left: 218px;
  }
}

/* ---- 移动端顶栏与抽屉 ---- */

.pixel-shell__mbar {
  display: none;
}

.pixel-shell__mbrand {
  display: inline-flex;
  align-items: center;
  gap: 10px;
  min-width: 0;
  color: var(--ds-heading);
  text-decoration: none;
}

.pixel-shell__mbrand img {
  width: 26px;
  height: 26px;
  flex: 0 0 auto;
}

.pixel-shell__mbrand strong {
  font-size: 15px;
  font-weight: 800;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.pixel-shell__mburger {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 40px;
  height: 40px;
  flex: 0 0 auto;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-control);
  background: var(--ds-surface);
  color: var(--ds-text);
  cursor: pointer;
}

.pixel-shell__drawer-layer {
  position: fixed;
  inset: 0;
  z-index: 110;
  display: none;
}

.pixel-shell__scrim {
  position: absolute;
  inset: 0;
  background: var(--ds-overlay);
}

.pixel-shell__drawer {
  position: absolute;
  inset: 0 auto 0 0;
  width: min(320px, 88vw);
  background: var(--ds-sidebar-bg);
  border-right: 1px solid var(--ds-sidebar-border);
  box-shadow: var(--ds-shadow-xl);
  overflow-y: auto;
  -webkit-overflow-scrolling: touch;
  outline: none;
}

/* 抽屉过渡：遮罩淡入 + 面板滑入（transform/opacity-only；全局 reduced-motion 毯子会自动降级） */
.pixel-drawer-enter-active,
.pixel-drawer-leave-active {
  transition: opacity 200ms var(--ds-ease);
}

.pixel-drawer-enter-active .pixel-shell__drawer,
.pixel-drawer-leave-active .pixel-shell__drawer {
  transition: transform 220ms var(--ds-ease);
}

.pixel-drawer-enter-from,
.pixel-drawer-leave-to {
  opacity: 0;
}

.pixel-drawer-enter-from .pixel-shell__drawer,
.pixel-drawer-leave-to .pixel-shell__drawer {
  transform: translateX(-100%);
}

@media (max-width: 980px) {
  .pixel-shell {
    width: 100%;
    min-height: 100vh;
    grid-template-columns: 1fr;
    padding: 0;
  }

  /* 桌面侧栏让位给顶栏 + 抽屉 */
  .pixel-shell__sidebar-desktop {
    display: none;
  }

  .pixel-shell__mbar {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
    position: sticky;
    top: 0;
    z-index: 60;
    min-height: 56px;
    padding: 8px 16px;
    background: var(--ds-floating);
    backdrop-filter: blur(10px);
    border-bottom: 1px solid var(--ds-border);
  }

  .pixel-shell__drawer-layer {
    display: block;
  }

  .pixel-shell__main {
    max-width: none;
    gap: 14px;
    padding: 16px;
    border-left: 0;
    min-height: 0;
  }
}
</style>
