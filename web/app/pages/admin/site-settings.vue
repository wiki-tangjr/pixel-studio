<template>
  <AppAdminShell>
    <AppTopbar
      eyebrow="后台配置"
      title="站点设置"
      subtitle="管理站点名称、文案、游客体验和基础公开信息。"
    >
      <NuxtLink class="nav-btn" to="/admin">配置中心</NuxtLink>
      <NuxtLink class="nav-btn" to="/admin/model-routing">模型路由</NuxtLink>
      <button class="save-btn" :disabled="saving" @click="save">
        {{ saving ? '保存中' : '保存配置' }}
      </button>
    </AppTopbar>

    <section class="panel form-panel">
      <div class="field-grid">
        <label class="field-block">
          <span>站点名称</span>
          <input v-model="form.app_name" class="field" placeholder="像素群岛" />
        </label>

        <label class="field-block">
          <span>Logo 地址</span>
          <input v-model="form.logo_url" class="field" placeholder="/brand/pixel-islands-logo.svg" />
        </label>

        <label class="field-block">
          <span>首页主视觉图</span>
          <input v-model="form.hero_image_url" class="field" placeholder="/generated-ui/workspace-atmosphere.png" />
        </label>

        <label class="field-block">
          <span>默认语言</span>
          <input v-model="form.default_locale" class="field" placeholder="zh-CN" />
        </label>
      </div>

      <label class="field-block">
        <span>站点标语</span>
        <textarea v-model="form.tagline" class="textarea" placeholder="一句话描述站点定位，展示在首页和分享卡片"></textarea>
      </label>

      <div class="field-grid">
        <label class="field-block">
          <span>SEO 标题</span>
          <input v-model="form.seo_title" class="field" placeholder="出现在搜索结果和浏览器标签的标题" />
        </label>
        <label class="field-block">
          <span>SEO 关键词</span>
          <input v-model="form.seo_keywords" class="field" placeholder="用英文逗号分隔，如：AI 生图,电商主图" />
        </label>
      </div>

      <label class="field-block">
        <span>SEO 描述</span>
        <textarea v-model="form.seo_description" class="textarea" placeholder="150 字以内的站点描述，用于搜索引擎摘要"></textarea>
      </label>

      <div class="language-panel">
        <div class="panel-head">
          <p class="panel-title">多语言配置</p>
          <button class="small-btn" @click="addLanguage">新增语言</button>
        </div>
        <div v-for="language in form.languages" :key="language.code" class="language-row">
          <input v-model="language.code" class="field" placeholder="zh-CN" />
          <input v-model="language.name" class="field" placeholder="简体中文" />
          <label><input v-model="language.enabled" type="checkbox" /> 启用</label>
        </div>
      </div>

      <div class="toggle-grid">
        <label><input v-model="form.feature_guest_trial" type="checkbox" /> 开启游客体验</label>
        <label><input v-model="form.feature_ai_label" type="checkbox" /> 开启 AI 标识策略</label>
      </div>
    </section>

    <section class="panel status-panel">
      <p class="panel-title">配置状态</p>
      <p class="status-copy">{{ statusText }}</p>
    </section>
  </AppAdminShell>
</template>

<script setup lang="ts">
definePageMeta({
  middleware: ['admin']
})

import { useApiClient } from '../../composables/useApiClient'

const { apiFetch } = useApiClient()
const { notifySuccess, notifyWarning } = useAppFeedback()

const form = reactive<any>({
  app_name: '',
  logo_url: '/brand/pixel-islands-logo.svg',
  hero_image_url: '/generated-ui/workspace-atmosphere.png',
  tagline: '',
  seo_title: '',
  seo_keywords: '',
  seo_description: '',
  default_locale: 'zh-CN',
  languages: [],
  feature_guest_trial: true,
  feature_ai_label: true,
  ai_label_strategy: {
    enabled: true,
    guest_rule: {},
    free_user_rule: {},
    paid_user_rule: {}
  },
  model_routing: {
    strategy: 'weighted',
    backends: []
  }
})

const statusText = ref('站点配置加载后可直接编辑，保存后会立即影响前台展示。')
const saving = ref(false)

onMounted(loadSettings)

async function loadSettings() {
  const response = await apiFetch<any>('/api/admin/settings/public')
  if (!response.data) return
  Object.assign(form, JSON.parse(JSON.stringify(response.data)))
}

async function save() {
  if (!form.app_name?.trim()) {
    notifyWarning('请填写站点名称')
    return
  }

  saving.value = true
  try {
    const response = await apiFetch<any>('/api/admin/settings/public', {
      method: 'PUT',
      headers: {
        'Content-Type': 'application/json'
      },
      body: form
    })

    statusText.value = `站点配置已保存：${response.data?.app_name || form.app_name}`
    notifySuccess('站点配置已保存')
    await loadSettings()
  } finally {
    saving.value = false
  }
}

function addLanguage() {
  form.languages.push({
    code: 'en-US',
    name: 'English',
    enabled: true
  })
}
</script>

<style scoped>
.admin-shell {
  min-height: 100vh;
  padding: 24px;
  background: var(--ds-bg);
  display: grid;
  gap: 16px;
}

.panel {
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-card);
  background: var(--ds-surface);
  box-shadow: var(--ds-shadow);
  padding: 18px;
}

.field-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 16px;
}

.field-block {
  display: grid;
  gap: 8px;
  color: var(--ds-muted);
  font-size: 13px;
  font-weight: 720;
}

.field,
.textarea {
  width: 100%;
  box-sizing: border-box;
  border-radius: var(--ds-radius-control);
  border: 1px solid var(--ds-border);
  background: var(--ds-surface);
  color: var(--ds-heading);
  font: inherit;
  font-weight: 600;
  padding: 0 14px;
  outline: 0;
}

.field:focus,
.textarea:focus {
  border-color: color-mix(in srgb, var(--ds-accent) 46%, var(--ds-border));
  box-shadow: 0 0 0 4px color-mix(in srgb, var(--ds-accent) 10%, transparent);
}

.field {
  min-height: 40px;
}

.textarea {
  min-height: 120px;
  padding-top: 14px;
  resize: vertical;
}

.toggle-grid {
  display: flex;
  gap: 10px;
  flex-wrap: wrap;
  margin-top: 16px;
  color: var(--ds-text);
}

.toggle-grid label,
.language-row label {
  min-height: 34px;
  display: inline-flex;
  align-items: center;
  gap: 8px;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-control);
  padding: 0 10px;
  background: var(--ds-surface-2);
  font-size: 13px;
  font-weight: 720;
}

input[type="checkbox"] {
  accent-color: var(--ds-accent);
}

.language-panel {
  display: grid;
  gap: 12px;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-control);
  padding: 16px;
  background: var(--ds-surface-2);
}

.panel-head,
.language-row {
  display: grid;
  grid-template-columns: 1fr auto;
  gap: 12px;
  align-items: center;
}

.language-row {
  grid-template-columns: 1fr 1fr auto;
}

.small-btn {
  min-height: 36px;
  border: 0;
  border-radius: var(--ds-radius-control);
  padding: 0 14px;
  background: var(--ds-primary);
  color: var(--ds-primary-text);
  font-weight: 760;
  cursor: pointer;
}

.save-btn,
.nav-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-height: 38px;
  border-radius: var(--ds-radius-control);
  padding: 0 14px;
  border: 1px solid transparent;
  text-decoration: none;
  font-weight: 760;
}

.save-btn {
  background: var(--ds-primary);
  color: var(--ds-primary-text);
  cursor: pointer;
  transition: background var(--ds-motion-fast) var(--ds-ease);
}

.save-btn:hover:not(:disabled) {
  background: var(--ds-primary-hover);
}

.save-btn:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}

.nav-btn {
  border-color: var(--ds-border);
  background: var(--ds-surface-2);
  color: var(--ds-heading);
}

.panel-title {
  margin: 0 0 12px;
  color: var(--ds-heading);
  font-size: 15px;
  font-weight: 820;
}

.status-copy {
  margin: 0;
  color: var(--ds-muted);
  line-height: 1.8;
}

@media (max-width: 900px) {
  .field-grid {
    grid-template-columns: 1fr;
  }

  .language-row {
    grid-template-columns: 1fr;
  }
}
</style>
