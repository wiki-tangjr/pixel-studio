<template>
  <!-- 兜底空 layout（无壳层）：未指定 layout 的页面（落地页/登录/注册/还没改造的页）套这个，
       等同于无 layout，既不双重壳层也不误加侧栏。改造好的页面改用具名 user/admin/agent layout。 -->
  <slot />
</template>
