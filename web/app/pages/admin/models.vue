<template>
  <AppAdminShell subtitle="模型节点">
    <section class="px-page-head">
      <div>
        <p class="px-eyebrow">MODEL PROVIDERS</p>
        <h1>模型与供应商</h1>
        <p>查看已配置模型、供应商和能力标签，具体路由权重在模型路由页调整。</p>
      </div>
      <div class="px-actions">
        <NuxtLink class="px-btn-ghost" to="/admin/model-routing">模型路由</NuxtLink>
        <button class="px-btn" :disabled="loading" @click="refresh">{{ loading ? '刷新中' : '刷新' }}</button>
      </div>
    </section>

    <section class="px-grid-2">
      <article class="px-card">
        <div class="px-section-head">
          <div>
            <p class="px-eyebrow">PROVIDERS</p>
            <h2>供应商</h2>
          </div>
          <span class="px-tag">{{ providers.length }} 个</span>
        </div>
        <div class="px-data-table">
          <article v-for="provider in providers" :key="provider.id" class="px-data-row provider-row">
            <strong>{{ provider.name }}</strong>
            <span>{{ provider.id }}</span>
            <span class="px-status" :class="provider.enabled ? 'ok' : 'off'">{{ provider.enabled ? '启用' : '关闭' }}</span>
          </article>
          <div v-if="providers.length === 0" class="px-empty">
            <strong>暂无供应商</strong>
            <span>后端供应商列表接口已预留，当前无数据。</span>
          </div>
        </div>
      </article>

      <article class="px-card">
        <div class="px-section-head">
          <div>
            <p class="px-eyebrow">MODELS</p>
            <h2>模型能力</h2>
          </div>
          <span class="px-tag">{{ models.length }} 个</span>
        </div>
        <div class="px-data-table">
          <article v-for="model in models" :key="model.id || model.code" class="px-data-row model-row">
            <strong>{{ model.name || model.code }}</strong>
            <span>{{ model.provider_id || model.provider || '-' }}</span>
            <span>{{ model.capability || model.type || '-' }}</span>
            <span class="px-status" :class="model.enabled === false ? 'off' : 'ok'">{{ model.enabled === false ? '关闭' : '启用' }}</span>
          </article>
          <div v-if="models.length === 0" class="px-empty">
            <strong>暂无模型</strong>
            <span>请在后端补充模型列表数据或通过模型路由配置节点。</span>
          </div>
        </div>
      </article>
    </section>
  </AppAdminShell>
</template>

<script setup lang="ts">
definePageMeta({ middleware: ['admin'] })

const { apiFetch } = useApiClient()
const { notifySuccess } = useAppFeedback()
const providers = ref<any[]>([])
const models = ref<any[]>([])
const loading = ref(false)

onMounted(load)

async function load() {
  loading.value = true
  try {
    const [providerResponse, modelResponse] = await Promise.all([
      apiFetch<any>('/api/admin/providers'),
      apiFetch<any>('/api/admin/models')
    ])
    providers.value = providerResponse.data || []
    models.value = modelResponse.data || []
  } finally {
    loading.value = false
  }
}

async function refresh() {
  await load()
  notifySuccess('模型数据已刷新')
}
</script>

<style scoped>
.provider-row {
  grid-template-columns: minmax(0, 1fr) minmax(0, 1fr) 90px;
}

.model-row {
  grid-template-columns: minmax(0, 1fr) 120px 120px 90px;
}

@media (max-width: 900px) {
  .provider-row,
  .model-row {
    grid-template-columns: 1fr;
  }
}
</style>
