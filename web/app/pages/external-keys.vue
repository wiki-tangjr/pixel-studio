<template>
  <PixelShell
    :logo="siteLogo"
    :nav-items="userNavItems"
    :note="userShellNote"
    subtitle="外部密钥"
    title="像素群岛"
    variant="user"
  >
    <section class="px-page-head">
      <div>
        <p class="px-eyebrow">EXTERNAL API KEYS</p>
        <h1>独立 API 密钥绑定</h1>
        <p>绑定外部接口密钥后独立计费，本站只负责调用与记录，不与本站余额合并。</p>
      </div>
      <div class="px-actions">
        <NuxtLink class="px-btn-ghost" to="/account">用户中心</NuxtLink>
        <NuxtLink class="px-btn-secondary" to="/workspace">工作台</NuxtLink>
      </div>
    </section>

    <section class="keys-grid">
      <article class="px-dark-card mode-card">
        <p class="px-eyebrow">SEPARATED BALANCE</p>
        <h2>外部密钥独立计费</h2>
        <p>外部接口额度不足时，会提示前往对应中转站充值；本站余额不与外部余额合并。</p>
      </article>

      <article class="px-card">
        <div class="px-section-head">
          <div>
            <p class="px-eyebrow">BIND KEY</p>
            <h2>绑定新密钥</h2>
          </div>
          <button class="px-btn-secondary" :disabled="saving" @click="save">
            {{ saving ? '保存中' : '保存密钥' }}
          </button>
        </div>
        <div class="px-form-stack">
          <input v-model="form.name" class="px-field" placeholder="密钥名称" aria-label="密钥名称" />
          <input v-model="form.base_url" class="px-field" placeholder="接口地址，例如 https://api.example.cn/v1" aria-label="接口地址" />
          <div class="key-field">
            <input
              v-model="form.api_key"
              class="px-field"
              placeholder="API Key"
              aria-label="API Key"
              :type="showKey ? 'text' : 'password'"
            />
            <button
              type="button"
              class="key-field__toggle"
              :aria-label="showKey ? '隐藏 API Key' : '显示 API Key'"
              :title="showKey ? '隐藏 API Key' : '显示 API Key'"
              @click="showKey = !showKey"
            >
              <EyeOff v-if="showKey" :size="16" aria-hidden="true" />
              <Eye v-else :size="16" aria-hidden="true" />
            </button>
          </div>
          <p class="px-muted">{{ statusText }}</p>
        </div>
      </article>
    </section>

    <section class="px-card">
      <div class="px-section-head">
        <div>
          <p class="px-eyebrow">KEY LIST</p>
          <h2>已绑定密钥</h2>
        </div>
      </div>
      <div class="key-list">
        <article v-for="item in keys" :key="item.id" class="key-row">
          <strong>{{ item.name }}</strong>
          <span>{{ item.masked_key }}</span>
          <span class="key-status" :class="keyStatusClass(item.status)">{{ keyStatusLabel(item.status) }}</span>
          <button class="px-btn-ghost mini" :disabled="checkingId === item.id" @click="check(item.id)">
            {{ checkingId === item.id ? '检测中' : '检测' }}
          </button>
          <button class="danger-btn" @click="remove(item.id)">删除</button>
        </article>
        <p v-if="keys.length === 0" class="px-muted">暂无绑定密钥。</p>
      </div>
    </section>
  </PixelShell>
</template>

<script setup lang="ts">
import { Eye, EyeOff } from 'lucide-vue-next'
import { userNavItems, userShellNote } from '../utils/pixelNav'

definePageMeta({ middleware: ['auth'] })

const { apiFetch } = useApiClient()
const { confirmAction, notifySuccess, notifyWarning } = useAppFeedback()
const siteLogo = '/brand/pixel-islands-logo.svg'
const keys = ref<any[]>([])
const statusText = ref('密钥只在保存时提交，页面列表仅显示脱敏结果。')
const saving = ref(false)
const showKey = ref(false)
const checkingId = ref<number | null>(null)
const form = reactive({ provider: 'external-gateway', name: '', base_url: '', api_key: '' })

onMounted(load)

async function load() {
  const response = await apiFetch<any>('/api/me/external-keys')
  keys.value = response.data || []
}

async function save() {
  if (!form.name.trim() || !form.base_url.trim() || !form.api_key.trim()) {
    notifyWarning('请补全密钥信息', '名称、接口地址和 API Key 都需要填写。')
    return
  }

  saving.value = true
  try {
    await apiFetch('/api/me/external-keys', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: form })
    statusText.value = '密钥已保存。'
    notifySuccess('密钥已保存')
    form.api_key = ''
    await load()
  } finally {
    saving.value = false
  }
}

async function check(id: number) {
  checkingId.value = id
  try {
    await apiFetch(`/api/me/external-keys/${id}/check`, { method: 'POST' })
    statusText.value = '密钥检测通过，当前接口可用于独立余额模式调用。'
    notifySuccess('密钥检测通过')
    await load()
  } finally {
    checkingId.value = null
  }
}

async function remove(id: number) {
  const ok = await confirmAction({
    title: '删除密钥',
    message: '删除后工作台将不能继续使用该外部接口。',
    confirmText: '删除',
    tone: 'danger'
  })
  if (!ok) return
  await apiFetch(`/api/me/external-keys/${id}`, { method: 'DELETE' })
  notifySuccess('密钥已删除')
  await load()
}

// 密钥状态来自后端原始英文值（unchecked / checked / active 等），对终端用户做中文化展示
function keyStatusLabel(value: string) {
  return ({
    unchecked: '待检测',
    checked: '已检测',
    active: '可用',
    valid: '可用',
    invalid: '不可用',
    error: '检测失败',
    disabled: '已停用'
  } as Record<string, string>)[value] || value || '待检测'
}
function keyStatusClass(value: string) {
  if (value === 'active' || value === 'valid' || value === 'checked') return 'ok'
  if (value === 'invalid' || value === 'error' || value === 'disabled') return 'err'
  return 'pending'
}
</script>

<style scoped>
/* 页头收敛：与 billing/orders 的 22px 级页头一致（全局层是大海报字号，此处用 !important 压制） */
.px-page-head h1 {
  font-size: 22px !important;
  font-weight: 760 !important;
  line-height: 1.15 !important;
  letter-spacing: 0 !important;
}

/* 金色降为点缀：次级按钮从金底改为边框态 */
.px-btn-secondary {
  border: 1px solid var(--ds-border) !important;
  background: transparent !important;
  color: var(--ds-text) !important;
}
.px-btn-secondary:hover:not(:disabled) { background: var(--ds-surface-2) !important; }

.key-field {
  position: relative;
  display: flex;
}

.key-field .px-field {
  width: 100%;
  padding-right: 44px;
}

.key-field__toggle {
  position: absolute;
  right: 12px;
  top: 50%;
  transform: translateY(-50%);
  display: inline-flex;
  align-items: center;
  justify-content: center;
  border: 0;
  background: transparent;
  color: var(--ds-muted);
  cursor: pointer;
  padding: 0;
  transition: color var(--ds-motion) var(--ds-ease);
}

.key-field__toggle:hover {
  color: var(--ds-heading);
}

.keys-grid {
  display: grid;
  grid-template-columns: minmax(0, 0.9fr) minmax(0, 1.1fr);
  gap: 18px;
}

.mode-card {
  min-height: 0;
  display: grid;
  align-content: center;
}

.mode-card h2 {
  font-size: 22px;
}

.key-list {
  display: grid;
  gap: 10px;
}

.key-row {
  display: grid;
  grid-template-columns: minmax(0, 1fr) 180px 110px 82px 82px;
  gap: 10px;
  align-items: center;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-card);
  background: var(--ds-surface-alpha);
  padding: 14px;
  transition: background var(--ds-motion-fast) var(--ds-ease);
}

.key-row:hover {
  background: var(--ds-bg-soft);
}

.key-row strong {
  color: var(--ds-heading);
}

.key-row span {
  color: var(--ds-muted);
  font-weight: 850;
}

.key-status {
  justify-self: start;
  padding: 3px 10px;
  border-radius: 999px;
  font-size: 12px;
  font-weight: 700 !important;
}

.key-status.ok {
  background: var(--ds-success-soft);
  color: var(--ds-success) !important;
}

.key-status.err {
  background: var(--ds-danger-soft);
  color: var(--ds-danger) !important;
}

.key-status.pending {
  background: var(--ds-surface-2);
  color: var(--ds-muted) !important;
}

.mini,
.danger-btn {
  min-height: 38px;
  border-radius: var(--ds-radius-control);
  padding: 0 10px;
  border: 0;
  font-size: 12px;
  font-weight: 900;
  cursor: pointer;
}

.danger-btn {
  background: var(--ds-danger-soft);
  color: var(--ds-danger);
}

@media (max-width: 1000px) {
  .keys-grid,
  .key-row {
    grid-template-columns: 1fr;
  }
}
</style>
