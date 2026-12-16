<script setup lang="ts">
import { computed } from 'vue'
import type { Item } from './types'

const props = defineProps<{
  items: Item[]
  isCreator: boolean
  isLocked: boolean
}>()

const emit = defineEmits<{
  removeItem: [itemId: number]
}>()

const sortedItems = computed(() => [...props.items].sort((a, b) => a.rank - b.rank))
</script>

<template>
  <v-card class="mb-4">
    <v-card-item>
      <v-card-title class="text-subtitle-1">Ranking</v-card-title>
    </v-card-item>
    <v-list density="compact">
      <v-list-item v-for="item in sortedItems" :key="item.id">
        <template #prepend>
          <span class="text-medium-emphasis font-weight-bold mr-3">{{ item.rank }}.</span>
        </template>
        <v-list-item-title>{{ item.name }}</v-list-item-title>
        <v-list-item-subtitle v-if="item.price">{{ item.price.toFixed(2) }} €</v-list-item-subtitle>
        <template #append>
          <span class="text-body-1 font-weight-bold mr-2">
            {{ item.avg_score.toFixed(1) }}
          </span>
          <v-menu v-if="isCreator && !isLocked">
            <template #activator="{ props: menuProps }">
              <v-btn
                v-bind="menuProps"
                icon="mdi-dots-vertical"
                size="x-small"
                variant="text"
                color="on-surface-variant"
              />
            </template>
            <v-list density="compact">
              <v-list-item
                prepend-icon="mdi-delete"
                title="Entfernen"
                @click="emit('removeItem', item.id)"
              />
            </v-list>
          </v-menu>
        </template>
      </v-list-item>
    </v-list>
  </v-card>
</template>
