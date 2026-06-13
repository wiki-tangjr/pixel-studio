<template>
  <PixelShell
    :logo="siteLogo"
    :nav-items="userNavItems"
    :note="userShellNote"
    subtitle="客户端下载"
    :title="siteTitle"
    variant="user"
  >
    <section class="px-page-head">
      <div>
        <p class="px-eyebrow">DESKTOP HELPER</p>
        <h1>桌面助手与浏览器插件</h1>
        <p>预留本地素材拖拽、批量上传、任务提醒和网页素材收藏能力。正式版客户端上线后将在此提供下载。</p>
      </div>
      <div class="px-actions">
        <button class="px-btn-secondary" type="button" @click="load">
          <RefreshCw :size="16" :stroke-width="2" />
          刷新版本
        </button>
      </div>
    </section>

    <section class="client-grid">
      <article v-for="release in releases" :key="release.id" class="px-card client-card">
        <span class="client-icon">
          <MonitorDown :size="22" :stroke-width="1.9" />
        </span>
        <p class="px-eyebrow">{{ release.version }}</p>
        <h2>{{ release.platform }}</h2>
        <p>{{ release.description }}</p>
        <ul>
          <li v-for="note in release.notes" :key="note">{{ note }}</li>
        </ul>
        <button class="px-btn-secondary" type="button" disabled>
          {{ release.status }}
        </button>
      </article>
    </section>
  </PixelShell>
</template>

<script setup lang="ts">
import { MonitorDown, RefreshCw } from 'lucide-vue-next'
import { userNavItems, userShellNote } from '../utils/pixelNav'

type ApiResponse<T> = { data: T }
type Release = {
  id: string
  platform: string
  version: string
  status: string
  description: string
  notes: string[]
}

const siteTitle = '像素群岛'
const siteLogo = '/brand/pixel-islands-logo.svg'
const { apiFetch } = useApiClient()
const { notifyError } = useAppFeedback()
const releases = ref<Release[]>([])

async function load() {
  try {
    const res = await apiFetch<ApiResponse<Release[]>>('/api/client/releases', { toast: false })
    releases.value = res.data
  } catch (error: any) {
    notifyError('版本信息加载失败', error?.data?.message || '请稍后重试。')
  }
}

onMounted(load)
</script>

<style scoped>
.client-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 14px;
}

@media (max-width: 900px) {
  .client-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}

@media (max-width: 560px) {
  .client-grid {
    grid-template-columns: minmax(0, 1fr);
  }
}

.client-card {
  display: grid;
  align-content: start;
  gap: 14px;
  padding: 20px;
}

.client-icon {
  width: 46px;
  height: 46px;
  display: grid;
  place-items: center;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-control);
  background: var(--ds-accent-soft);
  color: var(--ds-accent-strong);
}

.client-card h2 {
  margin: 0;
  color: var(--ds-heading);
}

.client-card p,
.client-card li {
  color: var(--ds-muted);
  line-height: 1.65;
}

.client-card ul {
  margin: 0;
  padding-left: 18px;
}
</style>
