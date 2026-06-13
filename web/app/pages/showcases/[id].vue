<template>
  <div class="detail-shell">
    <AppTopbar
      eyebrow="案例详情"
      :title="showcase?.title || '案例详情'"
      :subtitle="showcase?.description || '查看案例图、提示词摘要、模型与分辨率信息。'"
    >
      <NuxtLink class="nav-btn" to="/showcases">
        <ArrowLeft :size="15" aria-hidden="true" />
        返回案例广场
      </NuxtLink>
      <NuxtLink class="nav-btn" to="/workspace">
        <WandSparkles :size="15" aria-hidden="true" />
        进入工作台
      </NuxtLink>
    </AppTopbar>

    <!-- 远程详情首屏加载骨架（标题/图/信息块） -->
    <section v-if="detailLoading" class="detail-grid">
      <article class="visual-card">
        <AppSkeleton height="620px" radius="0" />
      </article>
      <article class="info-card detail-skel">
        <AppSkeleton width="120px" height="32px" radius="var(--ds-radius-control)" />
        <AppSkeleton variant="lines" :lines="4" height="18px" gap="18px" />
        <AppSkeleton height="120px" radius="var(--ds-radius-lg)" />
        <AppSkeleton variant="lines" :lines="2" height="14px" gap="12px" lastWidth="40%" />
      </article>
    </section>

    <section v-else-if="showcase" class="detail-grid">
      <article class="visual-card">
        <img :alt="showcase.title" :src="showcase.image_url" />
      </article>

      <article class="info-card">
        <div class="scene-badge">{{ sceneLabel(showcase.scene_code) }}</div>
        <div class="info-row">
          <span>作者</span>
          <strong>{{ showcase.author_name }}</strong>
        </div>
        <div class="info-row">
          <span>模型</span>
          <strong>{{ showcase.model_name }}</strong>
        </div>
        <div class="info-row">
          <span>分辨率</span>
          <strong>{{ showcase.resolution }}</strong>
        </div>
        <div class="info-row">
          <span>场景</span>
          <strong>{{ sceneLabel(showcase.scene_code) }}</strong>
        </div>

        <section class="prompt-card">
          <p class="prompt-label">提示词摘要</p>
          <p class="prompt-text">{{ showcase.prompt_excerpt }}</p>
        </section>

        <div class="tag-row">
          <span v-for="tag in showcase.tags" :key="tag">{{ tag }}</span>
        </div>

        <div class="action-row">
          <NuxtLink class="primary-action" :to="`/workspace?scene=${showcase.scene_code}`">
            <WandSparkles :size="16" aria-hidden="true" />
            使用这个方向开始创作
          </NuxtLink>
          <button type="button" class="secondary-action" @click="favoriteShowcase">
            <Heart :size="16" aria-hidden="true" />
            收藏案例
          </button>
          <button type="button" class="secondary-action" @click="reuseShowcase">
            <Copy :size="16" aria-hidden="true" />
            复制方向
          </button>
        </div>
        <p class="status-copy">{{ statusText }}</p>
      </article>
    </section>

    <section v-else class="empty-state">
      <SearchX :size="26" aria-hidden="true" />
      <h2>没有找到这个案例</h2>
      <p>{{ isRemoteId ? '案例可能已下架，可重新加载或返回案例广场继续浏览。' : '这个案例地址不是有效编号，先回到案例广场继续浏览。' }}</p>
      <button v-if="isRemoteId" type="button" class="secondary-action" @click="refresh">
        <RefreshCcw :size="16" aria-hidden="true" />
        重新加载
      </button>
      <NuxtLink v-else class="secondary-action" to="/showcases">
        <ArrowLeft :size="16" aria-hidden="true" />
        返回案例广场
      </NuxtLink>
    </section>
  </div>
</template>

<script setup lang="ts">
import { usePublicApi } from '../../composables/usePublicApi'
import { studioSceneLabel } from '../../utils/studioCatalog'
import { generatedShowcaseGallerySamples } from '../../utils/generatedShowcaseGallery'
import { studioScenes } from '../../utils/studioCatalog'
import { ArrowLeft, Copy, Heart, RefreshCcw, SearchX, WandSparkles } from 'lucide-vue-next'

const route = useRoute()
const { publicApiURL } = usePublicApi()
const { apiFetch } = useApiClient()
const statusText = ref('登录后可收藏案例或把提示词方向复用到工作台。')
const routeId = computed(() => String(route.params.id || ''))
const isRemoteId = computed(() => /^\d+$/.test(routeId.value))
const localShowcase = computed(() => {
  const match = /^([a-z_]+)-(portrait|square|landscape)-(\d+)$/.exec(routeId.value)
  if (!match) return null
  const [, sceneCode, orientation, rawIndex] = match
  const scene = studioScenes.find((entry) => entry.code === sceneCode)
  const item = generatedShowcaseGallerySamples[sceneCode]?.filter((entry) => entry.orientation === orientation)[Number(rawIndex) - 1]
  if (!scene || !item) return null

  return {
    id: routeId.value,
    title: item.title,
    scene_code: scene.code,
    author_name: '平台案例',
    image_url: item.image,
    prompt_excerpt: item.prompt,
    resolution: item.resolution,
    model_name: '商业视觉模型',
    tags: [scene.short, item.category, item.ratio].filter(Boolean),
    description: item.summary
  }
})

const { data, status: detailStatus, refresh } = await useFetch<any>(publicApiURL(`/api/showcases/${routeId.value}`), {
  key: `showcase-detail-${routeId.value}`,
  immediate: isRemoteId.value && !localShowcase.value,
  default: () => null,
  server: false,
  transform: (response) => response.data
})

const showcase = computed(() => localShowcase.value || data.value)
// 远程详情是否仍在加载（仅对有效远程编号；本地样例无需等待）
const detailLoading = computed(() => isRemoteId.value && !localShowcase.value && (detailStatus.value === 'pending' || detailStatus.value === 'idle'))

function sceneLabel(value: string) {
  return studioSceneLabel(value)
}

async function favoriteShowcase() {
  if (localShowcase.value) {
    statusText.value = '案例已收藏，后续可在收藏或工作台里继续复用。'
    return
  }

  await apiFetch(`/api/showcases/${routeId.value}/favorite`, { method: 'POST' })
  statusText.value = '案例已收藏，后续可在收藏或工作台里继续复用。'
}

async function reuseShowcase() {
  if (localShowcase.value) {
    statusText.value = `已复制方向：${localShowcase.value.title}`
    return
  }

  const response = await apiFetch<any>(`/api/showcases/${routeId.value}/reuse`, { method: 'POST' })
  statusText.value = `已复制方向：${response.data?.title || showcase.value?.title || '案例'}`
}
</script>

<style scoped>
.detail-shell {
  min-height: 100vh;
  padding: 28px;
  background: var(--ds-bg);
  display: grid;
  gap: 24px;
}

.detail-grid {
  display: grid;
  grid-template-columns: 1.2fr 0.8fr;
  gap: 24px;
}

.visual-card,
.info-card {
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-xl);
  overflow: hidden;
  background: var(--ds-surface);
  box-shadow: var(--ds-shadow);
  transition: transform var(--ds-motion) var(--ds-ease), box-shadow var(--ds-motion) var(--ds-ease), border-color var(--ds-motion) var(--ds-ease);
}

.visual-card:hover,
.info-card:hover {
  transform: translateY(-2px);
  border-color: var(--ds-border-strong);
  box-shadow: var(--ds-shadow-lg);
}

.visual-card img {
  width: 100%;
  height: 100%;
  min-height: 620px;
  object-fit: cover;
  display: block;
  transition: transform var(--ds-motion) var(--ds-ease);
}

.visual-card:hover img {
  transform: scale(1.015);
}

.info-card {
  padding: 28px;
}

/* 详情加载骨架：纵向均匀间距 */
.detail-skel {
  display: grid;
  gap: 18px;
  align-content: start;
}

.scene-badge {
  display: inline-flex;
  align-items: center;
  min-height: 32px;
  margin-bottom: 16px;
  border-radius: var(--ds-radius-control);
  background: var(--ds-accent-soft);
  color: var(--ds-accent);
  padding: 0 12px;
  font-size: 12px;
  font-weight: 760;
}

.info-row {
  display: flex;
  justify-content: space-between;
  gap: 16px;
  padding: 12px 0;
  border-top: 1px solid var(--ds-border);
}

.info-row:first-child {
  border-top: 0;
  padding-top: 0;
}

.info-row span {
  color: var(--ds-muted);
}

.info-row strong {
  color: var(--ds-heading);
  font-variant-numeric: tabular-nums;
}

.prompt-card {
  margin-top: 18px;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-lg);
  background: var(--ds-surface-2);
  padding: 18px;
}

.prompt-label {
  margin: 0;
  font-size: 11px;
  letter-spacing: 0.16em;
  text-transform: uppercase;
  color: var(--ds-accent);
  font-weight: 760;
}

.prompt-text {
  margin: 10px 0 0;
  line-height: 1.8;
  color: var(--ds-muted);
}

.tag-row {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
  margin-top: 18px;
}

.tag-row span,
.nav-btn {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  justify-content: center;
  min-height: 38px;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius);
  padding: 0 12px;
  background: var(--ds-surface-2);
  color: var(--ds-text);
  font-weight: 660;
  text-decoration: none;
}

.action-row {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
  margin-top: 22px;
}

.primary-action,
.secondary-action {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  justify-content: center;
  min-height: 42px;
  border: 1px solid transparent;
  border-radius: var(--ds-radius);
  padding: 0 14px;
  font-weight: 760;
  text-decoration: none;
  cursor: pointer;
  transition: background var(--ds-motion) var(--ds-ease), border-color var(--ds-motion) var(--ds-ease), color var(--ds-motion) var(--ds-ease);
}

.primary-action:active,
.secondary-action:active {
  transform: scale(.97);
}

.primary-action {
  background: var(--ds-primary);
  color: var(--ds-primary-text);
}

.primary-action:hover {
  background: var(--ds-primary-hover);
}

.secondary-action {
  border-color: var(--ds-border);
  background: var(--ds-surface-2);
  color: var(--ds-text);
}

.secondary-action:hover {
  border-color: var(--ds-border-strong);
  color: var(--ds-heading);
}

.status-copy {
  margin: 14px 0 0;
  color: var(--ds-muted);
  line-height: 1.7;
}

.empty-state {
  display: grid;
  place-items: center;
  gap: 12px;
  min-height: 320px;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-xl);
  background: var(--ds-surface);
  color: var(--ds-muted);
  padding: 32px;
  text-align: center;
  box-shadow: var(--ds-shadow);
}

.empty-state svg {
  color: var(--ds-accent);
}

.empty-state h2 {
  margin: 0;
  color: var(--ds-heading);
  font-size: 22px;
}

.empty-state p {
  margin: 0;
  max-width: 420px;
  line-height: 1.7;
}

@media (max-width: 1000px) {
  .detail-grid {
    grid-template-columns: 1fr;
  }

  .visual-card img {
    min-height: 360px;
  }
}
</style>
