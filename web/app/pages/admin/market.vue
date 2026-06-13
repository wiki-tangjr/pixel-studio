<template>
  <PixelShell
    :logo="siteLogo"
    :nav-items="adminNavItems"
    :note="adminShellNote"
    brand-to="/admin"
    subtitle="市场管理"
    title="像素群岛"
    variant="admin"
  >
    <section class="px-page-head">
      <div>
        <p class="px-eyebrow">MARKET OPS</p>
        <h1>市场资源管理</h1>
        <p>统一查看视觉智能体、技能包、模型、提示词、模板和连接器的启用状态。</p>
      </div>
      <div class="px-actions">
        <button class="px-btn-secondary" type="button" @click="load">
          <RefreshCw :size="16" :stroke-width="2" />
          刷新
        </button>
      </div>
    </section>

    <!-- 首屏加载骨架（资源集合网格） -->
    <AppSkeleton v-if="!ready" variant="grid" :count="6" :columns="3" height="200px" radius="16px" gap="14px" />
    <section v-else class="admin-market-grid">
      <article v-for="collection in collections" :key="collection.kind" class="px-card admin-market-card">
        <header>
          <div>
            <p class="px-eyebrow">{{ collection.kind }}</p>
            <h2>{{ collection.title }}</h2>
          </div>
          <span class="px-tag">{{ collection.items.length }} 项</span>
        </header>
        <p>{{ collection.description }}</p>
        <div class="admin-market-list">
          <span v-for="item in collection.items.slice(0, 4)" :key="item.id">
            {{ item.name }}
            <small :class="statusClass(item.status)">{{ statusLabel(item.status) }}</small>
          </span>
          <small v-if="!collection.items.length" class="admin-market-empty">暂无资源</small>
        </div>
      </article>
    </section>
  </PixelShell>
</template>

<script setup lang="ts">
import { RefreshCw } from 'lucide-vue-next'
import { adminNavItems, adminShellNote } from '../../utils/pixelNav'

definePageMeta({ middleware: ['admin'] })

type ApiResponse<T> = { data: T }
type Collection = {
  kind: string
  title: string
  description: string
  items: Array<{ id: string; name: string; status: string }>
}

const siteLogo = '/brand/pixel-islands-logo.svg'
const { apiFetch } = useApiClient()
const { notifyError } = useAppFeedback()
const collections = ref<Collection[]>([])
const ready = ref(false) // 首屏数据是否就绪（仅首次显示骨架，刷新保留内容）

async function load() {
  try {
    const kinds = ['agents', 'tools', 'skills', 'models', 'prompts', 'templates']
    const results = await Promise.all(kinds.map((kind) => apiFetch<ApiResponse<Collection>>(`/api/market/${kind}`, { toast: false })))
    collections.value = results.map((res) => res.data)
  } catch (error: any) {
    notifyError('市场资源加载失败', error?.data?.message || '请稍后重试。')
  } finally {
    ready.value = true
  }
}

function statusLabel(value: string) {
  return ({ enabled: '已启用', active: '已启用', disabled: '已停用', inactive: '已停用', draft: '草稿', pending: '待审核', beta: '测试版' } as Record<string, string>)[value] || value || '—'
}
function statusClass(value: string) {
  return ['disabled', 'inactive'].includes(value) ? 'is-off' : ''
}

onMounted(load)
</script>

<style scoped>
.admin-market-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 14px;
}

.admin-market-card {
  display: grid;
  gap: 14px;
  padding: 18px;
}

.admin-market-card header {
  display: flex;
  align-items: start;
  justify-content: space-between;
  gap: 12px;
}

.admin-market-card h2 {
  margin: 0;
  color: var(--ds-heading);
}

.admin-market-card p:not(.px-eyebrow) {
  margin: 0;
  color: var(--ds-muted);
  line-height: 1.65;
}

.admin-market-list {
  display: grid;
  gap: 8px;
}

.admin-market-list span {
  display: flex;
  justify-content: space-between;
  gap: 10px;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-control);
  padding: 9px 10px;
  color: var(--ds-text);
  font-weight: 720;
}

.admin-market-list small {
  color: var(--ds-muted);
  font-weight: 700;
}

.admin-market-list small.is-off {
  color: var(--ds-subtle);
}

.admin-market-empty {
  color: var(--ds-subtle);
  font-weight: 600;
  padding: 4px 2px;
}
</style>
