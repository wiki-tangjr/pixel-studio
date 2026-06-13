<template>
  <PolicyPage title="服务条款" eyebrow="TERMS" :sections="sections" />
</template>

<script setup lang="ts">
useHead({ title: '服务条款' })

const sections = [
  { title: '服务范围', text: '像素群岛提供 AI 文生图、图生图、修复、放大、拼图、背景替换和视频模型预留入口。' },
  { title: '账号责任', text: '用户应妥善保管账号、密码、微信登录授权和外部 API 密钥，不得用于违法违规内容。' },
  { title: '计费规则', text: '平台可按模型、功能、分辨率、张数和套餐配置扣点。具体以生成前展示和后台配置为准。' },
  { title: '代理商规则', text: '代理商可在授权范围内配置品牌、域名和价格，但客户作品可见性、导出权限等由平台管理员总控。' }
]
</script>
