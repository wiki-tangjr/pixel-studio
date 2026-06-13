<template>
  <PixelShell
    :logo="siteLogo"
    :nav-items="userNavItems"
    :note="userShellNote"
    subtitle="案例广场"
    title="像素群岛"
    variant="user"
  >
    <div class="gl">
      <div class="gl-head">
        <h1>案例广场</h1>
        <p>发现优质 AI 商业创作作品，找灵感、可复用</p>
      </div>

      <label class="gl-search">
        <Search :size="16" aria-hidden="true" />
        <input v-model="search" type="text" placeholder="搜索作品..." aria-label="搜索作品" />
      </label>

      <div class="gl-tags">
        <button v-for="t in tags" :key="t" type="button" :class="{ active: activeTag === t }" @click="activeTag = t">{{ t }}</button>
      </div>

      <div class="gl-grid">
        <article v-for="work in filtered" :key="work.id" class="gl-card group">
          <div class="gl-media">
            <img :src="work.img" :alt="work.title" loading="lazy" />
            <span class="gl-badge">{{ work.industry }}</span>
            <div class="gl-hover">
              <button type="button" :aria-label="liked.has(work.id) ? '取消点赞' : '点赞'" :title="liked.has(work.id) ? '取消点赞' : '点赞'" @click="toggleLike(work.id)">
                <Heart :size="16" :class="liked.has(work.id) ? 'gl-filled' : ''" aria-hidden="true" />
              </button>
              <button type="button" aria-label="下载" title="下载" @click="openAsset(work.img)"><Download :size="16" aria-hidden="true" /></button>
              <NuxtLink to="/workspace" aria-label="复用创作" title="复用创作"><RefreshCw :size="16" aria-hidden="true" /></NuxtLink>
            </div>
          </div>
          <div class="gl-body">
            <div class="gl-title">{{ work.title }}</div>
            <div class="gl-foot">
              <span class="gl-author">{{ work.author }}</span>
              <span class="gl-likes"><Heart :size="13" :class="liked.has(work.id) ? 'gl-filled gl-likes__on' : ''" aria-hidden="true" />{{ work.likes + (liked.has(work.id) ? 1 : 0) }}</span>
            </div>
          </div>
        </article>
      </div>

      <div v-if="filtered.length === 0" class="gl-empty">
        <ImageIcon :size="30" aria-hidden="true" />
        <strong>没有匹配的作品</strong>
        <span>试试其他关键词或分类。</span>
      </div>
    </div>
  </PixelShell>
</template>

<script setup lang="ts">
useHead({ title: '灵感画廊' })

import { Search, Heart, Download, RefreshCw, Image as ImageIcon } from 'lucide-vue-next'
import { userNavItems, userShellNote } from '../utils/pixelNav'

definePageMeta({ middleware: ['auth'] })

const siteLogo = '/brand/pixel-islands-logo.svg'
const show = (name: string) => `/generated-showcases/thumb/${name}-hero.jpg`

const tags = ['全部', '电商品牌', '服饰美妆', '影楼修图', '家装软装', '广告营销', '房旅空间']
const search = ref('')
const activeTag = ref('全部')
const liked = ref<Set<number>>(new Set())

const works = [
  { id: 1, title: '高端护肤品 KV', author: '林视觉', industry: '服饰美妆', likes: 218, img: show('china-brand-skincare-kv') },
  { id: 2, title: '女装模特大片', author: '李美妆', industry: '服饰美妆', likes: 176, img: show('china-fashion-model-campaign') },
  { id: 3, title: '北欧客厅效果图', author: '王空间', industry: '家装软装', likes: 142, img: show('china-interior-living-room') },
  { id: 4, title: '电商商品主图', author: '陈电商', industry: '电商品牌', likes: 203, img: show('china-ecommerce-product') },
  { id: 5, title: '美妆种草大片', author: '刘广告', industry: '广告营销', likes: 158, img: show('china-fashion-xiaohongshu-beauty') },
  { id: 6, title: '酒店大堂效果', author: '赵建筑', industry: '房旅空间', likes: 121, img: show('china-property-hotel-lobby') },
  { id: 7, title: '美妆人像精修', author: '孙影楼', industry: '服饰美妆', likes: 189, img: show('china-fashion-beauty') },
  { id: 8, title: '民宿氛围图', author: '周旅游', industry: '房旅空间', likes: 134, img: show('china-property-homestay') },
  { id: 9, title: '婚纱写真', author: '吴影楼', industry: '影楼修图', likes: 167, img: show('china-studio-wedding') },
  { id: 10, title: '茶饮产品图', author: '郑食品', industry: '电商品牌', likes: 95, img: show('china-brand-tea-drink') },
  { id: 11, title: '家电电商图', author: '杨科技', industry: '电商品牌', likes: 112, img: show('china-ecommerce-jd-appliance') },
  { id: 12, title: '包装样机展示', author: '钱设计', industry: '广告营销', likes: 148, img: show('china-brand-packaging-mockup') }
]

const filtered = computed(() => {
  const kw = search.value.trim().toLowerCase()
  return works.filter((w) => {
    if (activeTag.value !== '全部' && w.industry !== activeTag.value) return false
    if (kw && !`${w.title} ${w.author}`.toLowerCase().includes(kw)) return false
    return true
  })
})

function toggleLike(id: number) {
  const next = new Set(liked.value)
  if (next.has(id)) next.delete(id)
  else next.add(id)
  liked.value = next
}
function openAsset(url: string) {
  if (process.client && url) window.open(url, '_blank')
}
</script>

<style scoped>
.gl { min-width: 0; }
.gl-head { margin-bottom: 18px; }
.gl-head h1 { margin: 0 0 4px; color: var(--ds-heading); font-size: 22px; font-weight: 760; line-height: 1.1; }
.gl-head p { margin: 0; color: var(--ds-muted); font-size: 13px; }

.gl-search {
  display: flex; align-items: center; gap: 8px; width: 100%; max-width: 340px; min-height: 40px; padding: 0 12px; margin-bottom: 16px;
  border: 1px solid var(--ds-border); border-radius: var(--ds-radius-control); background: var(--ds-bg-soft); color: var(--ds-muted);
  transition: border-color var(--ds-motion) var(--ds-ease), box-shadow var(--ds-motion) var(--ds-ease), background var(--ds-motion) var(--ds-ease);
}
.gl-search:focus-within { border-color: color-mix(in srgb, var(--ds-accent) 46%, var(--ds-border)); background: var(--ds-surface); box-shadow: 0 0 0 4px color-mix(in srgb, var(--ds-accent) 10%, transparent); }
.gl-search input { flex: 1; min-width: 0; border: 0; background: transparent; outline: 0; color: var(--ds-text); font-size: 13px; font-weight: 600; }

.gl-tags { display: flex; align-items: center; gap: 8px; margin-bottom: 18px; flex-wrap: wrap; }
.gl-tags button {
  min-height: 32px; padding: 0 16px; border: 0; border-radius: 999px; background: var(--ds-surface-2); color: var(--ds-muted);
  font-size: 13px; font-weight: 720; cursor: pointer; transition: background var(--ds-motion) var(--ds-ease), color var(--ds-motion) var(--ds-ease);
}
.gl-tags button:hover { color: var(--ds-heading); }
.gl-tags button.active { background: var(--ds-accent-soft); color: var(--ds-accent-strong); }

.gl-grid { display: grid; grid-template-columns: repeat(4, minmax(0, 1fr)); gap: 16px; }
.gl-card { overflow: hidden; border: 1px solid var(--ds-border); border-radius: var(--ds-radius-card); background: var(--ds-surface); box-shadow: var(--ds-shadow); transition: transform var(--ds-motion) var(--ds-ease), box-shadow var(--ds-motion) var(--ds-ease), border-color var(--ds-motion) var(--ds-ease); }
.gl-card:hover { transform: translateY(-2px); border-color: var(--ds-border-strong); box-shadow: var(--ds-shadow-lg); }
.gl-media { position: relative; aspect-ratio: 1 / 1; overflow: hidden; background: var(--ds-surface-2); }
.gl-media img { width: 100%; height: 100%; object-fit: cover; display: block; transition: transform var(--ds-motion) var(--ds-ease); }
.gl-card:hover .gl-media img { transform: scale(1.03); }
.gl-badge { position: absolute; top: 8px; right: 8px; background: rgba(0,0,0,.42); color: #fff; font-size: 10px; padding: 2px 8px; border-radius: 999px; backdrop-filter: blur(4px); }
.gl-hover { position: absolute; inset: 0; display: flex; align-items: center; justify-content: center; gap: 8px; background: rgba(0,0,0,.42); opacity: 0; transition: opacity var(--ds-motion-fast) var(--ds-ease); }
.gl-card:hover .gl-hover { opacity: 1; }
.gl-hover button, .gl-hover a {
  display: inline-flex; align-items: center; justify-content: center; width: 34px; height: 34px; border: 0; border-radius: 10px;
  background: rgba(255,255,255,.2); color: #fff; cursor: pointer; text-decoration: none; transition: background var(--ds-motion-fast) var(--ds-ease);
}
.gl-hover button:hover, .gl-hover a:hover { background: rgba(255,255,255,.32); }
.gl-hover button:active, .gl-hover a:active { transform: scale(.92); }
.gl-body { padding: 12px 13px; }
.gl-title { color: var(--ds-heading); font-size: 13px; font-weight: 700; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.gl-foot { display: flex; align-items: center; justify-content: space-between; margin-top: 5px; }
.gl-author { color: var(--ds-muted); font-size: 12px; }
.gl-likes { display: inline-flex; align-items: center; gap: 4px; color: var(--ds-muted); font-size: 12px; }
.gl-filled { fill: currentColor; }
.gl-likes__on { color: var(--ds-accent); }

.gl-empty { display: grid; justify-items: center; gap: 7px; padding: 60px 20px; text-align: center; color: var(--ds-muted); }
.gl-empty strong { color: var(--ds-heading); font-size: 15px; }
.gl-empty span { font-size: 13px; }

@media (max-width: 1180px) { .gl-grid { grid-template-columns: repeat(3, minmax(0, 1fr)); } }
@media (max-width: 760px) { .gl-grid { grid-template-columns: repeat(2, minmax(0, 1fr)); } }

@media (hover: none) { .gl-hover { opacity: 1; } }
</style>
