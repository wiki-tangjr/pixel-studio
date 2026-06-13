<template>
  <PixelShell
    :logo="siteLogo"
    :nav-items="userNavItems"
    :note="userShellNote"
    subtitle="个人中心"
    title="像素群岛"
    variant="user"
  >
    <div class="acc">
      <div class="acc-head">
        <div>
          <h1>个人中心</h1>
          <p>管理你的账号信息和安全设置</p>
        </div>
        <div class="acc-wallet">
          <span>钱包余额</span>
          <!-- 余额是点数而非法币，单位不能用后端 currency 字段（CNY）误标 -->
          <strong>{{ formatPoints(wallet.balance) }} 点数</strong>
        </div>
      </div>

      <!-- Tabs -->
      <div class="acc-tabs" role="tablist">
        <button v-for="t in tabs" :key="t.key" type="button" role="tab" :aria-selected="tab === t.key" :class="{ active: tab === t.key }" @click="tab = t.key">
          <component :is="t.icon" :size="15" aria-hidden="true" />{{ t.label }}
        </button>
      </div>

      <!-- 基本信息 -->
      <section v-if="tab === 'profile'" class="acc-pane">
        <div class="acc-avatar">
          <img :src="form.avatar_url || fallbackAvatar" alt="用户头像" @error="onAvatarError" />
          <div>
            <label class="acc-link">更换头像
              <input v-model="form.avatar_url" class="acc-avatar__input" placeholder="粘贴头像图片地址" />
            </label>
            <div class="acc-hint">支持粘贴 JPG、PNG 图片地址</div>
          </div>
        </div>

        <div class="acc-form">
          <div class="acc-row">
            <label class="acc-field">
              <span>昵称</span>
              <input v-model="form.nickname" type="text" />
            </label>
            <label class="acc-field">
              <span>邮箱地址</span>
              <input :value="profile.email || '未绑定'" type="text" readonly class="readonly" />
            </label>
          </div>
          <div class="acc-row">
            <label class="acc-field">
              <span>手机号</span>
              <div class="acc-inline">
                <input :value="profile.mobile || '未绑定'" type="text" readonly class="readonly" />
                <button type="button" class="acc-ghost" @click="notifyInfo('更换手机号', '请在账号安全中完成验证。')">更换</button>
              </div>
            </label>
            <label class="acc-field">
              <span>语言</span>
              <select v-model="form.locale">
                <option value="zh-CN">简体中文</option>
                <option value="en-US">English</option>
              </select>
            </label>
          </div>
          <div class="acc-row">
            <label class="acc-field">
              <span>主题</span>
              <select v-model="form.theme">
                <option value="light">白天模式</option>
                <option value="dark">黑夜模式</option>
                <option value="system">跟随系统</option>
              </select>
            </label>
            <div class="acc-field" />
          </div>
          <label class="acc-field">
            <span>个人简介</span>
            <textarea v-model="form.bio" rows="3" placeholder="介绍你的行业、团队或创作偏好"></textarea>
          </label>
        </div>

        <div class="acc-actions">
          <button class="acc-primary" type="button" :disabled="saving" @click="saveProfile">
            <Check v-if="justSaved" :size="16" aria-hidden="true" />
            {{ saving ? '保存中…' : justSaved ? '已保存' : '保存修改' }}
          </button>
          <button class="acc-ghost" type="button" @click="resetForm">取消</button>
          <span class="acc-status">{{ statusText }}</span>
        </div>
      </section>

      <!-- 账号安全 -->
      <section v-else-if="tab === 'security'" class="acc-pane acc-stack">
        <div v-for="item in securityItems" :key="item.title" class="acc-sec" :class="{ danger: item.danger }">
          <div class="acc-sec__text">
            <AlertTriangle v-if="item.danger" :size="18" class="acc-sec__warn" aria-hidden="true" />
            <div>
              <div class="acc-sec__title">{{ item.title }}</div>
              <div class="acc-sec__desc">{{ item.desc }}</div>
            </div>
          </div>
          <button type="button" class="acc-sec__btn" :class="{ danger: item.danger }" @click="item.handler">{{ item.action }}</button>
        </div>
        <div class="acc-sec">
          <div class="acc-sec__text">
            <Key :size="18" class="acc-sec__warn acc-sec__key" aria-hidden="true" />
            <div>
              <div class="acc-sec__title">API 密钥管理</div>
              <div class="acc-sec__desc">管理平台 API 接入与第三方中转站密钥，可创建、查看和停用</div>
            </div>
          </div>
          <NuxtLink to="/external-keys" class="acc-sec__btn acc-sec__link">前往管理</NuxtLink>
        </div>
      </section>

      <!-- 通知设置 -->
      <section v-else class="acc-pane acc-stack">
        <div class="acc-nhead">
          <span>{{ showAllNotify ? '全部通知设置' : '核心通知' }}</span>
          <button type="button" class="acc-nmore" :aria-expanded="showAllNotify" @click="showAllNotify = !showAllNotify">
            {{ showAllNotify ? '收起细项' : '全部通知设置' }}
            <ChevronDown :size="15" class="acc-nmore__chev" :class="{ open: showAllNotify }" aria-hidden="true" />
          </button>
        </div>
        <div v-for="group in visibleNotifyGroups" :key="group.group" class="acc-ngroup">
          <div class="acc-ngroup__head">{{ group.group }}</div>
          <div class="acc-ngroup__list">
            <div v-for="item in group.items" :key="item.label" class="acc-nrow">
              <div>
                <div class="acc-nrow__label">{{ item.label }}</div>
                <div class="acc-nrow__desc">{{ item.desc }}</div>
              </div>
              <button type="button" role="switch" class="acc-switch" :class="{ on: item.enabled }" :aria-pressed="item.enabled" :aria-checked="item.enabled" :aria-label="item.label" @click="item.enabled = !item.enabled">
                <span />
              </button>
            </div>
          </div>
        </div>
        <button class="acc-primary acc-self-start" type="button" @click="notifySuccess('通知设置已更新')">保存设置</button>
      </section>
    </div>
  </PixelShell>
</template>

<script setup lang="ts">
useHead({ title: '账户设置' })

import { User, Lock, Key, Bell, AlertTriangle, Check, ChevronDown } from 'lucide-vue-next'
import { userNavItems, userShellNote } from '../utils/pixelNav'

definePageMeta({ middleware: ['auth'] })

const { apiFetch } = useApiClient()
const { notifySuccess, notifyWarning, notifyInfo } = useAppFeedback()
const router = useRouter()
const siteLogo = '/brand/pixel-islands-logo.svg'
const fallbackAvatar = '/generated-showcases/thumb/china-brand-ip-character-hero.jpg'

const profile = ref<any>({})
const wallet = ref<any>({ balance: 0, frozen_balance: 0, currency: 'CNY' })
const tab = ref<'profile' | 'security' | 'notifications'>('profile')
const statusText = ref('修改资料后点击保存，新的头像、昵称、语言和主题会同步到当前账号。')
const saving = ref(false)
const justSaved = ref(false)

const tabs = [
  { key: 'profile' as const, label: '基本信息', icon: User },
  { key: 'security' as const, label: '账号安全', icon: Lock },
  { key: 'notifications' as const, label: '通知设置', icon: Bell }
]

const form = reactive({ nickname: '', avatar_url: fallbackAvatar, bio: '', locale: 'zh-CN', theme: 'light' })

const securityItems = [
  { title: '登录密码', desc: '定期修改密码可以提高账号安全性', action: '修改密码', danger: false, handler: () => router.push('/security') },
  { title: '两步验证', desc: '开启两步验证，登录时需要额外验证身份', action: '前往设置', danger: false, handler: () => router.push('/security') },
  { title: '登录设备管理', desc: '查看并管理已登录的设备', action: '查看', danger: false, handler: () => router.push('/security') },
  { title: '账号注销', desc: '永久删除你的账号和所有数据，此操作不可逆', action: '注销账号', danger: true, handler: () => notifyWarning('账号注销', '请联系客服或在账号安全页提交注销申请。') }
]

const showAllNotify = ref(false)

const notifyGroups = reactive([
  { group: '创作通知', items: [
    { label: '生图任务完成', desc: 'AI 生图任务完成时通知', enabled: true, core: true },
    { label: '生图任务失败', desc: 'AI 生图任务失败时通知', enabled: true, core: true }
  ] },
  { group: '账户通知', items: [
    { label: '点数余额不足', desc: '余额低于 100 点数时提醒', enabled: true, core: true },
    { label: '套餐即将到期', desc: '套餐到期前 7 天提醒', enabled: true, core: false },
    { label: '登录提醒', desc: '新设备登录时通知', enabled: false, core: false }
  ] },
  { group: '营销通知', items: [
    { label: '产品更新通知', desc: '新功能和模型上线提醒', enabled: false, core: false },
    { label: '优惠活动通知', desc: '折扣和促销活动提醒', enabled: false, core: false }
  ] }
])

const visibleNotifyGroups = computed(() =>
  notifyGroups
    .map(group => ({ ...group, items: group.items.filter(item => showAllNotify.value || item.core) }))
    .filter(group => group.items.length > 0)
)

function formatPoints(value: number | string) {
  return (Number(value) || 0).toLocaleString('zh-CN', { maximumFractionDigits: 1 })
}
function onAvatarError(e: Event) {
  (e.target as HTMLImageElement).src = fallbackAvatar
}

onMounted(load)

async function load() {
  const [profileResponse, walletResponse] = await Promise.all([
    apiFetch<any>('/api/me/profile'),
    apiFetch<any>('/api/me/wallet')
  ])
  profile.value = profileResponse.data || {}
  wallet.value = walletResponse.data || wallet.value
  resetForm()
}

function resetForm() {
  Object.assign(form, {
    nickname: profile.value.nickname || '',
    avatar_url: profile.value.avatar_url || fallbackAvatar,
    bio: profile.value.bio || '',
    locale: profile.value.locale || 'zh-CN',
    theme: profile.value.theme || 'light'
  })
}

async function saveProfile() {
  if (!form.nickname.trim()) { notifyWarning('请填写昵称', '昵称会显示在工作台和账号中心。'); return }
  saving.value = true
  try {
    const response = await apiFetch<any>('/api/me/profile', { method: 'PUT', headers: { 'Content-Type': 'application/json' }, body: form })
    profile.value = response.data || profile.value
    statusText.value = '资料已保存'
    notifySuccess('资料已保存')
    justSaved.value = true
    setTimeout(() => (justSaved.value = false), 2000)
  } finally {
    saving.value = false
  }
}
</script>

<style scoped>
.acc { max-width: 820px; }

.acc-head { display: flex; align-items: flex-end; justify-content: space-between; gap: 16px; margin-bottom: 22px; }
.acc-head h1 { margin: 0 0 4px; color: var(--ds-heading); font-size: 22px; font-weight: 760; line-height: 1.1; }
.acc-head p { margin: 0; color: var(--ds-muted); font-size: 13px; }
.acc-wallet { text-align: right; }
.acc-wallet span { display: block; color: var(--ds-muted); font-size: 12px; }
.acc-wallet strong { color: var(--ds-heading); font-size: 18px; font-weight: 800; font-variant-numeric: tabular-nums; }

.acc-tabs { display: flex; gap: 2px; border-bottom: 1px solid var(--ds-border); margin-bottom: 24px; flex-wrap: wrap; }
.acc-tabs button {
  position: relative; display: inline-flex; align-items: center; gap: 7px; padding: 10px 16px; border: 0; background: transparent;
  color: var(--ds-muted); font-size: 14px; font-weight: 720; cursor: pointer; transition: color var(--ds-motion) var(--ds-ease);
}
.acc-tabs button::after { content: ''; position: absolute; left: 0; right: 0; bottom: -1px; height: 2px; background: transparent; transition: background var(--ds-motion) var(--ds-ease); }
.acc-tabs button:hover { color: var(--ds-heading); }
.acc-tabs button.active { color: var(--ds-accent-strong); }
.acc-tabs button.active::after { background: var(--ds-accent); }

.acc-pane { display: grid; gap: 22px; }
.acc-stack { gap: 14px; }

/* Avatar */
.acc-avatar { display: flex; align-items: center; gap: 20px; }
.acc-avatar img { width: 76px; height: 76px; border-radius: 999px; object-fit: cover; border: 1px solid var(--ds-border); }
.acc-link { color: var(--ds-accent); font-size: 14px; font-weight: 700; cursor: pointer; display: inline-flex; flex-direction: column; gap: 6px; }
.acc-avatar__input { width: 280px; min-height: 34px; padding: 0 10px; border: 1px solid var(--ds-border); border-radius: var(--ds-radius-control); background: var(--ds-bg-soft); color: var(--ds-text); font-size: 12px; font-weight: 500; outline: 0; }
.acc-hint { color: var(--ds-subtle); font-size: 12px; margin-top: 6px; }

/* Form */
.acc-form { display: grid; gap: 16px; }
.acc-row { display: grid; grid-template-columns: 1fr 1fr; gap: 16px; }
.acc-field { display: grid; gap: 6px; }
.acc-field > span { color: var(--ds-heading); font-size: 13px; font-weight: 600; }
.acc-field input, .acc-field select, .acc-field textarea {
  width: 100%; min-height: 42px; padding: 0 12px; border: 1px solid var(--ds-border); border-radius: var(--ds-radius-control);
  background: var(--ds-bg-soft); color: var(--ds-heading); font: inherit; font-weight: 600; outline: 0;
  transition: border-color var(--ds-motion) var(--ds-ease), box-shadow var(--ds-motion) var(--ds-ease), background var(--ds-motion) var(--ds-ease);
}
.acc-field textarea { min-height: 84px; padding: 10px 12px; line-height: 1.6; resize: vertical; }
.acc-field input:focus, .acc-field select:focus, .acc-field textarea:focus {
  border-color: color-mix(in srgb, var(--ds-accent) 46%, var(--ds-border)); background: var(--ds-surface);
  box-shadow: 0 0 0 4px color-mix(in srgb, var(--ds-accent) 10%, transparent);
}
.acc-field input.readonly { background: var(--ds-surface-2); color: var(--ds-muted); cursor: not-allowed; }
.acc-inline { display: flex; gap: 8px; }
.acc-inline input { flex: 1; }

.acc-actions { display: flex; align-items: center; gap: 12px; flex-wrap: wrap; }
.acc-primary {
  display: inline-flex; align-items: center; gap: 7px; min-height: 42px; padding: 0 20px; border: 0;
  border-radius: var(--ds-radius-control); background: var(--ds-primary); color: var(--ds-primary-text); font-size: 14px; font-weight: 760;
  text-decoration: none; cursor: pointer; transition: background var(--ds-motion) var(--ds-ease);
}
.acc-primary:hover:not(:disabled) { background: var(--ds-primary-hover); }
.acc-primary:disabled { opacity: .55; cursor: not-allowed; }
.acc-self-start { justify-self: start; }
.acc-ghost {
  display: inline-flex; align-items: center; min-height: 42px; padding: 0 16px; border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-control); background: var(--ds-surface); color: var(--ds-text); font-size: 13px; font-weight: 720; cursor: pointer;
  transition: background var(--ds-motion) var(--ds-ease);
}
.acc-ghost:hover { background: var(--ds-surface-2); }
.acc-status { color: var(--ds-subtle); font-size: 12px; }

/* Security */
.acc-sec { display: flex; align-items: center; justify-content: space-between; gap: 16px; padding: 18px; border: 1px solid var(--ds-border); border-radius: var(--ds-radius-card); background: var(--ds-surface); }
.acc-sec.danger { border-color: color-mix(in srgb, var(--ds-danger) 24%, var(--ds-border)); background: var(--ds-danger-soft); }
.acc-sec__text { display: flex; align-items: flex-start; gap: 10px; }
.acc-sec__warn { color: var(--ds-danger); flex: 0 0 auto; margin-top: 1px; }
.acc-sec__title { color: var(--ds-heading); font-size: 14px; font-weight: 700; margin-bottom: 2px; }
.acc-sec.danger .acc-sec__title { color: var(--ds-danger); }
.acc-sec__desc { color: var(--ds-muted); font-size: 12px; }
.acc-sec__btn { min-height: 36px; padding: 0 16px; border: 1px solid var(--ds-border); border-radius: var(--ds-radius-control); background: var(--ds-surface); color: var(--ds-text); font-size: 13px; font-weight: 700; cursor: pointer; white-space: nowrap; transition: background var(--ds-motion) var(--ds-ease); }
.acc-sec__btn:hover { background: var(--ds-surface-2); }
.acc-sec__btn.danger { border-color: color-mix(in srgb, var(--ds-danger) 30%, var(--ds-border)); color: var(--ds-danger); }
.acc-sec__key { color: var(--ds-accent); }
.acc-sec__link { display: inline-flex; align-items: center; text-decoration: none; border-color: color-mix(in srgb, var(--ds-accent) 30%, var(--ds-border)); color: var(--ds-accent-strong); }

/* Notifications */
.acc-nhead { display: flex; align-items: center; justify-content: space-between; gap: 12px; }
.acc-nhead > span { color: var(--ds-heading); font-size: 14px; font-weight: 760; }
.acc-nmore { display: inline-flex; align-items: center; gap: 5px; border: 0; background: transparent; padding: 4px 2px; color: var(--ds-accent); font-size: 13px; font-weight: 720; cursor: pointer; transition: color var(--ds-motion) var(--ds-ease); }
.acc-nmore:hover { color: var(--ds-accent-strong); }
.acc-nmore__chev { transition: transform var(--ds-motion) var(--ds-ease); }
.acc-nmore__chev.open { transform: rotate(180deg); }
.acc-ngroup { overflow: hidden; border: 1px solid var(--ds-border); border-radius: var(--ds-radius-card); background: var(--ds-surface); }
.acc-ngroup__head { padding: 12px 16px; border-bottom: 1px solid var(--ds-border); background: var(--ds-bg-soft); color: var(--ds-muted); font-size: 12px; font-weight: 760; letter-spacing: .04em; }
.acc-nrow { display: flex; align-items: center; justify-content: space-between; gap: 16px; padding: 14px 16px; border-bottom: 1px solid var(--ds-border); }
.acc-nrow:last-child { border-bottom: 0; }
.acc-nrow__label { color: var(--ds-heading); font-size: 13px; font-weight: 700; }
.acc-nrow__desc { color: var(--ds-muted); font-size: 12px; margin-top: 1px; }
.acc-switch { position: relative; width: 40px; height: 22px; border: 0; border-radius: 999px; background: var(--ds-border-strong); cursor: pointer; transition: background var(--ds-motion) var(--ds-ease); flex: 0 0 auto; }
.acc-switch.on { background: var(--ds-accent); }
.acc-switch span { position: absolute; top: 2px; left: 2px; width: 18px; height: 18px; border-radius: 999px; background: #fff; box-shadow: 0 1px 3px rgba(0,0,0,.2); transition: transform var(--ds-motion) var(--ds-ease); }
.acc-switch.on span { transform: translateX(18px); }

@media (max-width: 760px) {
  .acc-row { grid-template-columns: 1fr; }
  .acc-avatar__input { width: 100%; }
}
</style>
