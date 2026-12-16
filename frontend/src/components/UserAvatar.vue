<script setup lang="ts">
import { computed } from 'vue'
import { avatarUrl } from '@/api'

const props = withDefaults(
  defineProps<{
    name: string
    avatar?: string | null
    size?: number | string
  }>(),
  { avatar: null, size: 40 },
)

const src = computed(() => avatarUrl(props.avatar))

// v-avatar only scales text for named sizes, so pick a type scale for numeric ones.
const textClass = computed(() => {
  const px = Number(props.size)
  if (px <= 28) return 'text-caption'
  if (px <= 48) return 'text-body-2'
  return 'text-h5'
})

const initials = computed(() =>
  props.name
    .trim()
    .split(/\s+/)
    .slice(0, 2)
    .map((part) => part[0]?.toUpperCase() ?? '')
    .join(''),
)
</script>

<template>
  <v-avatar :size="size" :color="src ? undefined : 'primary'" :variant="src ? undefined : 'tonal'">
    <v-img v-if="src" :src="src" :alt="name" cover />
    <span v-else :class="[textClass, 'font-weight-medium']">{{ initials }}</span>
  </v-avatar>
</template>
