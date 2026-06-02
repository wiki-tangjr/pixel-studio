<template>
  <PixelShell
    :logo="siteLogo"
    :nav-items="userNavItems"
    :note="userShellNote"
    subtitle="AI Studio"
    title="像素工坊"
    variant="user"
  >
    <section class="studio-head">
      <div>
        <p class="px-eyebrow">CREATIVE STUDIO</p>
        <h1>{{ activeTool?.label || '图片生成' }}</h1>
        <p>{{ activeTool?.description || '左侧选择工具，右侧完成生成、管理和复用。' }}</p>
      </div>
      <div class="studio-head__actions">
        <div class="credit-badge">
          <WalletCards :size="16" aria-hidden="true" />
          <span>余额</span>
          <strong>{{ walletBalance }}</strong>
        </div>
        <NuxtLink class="px-btn-ghost" to="/works">
          <Images :size="15" aria-hidden="true" />
          作品
        </NuxtLink>
        <NuxtLink class="px-btn" to="/billing">
          <CreditCard :size="15" aria-hidden="true" />
          充值
        </NuxtLink>
      </div>
    </section>

    <section class="studio-grid">
      <main class="studio-main">
        <template v-if="activeToolId === 'models'">
          <section class="studio-panel">
            <div class="studio-panel__head">
              <div>
                <p class="px-eyebrow">MODEL LIBRARY</p>
                <h2>模型库</h2>
              </div>
              <div class="segmented-control compact">
                <button
                  v-for="item in modelFilters"
                  :key="item.value"
                  :class="{ active: modelFilter === item.value }"
                  type="button"
                  @click="modelFilter = item.value"
                >
                  {{ item.label }}
                </button>
              </div>
            </div>
            <div class="model-grid">
              <article v-for="model in filteredModels" :key="model.id" class="model-card">
                <div class="model-card__top">
                  <span><Cpu :size="17" aria-hidden="true" /></span>
                  <strong>{{ model.name }}</strong>
                </div>
                <p>{{ model.vendor }} / {{ capabilityLabel(model.capability) }}</p>
                <div class="tag-row">
                  <span v-for="tag in model.tags" :key="tag">{{ tag }}</span>
                </div>
                <div class="model-card__foot">
                  <small>{{ model.credit_label }}</small>
                  <button class="px-btn-ghost mini" type="button" @click="selectModel(model)">
                    {{ selectedModelId === model.id ? '已选择' : '选择' }}
                  </button>
                </div>
              </article>
            </div>
          </section>
        </template>

        <template v-else-if="activeToolId === 'prompts'">
          <section class="studio-panel">
            <div class="studio-panel__head">
              <div>
                <p class="px-eyebrow">PROMPT LIBRARY</p>
                <h2>提示词库</h2>
              </div>
              <div class="prompt-search">
                <Search :size="15" aria-hidden="true" />
                <input v-model="promptKeyword" placeholder="搜索行业、场景或关键词" @keyup.enter="loadPrompts" />
                <button class="px-btn-ghost mini" type="button" @click="loadPrompts">搜索</button>
              </div>
            </div>
            <div class="prompt-grid">
              <article v-for="prompt in visiblePrompts" :key="prompt.id" class="prompt-card">
                <div>
                  <span>{{ prompt.category }}</span>
                  <h3>{{ prompt.title }}</h3>
                  <p>{{ prompt.prompt }}</p>
                </div>
                <div class="tag-row">
                  <span v-for="tag in prompt.tags" :key="tag">{{ tag }}</span>
                </div>
                <div class="prompt-actions">
                  <button class="px-btn-ghost mini" type="button" @click="copyPrompt(prompt)">
                    <Copy :size="14" aria-hidden="true" />
                    复制
                  </button>
                  <button class="px-btn-ghost mini" type="button" @click="favoritePrompt(prompt)">
                    <Heart :size="14" aria-hidden="true" />
                    收藏
                  </button>
                  <button class="px-btn mini" type="button" @click="applyPrompt(prompt)">
                    <ArrowUpRight :size="14" aria-hidden="true" />
                    带入
                  </button>
                </div>
              </article>
            </div>
          </section>
        </template>

        <template v-else-if="activeToolId === 'tasks' || activeToolId === 'downloads' || activeToolId === 'ledger'">
          <section class="studio-panel">
            <div class="studio-panel__head">
              <div>
                <p class="px-eyebrow">{{ activeToolId === 'ledger' ? 'CREDIT LEDGER' : 'TASK ASSETS' }}</p>
                <h2>{{ activeTool?.label }}</h2>
              </div>
              <button class="px-btn-ghost" type="button" @click="refreshStudioData">
                <RefreshCcw :size="15" aria-hidden="true" />
                刷新
              </button>
            </div>

            <div v-if="activeToolId === 'ledger'" class="studio-table">
              <div class="studio-table__row head">
                <span>类型</span><span>金额</span><span>余额</span><span>说明</span><span>时间</span>
              </div>
              <div v-for="item in visibleLedgerRows" :key="item.id" class="studio-table__row">
                <span>{{ item.type }}</span><strong>{{ formatNumber(item.amount) }}</strong><span>{{ formatNumber(item.balance) }}</span><span>{{ item.remark }}</span><span>{{ formatDate(item.created_at) }}</span>
              </div>
              <EmptyStudioState v-if="ledger.length === 0" title="暂无积分流水" text="充值、生成、退款都会在这里留下记录。" />
              <p v-else-if="ledger.length > visibleLedgerRows.length" class="table-footnote">已显示最近 {{ visibleLedgerRows.length }} 条，共 {{ ledger.length }} 条。</p>
            </div>

            <div v-else class="studio-table">
              <div class="studio-table__row head">
                <span>任务</span><span>状态</span><span>分辨率</span><span>消耗</span><span>操作</span>
              </div>
              <div v-for="task in visibleTaskRows" :key="task.id" class="studio-table__row">
                <span>#{{ task.id }} {{ capabilityLabel(task.task_type) }}</span>
                <strong>{{ taskStatusLabel(task.status) }}</strong>
                <span>{{ task.resolution }}</span>
                <span>{{ task.metadata?.estimated_cost?.amount || '-' }} {{ task.metadata?.estimated_cost?.unit || '' }}</span>
                <span class="table-actions">
                  <button class="icon-btn" type="button" aria-label="重试任务" title="重试" @click="retryTask(task)">
                    <RefreshCcw :size="14" aria-hidden="true" />
                  </button>
                  <button class="icon-btn" type="button" aria-label="复用任务参数" title="复用" @click="reuseTask(task)">
                    <Repeat2 :size="14" aria-hidden="true" />
                  </button>
                </span>
              </div>
              <EmptyStudioState v-if="visibleTaskRows.length === 0" title="暂无任务" text="创建一次生成后，任务会自动出现在这里。" />
              <p v-else-if="filteredTaskRows.length > visibleTaskRows.length" class="table-footnote">已显示最近 {{ visibleTaskRows.length }} 条，共 {{ filteredTaskRows.length }} 条。</p>
            </div>
          </section>
        </template>

        <template v-else>
          <section class="tool-workspace">
            <section class="studio-panel input-panel">
              <div class="studio-panel__head">
                <div>
                  <p class="px-eyebrow">INPUT</p>
                  <h2>{{ activeTool?.label }}</h2>
                </div>
                <span class="status-pill" :class="{ sandbox: activeTool?.sandbox }">
                  {{ activeTool?.sandbox ? '沙箱' : '可用' }}
                </span>
              </div>

              <label class="studio-label">
                <span>提示词</span>
                <textarea v-model="toolForm.prompt" class="studio-textarea" :placeholder="promptPlaceholder"></textarea>
              </label>

              <label v-if="toolNeedsUpload" class="upload-zone" :class="{ active: Boolean(toolForm.input_asset_url) }">
                <input accept="image/*" type="file" @change="uploadAsset" />
                <UploadCloud :size="22" aria-hidden="true" />
                <strong>{{ toolForm.input_asset_url ? '已选择参考图' : '上传参考图' }}</strong>
                <span>{{ uploadStatus }}</span>
              </label>

              <div v-if="activeToolId === 'ecommerce'" class="field-grid">
                <label class="studio-label">
                  <span>商品类目</span>
                  <select v-model="toolForm.category" class="studio-select">
                    <option>服饰鞋包</option>
                    <option>美妆护肤</option>
                    <option>数码家电</option>
                    <option>家居百货</option>
                    <option>食品生鲜</option>
                  </select>
                </label>
                <label class="studio-label">
                  <span>输出类型</span>
                  <select v-model="toolForm.deliverable" class="studio-select">
                    <option>淘宝主图</option>
                    <option>详情页首屏</option>
                    <option>活动海报</option>
                    <option>直播封面</option>
                    <option>小红书封面</option>
                  </select>
                </label>
              </div>

              <div v-if="activeToolId === 'video'" class="field-grid">
                <label class="studio-label">
                  <span>时长</span>
                  <select v-model="toolForm.duration" class="studio-select">
                    <option>4 秒</option>
                    <option>6 秒</option>
                    <option>8 秒</option>
                  </select>
                </label>
                <label class="studio-label">
                  <span>运镜</span>
                  <select v-model="toolForm.camera" class="studio-select">
                    <option>缓慢推进</option>
                    <option>环绕展示</option>
                    <option>轻微摇移</option>
                    <option>静态质感</option>
                  </select>
                </label>
              </div>

              <label class="studio-label">
                <span>负向提示词</span>
                <input v-model="toolForm.negative_prompt" class="studio-input" placeholder="不要文字、水印、畸形手指、低清噪点" />
              </label>
            </section>

            <section class="studio-panel parameter-workbench">
              <div class="studio-panel__head">
                <div>
                  <p class="px-eyebrow">PARAMETER</p>
                  <h2>生成设置</h2>
                </div>
                <button class="px-btn-ghost mini" type="button" @click="loadPrompts">
                  <RefreshCcw :size="14" aria-hidden="true" />
                  模板
                </button>
              </div>

              <div class="control-group">
                <span>模型</span>
                <div class="model-picker">
                  <button
                    v-for="model in quickModels"
                    :key="model.id"
                    type="button"
                    :class="{ active: selectedModelId === model.id }"
                    @click="selectModel(model)"
                  >
                    <Cpu :size="14" aria-hidden="true" />
                    {{ model.name }}
                  </button>
                </div>
              </div>

              <div class="control-group">
                <span>清晰度</span>
                <div class="segmented-control">
                  <button v-for="item in qualityOptions" :key="item" :class="{ active: quality === item }" type="button" @click="quality = item">{{ item }}</button>
                </div>
              </div>

              <div class="control-group">
                <span>画幅</span>
                <div class="segmented-control">
                  <button v-for="item in aspectOptions" :key="item.value" :class="{ active: aspect === item.value }" type="button" @click="aspect = item.value">{{ item.label }}</button>
                </div>
              </div>

              <div class="field-grid">
                <label class="studio-label">
                  <span>数量</span>
                  <input v-model.number="toolForm.generate_count" class="studio-input" min="1" max="4" type="number" />
                </label>
                <label class="studio-label">
                  <span>风格</span>
                  <select v-model="toolForm.style" class="studio-select">
                    <option>商业摄影</option>
                    <option>真实人像</option>
                    <option>国货品牌</option>
                    <option>家居空间</option>
                    <option>低饱和高级</option>
                  </select>
                </label>
              </div>

              <div class="cost-summary">
                <span>预计消耗</span>
                <strong>{{ estimatedCostLabel }}</strong>
              </div>

              <button class="generate-button" type="button" :disabled="creatingTask" @click="submitTool">
                <Loader2 v-if="creatingTask" class="spin" :size="17" aria-hidden="true" />
                <Sparkles v-else :size="17" aria-hidden="true" />
                {{ creatingTask ? '任务创建中' : submitLabel }}
              </button>
            </section>

            <section class="studio-panel preview-panel">
              <div class="studio-panel__head">
                <div>
                  <p class="px-eyebrow">PREVIEW</p>
                  <h2>结果预览</h2>
                </div>
                <button class="px-btn-ghost mini" type="button" :disabled="!lastTask" @click="refreshStudioData">刷新</button>
              </div>

              <div v-if="lastTaskAssets.length" class="result-grid">
                <article v-for="asset in lastTaskAssets" :key="asset.url || asset.index" class="result-card">
                  <img :src="asset.url" :alt="`结果 ${asset.index || 1}`" />
                  <div class="result-card__actions">
                    <button class="icon-btn" type="button" aria-label="查看图片" title="查看" @click="openAsset(asset.url)">
                      <Eye :size="14" aria-hidden="true" />
                    </button>
                    <button class="icon-btn" type="button" aria-label="下载图片" title="下载" @click="openAsset(asset.url)">
                      <Download :size="14" aria-hidden="true" />
                    </button>
                    <button class="icon-btn" type="button" aria-label="收藏作品" title="收藏" @click="favoriteTask(lastTask)">
                      <Heart :size="14" aria-hidden="true" />
                    </button>
                    <button class="icon-btn" type="button" aria-label="复用参数" title="复用" @click="reuseTask(lastTask)">
                      <Repeat2 :size="14" aria-hidden="true" />
                    </button>
                  </div>
                </article>
              </div>
              <div v-else class="preview-empty">
                <ImageIcon :size="42" aria-hidden="true" />
                <strong>生成后在这里看结果</strong>
                <span>支持预览、收藏、下载和复用参数。</span>
              </div>

              <div class="task-progress">
                <div class="task-progress__bar"><span :style="{ width: taskProgressWidth }"></span></div>
                <p>{{ taskProgressText }}</p>
              </div>
            </section>
          </section>
        </template>
      </main>

      <aside class="studio-context">
        <section class="context-card">
          <div class="context-card__head">
            <Sparkles :size="16" aria-hidden="true" />
            <strong>推荐提示词</strong>
          </div>
          <button v-for="prompt in visiblePrompts.slice(0, 4)" :key="prompt.id" class="context-prompt" type="button" @click="applyPrompt(prompt)">
            <span>{{ prompt.category }}</span>
            <strong>{{ prompt.title }}</strong>
          </button>
          <button v-if="visiblePrompts.length === 0" class="context-prompt empty" type="button" @click="loadPrompts">加载提示词</button>
        </section>

        <section class="context-card">
          <div class="context-card__head">
            <ListChecks :size="16" aria-hidden="true" />
            <strong>最近任务</strong>
          </div>
          <article v-for="task in tasks.slice(0, 4)" :key="task.id" class="mini-task">
            <span>#{{ task.id }} {{ capabilityLabel(task.task_type) }}</span>
            <strong>{{ taskStatusLabel(task.status) }}</strong>
          </article>
          <p v-if="tasks.length === 0" class="context-muted">暂无任务。</p>
        </section>
      </aside>
    </section>
  </PixelShell>
</template>

<script setup lang="ts">
import {
  ArrowUpRight,
  Copy,
  Cpu,
  CreditCard,
  Download,
  Eye,
  Heart,
  ImageIcon,
  Images,
  ListChecks,
  Loader2,
  RefreshCcw,
  Repeat2,
  Search,
  Sparkles,
  UploadCloud,
  WalletCards
} from 'lucide-vue-next'
import { useApiClient } from '../composables/useApiClient'
import { useAuthToken } from '../composables/useAuthToken'
import { userNavItems, userShellNote } from '../utils/pixelNav'

type ToolRecord = {
  id: string
  group: string
  label: string
  description: string
  icon: string
  capability: string
  route: string
  endpoint?: string
  requires?: string[]
  sandbox?: boolean
  enabled: boolean
}

type ModelRecord = {
  id: string
  name: string
  vendor: string
  capability: string
  credit_label: string
  tags: string[]
  enabled: boolean
  recommended?: boolean
  sandbox?: boolean
}

type PromptRecord = {
  id: number
  title: string
  scene_code: string
  category: string
  prompt: string
  tags: string[]
}

const props = withDefaults(defineProps<{ defaultTool?: string }>(), {
  defaultTool: 'image-generate'
})

const route = useRoute()
const router = useRouter()
const { apiFetch, baseURL } = useApiClient()
const { readToken } = useAuthToken()
const { notifySuccess, notifyWarning } = useAppFeedback()
const token = readToken()
const authHeaders = token ? { Authorization: `Bearer ${token}` } : undefined

const promptKeyword = ref('')
const modelFilter = ref('all')
const selectedModelId = ref('')
const activeToolId = ref(toolFromRoute())
const quality = ref('1K')
const aspect = ref('1:1')
const uploadStatus = ref('支持 JPG、PNG、WebP，上传后自动用于当前任务。')
const creatingTask = ref(false)

const toolForm = reactive({
  prompt: '中国电商商品主图，真实棚拍质感，柔和侧光，主体清晰，背景干净，适合手机端首屏展示。',
  negative_prompt: '不要文字、水印、商标、畸形手指、低清噪点',
  generate_count: 1,
  input_asset_url: '',
  category: '服饰鞋包',
  deliverable: '淘宝主图',
  style: '商业摄影',
  duration: '4 秒',
  camera: '缓慢推进'
})

const qualityOptions = ['1K', '2K', '4K']
const aspectOptions = [
  { label: '1:1', value: '1:1' },
  { label: '3:4', value: '3:4' },
  { label: '16:9', value: '16:9' }
]
const modelFilters = [
  { label: '全部', value: 'all' },
  { label: '图片', value: 'image_generate' },
  { label: '电商', value: 'ecommerce_image' },
  { label: '修复', value: 'image_edit' },
  { label: '视频', value: 'video_generate' }
]

const fallbackTools: ToolRecord[] = [
  { id: 'image-generate', group: '创作中心', label: '图片生成', description: '提示词、模型、画幅和结果预览。', icon: 'Sparkles', capability: 'image_generate', route: '/workspace?tool=image-generate', endpoint: '/api/image/generate', enabled: true },
  { id: 'text-to-image', group: '创作中心', label: '文字生图', description: '用中文需求生成商业视觉。', icon: 'TextCursorInput', capability: 'image_generate', route: '/workspace?tool=text-to-image', endpoint: '/api/image/generate', enabled: true },
  { id: 'image-to-image', group: '创作中心', label: '图像生图', description: '上传参考图控制结构和风格。', icon: 'ImagePlus', capability: 'image_to_image', route: '/workspace?tool=image-to-image', endpoint: '/api/image/image-to-image', requires: ['image'], enabled: true },
  { id: 'ecommerce', group: '创作中心', label: '电商商品图', description: '主图、海报、直播封面一处生成。', icon: 'ShoppingBag', capability: 'ecommerce_image', route: '/workspace?tool=ecommerce', endpoint: '/api/image/ecommerce', enabled: true },
  { id: 'repair', group: '创作中心', label: '图像修复', description: '旧照修复、瑕疵清理和局部重绘。', icon: 'WandSparkles', capability: 'image_edit', route: '/workspace?tool=repair', endpoint: '/api/image/repair', requires: ['image'], enabled: true },
  { id: 'upscale', group: '创作中心', label: '高清放大', description: '1K、2K、4K 清晰度工作流。', icon: 'Maximize2', capability: 'image_upscale', route: '/workspace?tool=upscale', endpoint: '/api/image/upscale', requires: ['image'], enabled: true },
  { id: 'remove-background', group: '创作中心', label: '背景移除', description: '透明底、纯色底和场景替换。', icon: 'Scissors', capability: 'background_replace', route: '/workspace?tool=remove-background', endpoint: '/api/image/remove-background', requires: ['image'], enabled: true },
  { id: 'video', group: '创作中心', label: '视频生成', description: '文生视频和图生视频沙箱。', icon: 'Clapperboard', capability: 'video_generate', route: '/workspace?tool=video', endpoint: '/api/video/generate', sandbox: true, enabled: true },
  { id: 'models', group: '资源中心', label: '模型库', description: '按能力选择模型。', icon: 'Cpu', capability: 'model_library', route: '/workspace?tool=models', enabled: true },
  { id: 'prompts', group: '资源中心', label: '提示词库', description: '搜索、复制、收藏和带入。', icon: 'FileText', capability: 'prompt_library', route: '/workspace?tool=prompts', enabled: true },
  { id: 'tasks', group: '我的资产', label: '任务记录', description: '查看状态和重试。', icon: 'ListChecks', capability: 'tasks', route: '/workspace?tool=tasks', enabled: true },
  { id: 'downloads', group: '我的资产', label: '下载记录', description: '找回最近结果。', icon: 'Download', capability: 'downloads', route: '/workspace?tool=downloads', enabled: true },
  { id: 'ledger', group: '账户与计费', label: '积分流水', description: '核对积分变化。', icon: 'WalletCards', capability: 'ledger', route: '/workspace?tool=ledger', enabled: true }
]

const { data: publicConfig } = await useFetch<any>(`${baseURL}/api/public/config`, {
  key: 'user-studio-public-config',
  server: false,
  default: () => ({ logo_url: '/brand/pixel-workshop-logo.svg' }),
  transform: (response) => response.data
})

const { data: toolsData, refresh: refreshTools } = await useFetch<ToolRecord[]>(`${baseURL}/api/user/tools`, {
  key: 'user-studio-tools',
  server: false,
  headers: authHeaders,
  default: () => fallbackTools,
  transform: (response) => response.data
})

const { data: modelsData, refresh: refreshModels } = await useFetch<ModelRecord[]>(`${baseURL}/api/user/models`, {
  key: 'user-studio-models',
  server: false,
  headers: authHeaders,
  default: () => [],
  transform: (response) => response.data
})

const { data: promptsData, refresh: refreshPrompts } = await useFetch<PromptRecord[]>(() => `${baseURL}/api/user/prompt-library?q=${encodeURIComponent(promptKeyword.value)}`, {
  key: 'user-studio-prompts',
  server: false,
  headers: authHeaders,
  default: () => [],
  transform: (response) => response.data
})

const { data: tasksData, refresh: refreshTasks } = await useFetch<any[]>(`${baseURL}/api/tasks`, {
  key: 'user-studio-tasks',
  server: false,
  headers: authHeaders,
  default: () => [],
  transform: (response) => response.data
})

const { data: worksData, refresh: refreshWorks } = await useFetch<any[]>(`${baseURL}/api/works`, {
  key: 'user-studio-works',
  server: false,
  headers: authHeaders,
  default: () => [],
  transform: (response) => response.data
})

const { data: walletData, refresh: refreshWallet } = await useFetch<any>(`${baseURL}/api/me/wallet`, {
  key: 'user-studio-wallet',
  server: false,
  headers: authHeaders,
  default: () => ({ balance: 0, currency: 'CNY' }),
  transform: (response) => response.data
})

const { data: ledgerData, refresh: refreshLedger } = await useFetch<any[]>(`${baseURL}/api/wallet/ledger`, {
  key: 'user-studio-ledger',
  server: false,
  headers: authHeaders,
  default: () => [],
  transform: (response) => response.data
})

const siteLogo = computed(() => publicConfig.value?.logo_url || '/brand/pixel-workshop-logo.svg')
const tools = computed(() => (toolsData.value?.length ? toolsData.value : fallbackTools).filter((item) => item.enabled))
const models = computed(() => modelsData.value || [])
const prompts = computed(() => promptsData.value || [])
const tasks = computed(() => tasksData.value || [])
const works = computed(() => worksData.value || [])
const ledger = computed(() => ledgerData.value || [])
const activeTool = computed(() => tools.value.find((item) => item.id === activeToolId.value) || tools.value[0])
const toolNeedsUpload = computed(() => Boolean(activeTool.value?.requires?.includes('image')))
const walletBalance = computed(() => `${formatNumber(walletData.value?.balance || 0)} 点`)
const selectedModel = computed(() => models.value.find((item) => item.id === selectedModelId.value) || quickModels.value[0])
const quickModels = computed(() => {
  const capability = activeTool.value?.capability
  const list = models.value.filter((item) => item.enabled && (item.capability === capability || item.capability === 'image_generate' || capability === 'ecommerce_image'))
  return (list.length ? list : models.value).slice(0, 3)
})
const filteredModels = computed(() => modelFilter.value === 'all' ? models.value : models.value.filter((item) => item.capability === modelFilter.value || (modelFilter.value === 'ecommerce_image' && item.tags?.includes('电商'))))
const visiblePrompts = computed(() => {
  const keyword = promptKeyword.value.trim().toLowerCase()
  if (!keyword) return prompts.value
  return prompts.value.filter((item) => `${item.title} ${item.category} ${item.prompt} ${item.tags?.join(' ')}`.toLowerCase().includes(keyword))
})
const filteredTaskRows = computed(() => activeToolId.value === 'downloads' ? tasks.value.filter((item) => item.status === 'succeeded') : tasks.value)
const visibleTaskRows = computed(() => filteredTaskRows.value.slice(0, 30))
const visibleLedgerRows = computed(() => ledger.value.slice(0, 30))
const lastTask = computed(() => tasks.value[0] || null)
const lastTaskAssets = computed(() => {
  const assets = lastTask.value?.metadata?.result_assets
  if (Array.isArray(assets) && assets.length) return assets
  return works.value.slice(0, 4).map((item, index) => ({ url: item.image_url, index: index + 1, resolution: item.resolution }))
})
const taskProgressText = computed(() => {
  if (!lastTask.value) return '等待创建任务'
  return `最近任务 #${lastTask.value.id} · ${taskStatusLabel(lastTask.value.status)}`
})
const taskProgressWidth = computed(() => {
  if (!lastTask.value) return '12%'
  if (lastTask.value.status === 'succeeded') return '100%'
  if (lastTask.value.status === 'failed') return '72%'
  return '46%'
})
const estimatedCostLabel = computed(() => {
  const count = Number(toolForm.generate_count || 1)
  const base = activeTool.value?.capability === 'video_generate' ? 12 : activeTool.value?.capability === 'image_upscale' ? 2 : activeTool.value?.capability === 'background_replace' ? 1.6 : 1
  return `${formatNumber(base * count)} 点`
})
const submitLabel = computed(() => {
  if (activeToolId.value === 'video') return '创建视频沙箱任务'
  if (activeToolId.value === 'ecommerce') return '生成电商商品图'
  if (activeToolId.value === 'remove-background') return '移除背景'
  return '开始生成'
})
const promptPlaceholder = computed(() => {
  if (activeToolId.value === 'video') return '描述画面、主体动作、镜头和氛围。'
  if (activeToolId.value === 'ecommerce') return '描述商品、类目、目标平台、场景和卖点。'
  if (toolNeedsUpload.value) return '说明希望基于参考图如何变化、修复或放大。'
  return '描述主体、场景、光线、构图和用途。'
})
watch(
  () => route.query.tool,
  () => {
    activeToolId.value = toolFromRoute()
    if (process.client) {
      nextTick(() => window.scrollTo({ top: 0, behavior: 'smooth' }))
    }
  }
)

onMounted(async () => {
  await refreshStudioData()
  if (!selectedModelId.value && models.value[0]) selectedModelId.value = models.value[0].id
})

function toolFromRoute() {
  return typeof route.query.tool === 'string' ? route.query.tool : props.defaultTool
}

async function jumpToTool(id: string) {
  const tool = tools.value.find((item) => item.id === id)
  if (!tool) return
  if (!tool.route.startsWith('/workspace')) {
    await router.push(tool.route)
    return
  }
  activeToolId.value = id
  await router.push({ path: '/workspace', query: { tool: id } })
}

async function refreshStudioData() {
  await Promise.allSettled([refreshTools(), refreshModels(), refreshPrompts(), refreshTasks(), refreshWorks(), refreshWallet(), refreshLedger()])
}

async function loadPrompts() {
  await refreshPrompts()
  notifySuccess('提示词已刷新')
}

async function uploadAsset(event: Event) {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  if (!file) return
  uploadStatus.value = '正在上传...'
  const formData = new FormData()
  formData.append('file', file)
  formData.append('purpose', activeTool.value?.capability || 'image_generate')
  try {
    const response = await apiFetch<any>('/api/media/upload', { method: 'POST', body: formData })
    toolForm.input_asset_url = response.data?.url || ''
    uploadStatus.value = response.data?.name || file.name
    notifySuccess('参考图已上传')
  } finally {
    input.value = ''
  }
}

async function submitTool() {
  const tool = activeTool.value
  if (!tool?.endpoint) return
  if (!toolForm.prompt.trim()) {
    notifyWarning('请先填写提示词')
    return
  }
  if (toolNeedsUpload.value && !toolForm.input_asset_url) {
    notifyWarning('请先上传参考图')
    return
  }
  creatingTask.value = true
  try {
    const response = await apiFetch<any>(tool.endpoint, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: {
        task_type: tool.capability,
        prompt: buildPrompt(),
        generate_count: Number(toolForm.generate_count || 1),
        resolution: computedResolution(),
        input_asset_url: toolForm.input_asset_url,
        backend_id: selectedModel.value?.id
      }
    })
    notifySuccess('任务已创建', `#${response.data?.id || '-'}`)
    await refreshStudioData()
  } finally {
    creatingTask.value = false
  }
}

function buildPrompt() {
  const extras = []
  if (activeToolId.value === 'ecommerce') extras.push(`商品类目：${toolForm.category}`, `输出类型：${toolForm.deliverable}`)
  if (activeToolId.value === 'video') extras.push(`时长：${toolForm.duration}`, `运镜：${toolForm.camera}`)
  extras.push(`风格：${toolForm.style}`)
  if (toolForm.negative_prompt) extras.push(`负向约束：${toolForm.negative_prompt}`)
  return [toolForm.prompt, ...extras].join('。')
}

function computedResolution() {
  if (quality.value === '2K' || quality.value === '4K') return '2048x2048'
  if (aspect.value === '3:4') return '1024x1536'
  if (aspect.value === '16:9') return '1536x1024'
  return '1024x1024'
}

function selectModel(model: ModelRecord) {
  selectedModelId.value = model.id
  notifySuccess('模型已选择', model.name)
}

async function copyPrompt(prompt: PromptRecord) {
  if (process.client) await navigator.clipboard?.writeText(prompt.prompt)
  notifySuccess('提示词已复制')
}

async function favoritePrompt(prompt: PromptRecord) {
  await apiFetch('/api/user/prompt-library/favorite', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: { template_id: prompt.id, favorited: true }
  })
  notifySuccess('提示词已收藏')
}

async function applyPrompt(prompt: PromptRecord) {
  toolForm.prompt = prompt.prompt
  await jumpToTool('image-generate')
  notifySuccess('已带入工作台', prompt.title)
}

async function retryTask(task: any) {
  await apiFetch(`/api/tasks/${task.id}/retry`, { method: 'POST' })
  notifySuccess('任务已重试')
  await refreshStudioData()
}

function reuseTask(task: any) {
  toolForm.prompt = task.prompt || toolForm.prompt
  toolForm.input_asset_url = task.metadata?.result_assets?.[0]?.url || task.metadata?.input_asset_url || toolForm.input_asset_url
  notifySuccess('参数已复用')
}

async function favoriteTask(task: any) {
  if (!task?.id) return
  await apiFetch(`/api/works/${task.id}/favorite`, { method: 'POST' })
  notifySuccess('作品已收藏')
  await refreshStudioData()
}

function openAsset(url: string) {
  if (process.client && url) window.open(url, '_blank')
}

function formatNumber(value: number) {
  return new Intl.NumberFormat('zh-CN', { maximumFractionDigits: 2 }).format(Number(value || 0))
}

function formatDate(value: string) {
  if (!value) return '-'
  return new Date(value).toLocaleString('zh-CN', { month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit' })
}

function capabilityLabel(value: string) {
  const labels: Record<string, string> = {
    image_generate: '图片生成',
    image_to_image: '图像生图',
    ecommerce_image: '电商商品图',
    image_edit: '图像修复',
    image_upscale: '高清放大',
    background_replace: '背景移除',
    video_generate: '视频生成',
    text_assist: '文本辅助',
    web_generate: '网页生成'
  }
  return labels[value] || value || '任务'
}

function taskStatusLabel(value: string) {
  const labels: Record<string, string> = {
    queued: '排队中',
    running: '处理中',
    succeeded: '已完成',
    failed: '失败',
    canceled: '已取消'
  }
  return labels[value] || value || '-'
}

</script>

<style scoped>
.studio-head {
  display: grid;
  grid-template-columns: minmax(0, 1fr) auto;
  align-items: end;
  gap: 18px;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-card);
  padding: 24px 26px;
  background:
    radial-gradient(circle at 92% 0%, color-mix(in srgb, var(--ds-accent) 10%, transparent), transparent 38%),
    linear-gradient(180deg, color-mix(in srgb, var(--ds-surface) 98%, transparent), color-mix(in srgb, var(--ds-surface) 78%, var(--ds-bg)));
  box-shadow: var(--ds-shadow-lg);
}

.studio-head h1 {
  margin: 0;
  color: var(--ds-heading);
  font-size: clamp(30px, 3vw, 48px);
  line-height: 1.05;
}

.studio-head p:not(.px-eyebrow) {
  margin: 10px 0 0;
  color: var(--ds-muted);
  font-size: 14px;
  line-height: 1.65;
}

.studio-head__actions,
.prompt-actions,
.table-actions,
.result-card__actions {
  display: flex;
  align-items: center;
  justify-content: end;
  flex-wrap: wrap;
  gap: 8px;
}

.credit-badge {
  min-height: 40px;
  display: inline-flex;
  align-items: center;
  gap: 8px;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-control);
  padding: 0 12px;
  background: var(--ds-surface-2);
}

.credit-badge span {
  color: var(--ds-muted);
  font-size: 12px;
  font-weight: 760;
}

.credit-badge strong {
  color: var(--ds-heading);
}

.studio-grid {
  display: grid;
  grid-template-columns: minmax(0, 1fr) minmax(248px, 286px);
  gap: 18px;
  align-items: start;
}

.studio-context,
.studio-panel {
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-card);
  background:
    linear-gradient(180deg, color-mix(in srgb, var(--ds-surface) 98%, transparent), color-mix(in srgb, var(--ds-surface) 90%, transparent));
  box-shadow: var(--ds-shadow);
  backdrop-filter: blur(12px);
  transition:
    border-color var(--ds-motion) var(--ds-ease),
    box-shadow var(--ds-motion) var(--ds-ease),
    transform var(--ds-motion) var(--ds-ease);
}

.studio-panel:hover {
  border-color: color-mix(in srgb, var(--ds-accent) 18%, var(--ds-border));
  box-shadow: 0 10px 28px rgba(28, 24, 18, 0.055);
}

.prompt-search {
  display: flex;
  align-items: center;
  gap: 8px;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-control);
  background: var(--ds-bg-soft);
  padding: 0 10px;
  min-height: 40px;
}

.prompt-search input {
  width: 100%;
  border: 0;
  background: transparent;
  outline: 0;
  color: var(--ds-text);
  font-size: 13px;
  font-weight: 650;
}

.context-prompt strong,
.mini-task strong {
  display: block;
  color: var(--ds-heading);
  font-size: 13px;
}

.context-prompt span,
.context-muted,
.mini-task span {
  display: block;
  margin-top: 3px;
  color: var(--ds-muted);
  font-size: 11px;
  line-height: 1.35;
}

.studio-main {
  min-width: 0;
}

.studio-panel {
  padding: 18px;
}

.studio-panel__head,
.model-card__foot,
.model-card__top,
.context-card__head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}

.studio-panel__head {
  margin-bottom: 16px;
}

.studio-panel h2 {
  margin: 0;
  color: var(--ds-heading);
  font-size: 22px;
  line-height: 1.1;
}

.tool-workspace {
  display: grid;
  grid-template-columns: minmax(280px, 320px) minmax(0, 1fr);
  grid-template-areas:
    "input preview"
    "params preview";
  gap: 18px;
  min-width: 0;
}

.input-panel {
  grid-area: input;
}

.parameter-workbench {
  grid-area: params;
}

.preview-panel {
  grid-area: preview;
  min-width: 0;
  min-height: 700px;
  display: grid;
  grid-template-rows: auto minmax(0, 1fr) auto;
  background:
    radial-gradient(circle at 50% 10%, color-mix(in srgb, var(--ds-accent) 7%, transparent), transparent 34%),
    linear-gradient(180deg, color-mix(in srgb, var(--ds-surface) 98%, transparent), color-mix(in srgb, var(--ds-bg-soft) 72%, var(--ds-surface)));
}

.studio-label {
  display: grid;
  gap: 8px;
  margin-top: 12px;
  color: var(--ds-muted);
  font-size: 12px;
  font-weight: 760;
}

.studio-input,
.studio-select,
.studio-textarea {
  width: 100%;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-control);
  background: var(--ds-bg-soft);
  color: var(--ds-text);
  outline: 0;
  font-weight: 650;
  transition:
    border-color var(--ds-motion-fast) var(--ds-ease),
    box-shadow var(--ds-motion-fast) var(--ds-ease),
    background var(--ds-motion-fast) var(--ds-ease);
}

.studio-input:focus,
.studio-select:focus,
.studio-textarea:focus {
  border-color: color-mix(in srgb, var(--ds-accent) 42%, var(--ds-border));
  background: var(--ds-surface);
  box-shadow: 0 0 0 4px color-mix(in srgb, var(--ds-accent) 10%, transparent);
}

.studio-input,
.studio-select {
  min-height: 42px;
  padding: 0 12px;
}

.studio-textarea {
  min-height: 188px;
  padding: 13px 14px;
  line-height: 1.7;
  resize: vertical;
}

.upload-zone {
  min-height: 112px;
  display: grid;
  place-items: center;
  gap: 5px;
  border: 1px dashed var(--ds-border-strong);
  border-radius: var(--ds-radius-card);
  margin-top: 12px;
  padding: 18px;
  background: var(--ds-bg-soft);
  color: var(--ds-muted);
  cursor: pointer;
  transition:
    border-color var(--ds-motion-fast) var(--ds-ease),
    background var(--ds-motion-fast) var(--ds-ease),
    color var(--ds-motion-fast) var(--ds-ease),
    transform var(--ds-motion-fast) var(--ds-ease);
}

.upload-zone:hover,
.upload-zone:focus-within {
  border-color: color-mix(in srgb, var(--ds-accent) 38%, var(--ds-border));
  background: color-mix(in srgb, var(--ds-accent) 7%, var(--ds-bg-soft));
  color: var(--ds-heading);
  transform: translateY(-1px);
}

.upload-zone input {
  display: none;
}

.upload-zone.active {
  border-style: solid;
  color: var(--ds-accent);
  background: var(--ds-accent-soft);
}

.field-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 12px;
}

.control-group {
  display: grid;
  gap: 8px;
  margin-top: 14px;
}

.control-group > span {
  color: var(--ds-muted);
  font-size: 12px;
  font-weight: 820;
}

.segmented-control,
.model-picker {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-control);
  padding: 5px;
  background: var(--ds-bg-soft);
}

.segmented-control button,
.model-picker button {
  min-height: 34px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  border: 1px solid transparent;
  border-radius: 8px;
  padding: 0 12px;
  background: transparent;
  color: var(--ds-muted);
  font-size: 12px;
  font-weight: 780;
  cursor: pointer;
  transition:
    border-color var(--ds-motion-fast) var(--ds-ease),
    background var(--ds-motion-fast) var(--ds-ease),
    color var(--ds-motion-fast) var(--ds-ease),
    box-shadow var(--ds-motion-fast) var(--ds-ease),
    transform var(--ds-motion-fast) var(--ds-ease);
}

.segmented-control button.active,
.model-picker button.active {
  border-color: var(--ds-border);
  background: var(--ds-surface);
  color: var(--ds-heading);
  box-shadow: var(--ds-shadow);
}

.segmented-control button:hover,
.segmented-control button:focus-visible,
.model-picker button:hover,
.model-picker button:focus-visible {
  color: var(--ds-heading);
  outline: 0;
  transform: translateY(-1px);
}

.segmented-control.compact {
  width: fit-content;
}

.cost-summary {
  display: flex;
  align-items: center;
  justify-content: space-between;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-control);
  margin-top: 16px;
  padding: 12px;
  background: var(--ds-bg-soft);
}

.cost-summary span {
  color: var(--ds-muted);
  font-size: 12px;
  font-weight: 760;
}

.generate-button {
  width: 100%;
  min-height: 46px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  border: 0;
  border-radius: var(--ds-radius-control);
  margin-top: 14px;
  background: var(--ds-primary);
  color: var(--ds-primary-text);
  font-weight: 850;
  cursor: pointer;
  transition:
    background var(--ds-motion-fast) var(--ds-ease),
    box-shadow var(--ds-motion-fast) var(--ds-ease),
    transform var(--ds-motion-fast) var(--ds-ease),
    opacity var(--ds-motion-fast) var(--ds-ease);
}

.generate-button:hover:not(:disabled),
.generate-button:focus-visible:not(:disabled) {
  background: color-mix(in srgb, var(--ds-primary) 90%, black 10%);
  box-shadow: 0 16px 34px rgba(20, 24, 32, 0.14);
  outline: 0;
  transform: translateY(-1px);
}

.generate-button:active:not(:disabled) {
  transform: translateY(0);
}

.generate-button:disabled {
  opacity: 0.56;
  cursor: not-allowed;
}

.spin {
  animation: studio-spin 1s linear infinite;
}

@keyframes studio-spin {
  to { transform: rotate(360deg); }
}

.status-pill {
  border: 1px solid var(--ds-border);
  border-radius: 999px;
  padding: 5px 9px;
  color: var(--ds-success);
  background: var(--ds-success-soft);
  font-size: 11px;
  font-weight: 820;
}

.status-pill.sandbox {
  color: var(--ds-warning);
  background: var(--ds-warning-soft);
}

.result-grid,
.model-grid,
.prompt-grid {
  display: grid;
  gap: 12px;
}

.result-grid {
  grid-template-columns: repeat(2, minmax(0, 1fr));
  align-content: start;
}

.result-grid:has(.result-card:only-child) {
  max-width: 560px;
  grid-template-columns: minmax(0, 1fr);
  justify-self: center;
  width: 100%;
}

.result-card {
  overflow: hidden;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-card);
  background: var(--ds-bg-soft);
  transition:
    border-color var(--ds-motion) var(--ds-ease),
    box-shadow var(--ds-motion) var(--ds-ease),
    transform var(--ds-motion) var(--ds-ease);
}

.result-card:hover {
  border-color: color-mix(in srgb, var(--ds-accent) 22%, var(--ds-border));
  box-shadow: 0 16px 38px rgba(28, 24, 18, 0.08);
  transform: translateY(-2px);
}

.result-card img {
  width: 100%;
  aspect-ratio: 4 / 3;
  object-fit: cover;
  display: block;
}

.result-card__actions {
  justify-content: center;
  padding: 9px;
}

.preview-empty {
  min-height: 560px;
  display: grid;
  place-items: center;
  align-content: center;
  gap: 8px;
  border: 1px dashed var(--ds-border-strong);
  border-radius: var(--ds-radius-card);
  color: var(--ds-muted);
  background: var(--ds-bg-soft);
}

.preview-empty strong {
  color: var(--ds-heading);
}

.task-progress {
  margin-top: 14px;
}

.task-progress__bar {
  height: 7px;
  overflow: hidden;
  border-radius: 999px;
  background: var(--ds-surface-2);
}

.task-progress__bar span {
  display: block;
  height: 100%;
  border-radius: inherit;
  background: linear-gradient(90deg, var(--ds-accent), var(--ds-accent-strong));
  transition: width var(--ds-motion-slow) var(--ds-ease);
}

.task-progress p {
  margin: 8px 0 0;
  color: var(--ds-muted);
  font-size: 12px;
}

.model-grid {
  grid-template-columns: repeat(3, minmax(0, 1fr));
}

.model-card,
.prompt-card,
.context-card {
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-card);
  background: var(--ds-bg-soft);
  padding: 14px;
  transition:
    border-color var(--ds-motion) var(--ds-ease),
    background var(--ds-motion) var(--ds-ease),
    box-shadow var(--ds-motion) var(--ds-ease),
    transform var(--ds-motion) var(--ds-ease);
}

.model-card:hover,
.prompt-card:hover,
.context-card:hover {
  border-color: color-mix(in srgb, var(--ds-accent) 20%, var(--ds-border));
  background: color-mix(in srgb, var(--ds-surface) 78%, var(--ds-bg-soft));
  box-shadow: 0 12px 28px rgba(28, 24, 18, 0.055);
}

.model-card__top span {
  width: 34px;
  height: 34px;
  display: inline-grid;
  place-items: center;
  border-radius: 8px;
  background: var(--ds-accent-soft);
  color: var(--ds-accent);
}

.model-card p,
.prompt-card p {
  color: var(--ds-muted);
  font-size: 13px;
  line-height: 1.65;
}

.tag-row {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  margin: 10px 0;
}

.tag-row span {
  border: 1px solid var(--ds-border);
  border-radius: 999px;
  padding: 4px 8px;
  color: var(--ds-muted);
  font-size: 11px;
  font-weight: 720;
}

.prompt-grid {
  grid-template-columns: repeat(2, minmax(0, 1fr));
}

.prompt-card {
  display: grid;
  align-content: space-between;
  min-height: 230px;
}

.prompt-card h3 {
  margin: 6px 0 0;
  color: var(--ds-heading);
}

.prompt-card > div > span {
  color: var(--ds-accent);
  font-size: 12px;
  font-weight: 820;
}

.studio-table {
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-card);
  overflow: hidden;
  background: var(--ds-bg-soft);
}

.studio-table__row {
  display: grid;
  grid-template-columns: 1.2fr 0.7fr 0.7fr 0.8fr 0.7fr;
  gap: 12px;
  align-items: center;
  min-height: 52px;
  border-bottom: 1px solid var(--ds-border);
  padding: 11px 14px;
  color: var(--ds-muted);
  font-size: 13px;
}

.studio-table__row:last-child {
  border-bottom: 0;
}

.studio-table__row.head {
  min-height: 42px;
  color: var(--ds-heading);
  font-size: 12px;
  font-weight: 820;
  background: var(--ds-surface);
}

.table-footnote {
  margin: 0;
  padding: 12px 14px;
  color: var(--ds-muted);
  font-size: 12px;
  font-weight: 650;
  background: var(--ds-surface);
}

.icon-btn,
.px-btn.mini,
.px-btn-ghost.mini {
  min-height: 32px;
  padding: 0 10px;
  border-radius: 8px;
  font-size: 12px;
}

.icon-btn {
  width: 32px;
  display: inline-grid;
  place-items: center;
  border: 1px solid var(--ds-border);
  background: var(--ds-surface);
  color: var(--ds-text);
  cursor: pointer;
  transition:
    border-color var(--ds-motion-fast) var(--ds-ease),
    background var(--ds-motion-fast) var(--ds-ease),
    color var(--ds-motion-fast) var(--ds-ease),
    transform var(--ds-motion-fast) var(--ds-ease);
}

.icon-btn:hover,
.icon-btn:focus-visible {
  border-color: color-mix(in srgb, var(--ds-accent) 34%, var(--ds-border));
  background: color-mix(in srgb, var(--ds-accent) 8%, var(--ds-surface));
  color: var(--ds-heading);
  outline: 0;
  transform: translateY(-1px);
}

.studio-context {
  position: sticky;
  top: 18px;
  display: grid;
  gap: 12px;
  border: 0;
  background: transparent;
  box-shadow: none;
}

.context-card {
  display: grid;
  gap: 10px;
}

.context-card__head {
  justify-content: start;
  color: var(--ds-heading);
}

.context-prompt,
.mini-task {
  display: grid;
  gap: 2px;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-control);
  padding: 10px;
  background: var(--ds-surface);
  text-align: left;
}

.context-prompt {
  cursor: pointer;
  transition:
    border-color var(--ds-motion-fast) var(--ds-ease),
    background var(--ds-motion-fast) var(--ds-ease),
    transform var(--ds-motion-fast) var(--ds-ease);
}

.context-prompt:hover,
.context-prompt:focus-visible {
  border-color: color-mix(in srgb, var(--ds-accent) 28%, var(--ds-border));
  background: var(--ds-surface);
  outline: 0;
  transform: translateX(2px);
}

.context-prompt.empty {
  color: var(--ds-muted);
}

.context-muted {
  margin: 0;
}

@media (max-width: 1320px) {
  .studio-grid {
    grid-template-columns: minmax(0, 1fr);
  }

  .studio-context {
    position: relative;
    top: auto;
    grid-column: auto;
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }

  .model-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}

@media (max-width: 980px) {
  .studio-head,
  .studio-grid,
  .tool-workspace,
  .prompt-grid,
  .model-grid,
  .field-grid,
  .studio-context {
    grid-template-columns: 1fr;
    grid-template-areas: none;
  }

  .input-panel,
  .parameter-workbench,
  .preview-panel {
    grid-area: auto;
  }
}
</style>
