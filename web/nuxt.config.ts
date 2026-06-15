// https://nuxt.com/docs/api/configuration/nuxt-config
import tailwindcss from '@tailwindcss/vite'

export default defineNuxtConfig({
  compatibilityDate: '2025-07-15',
  devtools: { enabled: false },
  css: ['~/assets/css/tailwind.css'],
  routeRules: {
    // 裸 /market 服务端直接重定向到默认品类，避免客户端二次跳转 + 双过渡
    '/market': { redirect: '/market/agents' },
  },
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
    // 侧栏已 layout 化常驻、路由切换只替换主体内容；禁用全局 pageTransition——
    // 其 <Transition> 要求页面单根元素，与拆壳后部分多根页面冲突会导致主体不渲染；
    // 且 out-in 串行过渡本就是路由切换卡顿的主因之一。去掉后切换更快、无渲染冲突。
    head: {
      title: 'AI 商业创作平台',
      titleTemplate: '%s · 像素群岛',
      meta: [
        { name: 'viewport', content: 'width=device-width, initial-scale=1' },
        { name: 'description', content: '像素群岛——面向摄影、电商、设计、装修与角色创作的行业化 AI 创作平台，图像、视频、文案、网站一站式生成。' },
        { property: 'og:site_name', content: '像素群岛' },
        { property: 'og:type', content: 'website' },
        { property: 'og:title', content: '像素群岛 · AI 商业创作平台' },
        { property: 'og:description', content: '从商品主图、品牌视觉到短视频封面，用统一的 AI 工作流完成创意生成、精修放大与资产沉淀。' },
        { property: 'og:image', content: '/brand/pixel-islands-logo.png' }
      ],
      link: [
        { rel: 'icon', type: 'image/svg+xml', href: '/brand/pixel-islands-logo.svg' },
        { rel: 'apple-touch-icon', href: '/brand/pixel-islands-logo.png' }
      ],
      script: [
        {
          // 首帧前同步设定主题，消除暗色用户硬刷新闪白（FOUC）；与 useThemeMode 的 localStorage key 保持一致
          innerHTML:
            "try{var t=localStorage.getItem('pixel-studio-theme');var d=t==='dark'||(t!=='light'&&window.matchMedia&&window.matchMedia('(prefers-color-scheme: dark)').matches);if(d){document.documentElement.setAttribute('data-theme','dark');document.documentElement.style.colorScheme='dark'}}catch(e){}",
          tagPosition: 'head'
        }
      ]
    }
  }
})
