<template>
  <AppTopbar eyebrow="INDUSTRY DATA" title="行业运营数据" subtitle="按行业查看生成量、积分消耗、转化入口和代理商可见范围，用于后续做真实数据大盘。">
      <NuxtLink class="nav-btn" to="/admin">配置中心</NuxtLink>
      <NuxtLink class="nav-btn" to="/admin/industry-scenes">行业配置</NuxtLink>
      <NuxtLink class="nav-btn" to="/admin/dashboard">数据大盘</NuxtLink>
      <button class="primary-btn" :disabled="loading" @click="refresh">{{ loading ? '刷新中' : '刷新' }}</button>
    </AppTopbar>

    <section class="metric-grid">
      <article v-for="item in metrics" :key="item.label" class="metric-card" :class="{ dark: item.dark }">
        <span>{{ item.label }}</span>
        <strong>{{ formatNum(item.value) }}</strong>
        <p>{{ item.copy }}</p>
      </article>
    </section>

    <section class="scene-note">
      <Info :size="16" :stroke-width="2" aria-hidden="true" />
      <p>分行业的生成量、消耗和转化数据看板尚未接入，需后端按行业维度埋点后开放。下面是六大行业的场景目录，可直接进入对应策略配置。</p>
    </section>

    <section class="scene-table">
      <article v-for="scene in scenes" :key="scene.code" class="scene-row">
        <img :src="scene.heroImage" :alt="scene.label" />
        <div class="scene-meta">
          <strong>{{ scene.label }}</strong>
          <span>{{ (scene.services || []).slice(0, 3).join('、') }}</span>
        </div>
        <NuxtLink class="ghost-link" :to="`/admin/prompt-strategy?scene=${scene.code}`">调策略</NuxtLink>
      </article>
    </section>
</template>

<script setup lang="ts">
import { Info } from 'lucide-vue-next'
import { studioScenes } from '../../../utils/studioCatalog'

definePageMeta({ layout: 'admin', middleware: ['admin'], subtitle: '按行业查看生成量、积分消耗、转化入口和代理商可见范围，用于后续做真实数据大盘。' })

const { apiFetch } = useApiClient()
const { notifySuccess } = useAppFeedback()
const dashboard = ref<any>({ overview: {} })
const loading = ref(false)
const scenes = studioScenes

const metrics = computed(() => {
  const overview = dashboard.value.overview || {}
  return [
    { label: '总任务', value: overview.tasks ?? 0, copy: '全部行业生成与处理任务。', dark: true },
    { label: '成功任务', value: overview.succeeded_tasks ?? 0, copy: '本地预览任务和真实任务都会进入统计。', dark: false },
    { label: '充值订单', value: overview.recharge_orders ?? 0, copy: '用于观察行业转化后的付费情况。', dark: false },
    { label: '代理商', value: overview.agents ?? 0, copy: '代理渠道带来的行业客户。', dark: false }
  ]
})

function formatNum(value: number) {
  return (Number(value) || 0).toLocaleString('zh-CN')
}

onMounted(load)

async function load() {
  loading.value = true
  try {
    const response = await apiFetch<any>('/api/admin/dashboard')
    dashboard.value = response.data || dashboard.value
  } finally {
    loading.value = false
  }
}

async function refresh() {
  await load()
  notifySuccess('行业数据已刷新')
}
</script>

<style scoped>
.analytics-shell {
  min-height: 100vh;
  padding: 28px;
  display: grid;
  gap: 16px;
  background: var(--ds-bg);
}

.metric-grid {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 18px;
}

.metric-card,
.scene-table {
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-card);
  background: var(--ds-surface);
  box-shadow: var(--ds-shadow);
}

.metric-card {
  min-height: 210px;
  display: grid;
  align-content: space-between;
  padding: 26px;
}

.metric-card.dark {
  background: var(--ds-primary);
  border-color: transparent;
}

.metric-card span {
  color: var(--ds-accent-strong);
  font-size: 11px;
  letter-spacing: 0.12em;
  text-transform: uppercase;
  font-weight: 820;
}

.metric-card.dark span {
  color: color-mix(in srgb, var(--ds-primary-text) 70%, transparent);
}

.metric-card strong {
  color: var(--ds-heading);
  font-size: 42px;
  font-variant-numeric: tabular-nums;
}

.metric-card.dark strong {
  color: var(--ds-primary-text);
}

.metric-card p {
  color: var(--ds-muted);
  line-height: 1.7;
}

.metric-card.dark p {
  color: color-mix(in srgb, var(--ds-primary-text) 74%, transparent);
}

.scene-note {
  display: flex;
  align-items: flex-start;
  gap: 10px;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-control);
  background: var(--ds-surface-2);
  padding: 12px 14px;
  color: var(--ds-accent-strong);
}

.scene-note p {
  margin: 0;
  color: var(--ds-muted);
  font-size: 13px;
  line-height: 1.6;
}

.scene-table {
  display: grid;
  gap: 10px;
  padding: 18px;
}

.scene-row {
  display: grid;
  grid-template-columns: 90px minmax(0, 1fr) auto;
  gap: 14px;
  align-items: center;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-control);
  background: var(--ds-surface-2);
  padding: 12px;
}

.scene-row img {
  width: 90px;
  height: 64px;
  border-radius: var(--ds-radius-control);
  object-fit: cover;
}

.scene-meta {
  display: grid;
  gap: 4px;
  min-width: 0;
}

.scene-meta strong {
  color: var(--ds-heading);
}

.scene-meta span {
  color: var(--ds-muted);
  font-size: 13px;
  font-weight: 700;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.primary-btn,
.nav-btn,
.ghost-link {
  min-height: 38px;
  border-radius: var(--ds-radius-control);
  padding: 0 14px;
  border: 1px solid transparent;
  text-decoration: none;
  font-weight: 760;
  display: inline-flex;
  align-items: center;
  justify-content: center;
}

.primary-btn {
  background: var(--ds-primary);
  color: var(--ds-primary-text);
}

.nav-btn,
.ghost-link {
  border-color: var(--ds-border);
  background: var(--ds-surface-2);
  color: var(--ds-heading);
}

@media (max-width: 1100px) {
  .metric-grid,
  .scene-row {
    grid-template-columns: 1fr;
  }
}
</style>
