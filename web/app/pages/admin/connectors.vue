<template>
  <PixelShell
    :logo="siteLogo"
    :nav-items="adminNavItems"
    :note="adminShellNote"
    brand-to="/admin"
    subtitle="连接器管理"
    title="像素工坊"
    variant="admin"
  >
    <section class="px-page-head">
      <div>
        <p class="px-eyebrow">CONNECTORS</p>
        <h1>外部工具连接器</h1>
        <p>管理模型、支付、存储、邮件和分析连接器。测试只跑沙箱，不触发真实服务。</p>
      </div>
      <div class="px-actions">
        <button class="px-btn-secondary" type="button" @click="load">
          <RefreshCw :size="16" :stroke-width="2" />
          刷新
        </button>
      </div>
    </section>

    <section class="connector-grid">
      <!-- 首屏加载骨架 -->
      <template v-if="!ready">
        <AppSkeleton v-for="n in 6" :key="`sk-${n}`" height="260px" radius="16px" />
      </template>
      <template v-else>
        <article v-for="item in connectors" :key="item.id" class="px-card connector-card">
          <header>
            <span class="connector-icon">
              <component :is="resolveIcon(item.icon)" :size="20" :stroke-width="1.9" />
            </span>
            <span class="px-tag">{{ item.status }}</span>
          </header>
          <div>
            <p class="px-eyebrow">{{ item.category }}</p>
            <h2>{{ item.name }}</h2>
            <p>{{ item.description }}</p>
          </div>
          <div class="connector-keys">
            <span v-for="key in item.required_keys" :key="key">{{ key }}</span>
          </div>
          <footer>
            <small>{{ item.last_result || '待测试' }}</small>
            <div class="connector-actions">
              <button class="px-btn-secondary" type="button" :disabled="actingId === item.id" @click="testConnector(item)">
                <LoaderCircle v-if="actingId === item.id" :size="15" :stroke-width="2" class="btn-icon--spin" />
                <PlugZap v-else :size="15" :stroke-width="2" />
                测试
              </button>
              <button class="px-btn-ghost" type="button" @click="toggleConnector(item)">
                {{ item.enabled ? '停用' : '启用' }}
              </button>
            </div>
          </footer>
        </article>
      </template>
    </section>
  </PixelShell>
</template>

<script setup lang="ts">
import type { Component } from 'vue'
import { ChartNoAxesCombined, Cpu, CreditCard, Database, LoaderCircle, Mail, PlugZap, RefreshCw } from 'lucide-vue-next'
import { adminNavItems, adminShellNote } from '../../utils/pixelNav'

definePageMeta({ middleware: ['admin'] })

type ApiResponse<T> = { data: T }
type Connector = {
  id: string
  name: string
  category: string
  description: string
  icon: string
  status: string
  enabled: boolean
  required_keys: string[]
  last_result?: string
}

const siteLogo = '/brand/pixel-workshop-logo.svg'
const { apiFetch } = useApiClient()
const { notifySuccess, notifyError } = useAppFeedback()
const connectors = ref<Connector[]>([])
const actingId = ref('')
const ready = ref(false) // 首屏数据是否就绪（仅首次显示骨架）
const iconMap: Record<string, Component> = { ChartNoAxesCombined, Cpu, CreditCard, Database, Mail }

function resolveIcon(name: string) {
  return iconMap[name] || PlugZap
}

async function load() {
  try {
    const res = await apiFetch<ApiResponse<Connector[]>>('/api/admin/connectors', { toast: false })
    connectors.value = res.data
  } catch (error: any) {
    notifyError('连接器加载失败', error?.data?.message || '请稍后重试。')
  } finally {
    ready.value = true
  }
}

async function testConnector(item: Connector) {
  actingId.value = item.id
  try {
    const res = await apiFetch<ApiResponse<Connector>>(`/api/admin/connectors/${item.id}/test`, { method: 'POST' })
    Object.assign(item, res.data)
    notifySuccess('测试完成', `${item.name}：${res.data.last_result}`)
  } finally {
    actingId.value = ''
  }
}

async function toggleConnector(item: Connector) {
  const action = item.enabled ? 'disable' : 'enable'
  const res = await apiFetch<ApiResponse<Connector>>(`/api/admin/connectors/${item.id}/${action}`, { method: 'POST' })
  Object.assign(item, res.data)
  notifySuccess(item.enabled ? '已启用' : '已停用', item.name)
}

onMounted(load)
</script>

<style scoped>
.connector-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 14px;
}

.connector-card {
  display: grid;
  align-content: space-between;
  gap: 18px;
  padding: 18px;
}

.connector-card header,
.connector-card footer {
  display: flex;
  justify-content: space-between;
  gap: 12px;
  align-items: center;
}

.connector-icon {
  width: 42px;
  height: 42px;
  display: grid;
  place-items: center;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-control);
  background: var(--ds-accent-soft);
  color: var(--ds-accent-strong);
}

.connector-card h2 {
  margin: 0;
  color: var(--ds-heading);
}

.connector-card p:not(.px-eyebrow) {
  margin: 8px 0 0;
  color: var(--ds-muted);
  line-height: 1.65;
}

.connector-keys,
.connector-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.connector-keys span {
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-control);
  padding: 5px 8px;
  color: var(--ds-muted);
  font-size: 12px;
  font-weight: 720;
}

.connector-card small {
  color: var(--ds-muted);
  font-weight: 720;
}
</style>
