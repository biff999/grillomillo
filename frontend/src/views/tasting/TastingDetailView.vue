<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { api } from '@/api'
import type { TastingDetail, Vote } from './types'
import ItemsTable from './ItemsTable.vue'

const route = useRoute()
const auth = useAuthStore()
const tastingId = Number(route.params.id)

const tasting = ref<TastingDetail | null>(null)
const loading = ref(true)
const error = ref('')

const newItemName = ref('')
const newItemPrice = ref('')
const addingItem = ref(false)

const myVotes = ref<Record<number, number>>({})
const submittingVotes = ref(false)

const isCreator = computed(() => tasting.value?.created_by === auth.user?.id)
const isParticipant = computed(() =>
  tasting.value?.participants.some((p) => p.user_id === auth.user?.id) ?? false,
)
const isLocked = computed(() => tasting.value?.locked ?? false)

const voterTotals = computed(() => {
  if (!tasting.value?.items) return []
  const totals: Record<number, { user_name: string; total: number; count: number }> = {}
  for (const item of tasting.value.items) {
    if (!item.votes) continue
    for (const vote of item.votes) {
      if (!totals[vote.user_id]) {
        totals[vote.user_id] = { user_name: vote.user_name, total: 0, count: 0 }
      }
      totals[vote.user_id]!.total += vote.score
      totals[vote.user_id]!.count++
    }
  }
  return Object.values(totals).sort((a, b) => b.total - a.total)
})

const daysLeft = computed(() => {
  if (!tasting.value) return 0
  const created = new Date(tasting.value.created_at)
  const deadline = new Date(created.getTime() + 7 * 24 * 60 * 60 * 1000)
  const diff = deadline.getTime() - Date.now()
  return Math.max(0, Math.ceil(diff / (24 * 60 * 60 * 1000)))
})

async function loadTasting() {
  loading.value = true
  try {
    const { data } = await api.get(`/tastings/${tastingId}`, {
      headers: { Authorization: `Bearer ${auth.token}` },
    })
    tasting.value = data
    if (data.items) {
      for (const item of data.items) {
        if (!item.votes) continue
        const myVote = item.votes.find((v: Vote) => v.user_id === auth.user?.id)
        if (myVote) {
          myVotes.value[item.id] = myVote.score
        }
      }
    }
  } catch {
    error.value = 'Tasting konnte nicht geladen werden.'
  } finally {
    loading.value = false
  }
}

async function addItem() {
  if (!newItemName.value.trim()) return
  addingItem.value = true
  try {
    const price = newItemPrice.value ? parseFloat(newItemPrice.value) : undefined
    await api.post(
      `/tastings/${tastingId}/items`,
      { name: newItemName.value.trim(), price: price || null },
      { headers: { Authorization: `Bearer ${auth.token}` } },
    )
    newItemName.value = ''
    newItemPrice.value = ''
    await loadTasting()
  } catch {
    error.value = 'Artikel konnte nicht hinzugefügt werden.'
  } finally {
    addingItem.value = false
  }
}

async function removeItem(itemId: number) {
  try {
    await api.delete(`/tastings/${tastingId}/items/${itemId}`, {
      headers: { Authorization: `Bearer ${auth.token}` },
    })
    await loadTasting()
  } catch {
    error.value = 'Artikel konnte nicht entfernt werden.'
  }
}

async function joinTasting() {
  try {
    await api.post(`/tastings/${tastingId}/join`, {}, {
      headers: { Authorization: `Bearer ${auth.token}` },
    })
    await loadTasting()
  } catch {
    error.value = 'Beitritt fehlgeschlagen.'
  }
}

async function submitVotes() {
  submittingVotes.value = true
  try {
    const votes = Object.entries(myVotes.value).map(([itemId, score]) => ({
      item_id: Number(itemId),
      score,
    }))
    await api.put(`/tastings/${tastingId}/votes`, { votes }, {
      headers: { Authorization: `Bearer ${auth.token}` },
    })
    await loadTasting()
  } catch {
    error.value = 'Bewertungen konnten nicht gespeichert werden.'
  } finally {
    submittingVotes.value = false
  }
}

function updateVote(itemId: number, score: number) {
  myVotes.value[itemId] = score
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
    <v-alert v-else-if="error && !tasting" type="error">{{ error }}</v-alert>

    <template v-else-if="tasting">
      <div class="d-flex justify-space-between align-start mb-4 flex-wrap ga-2">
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

      <v-alert v-if="error" type="error" density="compact" closable class="mb-4" @click:close="error = ''">
        {{ error }}
      </v-alert>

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
            style="max-width: 140px"
          />
          <v-btn type="submit" icon="mdi-plus" color="primary" size="small" :loading="addingItem" :disabled="!newItemName.trim()" />
        </v-form>
      </v-card>

      <!-- Items table -->
      <ItemsTable
        v-if="tasting.items && tasting.items.length > 0"
        :items="tasting.items"
        :participants="tasting.participants"
        :is-creator="isCreator"
        :is-participant="isParticipant"
        :is-locked="isLocked"
        :my-votes="myVotes"
        :submitting-votes="submittingVotes"
        @update:vote="updateVote"
        @remove-item="removeItem"
        @submit-votes="submitVotes"
      />

      <div v-else class="text-center text-medium-emphasis pa-4">
        Noch keine Artikel vorhanden.
      </div>

      <!-- Statistics -->
      <v-card v-if="voterTotals.length > 0" class="mb-4 pa-4">
        <div class="text-subtitle-1 font-weight-medium mb-3">Statistik</div>

        <v-row class="mb-4">
          <v-col cols="6" sm="3">
            <div class="text-center">
              <div class="text-h4 font-weight-bold">{{ tasting.participants.length }}</div>
              <div class="text-caption text-medium-emphasis text-uppercase">Teilnehmer</div>
            </div>
          </v-col>
          <v-col cols="6" sm="3">
            <div class="text-center">
              <div class="text-h4 font-weight-bold">{{ tasting.items.length }}</div>
              <div class="text-caption text-medium-emphasis text-uppercase">Artikel</div>
            </div>
          </v-col>
        </v-row>

        <div class="text-subtitle-2 font-weight-medium mb-2">Gesamtpunkte pro Teilnehmer</div>
        <v-list density="compact" class="bg-transparent">
          <v-list-item v-for="vt in voterTotals" :key="vt.user_name">
            <v-list-item-title>{{ vt.user_name }}</v-list-item-title>
            <template #append>
              <span class="text-body-2 text-medium-emphasis">
                {{ vt.total.toFixed(1) }} Punkte ({{ vt.count }} bewertet)
              </span>
            </template>
          </v-list-item>
        </v-list>
      </v-card>

      <!-- Participants -->
      <v-card class="pa-4">
        <div class="text-subtitle-1 font-weight-medium mb-3">
          Teilnehmer ({{ tasting.participants.length }})
        </div>
        <div class="d-flex flex-wrap ga-2">
          <v-chip v-for="p in tasting.participants" :key="p.user_id" size="small">
            {{ p.user_name }}
          </v-chip>
        </div>
      </v-card>
    </template>
  </div>
</template>
