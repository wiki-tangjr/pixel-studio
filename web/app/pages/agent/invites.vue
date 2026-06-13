<template>
  <AppAgentShell subtitle="邀请链接">
    <section class="px-page-head">
      <div>
        <h1>邀请链接</h1>
        <p>复制专属邀请链接，用于私域、落地页和客户转介绍。</p>
      </div>
      <div class="px-actions">
        <NuxtLink class="px-btn-ghost" to="/agent/customers">客户管理</NuxtLink>
        <button class="px-btn" :disabled="loading" @click="refresh">{{ loading ? '刷新中' : '刷新' }}</button>
      </div>
    </section>

    <section class="px-split">
      <article class="px-dark-card">
        <p class="px-eyebrow">YOUR LINK</p>
        <AppSkeleton v-if="!ready" width="180px" height="28px" radius="8px" />
        <h2 v-else>{{ invite.invite_code || '—' }}</h2>
        <AppSkeleton v-if="!ready" width="100%" height="16px" radius="6px" style="margin-top: 10px" />
        <p v-else>{{ invite.invite_url || '邀请链接暂不可用' }}</p>
        <div class="px-actions">
          <button class="px-btn-secondary" @click="copyInvite">复制链接</button>
          <NuxtLink class="px-btn-ghost" to="/agent/assets">推广素材</NuxtLink>
        </div>
      </article>

      <article class="px-card">
        <div class="px-section-head">
          <div>
            <p class="px-eyebrow">CHANNELS</p>
            <h2>渠道表现</h2>
          </div>
          <span v-if="channels.length" class="px-tag">实时数据</span>
        </div>
        <div class="px-data-table">
          <AppSkeleton v-if="!ready" variant="lines" :lines="4" height="44px" gap="10px" lastWidth="100%" />
          <template v-else>
            <article v-for="channel in channels" :key="channel.name" class="px-data-row channel-row">
              <strong>{{ channel.name }}</strong>
              <span>点击 {{ formatNum(channel.clicks) }}</span>
              <span>注册 {{ formatNum(channel.registered) }}</span>
              <img class="qr-thumb" :src="apiAssetUrl(channel.qr_code_url)" :alt="`${channel.name} 二维码`" />
            </article>
            <div v-if="channels.length === 0" class="px-empty">
              <strong>暂无渠道数据</strong>
              <span>复制邀请链接并投放到不同渠道后，这里会展示各渠道的点击与注册转化。</span>
            </div>
          </template>
        </div>
      </article>
    </section>

    <section class="px-grid-3">
      <article v-for="item in playbooks" :key="item.title" class="px-card">
        <p class="px-eyebrow">{{ item.eyebrow }}</p>
        <h2>{{ item.title }}</h2>
        <p class="px-muted">{{ item.text }}</p>
      </article>
    </section>
  </AppAgentShell>
</template>

<script setup lang="ts">
definePageMeta({ middleware: ['auth'] })

const { apiFetch, baseURL } = useApiClient()
const { notifySuccess, notifyWarning } = useAppFeedback()
const invite = ref<any>({})
const loading = ref(false)
const ready = ref(false) // 首屏数据是否就绪（仅首次显示骨架，刷新时保留内容）

const channels = computed<any[]>(() => Array.isArray(invite.value.channels) ? invite.value.channels : [])

function formatNum(value: number | string) {
  return (Number(value) || 0).toLocaleString('zh-CN', { maximumFractionDigits: 0 })
}

const playbooks = [
  { eyebrow: 'WECHAT', title: '私域转介绍', text: '适合老客户复购和朋友圈展示。' },
  { eyebrow: 'LANDING', title: '代理落地页', text: '适合投放或本地行业客户访问。' },
  { eyebrow: 'QRCODE', title: '渠道二维码', text: '每个渠道都有专属二维码，方便线下海报和社群分发。' }
]

onMounted(load)

async function load() {
  loading.value = true
  try {
    const response = await apiFetch<any>('/api/affiliate/invites')
    invite.value = response.data || {}
  } finally {
    loading.value = false
    ready.value = true
  }
}

async function refresh() {
  await load()
  notifySuccess('邀请信息已刷新')
}

async function copyInvite() {
  if (!process.client || !invite.value.invite_url) {
    notifyWarning('邀请链接暂不可用')
    return
  }
  await navigator.clipboard?.writeText(invite.value.invite_url)
  notifySuccess('邀请链接已复制')
}

function apiAssetUrl(url: string) {
  if (!url) return ''
  if (/^(https?:|data:|blob:)/.test(url)) return url
  if (url.startsWith('/api/')) return `${baseURL}${url}`
  return url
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

/* 邀请码是页面核心数字：加大加重 + 等宽数字 */
.px-dark-card h2 {
  font-size: 26px;
  font-weight: 800;
  font-variant-numeric: tabular-nums;
}

.channel-row {
  grid-template-columns: minmax(0, 1fr) 100px 100px 58px;
  align-items: center;
}

.qr-thumb {
  width: 44px;
  height: 44px;
  border-radius: 12px;
  background: #fff;
  border: 1px solid var(--ds-border);
}

@media (max-width: 900px) {
  .channel-row {
    grid-template-columns: 1fr;
  }
}
</style>
