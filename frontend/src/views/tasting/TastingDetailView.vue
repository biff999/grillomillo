<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { useTastingDetailController } from '@/controllers/tastingDetail'
import { useSnackbar } from '@/composables/useSnackbar'
import { usePolling } from '@/composables/usePolling'
import MyRatings from './MyRatings.vue'
import ItemsTable from './ItemsTable.vue'
import UserAvatar from '@/components/UserAvatar.vue'

const route = useRoute()
const tastingId = Number(route.params.id)
const detail = useTastingDetailController()
const snackbar = useSnackbar()

const loading = ref(true)
const loadError = ref('')
const newItemName = ref('')
const newItemPrice = ref('')
const addingItem = ref(false)
const showParticipantStats = ref(false)
const showItemStats = ref(false)
const expandedParticipants = ref<number[]>([])

function toggleParticipant(userId: number) {
  const index = expandedParticipants.value.indexOf(userId)
  if (index === -1) {
    expandedParticipants.value.push(userId)
  } else {
    expandedParticipants.value.splice(index, 1)
  }
}

const polling = usePolling(() => detail.refresh(), {
  errorMessage: 'Tasting konnte nicht aktualisiert werden.',
  skip: () => detail.isWriting,
})

async function loadTasting() {
  try {
    await detail.open(tastingId)
    polling.start()
  } catch {
    loadError.value = 'Tasting konnte nicht geladen werden.'
  } finally {
    loading.value = false
  }
}

async function addItem() {
  if (!newItemName.value.trim()) return
  addingItem.value = true
  const price = newItemPrice.value ? parseFloat(newItemPrice.value) : null
  try {
    await detail.addItem(newItemName.value.trim(), price || null)
    newItemName.value = ''
    newItemPrice.value = ''
  } catch {
    snackbar.error('Artikel konnte nicht hinzugefügt werden.')
  } finally {
    addingItem.value = false
  }
}

async function removeItem(itemId: number) {
  try {
    await detail.removeItem(itemId)
  } catch {
    snackbar.error('Artikel konnte nicht entfernt werden.')
  }
}

async function joinTasting() {
  try {
    await detail.join()
  } catch {
    snackbar.error('Beitritt fehlgeschlagen.')
  }
}

async function rateItem(itemId: number, score: number) {
  try {
    await detail.rate(itemId, score)
  } catch {
    snackbar.error('Bewertung konnte nicht gespeichert werden.')
  }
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

    <template v-else-if="detail.tasting">
      <!-- Header -->
      <div class="d-flex justify-space-between align-start mb-2 flex-wrap ga-2">
        <div>
          <h2 class="text-h5 font-weight-bold mb-1">{{ detail.tasting.name }}</h2>
          <div class="d-flex align-center ga-2 flex-wrap">
            <span class="text-body-2 text-medium-emphasis">
              {{ formatDate(detail.tasting.created_at) }} · von {{ detail.tasting.creator_name }}
            </span>
            <v-chip v-if="detail.isLocked" size="small" variant="tonal">Abgeschlossen</v-chip>
            <v-chip v-else size="small" color="success" variant="tonal">
              Noch {{ detail.daysLeft }} {{ detail.daysLeft === 1 ? 'Tag' : 'Tage' }} offen
            </v-chip>
          </div>
        </div>
        <v-btn variant="text" prepend-icon="mdi-arrow-left" to="/voting" size="small">
          Zurück
        </v-btn>
      </div>

      <!-- Participants as chips -->
      <div class="d-flex flex-wrap ga-1 mb-4">
        <v-chip v-for="p in detail.tasting.participants" :key="p.user_id" size="small">
          <UserAvatar :name="p.user_name" :avatar="p.user_avatar" :size="20" class="ml-n1 mr-2" />
          {{ p.user_name }}
        </v-chip>
      </div>

      <!-- Join -->
      <v-card v-if="!detail.isParticipant && !detail.isLocked" class="mb-4 pa-4 text-center">
        <p class="text-medium-emphasis mb-3">Du nimmst noch nicht an diesem Tasting teil.</p>
        <v-btn color="primary" prepend-icon="mdi-account-plus" @click="joinTasting">Teilnehmen</v-btn>
      </v-card>

      <!-- Add item (creator) -->
      <v-card v-if="detail.isCreator && !detail.isLocked" class="mb-4 pa-4">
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
        v-if="detail.isParticipant && detail.tasting.items && detail.tasting.items.length > 0"
        :items="detail.tasting.items"
        :my-votes="detail.myVotes"
        :is-locked="detail.isLocked"
        @rate="rateItem"
      />

      <!-- Leaderboard -->
      <ItemsTable
        v-if="detail.tasting.items && detail.tasting.items.length > 0"
        :items="detail.tasting.items"
        :is-creator="detail.isCreator"
        :is-locked="detail.isLocked"
        @remove-item="removeItem"
      />

      <div v-else class="text-center text-medium-emphasis pa-4">
        Noch keine Artikel vorhanden.
      </div>

      <!-- Teilnehmerstatistik (collapsed) -->
      <v-card v-if="detail.participantStats.length > 0" class="mb-4">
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
                <template v-for="ps in detail.participantStats" :key="ps.user_id">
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
      <v-card v-if="detail.itemStats.length > 0" class="mb-4">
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
                  <tr v-for="item in detail.itemStats" :key="item.id">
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
