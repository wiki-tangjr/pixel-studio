export default defineNuxtRouteMiddleware(async () => {
  // token 仅客户端可读，SSR 阶段跳过，避免已登录管理员硬刷新被踢回登录（2026-06 验收修复）
  if (import.meta.server) return
  const { hasToken, readToken, clearToken } = useAuthToken()
  if (!hasToken()) {
    return navigateTo('/login')
  }

  // 会话级缓存管理员校验结果，避免后台页之间每跳都阻塞一次 /api/auth/me 网络往返
  const isAdmin = useState<boolean | null>('auth:isAdmin', () => null)
  if (isAdmin.value === true) return
  if (isAdmin.value === false) return navigateTo('/workspace')

  const token = readToken()
  const config = useRuntimeConfig()
  const baseURL = (config.public.apiBase as string) || 'http://127.0.0.1:8081'
  try {
    const response: any = await $fetch(`${baseURL}/api/auth/me`, {
      headers: token ? { Authorization: `Bearer ${token}` } : {},
      credentials: 'include'
    })
    const roles = response?.data?.roles || []
    isAdmin.value = Array.isArray(roles) && roles.includes('admin')
    if (!isAdmin.value) {
      return navigateTo('/workspace')
    }
  } catch {
    if (process.client) clearToken()
    return navigateTo('/login')
  }
})
