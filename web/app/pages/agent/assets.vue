<template>
  <AppAgentShell subtitle="推广素材">
    <section class="px-page-head">
      <div>
        <h1>推广素材</h1>
        <p>为代理商准备短文案、行业卡片和落地页入口，方便复制到私域或投放渠道。</p>
      </div>
      <div class="px-actions">
        <NuxtLink class="px-btn-ghost" to="/agent/invites">邀请链接</NuxtLink>
        <button class="px-btn-secondary" :disabled="loading" @click="refresh">{{ loading ? '刷新中' : '刷新素材' }}</button>
      </div>
    </section>

    <!-- 首屏加载骨架 -->
    <AppSkeleton v-if="!ready" variant="grid" :count="3" :columns="3" height="220px" radius="16px" gap="16px" />

    <section v-if="ready && assets.length" class="px-grid-3">
      <article v-for="asset in assets" :key="asset.title" class="px-card asset-card">
        <p class="px-eyebrow">{{ asset.eyebrow }}</p>
        <h2>{{ asset.title }}</h2>
        <p class="px-muted">{{ asset.text }}</p>
        <div class="asset-stats">
          <span>点击 {{ formatNum(asset.clicks) }}</span>
          <span>下载 {{ formatNum(asset.downloads) }}</span>
        </div>
        <div class="px-actions">
          <button class="px-btn-ghost" @click="copy(asset)">复制文案</button>
          <a v-if="asset.download_url" class="px-btn-secondary" :href="asset.download_url" target="_blank" rel="noreferrer" @click="track(asset, 'download')">下载</a>
        </div>
      </article>
    </section>

    <section v-else-if="ready" class="px-card">
      <div class="px-empty">
        <strong>暂无推广素材</strong>
        <span>素材库上线后，这里会展示可复制的文案与可下载的海报，直接用于私域和投放渠道。</span>
      </div>
    </section>

    <section class="px-dark-card">
      <p class="px-eyebrow">ASSET LIBRARY</p>
      <h2>素材库持续更新</h2>
      <p>推广文案与海报素材会持续上新，复制或下载后即可直接用于私域和投放渠道。</p>
    </section>
  </AppAgentShell>
</template>

<script setup lang="ts">
definePageMeta({ middleware: ['auth'] })

const { apiFetch } = useApiClient()
const { notifySuccess, notifyWarning } = useAppFeedback()
const assets = ref<any[]>([])
const loading = ref(false)
const ready = ref(false) // 首屏数据是否就绪（仅首次显示骨架，刷新保留内容）

onMounted(load)

async function load() {
  loading.value = true
  try {
    const response = await apiFetch<any>('/api/agent/promo-assets')
    assets.value = Array.isArray(response.data) ? response.data : []
  } finally {
    loading.value = false
    ready.value = true
  }
}

async function refresh() {
  await load()
  notifySuccess('素材已刷新')
}

async function copy(asset: any) {
  if (!process.client || !asset?.text) {
    notifyWarning('暂无可复制文案')
    return
  }
  await navigator.clipboard?.writeText(asset.text)
  await track(asset, 'copy')
  notifySuccess('文案已复制')
}

function formatNum(value: number | string) {
  return (Number(value) || 0).toLocaleString('zh-CN', { maximumFractionDigits: 0 })
}

async function track(asset: any, action: string) {
  if (!asset?.id) return
  const response = await apiFetch<any>(`/api/agent/promo-assets/${asset.id}/track`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: { action }
  })
  const updated = response.data
  if (updated?.id) {
    assets.value = assets.value.map((item) => item.id === updated.id ? updated : item)
  }
}
</script>

<style scoped>
/* 页头与新版代理页统一：22px 标题、无大卡片底（覆盖全局 px-page-head 旧样式） */
section.px-page-head {
  min-height: auto !important;
  margin: 0 !important;
  padding: 0 !important;
  border: 0 !important;
  border-radius: 0 !important;
  background: transparent !important;
  box-shadow: none !important;
}
section.px-page-head h1 {
  margin: 0 0 4px !important;
  font-size: 22px !important;
  font-weight: 760 !important;
  line-height: 1.1 !important;
  letter-spacing: 0 !important;
}

/* 金色实底次级按钮 → 边框态（金色仅作点缀） */
.px-btn-secondary {
  border: 1px solid var(--ds-border) !important;
  background: transparent !important;
  color: var(--ds-text) !important;
}
.px-btn-secondary:hover {
  border-color: var(--ds-border-strong) !important;
  background: var(--ds-surface-2) !important;
}

.px-dark-card h2 {
  font-size: 18px;
  font-weight: 740;
}

.asset-card {
  min-height: 220px;
  display: grid;
  align-content: space-between;
}

.asset-stats {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  color: var(--ds-muted);
  font-size: 13px;
  font-weight: 700;
  font-variant-numeric: tabular-nums;
}
</style>
