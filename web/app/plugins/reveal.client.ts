// 全局滚动揭示指令 v-reveal：元素进入视口时淡入上浮（落地页同款手感，复用于长页面）。
// SSR 安全：仅客户端注册，并在 <html> 加 .reveal-ready 后才让 [data-reveal] 进入隐藏初始态，
// 因此无 JS / 首屏未水合时内容始终可见，绝不白屏。reduced-motion 下直接以终态显示、不观察。
export default defineNuxtPlugin((nuxtApp) => {
  if (import.meta.server) return

  const reduce = window.matchMedia?.('(prefers-reduced-motion: reduce)')?.matches ?? false
  const supported = typeof IntersectionObserver !== 'undefined'

  // 标记 JS 就绪——之后 CSS 才会隐藏带 data-reveal 的元素
  document.documentElement.classList.add('reveal-ready')

  let io: IntersectionObserver | null = null
  function observer(): IntersectionObserver | null {
    if (io || !supported) return io
    io = new IntersectionObserver(
      (entries) => {
        for (const entry of entries) {
          if (entry.isIntersecting) {
            entry.target.classList.add('is-revealed')
            io?.unobserve(entry.target)
          }
        }
      },
      { rootMargin: '0px 0px -8% 0px', threshold: 0.06 }
    )
    return io
  }

  nuxtApp.vueApp.directive('reveal', {
    mounted(el: HTMLElement) {
      el.setAttribute('data-reveal-js', '')
      if (reduce || !supported) {
        el.classList.add('is-revealed') // 无障碍降级 / 不支持时立即显示
        return
      }
      observer()?.observe(el)
    },
    unmounted(el: HTMLElement) {
      io?.unobserve(el)
    }
  })
})
