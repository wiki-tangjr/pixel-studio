import { useAuthToken } from './useAuthToken'

export const useApiClient = () => {
  const { readToken, clearToken } = useAuthToken()
  const config = useRuntimeConfig()
  const baseURL = (config.public.apiBase as string) || 'http://127.0.0.1:8081'
  const { notifyError } = useAppFeedback()

  const buildHeaders = (extra?: HeadersInit) => {
    const token = readToken()
    return {
      ...(token ? { Authorization: `Bearer ${token}` } : {}),
      ...(extra || {})
    }
  }

  const apiFetch = async <T>(path: string, options: Record<string, any> = {}) => {
    const { toast, headers, ...fetchOptions } = options
    try {
      return await $fetch<T>(`${baseURL}${path}`, {
        credentials: 'include',
        ...fetchOptions,
        headers: buildHeaders(headers)
      })
    } catch (error: any) {
      const status = error?.statusCode || error?.response?.status
      if (status === 401 && process.client) {
        clearToken()
      }
      if (process.client && toast !== false) {
        notifyError(
          status === 401 ? '登录已失效' : '请求失败',
          error?.data?.message || error?.message || '请稍后重试。'
        )
      }
      throw error
    }
  }

  return {
    apiFetch,
    baseURL
  }
}
