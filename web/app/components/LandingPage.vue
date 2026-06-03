<template>
  <div class="fx min-h-screen bg-background" @mousemove="onPageMove">
    <!-- ══ NAV（原 proto-nav 悬浮导航样式，下滑收起 / 上滑出现）══════════ -->
    <div class="lp-navwrap" :class="{ 'lp-navwrap--hidden': navHidden }">
      <nav class="proto-nav" aria-label="像素工坊主导航">
        <div class="proto-brand">
          <NuxtLink class="proto-brand__logo" to="/" aria-label="返回首页">
            <img src="/brand/pixel-workshop-logo.svg" alt="" />
          </NuxtLink>
          <span class="proto-brand__text">
            <strong>{{ appName }}</strong>
            <small>AI Commercial Visual Studio</small>
          </span>
        </div>
        <div class="proto-nav__links">
          <NuxtLink to="/workspace">
            <LayoutDashboard :size="15" aria-hidden="true" />
            工作台
          </NuxtLink>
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
          <NuxtLink to="/showcases">
            <Images :size="15" aria-hidden="true" />
            案例库
          </NuxtLink>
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
    </div>

    <!-- ══ HERO ═══════════════════════════════════════════════════════════ -->
    <section class="lp-hero relative min-h-screen flex items-center overflow-hidden pt-16">
      <!-- ambient warm glow -->
      <div class="absolute inset-0 pointer-events-none overflow-hidden">
        <div class="lp-glow-a absolute top-1/4 left-1/4 w-[520px] h-[520px] bg-gold-300 rounded-full blur-[100px]" />
        <div class="lp-glow-b absolute bottom-1/4 right-1/3 w-[420px] h-[420px] bg-gold-200 rounded-full blur-[90px]" />
      </div>
      <!-- grid pattern -->
      <div class="absolute inset-0 pointer-events-none" :style="gridStyle" />

      <div class="relative z-10 w-full max-w-7xl mx-auto px-8 grid md:grid-cols-2 gap-12 items-center py-24">
        <!-- left copy -->
        <div>
          <div class="lp-fade-1 inline-flex items-center gap-2 bg-gold-50 dark:bg-gold-900/15 border border-gold-200/70 dark:border-gold-800/40 rounded-full px-4 py-1.5 mb-8">
            <span class="lp-pulse-dot w-1.5 h-1.5 rounded-full bg-gold-500 inline-block" />
            <span class="text-xs text-gold-700 dark:text-gold-300 tracking-wide font-medium">AI 商业图像生成平台</span>
          </div>

          <h1 class="lp-fade-2 font-bold text-foreground leading-[1.08] tracking-tight mb-6" style="font-size: clamp(42px, 6vw, 80px)">
            一秒生成
            <br />
            <span class="bg-clip-text text-transparent" :style="{ backgroundImage: 'linear-gradient(135deg, #EBD08A 0%, #CDA64E 45%, #B08A3C 100%)' }">
              商业级视觉
            </span>
          </h1>

          <p class="lp-fade-3 text-muted-foreground mb-10 leading-relaxed max-w-sm" style="font-size: clamp(15px, 1.2vw, 18px)">
            为电商、服饰、家装、广告等行业打造。输入提示词，秒级输出商业可用的高质量图片。
          </p>

          <div class="lp-fade-4 flex items-center gap-4 mb-12">
            <NuxtLink to="/register" class="lp-glow-md group flex items-center gap-2 bg-gold-600 hover:bg-gold-500 text-white px-7 py-3.5 rounded-full text-sm font-semibold transition-colors">
              免费开始使用
              <ArrowRight class="w-4 h-4 group-hover:translate-x-1 transition-transform" />
            </NuxtLink>
            <NuxtLink to="/workspace" class="group flex items-center gap-2.5 text-muted-foreground hover:text-foreground text-sm transition-colors">
              <span class="w-9 h-9 rounded-full border border-border flex items-center justify-center group-hover:border-gold-400 transition-colors">
                <span class="w-0 h-0 ml-0.5 border-t-[5px] border-t-transparent border-b-[5px] border-b-transparent border-l-[9px] border-l-gold-600" />
              </span>
              查看演示
            </NuxtLink>
          </div>

          <div class="lp-fade-5 flex items-center gap-6">
            <div v-for="tag in HERO_TAGS" :key="tag" class="flex items-center gap-1.5 text-xs text-muted-foreground">
              <Check class="w-3 h-3 text-gold-600 flex-shrink-0" />
              {{ tag }}
            </div>
          </div>
        </div>

        <!-- right: 3D floating image cards -->
        <div class="relative h-[580px] hidden md:block" style="perspective: 1000px">
          <div class="lp-hero-cards relative w-full h-full" :style="{ transform: `translate(${heroParallax.x}px, ${heroParallax.y}px)` }">
            <div
              v-for="(card, i) in HERO_CARDS"
              :key="card.tag"
              class="lp-hero-card-enter absolute"
              :style="cardOuterStyle(i)"
            >
              <div class="lp-hero-card relative w-full h-full rounded-2xl overflow-hidden border border-border shadow-[0_18px_48px_rgba(28,24,18,0.16)] cursor-pointer" :style="cardInnerStyle(i)">
                <img :src="card.img" :alt="card.tag" :loading="i < 2 ? 'eager' : 'lazy'" decoding="async" class="w-full h-full object-cover" />
                <div class="absolute inset-0 bg-gradient-to-t from-black/55 to-transparent" />
                <div class="absolute bottom-2.5 left-2.5">
                  <span class="text-[10px] bg-black/40 backdrop-blur text-white/90 px-2.5 py-1 rounded-full">{{ card.tag }}</span>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- scroll hint -->
      <div class="lp-scroll-hint absolute bottom-8 left-1/2 -translate-x-1/2 flex flex-col items-center gap-2 text-muted-foreground/60">
        <span class="text-[10px] tracking-[0.2em] uppercase">Scroll</span>
        <ChevronDown class="w-4 h-4" />
      </div>
    </section>

    <!-- ══ STATS ══════════════════════════════════════════════════════════ -->
    <section class="bg-stone-50 dark:bg-stone-900 border-b border-border py-16">
      <div class="max-w-5xl mx-auto px-8 grid grid-cols-2 md:grid-cols-4 gap-8 text-center">
        <div
          v-for="(stat, i) in STAT_DEFS"
          :key="stat.label"
          data-reveal
          data-stats
          :style="{ animationDelay: i * 0.08 + 's' }"
        >
          <div class="text-4xl font-bold text-foreground mb-1.5 tabular-nums">{{ statValues[i] }}</div>
          <div class="text-sm text-muted-foreground">{{ stat.label }}</div>
        </div>
      </div>
    </section>

    <!-- ══ CAPABILITIES（六大能力入口 · 强保留）═══════════════════════════ -->
    <section class="py-20 bg-background">
      <div class="max-w-7xl mx-auto px-8">
        <div data-reveal class="text-center mb-10">
          <div class="text-xs text-muted-foreground uppercase tracking-[0.2em] mb-3">核心能力</div>
          <h2 class="text-3xl font-bold text-foreground">六大创作能力，开箱即用</h2>
        </div>
        <div class="grid grid-cols-2 md:grid-cols-3 lg:grid-cols-6 gap-4">
          <NuxtLink
            v-for="(cap, i) in CAPABILITIES"
            :key="cap.title"
            :to="cap.to"
            data-reveal
            :style="{ animationDelay: i * 0.05 + 's' }"
            class="lp-cap-card group flex flex-col items-center text-center gap-2.5 rounded-2xl border border-border bg-card p-6 transition-all"
          >
            <span class="w-11 h-11 rounded-xl bg-gold-50 dark:bg-gold-600/15 flex items-center justify-center text-gold-600 dark:text-gold-400 transition-transform group-hover:scale-110">
              <component :is="cap.icon" class="w-5 h-5" />
            </span>
            <strong class="text-sm font-semibold text-foreground">{{ cap.title }}</strong>
            <span class="text-xs text-muted-foreground leading-relaxed">{{ cap.copy }}</span>
          </NuxtLink>
        </div>
      </div>
    </section>

    <!-- ══ MARQUEE GALLERY ════════════════════════════════════════════════ -->
    <section id="showcase" class="py-24 bg-background overflow-hidden scroll-mt-20">
      <div data-reveal class="text-center mb-12 px-8">
        <div class="text-xs text-muted-foreground uppercase tracking-[0.2em] mb-3">真实生成案例</div>
        <h2 class="text-4xl font-bold text-foreground">各行各业，一键生成</h2>
      </div>
      <div class="space-y-4">
        <div class="flex overflow-hidden gap-4 py-2 select-none">
          <div class="lp-marquee flex gap-4 flex-shrink-0">
            <div v-for="(item, i) in marqueeA" :key="'a' + i" class="group flex-shrink-0 w-56 h-40 rounded-2xl overflow-hidden relative">
              <img :src="item.img" :alt="item.label" loading="lazy" decoding="async" class="w-full h-full object-cover transition-transform duration-700 group-hover:scale-110" />
              <div class="absolute inset-0 bg-gradient-to-t from-black/70 via-transparent to-transparent opacity-0 group-hover:opacity-100 transition-opacity duration-300" />
              <div class="absolute bottom-0 left-0 right-0 p-3 translate-y-2 opacity-0 group-hover:translate-y-0 group-hover:opacity-100 transition-all duration-300">
                <span class="text-white text-xs font-medium">{{ item.label }}</span>
              </div>
            </div>
          </div>
        </div>
        <div class="flex overflow-hidden gap-4 py-2 select-none">
          <div class="lp-marquee lp-marquee-rev flex gap-4 flex-shrink-0">
            <div v-for="(item, i) in marqueeB" :key="'b' + i" class="group flex-shrink-0 w-56 h-40 rounded-2xl overflow-hidden relative">
              <img :src="item.img" :alt="item.label" loading="lazy" decoding="async" class="w-full h-full object-cover transition-transform duration-700 group-hover:scale-110" />
              <div class="absolute inset-0 bg-gradient-to-t from-black/70 via-transparent to-transparent opacity-0 group-hover:opacity-100 transition-opacity duration-300" />
              <div class="absolute bottom-0 left-0 right-0 p-3 translate-y-2 opacity-0 group-hover:translate-y-0 group-hover:opacity-100 transition-all duration-300">
                <span class="text-white text-xs font-medium">{{ item.label }}</span>
              </div>
            </div>
          </div>
        </div>
      </div>
    </section>

    <!-- ══ FEATURES ═══════════════════════════════════════════════════════ -->
    <section id="features" class="lp-features py-32 overflow-hidden scroll-mt-16">
      <div class="max-w-6xl mx-auto px-8 space-y-28">
        <div
          v-for="(f, i) in FEATURES"
          :key="f.tag"
          data-reveal
          class="grid md:grid-cols-2 gap-16 items-center"
          :class="{ 'md:[direction:rtl]': f.reverse }"
        >
          <div :class="f.reverse ? '[direction:ltr]' : ''">
            <div class="text-xs text-gold-600 dark:text-gold-400 uppercase tracking-[0.18em] mb-5 font-semibold">{{ f.tag }}</div>
            <h3 class="font-bold text-foreground mb-6 whitespace-pre-line leading-[1.1] tracking-tight" style="font-size: clamp(32px, 4vw, 52px)">{{ f.title }}</h3>
            <p class="text-muted-foreground leading-relaxed text-base max-w-sm">{{ f.desc }}</p>
            <NuxtLink to="/register" class="lp-arrow group mt-8 inline-flex items-center gap-2 text-gold-600 dark:text-gold-400 hover:text-gold-500 text-sm font-medium transition-colors">
              立即体验 <ArrowRight class="w-4 h-4 transition-transform group-hover:translate-x-1" />
            </NuxtLink>
          </div>
          <div
            class="lp-tilt relative rounded-3xl overflow-hidden shadow-[0_24px_60px_rgba(28,24,18,0.14)] border border-border"
            @mousemove="(e) => tiltMove(e, 7)"
            @mouseleave="tiltLeave"
          >
            <div class="aspect-[4/3]">
              <img :src="f.img" :alt="f.tag" loading="lazy" decoding="async" class="w-full h-full object-cover" />
              <div class="absolute inset-0 opacity-25" :style="{ backgroundImage: 'linear-gradient(135deg, rgba(176,122,30,0.18) 0%, transparent 60%)' }" />
            </div>
          </div>
        </div>
      </div>
    </section>

    <!-- ══ INDUSTRIES ═════════════════════════════════════════════════════ -->
    <section id="industries" class="py-24 bg-stone-50 dark:bg-stone-900 scroll-mt-16">
      <div class="max-w-7xl mx-auto px-8">
        <div data-reveal class="text-center mb-14">
          <div class="text-xs text-muted-foreground uppercase tracking-[0.2em] mb-3">应用场景</div>
          <h2 class="text-4xl font-bold text-foreground">覆盖主流行业</h2>
        </div>

        <div class="grid grid-cols-2 md:grid-cols-3 gap-4">
          <div
            v-for="(ind, i) in INDUSTRIES"
            :key="ind.name"
            data-reveal
            :style="{ animationDelay: i * 0.07 + 's' }"
          >
            <NuxtLink
              :to="ind.to"
              class="lp-tilt group relative block rounded-2xl overflow-hidden cursor-pointer border border-border/50"
              @mousemove="(e) => tiltMove(e, 6)"
              @mouseleave="tiltLeave"
            >
              <div class="aspect-[4/3]">
                <img :src="ind.img" :alt="ind.name" loading="lazy" decoding="async" class="w-full h-full object-cover transition-transform duration-700 group-hover:scale-105" />
                <div class="absolute inset-0 bg-gradient-to-t from-black/75 via-black/10 to-transparent" />
                <div class="absolute bottom-0 left-0 right-0 p-5">
                  <div class="text-white font-semibold text-lg mb-1">{{ ind.name }}</div>
                  <div class="text-white/50 text-xs leading-relaxed">{{ ind.desc }}</div>
                </div>
                <div class="absolute top-3 right-3 opacity-0 group-hover:opacity-100 transition-opacity duration-300">
                  <span class="w-8 h-8 rounded-full bg-white/10 backdrop-blur border border-white/20 flex items-center justify-center">
                    <ArrowRight class="w-3.5 h-3.5 text-white" />
                  </span>
                </div>
              </div>
            </NuxtLink>
          </div>
        </div>
      </div>
    </section>

    <!-- ══ PRICING ════════════════════════════════════════════════════════ -->
    <section id="pricing" class="py-24 bg-background scroll-mt-16">
      <div class="max-w-5xl mx-auto px-8">
        <div data-reveal class="text-center mb-14">
          <div class="text-xs text-muted-foreground uppercase tracking-[0.2em] mb-3">价格方案</div>
          <h2 class="text-4xl font-bold text-foreground">灵活选择，按需升级</h2>
        </div>

        <div class="grid md:grid-cols-3 gap-5 items-stretch">
          <div
            v-for="(plan, i) in PLANS"
            :key="plan.name"
            data-reveal
            :style="{ animationDelay: i * 0.1 + 's' }"
          >
            <div
              class="lp-plan relative rounded-2xl p-7 border h-full flex flex-col"
              :class="plan.hot ? 'fx-dark bg-stone-900 dark:bg-stone-800 border-gold-700/50' : 'bg-card border-border'"
            >
              <div v-if="plan.hot" class="absolute -top-3.5 left-1/2 -translate-x-1/2 bg-gold-600 text-white text-xs px-4 py-1 rounded-full font-medium">
                最受欢迎
              </div>
              <div class="text-xs font-semibold tracking-widest uppercase mb-3" :class="plan.hot ? 'text-gold-400' : 'text-muted-foreground'">
                {{ plan.name }}
              </div>
              <div class="mb-7" :class="plan.hot ? 'text-white' : 'text-foreground'">
                <span class="text-5xl font-bold">¥{{ plan.price }}</span>
                <span class="text-sm text-muted-foreground ml-1">/月</span>
              </div>
              <div class="space-y-3 mb-8 flex-1">
                <div v-for="feat in plan.features" :key="feat" class="flex items-center gap-2.5">
                  <span class="w-4 h-4 rounded-full flex items-center justify-center flex-shrink-0" :class="plan.hot ? 'bg-gold-600/20' : 'bg-muted'">
                    <Check class="w-2.5 h-2.5" :class="plan.hot ? 'text-gold-400' : 'text-gold-600'" />
                  </span>
                  <span class="text-sm" :class="plan.hot ? 'text-white/65' : 'text-muted-foreground'">{{ feat }}</span>
                </div>
              </div>
              <NuxtLink
                to="/register"
                class="lp-plan-btn w-full py-3 rounded-xl text-sm font-semibold transition-all text-center"
                :class="plan.hot ? 'bg-gold-600 hover:bg-gold-500 text-white' : 'border border-border hover:border-gold-400 text-foreground'"
              >
                立即开始
              </NuxtLink>
            </div>
          </div>
        </div>
      </div>
    </section>

    <!-- ══ FAQ ════════════════════════════════════════════════════════════ -->
    <section class="py-20 bg-stone-50 dark:bg-stone-900">
      <div class="max-w-2xl mx-auto px-8">
        <div data-reveal class="text-center mb-12">
          <h2 class="text-3xl font-bold text-foreground">常见问题</h2>
        </div>
        <div class="space-y-3">
          <div v-for="(faq, i) in FAQS" :key="i" data-reveal class="border border-border rounded-xl overflow-hidden bg-card">
            <button
              type="button"
              class="w-full flex items-center justify-between px-5 py-4 text-left hover:bg-muted/40 transition-colors"
              :aria-expanded="openFaq === i"
              @click="toggleFaq(i)"
            >
              <span class="text-sm font-medium text-foreground pr-4">{{ faq.q }}</span>
              <ChevronDown class="w-4 h-4 text-muted-foreground flex-shrink-0 transition-transform duration-300" :class="{ 'rotate-180': openFaq === i }" />
            </button>
            <div class="lp-faq-wrap" :class="{ open: openFaq === i }">
              <div class="lp-faq-inner">
                <div class="px-5 pb-5 pt-1 text-sm text-muted-foreground leading-relaxed border-t border-border">{{ faq.a }}</div>
              </div>
            </div>
          </div>
        </div>
      </div>
    </section>

    <!-- ══ CTA ════════════════════════════════════════════════════════════ -->
    <section class="lp-cta py-28 relative overflow-hidden">
      <div class="absolute inset-0 pointer-events-none">
        <div class="lp-glow-cta absolute top-1/2 left-1/2 -translate-x-1/2 -translate-y-1/2 w-[700px] h-[300px] bg-gold-300 rounded-full blur-[90px]" />
      </div>
      <div class="relative z-10 max-w-3xl mx-auto px-8">
        <div data-reveal class="lp-cta-card text-center">
          <h2 class="font-bold text-foreground mb-5 leading-tight tracking-tight" style="font-size: clamp(34px, 5vw, 58px)">
            开启你的
            <br />
            <span class="bg-clip-text text-transparent" :style="{ backgroundImage: 'linear-gradient(135deg, #EBD08A 0%, #CDA64E 45%, #B08A3C 100%)' }">
              AI 视觉创作
            </span>
          </h2>
          <p class="text-muted-foreground mb-10 text-base">注册即送 100 积分 · 无需信用卡 · 立即体验</p>
          <NuxtLink to="/register" class="lp-glow-lg group inline-flex items-center gap-3 bg-gold-600 hover:bg-gold-500 text-white px-9 py-4 rounded-full text-base font-semibold transition-colors">
            免费注册开始
            <span class="lp-cta-arrow inline-flex"><ArrowRight class="w-5 h-5" /></span>
          </NuxtLink>
        </div>
      </div>
    </section>

    <!-- ══ FOOTER ═════════════════════════════════════════════════════════ -->
    <footer class="lp-footer py-10">
      <div class="max-w-7xl mx-auto px-8 flex flex-col md:flex-row items-center justify-between gap-4">
        <div class="flex items-center gap-2.5">
          <span class="w-6 h-6 rounded-md bg-gold-600 flex items-center justify-center">
            <Sparkles class="w-3.5 h-3.5 text-white" />
          </span>
          <span class="text-sm text-foreground font-medium">{{ appName }}</span>
        </div>
        <div class="flex items-center gap-8">
          <template v-for="link in FOOTER_LINKS" :key="link.label">
            <NuxtLink v-if="link.to" :to="link.to" class="text-xs text-muted-foreground hover:text-foreground transition-colors">{{ link.label }}</NuxtLink>
            <button v-else type="button" class="text-xs text-muted-foreground hover:text-foreground transition-colors" @click="scrollToId(link.id!)">{{ link.label }}</button>
          </template>
        </div>
        <div class="text-xs text-muted-foreground/70">© 2026 {{ appName }} · 内容由 AI 生成，请遵守平台与版权规范</div>
      </div>
    </footer>
  </div>
</template>

<script setup lang="ts">
import {
  ArrowRight,
  ArrowUpRight,
  Sparkles,
  Check,
  ChevronDown,
  ImagePlus,
  Eraser,
  Maximize,
  Layers3,
  Images,
  CreditCard,
  LayoutDashboard,
  Store,
  Bot,
  Grid2X2,
  Gift,
  MonitorDown,
  BookOpen
} from 'lucide-vue-next'

const { publicApiURL } = usePublicApi()

const { data: publicConfig } = await useFetch<any>(publicApiURL('/api/public/config'), {
  key: 'landing-public-config',
  default: () => ({ app_name: '像素工坊' }),
  transform: (response) => response.data
})
const appName = computed(() => publicConfig.value?.app_name || '像素工坊')

const showcase = (name: string) => `/generated-showcases/thumb/${name}-hero.jpg`

const FOOTER_LINKS: Array<{ label: string; id?: string; to?: string }> = [
  { label: '产品特性', id: 'features' },
  { label: '行业场景', id: 'industries' },
  { label: '价格方案', id: 'pricing' },
  { label: '帮助文档', to: '/docs' }
]

const HERO_TAGS = ['无需设计基础', '3 秒极速生成', '商业授权保障']

const HERO_CARDS = [
  { img: showcase('china-fashion-beauty'), tag: '服饰美妆' },
  { img: showcase('china-studio-indoor-portrait'), tag: '影楼修图' },
  { img: showcase('china-interior-soft-decor'), tag: '家装软装' },
  { img: showcase('china-ecommerce-product'), tag: '电商品牌' },
  { img: showcase('china-brand-skincare-kv'), tag: '护肤精修' },
  { img: showcase('china-property-homestay'), tag: '房旅空间' }
]

const CARD_CONFIGS = [
  { top: '2%', left: '4%', w: '50%', h: '44%', ry: -6, rx: 3, z: 1 },
  { top: '1%', right: '1%', w: '44%', h: '37%', ry: 5, rx: -2, z: 2 },
  { top: '40%', left: '0%', w: '38%', h: '33%', ry: -8, rx: 4, z: 1 },
  { top: '36%', left: '36%', w: '58%', h: '40%', ry: 4, rx: -3, z: 3 },
  { bottom: '3%', left: '6%', w: '36%', h: '28%', ry: -5, rx: 2, z: 1 },
  { bottom: '1%', right: '1%', w: '32%', h: '26%', ry: 6, rx: -4, z: 2 }
]

function cardOuterStyle(i: number) {
  const c = CARD_CONFIGS[i]
  return {
    top: c.top,
    left: c.left,
    right: c.right,
    bottom: c.bottom,
    width: c.w,
    height: c.h,
    zIndex: c.z,
    animationDelay: `${i * 0.05}s`
  } as Record<string, string | number>
}
function cardInnerStyle(i: number) {
  const c = CARD_CONFIGS[i]
  return { '--ry': `${c.ry}deg`, '--rx': `${c.rx}deg` } as Record<string, string>
}

const marqueeA = (() => {
  const items = [
    { img: showcase('china-ecommerce-product'), label: '电商商品主图' },
    { img: showcase('china-fashion-model-campaign'), label: '时尚人像大片' },
    { img: showcase('china-interior-living-room'), label: '家装效果图' },
    { img: showcase('china-ecommerce-taobao-fashion'), label: '淘宝服饰主图' },
    { img: showcase('china-brand-skincare-kv'), label: '护肤品精修' },
    { img: showcase('china-property-hotel-lobby'), label: '酒店空间' },
    { img: showcase('china-brand-tea-drink'), label: '饮品特写' },
    { img: showcase('china-fashion-beauty'), label: '美妆人像' }
  ]
  return [...items, ...items]
})()

const marqueeB = (() => {
  const items = [
    { img: showcase('china-ecommerce-jd-appliance'), label: '家电电商' },
    { img: showcase('china-interior-kitchen'), label: '厨房空间' },
    { img: showcase('china-brand-shopping-festival'), label: '大促创意' },
    { img: showcase('china-property-bedroom-cover'), label: '卧室场景' },
    { img: showcase('china-brand-packaging-mockup'), label: '包装样机' },
    { img: showcase('china-ecommerce-livestream'), label: '直播带货' },
    { img: showcase('china-interior-soft-decor'), label: '家装软装' },
    { img: showcase('china-studio-outdoor-portrait'), label: '外景人像' }
  ]
  return [...items, ...items]
})()

const FEATURES = [
  { tag: '极速生成', title: '输入想法\n秒级成图', desc: '描述你的创意，AI 即刻理解并生成。从构思到成图，最快 3 秒完成，批量生成无需排队。', img: showcase('china-ecommerce-product'), reverse: false },
  { tag: '商业品质', title: '专业级视觉\n商业即用', desc: '基于真实商业需求训练，生成结果符合行业审美标准。专业版含商业授权，直接投入使用。', img: showcase('china-fashion-model-campaign'), reverse: true },
  { tag: '深度覆盖', title: '6 大行业\n深度适配', desc: '电商、服饰美妆、影楼、家装、广告营销、房旅空间，每个行业均有专属模型与预设参数。', img: showcase('china-interior-living-room'), reverse: false }
]

const INDUSTRIES = [
  { name: '电商品牌', desc: '产品主图 · 详情页 · 营销物料', img: showcase('china-ecommerce-taobao-fashion'), to: '/workspace?type=image_generate' },
  { name: '服饰美妆', desc: '模特图 · 产品图 · 种草内容', img: showcase('china-fashion-beauty'), to: '/workspace?type=image_generate' },
  { name: '影楼修图', desc: '人像精修 · 风格创作 · 批量处理', img: showcase('china-studio-family-portrait'), to: '/repair' },
  { name: '家装软装', desc: '效果图 · 场景图 · 软装搭配', img: showcase('china-interior-tea-room'), to: '/workspace?type=image_generate' },
  { name: '房旅空间', desc: '建筑效果图 · 室内设计 · 旅游素材', img: showcase('china-property-hotel-lobby'), to: '/workspace?type=image_generate' },
  { name: '广告营销', desc: '创意图 · Banner · 海报设计', img: showcase('china-brand-shopping-festival'), to: '/workspace?type=image_generate' }
]

const PLANS = [
  { name: '入门版', price: '99', features: ['500 积分/月', '基础模型', '标清生成', '个人使用', '邮件支持'], hot: false },
  { name: '专业版', price: '299', features: ['2,000 积分/月', '全部模型', '高清生成', '商业授权', '优先支持', 'API 接入'], hot: true },
  { name: '企业版', price: '999', features: ['10,000 积分/月', '专属模型', '超高清生成', '商业授权', '专属客服', '私有部署'], hot: false }
]

const FAQS = [
  { q: '像素工坊适合哪些行业？', a: '适用于电商、服饰美妆、影楼摄影、家装、广告营销等多个行业，支持产品图、场景图、营销物料、人像精修等多种创作需求。' },
  { q: '积分是如何计算和消耗的？', a: '积分按生成任务消耗，不同模型和清晰度消耗不同。标清消耗较少，高清和超高清消耗更多。积分当月有效，累计不过期。' },
  { q: '生成的图片有商业授权吗？', a: '专业版及以上套餐生成的图片拥有完整商业授权，可用于商业项目、广告投放、产品销售等一切商业用途。' },
  { q: '是否支持 API 接入和私有部署？', a: '专业版支持 API 接入，企业版支持私有化部署，满足企业级安全与合规需求，可与现有工作流深度集成。' }
]

const CAPABILITIES = [
  { title: '图片生成', copy: '文生图 / 图生图', icon: ImagePlus, to: '/workspace' },
  { title: '图像修复', copy: '旧照 / 商品 / 人像', icon: Eraser, to: '/repair' },
  { title: '高清放大', copy: '1K / 2K / 4K', icon: Maximize, to: '/upscale' },
  { title: '项目库', copy: '任务与素材沉淀', icon: Layers3, to: '/projects' },
  { title: '作品资产', copy: '复用与收藏', icon: Images, to: '/works' },
  { title: '充值套餐', copy: '算力点与订单', icon: CreditCard, to: '/billing' }
]

const STAT_DEFS = [
  { to: 20000, suffix: '+', decimal: false, label: '企业用户' },
  { to: 5000000, suffix: '+', decimal: false, label: '图片生成量' },
  { to: 99.9, suffix: '%', decimal: true, label: '服务稳定性' },
  { to: 3, suffix: 's', decimal: false, label: '平均生成速度' }
]

function formatStat(val: number, to: number, decimal: boolean) {
  if (to >= 1000000) return `${(val / 10000).toFixed(0)}万`
  if (to >= 10000) return `${(val / 10000).toFixed(1)}万`
  if (decimal) return val.toFixed(1)
  return Math.floor(val).toLocaleString()
}
const finalStat = (d: (typeof STAT_DEFS)[number]) => formatStat(d.to, d.to, d.decimal) + d.suffix

// SSR / 无 JS 安全：默认展示最终值
const statValues = ref(STAT_DEFS.map(finalStat))
let statsStarted = false

function animateStats() {
  if (statsStarted) return
  statsStarted = true
  statValues.value = STAT_DEFS.map((d) => formatStat(0, d.to, d.decimal) + d.suffix) // 进入视口瞬间归零再滚动
  const duration = 1800
  let start: number | null = null
  const step = (ts: number) => {
    if (start === null) start = ts
    const p = Math.min((ts - start) / duration, 1)
    const eased = 1 - Math.pow(1 - p, 4)
    statValues.value = STAT_DEFS.map((d) => formatStat(eased * d.to, d.to, d.decimal) + d.suffix)
    if (p < 1) requestAnimationFrame(step)
  }
  requestAnimationFrame(step)
}

const openFaq = ref<number | null>(0)
function toggleFaq(i: number) {
  openFaq.value = openFaq.value === i ? null : i
}

// 锚点平滑滚动
function scrollToId(id: string) {
  if (!process.client) return
  document.getElementById(id)?.scrollIntoView({ behavior: 'smooth', block: 'start' })
}

// Hero 指针视差（rAF 节流 + 仅首屏内更新，避免滚动后还在重渲染卡顿）
const heroParallax = reactive({ x: 0, y: 0 })
let parallaxTicking = false
function onPageMove(e: MouseEvent) {
  if (parallaxTicking) return
  // 已滚过首屏（Hero 离开视口）就不再更新，省掉无谓的重渲染
  if (typeof window !== 'undefined' && window.scrollY > window.innerHeight) return
  parallaxTicking = true
  const cx = e.clientX
  const cy = e.clientY
  requestAnimationFrame(() => {
    heroParallax.x = (cx / window.innerWidth - 0.5) * 24
    heroParallax.y = (cy / window.innerHeight - 0.5) * 16
    parallaxTicking = false
  })
}

// 顶部悬浮导航：下滑收起、上滑出现（rAF 节流）
const navHidden = ref(false)
let lastScrollY = 0
let navTicking = false
function onNavScroll() {
  if (navTicking) return
  navTicking = true
  requestAnimationFrame(() => {
    const y = window.scrollY || 0
    if (y < 80) navHidden.value = false
    else if (y > lastScrollY + 6) navHidden.value = true
    else if (y < lastScrollY - 6) navHidden.value = false
    lastScrollY = y
    navTicking = false
  })
}

// TiltCard：指针跟随的 3D 倾斜（features / industries）
function tiltMove(e: MouseEvent, strength = 10) {
  const el = e.currentTarget as HTMLElement
  const r = el.getBoundingClientRect()
  const px = (e.clientX - r.left) / r.width - 0.5
  const py = (e.clientY - r.top) / r.height - 0.5
  el.style.transform = `perspective(1000px) rotateX(${-py * strength}deg) rotateY(${px * strength}deg)`
}
function tiltLeave(e: MouseEvent) {
  ;(e.currentTarget as HTMLElement).style.transform = ''
}

const gridStyle = {
  backgroundImage:
    'linear-gradient(rgba(176,122,30,0.05) 1px, transparent 1px), linear-gradient(90deg, rgba(176,122,30,0.05) 1px, transparent 1px)',
  backgroundSize: '64px 64px'
}

// 滚动入场：默认可见，仅真实滚动进入视口时由 observer 触发一次性入场动画。
// 不做"先隐藏再显示"——这样 SSR / 无 JS / 全页截图（observer 不会为视口外元素触发）
// 都直接拿到最终可见态，规避了与固定截图等待时长的竞态。
onMounted(() => {
  lastScrollY = window.scrollY || 0
  window.addEventListener('scroll', onNavScroll, { passive: true })

  if (!('IntersectionObserver' in window)) return
  const els = Array.from(document.querySelectorAll('[data-reveal]'))
  const io = new IntersectionObserver(
    (entries) => {
      for (const entry of entries) {
        if (!entry.isIntersecting) continue
        entry.target.classList.add('reveal-in')
        if (entry.target.hasAttribute('data-stats')) animateStats()
        io.unobserve(entry.target)
      }
    },
    { rootMargin: '0px 0px -10% 0px', threshold: 0.1 }
  )
  els.forEach((el) => io.observe(el))
})

onBeforeUnmount(() => {
  if (process.client) window.removeEventListener('scroll', onNavScroll)
})
</script>

<style scoped>
/* ── 顶部悬浮导航（沿用原 proto-nav 样式，悬浮于 Hero 之上）──────────── */
.lp-navwrap {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  z-index: 50;
  display: flex;
  justify-content: center;
  padding: 16px 24px 0;
  pointer-events: none;
  transform: translateY(0);
  transition: transform 0.32s cubic-bezier(0.4, 0, 0.2, 1);
  will-change: transform;
}
.lp-navwrap--hidden {
  transform: translateY(-130%);
}
@media (prefers-reduced-motion: reduce) {
  .lp-navwrap { transition: none; }
}
.proto-nav {
  width: 100%;
  max-width: 1180px;
  pointer-events: auto;
  height: 68px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 20px;
  border: 1px solid var(--ds-border);
  border-radius: 16px;
  background: color-mix(in srgb, var(--ds-surface) 74%, var(--ds-bg) 26%);
  padding: 0 16px;
  box-shadow: 0 10px 28px rgba(28, 24, 18, 0.06), inset 0 1px rgba(255, 255, 255, 0.38);
  backdrop-filter: blur(12px);
  transition: border-color 160ms ease, background 160ms ease, box-shadow 160ms ease;
}
.proto-brand { display: flex; align-items: center; gap: 11px; color: var(--ds-heading); }
.proto-brand__logo {
  display: inline-flex; align-items: center; justify-content: center; width: 42px; height: 42px;
  border: 1px solid var(--ds-border); border-radius: 999px;
  background: color-mix(in srgb, var(--ds-surface) 84%, var(--ds-bg) 16%);
  box-shadow: 0 8px 18px rgba(22, 18, 12, 0.05); text-decoration: none;
  transition: background 160ms ease, border-color 160ms ease, transform 160ms ease;
}
.proto-brand__logo:hover, .proto-brand__logo:focus-visible {
  border-color: color-mix(in srgb, var(--ds-accent) 34%, var(--ds-border)); background: var(--ds-surface); outline: none; transform: translateY(-1px);
}
.proto-brand__logo img { width: 29px; height: 29px; }
.proto-brand__text { cursor: default; user-select: none; }
.proto-brand strong, .proto-brand small { display: block; }
.proto-brand strong { color: var(--ds-heading); font-size: 16px; letter-spacing: .045em; line-height: 1; }
.proto-brand small { margin-top: 3px; color: var(--ds-muted); font-size: 11px; }
.proto-nav__links { display: flex; align-items: center; gap: 22px; }
.proto-nav__links a {
  position: relative; display: inline-flex; align-items: center; gap: 6px; min-height: 30px;
  color: var(--ds-muted); font-size: 14px; font-weight: 720; isolation: isolate; padding: 0 4px; text-decoration: none;
  transition: color 160ms ease, transform 160ms ease;
}
.proto-nav__links a > svg { width: 15px; height: 15px; flex: 0 0 auto; color: var(--ds-accent); opacity: 0.86; stroke-width: 2; transition: opacity 160ms ease, transform 160ms ease; }
.proto-nav__links a::before {
  position: absolute; right: -8px; top: 2px; bottom: 2px; left: -8px; z-index: -1; border-radius: 7px;
  background: color-mix(in srgb, var(--ds-accent) 17%, rgba(255, 255, 255, 0.72)); content: ''; opacity: 0;
  transform: scaleX(0.88) translateY(1px); transform-origin: center; transition: opacity 160ms ease, transform 160ms ease;
}
.proto-nav__links a:hover, .proto-nav__links a:focus-visible { color: var(--ds-text); outline: none; transform: translateY(-1px); }
.proto-nav__links a:hover > svg, .proto-nav__links a:focus-visible > svg { opacity: 1; transform: translateY(-0.5px); }
.proto-nav__links a:hover::before, .proto-nav__links a:focus-visible::before { opacity: 1; transform: scaleX(1) translateY(0); }
.proto-nav__dropdown { position: relative; display: inline-flex; align-items: center; min-height: 42px; }
.proto-nav__dropdown::after { position: absolute; top: 100%; right: -18px; left: -18px; height: 18px; content: ''; }
.proto-market-trigger { z-index: 3; }
.proto-market-menu {
  position: absolute; top: calc(100% + 12px); left: 50%; z-index: 30; display: grid; width: 500px;
  grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 10px;
  border: 1px solid color-mix(in srgb, var(--ds-border) 82%, transparent); border-radius: 14px;
  background: color-mix(in srgb, var(--ds-surface) 98%, transparent); box-shadow: 0 24px 70px rgba(20, 24, 32, 0.18);
  opacity: 0; padding: 14px; pointer-events: none; transform: translate(-50%, 8px) scale(0.98); transform-origin: top center;
  transition: opacity 180ms ease, transform 180ms ease; backdrop-filter: blur(10px);
}
.proto-nav__dropdown:hover .proto-market-menu, .proto-nav__dropdown:focus-within .proto-market-menu { opacity: 1; pointer-events: auto; transform: translate(-50%, 0) scale(1); }
.proto-market-card {
  display: grid; min-height: 122px; align-content: center; justify-items: center; gap: 8px;
  border: 1px solid var(--ds-border); border-radius: 12px; background: color-mix(in srgb, var(--ds-surface-2) 76%, transparent);
  padding: 12px 10px; text-align: center; text-decoration: none;
  transition: border-color 160ms ease, background 160ms ease, transform 160ms ease;
}
.proto-market-card:hover, .proto-market-card:focus-visible {
  border-color: color-mix(in srgb, var(--ds-accent) 40%, var(--ds-border)); background: color-mix(in srgb, var(--ds-accent) 10%, var(--ds-surface)); outline: none; transform: translateY(-2px);
}
.proto-market-card__icon { display: inline-flex; width: 42px; height: 42px; align-items: center; justify-content: center; border-radius: 12px; background: color-mix(in srgb, var(--ds-accent) 13%, var(--ds-surface)); color: var(--ds-accent); }
.proto-market-card strong { color: var(--ds-heading); font-size: 15px; line-height: 1.2; }
.proto-market-card small { color: var(--ds-muted); font-size: 12px; line-height: 1.35; }
.proto-market-menu__footer {
  grid-column: 1 / -1; min-height: 38px; display: inline-flex; align-items: center; justify-content: flex-end; gap: 6px;
  border-top: 1px solid var(--ds-border); margin-top: 2px; padding: 10px 2px 0; color: var(--ds-accent); font-size: 13px; font-weight: 700; text-decoration: none;
}
:global(:root[data-theme='dark'] .proto-market-menu) { background: color-mix(in srgb, var(--ds-surface) 97%, rgba(0, 0, 0, 0.25)); box-shadow: 0 24px 70px rgba(0, 0, 0, 0.36); }
.proto-nav__actions { display: flex; align-items: center; gap: 10px; }
.proto-link { color: var(--ds-muted); font-size: 14px; font-weight: 720; text-decoration: none; min-height: 38px; display: inline-flex; align-items: center; border-radius: 11px; padding: 0 14px; }
.proto-link:hover { color: var(--ds-text); }
.proto-primary {
  min-height: 38px; display: inline-flex; align-items: center; border: 0; border-radius: 11px; padding: 0 14px;
  background: var(--ds-primary); color: var(--ds-primary-text); text-decoration: none; font-weight: 820;
  transition: transform 160ms ease, box-shadow 160ms ease, background 160ms ease;
}
.proto-primary:hover { transform: translateY(-1px); box-shadow: 0 10px 22px rgba(28, 24, 18, 0.16); }
@media (max-width: 980px) {
  .proto-nav__links { display: none; }
  .lp-navwrap { padding: 12px 16px 0; }
}

/* ── 滚动入场：默认可见，进入视口时加 .reveal-in 播放一次性入场动画。
   不用 :global() 后代选择器 —— Vue scoped 会把 `:global(.x) [y]` 误编译成 `.x`
   污染到 <html>；也不"先隐藏"，避免与截图等待时长竞态导致偏暗/空白。──── */
[data-reveal].reveal-in {
  animation: lp-reveal 0.5s cubic-bezier(0.16, 1, 0.3, 1) both;
}
@keyframes lp-reveal {
  from { opacity: 0; transform: translateY(26px); }
  to { opacity: 1; transform: none; }
}

/* ── Hero 入场（克制上浮，逐级延时）──────────────────────────────────── */
.lp-fade-1,
.lp-fade-2,
.lp-fade-3,
.lp-fade-4,
.lp-fade-5 {
  animation: lp-rise 0.45s cubic-bezier(0.16, 1, 0.3, 1) both;
}
.lp-fade-1 { animation-delay: 0.02s; }
.lp-fade-2 { animation-delay: 0.06s; }
.lp-fade-3 { animation-delay: 0.1s; }
.lp-fade-4 { animation-delay: 0.14s; }
.lp-fade-5 { animation-delay: 0.18s; }
@keyframes lp-rise {
  from { opacity: 0; transform: translateY(20px); }
  to { opacity: 1; transform: translateY(0); }
}

/* ── Hero 暖浅基调背景（与导航统一）──────────────────────────────────── */
.lp-hero {
  background:
    radial-gradient(circle at 72% 16%, color-mix(in srgb, var(--ds-accent) 12%, transparent), transparent 44%),
    radial-gradient(circle at 16% 4%, color-mix(in srgb, var(--ds-surface) 96%, transparent), transparent 42%),
    linear-gradient(180deg, var(--ds-bg-soft), var(--ds-bg));
}
.lp-features {
  background: linear-gradient(180deg, var(--ds-bg), color-mix(in srgb, var(--ds-accent) 4%, var(--ds-bg-soft)));
}
.lp-cta { background: linear-gradient(180deg, var(--ds-bg-soft), var(--ds-bg)); }
.lp-cta-card {
  border: 1px solid color-mix(in srgb, var(--ds-accent) 24%, var(--ds-border));
  border-radius: 20px;
  padding: clamp(40px, 6vw, 72px) 32px;
  background:
    radial-gradient(circle at 50% 0%, color-mix(in srgb, var(--ds-accent) 13%, transparent), transparent 64%),
    var(--ds-surface);
  box-shadow: var(--ds-shadow-lg);
}
.lp-footer { border-top: 1px solid var(--ds-border); background: var(--ds-bg-soft); }

/* ── Hero 3D 浮卡 ───────────────────────────────────────────────────── */
.lp-hero-cards {
  transition: transform 0.6s cubic-bezier(0.16, 1, 0.3, 1);
  transform-style: preserve-3d;
  will-change: transform;
}
.lp-hero-card-enter {
  animation: lp-card-in 0.5s cubic-bezier(0.16, 1, 0.3, 1) both;
}
@keyframes lp-card-in {
  from { opacity: 0; transform: translateY(50px) scale(0.75); }
  to { opacity: 1; transform: translateY(0) scale(1); }
}
.lp-hero-card {
  transform: rotateY(var(--ry)) rotateX(var(--rx));
  transition: transform 0.4s cubic-bezier(0.16, 1, 0.3, 1);
}
.lp-hero-card:hover {
  transform: rotateY(var(--ry)) rotateX(var(--rx)) scale(1.06);
}
.lp-hero-card-enter:hover {
  z-index: 50;
}

/* ── 环境光晕脉动 ───────────────────────────────────────────────────── */
.lp-glow-a, .lp-glow-b, .lp-glow-cta { will-change: transform, opacity; }
.lp-glow-a { animation: lp-glow-a 8s ease-in-out infinite; }
@keyframes lp-glow-a {
  0%, 100% { transform: scale(1); opacity: 0.12; }
  50% { transform: scale(1.1); opacity: 0.2; }
}
.lp-glow-b { animation: lp-glow-b 10s ease-in-out infinite 2s; }
@keyframes lp-glow-b {
  0%, 100% { transform: scale(1); opacity: 0.05; }
  50% { transform: scale(1.15); opacity: 0.1; }
}
.lp-glow-cta { animation: lp-glow-cta 7s ease-in-out infinite; }
@keyframes lp-glow-cta {
  0%, 100% { transform: translate(-50%, -50%) scale(1); opacity: 0.08; }
  50% { transform: translate(-50%, -50%) scale(1.15); opacity: 0.16; }
}

.lp-pulse-dot { animation: lp-pulse-dot 2s ease-in-out infinite; }
@keyframes lp-pulse-dot {
  0%, 100% { transform: scale(1); opacity: 0.8; }
  50% { transform: scale(1.5); opacity: 1; }
}

.lp-scroll-hint { animation: lp-scroll-hint 2.5s ease-in-out infinite; }
@keyframes lp-scroll-hint {
  0%, 100% { transform: translate(-50%, 0); }
  50% { transform: translate(-50%, 8px); }
}

.lp-cta-arrow { animation: lp-cta-arrow 1.5s ease-in-out infinite; }
@keyframes lp-cta-arrow {
  0%, 100% { transform: translateX(0); }
  50% { transform: translateX(4px); }
}

/* ── Marquee 跑马灯 ─────────────────────────────────────────────────── */
.lp-marquee { animation: lp-marquee 40s linear infinite; will-change: transform; }
@keyframes lp-marquee {
  from { transform: translateX(0); }
  to { transform: translateX(-50%); }
}
.lp-marquee-rev { animation-direction: reverse; }

/* ── TiltCard 过渡 ──────────────────────────────────────────────────── */
.lp-tilt {
  transform-style: preserve-3d;
  transition: transform 0.2s cubic-bezier(0.16, 1, 0.3, 1);
}

/* ── 卡片 / 按钮 hover ──────────────────────────────────────────────── */
.lp-cap-card:hover {
  border-color: color-mix(in srgb, var(--gold-400) 50%, var(--border));
  transform: translateY(-4px);
  box-shadow: 0 16px 36px rgba(28, 24, 18, 0.1);
}
.lp-plan {
  transition: transform 0.25s cubic-bezier(0.16, 1, 0.3, 1), box-shadow 0.25s ease;
}
.lp-plan:hover { transform: translateY(-8px); }
.bg-card.lp-plan:hover { box-shadow: 0 20px 40px rgba(0, 0, 0, 0.1); }
.fx-dark.lp-plan:hover { box-shadow: 0 20px 60px rgba(176, 122, 30, 0.25); }
.lp-plan-btn:active { transform: scale(0.98); }

.lp-glow-sm,
.lp-glow-md,
.lp-glow-lg {
  transition: transform 0.16s ease, box-shadow 0.16s ease, background-color 0.2s ease;
}
.lp-glow-sm:hover { transform: scale(1.04); box-shadow: 0 0 24px rgba(176, 122, 30, 0.5); }
.lp-glow-sm:active { transform: scale(0.97); }
.lp-glow-md:hover { transform: scale(1.04); box-shadow: 0 0 36px rgba(176, 122, 30, 0.55); }
.lp-glow-md:active { transform: scale(0.97); }
.lp-glow-lg:hover { transform: scale(1.05); box-shadow: 0 0 50px rgba(176, 122, 30, 0.6); }
.lp-glow-lg:active { transform: scale(0.97); }

/* ── FAQ 折叠（grid 0fr→1fr 平滑展开）─────────────────────────────── */
.lp-faq-wrap {
  display: grid;
  grid-template-rows: 0fr;
  transition: grid-template-rows 0.28s cubic-bezier(0.4, 0, 0.2, 1);
}
.lp-faq-wrap.open { grid-template-rows: 1fr; }
.lp-faq-inner { overflow: hidden; }

@media (prefers-reduced-motion: reduce) {
  .lp-fade-1, .lp-fade-2, .lp-fade-3, .lp-fade-4, .lp-fade-5,
  .lp-hero-card-enter, .lp-glow-a, .lp-glow-b, .lp-glow-cta,
  .lp-pulse-dot, .lp-scroll-hint, .lp-cta-arrow, .lp-marquee {
    animation: none;
  }
  [data-reveal].reveal-in { animation: none; }
}
</style>
