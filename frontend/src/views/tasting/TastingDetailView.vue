<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { api } from '@/api'
import { useSnackbar } from '@/composables/useSnackbar'
import { usePolling } from '@/composables/usePolling'
import type { TastingDetail, Vote, Item } from './types'
import MyRatings from './MyRatings.vue'
import ItemsTable from './ItemsTable.vue'
import UserAvatar from '@/components/UserAvatar.vue'

const route = useRoute()
const auth = useAuthStore()
const snackbar = useSnackbar()
const tastingId = Number(route.params.id)

const tasting = ref<TastingDetail | null>(null)
const loading = ref(true)
const loadError = ref('')

const newItemName = ref('')
const newItemPrice = ref('')
const addingItem = ref(false)

const myVotes = ref<Record<number, number>>({})

const showParticipantStats = ref(false)
const showItemStats = ref(false)
const expandedParticipants = ref<number[]>([])

const isCreator = computed(() => tasting.value?.created_by === auth.user?.id)
const isParticipant = computed(() =>
  tasting.value?.participants.some((p) => p.user_id === auth.user?.id) ?? false,
)
const isLocked = computed(() => tasting.value?.locked ?? false)

interface ParticipantStat {
  user_id: number
  user_name: string
  user_avatar: string | null
  total: number
  count: number
  votes: { item_name: string; score: number }[]
}

const participantStats = computed<ParticipantStat[]>(() => {
  if (!tasting.value?.items) return []
  const stats: Record<number, ParticipantStat> = {}
  for (const item of tasting.value.items) {
    if (!item.votes) continue
    for (const vote of item.votes) {
      if (!stats[vote.user_id]) {
        stats[vote.user_id] = { user_id: vote.user_id, user_name: vote.user_name, user_avatar: vote.user_avatar, total: 0, count: 0, votes: [] }
      }
      stats[vote.user_id]!.total += vote.score
      stats[vote.user_id]!.count++
      stats[vote.user_id]!.votes.push({ item_name: item.name, score: vote.score })
    }
  }
  return Object.values(stats).sort((a, b) => b.total - a.total)
})

interface ItemStat {
  id: number
  name: string
  avg: number
  min: number
  max: number
  rank: number
}

const itemStats = computed<ItemStat[]>(() => {
  if (!tasting.value?.items) return []
  return [...tasting.value.items]
    .map((item) => {
      const scores = (item.votes || []).map((v) => v.score)
      return {
        id: item.id,
        name: item.name,
        avg: item.avg_score,
        min: scores.length ? Math.min(...scores) : 0,
        max: scores.length ? Math.max(...scores) : 0,
        rank: item.rank,
      }
    })
    .sort((a, b) => a.rank - b.rank)
})

const daysLeft = computed(() => {
  if (!tasting.value) return 0
  const created = new Date(tasting.value.created_at)
  const deadline = new Date(created.getTime() + 7 * 24 * 60 * 60 * 1000)
  const diff = deadline.getTime() - Date.now()
  return Math.max(0, Math.ceil(diff / (24 * 60 * 60 * 1000)))
})

function toggleParticipant(userId: number) {
  const idx = expandedParticipants.value.indexOf(userId)
  if (idx === -1) {
    expandedParticipants.value.push(userId)
  } else {
    expandedParticipants.value.splice(idx, 1)
  }
}

async function fetchTasting(): Promise<TastingDetail> {
  const { data } = await api.get(`/tastings/${tastingId}`, {
    headers: { Authorization: `Bearer ${auth.token}` },
  })
  return data
}

function applyTasting(data: TastingDetail) {
  tasting.value = data
  for (const item of data.items ?? []) {
    const myVote = item.votes?.find((v: Vote) => v.user_id === auth.user?.id)
    if (myVote) myVotes.value[item.id] = myVote.score
  }
}

// Write requests in flight. Polling pauses while any are running, and a poll
// that started before a write is discarded so it can't undo optimistic state.
let pendingWrites = 0
let writeSeq = 0

const polling = usePolling(
  async () => {
    const seq = writeSeq
    const data = await fetchTasting()
    if (pendingWrites === 0 && seq === writeSeq) applyTasting(data)
  },
  {
    errorMessage: 'Tasting konnte nicht aktualisiert werden.',
    skip: () => pendingWrites > 0,
  },
)

async function loadTasting() {
  try {
    applyTasting(await fetchTasting())
    polling.start()
  } catch {
    loadError.value = 'Tasting konnte nicht geladen werden.'
  } finally {
    loading.value = false
  }
}

/**
 * Runs a write request, then reloads the tasting. With several writes in
 * flight, only the last one to finish reloads, so earlier reloads can't
 * overwrite the optimistic state of later writes.
 */
async function write(request: () => Promise<unknown>, errorMessage: string): Promise<boolean> {
  pendingWrites++
  writeSeq++
  let ok = true
  try {
    await request()
  } catch {
    ok = false
    snackbar.error(errorMessage)
  }
  try {
    if (pendingWrites === 1) applyTasting(await fetchTasting())
  } catch {
    snackbar.error('Tasting konnte nicht geladen werden.')
  } finally {
    pendingWrites--
  }
  return ok
}

async function addItem() {
  if (!newItemName.value.trim()) return
  addingItem.value = true
  const price = newItemPrice.value ? parseFloat(newItemPrice.value) : undefined
  const ok = await write(
    () => api.post(
      `/tastings/${tastingId}/items`,
      { name: newItemName.value.trim(), price: price || null },
      { headers: { Authorization: `Bearer ${auth.token}` } },
    ),
    'Artikel konnte nicht hinzugefügt werden.',
  )
  if (ok) {
    newItemName.value = ''
    newItemPrice.value = ''
  }
  addingItem.value = false
}

function removeItem(itemId: number) {
  return write(
    () => api.delete(`/tastings/${tastingId}/items/${itemId}`, {
      headers: { Authorization: `Bearer ${auth.token}` },
    }),
    'Artikel konnte nicht entfernt werden.',
  )
}

function joinTasting() {
  return write(
    () => api.post(`/tastings/${tastingId}/join`, {}, {
      headers: { Authorization: `Bearer ${auth.token}` },
    }),
    'Beitritt fehlgeschlagen.',
  )
}

function rateItem(itemId: number, score: number) {
  myVotes.value[itemId] = score
  return write(
    () => api.put(`/tastings/${tastingId}/votes`, {
      votes: [{ item_id: itemId, score }],
    }, {
      headers: { Authorization: `Bearer ${auth.token}` },
    }),
    'Bewertung konnte nicht gespeichert werden.',
  )
}

function formatDate(dateStr: string) {
  return new Date(dateStr).toLocaleDateString('de-DE', {
    day: '2-digit',
    month: '2-digit',
    year: 'numeric',
  })
}

onMounted(loadTasting)
</script>

<template>
  <div>
    <div v-if="loading" class="text-center text-medium-emphasis pa-8">Laden...</div>
    <v-alert v-else-if="loadError" type="error">{{ loadError }}</v-alert>

    <template v-else-if="tasting">
      <!-- Header -->
      <div class="d-flex justify-space-between align-start mb-2 flex-wrap ga-2">
        <div>
          <h2 class="text-h5 font-weight-bold mb-1">{{ tasting.name }}</h2>
          <div class="d-flex align-center ga-2 flex-wrap">
            <span class="text-body-2 text-medium-emphasis">
              {{ formatDate(tasting.created_at) }} · von {{ tasting.creator_name }}
            </span>
            <v-chip v-if="isLocked" size="small" variant="tonal">Abgeschlossen</v-chip>
            <v-chip v-else size="small" color="success" variant="tonal">
              Noch {{ daysLeft }} {{ daysLeft === 1 ? 'Tag' : 'Tage' }} offen
            </v-chip>
          </div>
        </div>
        <v-btn variant="text" prepend-icon="mdi-arrow-left" to="/voting" size="small">
          Zurück
        </v-btn>
      </div>

      <!-- Participants as chips -->
      <div class="d-flex flex-wrap ga-1 mb-4">
        <v-chip v-for="p in tasting.participants" :key="p.user_id" size="small">
          <UserAvatar :name="p.user_name" :avatar="p.user_avatar" :size="20" class="ml-n1 mr-2" />
          {{ p.user_name }}
        </v-chip>
      </div>

      <!-- Join -->
      <v-card v-if="!isParticipant && !isLocked" class="mb-4 pa-4 text-center">
        <p class="text-medium-emphasis mb-3">Du nimmst noch nicht an diesem Tasting teil.</p>
        <v-btn color="primary" prepend-icon="mdi-account-plus" @click="joinTasting">Teilnehmen</v-btn>
      </v-card>

      <!-- Add item (creator) -->
      <v-card v-if="isCreator && !isLocked" class="mb-4 pa-4">
        <div class="text-subtitle-2 font-weight-medium mb-2">Artikel hinzufügen</div>
        <v-form @submit.prevent="addItem" class="d-flex flex-column flex-sm-row ga-2">
          <v-text-field
            v-model="newItemName"
            label="Name (z.B. Riesling 2024)"
            hide-details
            density="compact"
            required
          />
          <v-text-field
            v-model="newItemPrice"
            label="Preis (optional)"
            type="number"
            step="0.01"
            min="0"
            hide-details
            density="compact"
            class="max-w-35"
          />
          <v-btn type="submit" icon="mdi-plus" color="primary" size="small" :loading="addingItem" :disabled="!newItemName.trim()" />
        </v-form>
      </v-card>

      <!-- My ratings -->
      <MyRatings
        v-if="isParticipant && tasting.items && tasting.items.length > 0"
        :items="tasting.items"
        :my-votes="myVotes"
        :is-locked="isLocked"
        @rate="rateItem"
      />

      <!-- Leaderboard -->
      <ItemsTable
        v-if="tasting.items && tasting.items.length > 0"
        :items="tasting.items"
        :is-creator="isCreator"
        :is-locked="isLocked"
        @remove-item="removeItem"
      />

      <div v-else class="text-center text-medium-emphasis pa-4">
        Noch keine Artikel vorhanden.
      </div>

      <!-- Teilnehmerstatistik (collapsed) -->
      <v-card v-if="participantStats.length > 0" class="mb-4">
        <v-card-item class="cursor-pointer" @click="showParticipantStats = !showParticipantStats">
          <v-card-title class="text-subtitle-1">Teilnehmerstatistik</v-card-title>
          <template #append>
            <v-icon>{{ showParticipantStats ? 'mdi-chevron-up' : 'mdi-chevron-down' }}</v-icon>
          </template>
        </v-card-item>
        <v-expand-transition>
          <div v-show="showParticipantStats">
            <v-divider />
            <v-card-text class="pa-0">
              <v-list density="compact">
                <template v-for="ps in participantStats" :key="ps.user_id">
                  <v-list-item class="cursor-pointer" @click="toggleParticipant(ps.user_id)">
                    <template #prepend>
                      <UserAvatar :name="ps.user_name" :avatar="ps.user_avatar" :size="32" class="mr-3" />
                    </template>
                    <v-list-item-title>{{ ps.user_name }}</v-list-item-title>
                    <v-list-item-subtitle>
                      {{ ps.total.toFixed(1) }} Punkte · {{ ps.count }} bewertet
                    </v-list-item-subtitle>
                    <template #append>
                      <v-icon size="small">
                        {{ expandedParticipants.includes(ps.user_id) ? 'mdi-chevron-up' : 'mdi-chevron-down' }}
                      </v-icon>
                    </template>
                  </v-list-item>
                  <v-expand-transition>
                    <div v-show="expandedParticipants.includes(ps.user_id)">
                      <v-list density="compact" class="pl-4">
                        <v-list-item v-for="v in ps.votes" :key="v.item_name">
                          <v-list-item-title class="text-body-2">{{ v.item_name }}</v-list-item-title>
                          <template #append>
                            <span class="text-body-2">{{ v.score.toFixed(1) }}</span>
                          </template>
                        </v-list-item>
                      </v-list>
                    </div>
                  </v-expand-transition>
                  <v-divider />
                </template>
              </v-list>
            </v-card-text>
          </div>
        </v-expand-transition>
      </v-card>

      <!-- Artikelstatistik (collapsed) -->
      <v-card v-if="itemStats.length > 0" class="mb-4">
        <v-card-item class="cursor-pointer" @click="showItemStats = !showItemStats">
          <v-card-title class="text-subtitle-1">Artikelstatistik</v-card-title>
          <template #append>
            <v-icon>{{ showItemStats ? 'mdi-chevron-up' : 'mdi-chevron-down' }}</v-icon>
          </template>
        </v-card-item>
        <v-expand-transition>
          <div v-show="showItemStats">
            <v-divider />
            <v-sheet class="overflow-x-auto">
              <v-table density="compact">
                <thead>
                  <tr>
                    <th>#</th>
                    <th>Artikel</th>
                    <th class="text-center">⌀</th>
                    <th class="text-center">Min</th>
                    <th class="text-center">Max</th>
                  </tr>
                </thead>
                <tbody>
                  <tr v-for="item in itemStats" :key="item.id">
                    <td class="text-medium-emphasis">{{ item.rank }}</td>
                    <td>{{ item.name }}</td>
                    <td class="text-center font-weight-bold">{{ item.avg.toFixed(1) }}</td>
                    <td class="text-center text-medium-emphasis">{{ item.min.toFixed(1) }}</td>
                    <td class="text-center text-medium-emphasis">{{ item.max.toFixed(1) }}</td>
                  </tr>
                </tbody>
              </v-table>
            </v-sheet>
          </div>
        </v-expand-transition>
      </v-card>
    </template>
  </div>
</template>
