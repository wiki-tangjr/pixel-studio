<template>
  <section class="studio-task-panel" :class="{ compact }">
    <div class="task-copy">
      <p class="panel-title">{{ eyebrow }}</p>
      <h2>{{ title }}</h2>
      <p>{{ description }}</p>
    </div>

    <div class="task-body">
      <div v-if="showModeTabs" class="mode-tabs">
        <button
          v-for="mode in modes"
          :key="mode.value"
          :class="{ active: form.task_type === mode.value }"
          @click="form.task_type = mode.value"
        >
          {{ mode.label }}
        </button>
      </div>

      <div class="field-grid">
        <label class="field-block">
          <span>行业场景</span>
          <select v-model="form.scene_code" class="field" @change="syncScenePrompt">
            <option v-for="scene in scenes" :key="scene.code" :value="scene.code">{{ scene.label }}</option>
          </select>
        </label>
        <label class="field-block">
          <span>生成规格</span>
          <select v-model="form.resolution" class="field">
            <option v-for="option in resolutionOptions" :key="option" :value="option">{{ option }}</option>
          </select>
        </label>
        <label class="field-block">
          <span>生成张数</span>
          <input v-model.number="form.generate_count" class="field" :max="maxGenerateCount" min="1" type="number" />
        </label>
      </div>

      <label class="field-block">
          <span>提示词</span>
        <textarea v-model="form.prompt" class="field prompt-field" placeholder="描述画面、修复目标或交付要求。"></textarea>
      </label>

      <div v-if="requiresAsset" class="asset-zone">
        <label class="upload-drop">
          <input accept="image/*" type="file" aria-label="上传素材" @change="uploadAsset" />
          <span>上传素材图</span>
          <strong>{{ uploadStatus }}</strong>
        </label>
        <details class="advanced-field">
          <summary>使用图片链接</summary>
          <input v-model="form.input_asset_url" class="field" placeholder="粘贴已有图片地址" />
        </details>
      </div>

      <div class="cost-preview">
        <span>预计消耗</span>
        <strong>{{ estimatedCost.amount }} {{ estimatedCost.unit }}</strong>
        <small>{{ requiresAsset ? '将生成前后对比。' : '可直接生成。' }}</small>
      </div>

      <div class="action-row">
        <button class="primary-btn" :disabled="submitting" @click="submitTask">
          <LoaderCircle v-if="submitting" :size="16" aria-hidden="true" class="btn-icon--spin" />
          <Sparkles v-else :size="16" aria-hidden="true" />
          {{ submitting ? '正在创建任务...' : submitLabel }}
        </button>
        <button class="ghost-btn" @click="applyScenePrompt">
          <LayoutTemplate :size="16" aria-hidden="true" />
          套用行业模板
        </button>
      </div>

      <p class="hint">{{ statusText }}</p>
    </div>

    <article v-if="showCompare" class="compare-mini">
      <div class="compare-head">
        <span>前后对比</span>
        <strong>{{ compareValue }}%</strong>
      </div>
      <div class="compare-frame" :style="{ '--compare': `${compareValue}%` }">
        <img :src="compareBefore" alt="处理前" />
        <div class="compare-after">
          <img :src="compareAfter" alt="处理后" />
        </div>
        <div class="compare-line"></div>
      </div>
      <input v-model.number="compareValue" class="compare-slider" max="100" min="0" type="range" />
    </article>
  </section>
</template>

<script setup lang="ts">
import {
  getStudioScene,
  studioScenes,
  studioTaskModes,
  studioTaskRequiresAsset,
  type StudioTaskType
} from '../utils/studioCatalog'
import { LayoutTemplate, LoaderCircle, Sparkles } from 'lucide-vue-next'

const props = withDefaults(defineProps<{
  eyebrow?: string
  title?: string
  description?: string
  defaultScene?: string
  defaultTaskType?: StudioTaskType
  submitLabel?: string
  compact?: boolean
  showCompare?: boolean
  showModeTabs?: boolean
}>(), {
  eyebrow: 'CREATION SUITE',
  title: '行业化生图 / 改图入口',
  description: '选择行业、任务类型、规格和素材，系统会按后台模型路由与积分规则创建任务。',
  defaultScene: 'photo_studio',
  defaultTaskType: 'image_generate',
  submitLabel: '创建生成任务',
  compact: false,
  showCompare: false,
  showModeTabs: true
})

const { apiFetch } = useApiClient()
const { publicApiURL } = usePublicApi()
const route = useRoute()
const { notifySuccess, notifyWarning } = useAppFeedback()

const { data: publicConfig } = await useFetch<any>(publicApiURL('/api/public/config'), {
  key: 'public-config-studio-task-panel',
  default: () => ({
    operations_settings: {
      generation: { default_resolution: '1024x1024', max_generate_count: 4, allowed_resolutions: ['1024x1024'] },
      billing: { credit_unit_name: '算力点', pricing_rules: [] }
    }
  }),
  transform: (response) => response.data
})

const scenes = studioScenes
const modes = studioTaskModes
const compareValue = ref(54)
const uploadStatus = ref('支持 PNG / JPG / WebP')
const statusText = ref('创建后可在项目库查看结果。')
const submitting = ref(false)

const initialScene = typeof route.query.scene === 'string' ? route.query.scene : props.defaultScene
const initialTask = typeof route.query.type === 'string' ? route.query.type as StudioTaskType : props.defaultTaskType
const scene = getStudioScene(initialScene)
const generationSettings = computed(() => publicConfig.value?.operations_settings?.generation || {})
const billingSettings = computed(() => publicConfig.value?.operations_settings?.billing || {})
const resolutionOptions = computed(() => generationSettings.value?.allowed_resolutions?.length ? generationSettings.value.allowed_resolutions : ['1024x1024'])
const maxGenerateCount = computed(() => Number(generationSettings.value?.max_generate_count || 4))

const form = reactive({
  task_type: initialTask,
  scene_code: scene.code,
  prompt: scene.prompt,
  generate_count: 1,
  resolution: generationSettings.value?.default_resolution || '1024x1024',
  input_asset_url: '',
  output_asset_url: ''
})

const requiresAsset = computed(() => studioTaskRequiresAsset(form.task_type))
const activeScene = computed(() => getStudioScene(form.scene_code))
const compareBefore = computed(() => form.input_asset_url || activeScene.value.samples[0]?.image || activeScene.value.heroImage)
const compareAfter = computed(() => form.output_asset_url || activeScene.value.samples[1]?.image || activeScene.value.heroImage)
const estimatedCost = computed(() => {
  const rule = (billingSettings.value?.pricing_rules || []).find((item: any) =>
    item.enabled && item.task_type === form.task_type && (item.resolution === form.resolution || item.resolution === '*')
  )
  const base: Record<string, number> = {
    image_generate: 1,
    image_to_image: 1.5,
    image_edit: 2,
    image_upscale: 2,
    inpaint: 2,
    background_replace: 1.6,
    video_generate: 12
  }
  const ratio = form.resolution.includes('4096') ? 4 : form.resolution.includes('2048') ? 2 : 1
  return {
    unit: billingSettings.value?.credit_unit_name || '算力点',
    amount: Number(((rule?.unit_price || base[form.task_type] || 1) * ratio * Number(form.generate_count || 1)).toFixed(2))
  }
})

watch(resolutionOptions, (options) => {
  if (options.length > 0 && !options.includes(form.resolution)) {
    form.resolution = generationSettings.value?.default_resolution || options[0]
  }
}, { immediate: true })

watch(maxGenerateCount, (max) => {
  if (form.generate_count > max) form.generate_count = max
})

watch(
  () => form.task_type,
  () => {
    if (requiresAsset.value && !form.input_asset_url) {
      uploadStatus.value = '当前任务需要素材图，请先上传或粘贴素材地址。'
    }
  }
)

function syncScenePrompt() {
  const selected = getStudioScene(form.scene_code)
  form.prompt = selected.prompt
}

function applyScenePrompt() {
  const selected = getStudioScene(form.scene_code)
  form.prompt = selected.prompt
  statusText.value = `已套用「${selected.label}」行业模板。`
  notifySuccess('已套用行业模板')
}

async function uploadAsset(event: Event) {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  if (!file) return
  uploadStatus.value = '正在上传素材...'
  const data = new FormData()
  data.append('file', file)
  data.append('scene_code', form.scene_code)
  data.append('purpose', form.task_type)
  try {
    const response = await apiFetch<any>('/api/media/upload', {
      method: 'POST',
      body: data
    })
    form.input_asset_url = response.data?.url || ''
    uploadStatus.value = response.data?.name ? `已选择：${response.data.name}` : '素材已上传。'
    notifySuccess('素材已上传')
  } catch (error: any) {
    uploadStatus.value = error?.data?.message || error?.message || '上传失败，请检查登录状态后重试。'
  } finally {
    input.value = ''
  }
}

async function submitTask() {
  if (requiresAsset.value && !form.input_asset_url) {
    statusText.value = '当前任务需要先上传素材，或者粘贴素材地址。'
    notifyWarning('请先上传素材')
    return
  }
  submitting.value = true
  try {
    const endpointMap: Record<string, string> = {
      image_generate: '/api/image/generate',
      image_to_image: '/api/image/generate',
      image_edit: '/api/image/edit',
      image_upscale: '/api/image/upscale',
      inpaint: '/api/image/inpaint',
      background_replace: '/api/image/background-replace',
      video_generate: '/api/tasks'
    }
    const response = await apiFetch<any>(endpointMap[form.task_type] || '/api/tasks', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: form
    })
    form.output_asset_url = response.data?.metadata?.result_assets?.[0]?.url || form.output_asset_url
    statusText.value = `任务已创建：#${response.data?.id || '-'}，可到项目库继续查看。`
    notifySuccess('任务已创建', `#${response.data?.id || '-'}`)
  } catch (error: any) {
    statusText.value = error?.data?.message || error?.message || '任务创建失败，请稍后重试。'
  } finally {
    submitting.value = false
  }
}
</script>

<style scoped>
.studio-task-panel {
  display: grid;
  grid-template-columns: minmax(280px, 0.42fr) minmax(0, 1fr);
  gap: 24px;
  align-items: stretch;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-xl);
  background: var(--ds-surface);
  box-shadow: var(--ds-shadow);
  padding: 24px;
}

.studio-task-panel.compact {
  grid-template-columns: 1fr;
}

.task-copy h2 {
  margin: 12px 0 0;
  color: var(--ds-heading);
  font-size: clamp(30px, 3vw, 44px);
  line-height: 1.08;
  text-wrap: balance;
  letter-spacing: -0.02em;
}

.task-copy p:last-child {
  max-width: 34em;
  color: var(--ds-muted);
  line-height: 1.7;
}

.task-body {
  display: grid;
  gap: 14px;
}

.mode-tabs {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.mode-tabs button {
  min-height: 40px;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-control);
  padding: 0 14px;
  background: var(--ds-surface-2);
  color: var(--ds-muted);
  font-weight: 760;
  cursor: pointer;
  transition: background var(--ds-motion) var(--ds-ease), color var(--ds-motion) var(--ds-ease), border-color var(--ds-motion) var(--ds-ease);
}

.mode-tabs button.active {
  border-color: var(--ds-border-focus);
  background: var(--ds-primary);
  color: var(--ds-primary-text);
}

.field-grid {
  display: grid;
  grid-template-columns: 1fr 180px 120px;
  gap: 12px;
}

.field-block {
  display: grid;
  gap: 8px;
  color: var(--ds-muted);
  font-size: 12px;
  font-weight: 760;
}

.field {
  width: 100%;
  min-height: 46px;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius);
  background: var(--ds-surface);
  color: var(--ds-text);
  padding: 0 14px;
}

.prompt-field {
  min-height: 118px;
  border-radius: var(--ds-radius-lg);
  padding: 16px;
  resize: vertical;
  line-height: 1.8;
}

.asset-zone {
  display: grid;
  gap: 10px;
}

.advanced-field {
  display: grid;
  gap: 10px;
}

.advanced-field summary {
  width: fit-content;
  color: var(--ds-muted);
  font-size: 12px;
  font-weight: 760;
  cursor: pointer;
}

.advanced-field summary:hover {
  color: var(--ds-heading);
}

.upload-drop {
  display: grid;
  gap: 5px;
  min-height: 112px;
  border: 1px dashed var(--ds-border-strong);
  border-radius: var(--ds-radius-lg);
  background: var(--ds-bg-soft);
  padding: 18px;
  cursor: pointer;
  transition: border-color var(--ds-motion-fast) var(--ds-ease), background var(--ds-motion-fast) var(--ds-ease);
}

.upload-drop:hover,
.upload-drop:focus-within {
  border-color: color-mix(in srgb, var(--ds-accent) 40%, var(--ds-border));
  background: var(--ds-surface);
}

.upload-drop input {
  display: none;
}

.upload-drop span {
  color: var(--ds-accent);
  font-weight: 760;
}

.upload-drop strong {
  color: var(--ds-muted);
  font-size: 13px;
  line-height: 1.6;
}

.cost-preview {
  display: grid;
  grid-template-columns: auto auto 1fr;
  gap: 10px;
  align-items: center;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-lg);
  background: var(--ds-surface-2);
  padding: 14px 16px;
}

.cost-preview span,
.cost-preview small {
  color: var(--ds-muted);
  font-weight: 660;
}

.cost-preview strong {
  color: var(--ds-heading);
  font-size: 22px;
  font-variant-numeric: tabular-nums;
}

.action-row {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
}

.primary-btn,
.ghost-btn,
.ghost-link {
  min-height: 44px;
  border: 1px solid transparent;
  border-radius: var(--ds-radius);
  padding: 0 16px;
  font-weight: 760;
  text-decoration: none;
  cursor: pointer;
  transition: background var(--ds-motion-fast) var(--ds-ease), border-color var(--ds-motion-fast) var(--ds-ease), color var(--ds-motion-fast) var(--ds-ease);
}

.primary-btn {
  background: var(--ds-primary);
  color: var(--ds-primary-text);
  box-shadow: var(--ds-shadow);
}

.primary-btn:hover:not(:disabled),
.primary-btn:focus-visible:not(:disabled) {
  background: var(--ds-primary-hover);
  outline: 0;
}

.primary-btn:disabled {
  opacity: 0.56;
  cursor: not-allowed;
}

.ghost-btn,
.ghost-link {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  border-color: var(--ds-border);
  background: var(--ds-surface-2);
  color: var(--ds-text);
}

.ghost-btn:hover,
.ghost-btn:focus-visible,
.ghost-link:hover,
.ghost-link:focus-visible {
  border-color: var(--ds-border-strong);
  color: var(--ds-heading);
  outline: 0;
}

.hint {
  margin: 0;
  color: var(--ds-muted);
  line-height: 1.7;
}

.compare-mini {
  grid-column: 1 / -1;
  display: grid;
  gap: 12px;
}

.compare-head {
  display: flex;
  justify-content: space-between;
  color: var(--ds-muted);
  font-weight: 760;
}

.compare-frame {
  position: relative;
  overflow: hidden;
  aspect-ratio: 16 / 8;
  border-radius: var(--ds-radius-xl);
  background: var(--ds-surface-2);
}

.compare-frame img,
.compare-after {
  position: absolute;
  inset: 0;
  width: 100%;
  height: 100%;
}

.compare-frame img {
  object-fit: cover;
}

.compare-after {
  clip-path: inset(0 0 0 var(--compare));
}

.compare-line {
  position: absolute;
  top: 0;
  bottom: 0;
  left: var(--compare);
  width: 3px;
  background: #fff;
  transform: translateX(-50%);
}

.compare-slider {
  width: 100%;
}

@media (max-width: 1100px) {
  .studio-task-panel,
  .field-grid {
    grid-template-columns: 1fr;
  }

  .cost-preview {
    grid-template-columns: 1fr;
  }
}
</style>
