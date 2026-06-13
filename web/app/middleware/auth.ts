export default defineNuxtRouteMiddleware(() => {
  // token 存于 localStorage、仅客户端可读；SSR 阶段跳过判断，
  // 否则已登录用户硬刷新受保护页时会被误判未登录、踢回登录页（2026-06 验收修复）。
  if (import.meta.server) return
  const { hasToken } = useAuthToken()
  if (!hasToken()) {
    return navigateTo('/login')
  }
})
