<template>
  <AppTopbar
      eyebrow="后台配置"
      title="模型路由配置"
      subtitle="统一管理图片、文本和视频模型通道，按权重、能力和启停状态分配请求。"
    >
      <NuxtLink class="nav-btn" to="/">首页</NuxtLink>
      <NuxtLink class="nav-btn" to="/workspace">工作台</NuxtLink>
      <NuxtLink class="nav-btn" to="/admin/operations">运营设置</NuxtLink>
      <button class="save-btn" :disabled="saving" @click="saveRouting">
        {{ saving ? '保存中' : '保存当前配置' }}
      </button>
      <button class="danger-btn" @click="logout">退出登录</button>
    </AppTopbar>

    <section class="panel">
      <p class="panel-title">路由策略</p>
      <select v-model="routing.strategy" class="field">
        <option value="weighted">智能权重调度</option>
        <option value="round_robin">轮询调度</option>
        <option value="priority">优先级调度</option>
      </select>
      <div class="toolbar">
        <button class="secondary-btn" @click="addBackend">新增服务节点</button>
        <button class="secondary-btn" :disabled="previewing" @click="refreshPreview">
          {{ previewing ? '刷新中' : '刷新策略预览' }}
        </button>
      </div>
    </section>

    <section class="backend-grid">
      <article v-for="backend in routing.backends" :key="backend.id" class="panel">
        <p class="panel-title">{{ backend.name }}</p>
        <div class="field-grid">
          <label class="field-block">
            <span>节点标识</span>
            <input v-model="backend.id" class="field" placeholder="例如：image-primary" />
          </label>
          <label class="field-block">
            <span>节点名称</span>
            <input v-model="backend.name" class="field" placeholder="例如：图片主通道" />
          </label>
          <label class="field-block">
            <span>接口类型</span>
            <select v-model="backend.backend_type" class="field">
              <option value="openai-compatible">兼容 OpenAI 协议</option>
              <option value="custom-http">自定义 HTTP 网关</option>
              <option value="domestic-model-gateway">国内模型网关</option>
              <option value="video-model-gateway">视频模型网关</option>
            </select>
          </label>
          <label class="field-block">
            <span>模型能力</span>
            <input v-model="backend.capability" class="field" placeholder="图片生成 / 文本辅助 / 视频生成" />
          </label>
          <label class="field-block">
            <span>接口地址</span>
            <input v-model="backend.base_url" class="field" placeholder="https://api.example.cn/v1" />
          </label>
          <label class="field-block">
            <span>模型编码</span>
            <input v-model="backend.model_code" class="field" placeholder="后台供应商模型编码" />
          </label>
          <label class="field-block">
            <span>接口密钥</span>
            <input v-model="backend.api_key" class="field" type="password" placeholder="留空或保留脱敏值" />
          </label>
          <label class="field-block">
            <span>权重</span>
            <input v-model.number="backend.weight" class="field" type="number" min="0" placeholder="权重越高命中越多" />
          </label>
          <label class="field-block">
            <span>超时秒数</span>
            <input v-model.number="backend.timeout_seconds" class="field" type="number" min="0" placeholder="例如：60" />
          </label>
          <label class="field-block">
            <span>重试次数</span>
            <input v-model.number="backend.retry_count" class="field" type="number" min="0" placeholder="例如：1" />
          </label>
        </div>

        <div class="toggle-row">
          <label><input v-model="backend.enabled" type="checkbox" /> 启用</label>
          <label><input v-model="backend.supports_text" type="checkbox" /> 文本</label>
          <label><input v-model="backend.supports_image" type="checkbox" /> 图片</label>
          <button class="danger-btn" @click="removeBackend(backend.id)">删除节点</button>
        </div>
      </article>
    </section>

    <section class="status-grid">
      <article class="panel status-card">
        <p class="panel-title">图片调度节点</p>
        <strong>{{ previewData.image_generate?.backend_name || '未命中' }}</strong>
        <span>{{ previewData.image_generate?.backend_name ? '服务可用，接口地址已由后台托管。' : '请启用图片服务节点。' }}</span>
      </article>
      <article class="panel status-card">
        <p class="panel-title">文本调度节点</p>
        <strong>{{ previewData.text_assist?.backend_name || '未命中' }}</strong>
        <span>{{ previewData.text_assist?.backend_name ? '服务可用，接口地址已由后台托管。' : '请启用文本服务节点。' }}</span>
      </article>
      <article class="panel status-card">
        <p class="panel-title">路由策略</p>
        <strong>{{ strategyLabel(routing.strategy) }}</strong>
        <span>当前节积分：{{ routing.backends.length }}</span>
      </article>
    </section>

    <section class="panel status-panel">
      <p class="panel-title">路由状态</p>
      <div class="status-copy">
        <span>{{ statusText }}</span>
        <strong>图片：{{ previewData.image_generate?.backend_name || '未命中' }}</strong>
        <strong>文本：{{ previewData.text_assist?.backend_name || '未命中' }}</strong>
      </div>
    </section>
</template>

<script setup lang="ts">
definePageMeta({
  layout: 'admin',
  middleware: ['admin'],
  subtitle: '统一管理图片、文本和视频模型通道，按权重、能力和启停状态分配请求。'
})

import { useApiClient } from '../../../composables/useApiClient'
import { useAuthToken } from '../../../composables/useAuthToken'

const router = useRouter()
const { apiFetch } = useApiClient()
const { clearToken } = useAuthToken()
const { confirmAction, notifySuccess, notifyWarning } = useAppFeedback()

const routing = reactive<any>({
  strategy: 'weighted',
  backends: []
})

const statusText = ref('路由策略加载后会自动预览当前图片和文本任务命中的服务节点。')
const saving = ref(false)
const previewing = ref(false)
const previewData = reactive<any>({
  image_generate: null,
  text_assist: null
})

onMounted(async () => {
  await loadRouting()
  await loadPreview()
})

async function loadRouting() {
  const response = await apiFetch<any>('/api/admin/settings/model-routing')
  const value = response.data
  if (!value) return
  routing.strategy = value.strategy
  routing.backends = Array.isArray(value.backends) ? JSON.parse(JSON.stringify(value.backends)) : []
}

async function saveRouting() {
  const invalid = routing.backends.some((backend: any) => !backend.id || !backend.name)
  if (invalid) {
    notifyWarning('请补全节点标识和名称')
    return
  }

  saving.value = true
  try {
    const response = await apiFetch<any>('/api/admin/settings/model-routing', {
      method: 'PUT',
      headers: {
        'Content-Type': 'application/json'
      },
      body: routing
    })

    statusText.value = response.data ? '模型路由配置已保存，新的权重和通道状态已生效。' : '模型路由配置已提交。'
    notifySuccess('模型路由已保存')
    await loadRouting()
    await loadPreview()
  } finally {
    saving.value = false
  }
}

async function loadPreview() {
  previewing.value = true
  try {
    const response = await apiFetch<any>('/api/admin/settings/model-routing/preview')
    statusText.value = '路由策略预览已刷新。'
    previewData.image_generate = response.data?.image_generate || null
    previewData.text_assist = response.data?.text_assist || null
  } finally {
    previewing.value = false
  }
}

async function refreshPreview() {
  await loadPreview()
  notifySuccess('策略预览已刷新')
}

function addBackend() {
  routing.backends.push({
    id: `service-node-${Date.now()}`,
    name: '备用图像服务节点',
    backend_type: 'openai-compatible',
    capability: 'image_generate',
    base_url: '',
    model_code: '',
    api_key: '',
    enabled: true,
    weight: 10,
    timeout_seconds: 60,
    retry_count: 1,
    supports_text: false,
    supports_image: true
  })
  notifySuccess('已新增服务节点')
}

async function removeBackend(id: string) {
  const ok = await confirmAction({
    title: '删除服务节点',
    message: '删除后该节点将不再参与模型调度。',
    confirmText: '删除',
    tone: 'danger'
  })
  if (!ok) return
  routing.backends = routing.backends.filter((item: any) => item.id !== id)
  notifySuccess('服务节点已删除')
}

function strategyLabel(value: string) {
  const labels: Record<string, string> = {
    weighted: '智能权重调度',
    round_robin: '轮询调度',
    priority: '优先级调度'
  }
  return labels[value] || '智能调度'
}

async function logout() {
  const ok = await confirmAction({
    title: '退出登录',
    message: '确认退出管理员后台吗？',
    confirmText: '退出'
  })
  if (!ok) return
  await apiFetch('/api/auth/logout', { method: 'POST' })
  clearToken()
  await router.push('/login')
}
</script>

<style scoped>
.admin-shell {
  min-height: 100vh;
  padding: 24px;
  background: var(--ds-bg);
  color: var(--ds-text);
  display: grid;
  gap: 16px;
}

.panel {
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-card);
  background: var(--ds-surface);
  box-shadow: var(--ds-shadow);
}

.panel {
  padding: 18px;
}

.nav-links {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
  margin-top: 16px;
}

.nav-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-height: 38px;
  border-radius: var(--ds-radius-control);
  border: 1px solid var(--ds-border);
  padding: 0 14px;
  text-decoration: none;
  font-weight: 760;
  background: var(--ds-surface-2);
  color: var(--ds-heading);
}

.panel-title {
  margin: 0 0 14px;
  color: var(--ds-heading);
  font-size: 15px;
  font-weight: 820;
}

.backend-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 14px;
}

.status-grid {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 14px;
}

.status-card strong {
  display: block;
  font-size: 20px;
  line-height: 1.2;
  color: var(--ds-heading);
}

.status-card span {
  display: block;
  margin-top: 10px;
  color: var(--ds-muted);
  line-height: 1.6;
  word-break: break-word;
}

.field-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 12px;
}

.field-block {
  display: grid;
  gap: 7px;
}

.field-block span {
  color: var(--ds-muted);
  font-size: 12px;
  font-weight: 760;
}

.field {
  width: 100%;
  box-sizing: border-box;
  min-height: 40px;
  border-radius: var(--ds-radius-control);
  border: 1px solid var(--ds-border);
  padding: 0 14px;
  background: var(--ds-surface);
  color: var(--ds-heading);
}

.toolbar {
  display: flex;
  flex-wrap: wrap;
  gap: 12px;
  margin-top: 14px;
}

.toggle-row {
  display: flex;
  flex-wrap: wrap;
  gap: 14px;
  margin-top: 14px;
  color: var(--ds-text);
}

.toggle-row label {
  min-height: 34px;
  display: inline-flex;
  align-items: center;
  gap: 8px;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-control);
  padding: 0 10px;
  background: var(--ds-surface-2);
  font-size: 13px;
  font-weight: 700;
}

.toggle-row input {
  accent-color: var(--ds-accent);
}

.save-btn {
  min-height: 38px;
  border-radius: var(--ds-radius-control);
  border: 0;
  padding: 0 16px;
  font-weight: 760;
  cursor: pointer;
  background: var(--ds-primary);
  color: var(--ds-primary-text);
}

.secondary-btn,
.danger-btn {
  min-height: 38px;
  border-radius: var(--ds-radius-control);
  border: 1px solid transparent;
  padding: 0 14px;
  font-weight: 760;
  cursor: pointer;
}

.secondary-btn {
  border-color: var(--ds-border);
  background: var(--ds-surface-2);
  color: var(--ds-heading);
}

.danger-btn {
  background: var(--ds-danger-soft);
  color: var(--ds-danger);
}

.status-copy {
  display: flex;
  flex-wrap: wrap;
  gap: 12px;
  align-items: center;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-control);
  padding: 14px;
  background: var(--ds-surface-2);
  color: var(--ds-muted);
  line-height: 1.7;
}

.status-copy strong {
  color: var(--ds-heading);
}

@media (max-width: 1100px) {
  .status-grid,
  .backend-grid,
  .field-grid {
    grid-template-columns: 1fr;
  }
}
</style>
