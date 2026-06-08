// 安装向导跳转：全新部署（系统未初始化）时把用户引导到 /setup；已初始化则放行（且离开 /setup）。
// 仅客户端检查、会话级缓存一次、接口异常不阻断导航（避免白屏/循环）。
export default defineNuxtRouteMiddleware(async (to) => {
  if (process.server) return

  const needsSetup = useState<boolean | null>('setup:needs', () => null)

  if (needsSetup.value === null) {
    try {
      const { apiFetch } = useApiClient()
      const res: any = await apiFetch('/api/setup/status', { toast: false })
      needsSetup.value = Boolean(res?.data?.needs_setup)
    } catch {
      needsSetup.value = false // 状态接口异常时不阻断，按已初始化处理
    }
  }

  if (needsSetup.value && to.path !== '/setup') {
    return navigateTo('/setup')
  }
  if (!needsSetup.value && to.path === '/setup') {
    return navigateTo('/')
  }
})
