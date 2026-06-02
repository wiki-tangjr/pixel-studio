export default defineNuxtRouteMiddleware(() => {
  const { hasToken } = useAuthToken()
  if (!hasToken()) {
    return navigateTo('/login')
  }
})
