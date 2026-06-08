// https://nuxt.com/docs/api/configuration/nuxt-config
import tailwindcss from '@tailwindcss/vite'

export default defineNuxtConfig({
  compatibilityDate: '2025-07-15',
  devtools: { enabled: false },
  css: ['~/assets/css/tailwind.css'],
  vite: {
    plugins: [tailwindcss()],
    optimizeDeps: {
      include: ['lucide-vue-next']
    }
  },
  runtimeConfig: {
    public: {
      apiBase: process.env.NUXT_PUBLIC_API_BASE || 'http://127.0.0.1:8081'
    }
  },
  app: {
    // 全站路由切换过渡（纯透明度淡入淡出，out-in 旧页先退场，避免布局位移）
    pageTransition: { name: 'page', mode: 'out-in' },
    head: {
      title: 'AI生图平台',
      meta: [
        { name: 'viewport', content: 'width=device-width, initial-scale=1' },
        { name: 'description', content: '面向摄影、电商、设计、装修与角色创作的行业化 AI 生图平台' }
      ],
      link: [
        { rel: 'icon', type: 'image/svg+xml', href: '/brand/pixel-workshop-logo.svg' },
        { rel: 'apple-touch-icon', href: '/brand/pixel-workshop-logo.png' }
      ]
    }
  }
})
