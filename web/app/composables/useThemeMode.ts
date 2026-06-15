export type ThemeMode = 'light' | 'dark'

const THEME_STORAGE_KEY = 'pixel-studio-theme'

export function useThemeMode() {
  const theme = useState<ThemeMode>('theme-mode', () => 'light')

  // 系统当前深浅色（prefers-color-scheme）
  function systemTheme(): ThemeMode {
    if (!process.client || !window.matchMedia) return 'light'
    return window.matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light'
  }

  // 应用到 DOM + 状态，但不写 localStorage —— 用于「跟随系统」，保持「未手动设置」状态。
  function reflect(next: ThemeMode) {
    theme.value = next
    if (!process.client) return
    document.documentElement.dataset.theme = next
    document.documentElement.style.colorScheme = next
  }

  // 用户手动设置：应用并持久化（标记「已手动选择」，之后不再自动跟随系统）。
  function applyTheme(next: ThemeMode) {
    reflect(next)
    if (process.client) window.localStorage.setItem(THEME_STORAGE_KEY, next)
  }

  function initTheme() {
    if (!process.client) return
    const saved = window.localStorage.getItem(THEME_STORAGE_KEY)
    if (saved === 'dark' || saved === 'light') {
      reflect(saved) // 用户手动设置过 → 用用户的选择
      return
    }
    // 未手动设置 → 跟随系统当前深浅，并监听系统变化（用户一旦手动切换即停止跟随）。
    reflect(systemTheme())
    if (window.matchMedia) {
      const mq = window.matchMedia('(prefers-color-scheme: dark)')
      const onChange = (e: MediaQueryListEvent) => {
        if (window.localStorage.getItem(THEME_STORAGE_KEY)) {
          mq.removeEventListener('change', onChange)
          return
        }
        reflect(e.matches ? 'dark' : 'light')
      }
      mq.addEventListener('change', onChange)
    }
  }

  function toggleTheme() {
    applyTheme(theme.value === 'dark' ? 'light' : 'dark')
  }

  return {
    theme,
    initTheme,
    setTheme: applyTheme,
    toggleTheme
  }
}
