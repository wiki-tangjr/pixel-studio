<template>
  <PixelShell
    :logo="siteLogo"
    :nav-items="userNavItems"
    :note="userShellNote"
    subtitle="行业入口"
    title="像素群岛"
    variant="user"
  >
    <section class="px-page-head">
      <div>
        <p class="px-eyebrow">MY INDUSTRY</p>
        <h1>选择你的行业入口</h1>
        <p>不同客户进来后，先进入自己行业下的细分场景，再进行生图、改图、修复或放大。</p>
      </div>
      <div class="px-actions">
        <NuxtLink class="px-btn-ghost" to="/workspace">综合工作台</NuxtLink>
        <NuxtLink class="px-btn-secondary" to="/projects">项目库</NuxtLink>
      </div>
    </section>

    <section class="industry-grid">
      <NuxtLink
        v-for="scene in scenes"
        :key="scene.code"
        class="industry-card"
        :to="`/industry-workspace?scene=${scene.code}`"
      >
        <img :src="scene.heroImage" :alt="scene.label" />
        <div>
          <span>{{ scene.badge }}</span>
          <h2>{{ scene.label }}</h2>
          <p>{{ scene.description }}</p>
          <div class="service-row">
            <small v-for="service in scene.services" :key="service">{{ service }}</small>
          </div>
        </div>
      </NuxtLink>
    </section>
  </PixelShell>
</template>

<script setup lang="ts">
import { userNavItems, userShellNote } from '../utils/pixelNav'
import { studioScenes } from '../utils/studioCatalog'

definePageMeta({ middleware: ['auth'] })

const siteLogo = '/brand/pixel-islands-logo.svg'
const scenes = studioScenes
</script>

<style scoped>
.industry-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 18px;
}

.industry-card {
  overflow: hidden;
  min-height: 560px;
  display: grid;
  grid-template-rows: 290px 1fr;
  border: 1px solid var(--luxury-border);
  border-radius: var(--ds-radius-card);
  background: var(--ds-surface-alpha);
  box-shadow: var(--luxury-shadow);
  color: inherit;
  text-decoration: none;
  transition: transform var(--ds-motion) var(--ds-ease), box-shadow var(--ds-motion) var(--ds-ease), border-color var(--ds-motion) var(--ds-ease);
}

.industry-card:hover {
  transform: translateY(-2px);
  border-color: var(--ds-border-focus);
  box-shadow: var(--luxury-shadow-strong);
}

.industry-card img {
  width: 100%;
  height: 100%;
  object-fit: cover;
  transition: transform var(--ds-motion-slow) var(--ds-ease);
}

.industry-card:hover img {
  transform: scale(1.03);
}

.industry-card div {
  padding: 26px;
}

.industry-card span {
  color: var(--luxury-gold);
  font-family: var(--luxury-mono);
  font-size: 12px;
  letter-spacing: 0.16em;
  font-weight: 900;
}

.industry-card h2 {
  margin: 10px 0 0;
  color: var(--luxury-navy);
  font-size: clamp(20px, 1.8vw, 24px);
  line-height: 1.25;
}

.industry-card p {
  color: var(--ds-muted);
  line-height: 1.8;
}

.service-row {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  padding: 0 !important;
}

.service-row small {
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-control);
  background: var(--ds-surface);
  color: var(--ds-heading);
  padding: 8px 10px;
  font-weight: 900;
}

@media (max-width: 1180px) {
  .industry-grid {
    grid-template-columns: 1fr 1fr;
  }
}

@media (max-width: 760px) {
  .industry-grid {
    grid-template-columns: 1fr;
  }
}
</style>
