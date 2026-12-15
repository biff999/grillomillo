<script setup lang="ts">
import type { Item } from './types'

defineProps<{
  items: Item[]
  myVotes: Record<number, number>
  isLocked: boolean
}>()

const emit = defineEmits<{
  rate: [itemId: number, score: number]
}>()

const scoreOptions = Array.from({ length: 21 }, (_, i) => {
  const val = i * 0.5
  return { title: val % 1 === 0 ? val.toString() : val.toFixed(1), value: val }
}).sort((a,b,) => {
  if (a.value === b.value) {
    return 0;
  } else {
    return a.value < b.value ? 1 : -1
  }
})
</script>

<template>
  <v-card class="mb-4">
    <v-card-item>
      <v-card-title class="text-subtitle-1">Meine Bewertungen</v-card-title>
    </v-card-item>
    <v-list density="compact">
      <v-list-item v-for="item in items" :key="item.id">
        <v-list-item-title>{{ item.name }}</v-list-item-title>
        <v-list-item-subtitle v-if="item.price">{{ item.price.toFixed(2) }} €</v-list-item-subtitle>
        <template #append>
          <v-select
            v-if="!isLocked"
            :model-value="myVotes[item.id]"
            :items="scoreOptions"
            density="compact"
            variant="outlined"
            hide-details
            placeholder="–"
            class="max-w-24"
            @update:model-value="emit('rate', item.id, $event)"
          />
          <span v-else class="text-body-2 font-weight-medium">
            {{ myVotes[item.id] != null ? myVotes[item.id]!.toFixed(1) : '–' }}
          </span>
        </template>
      </v-list-item>
    </v-list>
  </v-card>
</template>
