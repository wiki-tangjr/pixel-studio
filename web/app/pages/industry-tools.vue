<template>
  <PixelShell
    :logo="siteLogo"
    :nav-items="userNavItems"
    :note="userShellNote"
    subtitle="行业工具"
    title="像素工坊"
    variant="user"
  >
    <section class="px-page-head">
      <div>
        <p class="px-eyebrow">INDUSTRY TOOLS</p>
        <h1>{{ activeScene.short }}修复与放大</h1>
        <p>同一个行业下，素材上传后可继续做修复、放大、局部重绘和背景替换。</p>
      </div>
      <div class="px-actions">
        <NuxtLink class="px-btn-ghost" :to="`/industry-workspace?scene=${activeScene.code}`">返回行业生图</NuxtLink>
        <NuxtLink class="px-btn-ghost" to="/repair">图像修复</NuxtLink>
        <NuxtLink class="px-btn-secondary" to="/upscale">高清放大</NuxtLink>
      </div>
    </section>

    <StudioTaskPanel
      :default-scene="activeScene.code"
      default-task-type="image_edit"
      eyebrow="MATERIAL LAB"
      title="把客户素材，处理到能交付"
      :description="`${activeScene.label}常见素材会保留前后对比，适合先让客户确认方向再进入付费交付。`"
      submit-label="创建素材处理任务"
      show-compare
    />
  </PixelShell>
</template>

<script setup lang="ts">
import { userNavItems, userShellNote } from '../utils/pixelNav'
import { getStudioScene } from '../utils/studioCatalog'

definePageMeta({ middleware: ['auth'] })

const route = useRoute()
const siteLogo = '/brand/pixel-workshop-logo.svg'
const activeScene = computed(() => getStudioScene(typeof route.query.scene === 'string' ? route.query.scene : 'photo_studio'))
</script>
