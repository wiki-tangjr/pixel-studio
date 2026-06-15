<template>
  <AppTopbar eyebrow="PROMPT OPS" title="提示词策略配置" subtitle="总后台隐藏配置侧向提示词、负向提示词、输出规范和每个行业的默认策略。">
      <NuxtLink class="nav-btn" to="/admin">配置中心</NuxtLink>
      <NuxtLink class="nav-btn" to="/admin/templates">模板管理</NuxtLink>
      <NuxtLink class="nav-btn" to="/admin/industry-scenes">行业配置</NuxtLink>
      <button class="primary-btn" :disabled="saving" @click="saveTemplate">
        {{ saving ? '保存中' : '保存为模板' }}
      </button>
    </AppTopbar>

    <section class="prompt-grid">
      <article class="panel strategy-panel">
        <p class="panel-title">策略编辑</p>
        <label class="field-block">
          <span>行业</span>
          <select v-model="form.scene_code" class="field" @change="applyScene">
            <option v-for="scene in scenes" :key="scene.code" :value="scene.code">{{ scene.label }}</option>
          </select>
        </label>
        <label class="field-block">
          <span>模板标题</span>
          <input v-model="form.title" class="field" />
        </label>
        <label class="field-block">
          <span>模板分类</span>
          <input v-model="form.category" class="field" placeholder="例如：主图 / 修复 / 放大 / 海报" />
        </label>
        <label class="field-block">
          <span>用户可见正向提示词</span>
          <textarea v-model="form.prompt" class="field textarea"></textarea>
        </label>
        <label class="field-block">
          <span>后台隐藏侧向提示词</span>
          <textarea v-model="sidePrompt" class="field textarea" placeholder="例如：中国人物、中国场景、商业摄影、真实质感、避免欧美脸等"></textarea>
        </label>
        <label class="field-block">
          <span>负向提示词</span>
          <textarea v-model="negativePrompt" class="field textarea" placeholder="低清、畸形手、廉价滤镜、过度磨皮、欧美人物、不符合中国大陆审美"></textarea>
        </label>
      </article>

      <article class="panel preview-panel">
        <p class="panel-title">策略预览</p>
        <img :src="activeScene.heroImage" :alt="activeScene.label" />
        <h2>{{ activeScene.label }}</h2>
        <div class="prompt-preview">
          <span>最终组合逻辑</span>
          <p>{{ combinedPrompt }}</p>
        </div>
        <div class="guard-grid">
          <span>中国人物优先</span>
          <span>中国场景优先</span>
          <span>商业转化导向</span>
          <span>后台隐藏策略</span>
        </div>
      </article>
    </section>

    <section class="template-grid">
      <article v-for="item in templates" :key="item.id" class="template-card">
        <p class="panel-title">{{ item.category || '模板' }}</p>
        <h3>{{ item.title }}</h3>
        <p>{{ item.prompt }}</p>
        <span>{{ item.scene_code }}｜{{ item.version }}｜{{ item.enabled ? '启用' : '关闭' }}</span>
      </article>
    </section>
</template>

<script setup lang="ts">
import { getStudioScene, studioScenes } from '../../../utils/studioCatalog'

definePageMeta({ layout: 'admin', middleware: ['admin'], subtitle: '总后台隐藏配置侧向提示词、负向提示词、输出规范和每个行业的默认策略。' })

const { apiFetch } = useApiClient()
const { notifySuccess, notifyWarning } = useAppFeedback()
const scenes = studioScenes
const templates = ref<any[]>([])
const saving = ref(false)
const sidePrompt = ref('必须优先符合中国大陆商业审美，人物为中国人，空间、建筑、电商语境符合中国客户常见使用场景。')
const negativePrompt = ref('避免欧美脸、过度网红滤镜、低清、畸形手、廉价背景、文字乱码、过度磨皮。')
const form = reactive({
  title: '行业默认策略',
  scene_code: 'ecommerce',
  category: '默认策略',
  prompt: getStudioScene('ecommerce').prompt,
  tags: ['中国审美', '商业视觉'],
  enabled: true,
  version: 'v1'
})

const activeScene = computed(() => getStudioScene(form.scene_code))
const combinedPrompt = computed(() => `${form.prompt}\n\n后台侧向：${sidePrompt.value}\n\n负向约束：${negativePrompt.value}`)

onMounted(loadTemplates)

async function loadTemplates() {
  const response = await apiFetch<any>('/api/admin/templates')
  templates.value = response.data || []
}

function applyScene() {
  const scene = getStudioScene(form.scene_code)
  form.title = `${scene.short}默认策略`
  form.prompt = scene.prompt
}

async function saveTemplate() {
  if (!form.title.trim() || !form.prompt.trim()) {
    notifyWarning('请填写模板标题和提示词')
    return
  }

  saving.value = true
  try {
    await apiFetch('/api/admin/templates', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: {
        ...form,
        prompt: combinedPrompt.value
      }
    })
    notifySuccess('策略模板已保存')
    await loadTemplates()
  } finally {
    saving.value = false
  }
}
</script>

<style scoped>
.prompt-shell {
  min-height: 100vh;
  padding: 28px;
  display: grid;
  gap: 16px;
  background: var(--ds-bg);
}

.prompt-grid {
  display: grid;
  grid-template-columns: minmax(0, 1fr) minmax(380px, 0.7fr);
  gap: 20px;
}

.panel,
.template-card {
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-card);
  background: var(--ds-surface);
  box-shadow: var(--ds-shadow);
  padding: 20px;
}

.strategy-panel {
  display: grid;
  gap: 14px;
}

.field-block {
  display: grid;
  gap: 8px;
  color: var(--ds-muted);
  font-size: 12px;
  font-weight: 900;
}

.field {
  width: 100%;
  min-height: 40px;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-control);
  background: var(--ds-surface);
  color: var(--ds-heading);
  font-size: 14px;
  font-weight: 600;
  padding: 0 14px;
}

.textarea {
  min-height: 130px;
  border-radius: var(--ds-radius-control);
  padding: 16px;
  resize: vertical;
  line-height: 1.8;
}

.preview-panel img {
  width: 100%;
  height: 280px;
  border-radius: var(--ds-radius-card);
  object-fit: cover;
}

.preview-panel h2 {
  margin: 18px 0 0;
  color: var(--ds-heading);
  font-size: 32px;
}

.prompt-preview {
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-control);
  background: var(--ds-surface-2);
  padding: 18px;
  color: var(--ds-muted);
  line-height: 1.8;
  white-space: pre-wrap;
}

.prompt-preview span {
  color: var(--ds-accent-strong);
  font-weight: 900;
}

.guard-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 8px;
}

.guard-grid span {
  border-radius: var(--ds-radius-control);
  background: var(--ds-accent-soft);
  color: var(--ds-accent-strong);
  padding: 9px 12px;
  font-weight: 760;
}

.template-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 18px;
}

.template-card h3 {
  color: var(--ds-heading);
  font-size: 22px;
}

.template-card p {
  color: var(--ds-muted);
  line-height: 1.75;
}

.primary-btn,
.nav-btn {
  min-height: 38px;
  border-radius: var(--ds-radius-control);
  padding: 0 14px;
  border: 1px solid transparent;
  text-decoration: none;
  font-weight: 760;
  display: inline-flex;
  align-items: center;
}

.primary-btn {
  background: var(--ds-primary);
  color: var(--ds-primary-text);
}

.nav-btn {
  border-color: var(--ds-border);
  background: var(--ds-surface-2);
  color: var(--ds-heading);
}

@media (max-width: 1100px) {
  .prompt-grid,
  .template-grid {
    grid-template-columns: 1fr;
  }
}
</style>
