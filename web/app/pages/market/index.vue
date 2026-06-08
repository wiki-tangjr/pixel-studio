<template>
  <div class="mkx">
    <!-- ══ 顶部分段控件：切换品类 ════════════════════════════════ -->
    <div class="mkx-seg-wrap">
      <div class="mkx-seg" role="tablist" aria-label="资源品类">
        <button
          v-for="t in KIND_TABS"
          :key="t.kind"
          class="mkx-seg__btn"
          :class="{ 'mkx-seg__btn--on': t.kind === activeKind }"
          type="button"
          role="tab"
          :aria-selected="t.kind === activeKind"
          @click="selectKind(t.kind)"
        >
          <component :is="t.icon" :size="15" aria-hidden="true" />
          {{ t.label }}
        </button>
      </div>
    </div>

    <EcosystemMarketplace
      :key="activeKind"
      :kind="activeKind"
      :title="meta.title"
      :description="meta.description"
      :eyebrow="meta.eyebrow"
      :shell-subtitle="meta.shellSubtitle"
      :primary-action-label="meta.primaryActionLabel"
    />
  </div>
</template>

<script setup lang="ts">
import { Bot, Cpu, FileText, Grid2X2, LayoutTemplate, Sparkles } from 'lucide-vue-next'

type KindMeta = {
  kind: string; label: string; icon: typeof Bot
  title: string; description: string; eyebrow: string; shellSubtitle: string; primaryActionLabel: string
}

const KIND_TABS: KindMeta[] = [
  { kind: 'agents', label: '行业助手', icon: Bot, title: '视觉行业助手', description: '按行业封装完整创作流程，适合高频商业图片任务。', eyebrow: 'VISUAL AGENTS', shellSubtitle: '视觉行业助手', primaryActionLabel: '运行' },
  { kind: 'models', label: '模型', icon: Cpu, title: '模型市场', description: '按能力、成本、供应商和状态选择适合的创作模型。', eyebrow: 'MODEL MARKET', shellSubtitle: '模型市场', primaryActionLabel: '选择' },
  { kind: 'prompts', label: '提示词', icon: FileText, title: '提示词市场', description: '把成熟行业提示词一键带入工作台，减少反复试错。', eyebrow: 'PROMPT MARKET', shellSubtitle: '提示词市场', primaryActionLabel: '带入' },
  { kind: 'skills', label: '技能', icon: Sparkles, title: '生图技能包', description: '把提示词优化、商品图增强、背景替换等动作封装成一键可用的技能。', eyebrow: 'IMAGE SKILLS', shellSubtitle: '技能市场', primaryActionLabel: '使用' },
  { kind: 'templates', label: '模板', icon: LayoutTemplate, title: '场景模板市场', description: '按平台和场景复用成熟构图、尺寸和参数。', eyebrow: 'TEMPLATE MARKET', shellSubtitle: '模板市场', primaryActionLabel: '使用' },
  { kind: 'tools', label: '工具', icon: Grid2X2, title: '外部工具与连接器', description: '统一查看模型、存储、支付、通知和分析连接器状态。', eyebrow: 'CONNECTORS', shellSubtitle: '连接器市场', primaryActionLabel: '查看' }
]

const KINDS = KIND_TABS.map((t) => t.kind)
const DEFAULT_KIND = 'agents'

const route = useRoute()

function normalizeKind(raw: unknown): string {
  const value = Array.isArray(raw) ? raw[0] : raw
  return typeof value === 'string' && KINDS.includes(value) ? value : DEFAULT_KIND
}

const activeKind = computed(() => normalizeKind(route.query.kind))
const meta = computed(() => KIND_TABS.find((t) => t.kind === activeKind.value) || KIND_TABS[0])

function selectKind(kind: string) {
  if (kind === activeKind.value) return
  navigateTo({ query: { ...route.query, kind } })
}
</script>

<style scoped>
.mkx { min-height: 100vh; background: var(--ds-bg); }
.mkx-seg-wrap {
  position: sticky; top: 0; z-index: 30;
  display: flex; justify-content: center;
  padding: 12px clamp(16px, 5vw, 56px) 0;
  background: color-mix(in srgb, var(--ds-bg) 86%, transparent);
  backdrop-filter: blur(14px);
}
.mkx-seg {
  display: inline-flex; flex-wrap: wrap; justify-content: center; gap: 4px;
  padding: 5px; border: 1px solid var(--ds-border); border-radius: 14px; background: var(--ds-surface);
  box-shadow: var(--ds-shadow-sm, 0 8px 22px rgba(28, 24, 18, .08));
}
.mkx-seg__btn {
  display: inline-flex; align-items: center; gap: 6px;
  padding: 8px 15px; border: 0; border-radius: 10px; background: none;
  color: var(--ds-muted); font-size: 13px; font-weight: 740; cursor: pointer;
  transition: color .15s, background .15s, box-shadow .15s;
}
.mkx-seg__btn:hover { color: var(--ds-heading); }
.mkx-seg__btn--on {
  background: var(--ds-accent); color: #fff;
  box-shadow: 0 6px 16px color-mix(in srgb, var(--ds-accent) 32%, transparent);
}
.mkx-seg__btn--on:hover { color: #fff; }

@media (max-width: 560px) {
  .mkx-seg { width: 100%; }
  .mkx-seg__btn { flex: 1 1 auto; justify-content: center; }
}
</style>
