export type ThemeMode = 'light' | 'dark'

const THEME_STORAGE_KEY = 'pixel-studio-theme'

export function useThemeMode() {
  const theme = useState<ThemeMode>('theme-mode', () => 'light')

  function applyTheme(nextTheme: ThemeMode) {
    theme.value = nextTheme

    if (!process.client) return
    document.documentElement.dataset.theme = nextTheme
    document.documentElement.style.colorScheme = nextTheme
    window.localStorage.setItem(THEME_STORAGE_KEY, nextTheme)
  }

  function initTheme() {
    if (!process.client) return

    const savedTheme = window.localStorage.getItem(THEME_STORAGE_KEY)
    applyTheme(savedTheme === 'dark' ? 'dark' : 'light')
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
