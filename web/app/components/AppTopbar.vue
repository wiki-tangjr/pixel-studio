<template>
  <header class="topbar">
    <div class="title-cluster">
      <span class="topbar-icon" aria-hidden="true">
        <component :is="headerIcon" :size="20" :stroke-width="1.9" />
      </span>
      <div>
        <p class="eyebrow">{{ eyebrow }}</p>
        <h1>{{ title }}</h1>
        <p class="subtext">{{ subtitle }}</p>
      </div>
    </div>

    <div class="actions">
      <slot />
    </div>
  </header>
</template>

<script setup lang="ts">
import type { Component } from 'vue'
import { computed } from 'vue'
import {
  Activity,
  BadgeCheck,
  Boxes,
  Brain,
  BriefcaseBusiness,
  ClipboardCheck,
  CloudCog,
  DatabaseBackup,
  FileClock,
  Gauge,
  Image,
  KeyRound,
  Layers3,
  LineChart,
  ListChecks,
  PackageCheck,
  PanelTop,
  ReceiptText,
  Rocket,
  Route,
  ShieldCheck,
  SlidersHorizontal,
  Sparkles,
  Users,
  WalletCards
} from 'lucide-vue-next'

defineProps<{
  eyebrow: string
  title: string
  subtitle: string
}>()

const route = useRoute()

const routeIcons: Array<[RegExp, Component]> = [
  [/^\/admin\/dashboard/, LineChart],
  [/^\/admin\/tasks/, ListChecks],
  [/^\/admin\/onboarding/, Rocket],
  [/^\/admin\/launch-readiness/, ClipboardCheck],
  [/^\/admin\/external-services/, CloudCog],
  [/^\/admin\/core-workflow/, Route],
  [/^\/admin\/uat/, BadgeCheck],
  [/^\/admin\/config-center/, SlidersHorizontal],
  [/^\/admin\/model-routing/, Route],
  [/^\/admin\/models/, Brain],
  [/^\/admin\/site-settings/, PanelTop],
  [/^\/admin\/operations/, Gauge],
  [/^\/admin\/users/, Users],
  [/^\/admin\/orders/, ReceiptText],
  [/^\/admin\/plans/, WalletCards],
  [/^\/admin\/agents/, BriefcaseBusiness],
  [/^\/admin\/affiliate/, WalletCards],
  [/^\/admin\/industry-scenes/, Boxes],
  [/^\/admin\/prompt-strategy/, Sparkles],
  [/^\/admin\/ai-label/, Image],
  [/^\/admin\/roles/, ShieldCheck],
  [/^\/admin\/backups/, DatabaseBackup],
  [/^\/admin\/logs/, FileClock],
  [/^\/admin\/risk-control/, ShieldCheck],
  [/^\/agent\/customers/, Users],
  [/^\/agent\/invites/, KeyRound],
  [/^\/agent\/earnings/, ReceiptText],
  [/^\/agent\/settlements/, WalletCards],
  [/^\/agent\/industry-data/, LineChart],
  [/^\/agent\/assets/, PackageCheck],
  [/^\/agent\/settings/, SlidersHorizontal],
  [/^\/showcases/, Image],
  [/^\/product-rules/, ClipboardCheck],
  [/^\/admin$/, Gauge],
  [/^\/agent$/, BriefcaseBusiness]
]

const headerIcon = computed(() => {
  const match = routeIcons.find(([pattern]) => pattern.test(route.path))
  return match?.[1] || Activity
})
</script>

<style scoped>
.topbar {
  position: relative;
  overflow: visible;
  padding: 0 0 20px;
  display: grid;
  grid-template-columns: minmax(0, 1fr) auto;
  gap: 20px;
  align-items: center;
  border: 0;
  border-bottom: 1px solid var(--ds-border);
  border-radius: 0;
  background: transparent;
  box-shadow: none;
  backdrop-filter: none;
  transition: transform 260ms ease, box-shadow 260ms ease, border-color 260ms ease;
}

.topbar:hover {
  transform: none;
  border-color: var(--ds-border);
  box-shadow: none;
}

.eyebrow {
  margin: 0 0 6px;
  font-family: var(--site-font);
  font-size: 11px;
  letter-spacing: 0.08em;
  text-transform: uppercase;
  color: var(--ds-accent);
  font-weight: 760;
}

h1 {
  margin: 0;
  color: var(--ds-heading);
  font-size: clamp(24px, 2vw, 32px);
  line-height: 1.16;
  letter-spacing: 0;
  overflow-wrap: anywhere;
  text-wrap: balance;
}

.subtext {
  margin: 7px 0 0;
  color: var(--ds-muted);
  font-size: 13px;
  line-height: 1.58;
}

.actions {
  position: relative;
  z-index: 2;
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  justify-content: flex-end;
  max-width: min(760px, 58vw);
}

.actions :deep(a),
.actions :deep(button) {
  border-radius: var(--ds-radius-control) !important;
}

.topbar > div:first-child {
  position: relative;
  z-index: 2;
}

.title-cluster {
  display: grid;
  grid-template-columns: 34px minmax(0, 1fr);
  gap: 12px;
  align-items: center;
}

.topbar-icon {
  width: 34px;
  height: 34px;
  display: inline-grid;
  place-items: center;
  border: 1px solid var(--ds-border);
  border-radius: 9px;
  background: var(--ds-surface-2);
  color: var(--ds-accent);
}

@media (max-width: 900px) {
  .topbar {
    grid-template-columns: 1fr;
  }

  .actions {
    justify-content: flex-start;
    max-width: 100%;
  }
}
</style>
