<template>
  <PixelShell
    :logo="siteLogo"
    :nav-items="userNavItems"
    :note="userShellNote"
    subtitle="我的作品"
    title="像素群岛"
    variant="user"
  >
    <div class="mw">
      <!-- Header -->
      <div class="mw-head">
        <div>
          <h1>我的作品</h1>
          <p>共 {{ works.length }} 张作品</p>
        </div>
        <NuxtLink to="/workspace" class="mw-cta">
          <Sparkles :size="16" aria-hidden="true" />
          继续创作
        </NuxtLink>
      </div>

      <!-- Tabs -->
      <div class="mw-tabs">
        <button
          v-for="t in tabs"
          :key="t.key"
          type="button"
          :class="{ active: tab === t.key }"
          @click="tab = t.key"
        >
          {{ t.label }}
        </button>
      </div>

      <!-- Toolbar -->
      <div class="mw-toolbar">
        <label class="mw-search">
          <Search :size="16" aria-hidden="true" />
          <input v-model="searchQuery" type="text" placeholder="搜索作品..." aria-label="搜索作品" />
        </label>

        <div class="mw-scenes">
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

        <div class="mw-view">
          <button type="button" :class="{ active: view === 'grid' }" aria-label="网格视图" title="网格" @click="view = 'grid'">
            <Grid3x3 :size="16" aria-hidden="true" />
          </button>
          <button type="button" :class="{ active: view === 'list' }" aria-label="列表视图" title="列表" @click="view = 'list'">
            <LayoutList :size="16" aria-hidden="true" />
          </button>
        </div>
      </div>

      <!-- Batch bar -->
      <Transition name="mw-fade">
        <div v-if="selected.size > 0" class="mw-batch">
          <span class="mw-batch__count">已选 {{ selected.size }} 张</span>
          <div class="mw-batch__actions">
            <button type="button" @click="batchDownload"><Download :size="15" aria-hidden="true" />下载</button>
            <button type="button" @click="batchFavorite"><Heart :size="15" aria-hidden="true" />收藏</button>
            <button type="button" class="mw-batch__cancel" @click="clearSelection">取消</button>
          </div>
        </div>
      </Transition>

      <!-- 加载态骨架屏 -->
      <AppSkeleton v-if="loading" variant="grid" :count="9" :columns="3" height="240px" radius="16px" gap="18px" />

      <!-- Grid view -->
      <div v-if="!loading && view === 'grid'" class="mw-grid">
        <article v-for="work in visibleWorks" :key="work.id" class="mw-card group">
          <span
            class="mw-check"
            :class="{ checked: selected.has(work.id) }"
            role="checkbox"
            :aria-checked="selected.has(work.id)"
            tabindex="0"
            @click.stop="toggleSelect(work.id)"
            @keydown.enter.stop.prevent="toggleSelect(work.id)"
          >
            <Check v-if="selected.has(work.id)" :size="12" aria-hidden="true" />
          </span>

          <div class="mw-media" @click="router.push(`/works/${work.id}`)">
            <img :src="work.image_url" :alt="work.title" loading="lazy" />
            <div class="mw-media__hover">
              <button type="button" aria-label="下载" title="下载" @click.stop="openAsset(work.image_url)"><Download :size="16" aria-hidden="true" /></button>
              <button type="button" :aria-label="work.favorited ? '取消收藏' : '收藏'" :title="work.favorited ? '取消收藏' : '收藏'" @click.stop="favorite(work)">
                <Heart :size="16" :class="work.favorited ? 'mw-filled' : ''" aria-hidden="true" />
              </button>
              <button type="button" aria-label="复用创作" title="复用创作" @click.stop="reuse(work)"><RefreshCw :size="16" aria-hidden="true" /></button>
            </div>
          </div>

          <div class="mw-info">
            <div class="mw-info__row">
              <div class="mw-info__text">
                <strong>{{ work.title }}</strong>
                <small>{{ sceneLabel(work.scene_code) }} · {{ work.resolution || '—' }}</small>
              </div>
              <Heart
                :size="15"
                class="mw-fav-dot"
                :class="work.favorited ? 'mw-filled' : ''"
                role="button"
                :aria-label="work.favorited ? '取消收藏' : '收藏'"
                tabindex="0"
                @click="favorite(work)"
                @keydown.enter.prevent="favorite(work)"
              />
            </div>
            <span class="mw-date">{{ formatDate(work.created_at) }}</span>
          </div>
        </article>
      </div>

      <!-- List view -->
      <div v-else-if="!loading" class="mw-list">
        <table>
          <thead>
            <tr>
              <th class="mw-list__check">
                <input type="checkbox" :checked="allSelected" aria-label="全选" @change="toggleSelectAll" />
              </th>
              <th>作品名称</th>
              <th>行业</th>
              <th>模型</th>
              <th>尺寸</th>
              <th>日期</th>
              <th class="mw-list__ops">操作</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="work in visibleWorks" :key="work.id">
              <td><input type="checkbox" :checked="selected.has(work.id)" :aria-label="`选择 ${work.title}`" @change="toggleSelect(work.id)" /></td>
              <td>
                <div class="mw-list__name">
                  <img :src="work.image_url" :alt="work.title" loading="lazy" />
                  <span>{{ work.title }}</span>
                </div>
              </td>
              <td class="mw-list__muted">{{ sceneLabel(work.scene_code) }}</td>
              <td class="mw-list__muted">{{ work.model_name || work.model || work.backend_id || '—' }}</td>
              <td class="mw-list__muted">{{ work.resolution || '—' }}</td>
              <td class="mw-list__muted">{{ formatDate(work.created_at) || '—' }}</td>
              <td>
                <div class="mw-list__actions">
                  <button type="button" aria-label="下载" title="下载" @click="openAsset(work.image_url)"><Download :size="15" aria-hidden="true" /></button>
                  <button type="button" :aria-label="work.favorited ? '取消收藏' : '收藏'" :title="work.favorited ? '取消收藏' : '收藏'" @click="favorite(work)">
                    <Heart :size="15" :class="work.favorited ? 'mw-filled' : ''" aria-hidden="true" />
                  </button>
                  <button type="button" aria-label="复用创作" title="复用创作" @click="reuse(work)"><RefreshCw :size="15" aria-hidden="true" /></button>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <!-- 加载更多 -->
      <div v-if="filteredWorks.length > visibleWorks.length" class="mw-more">
        <button type="button" @click="visibleCount += PAGE_SIZE">
          加载更多
          <small>已显示 {{ visibleWorks.length }} / {{ filteredWorks.length }}</small>
        </button>
      </div>

      <!-- Empty -->
      <div v-if="!loading && filteredWorks.length === 0" class="mw-empty">
        <div class="mw-empty__icon"><ImageIcon :size="30" aria-hidden="true" /></div>
        <strong>暂无作品</strong>
        <span>{{ works.length === 0 ? '还没有创作任何作品，去工作台开始吧。' : '没有符合筛选条件的作品。' }}</span>
        <div class="mw-empty__cta">
          <NuxtLink to="/workspace" class="mw-cta"><Sparkles :size="16" aria-hidden="true" />开始创作</NuxtLink>
          <NuxtLink to="/showcases" class="mw-empty__link">浏览案例库找灵感</NuxtLink>
        </div>
      </div>
    </div>
  </PixelShell>
</template>

<script setup lang="ts">
useHead({ title: '我的作品' })

import { Search, Grid3x3, LayoutList, Download, Heart, RefreshCw, Check, Sparkles, Image as ImageIcon } from 'lucide-vue-next'
import { userNavItems, userShellNote } from '../../utils/pixelNav'
import { studioSceneLabel } from '../../utils/studioCatalog'

definePageMeta({ middleware: ['auth'] })

const { apiFetch } = useApiClient()
const { notifySuccess, notifyWarning } = useAppFeedback()
const router = useRouter()
const siteLogo = '/brand/pixel-islands-logo.svg'

const works = ref<any[]>([])
const loading = ref(true)
const searchQuery = ref('')
const activeScene = ref('all')
const tab = ref<'all' | 'favorite' | 'recent'>('all')
const view = ref<'grid' | 'list'>('grid')
const selected = ref<Set<number>>(new Set())

const tabs = [
  { key: 'all' as const, label: '全部' },
  { key: 'favorite' as const, label: '收藏' },
  { key: 'recent' as const, label: '最近' }
]

const sceneFilters = computed(() => {
  const values = Array.from(new Set(works.value.map((item) => item.scene_code).filter(Boolean)))
  return values.slice(0, 6)
})

const filteredWorks = computed(() => {
  const keyword = searchQuery.value.trim().toLowerCase()
  return works.value.filter((work) => {
    if (tab.value === 'favorite' && !work.favorited) return false
    const sceneOK = activeScene.value === 'all' || work.scene_code === activeScene.value
    const text = `${work.title || ''} ${work.prompt || ''} ${sceneLabel(work.scene_code || '')}`.toLowerCase()
    return sceneOK && (!keyword || text.includes(keyword))
  })
})

const PAGE_SIZE = 24
const visibleCount = ref(PAGE_SIZE)
const visibleWorks = computed(() => filteredWorks.value.slice(0, visibleCount.value))
watch([tab, activeScene, searchQuery], () => { visibleCount.value = PAGE_SIZE })

const allSelected = computed(() => filteredWorks.value.length > 0 && filteredWorks.value.every((w) => selected.value.has(w.id)))

onMounted(load)

async function load() {
  loading.value = true
  try {
    const response = await apiFetch<any>('/api/me/works')
    works.value = response.data || []
    selected.value = new Set()
  } finally {
    loading.value = false
  }
}

function toggleSelect(id: number) {
  const next = new Set(selected.value)
  if (next.has(id)) next.delete(id)
  else next.add(id)
  selected.value = next
}

function toggleSelectAll() {
  if (allSelected.value) {
    selected.value = new Set()
  } else {
    selected.value = new Set(filteredWorks.value.map((w) => w.id))
  }
}

function clearSelection() {
  selected.value = new Set()
}

function batchDownload() {
  if (!process.client) return
  works.value.filter((w) => selected.value.has(w.id)).forEach((w) => w.image_url && window.open(w.image_url, '_blank'))
}

async function batchFavorite() {
  const targets = works.value.filter((w) => selected.value.has(w.id) && !w.favorited)
  let ok = 0
  for (const work of targets) {
    if (await favorite(work, true)) ok++
  }
  if (ok > 0) notifySuccess(`已收藏 ${ok} 张作品`)
  if (ok < targets.length) notifyWarning(`${targets.length - ok} 张收藏失败，请稍后重试`)
  clearSelection()
}

async function favorite(work: any, silent = false): Promise<boolean> {
  try {
    const response = await apiFetch<any>(`/api/me/works/${work.task_id}/favorite`, { method: 'POST' })
    const updated = response.data
    works.value = works.value.map((item) => (item.task_id === updated.task_id ? updated : item))
    if (!silent) notifySuccess(updated.favorited ? '已收藏作品' : '已取消收藏')
    return true
  } catch {
    // apiFetch 已弹出错误提示；单次失败不应中断批量收藏
    return false
  }
}

function reuse(work: any) {
  router.push(`/workspace?scene=${work.scene_code || 'photo_studio'}`)
}

function openAsset(url: string) {
  if (process.client && url) window.open(url, '_blank')
}

function sceneLabel(value: string) {
  return studioSceneLabel(value)
}

function formatDate(value: string) {
  if (!value) return ''
  const d = new Date(value)
  if (Number.isNaN(d.getTime())) return ''
  return d.toLocaleDateString('zh-CN', { year: 'numeric', month: '2-digit', day: '2-digit' })
}
</script>

<style scoped>
.mw { min-width: 0; }

/* Header */
.mw-head {
  display: flex;
  align-items: flex-end;
  justify-content: space-between;
  gap: 16px;
  margin-bottom: 22px;
}
.mw-head h1 {
  margin: 0 0 4px;
  color: var(--ds-heading);
  font-size: 22px;
  font-weight: 760;
  line-height: 1.1;
}
.mw-head p {
  margin: 0;
  color: var(--ds-muted);
  font-size: 13px;
}
.mw-cta {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  min-height: 40px;
  padding: 0 16px;
  border: 0;
  border-radius: var(--ds-radius-control);
  background: var(--ds-primary);
  color: var(--ds-primary-text);
  font-size: 14px;
  font-weight: 760;
  text-decoration: none;
  cursor: pointer;
  transition: background var(--ds-motion) var(--ds-ease), box-shadow var(--ds-motion) var(--ds-ease);
}
.mw-cta:hover {
  background: var(--ds-primary-hover);
}

/* Tabs */
.mw-tabs {
  display: flex;
  align-items: center;
  gap: 2px;
  border-bottom: 1px solid var(--ds-border);
  margin-bottom: 18px;
}
.mw-tabs button {
  position: relative;
  padding: 8px 16px;
  border: 0;
  background: transparent;
  color: var(--ds-muted);
  font-size: 14px;
  font-weight: 720;
  cursor: pointer;
  transition: color var(--ds-motion) var(--ds-ease);
}
.mw-tabs button::after {
  content: '';
  position: absolute;
  left: 0; right: 0; bottom: -1px;
  height: 2px;
  background: transparent;
  transition: background var(--ds-motion) var(--ds-ease);
}
.mw-tabs button:hover { color: var(--ds-heading); }
.mw-tabs button.active { color: var(--ds-accent-strong); }
.mw-tabs button.active::after { background: var(--ds-accent); }

/* Toolbar */
.mw-toolbar {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-bottom: 18px;
  flex-wrap: wrap;
}
.mw-search {
  display: flex;
  align-items: center;
  gap: 8px;
  width: 100%;
  max-width: 280px;
  min-height: 40px;
  padding: 0 12px;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-control);
  background: var(--ds-bg-soft);
  color: var(--ds-muted);
  transition: border-color var(--ds-motion) var(--ds-ease), box-shadow var(--ds-motion) var(--ds-ease), background var(--ds-motion) var(--ds-ease);
}
.mw-search:focus-within {
  border-color: color-mix(in srgb, var(--ds-accent) 46%, var(--ds-border));
  background: var(--ds-surface);
  box-shadow: 0 0 0 4px color-mix(in srgb, var(--ds-accent) 10%, transparent);
}
.mw-search input {
  flex: 1;
  min-width: 0;
  border: 0;
  background: transparent;
  outline: 0;
  color: var(--ds-text);
  font-size: 13px;
  font-weight: 600;
}
.mw-scenes {
  display: flex;
  align-items: center;
  gap: 6px;
  flex-wrap: wrap;
  min-width: 0;
}
.mw-scenes button {
  min-height: 30px;
  padding: 0 12px;
  border: 0;
  border-radius: 8px;
  background: var(--ds-surface-2);
  color: var(--ds-muted);
  font-size: 12px;
  font-weight: 720;
  cursor: pointer;
  transition: background var(--ds-motion) var(--ds-ease), color var(--ds-motion) var(--ds-ease);
}
.mw-scenes button:hover { color: var(--ds-heading); }
.mw-scenes button.active { background: var(--ds-accent-soft); color: var(--ds-accent-strong); }
.mw-view {
  display: flex;
  align-items: center;
  gap: 4px;
  margin-left: auto;
}
.mw-view button {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 34px; height: 34px;
  border: 1px solid var(--ds-border);
  border-radius: 9px;
  background: var(--ds-surface);
  color: var(--ds-muted);
  cursor: pointer;
  transition: background var(--ds-motion) var(--ds-ease), color var(--ds-motion) var(--ds-ease);
}
.mw-view button:hover { color: var(--ds-heading); }
.mw-view button.active { background: var(--ds-accent-soft); color: var(--ds-accent-strong); border-color: color-mix(in srgb, var(--ds-accent) 40%, var(--ds-border)); }

/* Batch bar */
.mw-batch {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-bottom: 16px;
  padding: 10px 14px;
  border: 1px solid color-mix(in srgb, var(--ds-accent) 30%, var(--ds-border));
  border-radius: var(--ds-radius-control);
  background: var(--ds-accent-soft);
}
.mw-batch__count { color: var(--ds-accent-strong); font-size: 13px; font-weight: 760; }
.mw-batch__actions { display: flex; align-items: center; gap: 8px; margin-left: auto; }
.mw-batch__actions button {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  min-height: 32px;
  padding: 0 12px;
  border: 1px solid var(--ds-border);
  border-radius: 9px;
  background: var(--ds-surface);
  color: var(--ds-text);
  font-size: 13px;
  font-weight: 700;
  cursor: pointer;
  transition: background var(--ds-motion) var(--ds-ease), border-color var(--ds-motion) var(--ds-ease);
}
.mw-batch__actions button:hover { border-color: var(--ds-border-strong); background: var(--ds-surface-2); }
.mw-batch__cancel { border: 0 !important; background: transparent !important; color: var(--ds-muted) !important; }

.mw-fade-enter-active, .mw-fade-leave-active { transition: opacity var(--ds-motion) var(--ds-ease), transform var(--ds-motion) var(--ds-ease); }
.mw-fade-enter-from, .mw-fade-leave-to { opacity: 0; transform: translateY(-6px); }

/* Grid */
.mw-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 16px;
}
.mw-card {
  position: relative;
  overflow: hidden;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-card);
  background: var(--ds-surface);
  box-shadow: var(--ds-shadow);
  transition: transform var(--ds-motion) var(--ds-ease), box-shadow var(--ds-motion) var(--ds-ease), border-color var(--ds-motion) var(--ds-ease);
}
.mw-card:hover {
  transform: translateY(-2px);
  border-color: var(--ds-border-strong);
  box-shadow: var(--ds-shadow-lg);
}
.mw-check {
  position: absolute;
  top: 8px; left: 8px;
  z-index: 3;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 20px; height: 20px;
  border: 2px solid rgba(255, 255, 255, .85);
  border-radius: 6px;
  background: rgba(0, 0, 0, .25);
  color: #fff;
  cursor: pointer;
  opacity: 0;
  transition: opacity var(--ds-motion) var(--ds-ease), background var(--ds-motion) var(--ds-ease), border-color var(--ds-motion) var(--ds-ease);
}
.mw-card:hover .mw-check { opacity: 1; }
.mw-check.checked { opacity: 1; background: var(--ds-accent); border-color: var(--ds-accent); }
.mw-media {
  position: relative;
  aspect-ratio: 1 / 1;
  overflow: hidden;
  cursor: pointer;
  background: var(--ds-surface-2);
}
.mw-media img { width: 100%; height: 100%; object-fit: cover; display: block; transition: transform var(--ds-motion) var(--ds-ease); }
.mw-card:hover .mw-media img { transform: scale(1.03); }
.mw-media__hover {
  position: absolute;
  inset: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  background: rgba(0, 0, 0, .42);
  opacity: 0;
  transition: opacity var(--ds-motion-fast) var(--ds-ease);
}
.mw-card:hover .mw-media__hover { opacity: 1; }
.mw-media__hover button {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 34px; height: 34px;
  border: 0;
  border-radius: 10px;
  background: rgba(255, 255, 255, .2);
  color: #fff;
  cursor: pointer;
  transition: background var(--ds-motion-fast) var(--ds-ease);
}
.mw-media__hover button:hover { background: rgba(255, 255, 255, .32); }
.mw-media__hover button:active { transform: scale(.92); }
.mw-info { padding: 12px 13px; }
.mw-info__row { display: flex; align-items: flex-start; justify-content: space-between; gap: 8px; }
.mw-info__text { min-width: 0; }
.mw-info__text strong {
  display: block;
  color: var(--ds-heading);
  font-size: 13px;
  font-weight: 700;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.mw-info__text small { display: block; margin-top: 2px; color: var(--ds-muted); font-size: 12px; }
.mw-date { display: block; margin-top: 8px; color: var(--ds-subtle); font-size: 11px; }
.mw-fav-dot {
  flex: 0 0 auto;
  color: var(--ds-subtle);
  cursor: pointer;
  transition: color var(--ds-motion-fast) var(--ds-ease), transform var(--ds-motion-fast) var(--ds-ease);
}
.mw-fav-dot:hover { color: var(--ds-accent); }
.mw-fav-dot:active { transform: scale(.88); }
.mw-filled { fill: currentColor; color: var(--ds-accent); }

/* List */
.mw-list {
  overflow: hidden;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-card);
  background: var(--ds-surface);
}
.mw-list table { width: 100%; border-collapse: collapse; }
.mw-list thead tr { background: var(--ds-bg-soft); border-bottom: 1px solid var(--ds-border); }
.mw-list th {
  padding: 11px 14px;
  text-align: left;
  color: var(--ds-muted);
  font-size: 12px;
  font-weight: 760;
}
.mw-list__ops { text-align: right !important; }
.mw-list__check { width: 44px; }
.mw-list tbody tr { border-bottom: 1px solid var(--ds-border); transition: background var(--ds-motion-fast) var(--ds-ease); }
.mw-list tbody tr:last-child { border-bottom: 0; }
.mw-list tbody tr:hover { background: var(--ds-bg-soft); }
.mw-list td { padding: 11px 14px; font-size: 13px; color: var(--ds-text); }
.mw-list__muted { color: var(--ds-muted); }
.mw-list__name { display: flex; align-items: center; gap: 10px; }
.mw-list__name img { width: 38px; height: 38px; border-radius: 8px; object-fit: cover; flex: 0 0 auto; }
.mw-list__name span { color: var(--ds-heading); font-weight: 700; }
.mw-list__actions { display: flex; align-items: center; justify-content: flex-end; gap: 4px; }
.mw-list__actions button {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 30px; height: 30px;
  border: 0;
  border-radius: 8px;
  background: transparent;
  color: var(--ds-muted);
  cursor: pointer;
  transition: background var(--ds-motion-fast) var(--ds-ease), color var(--ds-motion-fast) var(--ds-ease);
}
.mw-list__actions button:hover { background: var(--ds-surface-2); color: var(--ds-heading); }
.mw-list__actions button:active { transform: scale(.92); }
.mw-list input[type='checkbox'] { accent-color: var(--ds-accent); width: 15px; height: 15px; cursor: pointer; }

/* Empty */
.mw-empty {
  display: grid;
  justify-items: center;
  gap: 8px;
  padding: 72px 20px;
  text-align: center;
}
.mw-empty__icon {
  display: grid;
  place-items: center;
  width: 64px; height: 64px;
  border-radius: 12px;
  background: var(--ds-surface-2);
  color: var(--ds-muted);
  margin-bottom: 4px;
}
.mw-empty strong { color: var(--ds-heading); font-size: 15px; }
.mw-empty span { color: var(--ds-muted); font-size: 13px; max-width: 320px; line-height: 1.6; margin-bottom: 8px; }
.mw-empty__cta { display: flex; align-items: center; gap: 10px; flex-wrap: wrap; justify-content: center; }
.mw-empty__link {
  display: inline-flex; align-items: center; min-height: 40px; padding: 0 14px;
  border: 1px solid var(--ds-border); border-radius: var(--ds-radius-control);
  color: var(--ds-muted); font-size: 14px; font-weight: 720; text-decoration: none;
  transition: color var(--ds-motion) var(--ds-ease), border-color var(--ds-motion) var(--ds-ease), background var(--ds-motion) var(--ds-ease);
}
.mw-empty__link:hover { color: var(--ds-accent-strong); border-color: color-mix(in srgb, var(--ds-accent) 40%, var(--ds-border)); background: var(--ds-accent-soft); }

@media (max-width: 1180px) {
  .mw-grid { grid-template-columns: repeat(3, minmax(0, 1fr)); }
}
@media (max-width: 860px) {
  .mw-grid { grid-template-columns: repeat(2, minmax(0, 1fr)); }
}
.mw-more { display: flex; justify-content: center; margin-top: 22px; }
.mw-more button {
  display: inline-flex; align-items: center; gap: 8px; min-height: 40px; padding: 0 22px;
  border: 1px solid var(--ds-border); border-radius: 12px; background: var(--ds-surface);
  color: var(--ds-heading); font-size: 14px; font-weight: 720; cursor: pointer;
  transition: border-color var(--ds-motion) var(--ds-ease), background var(--ds-motion) var(--ds-ease);
}
.mw-more button:hover { border-color: var(--ds-border-strong); background: var(--ds-surface-2); }
.mw-more small { color: var(--ds-muted); font-size: 12px; font-weight: 500; }

/* 触屏设备（无 hover）：常显卡片操作、放大可点区域，避免下载/收藏等关键操作在手机上不可达 */
@media (hover: none) {
  .mw-media__hover { opacity: 1; background: linear-gradient(180deg, transparent 45%, rgba(0, 0, 0, .55)); align-items: flex-end; padding-bottom: 8px; }
  .mw-check { opacity: 1; width: 28px; height: 28px; }
  .mw-list__actions button { width: 40px; height: 40px; }
}
</style>
