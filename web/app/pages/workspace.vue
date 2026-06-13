<template>
  <UserCreativeWorkspace default-tool="image-generate" />
</template>

<script setup lang="ts">
useHead({ title: '创作工作台' })

definePageMeta({ middleware: ['auth'] })
</script>
