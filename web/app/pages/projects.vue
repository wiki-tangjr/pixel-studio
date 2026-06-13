<template>
  <PixelShell
    :logo="siteLogo"
    :nav-items="userNavItems"
    :note="userShellNote"
    subtitle="项目库"
    title="像素群岛"
    variant="user"
  >
    <section class="px-page-head">
      <div>
        <p class="px-eyebrow">PROJECT LIBRARY</p>
        <h1>项目库与生成历史</h1>
        <p>查看任务结果、素材来源和后续处理入口。</p>
      </div>
      <div class="px-actions">
        <button class="px-btn" :disabled="loading" @click="refresh">
          <HomeIcon name="refresh" />
          {{ loading ? '刷新中' : '刷新' }}
        </button>
      </div>
    </section>

    <section class="library-controls" aria-label="项目筛选">
      <label class="library-search">
        <HomeIcon name="search" />
        <input v-model="searchQuery" placeholder="搜索任务、场景或提示词" aria-label="搜索任务、场景或提示词" />
      </label>
      <div class="library-filter-row">
        <button type="button" :class="{ active: statusFilter === 'all' }" @click="statusFilter = 'all'">全部</button>
        <button
          v-for="status in statusFilters"
          :key="status"
          type="button"
          :class="{ active: statusFilter === status }"
          @click="statusFilter = status"
        >
          {{ taskStatusLabel(status) }}
        </button>
      </div>
      <span class="library-count">{{ filteredTasks.length }} 个项目</span>
    </section>

    <AppSkeleton v-if="!ready" variant="grid" :count="9" :columns="3" height="280px" radius="16px" gap="14px" />

    <section v-if="ready" class="project-grid">
      <article v-for="task in visibleTasks" :key="task.id" class="project-card">
        <img :src="taskImage(task)" :alt="task.prompt" />
        <div class="project-body">
          <p class="px-eyebrow">{{ taskTypeLabel(task.task_type) }}｜{{ taskStatusLabel(task.status) }}</p>
          <h2>#{{ task.id }} {{ sceneLabel(task.scene_code || task.metadata?.scene_code) }}</h2>
          <p>{{ task.prompt }}</p>
          <div class="meta-row">
            <span>{{ task.resolution }}</span>
            <span>{{ task.generate_count }} 张</span>
            <span>{{ task.metadata?.estimated_cost?.amount || '-' }} {{ task.metadata?.estimated_cost?.unit || '算力点' }}</span>
          </div>
          <div class="px-actions">
            <NuxtLink class="px-btn-secondary" :to="`/industry-tools?scene=${task.scene_code || task.metadata?.scene_code || 'photo_studio'}`">
              <HomeIcon name="wand-sparkles" />
              继续处理
            </NuxtLink>
          </div>
        </div>
      </article>

      <article v-if="ready && filteredTasks.length === 0" class="px-dark-card empty-card">
        <p class="px-eyebrow">EMPTY PROJECT</p>
        <h2>还没有项目记录</h2>
        <p>去行业工作台生成第一张图，结果会自动沉淀到这里。</p>
        <NuxtLink class="px-btn-secondary" to="/industry-selection">选择行业开始</NuxtLink>
      </article>
    </section>

    <button
      v-if="filteredTasks.length > libraryLimit"
      class="library-more"
      type="button"
      @click="showAll = !showAll"
    >
      {{ showAll ? '收起项目' : `查看全部 ${filteredTasks.length} 个` }}
    </button>
  </PixelShell>
</template>

<script setup lang="ts">
import { userNavItems, userShellNote } from '../utils/pixelNav'
import { studioSceneLabel, studioTaskLabel } from '../utils/studioCatalog'

definePageMeta({ middleware: ['auth'] })

const { apiFetch } = useApiClient()
const { notifySuccess } = useAppFeedback()
const siteLogo = '/brand/pixel-islands-logo.svg'
const tasks = ref<any[]>([])
const loading = ref(false)
const ready = ref(false) // 首屏数据是否就绪（仅首次显示骨架，刷新保留内容）
const searchQuery = ref('')
const statusFilter = ref('all')
const showAll = ref(false)
const libraryLimit = 12

const statusFilters = computed(() => {
  const values = Array.from(new Set(tasks.value.map((item) => item.status).filter(Boolean)))
  return values.slice(0, 5)
})
const filteredTasks = computed(() => {
  const keyword = searchQuery.value.trim().toLowerCase()
  return tasks.value.filter((task) => {
    const statusOK = statusFilter.value === 'all' || task.status === statusFilter.value
    const sceneCode = task.scene_code || task.metadata?.scene_code || ''
    const text = `${task.id || ''} ${task.prompt || ''} ${sceneLabel(sceneCode)} ${taskTypeLabel(task.task_type)}`.toLowerCase()
    return statusOK && (!keyword || text.includes(keyword))
  })
})
const visibleTasks = computed(() => showAll.value ? filteredTasks.value : filteredTasks.value.slice(0, libraryLimit))

onMounted(load)

async function load() {
  loading.value = true
  try {
    const response = await apiFetch<any>('/api/tasks')
    tasks.value = response.data || []
    showAll.value = false
  } finally {
    loading.value = false
    ready.value = true
  }
}

async function refresh() {
  await load()
  notifySuccess('项目已同步')
}

function taskImage(task: any) {
  return task.metadata?.result_assets?.[0]?.url
    || task.metadata?.output_asset_url
    || task.metadata?.input_asset_url
    || '/generated-showcases/thumb/china-ecommerce-product-hero.jpg'
}

function sceneLabel(code: string) {
  return studioSceneLabel(code)
}

function taskTypeLabel(value: string) {
  return studioTaskLabel(value)
}

function taskStatusLabel(value: string) {
  const labels: Record<string, string> = {
    queued: '排队中',
    running: '生成中',
    succeeded: '已完成',
    failed: '失败',
    canceled: '已取消'
  }
  return labels[value] || value || '-'
}
</script>

<style scoped>
.project-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 14px;
}

.project-card {
  overflow: hidden;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-card);
  background: var(--ds-surface);
  box-shadow: var(--ds-shadow);
  transition: transform var(--ds-motion) var(--ds-ease), box-shadow var(--ds-motion) var(--ds-ease), border-color var(--ds-motion) var(--ds-ease);
}

.project-card:hover {
  transform: translateY(-2px);
  border-color: var(--ds-border-strong);
  box-shadow: var(--ds-shadow-lg);
}

.project-card img {
  width: 100%;
  height: 220px;
  object-fit: cover;
  display: block;
}

.project-body,
.empty-card {
  padding: 16px;
}

.project-body h2,
.empty-card h2 {
  margin: 10px 0 0;
  color: var(--ds-heading);
  font-size: 22px;
  line-height: 1.22;
}

.project-body p:not(.px-eyebrow),
.empty-card p:not(.px-eyebrow) {
  display: -webkit-box;
  min-height: 3.3em;
  overflow: hidden;
  color: var(--ds-muted);
  line-height: 1.65;
  -webkit-box-orient: vertical;
  -webkit-line-clamp: 2;
}

.meta-row {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin: 14px 0;
}

.meta-row span {
  border-radius: var(--ds-radius-control);
  background: var(--ds-surface-2);
  color: var(--ds-text);
  padding: 8px 10px;
  font-size: 12px;
  font-weight: 800;
}

.empty-card {
  min-height: 360px;
  display: grid;
  align-content: center;
}

@media (max-width: 1180px) {
  .project-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}

@media (max-width: 760px) {
  .project-grid {
    grid-template-columns: 1fr;
  }
}
</style>
