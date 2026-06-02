<template>
  <AppAdminShell>
    <AppTopbar eyebrow="用户管理" title="用户与余额" subtitle="查看用户资料、联系方式、语言主题和钱包状态。">
      <NuxtLink class="nav-btn" to="/admin">配置中心</NuxtLink>
      <NuxtLink class="nav-btn" to="/admin/orders">订单管理</NuxtLink>
      <button class="primary-btn" :disabled="loading" @click="refresh">{{ loading ? '刷新中' : '刷新' }}</button>
    </AppTopbar>

    <section class="panel">
      <p class="panel-title">用户列表</p>
      <div class="data-list">
        <article v-for="user in users" :key="user.id" class="data-row">
          <div class="user-cell">
            <img :src="user.avatar_url" alt="头像" />
            <div>
              <strong>{{ user.nickname }}</strong>
              <span>{{ user.email }}</span>
            </div>
          </div>
          <span>{{ user.mobile || '未绑定手机' }}</span>
          <span>{{ user.locale }}</span>
          <span class="theme-chip">{{ user.theme }}</span>
        </article>
        <div v-if="users.length === 0" class="px-empty">
          <strong>暂无用户</strong>
          <span>用户注册后会出现在这里。</span>
        </div>
      </div>
    </section>
  </AppAdminShell>
</template>

<script setup lang="ts">
definePageMeta({ middleware: ['admin'] })
const { apiFetch } = useApiClient()
const { notifySuccess } = useAppFeedback()
const users = ref<any[]>([])
const loading = ref(false)
onMounted(load)
async function load() {
  loading.value = true
  try {
    const response = await apiFetch<any>('/api/admin/users')
    users.value = response.data || []
  } finally {
    loading.value = false
  }
}
async function refresh() {
  await load()
  notifySuccess('用户列表已刷新')
}
</script>

<style scoped>
.admin-shell { min-height: 100vh; padding: 24px; display: grid; gap: 16px; background: var(--ds-bg); }
.panel { border: 1px solid var(--ds-border); border-radius: var(--ds-radius-card); background: var(--ds-surface); box-shadow: var(--ds-shadow); padding: 18px; }
.panel-title { margin: 0 0 14px; color: #8c6535; font-size: 12px; letter-spacing: .16em; text-transform: uppercase; font-weight: 900; }
.data-list { display: grid; gap: 10px; }
.data-row { display: grid; grid-template-columns: minmax(260px, 1.6fr) minmax(150px, .8fr) 110px 96px; gap: 12px; align-items: center; border: 1px solid var(--ds-border); border-radius: var(--ds-radius-control); background: var(--ds-surface-2); padding: 12px; }
.user-cell { display: flex; align-items: center; gap: 12px; min-width: 0; }
.user-cell div { min-width: 0; display: grid; gap: 4px; }
.data-row img { width: 38px; height: 38px; border-radius: var(--ds-radius-control); object-fit: cover; }
.data-row strong { color: var(--ds-heading); font-size: 14px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.data-row span { color: var(--ds-muted); font-size: 13px; font-weight: 680; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.theme-chip { justify-self: start; min-height: 28px; display: inline-flex; align-items: center; border: 1px solid var(--ds-border); border-radius: var(--ds-radius-control); background: var(--ds-surface); color: var(--ds-heading) !important; padding: 0 9px; }
.nav-btn, .primary-btn { display: inline-flex; align-items: center; justify-content: center; min-height: 38px; border: 1px solid transparent; border-radius: var(--ds-radius-control); padding: 0 14px; text-decoration: none; font-weight: 760; cursor: pointer; }
.nav-btn { border-color: var(--ds-border); background: var(--ds-surface-2); color: var(--ds-heading); }
.primary-btn { background: var(--ds-primary); color: var(--ds-primary-text); }
@media (max-width: 1000px) { .data-row { grid-template-columns: 1fr; } }
</style>
