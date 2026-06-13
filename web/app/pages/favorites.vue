<template>
  <PixelShell
    :logo="siteLogo"
    :nav-items="userNavItems"
    :note="userShellNote"
    subtitle="收藏夹"
    title="像素群岛"
    variant="user"
  >
    <section class="px-page-head">
      <div>
        <p class="px-eyebrow">FAVORITES</p>
        <h1>收藏你想复用的好图</h1>
        <p>保存高价值作品，后续快速复用。</p>
      </div>
      <div class="px-actions">
        <NuxtLink class="px-btn-secondary" to="/workspace"><HomeIcon name="sparkles" />继续创作</NuxtLink>
      </div>
    </section>

    <section class="library-controls" aria-label="收藏筛选">
      <label class="library-search">
        <HomeIcon name="search" />
        <input v-model="searchQuery" placeholder="搜索收藏作品或提示词" aria-label="搜索收藏作品或提示词" />
      </label>
      <span class="library-count">{{ filteredWorks.length }} 件收藏</span>
    </section>

    <AppSkeleton v-if="!ready" variant="grid" :count="9" :columns="3" height="290px" radius="16px" gap="14px" />

    <section v-if="ready" class="works-grid">
      <article v-for="work in visibleWorks" :key="work.id" class="work-card">
        <div class="work-media">
          <img :src="work.image_url" :alt="work.title" />
          <button class="card-icon-action" aria-label="取消收藏" title="取消收藏" @click="favorite(work)">
            <HomeIcon name="heart" />
          </button>
        </div>
        <div class="work-body">
          <p class="px-eyebrow">{{ work.resolution }}</p>
          <h2>{{ work.title }}</h2>
          <p>{{ work.prompt }}</p>
        </div>
      </article>
      <article v-if="ready && filteredWorks.length === 0" class="px-dark-card empty-card">
        <p class="px-eyebrow">NO FAVORITES</p>
        <h2>把高价值作品先收藏起来</h2>
        <NuxtLink class="px-btn-secondary" to="/works">查看我的作品</NuxtLink>
      </article>
    </section>

    <button
      v-if="filteredWorks.length > libraryLimit"
      class="library-more"
      type="button"
      @click="showAll = !showAll"
    >
      {{ showAll ? '收起收藏' : `查看全部 ${filteredWorks.length} 件` }}
    </button>
  </PixelShell>
</template>

<script setup lang="ts">
import { userNavItems, userShellNote } from '../utils/pixelNav'

definePageMeta({ middleware: ['auth'] })

const { apiFetch } = useApiClient()
const { confirmAction, notifySuccess } = useAppFeedback()
const siteLogo = '/brand/pixel-islands-logo.svg'
const works = ref<any[]>([])
const ready = ref(false) // 首屏数据是否就绪（仅首次显示骨架，刷新保留内容）
const searchQuery = ref('')
const showAll = ref(false)
const libraryLimit = 12
const filteredWorks = computed(() => {
  const keyword = searchQuery.value.trim().toLowerCase()
  return works.value.filter((work) => {
    const text = `${work.title || ''} ${work.prompt || ''} ${work.resolution || ''}`.toLowerCase()
    return !keyword || text.includes(keyword)
  })
})
const visibleWorks = computed(() => showAll.value ? filteredWorks.value : filteredWorks.value.slice(0, libraryLimit))

onMounted(load)

async function load() {
  try {
    const response = await apiFetch<any>('/api/me/favorites')
    works.value = response.data || []
    showAll.value = false
  } finally {
    ready.value = true
  }
}

async function favorite(work: any) {
  const ok = await confirmAction({
    title: '取消收藏',
    message: `确认从收藏夹移除「${work.title || '这张作品'}」吗？`,
    confirmText: '移除',
    tone: 'danger'
  })
  if (!ok) return
  await apiFetch<any>(`/api/me/works/${work.task_id}/favorite`, { method: 'POST' })
  notifySuccess('已移出收藏夹')
  await load()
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
  transition: transform var(--ds-motion) var(--ds-ease), box-shadow var(--ds-motion) var(--ds-ease), border-color var(--ds-motion) var(--ds-ease);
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
