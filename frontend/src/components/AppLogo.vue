<script setup lang="ts">
import logoUrl from '@/assets/logo.svg'

const props = withDefaults(defineProps<{
  height?: number
}>(), {
  height: 64,
})

const ASPECT_RATIO = 1092 / 608
const width = Math.round(props.height * ASPECT_RATIO)
const borderRadius = Math.round((16 / 304) * props.height)
</script>

<template>
  <div
    class="inline-flex items-center justify-center shrink-0 bg-white"
    :style="{ width: `${width}px`, height: `${height}px`, borderRadius: `${borderRadius}px` }"
  >
    <img
      :src="logoUrl"
      alt="Grillomillo"
      class="w-full h-full object-contain"
    />
  </div>
</template>
