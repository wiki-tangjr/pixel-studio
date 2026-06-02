export const usePublicApi = () => {
  const config = useRuntimeConfig()
  const baseURL = (config.public.apiBase as string) || 'http://127.0.0.1:8081'

  return {
    baseURL,
    publicApiURL: (path: string) => `${baseURL}${path}`
  }
}
