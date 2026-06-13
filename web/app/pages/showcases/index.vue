<template>
  <div class="showcase-shell">
    <AppTopbar
      eyebrow="案例广场"
      title="精选案例"
      subtitle="影楼、电商、设计与装修等真实场景下的代表作品，找灵感、可复用。"
    >
      <NuxtLink class="nav-btn" to="/">首页</NuxtLink>
      <NuxtLink class="nav-btn" to="/workspace">工作台</NuxtLink>
    </AppTopbar>

    <!-- 苹果风分类切换：一个槽里滑动的指示块，横向可滚动容纳任意多分类 -->
    <div class="seg-wrap">
      <div ref="segEl" class="seg" role="tablist" aria-label="案例分类">
        <span class="seg-thumb" :style="[thumbStyle, { background: thumbBg }]" aria-hidden="true" />
        <button
          v-for="(scene, i) in sceneFilters"
          :key="scene.code"
          :ref="(el) => setItemRef(el, i)"
          type="button"
          role="tab"
          class="seg-item"
          :class="{ active: activeScene === scene.code }"
          :aria-selected="activeScene === scene.code"
          @click="selectScene(scene.code)"
        >
          {{ scene.label }}
        </button>
      </div>
    </div>

    <!-- 首屏骨架：错落高度模拟瀑布流 -->
    <div v-if="!ready" class="masonry">
      <AppSkeleton
        v-for="(h, n) in skeletonHeights"
        :key="n"
        :height="`${h}px`"
        radius="var(--ds-radius-card)"
      />
    </div>

    <!-- 瀑布流 -->
    <div v-else-if="filteredShowcases.length" class="masonry">
      <NuxtLink
        v-for="item in filteredShowcases"
        :key="item.id"
        class="ms-card"
        :to="`/showcases/${item.id}`"
      >
        <img :alt="item.title" :src="item.image_url" loading="lazy" decoding="async" />
        <!-- 默认常驻：底部轻渐变 + 标题 -->
        <div class="ms-caption"><span>{{ item.title }}</span></div>
        <!-- hover 展开：完整信息 -->
        <div class="ms-overlay">
          <div class="ms-info">
            <div class="ms-meta">
              <span>{{ sceneLabel(item.scene_code) }}</span>
              <span v-if="item.resolution">{{ item.resolution }}</span>
            </div>
            <h2>{{ item.title }}</h2>
            <p v-if="item.description">{{ item.description }}</p>
            <span class="ms-cta">查看详情 →</span>
          </div>
        </div>
      </NuxtLink>
    </div>

    <section v-else class="empty-state">
      <p>该分类暂无案例，换一个分类或重新加载试试。</p>
      <button type="button" class="empty-reload" @click="refresh">重新加载</button>
    </section>
  </div>
</template>

<script setup lang="ts">
useHead({ title: '精选案例' })

import { usePublicApi } from '../../composables/usePublicApi'
import { studioScenes } from '../../utils/studioCatalog'

const { publicApiURL } = usePublicApi()

const sceneFilters = [
  { code: 'all', label: '全部' },
  ...studioScenes.map((scene) => ({ code: scene.code, label: scene.short }))
]

const activeScene = ref('all')
const skeletonHeights = [300, 360, 280, 340, 320, 300, 380, 290]

// ── 苹果风 segmented control：滑动指示块 ──
// 滑块背景随主题：亮色用白，暗色用比槽亮一档的灰（保留 iOS 凸起感）
const { theme } = useThemeMode()
const thumbBg = computed(() =>
  theme.value === 'dark'
    ? 'color-mix(in srgb, var(--ds-surface-2) 74%, #fff)'
    : 'var(--ds-surface)'
)
const segEl = ref<HTMLElement | null>(null)
const itemRefs: HTMLElement[] = []
function setItemRef(el: any, i: number) { if (el) itemRefs[i] = el }
const thumbStyle = ref<Record<string, string>>({ width: '0px', transform: 'translateX(0)', opacity: '0' })

function updateThumb() {
  const idx = sceneFilters.findIndex((s) => s.code === activeScene.value)
  const el = itemRefs[idx]
  if (!el) return
  thumbStyle.value = {
    width: `${el.offsetWidth}px`,
    transform: `translateX(${el.offsetLeft}px)`,
    opacity: '1'
  }
}
function selectScene(code: string) {
  activeScene.value = code
  nextTick(() => {
    updateThumb()
    const idx = sceneFilters.findIndex((s) => s.code === code)
    itemRefs[idx]?.scrollIntoView({ inline: 'center', block: 'nearest', behavior: 'smooth' })
  })
}

const { data, status, refresh } = await useFetch<any[]>(publicApiURL('/api/showcases'), {
  key: 'showcase-list-page',
  default: () => [],
  transform: (response) => response.data
})

const ready = ref(status.value === 'success' || status.value === 'error')
watch(status, (value) => {
  if (value === 'success' || value === 'error') ready.value = true
})

const showcases = computed(() => data.value || [])
const filteredShowcases = computed(() => {
  if (activeScene.value === 'all') return showcases.value
  return showcases.value.filter((item) => item.scene_code === activeScene.value)
})

function sceneLabel(value: string) {
  return sceneFilters.find((item) => item.code === value)?.label || '通用创作'
}

onMounted(() => {
  nextTick(updateThumb)
  if (import.meta.client) window.addEventListener('resize', updateThumb)
  void refresh()
})
onBeforeUnmount(() => {
  if (import.meta.client) window.removeEventListener('resize', updateThumb)
})
</script>

<style scoped>
.showcase-shell {
  min-height: 100vh;
  padding: 28px;
  background: var(--ds-bg);
  display: grid;
  gap: 22px;
}

/* ── 苹果风分类滑块 ── */
.seg-wrap {
  position: sticky;
  top: 14px;
  z-index: 5;
  width: 100%;
}

.seg {
  position: relative;
  display: inline-flex;
  align-items: center;
  gap: 2px;
  max-width: 100%;
  padding: 4px;
  overflow-x: auto;
  scrollbar-width: none;
  border: 1px solid var(--ds-border);
  border-radius: 999px;
  background: var(--ds-surface-2);
  box-shadow: var(--ds-shadow);
  -webkit-overflow-scrolling: touch;
}
.seg::-webkit-scrollbar { display: none; }

.seg-thumb {
  position: absolute;
  top: 4px;
  bottom: 4px;
  left: 0;
  z-index: 0;
  border-radius: 999px;
  box-shadow: var(--ds-shadow);
  /* 轻微回弹的滑动，像 iOS segmented control */
  transition:
    transform 380ms cubic-bezier(0.34, 1.28, 0.52, 1),
    width 380ms cubic-bezier(0.34, 1.28, 0.52, 1);
}

.seg-item {
  position: relative;
  z-index: 1;
  flex: 0 0 auto;
  min-height: 36px;
  padding: 0 18px;
  border: 0;
  border-radius: 999px;
  background: transparent;
  color: var(--ds-muted);
  font-size: 13px;
  font-weight: 760;
  white-space: nowrap;
  cursor: pointer;
  transition: color var(--ds-motion) var(--ds-ease);
}
.seg-item:hover { color: var(--ds-heading); }
.seg-item.active { color: var(--ds-heading); }

/* ── 瀑布流 ── */
.masonry {
  column-count: 4;
  column-gap: 16px;
}
@media (max-width: 1180px) { .masonry { column-count: 3; } }
@media (max-width: 760px) { .masonry { column-count: 2; } }
@media (max-width: 460px) { .masonry { column-count: 1; } }

.ms-card,
.masonry > :deep(*) {
  break-inside: avoid;
  margin-bottom: 16px;
}

.ms-card {
  position: relative;
  display: block;
  overflow: hidden;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-card);
  background: var(--ds-surface-2);
  box-shadow: var(--ds-shadow);
  text-decoration: none;
  cursor: pointer;
  transition:
    transform var(--ds-motion) var(--ds-ease),
    box-shadow var(--ds-motion) var(--ds-ease),
    border-color var(--ds-motion) var(--ds-ease);
}
.ms-card:hover {
  transform: translateY(-2px);
  border-color: var(--ds-border-strong);
  box-shadow: var(--ds-shadow-lg);
}

.ms-card img {
  width: 100%;
  display: block;
  transition: transform 560ms var(--ds-ease);
}
.ms-card:hover img { transform: scale(1.04); }

/* 默认常驻标题 */
.ms-caption {
  position: absolute;
  left: 0;
  right: 0;
  bottom: 0;
  padding: 32px 14px 12px;
  background: linear-gradient(transparent, rgba(0, 0, 0, 0.62));
  color: #fff;
  font-size: 13px;
  font-weight: 720;
  transition: opacity var(--ds-motion) var(--ds-ease);
}
.ms-caption span {
  display: block;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

/* hover 展开完整信息 */
.ms-overlay {
  position: absolute;
  inset: 0;
  display: flex;
  align-items: flex-end;
  background: linear-gradient(transparent 28%, rgba(0, 0, 0, 0.74));
  opacity: 0;
  transition: opacity var(--ds-motion) var(--ds-ease);
}
.ms-card:hover .ms-overlay { opacity: 1; }
.ms-card:hover .ms-caption { opacity: 0; }

.ms-info { padding: 16px; color: #fff; }
.ms-meta {
  display: flex;
  gap: 10px;
  font-size: 11px;
  letter-spacing: 0.1em;
  text-transform: uppercase;
  font-weight: 800;
  color: rgba(255, 255, 255, 0.76);
}
.ms-info h2 {
  margin: 8px 0 0;
  font-size: 17px;
  font-weight: 800;
  line-height: 1.2;
  color: #fff;
}
.ms-info p {
  margin: 6px 0 0;
  font-size: 12.5px;
  line-height: 1.6;
  color: rgba(255, 255, 255, 0.82);
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}
.ms-cta {
  display: inline-block;
  margin-top: 12px;
  font-size: 12px;
  font-weight: 800;
  color: #fff;
}

/* 触屏：信息常显（无 hover），简化描述 */
@media (hover: none) {
  .ms-overlay {
    opacity: 1;
    background: linear-gradient(transparent 52%, rgba(0, 0, 0, 0.72));
  }
  .ms-caption { opacity: 0; }
  .ms-info p { display: none; }
}

.empty-state {
  display: grid;
  justify-items: center;
  gap: 12px;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-card);
  background: var(--ds-surface);
  padding: 48px 28px;
  color: var(--ds-muted);
}
.empty-reload {
  min-height: 40px;
  padding: 0 18px;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-control);
  background: transparent;
  color: var(--ds-text);
  font-weight: 700;
  cursor: pointer;
  transition: background var(--ds-motion) var(--ds-ease);
}
.empty-reload:hover { background: var(--ds-surface-2); }

@media (max-width: 900px) {
  .showcase-shell { padding: 16px; }
}
</style>
