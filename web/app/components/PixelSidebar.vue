<template>
  <aside class="pixel-sidebar" :class="{ 'pixel-sidebar--dense': items.length > 18 }">
    <NuxtLink class="pixel-sidebar__brand" :to="brandTo">
      <span class="pixel-sidebar__logo">
        <img :src="logo" alt="" />
      </span>
      <span>
        <strong style="letter-spacing: 1.4px !important">{{ title }}</strong>
        <small>{{ subtitle }}</small>
      </span>
    </NuxtLink>

    <nav class="pixel-sidebar__nav" :aria-label="`${title}导航`">
      <div v-for="group in groupedItems" :key="group.name" class="pixel-sidebar__group">
        <button
          v-if="group.name"
          class="pixel-sidebar__group-title"
          type="button"
          :aria-expanded="!collapsedGroups[group.name]"
          @click="collapsedGroups[group.name] = !collapsedGroups[group.name]"
        >
          <span>{{ group.name }}</span>
          <ChevronDown :class="{ collapsed: collapsedGroups[group.name] }" :size="13" :stroke-width="2" aria-hidden="true" />
        </button>
        <div v-show="!group.name || !collapsedGroups[group.name]" class="pixel-sidebar__group-list">
          <NuxtLink
            v-for="item in group.items"
            :key="item.to"
            class="pixel-sidebar__item"
            :class="{ active: isActive(item.to) }"
            :to="item.to"
            :title="item.label"
          >
            <span class="pixel-sidebar__icon" aria-hidden="true">
              <component :is="navIcon(item.to, item.icon)" :size="16" :stroke-width="1.9" />
            </span>
            <strong>{{ item.label }}</strong>
          </NuxtLink>
        </div>
      </div>
    </nav>

    <div v-if="note" class="pixel-sidebar__note">
      <span>{{ note.eyebrow }}</span>
      <strong>{{ note.title }}</strong>
      <p>{{ note.text }}</p>
    </div>
  </aside>
</template>

<script setup lang="ts">
import type { Component } from 'vue'
import {
  Activity,
  BadgeCheck,
  BadgePercent,
  Banknote,
  BarChart3,
  Bot,
  BriefcaseBusiness,
  ChevronDown,
  Clapperboard,
  CircleDot,
  ClipboardCheck,
  Cpu,
  CreditCard,
  DatabaseBackup,
  Download,
  FileText,
  FolderKanban,
  GalleryHorizontalEnd,
  Handshake,
  Heart,
  ImagePlus,
  Images,
  KeyRound,
  Layers3,
  LayoutDashboard,
  LayoutTemplate,
  LineChart,
  Link2,
  ListChecks,
  LockKeyhole,
  Maximize,
  PackageOpen,
  PlugZap,
  Rocket,
  Route,
  ScrollText,
  Scissors,
  Settings2,
  ShieldCheck,
  ShoppingBag,
  ShoppingCart,
  SlidersHorizontal,
  Sparkles,
  Store,
  TextCursorInput,
  UserCog,
  Users,
  WalletCards,
  WandSparkles,
  Workflow
} from 'lucide-vue-next'

const route = useRoute()

const props = withDefaults(defineProps<{
  title?: string
  subtitle?: string
  logo?: string
  brandTo?: string
  items: Array<{ label: string; to: string; icon?: string; group?: string }>
  note?: { eyebrow: string; title: string; text: string } | null
}>(), {
  title: '像素工坊',
  subtitle: 'AI 视觉工作台',
  logo: '/brand/pixel-workshop-logo.svg',
  brandTo: '/',
  note: null
})

function isActive(to: string) {
  if (to.includes('?')) return route.fullPath === to || route.fullPath.startsWith(`${to}&`)
  if (to === '/' || to === '/admin' || to === '/agent') return route.path === to
  return route.path === to || route.path.startsWith(`${to}/`)
}

const collapsedGroups = reactive<Record<string, boolean>>({})

// 默认展开的分组（前台：创作中心/我的资产；后台：日常运营），其余分组默认收起
const defaultOpenGroups = new Set(['创作中心', '我的资产', '日常运营'])

const groupedItems = computed(() => {
  const groups: Array<{ name: string; items: Array<{ label: string; to: string; icon?: string; group?: string }> }> = []
  for (const item of props.items) {
    const name = item.group || ''
    let group = groups.find((entry) => entry.name === name)
    if (!group) {
      group = { name, items: [] }
      groups.push(group)
      // 仅在首次遇到该分组时设定默认折叠态：白名单内默认展开，其余默认收起
      if (name && !(name in collapsedGroups)) {
        collapsedGroups[name] = !defaultOpenGroups.has(name)
      }
    }
    group.items.push(item)
  }
  return groups
})

const navIcons: Record<string, Component> = {
  '/workspace': WandSparkles,
  '/workspace?tool=image-generate': Sparkles,
  '/workspace?tool=text-to-image': TextCursorInput,
  '/workspace?tool=image-to-image': ImagePlus,
  '/workspace?tool=ecommerce': ShoppingBag,
  '/workspace?tool=repair': WandSparkles,
  '/workspace?tool=upscale': Maximize,
  '/workspace?tool=remove-background': Scissors,
  '/workspace?tool=video': Clapperboard,
  '/workspace?tool=text-generate': ScrollText,
  '/workspace?tool=site-builder': LayoutTemplate,
  '/workspace?tool=models': Cpu,
  '/workspace?tool=prompts': FileText,
  '/workspace?tool=tasks': ListChecks,
  '/workspace?tool=downloads': Download,
  '/workspace?tool=ledger': WalletCards,
  '/market': Store,
  '/rewards': BadgePercent,
  '/client': Download,
  '/docs': FileText,
  '/showcases': GalleryHorizontalEnd,
  '/industry-selection': BriefcaseBusiness,
  '/industry-workspace': Sparkles,
  '/repair': ImagePlus,
  '/upscale': Maximize,
  '/projects': FolderKanban,
  '/works': Images,
  '/favorites': Heart,
  '/billing': CreditCard,
  '/orders': ShoppingCart,
  '/account': UserCog,
  '/security': LockKeyhole,
  '/affiliate': BadgePercent,
  '/agent/apply': Handshake,
  '/agent': Store,
  '/agent/customers': Users,
  '/agent/invites': Link2,
  '/agent/earnings': WalletCards,
  '/agent/settlements': Banknote,
  '/agent/industry-data': LineChart,
  '/agent/assets': PackageOpen,
  '/agent/settings': Settings2,
  '/admin': LayoutDashboard,
  '/admin/dashboard': BarChart3,
  '/admin/tasks': ListChecks,
  '/admin/onboarding': Rocket,
  '/admin/launch-readiness': ShieldCheck,
  '/admin/external-services': PlugZap,
  '/admin/market': Store,
  '/admin/connectors': PlugZap,
  '/admin/reward-submissions': ClipboardCheck,
  '/admin/core-workflow': Workflow,
  '/admin/uat': ClipboardCheck,
  '/admin/config-center': Settings2,
  '/admin/model-routing': Route,
  '/admin/models': Cpu,
  '/admin/site-settings': SlidersHorizontal,
  '/admin/operations': Activity,
  '/admin/users': Users,
  '/admin/orders': ShoppingCart,
  '/admin/plans': CreditCard,
  '/admin/agents': Handshake,
  '/admin/affiliate': BadgePercent,
  '/admin/industry-scenes': Layers3,
  '/admin/prompt-strategy': FileText,
  '/admin/ai-label': BadgeCheck,
  '/admin/roles': KeyRound,
  '/admin/backups': DatabaseBackup,
  '/admin/logs': ScrollText,
  '/admin/risk-control': ShieldCheck
}

const iconAliases: Record<string, Component> = {
  Sparkles,
  TextCursorInput,
  ImagePlus,
  ShoppingBag,
  WandSparkles,
  Maximize,
  Maximize2: Maximize,
  Scissors,
  Clapperboard,
  Cpu,
  FileText,
  GalleryHorizontalEnd,
  FolderKanban,
  Heart,
  Images,
  ListChecks,
  Download,
  WalletCards,
  CreditCard,
  ShoppingCart,
  UserCog,
  LockKeyhole
  ,
  Bot,
  LayoutTemplate,
  PlugZap,
  Store,
  BadgePercent
}

function navIcon(to: string, icon?: string) {
  if (icon && iconAliases[icon]) return iconAliases[icon]
  return navIcons[to] || CircleDot
}
</script>

<style scoped>
.pixel-sidebar {
  position: sticky;
  top: 0;
  height: 100vh;
  min-height: 0;
  display: grid;
  grid-template-rows: auto 1fr auto;
  gap: 16px;
  border: 0;
  border-radius: 0;
  border-right: 1px solid var(--ds-sidebar-border);
  background: var(--ds-sidebar-bg);
  padding: 18px 14px;
  color: var(--ds-sidebar-text);
  box-shadow: none;
}

.pixel-sidebar--dense {
  grid-template-rows: auto minmax(0, 1fr);
}

.pixel-sidebar__brand {
  display: flex;
  align-items: center;
  gap: 12px;
  height: 52px;
  border-radius: 10px;
  padding: 0 8px;
  color: var(--ds-sidebar-text);
  text-decoration: none;
  background: transparent;
}

.pixel-sidebar__logo {
  width: 34px;
  height: 34px;
  display: grid;
  place-items: center;
  flex: 0 0 auto;
  border: 1px solid var(--ds-sidebar-icon-border);
  border-radius: 9px;
  background: var(--ds-sidebar-logo-bg);
  box-shadow: none;
}

.pixel-sidebar__logo img {
  width: 20px;
  height: 20px;
  object-fit: contain;
}

.pixel-sidebar__brand strong,
.pixel-sidebar__brand small {
  display: block;
}

.pixel-sidebar__brand strong {
  font-family: var(--site-font);
  font-size: 15px;
  font-weight: 760;
  line-height: 1;
}

.pixel-sidebar__brand small {
  margin-top: 4px;
  color: var(--ds-sidebar-muted);
  font-size: 11px;
  font-weight: 620;
  letter-spacing: 0;
}

.pixel-sidebar__nav {
  display: grid;
  align-content: start;
  gap: 12px;
  overflow: auto;
  padding: 4px 2px 10px 0;
  overscroll-behavior: contain;
}

.pixel-sidebar__group {
  display: grid;
  gap: 5px;
}

.pixel-sidebar__group-title {
  height: 26px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  border: 0;
  border-radius: 7px;
  padding: 0 9px;
  background: transparent;
  color: var(--ds-sidebar-muted);
  font-size: 11px;
  font-weight: 760;
  letter-spacing: 0.03em;
  cursor: pointer;
}

.pixel-sidebar__group-title:hover {
  color: var(--ds-sidebar-text);
  background: color-mix(in srgb, var(--ds-sidebar-active-bg) 52%, transparent);
}

.pixel-sidebar__group-title svg {
  transition: transform var(--ds-motion-fast) var(--ds-ease);
}

.pixel-sidebar__group-title svg.collapsed {
  transform: rotate(-90deg);
}

.pixel-sidebar__group-list {
  display: grid;
  gap: 2px;
}

.pixel-sidebar__item {
  min-height: 34px;
  display: flex;
  align-items: center;
  gap: 9px;
  border: 1px solid transparent;
  border-radius: 8px;
  padding: 0 9px;
  color: var(--ds-sidebar-muted);
  text-decoration: none;
  font-size: 13px;
  font-weight: 640;
  background: transparent;
  transition:
    background 160ms ease,
    border-color 160ms ease,
    color 160ms ease,
    transform 160ms ease;
}

.pixel-sidebar__icon {
  width: 22px;
  height: 22px;
  display: grid;
  place-items: center;
  flex: 0 0 auto;
  border: 0;
  border-radius: 6px;
  background: transparent;
  color: var(--ds-sidebar-icon);
}

.pixel-sidebar__item.active,
.pixel-sidebar__item:hover {
  color: var(--ds-sidebar-active-text);
  border-color: var(--ds-sidebar-active-border);
  background: var(--ds-sidebar-active-bg);
  transform: none;
}

.pixel-sidebar__item.active .pixel-sidebar__icon,
.pixel-sidebar__item:hover .pixel-sidebar__icon {
  border-color: var(--ds-sidebar-active-icon-border);
  background: var(--ds-sidebar-active-icon-bg);
  color: var(--ds-sidebar-active-icon);
}

.pixel-sidebar__note {
  border: 1px solid var(--ds-sidebar-note-border);
  border-radius: 12px;
  background: var(--ds-sidebar-note-bg);
  padding: 12px;
}

.pixel-sidebar--dense .pixel-sidebar__note {
  display: none;
}

.pixel-sidebar__note span {
  color: var(--ds-sidebar-accent);
  font-family: var(--site-font);
  font-size: 10px;
  font-weight: 720;
  letter-spacing: 0.08em;
}

.pixel-sidebar__note strong {
  display: block;
  margin-top: 6px;
  font-size: 14px;
  line-height: 1.35;
}

.pixel-sidebar__note p {
  margin: 6px 0 0;
  color: var(--ds-sidebar-muted);
  font-size: 12px;
  line-height: 1.55;
}

@media (max-width: 980px) {
  .pixel-sidebar {
    position: relative;
    top: auto;
    height: auto;
    min-height: 0;
    grid-template-rows: auto auto;
  }

  .pixel-sidebar--dense {
    grid-template-rows: auto auto;
  }

  .pixel-sidebar__nav {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(128px, 1fr));
    gap: 8px;
    /* 限高 + 内部滚动：避免 20+ 导航项在手机端把页面内容挤到很下面 */
    max-height: 40vh;
    overflow-y: auto;
    -webkit-overflow-scrolling: touch;
    padding: 2px 2px 6px;
  }

  .pixel-sidebar__item {
    min-width: 0;
  }

  .pixel-sidebar__note {
    display: none;
  }
}
</style>
