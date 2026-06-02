<template>
  <PixelShell
    :logo="siteLogo"
    :nav-items="userNavItems"
    :note="userShellNote"
    :subtitle="shellSubtitle"
    :title="siteTitle"
    variant="user"
  >
    <section class="px-page-head ecosystem-head">
      <div>
        <p class="px-eyebrow">{{ eyebrow }}</p>
        <h1>{{ collection?.title || title }}</h1>
        <p>{{ collection?.description || description }}</p>
      </div>
      <div class="px-actions">
        <NuxtLink class="px-btn-ghost" to="/workspace">
          <Sparkles :size="16" :stroke-width="2" />
          去创作
        </NuxtLink>
        <button class="px-btn-secondary" type="button" @click="load">
          <RefreshCw :size="16" :stroke-width="2" />
          刷新
        </button>
      </div>
    </section>

    <section class="ecosystem-toolbar px-card">
      <label class="ecosystem-search">
        <Search :size="16" :stroke-width="2" aria-hidden="true" />
        <input v-model="keyword" :placeholder="searchPlaceholder" type="search" />
      </label>
      <div class="ecosystem-filters" aria-label="分类筛选">
        <button
          v-for="category in categories"
          :key="category"
          class="ecosystem-filter"
          :class="{ active: activeCategory === category }"
          type="button"
          @click="activeCategory = category"
        >
          {{ category }}
        </button>
      </div>
    </section>

    <section v-if="pending" class="ecosystem-grid">
      <article v-for="item in 6" :key="item" class="ecosystem-card ecosystem-card--loading">
        <span />
        <strong />
        <p />
      </article>
    </section>

    <EmptyStudioState
      v-else-if="filteredItems.length === 0"
      title="暂无匹配资源"
      text="换一个关键词或分类，再试一次。"
      action-label="清空筛选"
      @action="clearFilters"
    />

    <section v-else class="ecosystem-grid">
      <article
        v-for="item in filteredItems"
        :key="item.id"
        class="ecosystem-card"
        :class="{ 'ecosystem-card--featured': item.featured }"
      >
        <header>
          <span class="ecosystem-icon" :class="{ sandbox: item.sandbox }">
            <component :is="resolveIcon(item.icon)" :size="21" :stroke-width="1.9" />
          </span>
          <span class="ecosystem-status" :class="{ muted: !item.enabled }">{{ item.status }}</span>
        </header>
        <div>
          <p class="px-eyebrow">{{ item.category }}</p>
          <h2>{{ item.name }}</h2>
          <p>{{ item.description }}</p>
        </div>
        <div class="ecosystem-tags">
          <span v-for="tag in item.tags" :key="tag">{{ tag }}</span>
        </div>
        <footer>
          <span>{{ item.credit_label }}</span>
          <div class="ecosystem-actions">
            <button class="ecosystem-icon-btn" type="button" :aria-label="`收藏 ${item.name}`" :title="`收藏 ${item.name}`" @click="favorite(item)">
              <Heart :size="16" :stroke-width="2" />
            </button>
            <button class="px-btn-secondary" type="button" :disabled="!item.enabled || actingId === item.id" @click="useItem(item)">
              <LoaderCircle v-if="actingId === item.id" :size="15" :stroke-width="2" class="btn-icon--spin" />
              <ArrowUpRight v-else :size="15" :stroke-width="2" />
              {{ item.enabled ? primaryActionLabel : '待开放' }}
            </button>
          </div>
        </footer>
      </article>
    </section>
  </PixelShell>
</template>

<script setup lang="ts">
import type { Component } from 'vue'
import {
  ArrowUpRight,
  BadgeCheck,
  Bot,
  ChartNoAxesCombined,
  Clapperboard,
  Cpu,
  CreditCard,
  Database,
  FileHeart,
  FileText,
  Heart,
  House,
  Layers3,
  LayoutTemplate,
  LoaderCircle,
  Mail,
  Megaphone,
  NotebookTabs,
  Palette,
  PanelTop,
  RefreshCw,
  Rows3,
  Search,
  ShoppingBag,
  Sparkles,
  UserRoundCheck,
  WandSparkles
} from 'lucide-vue-next'
import { userNavItems, userShellNote } from '../utils/pixelNav'

type ApiResponse<T> = {
  code: number
  message: string
  data: T
}

type MarketItem = {
  id: string
  type: string
  name: string
  category: string
  description: string
  icon: string
  tags: string[]
  credit_label: string
  status: string
  enabled: boolean
  sandbox: boolean
  featured: boolean
}

type MarketCollection = {
  kind: string
  title: string
  description: string
  categories: string[]
  items: MarketItem[]
}

const props = withDefaults(defineProps<{
  kind: string
  title: string
  description: string
  eyebrow?: string
  shellSubtitle?: string
  primaryActionLabel?: string
}>(), {
  eyebrow: 'ECOSYSTEM MARKET',
  shellSubtitle: '资源市场',
  primaryActionLabel: '使用'
})

const siteTitle = '像素工坊'
const siteLogo = '/brand/pixel-workshop-logo.svg'
const keyword = ref('')
const activeCategory = ref('全部')
const pending = ref(true)
const actingId = ref('')
const collection = ref<MarketCollection | null>(null)
const { apiFetch } = useApiClient()
const { notifySuccess, notifyError } = useAppFeedback()

const title = computed(() => props.title)
const description = computed(() => props.description)
const eyebrow = computed(() => props.eyebrow)
const shellSubtitle = computed(() => props.shellSubtitle)
const primaryActionLabel = computed(() => props.primaryActionLabel)
const searchPlaceholder = computed(() => `搜索${collection.value?.title || props.title}`)
const categories = computed(() => collection.value?.categories?.length ? collection.value.categories : ['全部'])
const filteredItems = computed(() => {
  const q = keyword.value.trim().toLowerCase()
  return (collection.value?.items || []).filter((item) => {
    const matchesCategory = activeCategory.value === '全部' || item.category === activeCategory.value
    const text = `${item.name} ${item.category} ${item.description} ${(item.tags || []).join(' ')}`.toLowerCase()
    return matchesCategory && (!q || text.includes(q))
  })
})

const iconMap: Record<string, Component> = {
  BadgeCheck,
  Bot,
  ChartNoAxesCombined,
  Clapperboard,
  Cpu,
  CreditCard,
  Database,
  FileHeart,
  FileText,
  House,
  Layers3,
  LayoutTemplate,
  Mail,
  Megaphone,
  NotebookTabs,
  Palette,
  PanelTop,
  Rows3,
  ShoppingBag,
  Sparkles,
  UserRoundCheck,
  WandSparkles
}

function resolveIcon(name: string) {
  return iconMap[name] || Sparkles
}

async function load() {
  pending.value = true
  try {
    const res = await apiFetch<ApiResponse<MarketCollection>>(`/api/market/${props.kind}`, { toast: false })
    collection.value = res.data
    if (!categories.value.includes(activeCategory.value)) activeCategory.value = '全部'
  } catch (error: any) {
    notifyError('市场加载失败', error?.data?.message || '请稍后重试。')
  } finally {
    pending.value = false
  }
}

function clearFilters() {
  keyword.value = ''
  activeCategory.value = '全部'
}

async function favorite(item: MarketItem) {
  try {
    await apiFetch(`/api/market/items/${item.id}/favorite`, { method: 'POST' })
    notifySuccess('已收藏', item.name)
  } catch {
    // useApiClient already shows the error toast.
  }
}

async function useItem(item: MarketItem) {
  if (!item.enabled) return
  actingId.value = item.id
  try {
    const res = await apiFetch<ApiResponse<{ route?: string; message?: string }>>(`/api/market/items/${item.id}/use`, { method: 'POST' })
    notifySuccess(res.data?.message || '已准备好', item.name)
    if (res.data?.route) await navigateTo(res.data.route)
  } catch {
    // useApiClient already shows the error toast.
  } finally {
    actingId.value = ''
  }
}

onMounted(load)
</script>

<style scoped>
.ecosystem-head h1 {
  max-width: 820px;
}

.ecosystem-toolbar {
  display: grid;
  grid-template-columns: minmax(280px, 360px) minmax(0, 1fr);
  gap: 14px;
  align-items: center;
  padding: 14px;
}

.ecosystem-search {
  min-height: 40px;
  display: flex;
  align-items: center;
  gap: 10px;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-control);
  padding: 0 12px;
  background: var(--ds-surface);
  color: var(--ds-muted);
}

.ecosystem-search input {
  width: 100%;
  border: 0;
  outline: 0;
  background: transparent;
  color: var(--ds-text);
  font: inherit;
  font-size: 14px;
}

.ecosystem-filters {
  display: flex;
  flex-wrap: wrap;
  justify-content: flex-end;
  gap: 8px;
}

.ecosystem-filter {
  min-height: 34px;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-control);
  padding: 0 13px;
  background: var(--ds-surface);
  color: var(--ds-muted);
  font-size: 13px;
  font-weight: 720;
  cursor: pointer;
  transition: background var(--ds-motion-fast) var(--ds-ease), border-color var(--ds-motion-fast) var(--ds-ease), color var(--ds-motion-fast) var(--ds-ease);
}

.ecosystem-filter:hover,
.ecosystem-filter.active {
  border-color: var(--ds-border-strong);
  background: var(--ds-secondary);
  color: var(--ds-heading);
}

.ecosystem-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 14px;
}

.ecosystem-card {
  min-height: 254px;
  display: grid;
  align-content: space-between;
  gap: 20px;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-card);
  padding: 18px;
  background: var(--ds-surface-alpha);
  box-shadow: var(--ds-shadow);
  transition: transform var(--ds-motion) var(--ds-ease), border-color var(--ds-motion) var(--ds-ease), box-shadow var(--ds-motion) var(--ds-ease);
}

.ecosystem-card:hover {
  transform: translateY(-2px);
  border-color: var(--ds-border-strong);
  box-shadow: var(--ds-shadow-lg);
}

.ecosystem-card--featured {
  background:
    radial-gradient(circle at 16% 0%, var(--ds-accent-soft), transparent 42%),
    var(--ds-surface-alpha);
}

.ecosystem-card header,
.ecosystem-card footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}

.ecosystem-icon {
  width: 44px;
  height: 44px;
  display: grid;
  place-items: center;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-control);
  background: var(--ds-accent-soft);
  color: var(--ds-accent-strong);
}

.ecosystem-icon.sandbox {
  background: var(--ds-info-soft);
}

.ecosystem-status,
.ecosystem-card footer > span {
  color: var(--ds-muted);
  font-size: 12px;
  font-weight: 780;
}

.ecosystem-status {
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-control);
  padding: 5px 8px;
  background: var(--ds-surface);
}

.ecosystem-status.muted {
  color: var(--ds-subtle);
}

.ecosystem-card h2 {
  margin: 0;
  color: var(--ds-heading);
  font-size: 19px;
  line-height: 1.28;
}

.ecosystem-card p:not(.px-eyebrow) {
  margin: 8px 0 0;
  color: var(--ds-muted);
  font-size: 13px;
  line-height: 1.65;
}

.ecosystem-tags {
  display: flex;
  flex-wrap: wrap;
  gap: 7px;
}

.ecosystem-tags span {
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-control);
  padding: 5px 8px;
  background: var(--ds-secondary);
  color: var(--ds-muted);
  font-size: 12px;
  font-weight: 700;
}

.ecosystem-actions {
  display: flex;
  align-items: center;
  gap: 8px;
}

.ecosystem-icon-btn {
  width: 34px;
  height: 34px;
  display: grid;
  place-items: center;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-control);
  background: var(--ds-surface);
  color: var(--ds-muted);
  cursor: pointer;
}

.ecosystem-icon-btn:hover {
  color: var(--ds-accent-strong);
  border-color: var(--ds-border-strong);
}

.ecosystem-card--loading span,
.ecosystem-card--loading strong,
.ecosystem-card--loading p {
  display: block;
  border-radius: var(--ds-radius-control);
  background: var(--ds-secondary);
  animation: ecosystem-pulse 1.2s ease-in-out infinite;
}

.ecosystem-card--loading span {
  width: 44px;
  height: 44px;
}

.ecosystem-card--loading strong {
  width: 72%;
  height: 22px;
}

.ecosystem-card--loading p {
  width: 92%;
  height: 70px;
}

@keyframes ecosystem-pulse {
  0%,
  100% {
    opacity: 0.58;
  }
  50% {
    opacity: 1;
  }
}

@media (max-width: 1320px) {
  .ecosystem-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}

@media (max-width: 980px) {
  .ecosystem-toolbar {
    grid-template-columns: 1fr;
  }

  .ecosystem-filters {
    justify-content: flex-start;
  }

  .ecosystem-grid {
    grid-template-columns: 1fr;
  }
}
</style>
