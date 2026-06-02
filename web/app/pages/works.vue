<template>
  <PixelShell
    :logo="siteLogo"
    :nav-items="userNavItems"
    :note="userShellNote"
    subtitle="我的作品"
    title="像素工坊"
    variant="user"
  >
    <section class="px-page-head">
      <div>
        <p class="px-eyebrow">MY WORKS</p>
        <h1>作品资产与复用入口</h1>
        <p>管理生成作品，快速收藏或继续创作。</p>
      </div>
      <div class="px-actions">
        <NuxtLink class="px-btn-secondary" to="/workspace"><HomeIcon name="sparkles" />继续创作</NuxtLink>
      </div>
    </section>

    <section class="library-controls" aria-label="作品筛选">
      <label class="library-search">
        <HomeIcon name="search" />
        <input v-model="searchQuery" placeholder="搜索作品、场景或提示词" />
      </label>
      <div class="library-filter-row">
        <button type="button" :class="{ active: activeScene === 'all' }" @click="activeScene = 'all'">全部</button>
        <button
          v-for="scene in sceneFilters"
          :key="scene"
          type="button"
          :class="{ active: activeScene === scene }"
          @click="activeScene = scene"
        >
          {{ sceneLabel(scene) }}
        </button>
      </div>
      <span class="library-count">{{ filteredWorks.length }} 件作品</span>
    </section>

    <section class="works-grid">
      <article v-for="work in visibleWorks" :key="work.id" class="work-card">
        <div class="work-media">
          <img :src="work.image_url" :alt="work.title" />
          <button
            class="card-icon-action"
            :aria-label="work.favorited ? '取消收藏' : '收藏作品'"
            :title="work.favorited ? '取消收藏' : '收藏作品'"
            @click="favorite(work)"
          >
            <HomeIcon name="heart" />
          </button>
        </div>
        <div class="work-body">
          <p class="px-eyebrow">{{ sceneLabel(work.scene_code) }}｜{{ work.resolution }}</p>
          <h2>{{ work.title }}</h2>
          <p>{{ work.prompt }}</p>
          <div class="px-actions">
            <NuxtLink class="px-btn-secondary" :to="`/workspace?scene=${work.scene_code || 'photo_studio'}`">
              <HomeIcon name="sparkles" />
              复用创作
            </NuxtLink>
          </div>
        </div>
      </article>
      <article v-if="filteredWorks.length === 0" class="px-dark-card empty-card">
        <p class="px-eyebrow">EMPTY WORKS</p>
        <h2>先去工作台生成第一张图</h2>
        <NuxtLink class="px-btn-secondary" to="/workspace">进入工作台</NuxtLink>
      </article>
    </section>

    <button
      v-if="filteredWorks.length > libraryLimit"
      class="library-more"
      type="button"
      @click="showAll = !showAll"
    >
      {{ showAll ? '收起作品' : `查看全部 ${filteredWorks.length} 件` }}
    </button>
  </PixelShell>
</template>

<script setup lang="ts">
import { userNavItems, userShellNote } from '../utils/pixelNav'
import { studioSceneLabel } from '../utils/studioCatalog'

definePageMeta({ middleware: ['auth'] })

const { apiFetch } = useApiClient()
const { notifySuccess } = useAppFeedback()
const siteLogo = '/brand/pixel-workshop-logo.svg'
const works = ref<any[]>([])
const searchQuery = ref('')
const activeScene = ref('all')
const showAll = ref(false)
const libraryLimit = 12

const sceneFilters = computed(() => {
  const values = Array.from(new Set(works.value.map((item) => item.scene_code).filter(Boolean)))
  return values.slice(0, 5)
})
const filteredWorks = computed(() => {
  const keyword = searchQuery.value.trim().toLowerCase()
  return works.value.filter((work) => {
    const sceneOK = activeScene.value === 'all' || work.scene_code === activeScene.value
    const text = `${work.title || ''} ${work.prompt || ''} ${sceneLabel(work.scene_code || '')}`.toLowerCase()
    return sceneOK && (!keyword || text.includes(keyword))
  })
})
const visibleWorks = computed(() => showAll.value ? filteredWorks.value : filteredWorks.value.slice(0, libraryLimit))

onMounted(load)

async function load() {
  const response = await apiFetch<any>('/api/me/works')
  works.value = response.data || []
  showAll.value = false
}

async function favorite(work: any) {
  const response = await apiFetch<any>(`/api/me/works/${work.task_id}/favorite`, { method: 'POST' })
  const updated = response.data
  works.value = works.value.map((item) => item.task_id === updated.task_id ? updated : item)
  notifySuccess(updated.favorited ? '已收藏作品' : '已取消收藏')
}

function sceneLabel(value: string) {
  return studioSceneLabel(value)
}
</script>

<style scoped>
.works-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 14px;
}

.work-card {
  overflow: hidden;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-card);
  background: var(--ds-surface);
  box-shadow: var(--ds-shadow);
  transition: transform var(--ds-motion), box-shadow var(--ds-motion), border-color var(--ds-motion);
}

.work-card:hover {
  transform: translateY(-2px);
  border-color: var(--ds-border-strong);
  box-shadow: var(--ds-shadow-lg);
}

.work-card img {
  width: 100%;
  height: 230px;
  object-fit: cover;
  display: block;
  transition: transform 220ms ease;
}

.work-card:hover img {
  transform: scale(1.025);
}

.work-body,
.empty-card {
  padding: 16px;
}

.work-body h2,
.empty-card h2 {
  margin: 10px 0 0;
  color: var(--ds-heading);
  font-size: 22px;
  line-height: 1.22;
}

.work-body p:not(.px-eyebrow) {
  display: -webkit-box;
  min-height: 3.3em;
  overflow: hidden;
  color: var(--ds-muted);
  line-height: 1.65;
  -webkit-box-orient: vertical;
  -webkit-line-clamp: 2;
}

.empty-card {
  min-height: 320px;
  display: grid;
  align-content: center;
}

@media (max-width: 1180px) {
  .works-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}

@media (max-width: 760px) {
  .works-grid {
    grid-template-columns: 1fr;
  }
}
</style>
