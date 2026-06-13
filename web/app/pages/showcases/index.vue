<template>
  <div class="showcase-shell">
    <AppTopbar
      eyebrow="案例广场"
      title="精选案例"
      subtitle="展示影楼、电商、设计与装修场景下的代表性案例，帮助用户快速理解平台效果。"
    >
      <NuxtLink class="nav-btn" to="/">首页</NuxtLink>
      <NuxtLink class="nav-btn" to="/workspace">工作台</NuxtLink>
    </AppTopbar>

    <section class="filter-strip">
      <button
        v-for="scene in sceneFilters"
        :key="scene.code"
        type="button"
        class="filter-btn"
        :class="{ active: activeScene === scene.code }"
        :aria-pressed="activeScene === scene.code"
        @click="activeScene = scene.code"
      >
        {{ scene.label }}
      </button>
    </section>

    <!-- 首屏加载骨架：案例卡片网格 -->
    <AppSkeleton v-if="!ready" variant="grid" :count="6" :columns="3" height="562px" radius="var(--ds-radius-card)" gap="18px" />

    <section v-else-if="filteredShowcases.length" class="gallery-rail">
      <article v-for="item in filteredShowcases" :key="item.id" class="showcase-card">
        <img :alt="item.title" :src="item.image_url" loading="lazy" decoding="async" />
        <div class="image-shade"></div>
        <div class="showcase-body">
          <div class="meta-row">
            <span>{{ sceneLabel(item.scene_code) }}</span>
            <span>{{ item.resolution }}</span>
          </div>
          <h2>{{ item.title }}</h2>
          <p>{{ item.description }}</p>
          <div class="tag-row">
            <span v-for="tag in item.tags" :key="tag">{{ tag }}</span>
          </div>
          <NuxtLink class="detail-link" :to="`/showcases/${item.id}`">查看详情</NuxtLink>
        </div>
      </article>
    </section>

    <section v-else class="empty-state">
      <p>暂无案例内容，可重新加载试试。</p>
      <button type="button" class="detail-link" @click="refresh">重新加载</button>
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

const { data, status, refresh } = await useFetch<any[]>(publicApiURL('/api/showcases'), {
  key: 'showcase-list-page',
  default: () => [],
  transform: (response) => response.data
})

// 首屏是否就绪：一旦请求结束（成功/失败均算）即置 true 并保持，避免骨架卡死，
// 也避免 onMounted 再次 refresh 时骨架重新闪现（刷新时保留已加载内容）。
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
  void refresh()
})
</script>

<style scoped>
.showcase-shell {
  min-height: 100vh;
  padding: 28px;
  background: var(--ds-bg);
  display: grid;
  gap: 24px;
}

.filter-strip {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
  position: sticky;
  top: 18px;
  z-index: 5;
  width: fit-content;
  max-width: 100%;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-card);
  padding: 8px;
  background: var(--ds-floating);
  box-shadow: var(--ds-shadow-lg);
  backdrop-filter: blur(18px);
}

.filter-btn {
  min-height: 38px;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-control);
  background: transparent;
  color: var(--ds-muted);
  padding: 0 14px;
  font-weight: 800;
  cursor: pointer;
  transition: background var(--ds-motion) var(--ds-ease), color var(--ds-motion) var(--ds-ease), box-shadow var(--ds-motion) var(--ds-ease);
}

.filter-btn:hover {
  background: var(--ds-surface-2);
  color: var(--ds-heading);
}

.filter-btn.active {
  border-color: color-mix(in srgb, var(--ds-accent) 40%, var(--ds-border));
  background: var(--ds-accent-soft);
  color: var(--ds-accent-strong);
}

.gallery-rail {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(280px, 1fr));
  gap: 18px;
  align-items: stretch;
}

.showcase-card {
  position: relative;
  min-height: 562px;
  min-width: 0;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-card);
  overflow: hidden;
  background: var(--ds-surface-alpha);
  box-shadow: var(--ds-shadow-lg);
  transition: transform var(--ds-motion) var(--ds-ease), box-shadow var(--ds-motion) var(--ds-ease), border-color var(--ds-motion) var(--ds-ease);
}

.showcase-card:hover {
  transform: translateY(-2px);
  border-color: var(--ds-border-strong);
  box-shadow: var(--ds-shadow-lg);
}

.showcase-card img {
  width: 100%;
  height: 100%;
  object-fit: cover;
  display: block;
  transform: scale(1);
  transition: transform var(--ds-motion) var(--ds-ease);
}

.showcase-card:hover img {
  transform: scale(1.025);
}

.image-shade {
  position: absolute;
  inset: 0;
  background: linear-gradient(180deg, transparent 34%, rgba(0, 0, 0, 0.74));
}

.showcase-body {
  position: absolute;
  left: 22px;
  right: 22px;
  bottom: 22px;
  max-width: calc(100% - 44px);
  color: #fff;
  overflow: hidden;
}

.meta-row {
  display: flex;
  justify-content: space-between;
  gap: 16px;
  color: rgba(255, 255, 255, 0.74);
  font-size: 12px;
  text-transform: uppercase;
  letter-spacing: 0.12em;
  font-weight: 900;
}

h2 {
  margin: 12px 0 0;
  color: #fff;
  font-size: clamp(21px, 1.7vw, 28px);
  line-height: 1.12;
  letter-spacing: 0;
  text-shadow: 0 1px 14px rgba(0, 0, 0, 0.32);
}

p {
  margin: 12px 0 0;
  color: rgba(255, 255, 255, 0.78);
  line-height: 1.75;
  opacity: 1;
  display: -webkit-box;
  overflow: hidden;
  -webkit-line-clamp: 3;
  -webkit-box-orient: vertical;
}

.tag-row {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin-top: 14px;
}

.tag-row span,
.detail-link {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-height: 38px;
  border-radius: var(--ds-radius-control);
  padding: 0 12px;
  background: rgba(255, 255, 255, 0.14) !important;
  color: var(--ds-heading);
  font-weight: 700;
  text-decoration: none;
  color: #fff !important;
  backdrop-filter: blur(16px);
}

.detail-link {
  max-width: 100%;
  margin-top: 16px;
  background: var(--ds-surface) !important;
  color: var(--ds-heading) !important;
  opacity: 1;
  transition: background var(--ds-motion) var(--ds-ease);
}

.detail-link:hover {
  background: var(--ds-surface-2) !important;
}

.empty-state {
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-card);
  background: var(--ds-surface-alpha);
  padding: 28px;
}

@media (max-width: 900px) {
  .filter-strip {
    position: relative;
    top: auto;
    border-radius: var(--ds-radius-card);
  }

  .gallery-rail {
    min-height: 0;
    overflow: visible;
  }

  .showcase-card,
  .showcase-card:hover {
    min-height: 520px;
    transform: none;
  }
}

@media (min-width: 901px) and (max-width: 1180px) {
  .gallery-rail {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}
</style>
