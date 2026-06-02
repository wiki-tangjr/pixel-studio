import type { PublicConfigResponse } from '~/types/public-config'

export const usePublicSiteConfig = async () => {
  return await useFetch<PublicConfigResponse>('http://127.0.0.1:8081/api/public/config', {
    key: 'public-site-config',
    transform: (response) => response.data
  })
}
