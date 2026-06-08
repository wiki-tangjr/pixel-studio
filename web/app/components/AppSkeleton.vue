<template>
  <!-- 多行文本骨架 -->
  <div v-if="variant === 'lines'" class="ds-skel-lines" :style="{ gap }">
    <div
      v-for="n in lines"
      :key="n"
      class="ds-skeleton"
      :style="{ height, width: n === lines && lines > 1 ? lastWidth : '100%', borderRadius: radius }"
    />
  </div>
  <!-- 卡片网格骨架（用于列表/网格加载态） -->
  <div v-else-if="variant === 'grid'" class="ds-skel-grid" :style="{ '--cols': String(columns), gap }">
    <div
      v-for="n in count"
      :key="n"
      class="ds-skeleton"
      :style="{ height, borderRadius: radius }"
    />
  </div>
  <!-- 单块骨架 -->
  <div v-else class="ds-skeleton" :style="{ height, width, borderRadius: radius }" />
</template>

<script setup lang="ts">
// 通用骨架屏占位。微光样式在 main.css 的 .ds-skeleton（reduced-motion 自动停摆）。
withDefaults(
  defineProps<{
    variant?: 'block' | 'lines' | 'grid'
    height?: string
    width?: string
    radius?: string
    gap?: string
    lines?: number
    lastWidth?: string
    count?: number
    columns?: number
  }>(),
  {
    variant: 'block',
    height: '16px',
    width: '100%',
    radius: '10px',
    gap: '10px',
    lines: 3,
    lastWidth: '60%',
    count: 6,
    columns: 3
  }
)
</script>

<style scoped>
.ds-skel-lines {
  display: flex;
  flex-direction: column;
}
.ds-skel-grid {
  display: grid;
  grid-template-columns: repeat(var(--cols, 3), minmax(0, 1fr));
}
@media (max-width: 720px) {
  .ds-skel-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}
</style>
