<template>
  <div class="pixel-shell" :class="[`pixel-shell--${variant}`]">
    <PixelSidebar
      class="pixel-shell__sidebar-desktop"
      :brand-to="brandTo"
      :items="navItems"
      :logo="logo"
      :note="note"
      :subtitle="subtitle"
      :title="title"
    />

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
import { Menu, X } from 'lucide-vue-next'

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

// 路由变化（含点击抽屉里的导航项）后自动关闭
watch(() => route.fullPath, () => { drawerOpen.value = false })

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
