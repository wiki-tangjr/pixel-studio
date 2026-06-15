<template>
  <UserCreativeWorkspace default-tool="upscale" />
</template>

<script setup lang="ts">
definePageMeta({ layout: 'user', middleware: ['auth'], subtitle: 'AI Studio' })
</script>
