<template>
  <AppAdminShell>
    <AppTopbar eyebrow="模板管理" title="行业提示词模板" subtitle="管理六大行业提示词、标签、版本和启停状态。">
      <NuxtLink class="nav-btn" to="/admin">配置中心</NuxtLink>
      <button class="primary-btn" :disabled="saving" @click="save">
        {{ saving ? '保存中' : '新增模板' }}
      </button>
    </AppTopbar>
    <section class="panel form-grid">
      <input v-model="form.title" class="field" placeholder="模板标题" aria-label="模板标题" />
      <select v-model="form.scene_code" class="field" aria-label="选择行业场景">
        <option v-for="scene in scenes" :key="scene.code" :value="scene.code">{{ scene.label }}</option>
      </select>
      <input v-model="form.category" class="field" placeholder="分类" aria-label="模板分类" />
      <textarea v-model="form.prompt" class="textarea" placeholder="提示词内容" aria-label="提示词内容"></textarea>
    </section>
    <!-- 首屏加载骨架（模板网格） -->
    <AppSkeleton v-if="!ready" variant="grid" :count="6" :columns="3" height="210px" radius="16px" gap="12px" />
    <section v-else-if="templates.length" class="template-grid">
      <article v-for="item in templates" :key="item.id" class="panel template-card">
        <p class="panel-title">{{ item.category || '未分类' }}</p>
        <h2>{{ item.title }}</h2>
        <p>{{ item.prompt }}</p>
        <span>{{ sceneLabel(item.scene_code) }}｜{{ item.version }}｜{{ item.enabled ? '启用' : '关闭' }}</span>
      </article>
    </section>
    <section v-else class="panel template-empty">
      <strong>暂无模板</strong>
      <span>填写上方表单新增第一个行业提示词模板。</span>
    </section>
  </AppAdminShell>
</template>

<script setup lang="ts">
import { studioSceneOptions } from '../../utils/studioCatalog'

definePageMeta({ middleware: ['admin'] })
const { apiFetch } = useApiClient()
const { notifySuccess, notifyWarning } = useAppFeedback()
const templates = ref<any[]>([])
const scenes = studioSceneOptions

function sceneLabel(code: string) {
  return scenes.find((s) => s.code === code)?.label || code || '通用'
}
const form = reactive({ title: '', scene_code: 'photo_studio', category: '', prompt: '', tags: [], enabled: true, version: 'v1' })
const saving = ref(false)
const ready = ref(false) // 首屏数据是否就绪（仅首次显示骨架，刷新保留内容）
onMounted(load)
async function load() {
  try {
    const response = await apiFetch<any>('/api/admin/templates')
    templates.value = response.data || []
  } finally {
    ready.value = true
  }
}
async function save() {
  if (!form.title.trim() || !form.prompt.trim()) {
    notifyWarning('请填写模板标题和提示词')
    return
  }

  saving.value = true
  try {
    await apiFetch('/api/admin/templates', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: form })
    notifySuccess('模板已新增')
    form.title = ''
    form.prompt = ''
    await load()
  } finally {
    saving.value = false
  }
}
</script>

<style scoped>
.panel { border: 1px solid var(--ds-border); border-radius: var(--ds-radius-card); background: var(--ds-surface); box-shadow: var(--ds-shadow); padding: 18px; }
.form-grid { display: grid; grid-template-columns: minmax(0, 1fr) 200px 200px; gap: 10px; }
.textarea { grid-column: 1 / -1; min-height: 120px; padding-top: 14px; resize: vertical; }
.field, .textarea { border: 1px solid var(--ds-border); border-radius: var(--ds-radius-control); background: var(--ds-surface); min-height: 42px; padding-left: 12px; color: var(--ds-heading); outline: 0; }
.field:focus, .textarea:focus { border-color: color-mix(in srgb, var(--ds-accent) 46%, var(--ds-border)); box-shadow: 0 0 0 4px color-mix(in srgb, var(--ds-accent) 10%, transparent); }
.template-grid { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 12px; }
.template-empty { display: grid; gap: 6px; justify-items: center; text-align: center; padding: 40px 18px; }
.template-empty strong { color: var(--ds-heading); font-size: 14px; font-weight: 720; }
.template-empty span { color: var(--ds-muted); font-size: 13px; }
.template-card { display: grid; align-content: start; gap: 8px; min-height: 210px; }
.panel-title { margin: 0 0 6px; color: var(--ds-accent); font-size: 11px; letter-spacing: .12em; text-transform: uppercase; font-weight: 820; }
h2 { margin: 0; color: var(--ds-heading); font-size: 18px; letter-spacing: -0.015em; }
p { color: var(--ds-muted); line-height: 1.65; }
.template-card p:not(.panel-title) { display: -webkit-box; overflow: hidden; -webkit-line-clamp: 4; -webkit-box-orient: vertical; }
.template-card span { margin-top: auto; color: var(--ds-muted); font-size: 12px; font-weight: 720; }
.primary-btn, .nav-btn { display: inline-flex; align-items: center; justify-content: center; min-height: 38px; border: 1px solid var(--ds-border); border-radius: var(--ds-radius-control); padding: 0 12px; text-decoration: none; font-weight: 760; cursor: pointer; }
.primary-btn { border-color: transparent; background: var(--ds-primary); color: var(--ds-primary-text); }
.nav-btn { background: var(--ds-surface-2); color: var(--ds-heading); }
@media (max-width: 1000px) { .form-grid, .template-grid { grid-template-columns: 1fr; } }
</style>
