export const useAuthToken = () => {
  const hasServerCookieToken = useState('auth:has-server-cookie-token', () => false)

  const readToken = () => {
    if (!process.client) {
      const cookieToken = useCookie<string | null>('image_site_token').value || ''
      hasServerCookieToken.value = Boolean(cookieToken)
      return cookieToken
    }
    return localStorage.getItem('image_site_token') || ''
  }

  const hasToken = () => {
    if (!process.client) return Boolean(readToken())
    return Boolean(localStorage.getItem('image_site_token') || hasServerCookieToken.value)
  }

  const writeToken = (value: string) => {
    if (!process.client) return
    localStorage.setItem('image_site_token', value)
    hasServerCookieToken.value = true
  }

  const clearToken = () => {
    if (!process.client) return
    localStorage.removeItem('image_site_token')
    hasServerCookieToken.value = false
  }

  return {
    hasToken,
    readToken,
    writeToken,
    clearToken
  }
}
