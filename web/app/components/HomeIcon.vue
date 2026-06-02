<template>
  <component :is="iconComponent" class="home-icon" aria-hidden="true" />
</template>

<script setup lang="ts">
import {
  ArrowUp,
  BadgeCheck,
  Bot,
  Building2,
  Camera,
  ChevronDown,
  Copy,
  FolderClock,
  GalleryHorizontalEnd,
  Heart,
  Hotel,
  Image,
  Images,
  LayoutTemplate,
  LoaderCircle,
  Megaphone,
  Palette,
  Paperclip,
  RectangleHorizontal,
  RectangleVertical,
  RefreshCw,
  Scan,
  Search,
  ShoppingBag,
  SlidersHorizontal,
  Sofa,
  Sparkles,
  Square,
  WandSparkles,
  User,
  X
} from 'lucide-vue-next'

const props = defineProps<{
  name: string
}>()

const icons = {
  'arrow-up': ArrowUp,
  'badge-check': BadgeCheck,
  bot: Bot,
  'building-2': Building2,
  camera: Camera,
  'chevron-down': ChevronDown,
  copy: Copy,
  'folder-clock': FolderClock,
  gallery: GalleryHorizontalEnd,
  heart: Heart,
  hotel: Hotel,
  image: Image,
  images: Images,
  'layout-template': LayoutTemplate,
  'loader-circle': LoaderCircle,
  megaphone: Megaphone,
  palette: Palette,
  paperclip: Paperclip,
  'rectangle-horizontal': RectangleHorizontal,
  'rectangle-vertical': RectangleVertical,
  refresh: RefreshCw,
  scan: Scan,
  search: Search,
  'shopping-bag': ShoppingBag,
  'sliders-horizontal': SlidersHorizontal,
  sofa: Sofa,
  sparkles: Sparkles,
  square: Square,
  'wand-sparkles': WandSparkles,
  user: User,
  x: X
}

const iconComponent = computed(() => icons[props.name as keyof typeof icons] || Sparkles)
</script>

<style scoped>
.home-icon {
  width: 1em;
  height: 1em;
  display: inline-block;
  flex: 0 0 auto;
  stroke-width: 2;
}
</style>
