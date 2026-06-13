<template>
  <PixelShell
    :logo="siteLogo"
    :nav-items="userNavItems"
    :note="userShellNote"
    subtitle="作品详情"
    title="像素群岛"
    variant="user"
  >
    <div class="wd">
      <button type="button" class="wd-back" @click="router.push('/works')">
        <ArrowLeft :size="16" aria-hidden="true" />返回作品列表
      </button>

      <!-- 首屏加载骨架：大图 + 信息块 -->
      <div v-if="!loaded" class="wd-grid">
        <div class="wd-left">
          <AppSkeleton height="100%" radius="var(--ds-radius-card)" style="aspect-ratio: 1 / 1" />
          <div class="wd-actions">
            <AppSkeleton width="160px" height="44px" radius="var(--ds-radius-control)" />
            <AppSkeleton width="120px" height="44px" radius="var(--ds-radius-control)" />
          </div>
        </div>
        <div class="wd-info">
          <AppSkeleton width="60%" height="24px" />
          <AppSkeleton height="96px" radius="var(--ds-radius-card)" />
          <AppSkeleton height="120px" radius="var(--ds-radius-card)" />
          <AppSkeleton height="96px" radius="var(--ds-radius-card)" />
        </div>
      </div>

      <div v-else-if="work" class="wd-grid">
        <!-- Image + actions -->
        <div class="wd-left">
          <div class="wd-media">
            <img :src="work.image_url" :alt="work.title" />
            <button type="button" class="wd-zoom" aria-label="查看原图" title="查看原图" @click="openAsset(work.image_url)"><Maximize2 :size="16" aria-hidden="true" /></button>
          </div>
          <div class="wd-actions">
            <button type="button" class="wd-primary" @click="downloadOriginal(work)"><Download :size="16" aria-hidden="true" />下载原图</button>
            <button type="button" class="wd-reuse" @click="reuse"><RefreshCw :size="16" aria-hidden="true" />再次生成</button>
            <button type="button" class="wd-icon" :class="{ on: work.favorited }" :aria-label="work.favorited ? '取消收藏' : '收藏'" :title="work.favorited ? '取消收藏' : '收藏'" @click="favorite(work)">
              <Heart :size="17" :class="work.favorited ? 'wd-filled' : ''" aria-hidden="true" />
            </button>
            <div class="wd-more" @keydown.escape="showMore = false">
              <button type="button" class="wd-icon" :class="{ on: showMore }" aria-label="更多操作" title="更多" :aria-expanded="showMore" @click="showMore = !showMore">
                <MoreHorizontal :size="17" aria-hidden="true" />
              </button>
              <Transition name="wd-menu">
                <div v-if="showMore" class="wd-menu">
                  <NuxtLink to="/projects" class="wd-menu__item" @click="showMore = false"><FolderPlus :size="15" aria-hidden="true" />保存到项目</NuxtLink>
                  <button type="button" class="wd-menu__item" @click="shareWork(); showMore = false"><Share2 :size="15" aria-hidden="true" />复制链接</button>
                </div>
              </Transition>
            </div>
          </div>
        </div>

        <!-- Info -->
        <div class="wd-info">
          <div>
            <h1>{{ work.title }}</h1>
            <div class="wd-meta">
              <span>{{ sceneLabel(work.scene_code) }}</span><span>·</span><span>{{ formatDate(work.created_at) }}</span>
            </div>
          </div>

          <div class="wd-card">
            <div class="wd-card__head">
              <span>正向提示词</span>
              <button type="button" class="wd-copy" @click="copyPrompt(work.prompt)">
                <component :is="copied ? Check : Copy" :size="13" aria-hidden="true" />{{ copied ? '已复制' : '复制' }}
              </button>
            </div>
            <p class="wd-prompt">{{ work.prompt || '（无提示词记录）' }}</p>
          </div>

          <div v-if="work.negative_prompt || work.metadata?.negative_prompt" class="wd-card">
            <div class="wd-card__head"><span>反向提示词</span></div>
            <p class="wd-prompt muted">{{ work.negative_prompt || work.metadata?.negative_prompt }}</p>
          </div>

          <div class="wd-card">
            <div class="wd-card__head"><span>生成参数</span></div>
            <div class="wd-params">
              <div v-for="p in params" :key="p.label"><span>{{ p.label }}</span><strong>{{ p.value }}</strong></div>
            </div>
          </div>

          <div class="wd-card">
            <div class="wd-card__head"><span>图像工具</span></div>
            <div class="wd-tools">
              <NuxtLink v-for="t in tools" :key="t.label" :to="t.to">{{ t.label }}</NuxtLink>
            </div>
          </div>
        </div>
      </div>

      <div v-else class="wd-empty">
        <ImageIcon :size="34" aria-hidden="true" />
        <strong>未找到该作品</strong>
        <span>作品可能已被删除，或不属于当前账号。</span>
        <NuxtLink to="/works" class="wd-primary">返回作品列表</NuxtLink>
      </div>

      <!-- Related -->
      <div v-if="work && related.length" class="wd-related">
        <div class="wd-related__head">
          <h2>同类作品</h2>
          <NuxtLink to="/works">查看全部作品</NuxtLink>
        </div>
        <div class="wd-related__grid">
          <NuxtLink v-for="r in related" :key="r.id" :to="`/works/${r.id}`" class="wd-rel">
            <img :src="r.image_url" :alt="r.title" loading="lazy" />
            <span class="wd-rel__hover"><ArrowUpRight :size="18" aria-hidden="true" /></span>
          </NuxtLink>
        </div>
      </div>
    </div>
  </PixelShell>
</template>

<script setup lang="ts">
import { Download, Heart, FolderPlus, RefreshCw, Share2, MoreHorizontal, ArrowLeft, Maximize2, Copy, Check, ArrowUpRight, Image as ImageIcon } from 'lucide-vue-next'
import { userNavItems, userShellNote } from '../../utils/pixelNav'
import { studioSceneLabel } from '../../utils/studioCatalog'

definePageMeta({ middleware: ['auth'] })

const route = useRoute()
const router = useRouter()
const { apiFetch } = useApiClient()
const { notifySuccess } = useAppFeedback()
const siteLogo = '/brand/pixel-islands-logo.svg'

const works = ref<any[]>([])
const loaded = ref(false)
const copied = ref(false)
const showMore = ref(false)

function closeMore(event: Event) {
  if (!(event.target as HTMLElement)?.closest('.wd-more')) showMore.value = false
}
onMounted(() => { if (process.client) document.addEventListener('click', closeMore) })
onBeforeUnmount(() => { if (process.client) document.removeEventListener('click', closeMore) })

const work = computed(() => works.value.find((w) => String(w.id) === String(route.params.id)) || null)
const related = computed(() => works.value.filter((w) => w.id !== work.value?.id && (!work.value?.scene_code || w.scene_code === work.value?.scene_code)).slice(0, 4))
const params = computed(() => {
  const w = work.value
  if (!w) return []
  const cost = w.metadata?.estimated_cost
  return [
    { label: '模型', value: w.model_name || w.model || w.backend_id || w.metadata?.backend_id || '商业视觉模型' },
    { label: '行业场景', value: sceneLabel(w.scene_code) },
    { label: '画幅尺寸', value: w.resolution || '—' },
    { label: '任务编号', value: w.task_id ? `#${w.task_id}` : '—' },
    { label: '消耗积分', value: cost ? `${cost.amount} ${cost.unit || '积分'}` : '—' }
  ]
})
const tools = [
  { label: '高清放大 4x', to: '/upscale' },
  { label: '图像修复', to: '/repair' },
  { label: '背景消除', to: '/workspace?tool=remove-background' },
  { label: '再次生成', to: '/workspace' }
]

onMounted(load)

async function load() {
  try {
    const response = await apiFetch<any>('/api/me/works')
    works.value = response.data || []
  } finally {
    loaded.value = true
  }
}

async function favorite(w: any) {
  const response = await apiFetch<any>(`/api/me/works/${w.task_id}/favorite`, { method: 'POST' })
  const updated = response.data
  works.value = works.value.map((item) => (item.task_id === updated.task_id ? updated : item))
  notifySuccess(updated.favorited ? '已收藏作品' : '已取消收藏')
}

function reuse() {
  router.push(`/workspace?scene=${work.value?.scene_code || 'photo_studio'}`)
}

async function copyPrompt(text: string) {
  if (process.client && text) await navigator.clipboard?.writeText(text)
  copied.value = true
  setTimeout(() => (copied.value = false), 2000)
}

function shareWork() {
  if (process.client && work.value?.image_url) {
    navigator.clipboard?.writeText(work.value.image_url)
    notifySuccess('图片链接已复制')
  }
}

function openAsset(url: string) {
  if (process.client && url) window.open(url, '_blank')
}

// 会员档下载：走鉴权端点取「按会员档加水印」的图（免费=AI标识+品牌；可去标识会员=仅品牌）。
// 无干净副本(409)或失败时回退打开公开预览图（已带默认水印）。
const { baseURL } = useApiClient()
const { readToken } = useAuthToken()
async function downloadOriginal(w: any) {
  if (!process.client || !w) return
  if (!w.task_id) { openAsset(w.image_url); return }
  try {
    const token = readToken()
    const resp = await fetch(`${baseURL}/api/tasks/${w.task_id}/download?remove_ai=1`, {
      credentials: 'include',
      headers: token ? { Authorization: `Bearer ${token}` } : {}
    })
    if (!resp.ok) { openAsset(w.image_url); return }
    const blob = await resp.blob()
    const objURL = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = objURL
    a.download = `pixel-${w.task_id}.png`
    document.body.appendChild(a)
    a.click()
    a.remove()
    URL.revokeObjectURL(objURL)
  } catch {
    openAsset(w.image_url)
  }
}

function sceneLabel(value: string) {
  return studioSceneLabel(value)
}
function formatDate(value: string) {
  if (!value) return '-'
  const d = new Date(value)
  if (Number.isNaN(d.getTime())) return '-'
  return d.toLocaleString('zh-CN', { year: 'numeric', month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit' })
}
</script>

<style scoped>
.wd { max-width: 1100px; }
.wd-back {
  display: inline-flex; align-items: center; gap: 7px; margin-bottom: 20px; border: 0; background: transparent;
  color: var(--ds-muted); font-size: 13px; font-weight: 700; cursor: pointer; transition: color var(--ds-motion) var(--ds-ease);
}
.wd-back:hover { color: var(--ds-heading); }

.wd-grid { display: grid; grid-template-columns: 1.5fr 1fr; gap: 28px; align-items: start; }
.wd-left { display: grid; gap: 14px; }
.wd-media {
  position: relative; aspect-ratio: 1 / 1; overflow: hidden; border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-card); background: var(--ds-surface-2);
}
.wd-media img { width: 100%; height: 100%; object-fit: cover; display: block; }
.wd-zoom {
  position: absolute; top: 12px; right: 12px; display: inline-flex; align-items: center; justify-content: center;
  width: 36px; height: 36px; border: 0; border-radius: 10px; background: rgba(0,0,0,.35); color: #fff; cursor: pointer; backdrop-filter: blur(6px); transition: background var(--ds-motion-fast) var(--ds-ease);
}
.wd-zoom:hover { background: rgba(0,0,0,.5); }
.wd-actions { display: flex; align-items: center; gap: 8px; flex-wrap: wrap; }
.wd-primary {
  flex: 0 0 auto; max-width: 160px; display: inline-flex; align-items: center; justify-content: center; gap: 8px; min-height: 44px; padding: 0 18px;
  border: 0; border-radius: var(--ds-radius-control); background: var(--ds-primary); color: var(--ds-primary-text); font-size: 14px; font-weight: 760; text-decoration: none; cursor: pointer;
  transition: background var(--ds-motion) var(--ds-ease);
}
.wd-primary:hover { background: var(--ds-primary-hover); }
.wd-icon {
  display: inline-flex; align-items: center; justify-content: center; width: 44px; height: 44px; flex: 0 0 auto;
  border: 1px solid var(--ds-border); border-radius: var(--ds-radius-control); background: var(--ds-surface); color: var(--ds-muted); cursor: pointer;
  text-decoration: none; transition: background var(--ds-motion) var(--ds-ease), color var(--ds-motion) var(--ds-ease), border-color var(--ds-motion) var(--ds-ease);
}
.wd-icon:hover { background: var(--ds-surface-2); color: var(--ds-heading); }
.wd-icon:active { transform: scale(.92); }
.wd-icon.on { border-color: color-mix(in srgb, var(--ds-accent) 50%, var(--ds-border)); background: var(--ds-accent-soft); color: var(--ds-accent); }
.wd-filled { fill: currentColor; }
.wd-reuse {
  display: inline-flex; align-items: center; gap: 7px; min-height: 44px; padding: 0 16px; flex: 0 0 auto;
  border: 1px solid var(--ds-border); border-radius: var(--ds-radius-control);
  background: transparent; color: var(--ds-text); font-size: 13px; font-weight: 760; cursor: pointer;
  transition: background var(--ds-motion) var(--ds-ease), border-color var(--ds-motion) var(--ds-ease);
}
.wd-reuse:hover { background: var(--ds-surface-2); border-color: var(--ds-border-strong); }

/* 更多下拉 */
.wd-more { position: relative; flex: 0 0 auto; }
.wd-menu {
  position: absolute; top: calc(100% + 6px); right: 0; z-index: 10; min-width: 168px;
  display: grid; gap: 2px; padding: 6px;
  border: 1px solid var(--ds-border); border-radius: var(--ds-radius-card);
  background: var(--ds-surface); box-shadow: var(--ds-shadow-lg);
}
.wd-menu__item {
  display: flex; align-items: center; gap: 9px; min-height: 38px; padding: 0 10px;
  border: 0; border-radius: 8px; background: transparent; color: var(--ds-text);
  font-size: 13px; font-weight: 700; text-decoration: none; cursor: pointer; text-align: left;
  transition: background var(--ds-motion-fast) var(--ds-ease), color var(--ds-motion-fast) var(--ds-ease);
}
.wd-menu__item:hover { background: var(--ds-surface-2); color: var(--ds-heading); }
.wd-menu-enter-active, .wd-menu-leave-active { transition: opacity var(--ds-motion-fast) var(--ds-ease), transform var(--ds-motion-fast) var(--ds-ease); }
.wd-menu-enter-from, .wd-menu-leave-to { opacity: 0; transform: translateY(-6px); }

.wd-info { display: grid; gap: 16px; align-content: start; }
.wd-info h1 { margin: 0 0 6px; color: var(--ds-heading); font-size: 20px; font-weight: 760; line-height: 1.2; }
.wd-meta { display: flex; align-items: center; gap: 7px; color: var(--ds-muted); font-size: 13px; }
.wd-card { padding: 16px; border: 1px solid var(--ds-border); border-radius: var(--ds-radius-card); background: var(--ds-surface); }
.wd-card__head { display: flex; align-items: center; justify-content: space-between; margin-bottom: 10px; }
.wd-card__head span { color: var(--ds-muted); font-size: 12px; font-weight: 760; letter-spacing: .04em; text-transform: uppercase; }
.wd-copy { display: inline-flex; align-items: center; gap: 4px; border: 0; background: transparent; color: var(--ds-accent); font-size: 12px; font-weight: 700; cursor: pointer; }
.wd-copy:hover { text-decoration: underline; }
.wd-prompt { margin: 0; color: var(--ds-text); font-size: 13px; line-height: 1.7; }
.wd-prompt.muted { color: var(--ds-muted); }
.wd-params { display: grid; gap: 10px; }
.wd-params > div { display: flex; align-items: center; justify-content: space-between; }
.wd-params span { color: var(--ds-muted); font-size: 12px; }
.wd-params strong { color: var(--ds-heading); font-size: 13px; font-weight: 700; font-variant-numeric: tabular-nums; }
.wd-tools { display: grid; grid-template-columns: 1fr 1fr; gap: 8px; }
.wd-tools a {
  display: inline-flex; align-items: center; justify-content: center; min-height: 38px; border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-control); color: var(--ds-muted); font-size: 12px; font-weight: 700; text-decoration: none;
  transition: color var(--ds-motion) var(--ds-ease), border-color var(--ds-motion) var(--ds-ease), background var(--ds-motion) var(--ds-ease);
}
.wd-tools a:hover { color: var(--ds-accent-strong); border-color: color-mix(in srgb, var(--ds-accent) 40%, var(--ds-border)); background: var(--ds-accent-soft); }

.wd-empty { display: grid; justify-items: center; gap: 8px; padding: 72px 20px; text-align: center; color: var(--ds-muted); }
.wd-empty strong { color: var(--ds-heading); font-size: 16px; }
.wd-empty span { font-size: 13px; }
.wd-empty .wd-primary { flex: 0 0 auto; margin-top: 6px; }

.wd-related { margin-top: 32px; }
.wd-related__head { display: flex; align-items: center; justify-content: space-between; margin-bottom: 14px; }
.wd-related__head h2 { margin: 0; color: var(--ds-heading); font-size: 16px; font-weight: 760; }
.wd-related__head a { color: var(--ds-accent); font-size: 13px; font-weight: 700; text-decoration: none; }
.wd-related__head a:hover { text-decoration: underline; }
.wd-related__grid { display: grid; grid-template-columns: repeat(4, minmax(0, 1fr)); gap: 16px; }
.wd-rel {
  position: relative; aspect-ratio: 1 / 1; overflow: hidden; border: 1px solid var(--ds-border); border-radius: var(--ds-radius-card); background: var(--ds-surface-2);
  transition: transform var(--ds-motion) var(--ds-ease), box-shadow var(--ds-motion) var(--ds-ease), border-color var(--ds-motion) var(--ds-ease);
}
.wd-rel:hover { transform: translateY(-2px); border-color: var(--ds-border-strong); box-shadow: var(--ds-shadow-lg); }
.wd-rel img { width: 100%; height: 100%; object-fit: cover; transition: transform var(--ds-motion) var(--ds-ease); }
.wd-rel:hover img { transform: scale(1.03); }
.wd-rel__hover { position: absolute; inset: 0; display: flex; align-items: center; justify-content: center; background: rgba(0,0,0,.4); color: #fff; opacity: 0; transition: opacity var(--ds-motion-fast) var(--ds-ease); }
.wd-rel:hover .wd-rel__hover { opacity: 1; }

@media (max-width: 980px) {
  .wd-grid { grid-template-columns: 1fr; }
  .wd-related__grid { grid-template-columns: repeat(2, minmax(0, 1fr)); }
  /* 移动端 4 个操作按钮一行不折行：下载主按钮自适应，其余固定 */
  .wd-actions { flex-wrap: nowrap; }
  .wd-primary { flex: 1 1 auto; max-width: none; min-width: 0; padding: 0 12px; }
  .wd-reuse { padding: 0 12px; }
}
</style>
