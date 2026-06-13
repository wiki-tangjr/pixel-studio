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

    <!-- 工具条：分类滑块（左）+ 视图切换（右）-->
    <div class="toolbar">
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

      <div class="view-toggle" role="group" aria-label="视图切换">
        <button
          type="button"
          class="vt-btn"
          :class="{ active: viewMode === 'masonry' }"
          :style="viewMode === 'masonry' ? { background: thumbBg } : null"
          :aria-pressed="viewMode === 'masonry'"
          title="瀑布流（完整展示原图比例）"
          aria-label="瀑布流视图"
          @click="viewMode = 'masonry'"
        >
          <Columns3 :size="17" aria-hidden="true" />
        </button>
        <button
          type="button"
          class="vt-btn"
          :class="{ active: viewMode === 'grid' }"
          :style="viewMode === 'grid' ? { background: thumbBg } : null"
          :aria-pressed="viewMode === 'grid'"
          title="规整网格（统一预览尺寸）"
          aria-label="规整网格视图"
          @click="viewMode = 'grid'"
        >
          <LayoutGrid :size="17" aria-hidden="true" />
        </button>
      </div>
    </div>

    <!-- 首屏骨架 -->
    <div v-if="!ready" class="gallery masonry">
      <AppSkeleton
        v-for="(h, n) in skeletonHeights"
        :key="n"
        :height="`${h}px`"
        radius="var(--ds-radius-card)"
      />
    </div>

    <!-- 案例：瀑布流 / 规整网格 -->
    <div v-else-if="filteredShowcases.length" class="gallery" :class="viewMode">
      <NuxtLink
        v-for="item in filteredShowcases"
        :key="item.id"
        class="ms-card"
        :to="`/showcases/${item.id}`"
      >
        <div class="ms-imgwrap">
          <img :alt="item.title" :src="item.image_url" loading="lazy" decoding="async" />
          <div class="ms-shade" />
          <div class="ms-caption">
            <span class="ms-cat">{{ sceneLabel(item.scene_code) }}</span>
            <span class="ms-title">{{ item.title }}</span>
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

import { Columns3, LayoutGrid } from 'lucide-vue-next'
import { usePublicApi } from '../../composables/usePublicApi'
import { studioScenes } from '../../utils/studioCatalog'

const { publicApiURL } = usePublicApi()

const sceneFilters = [
  { code: 'all', label: '全部' },
  ...studioScenes.map((scene) => ({ code: scene.code, label: scene.short }))
]

const activeScene = ref('all')
const viewMode = ref<'masonry' | 'grid'>('masonry')
const skeletonHeights = [300, 360, 280, 340, 320, 300, 380, 290]

// ── 分类滑块（保留滑动动画，圆角与站点按钮一致）──
// 滑块背景随主题：亮色用白，暗色用比槽亮一档的灰（保留凸起感）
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

/* ── 工具条 ── */
.toolbar {
  position: sticky;
  top: 14px;
  z-index: 5;
  display: flex;
  align-items: center;
  gap: 12px;
}

/* 分类滑块：圆角与站点按钮一致（方角），滑动动画保留 */
.seg {
  position: relative;
  display: inline-flex;
  align-items: center;
  gap: 2px;
  flex: 1 1 auto;
  min-width: 0;
  padding: 4px;
  overflow-x: auto;
  scrollbar-width: none;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-control);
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
  border-radius: calc(var(--ds-radius-control) - 3px);
  box-shadow: var(--ds-shadow);
  /* 轻微回弹的滑动 */
  transition:
    transform 380ms cubic-bezier(0.34, 1.25, 0.5, 1),
    width 380ms cubic-bezier(0.34, 1.25, 0.5, 1);
}

.seg-item {
  position: relative;
  z-index: 1;
  flex: 0 0 auto;
  min-height: 36px;
  padding: 0 18px;
  border: 0;
  border-radius: calc(var(--ds-radius-control) - 3px);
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

/* 视图切换：与分类条同款槽风格 */
.view-toggle {
  flex: 0 0 auto;
  display: inline-flex;
  gap: 2px;
  padding: 4px;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-control);
  background: var(--ds-surface-2);
  box-shadow: var(--ds-shadow);
}
.vt-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 36px;
  height: 36px;
  border: 0;
  border-radius: calc(var(--ds-radius-control) - 3px);
  background: transparent;
  color: var(--ds-muted);
  cursor: pointer;
  transition: color var(--ds-motion) var(--ds-ease), box-shadow var(--ds-motion) var(--ds-ease);
}
.vt-btn:hover { color: var(--ds-heading); }
.vt-btn.active { color: var(--ds-heading); box-shadow: var(--ds-shadow); }

/* ── 瀑布流：完整展示原图比例 ── */
.gallery.masonry {
  column-count: 4;
  column-gap: 16px;
}
@media (max-width: 1180px) { .gallery.masonry { column-count: 3; } }
@media (max-width: 760px) { .gallery.masonry { column-count: 2; } }
@media (max-width: 460px) { .gallery.masonry { column-count: 1; } }

.gallery.masonry .ms-card {
  break-inside: avoid;
  margin-bottom: 16px;
}
.gallery.masonry .ms-imgwrap img {
  width: 100%;
  height: auto;
  display: block;
}

/* ── 规整网格：统一预览尺寸（cover 裁剪预览，不改原图）── */
.gallery.grid {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 16px;
}
@media (max-width: 1180px) { .gallery.grid { grid-template-columns: repeat(3, minmax(0, 1fr)); } }
@media (max-width: 760px) { .gallery.grid { grid-template-columns: repeat(2, minmax(0, 1fr)); } }
@media (max-width: 460px) { .gallery.grid { grid-template-columns: 1fr; } }

.gallery.grid .ms-imgwrap {
  aspect-ratio: 3 / 4;
}
.gallery.grid .ms-imgwrap img {
  width: 100%;
  height: 100%;
  object-fit: cover;
  display: block;
}

/* ── 卡片 ── */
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

.ms-imgwrap {
  position: relative;
  overflow: hidden;
}
.ms-card img { transition: transform 560ms var(--ds-ease); }
.ms-card:hover img { transform: scale(1.04); }

/* 底部信息：精简到 场景小标 + 标题，不遮挡图片 */
.ms-shade {
  position: absolute;
  inset: 0;
  background: linear-gradient(transparent 58%, rgba(0, 0, 0, 0.58));
  opacity: 0.9;
  transition: opacity var(--ds-motion) var(--ds-ease);
}
.ms-card:hover .ms-shade { opacity: 1; }

.ms-caption {
  position: absolute;
  left: 0;
  right: 0;
  bottom: 0;
  display: grid;
  gap: 3px;
  padding: 14px 14px 12px;
  color: #fff;
}
.ms-cat {
  font-size: 11px;
  letter-spacing: 0.08em;
  font-weight: 800;
  text-transform: uppercase;
  color: rgba(255, 255, 255, 0.72);
  /* hover 才浮现，默认只露标题，进一步减少遮挡 */
  max-height: 0;
  opacity: 0;
  overflow: hidden;
  transition: max-height var(--ds-motion) var(--ds-ease), opacity var(--ds-motion) var(--ds-ease);
}
.ms-card:hover .ms-cat {
  max-height: 18px;
  opacity: 1;
}
.ms-title {
  font-size: 13.5px;
  font-weight: 720;
  line-height: 1.3;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  text-shadow: 0 1px 10px rgba(0, 0, 0, 0.35);
}

/* 触屏：场景小标常显（无 hover） */
@media (hover: none) {
  .ms-cat { max-height: 18px; opacity: 1; }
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
