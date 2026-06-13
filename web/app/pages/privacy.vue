<template>
  <PolicyPage title="隐私政策" eyebrow="PRIVACY" :sections="sections" />
</template>

<script setup lang="ts">
useHead({ title: '隐私政策' })

const sections = [
  { title: '我们收集的信息', text: '账号信息、登录方式、生成任务、上传素材、订单与支付状态、代理商归属和必要的安全日志。' },
  { title: '信息如何使用', text: '用于提供 AI 生图/改图服务、保存作品、计费扣点、支付订单、代理商结算、风控审核和客服支持。' },
  { title: '作品与素材', text: '用户上传素材和生成结果默认归属用户账号。代理商是否可查看客户作品由平台总后台统一配置。' },
  { title: '安全与合规', text: '平台会按后台配置启用 AI 内容标识、敏感内容审核、操作日志、备案信息展示和投诉举报入口。' }
]
</script>
