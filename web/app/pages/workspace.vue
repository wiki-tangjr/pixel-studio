<template>
  <UserCreativeWorkspace default-tool="image-generate" />
</template>

<script setup lang="ts">
useHead({ title: '创作工作台' })

definePageMeta({ layout: 'user', middleware: ['auth'], subtitle: 'AI Studio' })
</script>
