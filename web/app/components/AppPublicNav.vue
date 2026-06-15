<template>
  <!-- 公开门面悬浮导航：首页与市场页（免登录板块）共用，下滑收起 / 上滑出现。提取自 LandingPage，保证两处一模一样。 -->
    <div class="lp-navwrap" :class="{ 'lp-navwrap--hidden': navHidden }">
      <nav class="proto-nav" aria-label="像素群岛主导航">
        <div class="proto-brand">
          <NuxtLink class="proto-brand__logo" to="/" aria-label="返回首页">
            <img src="/brand/pixel-islands-logo.svg" alt="" />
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
          <div v-if="!inMarket" class="proto-nav__dropdown">
            <NuxtLink class="proto-market-trigger" to="/market/agents" aria-haspopup="true">
              <Store :size="15" aria-hidden="true" />
              市场
              <ChevronDown class="proto-market-caret" :size="14" aria-hidden="true" />
            </NuxtLink>
            <div class="proto-market-menu" role="menu" aria-label="市场子菜单">
              <div class="proto-market-menu__eyebrow">市场</div>
              <div class="proto-market-grid">
                <NuxtLink class="proto-market-card" to="/market/agents" role="menuitem">
                  <span class="proto-market-card__icon"><Bot :size="20" aria-hidden="true" /></span>
                  <strong class="proto-market-card__title">行业助手</strong>
                  <small class="proto-market-card__desc">行业助手，开箱即用</small>
                </NuxtLink>
                <NuxtLink class="proto-market-card" to="/market/tools" role="menuitem">
                  <span class="proto-market-card__icon"><Grid2X2 :size="20" aria-hidden="true" /></span>
                  <strong class="proto-market-card__title">工具</strong>
                  <small class="proto-market-card__desc">连接器，扩展能力</small>
                </NuxtLink>
                <NuxtLink class="proto-market-card" to="/market/skills" role="menuitem">
                  <span class="proto-market-card__icon"><Sparkles :size="20" aria-hidden="true" /></span>
                  <strong class="proto-market-card__title">技能</strong>
                  <small class="proto-market-card__desc">提示词，工作流</small>
                </NuxtLink>
              </div>
              <div class="proto-market-menu__foot">
                <span>发现更多 AI 生态资源</span>
                <NuxtLink class="proto-market-menu__more" to="/market/agents">查看全部 <ArrowRight :size="14" aria-hidden="true" /></NuxtLink>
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
          <NuxtLink class="proto-primary" :to="inMarket ? '/' : '/workspace'">{{ inMarket ? '回到首页' : '开始创作' }}</NuxtLink>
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
          <NuxtLink v-if="!inMarket" class="proto-mnav__item" to="/market/agents" role="menuitem" @click="mobileNav = false">
            <Store :size="17" aria-hidden="true" /> 市场
          </NuxtLink>
          <NuxtLink class="proto-mnav__item" to="/showcases" role="menuitem" @click="mobileNav = false">
            <GalleryHorizontalEnd :size="17" aria-hidden="true" /> 案例库
          </NuxtLink>
          <NuxtLink class="proto-mnav__item" to="/rewards" role="menuitem" @click="mobileNav = false">
            <Gift :size="17" aria-hidden="true" /> 奖励
          </NuxtLink>
          <NuxtLink class="proto-mnav__item" to="/client" role="menuitem" @click="mobileNav = false">
            <MonitorDown :size="17" aria-hidden="true" /> 客户端
          </NuxtLink>
          <NuxtLink class="proto-mnav__item" to="/docs" role="menuitem" @click="mobileNav = false">
            <BookOpen :size="17" aria-hidden="true" /> 文档
          </NuxtLink>
          <div class="proto-mnav__actions">
            <NuxtLink class="proto-mnav__login" to="/login" @click="mobileNav = false">登录</NuxtLink>
            <NuxtLink class="proto-mnav__cta" :to="inMarket ? '/' : '/workspace'" @click="mobileNav = false">{{ inMarket ? '回到首页' : '开始创作' }}</NuxtLink>
          </div>
        </div>
      </Transition>
    </div>
</template>

<script setup lang="ts">
import {
  ArrowRight, ChevronDown, ImagePlus, Clapperboard, LayoutDashboard, Store, Bot, Grid2X2,
  Gift, MonitorDown, BookOpen, Sun, Moon, MessageSquareText, Globe, Menu, X, GalleryHorizontalEnd,
  Images, Sparkles
} from 'lucide-vue-next'

// 站点名：与落地页共用同一 useFetch key，缓存复用、值一致。lazy 不阻塞渲染。
const { publicApiURL } = usePublicApi()
const { data: publicConfig } = useFetch<any>(publicApiURL('/api/public/config'), {
  key: 'landing-public-config',
  default: () => ({ app_name: '像素群岛' }),
  transform: (response: any) => response.data,
  lazy: true
})
const appName = computed(() => normalizeBrandName(publicConfig.value?.app_name))

const { theme, toggleTheme } = useThemeMode()
const mobileNav = ref(false)

// 当前若在市场板块（/market/*）内：隐藏导航里冗余的「市场」项，右侧 CTA 改为「回到首页」
const route = useRoute()
const inMarket = computed(() => route.path.startsWith('/market'))

// 顶部悬浮导航：下滑收起、上滑出现（rAF 节流），与落地页逻辑一致。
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
onMounted(() => {
  lastScrollY = window.scrollY || 0
  window.addEventListener('scroll', onNavScroll, { passive: true })
})
onBeforeUnmount(() => {
  if (process.client) window.removeEventListener('scroll', onNavScroll)
})
</script>

<style scoped>
/* 顶部悬浮导航样式：提取自 LandingPage，首页与市场页共用，保证视觉与动画一致。 */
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
:global(:root[data-theme='dark'] .proto-market-card:hover), :global(:root[data-theme='dark'] .proto-market-card:focus-visible) { background: color-mix(in srgb, var(--ds-accent) 14%, var(--ds-surface-2)); border-color: color-mix(in srgb, var(--ds-accent) 50%, var(--ds-border)); }
/* ── 「工作台」二级菜单：复用市场全部样式，仅改为 2×2 横向卡片 ───────────── */
.proto-market-menu--tools { width: 440px; }
.proto-market-menu--tools .proto-market-grid { grid-template-columns: 1fr 1fr; gap: 9px; }
.proto-market-menu--tools .proto-market-card { flex-direction: row; align-items: center; gap: 11px; text-align: left; padding: 12px 12px; }
.proto-market-menu--tools .proto-market-card__icon { margin-bottom: 0; flex: 0 0 auto; }
.proto-market-card__body { display: flex; flex-direction: column; min-width: 0; }
.proto-nav__actions { display: flex; align-items: center; gap: 10px; }
.proto-theme {
  display: inline-flex; align-items: center; justify-content: center;
  width: 34px !important; height: 34px !important; min-height: 34px !important; max-height: 34px !important; flex: 0 0 auto;
  padding: 0 !important; line-height: 1 !important;
  border: 1px solid var(--ds-border); border-radius: 10px !important;
  background: transparent; color: var(--ds-accent); cursor: pointer;
  transition: background var(--ds-motion) var(--ds-ease), border-color var(--ds-motion) var(--ds-ease);
}
.proto-theme:hover { background: var(--ds-surface-2); border-color: var(--ds-border-strong); }
.proto-theme:focus-visible { outline: 2px solid var(--ds-border-focus); outline-offset: 2px; }
.proto-link { color: var(--ds-muted); font-size: 14px !important; font-weight: 720; line-height: 1 !important; text-decoration: none; height: 34px !important; min-height: 34px !important; max-height: 34px !important; display: inline-flex; align-items: center; border-radius: 10px !important; padding: 0 12px !important; }
.proto-link:hover { color: var(--ds-text); }
.proto-primary {
  height: 34px !important; min-height: 34px !important; max-height: 34px !important; display: inline-flex; align-items: center; border: 0; border-radius: 10px !important; padding: 0 13px !important;
  background: var(--ds-primary); color: var(--ds-primary-text); text-decoration: none; font-size: 14px !important; font-weight: 820; line-height: 1 !important;
  transition: background var(--ds-motion) var(--ds-ease);
}
.proto-primary:hover { background: var(--ds-primary-hover); }
:global(html body .lp-navwrap .proto-nav__actions .proto-link),
:global(html body .lp-navwrap .proto-nav__actions .proto-primary) {
  height: 34px !important;
  min-height: 34px !important;
  max-height: 34px !important;
  border-radius: 10px !important;
  padding-top: 0 !important;
  padding-bottom: 0 !important;
  line-height: 1 !important;
  box-shadow: none !important;
}
:global(html body .lp-navwrap .proto-nav__actions .proto-theme) {
  width: 34px !important;
  height: 34px !important;
  min-width: 34px !important;
  min-height: 34px !important;
  max-width: 34px !important;
  max-height: 34px !important;
  border-radius: 10px !important;
  box-shadow: none !important;
}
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
.proto-mnav__cta { background: var(--ds-primary); color: var(--ds-primary-text); }
.lp-mnav-enter-active, .lp-mnav-leave-active { transition: opacity 180ms ease, transform 180ms ease; }
.lp-mnav-enter-from, .lp-mnav-leave-to { opacity: 0; transform: translateY(-8px); }

@media (max-width: 980px) {
  .proto-nav__links { display: none; }
  .proto-nav__actions .proto-link, .proto-nav__actions .proto-primary { display: none; }
  .proto-burger { display: inline-flex; }
  .proto-mnav { display: flex; }
  .lp-navwrap { flex-direction: column; align-items: center; padding: 12px 16px 0; }
}
</style>
