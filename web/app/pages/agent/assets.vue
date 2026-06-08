<template>
  <AppAgentShell subtitle="推广素材">
    <section class="px-page-head">
      <div>
        <p class="px-eyebrow">PROMO ASSETS</p>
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

    <section v-if="ready" class="px-grid-3">
      <article v-for="asset in assets" :key="asset.title" class="px-card asset-card">
        <p class="px-eyebrow">{{ asset.eyebrow }}</p>
        <h2>{{ asset.title }}</h2>
        <p class="px-muted">{{ asset.text }}</p>
        <div class="asset-stats">
          <span>点击 {{ asset.clicks || 0 }}</span>
          <span>下载 {{ asset.downloads || 0 }}</span>
        </div>
        <div class="px-actions">
          <button class="px-btn-ghost" @click="copy(asset)">复制文案</button>
          <a v-if="asset.download_url" class="px-btn-secondary" :href="asset.download_url" target="_blank" rel="noreferrer" @click="track(asset, 'download')">下载</a>
        </div>
      </article>
    </section>

    <section class="px-dark-card">
      <p class="px-eyebrow">ASSET LIBRARY</p>
      <h2>素材库已接入</h2>
      <p>推广文案、海报入口和下载统计会写入本地接口，后续可替换为真实素材中心和 CDN。</p>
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
.asset-card {
  min-height: 220px;
  display: grid;
  align-content: space-between;
}

.asset-stats {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  color: var(--muted);
  font-size: 13px;
  font-weight: 800;
}
</style>
