<template>
  <main class="landing-page">
    <nav class="proto-nav" aria-label="像素工坊主导航">
      <div class="proto-brand">
        <NuxtLink class="proto-brand__logo" to="/" aria-label="返回首页">
          <img :src="'/brand/pixel-workshop-logo.svg'" alt="" />
        </NuxtLink>
        <span class="proto-brand__text">
          <strong>像素工坊</strong>
          <small>AI Commercial Visual Studio</small>
        </span>
      </div>
      <div class="proto-nav__links">
        <a href="#studio">
          <LayoutDashboard :size="15" aria-hidden="true" />
          工作台
        </a>
        <div class="proto-nav__dropdown">
          <NuxtLink class="proto-market-trigger" to="/market" aria-haspopup="true">
            <Store :size="15" aria-hidden="true" />
            市场
          </NuxtLink>
          <div class="proto-market-menu" role="menu" aria-label="市场子菜单">
            <NuxtLink class="proto-market-card" to="/market/agents" role="menuitem">
              <span class="proto-market-card__icon"><Bot :size="19" aria-hidden="true" /></span>
              <strong>智能体</strong>
              <small>行业助手，快速开箱</small>
            </NuxtLink>
            <NuxtLink class="proto-market-card" to="/market/tools" role="menuitem">
              <span class="proto-market-card__icon"><Grid2X2 :size="19" aria-hidden="true" /></span>
              <strong>工具</strong>
              <small>连接器与扩展能力</small>
            </NuxtLink>
            <NuxtLink class="proto-market-card" to="/market/skills" role="menuitem">
              <span class="proto-market-card__icon"><Sparkles :size="19" aria-hidden="true" /></span>
              <strong>技能</strong>
              <small>提示词、修图与批量流程</small>
            </NuxtLink>
            <NuxtLink class="proto-market-menu__footer" to="/market">
              查看全部资源市场
              <ArrowUpRight :size="14" aria-hidden="true" />
            </NuxtLink>
          </div>
        </div>
        <a href="#library">
          <Images :size="15" aria-hidden="true" />
          案例库
        </a>
        <NuxtLink to="/rewards">
          <Gift :size="15" aria-hidden="true" />
          奖励
        </NuxtLink>
        <NuxtLink to="/client">
          <MonitorDown :size="15" aria-hidden="true" />
          客户端
        </NuxtLink>
        <NuxtLink to="/docs">
          <BookOpen :size="15" aria-hidden="true" />
          文档
        </NuxtLink>
      </div>
      <div class="proto-nav__actions">
        <NuxtLink class="proto-link" to="/login">登录</NuxtLink>
        <NuxtLink class="proto-primary" to="/workspace">开始创作</NuxtLink>
      </div>
    </nav>

    <section id="creator" class="creator-hub">
      <div class="hero-shell">
        <div class="hero-copy">
          <p class="proto-kicker">PIXEL AI STUDIO</p>
          <h1>一句话生成商业图片</h1>
          <p class="creator-copy">输入产品、人物、空间或风格需求，再选择场景，系统会把它转成可交付的视觉资产。</p>
          <div class="hero-actions">
            <NuxtLink class="proto-primary hero-primary" to="/workspace">立即开始</NuxtLink>
            <a class="hero-secondary" href="#library">
              看案例库
              <ArrowUpRight :size="15" aria-hidden="true" />
            </a>
          </div>
          <div class="hero-proof" aria-label="首页关键信息">
            <article>
              <strong>30 秒</strong>
              <span>先出预览</span>
            </article>
            <article>
              <strong>6 类</strong>
              <span>高频场景</span>
            </article>
            <article>
              <strong>工作台</strong>
              <span>直接上手</span>
            </article>
          </div>
        </div>

        <div class="hero-stage">
          <div class="stage-frame">
            <div class="stage-caption">
              <span>LIVE CREATOR</span>
              <strong>可直接体验的创作工作台</strong>
            </div>

            <article class="composer-panel">
              <div class="composer-panel__tabs">
                <button
                  v-for="item in creatorTools"
                  :key="item.mode"
                  :class="{ active: activeCreator === item.mode }"
                  type="button"
                  @click="selectCreatorMode(item.mode)"
                >
                  <component :is="item.icon" :size="16" aria-hidden="true" />
                  <span>{{ item.label }}</span>
                </button>
              </div>
              <div class="composer-box">
                <textarea v-model="prompt" :placeholder="activeTool.placeholder" aria-label="提示词输入"></textarea>

                <div v-if="uploadedPreviewURL || creatorResult" class="creator-preview-strip">
                  <article v-if="uploadedPreviewURL" class="creator-upload-preview">
                    <img :src="uploadedPreviewURL" alt="上传参考图预览" />
                    <div>
                      <strong>{{ uploadedFileName }}</strong>
                      <span>已作为本次参考素材</span>
                    </div>
                    <button type="button" aria-label="移除参考图" @click="clearUpload"><XIcon :size="14" /></button>
                  </article>

                  <article v-if="creatorResult" class="creator-result-card" :class="`mode-${activeCreator}`">
                    <img v-if="resultImageURL" :src="resultImageURL" alt="生成结果预览" />
                    <div>
                      <span>{{ creatorResult.message || '已完成' }}</span>
                      <strong>{{ resultTitle }}</strong>
                      <p>{{ resultDescription }}</p>
                    </div>
                    <NuxtLink v-if="creatorResult.route" class="result-link" :to="creatorResult.route">
                      继续查看
                      <ArrowUpRight :size="14" />
                    </NuxtLink>
                  </article>
                </div>

                <div v-if="creatorResult?.assets?.length" class="creator-mini-results">
                  <NuxtLink v-for="asset in creatorResult.assets.slice(0, 3)" :key="asset.id" :to="asset.route">
                    <img :src="asset.image_url" :alt="asset.title" />
                    <span>{{ asset.title }}</span>
                  </NuxtLink>
                </div>

                <div v-if="creatorResult?.agents?.length" class="creator-agent-row">
                  <NuxtLink v-for="agent in creatorResult.agents" :key="agent.id" :to="agent.route">
                    <Bot :size="16" />
                    <span>{{ agent.name }}</span>
                  </NuxtLink>
                </div>

                <div class="composer-tools">
                  <div class="composer-tools__left">
                    <input ref="fileInput" accept="image/*" class="hidden-input" type="file" @change="handleReferenceUpload" />
                    <button type="button" :disabled="!activeTool.supports_file" @click="triggerReferenceUpload">
                      <UploadCloud :size="16" />
                      {{ activeCreator === 'video' ? '上传首帧' : '上传参考' }}
                    </button>
                    <div v-if="activeTool.parameters?.length" class="composer-inline-params" :aria-label="`${activeTool.label}参数`">
                      <label v-for="param in activeTool.parameters" :key="param.key">
                        <span>{{ param.label }}</span>
                        <select v-model="creatorParams[param.key]">
                          <option v-for="option in param.options" :key="option" :value="option">{{ option }}</option>
                        </select>
                      </label>
                    </div>
                  </div>
                  <div class="composer-tools__right">
                    <button type="button" :disabled="creatorLoading || !prompt.trim()" @click="polishPrompt">
                      <WandSparkles :size="16" />
                      提示词优化
                    </button>
                    <button class="send-btn" type="button" :aria-label="activeTool.action_label" :disabled="creatorLoading || !canSubmitCreator" @click="runCreatorAction">
                      <LoaderCircle v-if="creatorLoading" :size="18" class="spin-icon" />
                      <ArrowUpRight v-else :size="18" />
                    </button>
                  </div>
                </div>
              </div>
              <p v-if="trialError" class="composer-error">{{ trialError }}</p>
            </article>

            <div class="stage-metrics" aria-label="首页次级指标">
              <article>
                <span>素材市场</span>
                <strong>模板、提示词、智能体统一接入</strong>
              </article>
              <article>
                <span>任务闭环</span>
                <strong>从生成、修图到作品沉淀一条线完成</strong>
              </article>
            </div>
          </div>
        </div>
      </div>

      <section class="capability-grid" aria-label="六大能力入口">
        <NuxtLink v-for="item in capabilities" :key="item.title" class="capability-card" :to="item.to">
          <component :is="item.icon" :size="22" />
          <strong>{{ item.title }}</strong>
          <span>{{ item.copy }}</span>
        </NuxtLink>
      </section>
    </section>

    <section id="studio" class="studio-preview">
      <div class="section-head">
        <p class="proto-kicker">IMAGE EDITOR</p>
        <h2>画布优先的 AI 创作工作台</h2>
        <p>工具栏保持安静，画布成为主角，提示词入口放在最顺手的位置。</p>
      </div>

      <article class="studio-frame">
        <aside class="studio-toolbar" aria-label="工具栏">
          <button v-for="tool in tools" :key="tool.label" :aria-label="tool.label" :title="tool.label" :class="{ active: tool.label === '生成' }">
            <component :is="tool.icon" :size="18" />
          </button>
        </aside>
        <div class="studio-canvas">
          <div class="canvas-topbar">
            <span>商业主图项目</span>
            <div>
              <button>1:1</button>
              <button>3:4</button>
              <button class="active">16:9</button>
            </div>
          </div>
          <div class="canvas-board">
            <img class="main-shot" :src="mainPreviewImage" alt="电商主图预览" />
            <img class="floating-shot shot-a" :src="'/generated-showcases/china-fashion-seasonal-kv-hero.png'" alt="" />
            <img class="floating-shot shot-b" :src="'/generated-showcases/interior-soft-decor-hero.png'" alt="" />
            <div class="selection-box">
              <Sparkles :size="16" />
              <span>选中区域可重绘</span>
            </div>
          </div>
          <div class="prompt-bar">
            <textarea value="保留主体商品，增强影棚质感，让画面更适合电商投放。" aria-label="工作台提示词"></textarea>
            <button aria-label="生成"><ArrowUp :size="18" /></button>
          </div>
        </div>
        <aside class="inspector-panel">
          <div class="inspector-head">
            <SlidersHorizontal :size="18" />
            <strong>参数</strong>
          </div>
          <label>
            模型
            <select>
              <option>商业视觉模型</option>
            </select>
          </label>
          <label>
            清晰度
            <div class="segmented">
              <button>1K</button>
              <button class="active">2K</button>
              <button>4K</button>
            </div>
          </label>
          <label>
            场景
            <div class="tag-row">
              <span>电商</span>
              <span>影楼</span>
              <span>家装</span>
            </div>
          </label>
        </aside>
      </article>
    </section>

    <section id="library" class="library-section">
      <div class="section-head section-head--split">
        <div>
          <p class="proto-kicker">VISUAL LIBRARY</p>
          <h2>案例、项目和作品放在同一套内容节奏里</h2>
        </div>
        <div class="search-pill">
          <Search :size="16" />
          <span>搜索行业、场景、画幅</span>
        </div>
      </div>
      <div class="filter-row">
        <button class="active">全部</button>
        <button>电商品牌</button>
        <button>服饰美妆</button>
        <button>影楼修图</button>
        <button>家装软装</button>
      </div>
      <div class="image-grid">
        <article v-for="item in gallery" :key="item.title" class="image-card">
          <img :src="item.image" :alt="item.title" />
          <div>
            <span>{{ item.tag }}</span>
            <strong>{{ item.title }}</strong>
          </div>
        </article>
      </div>
    </section>

    <section id="plans" class="plans-section">
      <div class="section-head">
        <p class="proto-kicker">BILLING</p>
        <h2>定价和订单保持少量、清楚、可信</h2>
        <p>少量套餐覆盖试用、日常交付和团队高频创作，价格与算力点一眼可读。</p>
      </div>
      <div class="plan-grid-proto">
        <article v-for="plan in plans" :key="plan.name" class="plan-card-proto" :class="{ featured: plan.featured }">
          <span>{{ plan.badge }}</span>
          <h3>{{ plan.name }}</h3>
          <strong>{{ plan.price }}</strong>
          <p>{{ plan.copy }}</p>
          <button>{{ plan.featured ? '推荐购买' : '选择套餐' }}</button>
        </article>
      </div>
    </section>
  </main>
</template>

<script setup lang="ts">
import {
  ArrowUp,
  ArrowUpRight,
  BookOpen,
  Bot,
  Brush,
  CreditCard,
  Eraser,
  FileText,
  Gift,
  Globe2,
  Grid2X2,
  ImagePlus,
  Images,
  Layers3,
  LayoutDashboard,
  LoaderCircle,
  Maximize,
  MessageSquareText,
  MonitorDown,
  Search,
  SlidersHorizontal,
  Sparkles,
  Store,
  UploadCloud,
  Video,
  WandSparkles,
  X as XIcon
} from 'lucide-vue-next'

const { apiFetch } = useApiClient()
const { publicApiURL } = usePublicApi()
const { notifySuccess, notifyInfo } = useAppFeedback()

type CreatorMode = 'text' | 'image' | 'video' | 'web' | 'assets' | 'agent'
type CreatorTool = {
  mode: CreatorMode
  label: string
  description: string
  placeholder: string
  action_label: string
  route: string
  supports_file: boolean
  requires_text: boolean
  status: string
  parameters?: Array<{ key: string; label: string; default: string; options: string[] }>
  icon?: any
}

const fallbackCreatorTools: CreatorTool[] = [
  { mode: 'text', label: '文字生成', description: '生成商业文案、提示词和脚本。', placeholder: '描述你要写的内容。', action_label: '生成文案', route: '/workspace?mode=text', supports_file: false, requires_text: true, status: 'ready' },
  { mode: 'image', label: '图片生成', description: '文生图、图生图和商业主图预览。', placeholder: '描述你想生成的商业图片。', action_label: '生成图片', route: '/workspace?type=image_generate', supports_file: true, requires_text: true, status: 'ready', parameters: [{ key: 'resolution', label: '清晰度', default: '1K', options: ['1K', '2K', '4K'] }, { key: 'aspect_ratio', label: '画幅', default: '1:1', options: ['1:1', '3:4', '16:9'] }] },
  { mode: 'video', label: '视频生成', description: '文生视频和首尾帧视频。', placeholder: '描述你想生成的视频。', action_label: '生成视频', route: '/workspace?type=video_generate', supports_file: true, requires_text: true, status: 'sandbox', parameters: [{ key: 'duration', label: '时长', default: '5秒', options: ['5秒', '10秒', '15秒'] }, { key: 'aspect_ratio', label: '画幅', default: '16:9', options: ['16:9', '9:16', '1:1'] }] },
  { mode: 'web', label: '网页生成', description: '把一句需求转成页面草案。', placeholder: '描述你要生成的页面。', action_label: '生成网页草案', route: '/projects?type=web_generate', supports_file: false, requires_text: true, status: 'sandbox' },
  { mode: 'assets', label: '素材市场', description: '搜索案例、行业模板和可复用提示词。', placeholder: '搜索素材，例如：淘宝主图、民宿房间。', action_label: '搜索素材', route: '/showcases', supports_file: false, requires_text: false, status: 'ready' },
  { mode: 'agent', label: '智能体', description: '调用行业助手，拆解需求并推荐下一步。', placeholder: '说出你的目标。', action_label: '启动智能体', route: '/workspace?mode=agent', supports_file: false, requires_text: true, status: 'ready' }
]

const creatorIconMap: Record<CreatorMode, any> = {
  text: MessageSquareText,
  image: ImagePlus,
  video: Video,
  web: Globe2,
  assets: Grid2X2,
  agent: Bot
}

const { data: creatorToolData } = await useFetch<any>(publicApiURL('/api/public/creator-tools'), {
  key: 'public-creator-tools',
  default: () => fallbackCreatorTools,
  transform: (response) => response.data
})

const creatorTools = computed<CreatorTool[]>(() => {
  const tools = Array.isArray(creatorToolData.value) && creatorToolData.value.length ? creatorToolData.value : fallbackCreatorTools
  return tools.map((item: CreatorTool) => ({
    ...item,
    icon: creatorIconMap[item.mode] || Sparkles
  }))
})

const activeCreator = ref<CreatorMode>('image')
const prompt = ref('中国电商商品主图，真实棚拍质感，柔和侧光，主体清晰，背景干净，适合手机端首屏展示。')
const creatorLoading = ref(false)
const trialError = ref('')
const generatedPreview = ref('')
const creatorResult = ref<any>(null)
const fileInput = ref<HTMLInputElement | null>(null)
const uploadedFile = ref<File | null>(null)
const uploadedPreviewURL = ref('')
const creatorParams = reactive<Record<string, string>>({
  resolution: '1K',
  aspect_ratio: '1:1',
  duration: '5秒'
})
const mainPreviewImage = computed(() => generatedPreview.value || '/generated-showcases/china-ecommerce-product-hero.png')
const activeTool = computed(() => creatorTools.value.find((item) => item.mode === activeCreator.value) || creatorTools.value[1] || fallbackCreatorTools[1])
const uploadedFileName = computed(() => uploadedFile.value?.name || '参考图片')
const canSubmitCreator = computed(() => !activeTool.value?.requires_text || prompt.value.trim().length > 0)
const resultImageURL = computed(() => creatorResult.value?.task?.metadata?.result_assets?.[0]?.url || creatorResult.value?.assets?.[0]?.image_url || '')
const resultTitle = computed(() => {
  if (creatorResult.value?.task?.id) return `任务 #${creatorResult.value.task.id}`
  if (creatorResult.value?.conversation?.id) return `会话 #${creatorResult.value.conversation.id}`
  if (creatorResult.value?.assets?.length) return `找到 ${creatorResult.value.assets.length} 个素材`
  if (creatorResult.value?.agents?.length) return `推荐 ${creatorResult.value.agents.length} 个智能体`
  return activeTool.value?.label || '创作结果'
})
const resultDescription = computed(() => {
  if (creatorResult.value?.refined_prompt) return creatorResult.value.refined_prompt
  if (creatorResult.value?.web_draft?.sections?.length) return `已生成结构：${creatorResult.value.web_draft.sections.join(' / ')}`
  return creatorResult.value?.next_actions?.join(' / ') || activeTool.value?.description || ''
})

watch(activeTool, (tool) => {
  for (const parameter of tool.parameters || []) {
    if (!creatorParams[parameter.key]) creatorParams[parameter.key] = parameter.default
  }
}, { immediate: true })

const capabilities = [
  { title: '图片生成', copy: '文生图 / 图生图', icon: ImagePlus, to: '/workspace' },
  { title: '图像修复', copy: '旧照 / 商品 / 人像', icon: Eraser, to: '/repair' },
  { title: '高清放大', copy: '1K / 2K / 4K', icon: Maximize, to: '/upscale' },
  { title: '项目库', copy: '任务与素材沉淀', icon: Layers3, to: '/projects' },
  { title: '作品资产', copy: '复用与收藏', icon: Images, to: '/works' },
  { title: '充值套餐', copy: '算力点与订单', icon: CreditCard, to: '/billing' }
]

const tools = [
  { label: '生成', icon: Sparkles },
  { label: '画笔', icon: Brush },
  { label: '修复', icon: Eraser },
  { label: '图层', icon: Layers3 },
  { label: '放大', icon: Maximize }
]

const gallery = [
  { tag: 'ECOMMERCE', title: '电商商品主图', image: '/generated-showcases/china-ecommerce-product-hero.png' },
  { tag: 'FASHION', title: '服饰季节 KV', image: '/generated-showcases/china-fashion-seasonal-kv-hero.png' },
  { tag: 'INTERIOR', title: '家装软装场景', image: '/generated-showcases/interior-soft-decor-hero.png' },
  { tag: 'PHOTO', title: '影楼人像修复', image: '/generated-showcases/studio-indoor-portrait-hero.png' }
]

const plans = [
  { badge: 'START', name: '轻量体验包', price: '30 元', copy: '适合试用和小批量出图。', featured: false },
  { badge: 'POPULAR', name: '商业创作包', price: '100 元', copy: '适合稳定接单和日常交付。', featured: true },
  { badge: 'TEAM', name: '团队高频包', price: '500 元', copy: '适合工作室和代理商。', featured: false }
]

function selectCreatorMode(mode: CreatorMode) {
  activeCreator.value = mode
  trialError.value = ''
  creatorResult.value = null
  if (!prompt.value.trim() && activeTool.value?.placeholder) {
    prompt.value = activeTool.value.placeholder.replace(/^描述你想生成的商业图片，例如：?/, '')
  }
}

function triggerReferenceUpload() {
  if (!activeTool.value.supports_file) {
    notifyInfo('当前模式不需要上传素材')
    return
  }
  fileInput.value?.click()
}

function handleReferenceUpload(event: Event) {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  if (!file) return
  uploadedFile.value = file
  if (uploadedPreviewURL.value) URL.revokeObjectURL(uploadedPreviewURL.value)
  uploadedPreviewURL.value = URL.createObjectURL(file)
  notifySuccess('参考素材已选择', file.name)
  input.value = ''
}

function clearUpload() {
  if (uploadedPreviewURL.value) URL.revokeObjectURL(uploadedPreviewURL.value)
  uploadedFile.value = null
  uploadedPreviewURL.value = ''
}

async function polishPrompt() {
  if (creatorLoading.value || !prompt.value.trim()) return
  creatorLoading.value = true
  trialError.value = ''
  try {
    const response = await apiFetch<any>('/api/public/creator-actions', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: {
        mode: activeCreator.value,
        action: 'refine',
        prompt: prompt.value.trim()
      }
    })
    prompt.value = response.data?.refined_prompt || prompt.value
    creatorResult.value = response.data
    notifySuccess('提示词已优化')
  } catch (error: any) {
    trialError.value = error?.data?.message || error?.message || '优化失败，请稍后重试。'
  } finally {
    creatorLoading.value = false
  }
}

async function runCreatorAction() {
  if (creatorLoading.value || !canSubmitCreator.value) return
  creatorLoading.value = true
  trialError.value = ''
  try {
    const response = await apiFetch<any>('/api/public/creator-actions', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: {
        mode: activeCreator.value,
        action: 'generate',
        prompt: prompt.value.trim(),
        generate_count: 1,
        resolution: creatorParams.resolution || '1K',
        aspect_ratio: creatorParams.aspect_ratio || '1:1',
        input_asset_name: uploadedFile.value?.name || ''
      }
    })
    creatorResult.value = response.data
    generatedPreview.value = response.data?.task?.metadata?.result_assets?.[0]?.url || response.data?.assets?.[0]?.image_url || generatedPreview.value
    notifySuccess(response.data?.message || '已完成')
  } catch (error: any) {
    trialError.value = error?.data?.message || error?.message || '生成失败，请稍后重试。'
  } finally {
    creatorLoading.value = false
  }
}
</script>

<style scoped>
.landing-page {
  min-height: 100vh;
  background:
    radial-gradient(circle at 50% 0%, rgba(143, 107, 52, .06), transparent 34%),
    linear-gradient(180deg, var(--ds-bg), var(--ds-bg-soft));
  color: var(--ds-text);
  padding: 24px 0 80px;
}

.proto-nav,
.studio-preview,
.library-section,
.plans-section {
  width: min(1180px, calc(100vw - 72px));
  margin-inline: auto;
}

.proto-nav {
  position: relative;
  z-index: 50;
  height: 68px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 20px;
  border: 1px solid var(--ds-border);
  border-radius: 16px;
  background: color-mix(in srgb, var(--ds-surface) 74%, var(--ds-bg) 26%);
  padding: 0 16px;
  box-shadow:
    0 10px 28px rgba(28, 24, 18, 0.06),
    inset 0 1px rgba(255, 255, 255, 0.38);
  backdrop-filter: blur(18px);
  transition:
    border-color var(--ds-motion) var(--ds-ease),
    background var(--ds-motion) var(--ds-ease),
    box-shadow var(--ds-motion) var(--ds-ease);
}

.proto-brand,
.proto-nav__links,
.proto-nav__actions,
.capability-card,
.studio-toolbar button,
.composer-tools,
.canvas-topbar,
.search-pill,
.filter-row,
.prompt-bar,
.inspector-head {
  display: flex;
  align-items: center;
}

.proto-brand {
  gap: 11px;
  color: var(--ds-heading);
}

.proto-brand__logo {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 42px;
  height: 42px;
  border: 1px solid var(--ds-border);
  border-radius: 999px;
  background: color-mix(in srgb, var(--ds-surface) 84%, var(--ds-bg) 16%);
  box-shadow: 0 8px 18px rgba(22, 18, 12, 0.05);
  text-decoration: none;
  transition:
    background 160ms ease,
    border-color 160ms ease,
    transform 160ms ease;
}

.proto-brand__logo:hover,
.proto-brand__logo:focus-visible {
  border-color: color-mix(in srgb, var(--ds-accent) 34%, var(--ds-border));
  background: var(--ds-surface);
  outline: none;
  transform: translateY(-1px);
}

.proto-brand__logo img {
  width: 29px;
  height: 29px;
}

.proto-brand__text {
  cursor: default;
  user-select: none;
}

.proto-brand strong,
.proto-brand small {
  display: block;
}

.proto-brand strong {
  font-size: 16px;
  letter-spacing: .045em !important;
  line-height: 1;
  text-indent: .045em;
}

.proto-brand small {
  margin-top: 3px;
  color: var(--ds-muted);
  font-size: 11px;
}

.proto-nav__links {
  gap: 22px;
}

.proto-nav__links a {
  position: relative;
  display: inline-flex;
  align-items: center;
  gap: 6px;
  min-height: 30px;
  color: var(--ds-muted);
  font-size: 14px;
  font-weight: 720;
  isolation: isolate;
  padding: 0 4px;
  text-decoration: none;
  transition:
    color 160ms ease,
  transform 160ms ease;
}

.proto-nav__links a > svg {
  width: 15px;
  height: 15px;
  flex: 0 0 auto;
  color: var(--ds-accent);
  opacity: 0.86;
  stroke-width: 2;
  transition:
    opacity 160ms ease,
    transform 160ms ease;
}

.proto-nav__links a::before {
  position: absolute;
  right: -8px;
  top: 2px;
  bottom: 2px;
  left: -8px;
  z-index: -1;
  border-radius: 7px;
  background: color-mix(in srgb, var(--ds-accent) 17%, rgba(255, 255, 255, 0.72));
  content: '';
  opacity: 0;
  transform: scaleX(0.88) translateY(1px);
  transform-origin: center;
  transition:
    opacity 160ms ease,
    transform 160ms ease;
}

.proto-nav__links a:hover,
.proto-nav__links a:focus-visible {
  color: var(--ds-text);
  outline: none;
  transform: translateY(-1px);
}

.proto-nav__links a:hover > svg,
.proto-nav__links a:focus-visible > svg {
  opacity: 1;
  transform: translateY(-0.5px);
}

.proto-nav__links a:hover::before,
.proto-nav__links a:focus-visible::before {
  opacity: 1;
  transform: scaleX(1) translateY(0);
}

.proto-nav__dropdown {
  position: relative;
  display: inline-flex;
  align-items: center;
  min-height: 42px;
}

.proto-nav__dropdown::after {
  position: absolute;
  top: 100%;
  right: -18px;
  left: -18px;
  height: 18px;
  content: '';
}

.proto-market-trigger {
  z-index: 3;
}

.proto-market-menu {
  position: absolute;
  top: calc(100% + 12px);
  left: 50%;
  z-index: 30;
  display: grid;
  width: 500px;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 10px;
  border: 1px solid color-mix(in srgb, var(--ds-border) 82%, transparent);
  border-radius: 14px;
  background: color-mix(in srgb, var(--ds-surface) 98%, transparent);
  box-shadow: 0 24px 70px rgba(20, 24, 32, 0.18);
  opacity: 0;
  padding: 14px;
  pointer-events: none;
  transform: translate(-50%, 8px) scale(0.98);
  transform-origin: top center;
  transition:
    opacity 180ms ease,
    transform 180ms ease;
  backdrop-filter: blur(18px);
}

.proto-nav__dropdown:hover .proto-market-menu,
.proto-nav__dropdown:focus-within .proto-market-menu {
  opacity: 1;
  pointer-events: auto;
  transform: translate(-50%, 0) scale(1);
}

.proto-market-card {
  display: grid !important;
  min-height: 122px !important;
  align-content: center;
  justify-items: center;
  gap: 8px;
  border: 1px solid var(--ds-border);
  border-radius: 12px;
  background: color-mix(in srgb, var(--ds-surface-2) 76%, transparent);
  padding: 12px 10px !important;
  text-align: center;
}

.proto-market-card::before,
.proto-market-menu__footer::before {
  display: none;
}

.proto-market-card:hover,
.proto-market-card:focus-visible {
  border-color: color-mix(in srgb, var(--ds-accent) 40%, var(--ds-border));
  background: color-mix(in srgb, var(--ds-accent) 10%, var(--ds-surface));
  outline: none;
  transform: translateY(-2px);
}

.proto-market-card__icon {
  display: inline-flex;
  width: 42px;
  height: 42px;
  align-items: center;
  justify-content: center;
  border-radius: 12px;
  background: color-mix(in srgb, var(--ds-accent) 13%, var(--ds-surface));
  color: var(--ds-accent);
}

.proto-market-card strong {
  color: var(--ds-heading);
  font-size: 15px;
  line-height: 1.2;
}

.proto-market-card small {
  color: var(--ds-muted);
  font-size: 12px;
  line-height: 1.35;
}

.proto-market-menu__footer {
  grid-column: 1 / -1;
  min-height: 38px !important;
  justify-content: flex-end;
  gap: 6px;
  border-top: 1px solid var(--ds-border);
  margin-top: 2px;
  padding: 10px 2px 0 !important;
  color: var(--ds-accent) !important;
  font-size: 13px !important;
}

:global(:root[data-theme='dark'] .proto-market-menu) {
  background: color-mix(in srgb, var(--ds-surface) 97%, rgba(0, 0, 0, 0.25));
  box-shadow: 0 24px 70px rgba(0, 0, 0, 0.36);
}

.proto-link {
  color: var(--ds-muted);
  font-size: 14px;
  font-weight: 720;
  text-decoration: none;
}

.proto-nav__actions {
  gap: 10px;
}

.proto-primary,
.send-btn,
.prompt-bar button,
.plan-card-proto button {
  border: 0;
  background: var(--ds-primary);
  color: var(--ds-primary-text);
}

.proto-primary,
.proto-link {
  min-height: 38px;
  display: inline-flex;
  align-items: center;
  border-radius: 11px;
  padding: 0 14px;
}

.proto-primary {
  text-decoration: none;
  font-weight: 820;
}

.creator-hub {
  position: relative;
  display: grid;
  gap: 26px;
  width: 100%;
  min-height: clamp(720px, calc(100vh - 24px), 880px);
  margin-top: -68px;
  overflow: hidden;
  padding: 128px max(36px, calc((100vw - 1180px) / 2)) 62px;
  background:
    radial-gradient(circle at 48% 7%, rgba(255, 255, 255, 0.92), rgba(255, 255, 255, 0.18) 34%, transparent 62%),
    linear-gradient(180deg, color-mix(in srgb, var(--ds-bg-soft) 88%, #f8f8f5), color-mix(in srgb, var(--ds-bg) 92%, #eef0ed));
  box-shadow: inset 0 -1px rgba(109, 81, 37, 0.08);
}

.creator-hub::before,
.creator-hub::after {
  position: absolute;
  inset: 0;
  content: '';
  pointer-events: none;
}

.creator-hub::before {
  z-index: 0;
  background: none;
  opacity: 0;
}

.creator-hub::after {
  z-index: 0;
  background:
    linear-gradient(180deg, rgba(255, 255, 255, 0.08) 0%, rgba(255, 255, 255, 0.02) 38%, rgba(239, 238, 232, 0.68) 100%),
    radial-gradient(circle at 50% 28%, rgba(255, 255, 255, 0.52), rgba(255, 255, 255, 0.18) 28%, transparent 58%),
    linear-gradient(90deg, rgba(238, 237, 231, 0.10), rgba(238, 237, 231, 0.01) 46%, rgba(238, 237, 231, 0.10));
}

.creator-hub > * {
  position: relative;
  z-index: 1;
}

.hero-shell {
  width: min(1180px, 100%);
  display: grid;
  grid-template-columns: minmax(390px, 0.86fr) minmax(560px, 1.14fr);
  align-items: start;
  gap: 28px;
}

.hero-copy,
.hero-stage {
  animation: hero-rise 480ms cubic-bezier(.22, 1, .36, 1) both;
}

.hero-copy {
  display: grid;
  align-content: start;
  gap: 20px;
  padding-top: 48px;
  text-align: left;
}

.hero-stage {
  animation-delay: 80ms;
}

.hero-copy .proto-kicker {
  margin-bottom: -2px;
}

:global(:root[data-theme="dark"] .creator-hub) {
  background:
    radial-gradient(circle at 50% 16%, rgba(255, 255, 255, 0.03), transparent 28%),
    linear-gradient(180deg, color-mix(in srgb, var(--ds-bg-soft) 88%, black), var(--ds-bg));
  box-shadow:
    inset 0 1px rgba(255, 255, 255, 0.08),
    inset 0 -1px rgba(0, 0, 0, 0.38);
}

:global(:root[data-theme="dark"] .creator-hub::before) {
  background: none;
  opacity: 0;
}

:global(:root[data-theme="dark"] .creator-hub::after) {
  background:
    linear-gradient(180deg, rgba(16, 18, 23, 0.18) 0%, rgba(16, 18, 23, 0.08) 42%, rgba(16, 18, 23, 0.84) 100%),
    radial-gradient(circle at 50% 30%, rgba(255, 255, 255, 0.02), rgba(16, 18, 23, 0.28) 58%, transparent 68%),
    linear-gradient(90deg, rgba(16, 18, 23, 0.14), rgba(16, 18, 23, 0.03) 46%, rgba(16, 18, 23, 0.14));
}

.proto-kicker {
  margin: 0;
  color: var(--ds-accent);
  font-size: 12px;
  font-weight: 860;
  letter-spacing: .2em !important;
  text-indent: .2em;
}

.creator-hub h1 {
  max-width: 680px;
  margin: 0;
  color: var(--ds-heading);
  font-size: clamp(56px, 5vw, 82px);
  line-height: .93;
  letter-spacing: .02em !important;
  text-indent: .02em;
}

.creator-copy {
  max-width: 470px;
  margin: 0;
  color: var(--ds-muted);
  font-size: 18px;
  line-height: 1.72;
}

.hero-actions {
  display: flex;
  align-items: center;
  gap: 12px;
  flex-wrap: wrap;
}

.hero-primary {
  min-height: 44px;
  padding: 0 18px;
}

.hero-secondary {
  min-height: 44px;
  display: inline-flex;
  align-items: center;
  gap: 8px;
  border: 1px solid var(--ds-border);
  border-radius: 12px;
  background: color-mix(in srgb, var(--ds-surface) 78%, transparent);
  color: var(--ds-heading);
  padding: 0 16px;
  font-size: 14px;
  font-weight: 760;
  text-decoration: none;
  transition:
    transform 160ms ease,
    border-color 160ms ease,
    background 160ms ease;
}

.hero-secondary:hover,
.hero-secondary:focus-visible {
  border-color: color-mix(in srgb, var(--ds-accent) 42%, var(--ds-border));
  background: color-mix(in srgb, var(--ds-accent) 10%, var(--ds-surface));
  outline: none;
  transform: translateY(-1px);
}

.hero-proof {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 12px;
  padding-top: 8px;
}

.hero-proof article,
.stage-metrics article {
  display: grid;
  gap: 4px;
  border: 1px solid color-mix(in srgb, var(--ds-border) 82%, transparent);
  border-radius: 12px;
  background: color-mix(in srgb, var(--ds-surface) 72%, transparent);
  padding: 14px 14px 13px;
  box-shadow: 0 10px 24px rgba(20, 24, 32, .05);
}

.hero-proof strong {
  color: var(--ds-heading);
  font-size: 22px;
  font-weight: 820;
}

.hero-proof span,
.stage-metrics span {
  color: var(--ds-muted);
  font-size: 12px;
  font-weight: 760;
}

.stage-frame {
  display: grid;
  gap: 12px;
  border: 1px solid color-mix(in srgb, var(--ds-border) 78%, transparent);
  border-radius: 18px;
  background:
    linear-gradient(180deg, color-mix(in srgb, var(--ds-surface) 84%, transparent), color-mix(in srgb, var(--ds-surface) 68%, transparent));
  padding: 14px;
  box-shadow:
    0 26px 80px rgba(20, 24, 32, .10),
    inset 0 1px rgba(255, 255, 255, .58);
  backdrop-filter: blur(18px);
}

.stage-caption {
  display: flex;
  align-items: end;
  justify-content: space-between;
  gap: 16px;
  padding: 2px 4px 0;
}

.stage-caption span {
  color: var(--ds-accent);
  font-size: 11px;
  font-weight: 820;
  letter-spacing: .16em;
}

.stage-caption strong {
  color: var(--ds-heading);
  font-size: 15px;
  font-weight: 760;
}

.stage-metrics {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 10px;
}

.stage-metrics strong {
  color: var(--ds-heading);
  font-size: 14px;
  line-height: 1.45;
}

.composer-panel {
  width: 100%;
  display: grid;
  gap: 12px;
  border: 1px solid color-mix(in srgb, var(--ds-border) 92%, transparent);
  border-radius: 14px;
  background:
    linear-gradient(180deg, color-mix(in srgb, var(--ds-surface) 96%, transparent), color-mix(in srgb, var(--ds-surface) 90%, transparent));
  backdrop-filter: blur(14px);
  padding: 14px;
  box-shadow:
    0 16px 48px rgba(20, 24, 32, .07),
    0 1px 0 rgba(255, 255, 255, .58) inset;
  transition:
    border-color var(--ds-motion) var(--ds-ease),
    box-shadow var(--ds-motion) var(--ds-ease),
    transform var(--ds-motion) var(--ds-ease);
}

.composer-panel:hover {
  border-color: color-mix(in srgb, var(--ds-accent) 20%, var(--ds-border));
  box-shadow:
    0 22px 58px rgba(20, 24, 32, .10),
    0 1px 0 rgba(255, 255, 255, .62) inset;
}

.composer-panel__tabs {
  display: grid;
  grid-template-columns: repeat(6, minmax(0, 1fr));
  gap: 4px;
  border-radius: 10px;
  background: color-mix(in srgb, var(--ds-surface-2) 88%, transparent);
  padding: 4px;
}

.composer-panel__tabs button,
.canvas-topbar button,
.filter-row button,
.segmented button {
  min-height: 34px;
  border: 0;
  border-radius: 8px;
  background: transparent;
  color: var(--ds-muted);
  font-weight: 760;
  cursor: pointer;
}

.composer-panel__tabs button {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 7px;
  transition:
    color 160ms ease,
    background 160ms ease,
    box-shadow 160ms ease,
    transform 160ms ease;
}

.composer-panel__tabs button.active,
.canvas-topbar button.active,
.filter-row button.active,
.segmented button.active {
  background: var(--ds-surface);
  color: var(--ds-heading);
  box-shadow:
    inset 0 0 0 1px color-mix(in srgb, var(--ds-border) 76%, transparent),
    0 8px 18px rgba(20, 24, 32, .07);
}

.composer-panel__tabs button:hover,
.composer-panel__tabs button:focus-visible {
  color: var(--ds-heading);
  outline: none;
  transform: translateY(-1px);
}

.composer-box {
  display: grid;
  gap: 12px;
  text-align: left;
}

.composer-box textarea,
.prompt-bar textarea {
  width: 100%;
  border: 0;
  resize: none;
  outline: none;
  background: transparent;
  color: var(--ds-heading);
  font: inherit;
}

.landing-page .creator-hub .composer-panel .composer-box textarea {
  min-height: 210px !important;
  padding: 18px !important;
  line-height: 1.7 !important;
  border: 1px solid color-mix(in srgb, var(--ds-border) 76%, transparent);
  border-radius: 10px;
  background: color-mix(in srgb, var(--ds-surface) 72%, transparent);
  transition:
    border-color 160ms ease,
    box-shadow 160ms ease,
    background 160ms ease;
}

.landing-page .creator-hub .composer-panel .composer-box textarea:focus {
  border-color: color-mix(in srgb, var(--ds-accent) 48%, var(--ds-border));
  box-shadow: 0 0 0 4px color-mix(in srgb, var(--ds-accent) 10%, transparent);
  background: color-mix(in srgb, var(--ds-surface) 88%, transparent);
}

.creator-preview-strip {
  display: grid;
  gap: 10px;
}

.creator-upload-preview,
.creator-result-card {
  display: flex;
  align-items: center;
  gap: 12px;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-control);
  background: var(--ds-surface-2);
  padding: 10px;
}

.creator-upload-preview img,
.creator-result-card img {
  width: 54px;
  height: 54px;
  flex: 0 0 auto;
  border-radius: 9px;
  object-fit: cover;
}

.creator-upload-preview div,
.creator-result-card div {
  min-width: 0;
  flex: 1;
  display: grid;
  gap: 3px;
}

.creator-upload-preview strong,
.creator-result-card strong {
  color: var(--ds-heading);
  font-size: 13px;
  line-height: 1.3;
}

.creator-upload-preview span,
.creator-result-card span,
.creator-result-card p {
  margin: 0;
  color: var(--ds-muted);
  font-size: 12px;
  line-height: 1.45;
}

.creator-upload-preview button,
.result-link {
  min-height: 32px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  border: 1px solid var(--ds-border);
  border-radius: 9px;
  background: var(--ds-surface);
  color: var(--ds-text);
  padding: 0 10px;
  font-weight: 760;
  text-decoration: none;
}

.composer-inline-params {
  display: flex;
  gap: 8px;
  flex-wrap: wrap;
}

.composer-inline-params label {
  display: flex;
  align-items: center;
  gap: 6px;
  color: var(--ds-muted);
  font-size: 12px;
  font-weight: 760;
}

.composer-inline-params select {
  height: 32px;
  border: 1px solid var(--ds-border);
  border-radius: 9px;
  background: var(--ds-surface);
  color: var(--ds-heading);
  padding: 0 9px;
  font-weight: 760;
}

.creator-mini-results,
.creator-agent-row {
  display: flex;
  gap: 8px;
  overflow: hidden;
}

.creator-mini-results a,
.creator-agent-row a {
  min-width: 0;
  flex: 1;
  display: flex;
  align-items: center;
  gap: 8px;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-control);
  background: var(--ds-surface);
  color: var(--ds-text);
  padding: 8px;
  text-decoration: none;
  font-size: 12px;
  font-weight: 760;
}

.creator-mini-results img {
  width: 34px;
  height: 34px;
  border-radius: 8px;
  object-fit: cover;
}

.creator-mini-results span,
.creator-agent-row span {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.composer-tools {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  border-top: 1px solid var(--ds-border);
  padding-top: 11px;
}

.composer-tools__left,
.composer-tools__right {
  display: flex;
  align-items: center;
  gap: 8px;
  min-width: 0;
}

.composer-tools__left {
  flex: 1;
  flex-wrap: wrap;
}

.composer-tools__right {
  flex: 0 0 auto;
}

.composer-tools button,
.send-btn {
  min-height: 38px;
  display: inline-flex;
  align-items: center;
  gap: 8px;
  border: 1px solid var(--ds-border);
  border-radius: 11px;
  background: var(--ds-surface-2);
  color: var(--ds-text);
  padding: 0 12px;
  font-weight: 760;
  transition:
    transform 160ms ease,
    background 160ms ease,
    border-color 160ms ease,
    color 160ms ease,
    box-shadow 160ms ease;
}

.composer-tools .send-btn {
  width: 40px;
  justify-content: center;
  border-color: transparent;
  background: var(--ds-primary);
  color: var(--ds-primary-text);
  padding: 0;
}

.composer-tools button:hover:not(:disabled),
.composer-tools button:focus-visible:not(:disabled) {
  border-color: color-mix(in srgb, var(--ds-accent) 38%, var(--ds-border));
  background: color-mix(in srgb, var(--ds-accent) 9%, var(--ds-surface));
  outline: none;
  transform: translateY(-1px);
}

.composer-tools .send-btn:hover:not(:disabled),
.composer-tools .send-btn:focus-visible:not(:disabled) {
  background: color-mix(in srgb, var(--ds-primary) 90%, black 10%);
  transform: translateY(-1px);
  box-shadow: 0 14px 28px rgba(20, 24, 32, .16);
}

.composer-tools button:disabled,
.composer-tools .send-btn:disabled {
  opacity: .45;
  cursor: not-allowed;
}

.hidden-input {
  display: none;
}

.spin-icon {
  animation: px-spin 820ms linear infinite;
}

.composer-error {
  margin: -2px 4px 2px;
  color: var(--ds-danger);
  font-size: 12px;
  text-align: left;
}

.capability-grid {
  width: min(1180px, 100%);
  display: grid;
  grid-template-columns: repeat(6, minmax(0, 1fr));
  gap: 9px;
  margin-top: 0;
}

.capability-card {
  min-height: 88px;
  flex-direction: column;
  justify-content: center;
  gap: 6px;
  border: 1px solid var(--ds-border);
  border-radius: 10px;
  background: color-mix(in srgb, var(--ds-surface) 74%, transparent);
  backdrop-filter: blur(18px);
  color: var(--ds-text);
  padding: 10px 8px;
  text-decoration: none;
  transition:
    transform 170ms ease,
    border-color 170ms ease,
    background 170ms ease,
    box-shadow 170ms ease;
}

.capability-card svg {
  color: var(--ds-accent);
}

.capability-card strong {
  color: var(--ds-heading);
  font-size: 15px;
}

.capability-card span {
  color: var(--ds-muted);
  font-size: 12px;
}

.capability-card:hover,
.capability-card:focus-visible {
  border-color: color-mix(in srgb, var(--ds-accent) 40%, var(--ds-border));
  background: color-mix(in srgb, var(--ds-accent) 9%, var(--ds-surface));
  box-shadow: 0 14px 30px rgba(20, 24, 32, .08);
  outline: none;
  transform: translateY(-2px);
}

@keyframes hero-rise {
  from {
    opacity: 0;
    transform: translateY(18px);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}

.section-head {
  display: grid;
  gap: 8px;
  margin-bottom: 18px;
}

.section-head--split {
  grid-template-columns: minmax(0, 1fr) auto;
  align-items: end;
}

.section-head h2 {
  margin: 0;
  color: var(--ds-heading);
  font-size: clamp(30px, 3vw, 44px);
  letter-spacing: -.035em;
}

.section-head p:not(.proto-kicker) {
  max-width: 660px;
  margin: 0;
  color: var(--ds-muted);
  line-height: 1.65;
}

.studio-preview,
.library-section,
.plans-section {
  padding-top: 48px;
}

.studio-frame {
  min-height: 680px;
  display: grid;
  grid-template-columns: 58px minmax(0, 1fr) 260px;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-card);
  overflow: hidden;
  background: var(--ds-surface);
  box-shadow: 0 24px 80px rgba(20, 24, 32, .08);
}

.studio-toolbar {
  display: grid;
  align-content: start;
  gap: 8px;
  border-right: 1px solid var(--ds-border);
  background: var(--ds-surface-2);
  padding: 12px 8px;
}

.studio-toolbar button {
  width: 40px;
  height: 40px;
  justify-content: center;
  border: 0;
  border-radius: 11px;
  background: transparent;
  color: var(--ds-muted);
}

.studio-toolbar button.active {
  background: var(--ds-surface);
  color: var(--ds-accent);
  box-shadow: inset 0 0 0 1px var(--ds-border);
}

.studio-canvas {
  position: relative;
  display: grid;
  grid-template-rows: 54px minmax(0, 1fr);
  min-width: 0;
  background:
    linear-gradient(90deg, rgba(15, 23, 42, .035) 1px, transparent 1px),
    linear-gradient(rgba(15, 23, 42, .035) 1px, transparent 1px),
    var(--ds-bg-soft);
  background-size: 32px 32px;
}

.canvas-topbar {
  justify-content: space-between;
  border-bottom: 1px solid var(--ds-border);
  background: color-mix(in srgb, var(--ds-surface) 84%, transparent);
  padding: 0 16px;
}

.canvas-topbar span {
  color: var(--ds-heading);
  font-weight: 760;
}

.canvas-topbar div {
  display: flex;
  gap: 4px;
  border: 1px solid var(--ds-border);
  border-radius: 12px;
  padding: 3px;
  background: var(--ds-surface-2);
}

.canvas-board {
  position: relative;
  min-height: 0;
  padding: 42px;
}

.main-shot {
  width: min(640px, 72%);
  aspect-ratio: 16 / 10;
  display: block;
  object-fit: cover;
  border-radius: var(--ds-radius-card);
  box-shadow: 0 28px 90px rgba(20, 24, 32, .18);
}

.floating-shot {
  position: absolute;
  width: 168px;
  aspect-ratio: 4 / 3;
  object-fit: cover;
  border: 1px solid rgba(255, 255, 255, .58);
  border-radius: 14px;
  box-shadow: 0 20px 60px rgba(20, 24, 32, .18);
}

.shot-a {
  top: 92px;
  right: 54px;
}

.shot-b {
  bottom: 122px;
  right: 126px;
}

.selection-box {
  position: absolute;
  left: 88px;
  bottom: 146px;
  display: inline-flex;
  align-items: center;
  gap: 8px;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-control);
  background: color-mix(in srgb, var(--ds-surface) 84%, transparent);
  color: var(--ds-heading);
  padding: 9px 12px;
  font-weight: 760;
  backdrop-filter: blur(12px);
}

.prompt-bar {
  position: absolute;
  left: 50%;
  bottom: 20px;
  width: min(680px, calc(100% - 48px));
  transform: translateX(-50%);
  gap: 10px;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-card);
  background: color-mix(in srgb, var(--ds-surface) 88%, transparent);
  padding: 10px;
  box-shadow: 0 22px 64px rgba(20, 24, 32, .14);
  backdrop-filter: blur(18px);
}

.prompt-bar textarea {
  min-height: 42px;
  padding: 10px;
}

.prompt-bar button {
  width: 42px;
  height: 42px;
  flex: 0 0 auto;
  border-radius: 12px;
}

.inspector-panel {
  display: grid;
  align-content: start;
  gap: 16px;
  border-left: 1px solid var(--ds-border);
  background: var(--ds-surface);
  padding: 18px;
}

.inspector-head {
  gap: 8px;
  color: var(--ds-heading);
}

.inspector-panel label {
  display: grid;
  gap: 8px;
  color: var(--ds-muted);
  font-size: 12px;
  font-weight: 760;
}

.inspector-panel select {
  height: 38px;
  border: 1px solid var(--ds-border);
  border-radius: 10px;
  background: var(--ds-surface-2);
  color: var(--ds-text);
  padding: 0 10px;
}

.segmented,
.tag-row {
  display: flex;
  gap: 6px;
  flex-wrap: wrap;
}

.segmented {
  border: 1px solid var(--ds-border);
  border-radius: 12px;
  background: var(--ds-surface-2);
  padding: 4px;
}

.tag-row span {
  min-height: 28px;
  display: inline-flex;
  align-items: center;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-control);
  padding: 0 10px;
  background: var(--ds-surface-2);
  color: var(--ds-text);
}

.search-pill {
  min-width: 260px;
  gap: 8px;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-control);
  background: var(--ds-surface);
  color: var(--ds-muted);
  padding: 0 14px;
  min-height: 40px;
}

.filter-row {
  gap: 8px;
  flex-wrap: wrap;
  margin-bottom: 16px;
}

.filter-row button {
  border: 1px solid var(--ds-border);
  padding: 0 13px;
  background: var(--ds-surface);
}

.image-grid {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 14px;
}

.image-card {
  overflow: hidden;
  border: 1px solid var(--ds-border);
  border-radius: 14px;
  background: var(--ds-surface);
}

.image-card img {
  width: 100%;
  height: 210px;
  object-fit: cover;
  display: block;
}

.image-card div {
  display: grid;
  gap: 6px;
  padding: 14px;
}

.image-card span {
  color: var(--ds-accent);
  font-size: 11px;
  font-weight: 850;
  letter-spacing: .12em;
}

.image-card strong {
  color: var(--ds-heading);
  font-size: 16px;
}

.plan-grid-proto {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 14px;
}

.plan-card-proto {
  min-height: 280px;
  display: grid;
  align-content: start;
  gap: 12px;
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-card);
  background: var(--ds-surface);
  padding: 22px;
}

.plan-card-proto.featured {
  border-color: color-mix(in srgb, var(--ds-accent) 48%, var(--ds-border));
  box-shadow: inset 0 0 0 1px color-mix(in srgb, var(--ds-accent) 18%, transparent);
}

.plan-card-proto span {
  width: fit-content;
  border-radius: var(--ds-radius-control);
  background: var(--ds-accent-soft);
  color: var(--ds-accent);
  padding: 5px 9px;
  font-size: 11px;
  font-weight: 850;
  letter-spacing: .1em;
}

.plan-card-proto h3,
.plan-card-proto strong,
.plan-card-proto p {
  margin: 0;
}

.plan-card-proto h3 {
  color: var(--ds-heading);
  font-size: 22px;
}

.plan-card-proto strong {
  color: var(--ds-heading);
  font-size: 38px;
  letter-spacing: -.04em;
}

.plan-card-proto p {
  color: var(--ds-muted);
  line-height: 1.6;
}

.plan-card-proto button {
  min-height: 42px;
  margin-top: auto;
  border-radius: 11px;
  font-weight: 820;
  cursor: pointer;
}

@media (max-width: 1240px) {
  .proto-nav,
  .studio-preview,
  .library-section,
  .plans-section {
    width: min(1100px, calc(100vw - 48px));
  }

  .capability-grid {
    grid-template-columns: repeat(6, minmax(0, 1fr));
    gap: 8px;
  }

  .hero-shell {
    grid-template-columns: minmax(360px, 430px) minmax(0, 1fr);
    gap: 24px;
    padding: 16px 14px 8px;
  }

  .studio-frame {
    grid-template-columns: 52px minmax(0, 1fr) 236px;
  }

  .image-grid {
    grid-template-columns: repeat(3, minmax(0, 1fr));
  }
}

@media (max-width: 980px) {
  .hero-shell {
    grid-template-columns: 1fr;
  }

  .hero-copy {
    padding-top: 18px;
    text-align: center;
  }

  .creator-copy {
    max-width: 640px;
    margin-inline: auto;
  }

  .hero-actions,
  .hero-proof {
    justify-content: center;
  }

  .hero-proof {
    max-width: 720px;
    margin-inline: auto;
  }

  .stage-caption {
    padding: 0;
  }
}
</style>
