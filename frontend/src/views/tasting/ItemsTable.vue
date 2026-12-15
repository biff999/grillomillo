<script setup lang="ts">
import { computed } from 'vue'
import { useAuthStore } from '@/stores/auth'
import type { Item, Participant } from './types'

const props = defineProps<{
  items: Item[]
  participants: Participant[]
  isCreator: boolean
  isParticipant: boolean
  isLocked: boolean
  myVotes: Record<number, number>
  submittingVotes: boolean
}>()

const emit = defineEmits<{
  'update:vote': [itemId: number, score: number]
  removeItem: [itemId: number]
  submitVotes: []
}>()

const auth = useAuthStore()

const sortedItems = computed(() => [...props.items].sort((a, b) => a.rank - b.rank))

const scoreOptions = Array.from({ length: 21 }, (_, i) => {
  const val = i * 0.5
  return { title: val % 1 === 0 ? val.toString() : val.toFixed(1), value: val }
})

function getVoteForUser(item: Item, userId: number): string {
  const vote = item.votes?.find((v) => v.user_id === userId)
  return vote ? vote.score.toFixed(1) : '–'
}
</script>

<template>
  <v-card class="mb-4">
    <div class="text-subtitle-1 font-weight-medium pa-4 pb-0">Artikel &amp; Bewertungen</div>
    <div style="overflow-x: auto">
      <v-table density="compact">
        <thead>
          <tr>
            <th>#</th>
            <th>Artikel</th>
            <th class="d-none d-sm-table-cell">Preis</th>
            <th class="text-center">⌀</th>
            <th
              v-for="p in participants"
              :key="p.user_id"
              class="text-center"
            >
              {{ p.user_name.split(' ')[0] }}
            </th>
            <th v-if="isCreator && !isLocked"></th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="item in sortedItems" :key="item.id">
            <td class="text-medium-emphasis font-weight-bold">{{ item.rank }}</td>
            <td>{{ item.name }}</td>
            <td class="d-none d-sm-table-cell text-medium-emphasis">
              {{ item.price ? `${item.price.toFixed(2)} €` : '–' }}
            </td>
            <td class="text-center font-weight-bold" style="color: rgb(var(--v-theme-primary))">
              {{ item.avg_score.toFixed(1) }}
            </td>
            <td v-for="p in participants" :key="p.user_id" class="text-center">
              <v-select
                v-if="p.user_id === auth.user?.id && isParticipant && !isLocked"
                :model-value="myVotes[item.id]"
                :items="scoreOptions"
                density="compact"
                variant="plain"
                hide-details
                style="max-width: 70px; display: inline-flex"
                @update:model-value="emit('update:vote', item.id, $event)"
              />
              <span v-else>{{ getVoteForUser(item, p.user_id) }}</span>
            </td>
            <td v-if="isCreator && !isLocked">
              <v-btn icon="mdi-close" size="x-small" variant="text" color="error" @click="emit('removeItem', item.id)" />
            </td>
          </tr>
        </tbody>
      </v-table>
    </div>

    <v-card-actions v-if="isParticipant && !isLocked">
      <v-btn color="primary" :loading="submittingVotes" @click="emit('submitVotes')">
        Bewertungen speichern
      </v-btn>
    </v-card-actions>
  </v-card>
</template>
