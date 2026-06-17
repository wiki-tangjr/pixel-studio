<template>
  <div class="mk">
    <!-- ══ 公开门面导航（与首页一模一样的悬浮导航，免登录可浏览）═══════════ -->
    <AppPublicNav />

    <main class="mk-main">
      <!-- ══ Hero + 品类切换 ══════════════════════════════════════ -->
      <section class="mk-hero">
        <p class="mk-eyebrow">{{ eyebrow }}</p>
        <h1>{{ heroTitle }}</h1>
        <p class="mk-hero__sub">{{ heroDesc }}</p>
        <div ref="tabsEl" class="mk-tabs">
          <span ref="thumbEl" class="mk-tab-thumb" aria-hidden="true"></span>
          <NuxtLink v-for="t in KIND_TABS" :key="t.kind" :to="t.to" class="mk-tab" :class="{ 'mk-tab--on': t.kind === kind }">
            <component :is="t.icon" :size="16" />
            {{ t.label }}
          </NuxtLink>
        </div>
      </section>

      <!-- ══ 工具条：搜索 + 分类 ══════════════════════════════════ -->
      <section class="mk-toolbar">
        <label class="mk-search">
          <Search :size="16" aria-hidden="true" />
          <input v-model="keyword" type="search" :placeholder="`搜索${heroTitle}`" />
        </label>
        <div class="mk-filters" aria-label="分类筛选">
          <button v-for="c in categories" :key="c" class="mk-filter" :class="{ 'mk-filter--on': activeCategory === c }" type="button" @click="activeCategory = c">{{ c }}</button>
        </div>
      </section>

      <!-- ══ 卡片栅格（按 kind 切换方向滑入）══════════════════════ -->
      <div ref="contentEl" class="mk-content" :style="{ '--swap-dir': swapDir }">
      <section v-if="pending" class="mk-grid">
        <article v-for="n in 6" :key="n" class="mk-card mk-card--skeleton"><span /><span /><span /></article>
      </section>

      <section v-else-if="filteredItems.length" class="mk-grid">
        <article
          v-for="item in filteredItems"
          :key="item.id"
          class="mk-card"
          :class="{ 'mk-card--featured': item.featured }"
          role="button"
          tabindex="0"
          :aria-label="`查看 ${item.name} 详情`"
          @click="openDetail(item)"
          @keydown.enter.prevent="openDetail(item)"
          @keydown.space.prevent="openDetail(item)"
        >
          <header class="mk-card__top">
            <span class="mk-card__icon"><component :is="resolveIcon(item.icon)" :size="20" /></span>
            <span class="mk-card__status" :class="statusClass(item)">{{ item.status }}</span>
          </header>
          <p class="mk-card__cat">{{ item.category }}</p>
          <h2 class="mk-card__name">{{ item.name }}</h2>
          <p class="mk-card__desc">{{ item.description }}</p>
          <div class="mk-card__tags">
            <span v-for="tag in item.tags" :key="tag">{{ tag }}</span>
          </div>
          <footer class="mk-card__foot">
            <span class="mk-card__credit">{{ item.credit_label }}</span>
            <div class="mk-card__btns">
              <button class="mk-fav" type="button" :aria-label="`收藏 ${item.name}`" :title="`收藏 ${item.name}`" @click.stop="favorite(item)">
                <Heart :size="15" />
              </button>
              <button class="mk-use" type="button" :disabled="!item.enabled || actingId === item.id" @click.stop="act(item)">
                <LoaderCircle v-if="actingId === item.id" :size="14" class="mk-spin" />
                <component v-else :is="item.enabled ? ArrowUpRight : Lock" :size="14" />
                {{ item.enabled ? actionLabel : '即将上线' }}
              </button>
            </div>
          </footer>
        </article>
      </section>

      <div v-else class="mk-empty">
        <PackageOpen :size="34" aria-hidden="true" />
        <strong>暂无匹配资源</strong>
        <span>换一个关键词或分类，再试一次。</span>
        <button class="mk-link" type="button" @click="clearFilters">清空筛选</button>
      </div>
      </div>

      <!-- 免登录浏览说明 -->
      <p class="mk-note">
        <Eye :size="14" />
        全部资源均可<strong>免登录预览</strong>；使用、下载或收藏时再登录即可。
      </p>
    </main>

    <footer class="mk-footer">
      <AppBrand to="/" size="sm" :subtitle="false" />
      <span>© 2026 昆明像素群岛网络科技有限公司 • 请遵守平台与版权规范</span>
    </footer>

    <!-- ══ 详情预览弹窗（免登录）══════════════════════════════════ -->
    <Transition name="mk-fade">
      <div v-if="detail" class="mk-modal" @click.self="detail = null">
        <div class="mk-modal__panel" role="dialog" aria-modal="true" aria-labelledby="mk-modal-title">
          <button class="mk-modal__close" type="button" aria-label="关闭" @click="detail = null"><X :size="18" /></button>
          <div class="mk-modal__head">
            <span class="mk-card__icon mk-card__icon--lg"><component :is="resolveIcon(detail.icon)" :size="26" /></span>
            <div>
              <p class="mk-card__cat">{{ detail.category }}</p>
              <h2 id="mk-modal-title">{{ detail.name }}</h2>
            </div>
            <span class="mk-card__status" :class="statusClass(detail)">{{ detail.status }}</span>
          </div>
          <p class="mk-modal__desc">{{ detail.description }}</p>
          <div class="mk-card__tags mk-modal__tags">
            <span v-for="tag in detail.tags" :key="tag">{{ tag }}</span>
          </div>
          <div class="mk-modal__foot">
            <span class="mk-card__credit">{{ detail.credit_label }}</span>
            <div class="mk-card__btns">
              <button class="mk-fav" type="button" aria-label="收藏" @click="favorite(detail)"><Heart :size="16" /> 收藏</button>
              <button class="mk-use" type="button" :disabled="!detail.enabled || actingId === detail.id" @click="act(detail)">
                <LoaderCircle v-if="actingId === detail.id" :size="15" class="mk-spin" />
                <component v-else :is="detail.enabled ? ArrowUpRight : Lock" :size="15" />
                {{ detail.enabled ? (loggedIn ? actionLabel : `登录后${actionLabel}`) : '即将上线' }}
              </button>
            </div>
          </div>
        </div>
      </div>
    </Transition>
  </div>
</template>

<script setup lang="ts">
import type { Component } from 'vue'
import {
  ArrowUpRight, BadgeCheck, Bot, ChartNoAxesCombined, Clapperboard, CreditCard, Cpu, Database, Eye, FileHeart,
  FileText, Grid2X2, Heart, House, Layers3, LayoutTemplate, LoaderCircle, Lock, Mail,
  Megaphone, Moon, NotebookTabs, PackageOpen, Palette, PanelTop, Rows3, Search,
  ShoppingBag, Sparkles, Sun, UserRoundCheck, WandSparkles, X
} from 'lucide-vue-next'

type ApiResponse<T> = { code: number; message: string; data: T }
type MarketItem = {
  id: string; name: string; category: string; description: string; icon: string
  tags: string[]; credit_label: string; status: string; enabled: boolean; featured: boolean
  type?: string; sandbox?: boolean; used_count?: number
}
type MarketCollection = { kind?: string; title: string; description: string; eyebrow?: string; actionLabel?: string; categories: string[]; items: MarketItem[] }

const props = withDefaults(defineProps<{
  kind: string; title: string; description: string
  eyebrow?: string; shellSubtitle?: string; primaryActionLabel?: string
}>(), { eyebrow: 'ECOSYSTEM MARKET', shellSubtitle: '资源市场', primaryActionLabel: '使用' })

const { apiFetch } = useApiClient()
const { notifySuccess, notifyError } = useAppFeedback()
const { theme, toggleTheme } = useThemeMode()
const { hasToken } = useAuthToken()

const keyword = ref('')
const activeCategory = ref('全部')
const pending = ref(true)
const actingId = ref('')
const collection = ref<MarketCollection | null>(null)
const detail = ref<MarketItem | null>(null)
const loggedIn = ref(false)
const route = useRoute()

const KIND_TABS = [
  { kind: 'agents', label: '行业助手', to: '/market/agents', icon: Bot },
  { kind: 'tools', label: '工具', to: '/market/tools', icon: Grid2X2 },
  { kind: 'skills', label: '技能', to: '/market/skills', icon: Sparkles }
]

const eyebrow = computed(() => collection.value?.eyebrow || props.eyebrow)
const actionLabel = computed(() => collection.value?.actionLabel || props.primaryActionLabel)
const heroTitle = computed(() => collection.value?.title || props.title)
const heroDesc = computed(() => collection.value?.description || props.description)
const categories = computed(() => (collection.value?.categories?.length ? collection.value.categories : ['全部']))
const filteredItems = computed(() => {
  const q = keyword.value.trim().toLowerCase()
  return (collection.value?.items || []).filter((item) => {
    const okCat = activeCategory.value === '全部' || item.category === activeCategory.value
    const text = `${item.name} ${item.category} ${item.description} ${(item.tags || []).join(' ')}`.toLowerCase()
    return okCat && (!q || text.includes(q))
  })
})

// ── Hero 品类 tab：苹果分段控件滑动 thumb + 内容方向切换 ─────────────
// market/[kind].vue 用 definePageMeta({ key:'market' }) 让本组件跨品类复用（不重挂载），
// 故由下方 watch(kind) 驱动：thumb 元素保持、CSS 过渡自然滑动；内容同步切到本地示例
// （无骨架闪）并按方向轻柔滑入。
const tabsEl = ref<HTMLElement | null>(null)
const thumbEl = ref<HTMLElement | null>(null)
const contentEl = ref<HTMLElement | null>(null)
const swapDir = ref(1)

function prefersReduced() {
  return typeof window !== 'undefined' && window.matchMedia && window.matchMedia('(prefers-reduced-motion: reduce)').matches
}
// 切 tab 时内容「方向横移」滑入：不销毁重建、透明度几乎不降 → 无闪烁。
// 同帧设起始态（横移 + 微降透明），Vue 在 patch 前不绘制旧内容，patch 后新内容保留该起始态，
// 再于 nextTick 触发过渡平滑归位。
function playContentSwap(dir: number) {
  const el = contentEl.value
  if (!el) return
  if (prefersReduced()) { el.style.transition = 'none'; el.style.opacity = '1'; el.style.transform = 'none'; return }
  el.style.transition = 'none'
  el.style.opacity = '0.88'
  el.style.transform = `translateX(${dir * 12}px)`
  nextTick(() => {
    void el.offsetWidth // 强制 reflow：让起始态先就位，下面改值才平滑过渡而非瞬跳
    el.style.transition = 'opacity 260ms ease, transform 320ms cubic-bezier(0.22, 0.7, 0.25, 1)'
    el.style.opacity = '1'
    el.style.transform = 'translateX(0)'
  })
}

function curIndex() { return KIND_TABS.findIndex((t) => t.kind === props.kind) }
function measure(idx: number) {
  const el = tabsEl.value?.querySelectorAll<HTMLElement>('.mk-tab')[idx]
  return el ? { left: el.offsetLeft, width: el.offsetWidth } : null
}
// thumb 跟随激活 tab（组件复用、元素保持，CSS 过渡自然滑动）；animate=false 瞬间到位
function placeThumb(idx: number, animate: boolean) {
  const thumb = thumbEl.value
  const pos = measure(idx)
  if (!thumb || !pos) return
  if (animate) {
    thumb.style.transition = ''
    void thumb.offsetWidth // 强制 reflow：让"恢复过渡 + 当前位置"先就位，下面改 transform 才平滑过渡而非瞬跳
  } else {
    thumb.style.transition = 'none'
  }
  thumb.style.width = `${pos.width}px`
  thumb.style.transform = `translateX(${pos.left}px)`
  thumb.style.opacity = '1'
}
function onResize() { placeThumb(curIndex(), false) }

// 切 tab（组件复用，仅更新而非重建）：同步切到本地示例消除骨架闪 + thumb 平滑滑动
// + 记录方向，真实数据再由 load() 后台静默覆盖。
watch(() => props.kind, (nk, ok) => {
  const ni = KIND_TABS.findIndex((t) => t.kind === nk)
  const oi = KIND_TABS.findIndex((t) => t.kind === ok)
  const dir = ni < oi ? -1 : 1
  swapDir.value = dir
  collection.value = SEED[nk] || SEED.agents
  keyword.value = ''
  activeCategory.value = '全部'
  pending.value = false
  nextTick(() => placeThumb(ni, true))
  playContentSwap(dir)
  load()
})

const iconMap: Record<string, Component> = {
  BadgeCheck, Bot, ChartNoAxesCombined, Clapperboard, CreditCard, Cpu, Database, FileHeart, FileText, House,
  Layers3, LayoutTemplate, Mail, Megaphone, NotebookTabs, Palette, PanelTop, Rows3,
  ShoppingBag, Sparkles, UserRoundCheck, WandSparkles
}
function resolveIcon(name: string) { return iconMap[name] || Sparkles }
function statusClass(item: MarketItem) {
  if (!item.enabled) return 'mk-card__status--soon'
  if (item.status === '热门' || item.featured) return 'mk-card__status--hot'
  return ''
}

// ══ 内置高质量示例内容（有后端真实数据时自动覆盖）══════════════════
const SEED: Record<string, MarketCollection> = {
  agents: {
    title: '行业助手', eyebrow: 'AI AGENTS', actionLabel: '启用',
    description: '能自主跑完整流程的 AI 工作者——自动调用技能与连接器，按行业把活从头干到尾。',
    categories: ['全部', '电商', '营销', '设计', '客服', '运营'],
    items: [
      { id: 'a1', name: '电商运营行业助手', category: '电商', description: '自动完成选品文案、主图详情与日常改图，一个行业助手顶半个运营。', icon: 'Bot', tags: ['选品', '出图', '上架'], credit_label: '按用量', status: '热门', enabled: true, featured: true },
      { id: 'a2', name: '内容营销行业助手', category: '营销', description: '围绕一个主题自动产出图文、短视频脚本与多平台分发文案。', icon: 'Megaphone', tags: ['图文', '脚本', '分发'], credit_label: '按用量', status: '热门', enabled: true, featured: true },
      { id: 'a3', name: '视觉设计行业助手', category: '设计', description: '从需求到成稿，自动产出 KV、海报、Banner 多版本备选。', icon: 'Palette', tags: ['KV', '海报', '多版本'], credit_label: '按用量', status: '可用', enabled: true, featured: false },
      { id: 'a4', name: '服饰上新行业助手', category: '电商', description: '平铺款式一键变模特大片，自动配文案与尺码表，整季上新。', icon: 'UserRoundCheck', tags: ['模特', '上新', '整季'], credit_label: '按用量', status: '可用', enabled: true, featured: false },
      { id: 'a5', name: '直播切片行业助手', category: '营销', description: '自动从直播与长视频里切爆款短视频，并配字幕封面。', icon: 'Clapperboard', tags: ['切片', '短视频', '字幕'], credit_label: '按用量', status: '可用', enabled: true, featured: false },
      { id: 'a6', name: '私域客服行业助手', category: '客服', description: '7×24 接待咨询、智能答疑回图、留资与转化跟进。', icon: 'Bot', tags: ['接待', '答疑', '转化'], credit_label: '按用量', status: '可用', enabled: true, featured: false },
      { id: 'a7', name: '家装方案行业助手', category: '设计', description: '按户型与预算，自动出多风格软装方案与效果图。', icon: 'House', tags: ['户型', '软装', '方案'], credit_label: '按用量', status: '可用', enabled: true, featured: false },
      { id: 'a8', name: '数据复盘行业助手', category: '运营', description: '汇总投放与销售数据，生成可视化日报与优化建议。', icon: 'ChartNoAxesCombined', tags: ['日报', '可视化', '建议'], credit_label: '按用量', status: '可用', enabled: true, featured: false },
      { id: 'a9', name: '跨境本地化行业助手', category: '运营', description: '图文一键多语言本地化，适配各国市场与合规要求。', icon: 'PanelTop', tags: ['多语言', '本地化', '合规'], credit_label: 'Pro 专享', status: '即将上线', enabled: false, featured: false }
    ]
  },
  tools: {
    title: '连接器与集成', eyebrow: 'CONNECTORS', actionLabel: '接入',
    description: 'MCP 标准的外部系统集成——给 AI 装上「双手」，把生成结果接进你的电商、协作与数据系统。',
    categories: ['全部', '电商平台', '协作办公', '存储', '数据', '支付', '开发'],
    items: [
      { id: 't1', name: '淘宝 / 天猫 上架连接器', category: '电商平台', description: '生成的主图与详情一键同步到店铺，自动套用平台规范上架。', icon: 'ShoppingBag', tags: ['淘宝', '天猫', '上架'], credit_label: '免费', status: '热门', enabled: true, featured: true },
      { id: 't2', name: '抖音 / 小红书 发布连接器', category: '电商平台', description: '成品图文与视频一键发布到抖音、小红书，支持定时排期。', icon: 'Megaphone', tags: ['抖音', '小红书', '排期'], credit_label: '免费', status: '可用', enabled: true, featured: false },
      { id: 't3', name: '飞书连接器', category: '协作办公', description: '生成完成自动推送飞书群与多维表格，团队协同收图。', icon: 'Mail', tags: ['飞书', '推送', '多维表'], credit_label: '免费', status: '可用', enabled: true, featured: false },
      { id: 't4', name: '企业微信连接器', category: '协作办公', description: '对接企业微信，把作品产出与客户沟通打通。', icon: 'Mail', tags: ['企微', '客户', '通知'], credit_label: '免费', status: '可用', enabled: true, featured: false },
      { id: 't5', name: '对象存储连接器', category: '存储', description: '成品自动归档到阿里云 OSS / 腾讯云 COS，统一资产管理。', icon: 'Database', tags: ['OSS', '归档', '资产'], credit_label: '免费', status: '可用', enabled: true, featured: false },
      { id: 't6', name: '商品数据库连接器', category: '数据', description: '读取你的商品库与订单库，按数据批量驱动生成。', icon: 'Database', tags: ['商品库', '批量', '数据'], credit_label: 'Pro 专享', status: '可用', enabled: true, featured: false },
      { id: 't7', name: '支付结算连接器', category: '支付', description: '对接微信支付与支付宝，用于内容分发与商业化结算。', icon: 'CreditCard', tags: ['微信支付', '支付宝', '结算'], credit_label: '免费', status: '可用', enabled: true, featured: false },
      { id: 't8', name: '开放 API 连接器', category: '开发', description: '用一套 REST API 把图像、视频生成能力接入你的系统。', icon: 'Cpu', tags: ['API', 'REST', '集成'], credit_label: 'Pro 专享', status: '热门', enabled: true, featured: true },
      { id: 't9', name: 'Webhook 连接器', category: '开发', description: '任务完成 Webhook 回调，把生成无缝嵌入你的工作流。', icon: 'PanelTop', tags: ['Webhook', '回调', '自动化'], credit_label: 'Pro 专享', status: '即将上线', enabled: false, featured: false }
    ]
  },
  skills: {
    title: '技能与工作流', eyebrow: 'SKILLS', actionLabel: '套用',
    description: '把「怎么做得专业」沉淀成可复用单元——行业 SOP、提示词工程与批处理工作流，给行业助手装上专业知识。',
    categories: ['全部', '行业SOP', '提示词', '工作流', '风格'],
    items: [
      { id: 's1', name: '电商爆款出图 SOP', category: '行业SOP', description: '从选品到主图详情的全套出图方法论，照做即出爆款。', icon: 'FileText', tags: ['电商', 'SOP', '爆款'], credit_label: '免费', status: '热门', enabled: true, featured: true },
      { id: 's2', name: '小红书种草工作流', category: '工作流', description: '选题 → 封面 → 图文 → 话题的一站式种草流程。', icon: 'NotebookTabs', tags: ['小红书', '种草', '流程'], credit_label: '免费', status: '可用', enabled: true, featured: false },
      { id: 's3', name: '服饰季节企划 SOP', category: '行业SOP', description: '按季度规划的服饰视觉企划与上新节奏方法。', icon: 'LayoutTemplate', tags: ['服饰', '企划', '上新'], credit_label: '免费', status: '可用', enabled: true, featured: false },
      { id: 's4', name: '高转化提示词包', category: '提示词', description: '覆盖主图、场景、详情的高转化中文灵感库。', icon: 'FileText', tags: ['提示词', '高转化', '中文'], credit_label: '免费', status: '热门', enabled: true, featured: true },
      { id: 's5', name: '批量改图工作流', category: '工作流', description: '按规则批量替换背景、文案与尺寸，百图一次跑完。', icon: 'Rows3', tags: ['批量', '规则', '自动'], credit_label: '按量计费', status: '可用', enabled: true, featured: false },
      { id: 's6', name: '品牌视觉规范技能', category: '风格', description: '锁定品牌色、字体与构图，让全店出图风格统一。', icon: 'Palette', tags: ['品牌', '规范', '统一'], credit_label: '免费', status: '可用', enabled: true, featured: false },
      { id: 's7', name: '节日营销日历 SOP', category: '行业SOP', description: '全年营销节点的视觉排期与成套出图方法。', icon: 'Megaphone', tags: ['节日', '排期', '营销'], credit_label: '免费', status: '可用', enabled: true, featured: false },
      { id: 's8', name: '详情页排版技能', category: '提示词', description: '依据卖点自动生成可上架的长图详情页排版。', icon: 'Rows3', tags: ['详情页', '排版', '长图'], credit_label: '免费', status: '可用', enabled: true, featured: false },
      { id: 's9', name: '视频分镜脚本技能', category: '工作流', description: '按主题生成分镜与口播脚本，衔接视频生成一气呵成。', icon: 'Clapperboard', tags: ['分镜', '脚本', '视频'], credit_label: 'Pro 专享', status: '即将上线', enabled: false, featured: false }
    ]
  }
}

// 首屏同步预填本地示例，避免骨架闪现；真实数据由 load() 静默覆盖
collection.value = SEED[props.kind] || SEED.agents
pending.value = false

async function load() {
  const targetKind = props.kind
  try {
    const res = await apiFetch<ApiResponse<MarketCollection>>(`/api/market/${targetKind}`, { toast: false })
    // 防竞态：仅当响应仍对应当前品类时才覆盖（快速切 tab 时旧响应不污染新内容）
    if (res?.data && props.kind === targetKind) collection.value = res.data
  } catch {
    // 保持已预填的本地示例
  } finally {
    if (!categories.value.includes(activeCategory.value)) activeCategory.value = '全部'
    pending.value = false
  }
}

function clearFilters() { keyword.value = ''; activeCategory.value = '全部' }
function openDetail(item: MarketItem) { detail.value = item }

function requireLogin() {
  navigateTo(`/login?redirect=${encodeURIComponent(route.fullPath || `/market/${props.kind}`)}`)
}

function act(item: MarketItem) {
  if (!item.enabled) return
  if (!loggedIn.value) return requireLogin()
  useItem(item)
}

async function useItem(item: MarketItem) {
  actingId.value = item.id
  try {
    const res = await apiFetch<ApiResponse<{ route?: string; message?: string }>>(`/api/market/items/${item.id}/use`, { method: 'POST' })
    notifySuccess(res?.data?.message || '已准备好', item.name)
    if (res?.data?.route) await navigateTo(res.data.route)
    else await navigateTo('/workspace')
  } catch {
    // 接口未就绪时，已登录用户直接进工作台开始创作
    await navigateTo('/workspace')
  } finally {
    actingId.value = ''
  }
}

async function favorite(item: MarketItem) {
  if (!loggedIn.value) return requireLogin()
  try {
    await apiFetch(`/api/market/items/${item.id}/favorite`, { method: 'POST', toast: false })
    notifySuccess('已收藏', item.name)
  } catch {
    notifyError('收藏失败', item.name)
  }
}

function onKeydown(e: KeyboardEvent) {
  if (e.key === 'Escape' && detail.value) detail.value = null
}

onMounted(() => {
  loggedIn.value = hasToken()
  load()
  nextTick(() => placeThumb(curIndex(), false))
  window.addEventListener('keydown', onKeydown)
  window.addEventListener('resize', onResize)
})

onBeforeUnmount(() => {
  if (process.client) {
    window.removeEventListener('keydown', onKeydown)
    window.removeEventListener('resize', onResize)
  }
})
</script>

<style scoped>
.mk { min-height: 100vh; background: var(--ds-bg); color: var(--ds-text); display: flex; flex-direction: column; }

/* ── 顶栏 ─────────────────────────────────────────── */
.mk-bar {
  position: sticky; top: 0; z-index: 20;
  display: flex; align-items: center; gap: 28px;
  padding: 14px clamp(20px, 5vw, 56px);
  background: color-mix(in srgb, var(--ds-bg) 86%, transparent);
  border-bottom: 1px solid var(--ds-border); backdrop-filter: blur(14px);
}
.mk-bar__nav { display: flex; align-items: center; gap: 6px; margin-left: 8px; }
.mk-bar__nav a {
  padding: 7px 12px; border-radius: 10px; color: var(--ds-muted);
  font-size: 14px; font-weight: 680; text-decoration: none; transition: color var(--ds-motion-fast) var(--ds-ease), background var(--ds-motion-fast) var(--ds-ease);
}
.mk-bar__nav a:hover { color: var(--ds-heading); background: var(--ds-surface-2); }
.mk-bar__actions { display: flex; align-items: center; gap: 10px; margin-left: auto; }
.mk-icon-btn {
  display: inline-flex; align-items: center; justify-content: center; width: 38px; height: 38px;
  border: 1px solid var(--ds-border); border-radius: 11px; background: var(--ds-surface); color: var(--ds-text); cursor: pointer;
  transition: border-color var(--ds-motion-fast) var(--ds-ease), color var(--ds-motion-fast) var(--ds-ease);
}
.mk-icon-btn:hover { border-color: var(--ds-accent); color: var(--ds-accent); }
.mk-link { color: var(--ds-muted); font-size: 14px; font-weight: 720; text-decoration: none; padding: 0 8px; cursor: pointer; background: none; border: 0; }
.mk-link:hover { color: var(--ds-heading); }
.mk-cta {
  display: inline-flex; align-items: center; min-height: 38px; padding: 0 18px; border-radius: 12px;
  background: var(--ds-primary); color: var(--ds-primary-text); font-size: 14px; font-weight: 800; text-decoration: none;
  transition: background var(--ds-motion-fast) var(--ds-ease);
}
.mk-cta:hover { background: var(--ds-primary-hover); }

/* ── 主体 ─────────────────────────────────────────── */
/* 顶部留白给悬浮导航（AppPublicNav，fixed 定位、高约 84px）腾出空间 */
.mk-main { flex: 1; width: 100%; max-width: 1200px; margin: 0 auto; padding: clamp(104px, 9vw, 124px) clamp(20px, 5vw, 56px) 48px; }

.mk-hero { text-align: center; margin-bottom: 30px; }
.mk-eyebrow { color: var(--ds-accent); font-size: 12px; font-weight: 760; letter-spacing: .2em; margin: 0 0 10px; }
.mk-hero h1 { margin: 0 auto 12px; max-width: 720px; color: var(--ds-heading); font-size: clamp(28px, 4vw, 40px); font-weight: 820; line-height: 1.15; letter-spacing: -.01em; }
.mk-hero__sub { margin: 0 auto; max-width: 580px; color: var(--ds-muted); font-size: 15px; line-height: 1.6; }
.mk-tabs { position: relative; display: inline-flex; gap: 6px; margin-top: 22px; padding: 5px; border: 1px solid var(--ds-border); border-radius: 12px; background: var(--ds-surface); max-width: 100%; overflow-x: auto; -webkit-overflow-scrolling: touch; }
/* 滑动 thumb：浅金块跟随激活 tab 左右滑动（苹果分段控件） */
.mk-tab-thumb { position: absolute; top: 5px; bottom: 5px; left: 0; width: 0; opacity: 0; border-radius: 9px; background: var(--ds-accent-soft); pointer-events: none; z-index: 0; transition: transform 440ms cubic-bezier(0.34, 1.12, 0.46, 1), width 440ms cubic-bezier(0.34, 1.12, 0.46, 1); }
.mk-tab { position: relative; z-index: 1; display: inline-flex; align-items: center; gap: 6px; padding: 8px 16px; border-radius: 9px; color: var(--ds-muted); font-size: 14px; font-weight: 720; text-decoration: none; white-space: nowrap; transition: color var(--ds-motion-fast) var(--ds-ease); }
.mk-tab:hover { color: var(--ds-heading); }
.mk-tab--on { color: var(--ds-accent-strong); }
.mk-tab--on:hover { color: var(--ds-accent-strong); }

/* 内容区切换：不再销毁重建 + 从透明淡入（会闪），改由 JS 在原地做「方向横移」的丝滑滑入，
   透明度几乎不降 → 无闪烁。这里只声明合成层提示，过渡参数由 playContentSwap 注入。 */
.mk-content { will-change: opacity, transform; }
@media (prefers-reduced-motion: reduce) {
  .mk-tab-thumb { transition: none !important; }
}

.mk-toolbar { display: flex; flex-wrap: wrap; align-items: center; gap: 14px; margin-bottom: 22px; }
.mk-search { display: flex; align-items: center; gap: 8px; flex: 0 0 300px; min-height: 36px; padding: 0 14px; border: 1px solid var(--ds-border); border-radius: 10px; background: var(--ds-surface); color: var(--ds-muted); transition: border-color var(--ds-motion-fast) var(--ds-ease), box-shadow var(--ds-motion-fast) var(--ds-ease); }
/* 聚焦：删掉「套着文字的内框」——容器自身矩形边线在聚焦时消失（透明）；
   只保留「最外面那一圈」柔和金色微光（纯模糊外晕，无硬边线），整体就一层外框，克制不土豪 */
.mk-search:focus-within {
  border-color: transparent;
  box-shadow: 0 0 6px color-mix(in srgb, var(--ds-accent) 18%, transparent),
              0 0 18px 3px color-mix(in srgb, var(--ds-accent) 11%, transparent);
}
/* border 用 !important：压过全局 `html body :where(input...){border:1px}` 基线，避免与容器边框叠成双层 */
.mk-search input { flex: 1; min-width: 0; border: 0 !important; background: none; outline: 0; color: var(--ds-text); font-size: 14px; -webkit-appearance: none; appearance: none; }
/* 去掉 type=search 的浏览器默认外观（自带边框 + 清除按钮），避免与容器边框重叠成双层 */
.mk-search input::-webkit-search-decoration,
.mk-search input::-webkit-search-cancel-button,
.mk-search input::-webkit-search-results-button,
.mk-search input::-webkit-search-results-decoration { -webkit-appearance: none; appearance: none; display: none; }
.mk-filters { display: flex; flex-wrap: wrap; gap: 8px; }
.mk-filter { min-height: 34px; padding: 0 16px; border: 1px solid var(--ds-border); border-radius: 999px; background: var(--ds-surface); color: var(--ds-muted); font-size: 13px; font-weight: 700; cursor: pointer; transition: color var(--ds-motion-fast) var(--ds-ease), background var(--ds-motion-fast) var(--ds-ease), border-color var(--ds-motion-fast) var(--ds-ease); }
.mk-filter:hover { color: var(--ds-heading); border-color: var(--ds-border-strong); }
.mk-filter--on { background: var(--ds-accent-soft); border-color: color-mix(in srgb, var(--ds-accent) 45%, var(--ds-border)); color: var(--ds-accent-strong); }

/* ── 卡片栅格 ─────────────────────────────────────── */
.mk-grid { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 16px; }
.mk-card {
  display: flex; flex-direction: column; gap: 10px; padding: 20px;
  border: 1px solid var(--ds-border); border-radius: 12px; background: var(--ds-surface);
  cursor: pointer; transition: transform var(--ds-motion) var(--ds-ease), box-shadow var(--ds-motion) var(--ds-ease), border-color var(--ds-motion) var(--ds-ease);
}
.mk-card:hover { transform: translateY(-2px); border-color: var(--ds-border-strong); box-shadow: var(--ds-shadow-lg); }
.mk-card--featured { border-color: color-mix(in srgb, var(--ds-accent) 38%, var(--ds-border)); }
.mk-card__top { display: flex; align-items: center; justify-content: space-between; }
.mk-card__icon { display: inline-flex; align-items: center; justify-content: center; width: 42px; height: 42px; border-radius: 12px; background: var(--ds-accent-soft); color: var(--ds-accent); }
.mk-card__icon--lg { width: 56px; height: 56px; flex: 0 0 auto; }
.mk-card__status { font-size: 11px; font-weight: 760; padding: 3px 9px; border-radius: 999px; border: 1px solid transparent; background: var(--ds-surface-2); color: var(--ds-muted); }
.mk-card__status--hot { background: color-mix(in srgb, var(--ds-accent) 16%, transparent); color: var(--ds-accent-strong, var(--ds-accent)); border-color: color-mix(in srgb, var(--ds-accent) 45%, transparent); }
.mk-card__status--soon { background: color-mix(in srgb, var(--ds-muted) 14%, transparent); color: var(--ds-muted); border-style: dashed; border-color: color-mix(in srgb, var(--ds-muted) 45%, transparent); }
.mk-card__cat { margin: 2px 0 0; color: var(--ds-accent); font-size: 11px; font-weight: 740; letter-spacing: .04em; }
.mk-card__name { margin: 0; color: var(--ds-heading); font-size: 16px; font-weight: 780; line-height: 1.25; }
.mk-card__desc { margin: 0; color: var(--ds-muted); font-size: 13px; line-height: 1.6; flex: 1; }
.mk-card__tags { display: flex; flex-wrap: wrap; gap: 6px; }
.mk-card__tags span { font-size: 11px; color: var(--ds-muted); padding: 2px 8px; border-radius: 7px; background: var(--ds-surface-2); }
.mk-card__foot { display: flex; align-items: center; justify-content: space-between; gap: 10px; margin-top: 4px; padding-top: 12px; border-top: 1px solid var(--ds-border); }
.mk-card__credit { color: var(--ds-heading); font-size: 13px; font-weight: 760; }
.mk-card__btns { display: flex; align-items: center; gap: 8px; }
.mk-fav { display: inline-flex; align-items: center; gap: 5px; justify-content: center; min-width: 34px; min-height: 34px; padding: 0 8px; border: 1px solid var(--ds-border); border-radius: 10px; background: var(--ds-surface); color: var(--ds-muted); cursor: pointer; transition: color var(--ds-motion-fast) var(--ds-ease), border-color var(--ds-motion-fast) var(--ds-ease); font-size: 13px; font-weight: 700; }
.mk-fav:hover { color: var(--ds-accent); border-color: var(--ds-accent); }
.mk-use { display: inline-flex; align-items: center; gap: 6px; min-height: 34px; padding: 0 14px; border: 0; border-radius: 10px; background: var(--ds-primary); color: var(--ds-primary-text); font-size: 13px; font-weight: 780; cursor: pointer; transition: background var(--ds-motion-fast) var(--ds-ease), opacity var(--ds-motion-fast) var(--ds-ease); }
.mk-use:hover:not(:disabled) { background: var(--ds-primary-hover); }
.mk-use:disabled { opacity: .55; cursor: not-allowed; }
.mk-spin { animation: mk-rot 1s linear infinite; }
@keyframes mk-rot { to { transform: rotate(360deg); } }

/* 骨架 */
.mk-card--skeleton { pointer-events: none; gap: 12px; }
.mk-card--skeleton span { display: block; border-radius: 8px; background: var(--ds-surface-2); animation: mk-pulse 1.3s ease-in-out infinite; }
.mk-card--skeleton span:nth-child(1) { width: 42px; height: 42px; border-radius: 12px; }
.mk-card--skeleton span:nth-child(2) { width: 60%; height: 16px; }
.mk-card--skeleton span:nth-child(3) { width: 100%; height: 38px; }
@keyframes mk-pulse { 50% { opacity: .5; } }

.mk-empty { display: grid; justify-items: center; gap: 8px; padding: 70px 20px; text-align: center; color: var(--ds-muted); }
.mk-empty strong { color: var(--ds-heading); font-size: 16px; }
.mk-empty span { font-size: 13px; }

.mk-note { display: flex; align-items: center; justify-content: center; gap: 7px; margin: 30px 0 0; color: var(--ds-muted); font-size: 13px; }
.mk-note strong { color: var(--ds-heading); font-weight: 760; }

.mk-footer { display: flex; align-items: center; justify-content: space-between; gap: 16px; flex-wrap: wrap; padding: 22px clamp(20px, 5vw, 56px); border-top: 1px solid var(--ds-border); color: var(--ds-muted); font-size: 13px; }

/* ── 详情弹窗 ─────────────────────────────────────── */
.mk-modal { position: fixed; inset: 0; z-index: 60; display: flex; align-items: center; justify-content: center; padding: 20px; background: rgba(20, 16, 10, .5); backdrop-filter: blur(4px); }
.mk-modal__panel { position: relative; width: 100%; max-width: 480px; padding: 26px; border: 1px solid var(--ds-border); border-radius: 12px; background: var(--ds-surface); box-shadow: 0 30px 70px rgba(0, 0, 0, .3); }
.mk-modal__close { position: absolute; top: 14px; right: 14px; display: inline-flex; padding: 6px; border: 0; border-radius: 9px; background: var(--ds-surface-2); color: var(--ds-muted); cursor: pointer; transition: color var(--ds-motion-fast) var(--ds-ease); }
.mk-modal__close:hover { color: var(--ds-heading); }
.mk-modal__head { display: flex; align-items: center; gap: 14px; margin-bottom: 16px; padding-right: 30px; }
.mk-modal__head h2 { margin: 2px 0 0; color: var(--ds-heading); font-size: 20px; font-weight: 800; }
.mk-modal__head .mk-card__status { margin-left: auto; align-self: flex-start; }
.mk-modal__desc { margin: 0 0 14px; color: var(--ds-text); font-size: 14px; line-height: 1.7; }
.mk-modal__tags { margin-bottom: 18px; }
.mk-modal__foot { display: flex; align-items: center; justify-content: space-between; gap: 12px; padding-top: 16px; border-top: 1px solid var(--ds-border); }
.mk-modal__foot .mk-card__credit { font-size: 15px; }
.mk-modal__foot .mk-use { min-height: 40px; padding: 0 18px; font-size: 14px; }
.mk-modal__foot .mk-fav { min-height: 40px; padding: 0 14px; }

.mk-fade-enter-active, .mk-fade-leave-active { transition: opacity var(--ds-motion) var(--ds-ease); }
.mk-fade-enter-from, .mk-fade-leave-to { opacity: 0; }

@media (max-width: 900px) { .mk-grid { grid-template-columns: repeat(2, minmax(0, 1fr)); } .mk-bar__nav { display: none; } }
@media (max-width: 560px) { .mk-grid { grid-template-columns: 1fr; } .mk-search { flex-basis: 100%; } }
</style>
