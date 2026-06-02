<template>
  <AppAdminShell subtitle="角色权限">
    <section class="px-page-head">
      <div>
        <p class="px-eyebrow">ROLES</p>
        <h1>权限与角色</h1>
        <p>总管理员、运营、代理商和普通用户的权限边界需要清楚可见。</p>
      </div>
      <div class="px-actions">
        <NuxtLink class="px-btn-ghost" to="/admin/operations">运营设置</NuxtLink>
        <button class="px-btn-secondary" :disabled="loading" @click="refresh">{{ loading ? '刷新中' : '刷新角色' }}</button>
      </div>
    </section>

    <section class="px-grid-4">
      <article v-for="role in roles" :key="role.name" class="px-card role-card">
        <p class="px-eyebrow">{{ role.key }}</p>
        <h2>{{ role.name }}</h2>
        <p class="px-muted">{{ role.description || role.text }}</p>
        <div class="role-perms">
          <span v-for="perm in role.permissions" :key="perm" class="px-tag">{{ perm }}</span>
        </div>
      </article>
    </section>

    <section class="px-dark-card">
      <p class="px-eyebrow">ROLE API</p>
      <h2>基础权限接口已接入</h2>
      <p>角色列表和权限点来自后端，本地可保存编辑；生产环境还需要接管理员账号分配和更细审计。</p>
    </section>
  </AppAdminShell>
</template>

<script setup lang="ts">
definePageMeta({ middleware: ['admin'] })

const { apiFetch } = useApiClient()
const { notifySuccess } = useAppFeedback()
const roles = ref<any[]>([])
const loading = ref(false)

onMounted(load)

async function load() {
  loading.value = true
  try {
    const response = await apiFetch<any>('/api/admin/roles')
    roles.value = Array.isArray(response.data) ? response.data : []
  } finally {
    loading.value = false
  }
}

async function refresh() {
  await load()
  notifySuccess('角色权限已刷新')
}
</script>

<style scoped>
.role-card {
  min-height: 260px;
  display: grid;
  align-content: space-between;
}

.role-perms {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}
</style>
