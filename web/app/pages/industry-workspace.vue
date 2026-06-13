<template>
  <PixelShell
    :logo="siteLogo"
    :nav-items="userNavItems"
    :note="userShellNote"
    subtitle="行业工作台"
    title="像素群岛"
    variant="user"
  >
    <section class="px-page-head">
      <div>
        <p class="px-eyebrow">SCENE WORKSPACE</p>
        <h1>{{ activeScene.label }}</h1>
        <p>{{ activeScene.description }}</p>
      </div>
      <div class="px-actions">
        <NuxtLink class="px-btn-ghost" to="/industry-selection">切换行业</NuxtLink>
        <NuxtLink class="px-btn-ghost" :to="`/industry-tools?scene=${activeScene.code}`">修复 / 放大</NuxtLink>
        <NuxtLink class="px-btn-secondary" to="/projects">项目库</NuxtLink>
      </div>
    </section>

    <section class="hero-scene">
      <div>
        <p class="px-eyebrow">{{ activeScene.badge }}</p>
        <h2>{{ activeScene.short }}客户只需要说需求，行业模板负责稳定出图</h2>
        <p>{{ activeScene.prompt }}</p>
        <div class="service-row">
          <span v-for="service in activeScene.services" :key="service">{{ service }}</span>
        </div>
      </div>
      <img :src="activeScene.heroImage" :alt="activeScene.label" />
    </section>

    <StudioTaskPanel
      :default-scene="activeScene.code"
      default-task-type="image_generate"
      eyebrow="PROMPT ATELIER"
      title="直接开始生成"
      description="只需描述想要的画面，行业模板会自动匹配风格、画幅与默认模型，直接开始生成。"
      submit-label="按行业模板生成"
      compact
    />

    <section class="sample-grid">
      <article v-for="sample in activeScene.samples" :key="sample.title" class="sample-card">
        <img :src="sample.image" :alt="sample.title" />
        <div>
          <span>示例提示词</span>
          <h3>{{ sample.title }}</h3>
          <p>{{ sample.prompt }}</p>
        </div>
      </article>
    </section>
  </PixelShell>
</template>

<script setup lang="ts">
import { userNavItems, userShellNote } from '../utils/pixelNav'
import { getStudioScene } from '../utils/studioCatalog'

definePageMeta({ middleware: ['auth'] })

const route = useRoute()
const siteLogo = '/brand/pixel-islands-logo.svg'
const activeScene = computed(() => getStudioScene(typeof route.query.scene === 'string' ? route.query.scene : 'ecommerce'))
</script>

<style scoped>
.hero-scene {
  display: grid;
  grid-template-columns: minmax(0, 0.78fr) minmax(380px, 0.72fr);
  gap: 20px;
  align-items: stretch;
  border: 1px solid var(--luxury-border);
  border-radius: var(--ds-radius-card);
  padding: 28px;
  background: var(--ds-surface-alpha);
  box-shadow: var(--luxury-shadow);
}

.hero-scene h2 {
  max-width: 26ch;
  margin: 12px 0 0;
  color: var(--luxury-navy);
  font-size: clamp(20px, 2vw, 24px);
  line-height: 1.3;
}

.hero-scene p:not(.px-eyebrow) {
  color: var(--ds-muted);
  line-height: 1.85;
}

.hero-scene img {
  width: 100%;
  min-height: 420px;
  height: 100%;
  border-radius: var(--ds-radius-image);
  object-fit: cover;
}

.service-row {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin-top: 22px;
}

.service-row span {
  border: 1px solid var(--ds-border);
  border-radius: var(--ds-radius-control);
  background: var(--ds-surface);
  color: var(--ds-heading);
  padding: 8px 12px;
  font-weight: 900;
}

.sample-grid {
  display: grid;
  grid-template-columns: repeat(5, minmax(0, 1fr));
  gap: 14px;
}

.sample-card {
  overflow: hidden;
  min-height: 360px;
  border: 1px solid var(--luxury-border);
  border-radius: var(--ds-radius-card);
  background: var(--ds-surface-alpha);
  box-shadow: var(--luxury-shadow);
  transition: transform var(--ds-motion) var(--ds-ease), box-shadow var(--ds-motion) var(--ds-ease);
}

.sample-card:hover {
  transform: translateY(-2px);
  box-shadow: var(--luxury-shadow-strong);
}

.sample-card img {
  width: 100%;
  height: 180px;
  object-fit: cover;
  transition: transform var(--ds-motion-slow) var(--ds-ease);
}

.sample-card:hover img {
  transform: scale(1.03);
}

.sample-card div {
  padding: 18px;
}

.sample-card span {
  color: var(--luxury-gold);
  font-size: 11px;
  letter-spacing: 0.14em;
  font-weight: 900;
}

.sample-card h3 {
  margin: 8px 0 0;
  color: var(--luxury-navy);
  font-size: 22px;
}

.sample-card p {
  color: var(--ds-muted);
  line-height: 1.65;
  font-size: 13px;
}

@media (max-width: 1280px) {
  .sample-grid {
    grid-template-columns: repeat(3, minmax(0, 1fr));
  }
}

@media (max-width: 900px) {
  .hero-scene,
  .sample-grid {
    grid-template-columns: 1fr;
  }
}
</style>
