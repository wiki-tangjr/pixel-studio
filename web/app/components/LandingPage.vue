<template>
  <div class="fx min-h-screen bg-background" @mousemove="onPageMove">
    <!-- ══ NAV（原 proto-nav 悬浮导航样式，下滑收起 / 上滑出现）══════════ -->
    <div class="lp-navwrap" :class="{ 'lp-navwrap--hidden': navHidden }">
      <nav class="proto-nav" aria-label="像素群岛主导航">
        <div class="proto-brand">
          <NuxtLink class="proto-brand__logo" to="/" aria-label="返回首页">
            <img src="/brand/pixel-workshop-logo.svg" alt="" />
          </NuxtLink>
          <span class="proto-brand__text">
            <span class="proto-brand__name" style="letter-spacing: 1.4px !important">{{ appName }}</span>
            <small>AI Commercial Creative Studio</small>
          </span>
        </div>
        <div class="proto-nav__links">
          <div class="proto-nav__dropdown">
            <NuxtLink class="proto-market-trigger" to="/workspace" aria-haspopup="true">
              <LayoutDashboard :size="15" aria-hidden="true" />
              工作台
              <ChevronDown class="proto-market-caret" :size="14" aria-hidden="true" />
            </NuxtLink>
            <div class="proto-market-menu proto-market-menu--tools" role="menu" aria-label="工作台子菜单">
              <div class="proto-market-menu__eyebrow">创作工具</div>
              <div class="proto-market-grid">
                <NuxtLink class="proto-market-card" to="/workspace?tool=text-generate" role="menuitem">
                  <span class="proto-market-card__icon"><MessageSquareText :size="20" aria-hidden="true" /></span>
                  <span class="proto-market-card__body">
                    <strong class="proto-market-card__title">文字工作台</strong>
                    <small class="proto-market-card__desc">对话生成文章、代码</small>
                  </span>
                </NuxtLink>
                <NuxtLink class="proto-market-card" to="/workspace" role="menuitem">
                  <span class="proto-market-card__icon"><ImagePlus :size="20" aria-hidden="true" /></span>
                  <span class="proto-market-card__body">
                    <strong class="proto-market-card__title">图形工作台</strong>
                    <small class="proto-market-card__desc">文生图、图生图、编辑</small>
                  </span>
                </NuxtLink>
                <NuxtLink class="proto-market-card" to="/workspace?tool=video" role="menuitem">
                  <span class="proto-market-card__icon"><Clapperboard :size="20" aria-hidden="true" /></span>
                  <span class="proto-market-card__body">
                    <strong class="proto-market-card__title">视频工作台</strong>
                    <small class="proto-market-card__desc">剧本到成片，全流程</small>
                  </span>
                </NuxtLink>
                <NuxtLink class="proto-market-card" to="/workspace?tool=site-builder" role="menuitem">
                  <span class="proto-market-card__icon"><Globe :size="20" aria-hidden="true" /></span>
                  <span class="proto-market-card__body">
                    <strong class="proto-market-card__title">一句话建站</strong>
                    <small class="proto-market-card__desc">自然语言生成完整网站</small>
                  </span>
                </NuxtLink>
              </div>
              <div class="proto-market-menu__foot">
                <span>全流程 AI 创作能力</span>
                <NuxtLink class="proto-market-menu__more" to="/workspace">进入工作台 <ArrowRight :size="14" aria-hidden="true" /></NuxtLink>
              </div>
            </div>
          </div>
          <div class="proto-nav__dropdown">
            <NuxtLink class="proto-market-trigger" to="/market" aria-haspopup="true">
              <Store :size="15" aria-hidden="true" />
              市场
              <ChevronDown class="proto-market-caret" :size="14" aria-hidden="true" />
            </NuxtLink>
            <div class="proto-market-menu" role="menu" aria-label="市场子菜单">
              <div class="proto-market-menu__eyebrow">市场</div>
              <div class="proto-market-grid">
                <NuxtLink class="proto-market-card" to="/market?kind=agents" role="menuitem">
                  <span class="proto-market-card__icon"><Bot :size="20" aria-hidden="true" /></span>
                  <strong class="proto-market-card__title">行业助手</strong>
                  <small class="proto-market-card__desc">行业助手，开箱即用</small>
                </NuxtLink>
                <NuxtLink class="proto-market-card" to="/market?kind=tools" role="menuitem">
                  <span class="proto-market-card__icon"><Grid2X2 :size="20" aria-hidden="true" /></span>
                  <strong class="proto-market-card__title">工具</strong>
                  <small class="proto-market-card__desc">连接器，扩展能力</small>
                </NuxtLink>
                <NuxtLink class="proto-market-card" to="/market?kind=skills" role="menuitem">
                  <span class="proto-market-card__icon"><Sparkles :size="20" aria-hidden="true" /></span>
                  <strong class="proto-market-card__title">技能</strong>
                  <small class="proto-market-card__desc">提示词，工作流</small>
                </NuxtLink>
              </div>
              <div class="proto-market-menu__foot">
                <span>发现更多 AI 生态资源</span>
                <NuxtLink class="proto-market-menu__more" to="/market">查看全部 <ArrowRight :size="14" aria-hidden="true" /></NuxtLink>
              </div>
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
          <button
            type="button"
            class="proto-theme"
            :aria-label="theme === 'dark' ? '切换到浅色模式' : '切换到深色模式'"
            :title="theme === 'dark' ? '切换到浅色模式' : '切换到深色模式'"
            @click="toggleTheme"
          >
            <Sun v-if="theme === 'dark'" :size="17" aria-hidden="true" />
            <Moon v-else :size="17" aria-hidden="true" />
          </button>
          <NuxtLink class="proto-link" to="/login">登录</NuxtLink>
          <NuxtLink class="proto-primary" to="/workspace">开始创作</NuxtLink>
          <button
            type="button"
            class="proto-burger"
            :aria-label="mobileNav ? '关闭菜单' : '打开菜单'"
            :aria-expanded="mobileNav"
            @click="mobileNav = !mobileNav"
          >
            <X v-if="mobileNav" :size="20" aria-hidden="true" />
            <Menu v-else :size="20" aria-hidden="true" />
          </button>
        </div>
      </nav>

      <!-- 移动端下拉菜单（≤980px 显示） -->
      <Transition name="lp-mnav">
        <div v-if="mobileNav" class="proto-mnav" role="menu" aria-label="移动端导航">
          <NuxtLink class="proto-mnav__item" to="/workspace" role="menuitem" @click="mobileNav = false">
            <LayoutDashboard :size="17" aria-hidden="true" /> 工作台
          </NuxtLink>
          <NuxtLink class="proto-mnav__item" to="/market" role="menuitem" @click="mobileNav = false">
            <Store :size="17" aria-hidden="true" /> 市场
          </NuxtLink>
          <NuxtLink class="proto-mnav__item" to="/showcases" role="menuitem" @click="mobileNav = false">
            <GalleryHorizontalEnd :size="17" aria-hidden="true" /> 案例库
          </NuxtLink>
          <NuxtLink class="proto-mnav__item" to="/billing" role="menuitem" @click="mobileNav = false">
            <CreditCard :size="17" aria-hidden="true" /> 充值
          </NuxtLink>
          <NuxtLink class="proto-mnav__item" to="/docs" role="menuitem" @click="mobileNav = false">
            <BookOpen :size="17" aria-hidden="true" /> 文档
          </NuxtLink>
          <div class="proto-mnav__actions">
            <NuxtLink class="proto-mnav__login" to="/login" @click="mobileNav = false">登录</NuxtLink>
            <NuxtLink class="proto-mnav__cta" to="/workspace" @click="mobileNav = false">开始创作</NuxtLink>
          </div>
        </div>
      </Transition>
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
            <span class="text-xs text-gold-700 dark:text-gold-300 tracking-wide font-medium">AI 全能创作平台</span>
          </div>

          <h1 class="lp-fade-2 font-bold text-foreground leading-[1.08] tracking-tight mb-6" style="font-size: clamp(42px, 6vw, 80px)">
            一秒生成
            <br />
            <span class="bg-clip-text text-transparent" :style="{ backgroundImage: 'linear-gradient(135deg, #EBD08A 0%, #CDA64E 45%, #B08A3C 100%)' }">
              商业级作品
            </span>
          </h1>

          <p class="lp-fade-3 text-muted-foreground mb-8 leading-relaxed max-w-md" style="font-size: clamp(15px, 1.2vw, 18px)">
            上传粗糙商品图 → 10 秒输出白底精修主图；输入「中国风茶具，白底」→ 直接生成 4 张可商用成品。电商、服饰、家装、广告全行业开箱即用。
          </p>

          <!-- 快速体验：3 个预设入口，让新手 5 秒知道能做什么 -->
          <div class="lp-fade-3 mb-9">
            <div class="lp-quick-eyebrow">快速体验</div>
            <div class="lp-quick-row flex flex-wrap gap-2.5">
              <button
                v-for="q in QUICK_PRESETS"
                :key="q.preset"
                type="button"
                class="lp-quick-chip group"
                @click="navigateTo(`/workspace?tool=image-generate&preset=${q.preset}`)"
              >
                <component :is="q.icon" class="lp-quick-chip__ic" aria-hidden="true" />
                {{ q.label }}
                <ArrowRight class="lp-quick-chip__arrow" aria-hidden="true" />
              </button>
            </div>
          </div>

          <div class="lp-fade-4 flex items-center gap-4 mb-12">
            <NuxtLink to="/register" class="lp-glow-md group flex items-center gap-2 bg-gold-600 hover:bg-gold-500 text-white px-7 py-3.5 rounded-xl text-sm font-semibold transition-colors">
              即刻点亮创意
              <ArrowRight class="w-4 h-4 group-hover:translate-x-1 transition-transform" />
            </NuxtLink>
            <NuxtLink to="/showcases" class="group flex items-center gap-2.5 text-muted-foreground hover:text-foreground text-sm transition-colors">
              <span class="w-9 h-9 rounded-full border border-border flex items-center justify-center group-hover:border-gold-400 transition-colors">
                <Images class="w-4 h-4 text-gold-600" />
              </span>
              查看案例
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
        <ChevronDown class="w-4 h-4" aria-hidden="true" />
      </div>
    </section>

    <!-- ══ STATS ══════════════════════════════════════════════════════════ -->
    <section class="bg-stone-50 dark:bg-stone-900 border-y border-border py-16">
      <div class="max-w-5xl mx-auto px-8 grid grid-cols-2 md:grid-cols-4 gap-y-10 gap-x-6 md:gap-x-0">
        <div
          v-for="(stat, i) in STAT_DEFS"
          :key="stat.label"
          data-reveal
          data-stats
          :style="{ animationDelay: i * 0.08 + 's' }"
          class="text-center md:border-l md:border-border md:first:border-l-0"
        >
          <div class="text-[42px] leading-none font-bold text-foreground mb-2.5 tabular-nums tracking-tight">{{ statValues[i] }}</div>
          <div class="mx-auto mb-2.5 h-[3px] w-7 rounded-full bg-gradient-to-r from-gold-400 to-gold-600" />
          <div class="text-sm text-muted-foreground">{{ stat.label }}</div>
        </div>
      </div>
    </section>

    <!-- ══ BENTO 核心优势 ═══════════════════════════════════════════════ -->
    <section class="py-24 bg-background">
      <div class="max-w-7xl mx-auto px-8">
        <div data-reveal class="text-center mb-14">
          <div class="text-xs text-gold-600 dark:text-gold-400 uppercase tracking-[0.22em] mb-3 font-semibold">核心优势</div>
          <h2 class="text-4xl font-bold text-foreground tracking-tight">为商业而生的 AI 创作引擎</h2>
          <p class="text-muted-foreground mt-4 max-w-xl mx-auto leading-relaxed">又快、又好、又能直接商用——把专业创作团队的产能，装进一个网页。</p>
        </div>

        <div class="grid grid-cols-1 md:grid-cols-4 md:grid-rows-2 gap-4 md:h-[480px]">
          <!-- A：行业大图 -->
          <NuxtLink to="/showcases" data-reveal class="lp-bento group block md:col-span-2 md:row-span-2 relative overflow-hidden rounded-3xl border border-border min-h-[280px]">
            <div class="absolute inset-0">
              <img
                v-for="(s, si) in INDUSTRY_SLIDES"
                :key="s.tag"
                :src="s.img"
                :alt="s.tag"
                :loading="si === 0 ? 'eager' : 'lazy'"
                decoding="async"
                class="lp-bento-slide absolute inset-0 w-full h-full object-cover"
                :class="{ 'is-active': bentoSlide === si }"
              />
            </div>
            <div class="absolute inset-0 bg-gradient-to-t from-black/85 via-black/35 to-black/5" />
            <div class="absolute inset-0 p-8 flex flex-col justify-end">
              <div class="text-gold-300 text-xs tracking-[0.18em] uppercase mb-2.5 font-semibold">6 大行业 · 深度适配</div>
              <div class="text-white font-bold text-2xl leading-snug mb-5">每个行业都有专属模型<br />与场景预设，开箱即用</div>
              <div class="flex flex-wrap gap-2">
                <span
                  v-for="(s, si) in INDUSTRY_SLIDES"
                  :key="s.tag"
                  class="lp-bento-chip text-xs px-3 py-1.5 rounded-full border border-white/20 bg-white/10 text-white/80 backdrop-blur"
                  :class="{ 'is-active': bentoSlide === si }"
                >{{ s.tag }}</span>
              </div>
              <span class="lp-bento-go mt-6 inline-flex items-center gap-1.5 text-white text-sm font-semibold">浏览全部案例 <ArrowRight class="w-4 h-4 transition-transform group-hover:translate-x-1" /></span>
            </div>
          </NuxtLink>

          <!-- B：极速生成（宽） -->
          <div data-reveal class="lp-bento lp-bento--gold md:col-span-2 relative overflow-hidden rounded-3xl border p-7 flex items-center gap-6">
            <span class="lp-bento-ic"><Zap :size="26" aria-hidden="true" /></span>
            <div>
              <div class="flex items-baseline gap-2">
                <span class="text-5xl font-bold text-foreground tabular-nums leading-none">3</span>
                <span class="text-xl font-bold text-foreground">秒极速生成</span>
              </div>
              <p class="text-sm text-muted-foreground mt-2 max-w-sm leading-relaxed">从一句描述到成品，最快 3 秒，图像、视频批量生成无需排队。</p>
            </div>
          </div>

          <!-- C：数据安全 -->
          <div data-reveal class="lp-bento relative overflow-hidden rounded-3xl border border-border bg-card p-7 flex flex-col">
            <span class="lp-bento-ic mb-4"><ShieldCheck :size="24" aria-hidden="true" /></span>
            <strong class="text-foreground font-bold text-lg mb-2">数据安全保障</strong>
            <p class="text-sm text-muted-foreground leading-relaxed">生成内容私密存储、传输全程加密，账户与创作资产安全可控。</p>
          </div>

          <!-- D：多模型 / API -->
          <div data-reveal class="lp-bento relative overflow-hidden rounded-3xl border border-border bg-card p-7 flex flex-col">
            <span class="lp-bento-ic mb-4"><Cpu :size="24" aria-hidden="true" /></span>
            <strong class="text-foreground font-bold text-lg mb-2">多模型 / API</strong>
            <p class="text-sm text-muted-foreground leading-relaxed">智能路由主流大模型，支持 API 接入与企业级批量集成。</p>
          </div>
        </div>
      </div>
    </section>

    <!-- ══ CAPABILITIES（六大能力入口 · 强保留）═══════════════════════════ -->
    <section class="py-20 bg-background">
      <div class="max-w-7xl mx-auto px-8">
        <div data-reveal class="text-center mb-10">
          <div class="text-xs text-gold-600 dark:text-gold-400 uppercase tracking-[0.22em] mb-3 font-semibold">核心能力</div>
          <h2 class="text-4xl font-bold text-foreground tracking-tight">六大创作能力，开箱即用</h2>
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
            <span class="w-12 h-12 rounded-xl bg-gold-50 dark:bg-gold-600/15 flex items-center justify-center text-gold-600 dark:text-gold-400 transition-all duration-300 group-hover:bg-gold-600 group-hover:text-white group-hover:scale-110 group-hover:shadow-[0_8px_20px_rgba(176,122,30,0.35)]">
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
        <h2 class="text-4xl font-bold text-foreground tracking-tight">各行各业，一键生成</h2>
      </div>
      <div class="space-y-4">
        <div class="lp-edge-fade flex overflow-hidden gap-4 py-2 select-none">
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
        <div class="lp-edge-fade flex overflow-hidden gap-4 py-2 select-none">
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
    <section id="features" class="lp-features py-24 overflow-hidden scroll-mt-16">
      <div class="max-w-6xl mx-auto px-8 space-y-24">
        <div
          v-for="(f, i) in FEATURES"
          :key="f.tag"
          data-reveal
          class="grid md:grid-cols-2 gap-16 items-center"
          :class="{ 'md:[direction:rtl]': f.reverse }"
        >
          <div :class="f.reverse ? '[direction:ltr]' : 'md:text-right'">
            <div class="text-xs text-gold-600 dark:text-gold-400 uppercase tracking-[0.18em] mb-5 font-semibold">{{ f.tag }}</div>
            <h3 class="font-bold text-foreground mb-6 whitespace-pre-line leading-[1.1] tracking-tight" style="font-size: clamp(32px, 4vw, 52px)">{{ f.title }}</h3>
            <p class="text-muted-foreground leading-relaxed text-base max-w-sm" :class="f.reverse ? '' : 'md:ml-auto'">{{ f.desc }}</p>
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
          <div class="text-xs text-gold-600 dark:text-gold-400 uppercase tracking-[0.22em] mb-3 font-semibold">应用场景</div>
          <h2 class="text-4xl font-bold text-foreground tracking-tight">覆盖主流行业</h2>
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

    <!-- ══ FOOTER（多栏 · 大厂式）═════════════════════════════════════════ -->
    <footer class="lp-footer pt-16 pb-9">
      <div class="max-w-7xl mx-auto px-8">
        <div class="grid grid-cols-2 md:grid-cols-12 gap-y-10 gap-x-8 pb-12">
          <div class="col-span-2 md:col-span-4 md:pr-8">
            <AppBrand :name="appName" class="mb-4" />
            <p class="text-xs text-muted-foreground leading-relaxed max-w-[240px] mb-5">
              AI 全能创作平台，为各行各业提供图像、视频、代码等秒级、高质量、可商用的内容生成能力。
            </p>
            <NuxtLink to="/workspace" class="inline-flex items-center gap-1.5 text-sm font-semibold text-gold-600 dark:text-gold-400 hover:gap-2.5 transition-all">
              免费开始创作 <ArrowRight class="w-4 h-4" />
            </NuxtLink>
          </div>
          <div v-for="col in FOOTER_COLS" :key="col.title" class="md:col-span-2">
            <div class="text-sm font-semibold text-foreground mb-4">{{ col.title }}</div>
            <ul class="space-y-2.5">
              <li v-for="l in col.links" :key="l.label">
                <NuxtLink :to="l.to" class="text-[13px] text-muted-foreground hover:text-gold-600 dark:hover:text-gold-400 transition-colors">{{ l.label }}</NuxtLink>
              </li>
            </ul>
          </div>
        </div>
        <div class="pt-7 border-t border-border flex flex-col md:flex-row items-center justify-between gap-3">
          <div class="text-sm text-foreground">© 2026 昆明像素群岛网络科技有限公司 • 请遵守平台与版权规范</div>
          <!-- 备案号来自后台「配置中心 → 合规」，未填写时不展示占位号 -->
          <div class="text-sm text-foreground md:mr-10"><template v-if="icpNumber">{{ icpNumber }}　·　</template>让创意秒级落地</div>
        </div>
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
  Clapperboard,
  LayoutDashboard,
  Store,
  Bot,
  Grid2X2,
  Gift,
  MonitorDown,
  BookOpen,
  Zap,
  ShieldCheck,
  Cpu,
  Sun,
  Moon,
  MessageSquareText,
  Globe,
  Menu,
  X,
  GalleryHorizontalEnd,
  CreditCard
} from 'lucide-vue-next'

const { publicApiURL } = usePublicApi()

const { data: publicConfig } = await useFetch<any>(publicApiURL('/api/public/config'), {
  key: 'landing-public-config',
  default: () => ({ app_name: '像素群岛' }),
  transform: (response) => response.data
})
const appName = computed(() => {
  const name = publicConfig.value?.app_name || '像素群岛'
  return name === '像素工坊' ? '像素群岛' : name
})
const icpNumber = computed(() => (publicConfig.value?.operations_settings?.compliance?.icp_number || '').trim())

// 主题切换（与全局共享状态；初始化由 app.vue 负责）
const { theme, toggleTheme } = useThemeMode()

const showcase = (name: string) => `/generated-showcases/thumb/${name}-hero.jpg`

const HERO_TAGS = ['无需设计基础', '3 秒极速生成', '专业品质保障']

// 快速体验：3 个预设入口，点击带不同 preset query 进入图形工作台
const QUICK_PRESETS = [
  { label: '生成电商商品图', preset: 'ecommerce', icon: ImagePlus },
  { label: '修复老照片', preset: 'photo-repair', icon: Eraser },
  { label: '生成短视频封面', preset: 'video-cover', icon: Clapperboard }
]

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
    { img: showcase('china-fashion-xiaohongshu-beauty'), label: '种草营销' },
    { img: showcase('china-property-bedroom-cover'), label: '卧室场景' },
    { img: showcase('china-brand-packaging-mockup'), label: '包装样机' },
    { img: showcase('china-ecommerce-livestream'), label: '直播带货' },
    { img: showcase('china-interior-soft-decor'), label: '家装软装' },
    { img: showcase('china-studio-outdoor-portrait'), label: '外景人像' }
  ]
  return [...items, ...items]
})()

const FEATURES = [
  { tag: '极速生成', title: '输入想法\n秒级生成', desc: '描述你的创意，AI 即刻理解并生成。从构思到成品，最快 3 秒完成，批量生成无需排队。', img: showcase('china-ecommerce-product'), reverse: false },
  { tag: '商业品质', title: '专业级品质\n商业即用', desc: '基于真实商业需求训练，生成结果符合行业审美标准，开箱即得可直接落地的专业成品。', img: showcase('china-fashion-model-campaign'), reverse: true },
  { tag: '深度覆盖', title: '6 大行业\n深度适配', desc: '电商、服饰美妆、影楼、家装、广告营销、房旅空间，每个行业均有专属模型与预设参数。', img: showcase('china-interior-living-room'), reverse: false }
]

const INDUSTRIES = [
  { name: '电商品牌', desc: '产品主图 · 详情页 · 营销物料', img: showcase('china-ecommerce-taobao-fashion'), to: '/workspace?type=image_generate' },
  { name: '服饰美妆', desc: '模特图 · 产品图 · 种草内容', img: showcase('china-fashion-beauty'), to: '/workspace?type=image_generate' },
  { name: '影楼修图', desc: '人像精修 · 风格创作 · 批量处理', img: showcase('china-studio-family-portrait'), to: '/repair' },
  { name: '家装软装', desc: '效果图 · 场景图 · 软装搭配', img: showcase('china-interior-tea-room'), to: '/workspace?type=image_generate' },
  { name: '房旅空间', desc: '建筑效果图 · 室内设计 · 旅游素材', img: showcase('china-property-hotel-lobby'), to: '/workspace?type=image_generate' },
  { name: '广告营销', desc: '创意图 · Banner · 海报设计', img: showcase('china-fashion-xiaohongshu-beauty'), to: '/workspace?type=image_generate' }
]

const CAPABILITIES = [
  { title: '图片生成', copy: '文生图 / 图生图', icon: ImagePlus, to: '/workspace' },
  { title: '视频生成', copy: '文生视频 / 图生视频', icon: Clapperboard, to: '/workspace?tool=video' },
  { title: '图像修复', copy: '旧照 / 商品 / 人像', icon: Eraser, to: '/repair' },
  { title: '高清放大', copy: '1K / 2K / 4K', icon: Maximize, to: '/upscale' },
  { title: '项目库', copy: '任务与素材沉淀', icon: Layers3, to: '/projects' },
  { title: '网站生成', copy: '自然语言 / 写代码', icon: Globe, to: '/workspace?tool=site-builder' }
]

// Bento 行业大图轮播：每个行业一张代表图，自动切换 + 标签同步高亮
const INDUSTRY_SLIDES = [
  { tag: '电商品牌', img: showcase('china-ecommerce-product') },
  { tag: '服饰美妆', img: showcase('china-fashion-seasonal-kv') },
  { tag: '影楼修图', img: showcase('china-studio-indoor-portrait') },
  { tag: '家装软装', img: showcase('china-interior-living-room') },
  { tag: '广告营销', img: showcase('china-fashion-xiaohongshu-beauty') },
  { tag: '房旅空间', img: showcase('china-property-hotel-lobby') }
]
const bentoSlide = ref(0)
let bentoTimer: ReturnType<typeof setInterval> | null = null

const FOOTER_COLS: Array<{ title: string; links: Array<{ label: string; to: string }> }> = [
  {
    title: '产品功能',
    links: [
      { label: '图片生成', to: '/workspace' },
      { label: '图像修复', to: '/repair' },
      { label: '高清放大', to: '/upscale' },
      { label: '作品资产', to: '/works' },
      { label: '项目库', to: '/projects' }
    ]
  },
  {
    title: '资源中心',
    links: [
      { label: '案例库', to: '/showcases' },
      { label: '资源市场', to: '/market' },
      { label: '客户端下载', to: '/client' },
      { label: '帮助文档', to: '/docs' }
    ]
  },
  {
    title: '账户与权益',
    links: [
      { label: '开始创作', to: '/workspace' },
      { label: '充值套餐', to: '/billing' },
      { label: '奖励计划', to: '/rewards' },
      { label: '登录', to: '/login' }
    ]
  },
  {
    title: '关于',
    links: [
      { label: '帮助中心', to: '/docs' },
      { label: '服务条款', to: '/docs' },
      { label: '隐私政策', to: '/docs' },
      { label: '联系我们', to: '/docs' }
    ]
  }
]

const STAT_DEFS = [
  { to: 20000, suffix: '+', decimal: false, label: '企业用户' },
  { to: 5000000, suffix: '+', decimal: false, label: '内容生成量' },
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

// 移动端导航抽屉开关
const mobileNav = ref(false)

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

  // Bento 行业大图自动轮播（尊重 reduce-motion：减少动效时不自动切换）
  const reduceMotion = window.matchMedia && window.matchMedia('(prefers-reduced-motion: reduce)').matches
  if (!reduceMotion && INDUSTRY_SLIDES.length > 1) {
    bentoTimer = setInterval(() => {
      bentoSlide.value = (bentoSlide.value + 1) % INDUSTRY_SLIDES.length
    }, 4200)
  }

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
  if (bentoTimer) clearInterval(bentoTimer)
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
.proto-brand__text { cursor: text; }
.proto-brand__name, .proto-brand small { display: block; }
.proto-brand__name { color: var(--ds-heading); font-size: 16px; font-weight: 700; letter-spacing: 1.4px; line-height: 1; }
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
  position: absolute; top: calc(100% + 12px); left: 50%; z-index: 30; width: 428px;
  border: 1px solid color-mix(in srgb, var(--ds-accent) 14%, var(--ds-border)); border-radius: 12px;
  background: color-mix(in srgb, var(--ds-surface) 92%, transparent);
  box-shadow: 0 22px 50px -20px rgba(60, 44, 16, 0.34), 0 3px 9px rgba(28, 24, 18, 0.07), inset 0 1px rgba(255, 255, 255, 0.55);
  opacity: 0; padding: 12px; pointer-events: none; transform: translate(-50%, 8px) scale(0.985); transform-origin: top center;
  transition: opacity 180ms ease, transform 180ms ease; backdrop-filter: blur(20px);
}
.proto-nav__dropdown:hover .proto-market-menu, .proto-nav__dropdown:focus-within .proto-market-menu { opacity: 1; pointer-events: auto; transform: translate(-50%, 0) scale(1); }
.proto-market-menu__eyebrow { color: var(--ds-muted); font-size: 11px; letter-spacing: 0.08em; padding: 0 4px 7px; }
.proto-market-grid { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 9px; }
.proto-market-menu .proto-market-card {
  display: flex; flex-direction: column; align-items: center; gap: 0;
  border: 1px solid var(--ds-border); border-radius: 10px;
  background: color-mix(in srgb, var(--ds-surface-2) 50%, transparent);
  padding: 16px 9px 13px; text-align: center; text-decoration: none;
  transition: border-color 180ms ease, background 180ms ease, transform 180ms ease;
}
/* 干掉从 .proto-nav__links a::before 继承来的导航悬停药丸（会把卡片冲成灰白）*/
.proto-market-card::before { content: none !important; }
.proto-market-menu .proto-market-card:hover, .proto-market-menu .proto-market-card:focus-visible {
  border-color: color-mix(in srgb, var(--ds-accent) 42%, var(--ds-border));
  background: color-mix(in srgb, var(--ds-accent) 8%, var(--ds-surface));
  outline: none; transform: translateY(-2px);
}
.proto-market-card__icon {
  display: inline-flex; align-items: center; justify-content: center;
  width: 36px; height: 36px; border-radius: 10px; margin-bottom: 8px;
  background: var(--ds-accent-soft); color: var(--ds-accent);
  transition: background 180ms ease, color 180ms ease, transform 180ms ease;
}
.proto-market-card:hover .proto-market-card__icon, .proto-market-card:focus-visible .proto-market-card__icon { background: var(--ds-accent); color: #fff; transform: scale(1.05); }
.proto-market-card__title { color: var(--ds-heading); font-size: 14px; font-weight: 760; line-height: 1.2; margin-bottom: 4px; }
.proto-market-card__desc { color: var(--ds-muted); font-size: 11.5px; font-weight: 450; line-height: 1.5; }
/* 「市场」下拉箭头：展开时 180° 翻转 */
.proto-nav__links a > svg.proto-market-caret { width: 13px; height: 13px; }
.proto-nav__dropdown:hover svg.proto-market-caret,
.proto-nav__dropdown:focus-within svg.proto-market-caret { transform: rotate(180deg); }
.proto-market-menu__foot {
  display: flex; align-items: center; justify-content: space-between; gap: 16px;
  border-top: 1px solid var(--ds-border); margin-top: 9px; padding: 9px 4px 2px;
}
.proto-market-menu__foot > span { color: var(--ds-muted); font-size: 12px; }
.proto-market-menu__more {
  display: inline-flex; align-items: center; gap: 6px;
  color: var(--ds-accent); font-size: 12px; font-weight: 700; text-decoration: none;
  transition: color 160ms ease, gap 160ms ease;
}
.proto-market-menu__more:hover { color: var(--ds-accent-strong); gap: 9px; }
:global(:root[data-theme='dark'] .proto-market-menu) { background: color-mix(in srgb, var(--ds-surface) 90%, transparent); border-color: color-mix(in srgb, var(--ds-accent) 20%, var(--ds-border)); box-shadow: 0 28px 64px rgba(0, 0, 0, 0.55), inset 0 1px rgba(255, 255, 255, 0.06); }
:global(:root[data-theme='dark'] .proto-market-card) { background: var(--ds-surface-2); }
:global(:root[data-theme='dark'] .proto-market-card:hover), :global(:root[data-theme='dark'] .proto-market-card:focus-visible) { background: #332d1e; border-color: color-mix(in srgb, var(--ds-accent) 50%, var(--ds-border)); }
/* ── 「工作台」二级菜单：复用市场全部样式，仅改为 2×2 横向卡片 ───────────── */
.proto-market-menu--tools { width: 440px; }
.proto-market-menu--tools .proto-market-grid { grid-template-columns: 1fr 1fr; gap: 9px; }
.proto-market-menu--tools .proto-market-card { flex-direction: row; align-items: center; gap: 11px; text-align: left; padding: 12px 12px; }
.proto-market-menu--tools .proto-market-card__icon { margin-bottom: 0; flex: 0 0 auto; }
.proto-market-card__body { display: flex; flex-direction: column; min-width: 0; }
.proto-nav__actions { display: flex; align-items: center; gap: 10px; }
.proto-theme {
  display: inline-flex; align-items: center; justify-content: center;
  width: 38px; height: 38px; flex: 0 0 auto;
  border: 1px solid var(--ds-border); border-radius: 12px;
  background: transparent; color: var(--ds-accent); cursor: pointer;
  transition: background 160ms ease, border-color 160ms ease, transform 160ms ease;
}
.proto-theme:hover { background: var(--ds-surface-2); border-color: var(--ds-border-strong); transform: translateY(-1px); }
.proto-theme:focus-visible { outline: 2px solid var(--ds-border-focus); outline-offset: 2px; }
.proto-link { color: var(--ds-muted); font-size: 14px; font-weight: 720; text-decoration: none; min-height: 38px; display: inline-flex; align-items: center; border-radius: 12px; padding: 0 14px; }
.proto-link:hover { color: var(--ds-text); }
.proto-primary {
  min-height: 38px; display: inline-flex; align-items: center; border: 0; border-radius: 12px; padding: 0 14px;
  background: var(--ds-primary); color: var(--ds-primary-text); text-decoration: none; font-weight: 820;
  transition: transform 160ms ease, box-shadow 160ms ease, background 160ms ease;
}
.proto-primary:hover { transform: translateY(-1px); box-shadow: 0 10px 22px rgba(28, 24, 18, 0.16); }
/* 移动端汉堡按钮 + 下拉菜单（桌面端隐藏） */
.proto-burger {
  display: none;
  width: 40px; height: 40px;
  align-items: center; justify-content: center;
  border: 1px solid var(--ds-border); border-radius: 10px;
  background: var(--ds-surface); color: var(--ds-text); cursor: pointer;
  transition: background 160ms ease, border-color 160ms ease;
}
.proto-burger:hover { background: var(--ds-surface-2); border-color: var(--ds-accent); }
.proto-mnav {
  display: none; flex-direction: column; gap: 4px;
  width: 100%; pointer-events: auto;
  margin: 10px 0 0; padding: 10px;
  background: var(--ds-surface); border: 1px solid var(--ds-border);
  border-radius: 12px; box-shadow: 0 18px 40px rgba(0, 0, 0, .12);
}
.proto-mnav__item {
  display: flex; align-items: center; gap: 10px;
  padding: 12px 14px; border-radius: 10px;
  font-size: 15px; font-weight: 500; color: var(--ds-text);
}
.proto-mnav__item > svg { color: var(--ds-accent); }
.proto-mnav__item:hover, .proto-mnav__item:focus-visible { background: var(--ds-surface-2); outline: none; }
.proto-mnav__actions { display: flex; gap: 10px; margin-top: 6px; }
.proto-mnav__login, .proto-mnav__cta {
  flex: 1; text-align: center; padding: 11px 14px; border-radius: 10px;
  font-size: 15px; font-weight: 600;
}
.proto-mnav__login { border: 1px solid var(--ds-border); color: var(--ds-text); }
.proto-mnav__cta { background: var(--ds-accent); color: #fff; }
.lp-mnav-enter-active, .lp-mnav-leave-active { transition: opacity 180ms ease, transform 180ms ease; }
.lp-mnav-enter-from, .lp-mnav-leave-to { opacity: 0; transform: translateY(-8px); }

@media (max-width: 980px) {
  .proto-nav__links { display: none; }
  .proto-nav__actions .proto-link, .proto-nav__actions .proto-primary { display: none; }
  .proto-burger { display: inline-flex; }
  .proto-mnav { display: flex; }
  .lp-navwrap { flex-direction: column; align-items: center; padding: 12px 16px 0; }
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

/* ── 快速体验预设入口 ───────────────────────────────────────────────── */
.lp-quick-eyebrow {
  color: var(--ds-muted);
  font-size: 11px;
  font-weight: 700;
  letter-spacing: 0.16em;
  text-transform: uppercase;
  margin-bottom: 10px;
}
.lp-quick-chip {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  min-height: 38px;
  padding: 0 14px;
  border: 1px solid var(--ds-border);
  border-radius: 10px;
  background: color-mix(in srgb, var(--ds-surface) 88%, var(--ds-bg) 12%);
  color: var(--ds-text);
  font-size: 13.5px;
  font-weight: 640;
  cursor: pointer;
  transition: border-color 160ms ease, background 160ms ease, color 160ms ease, transform 160ms ease, box-shadow 160ms ease;
}
.lp-quick-chip:hover,
.lp-quick-chip:focus-visible {
  border-color: color-mix(in srgb, var(--ds-accent) 46%, var(--ds-border));
  background: color-mix(in srgb, var(--ds-accent) 9%, var(--ds-surface));
  color: var(--ds-heading);
  outline: none;
  transform: translateY(-2px);
  box-shadow: 0 10px 24px -12px color-mix(in srgb, var(--ds-accent) 60%, transparent);
}
.lp-quick-chip:active { transform: translateY(0); }
.lp-quick-chip__ic {
  width: 16px;
  height: 16px;
  flex: 0 0 auto;
  color: var(--ds-accent);
}
.lp-quick-chip__arrow {
  width: 14px;
  height: 14px;
  flex: 0 0 auto;
  opacity: 0;
  transform: translateX(-4px);
  transition: opacity 160ms ease, transform 160ms ease;
}
.lp-quick-chip:hover .lp-quick-chip__arrow,
.lp-quick-chip:focus-visible .lp-quick-chip__arrow {
  opacity: 1;
  transform: translateX(0);
}
@media (prefers-reduced-motion: reduce) {
  .lp-quick-chip,
  .lp-quick-chip__arrow { transition: none; }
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
  border: 1px solid color-mix(in srgb, var(--ds-accent) 32%, var(--ds-border));
  border-radius: 12px;
  padding: clamp(48px, 6vw, 84px) 32px;
  background:
    radial-gradient(circle at 50% -8%, color-mix(in srgb, var(--ds-accent) 22%, transparent), transparent 56%),
    linear-gradient(180deg, color-mix(in srgb, var(--ds-accent) 8%, var(--ds-surface)), var(--ds-surface));
  box-shadow: 0 32px 80px -28px color-mix(in srgb, var(--ds-accent) 55%, transparent), var(--ds-shadow-lg);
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

/* ── Marquee 跑马灯（两侧渐隐，避免硬切边）──────────────────────────── */
.lp-edge-fade {
  -webkit-mask-image: linear-gradient(90deg, transparent 0, #000 7%, #000 93%, transparent 100%);
  mask-image: linear-gradient(90deg, transparent 0, #000 7%, #000 93%, transparent 100%);
}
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

/* ── Bento 核心优势 ─────────────────────────────────────────────────── */
.lp-bento {
  transition: transform 0.32s cubic-bezier(0.16, 1, 0.3, 1), box-shadow 0.32s ease, border-color 0.32s ease;
}
.lp-bento:hover {
  transform: translateY(-4px);
  box-shadow: 0 18px 44px rgba(28, 24, 18, 0.1);
}
.lp-bento--gold {
  border-color: color-mix(in srgb, var(--ds-accent) 24%, var(--ds-border));
  background:
    radial-gradient(circle at 90% 6%, color-mix(in srgb, var(--ds-accent) 18%, transparent), transparent 58%),
    linear-gradient(180deg, color-mix(in srgb, var(--ds-accent) 7%, var(--ds-surface)), var(--ds-surface));
}
.lp-bento-ic {
  display: inline-flex; align-items: center; justify-content: center;
  width: 52px; height: 52px; flex: 0 0 auto; border-radius: 12px;
  background: var(--ds-accent-soft); color: var(--ds-accent);
}
.lp-bento-go { opacity: 0.92; }

/* 行业大图轮播：交叉淡入 + 缓慢放大（Ken Burns）*/
.lp-bento-slide {
  opacity: 0;
  transform: scale(1.001);
  transition: opacity 1.1s ease, transform 1.1s ease;
}
.lp-bento-slide.is-active {
  opacity: 1;
  transform: scale(1.08);
  transition: opacity 1.1s ease, transform 6s ease-out;
}
/* 当前行业标签高亮（与轮播同步）*/
.lp-bento-chip {
  transition: background 0.5s ease, color 0.5s ease, border-color 0.5s ease, box-shadow 0.5s ease;
}
.lp-bento-chip.is-active {
  background: linear-gradient(135deg, #EBD08A 0%, #CDA64E 100%);
  border-color: transparent;
  color: #3b2c0f;
  font-weight: 700;
  box-shadow: 0 4px 16px rgba(176, 122, 30, 0.45);
}
@media (prefers-reduced-motion: reduce) {
  .lp-bento-slide { transition: opacity 0.3s ease; }
  .lp-bento-slide.is-active { transform: none; }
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
