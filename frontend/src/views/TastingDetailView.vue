<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { api } from '@/api'

const route = useRoute()
const auth = useAuthStore()
const tastingId = Number(route.params.id)

interface Vote {
  user_id: number
  user_name: string
  score: number
}

interface Item {
  id: number
  tasting_id: number
  name: string
  price?: number
  votes: Vote[]
  avg_score: number
  rank: number
}

interface Participant {
  tasting_id: number
  user_id: number
  user_name: string
  joined_at: string
}

interface TastingDetail {
  id: number
  name: string
  created_by: number
  creator_name: string
  created_at: string
  locked: boolean
  items: Item[]
  participants: Participant[]
}

const tasting = ref<TastingDetail | null>(null)
const loading = ref(true)
const error = ref('')

// Add item form
const newItemName = ref('')
const newItemPrice = ref('')
const addingItem = ref(false)

// Vote state: itemId -> score
const myVotes = ref<Record<number, number>>({})
const submittingVotes = ref(false)

const isCreator = computed(() => tasting.value?.created_by === auth.user?.id)
const isParticipant = computed(() =>
  tasting.value?.participants.some((p) => p.user_id === auth.user?.id) ?? false,
)
const isLocked = computed(() => tasting.value?.locked ?? false)

const sortedItems = computed(() => {
  if (!tasting.value?.items) return []
  return [...tasting.value.items].sort((a, b) => a.rank - b.rank)
})

// Stats: total points per voter
const voterTotals = computed(() => {
  if (!tasting.value?.items) return []
  const totals: Record<number, { user_name: string; total: number; count: number }> = {}
  for (const item of tasting.value.items) {
    if (!item.votes) continue
    for (const vote of item.votes) {
      if (!totals[vote.user_id]) {
        totals[vote.user_id] = { user_name: vote.user_name, total: 0, count: 0 }
      }
      totals[vote.user_id].total += vote.score
      totals[vote.user_id].count++
    }
  }
  return Object.values(totals).sort((a, b) => b.total - a.total)
})

const voterCount = computed(() => tasting.value?.participants.length ?? 0)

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
    // Initialize my votes from existing data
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
    error.value = 'Verkostung konnte nicht geladen werden.'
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

function formatDate(dateStr: string) {
  return new Date(dateStr).toLocaleDateString('de-DE', {
    day: '2-digit',
    month: '2-digit',
    year: 'numeric',
  })
}

function scoreLabel(score: number) {
  return score % 1 === 0 ? score.toString() : score.toFixed(1)
}

onMounted(loadTasting)
</script>

<template>
  <div class="detail-page">
    <div v-if="loading" class="loading">Laden...</div>
    <div v-else-if="error && !tasting" class="error-text">{{ error }}</div>
    <template v-else-if="tasting">
      <div class="page-header">
        <div>
          <h2>{{ tasting.name }}</h2>
          <div class="meta">
            <span>{{ formatDate(tasting.created_at) }}</span>
            <span>von {{ tasting.creator_name }}</span>
            <span v-if="isLocked" class="badge locked">Abgeschlossen</span>
            <span v-else class="badge open">Noch {{ daysLeft }} {{ daysLeft === 1 ? 'Tag' : 'Tage' }} offen</span>
          </div>
        </div>
        <router-link to="/voting" class="back-link">&larr; Zurück</router-link>
      </div>

      <p v-if="error" class="error-text">{{ error }}</p>

      <!-- Join button -->
      <div v-if="!isParticipant && !isLocked" class="join-section">
        <p>Du nimmst noch nicht an dieser Verkostung teil.</p>
        <button class="btn-primary" @click="joinTasting">Teilnehmen</button>
      </div>

      <!-- Add item form (creator only, not locked) -->
      <form
        v-if="isCreator && !isLocked"
        class="add-item-form"
        @submit.prevent="addItem"
      >
        <h3>Artikel hinzufügen</h3>
        <div class="form-row">
          <input
            v-model="newItemName"
            type="text"
            placeholder="Name (z.B. Riesling 2024)"
            class="input"
            required
          />
          <input
            v-model="newItemPrice"
            type="number"
            step="0.01"
            min="0"
            placeholder="Preis (optional)"
            class="input input-price"
          />
          <button type="submit" class="btn-primary" :disabled="addingItem || !newItemName.trim()">
            {{ addingItem ? '...' : '+' }}
          </button>
        </div>
      </form>

      <!-- Items & voting -->
      <div v-if="tasting.items && tasting.items.length > 0" class="items-section">
        <h3>Artikel &amp; Bewertungen</h3>

        <div class="items-table-wrapper">
          <table class="items-table">
            <thead>
              <tr>
                <th class="col-rank">#</th>
                <th class="col-name">Artikel</th>
                <th class="col-price">Preis</th>
                <th class="col-avg">⌀</th>
                <th
                  v-for="p in tasting.participants"
                  :key="p.user_id"
                  class="col-voter"
                >
                  {{ p.user_name.split(' ')[0] }}
                </th>
                <th v-if="isCreator && !isLocked" class="col-actions"></th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="item in sortedItems" :key="item.id">
                <td class="col-rank rank-cell">{{ item.rank }}</td>
                <td class="col-name">{{ item.name }}</td>
                <td class="col-price">{{ item.price ? `${item.price.toFixed(2)} €` : '–' }}</td>
                <td class="col-avg avg-cell">{{ item.avg_score.toFixed(1) }}</td>
                <td
                  v-for="p in tasting.participants"
                  :key="p.user_id"
                  class="col-voter"
                >
                  <template v-if="p.user_id === auth.user?.id && isParticipant && !isLocked">
                    <select
                      :value="myVotes[item.id] ?? ''"
                      class="score-select"
                      @change="myVotes[item.id] = parseFloat(($event.target as HTMLSelectElement).value)"
                    >
                      <option value="" disabled>–</option>
                      <option
                        v-for="s in Array.from({ length: 21 }, (_, i) => i * 0.5)"
                        :key="s"
                        :value="s"
                      >
                        {{ scoreLabel(s) }}
                      </option>
                    </select>
                  </template>
                  <template v-else>
                    {{ item.votes?.find((v) => v.user_id === p.user_id)?.score?.toFixed(1) ?? '–' }}
                  </template>
                </td>
                <td v-if="isCreator && !isLocked" class="col-actions">
                  <button class="btn-icon" title="Entfernen" @click="removeItem(item.id)">×</button>
                </td>
              </tr>
            </tbody>
          </table>
        </div>

        <button
          v-if="isParticipant && !isLocked"
          class="btn-primary submit-votes-btn"
          :disabled="submittingVotes"
          @click="submitVotes"
        >
          {{ submittingVotes ? 'Speichere...' : 'Bewertungen speichern' }}
        </button>
      </div>

      <div v-else class="empty">
        <p>Noch keine Artikel vorhanden.</p>
      </div>

      <!-- Statistics -->
      <div v-if="voterTotals.length > 0" class="stats-section">
        <h3>Statistik</h3>
        <div class="stats-grid">
          <div class="stat-card">
            <span class="stat-label">Teilnehmer</span>
            <span class="stat-value">{{ voterCount }}</span>
          </div>
          <div class="stat-card">
            <span class="stat-label">Artikel</span>
            <span class="stat-value">{{ tasting.items.length }}</span>
          </div>
        </div>

        <h4>Gesamtpunkte pro Teilnehmer</h4>
        <div class="voter-totals">
          <div v-for="vt in voterTotals" :key="vt.user_name" class="voter-total-row">
            <span class="voter-name">{{ vt.user_name }}</span>
            <span class="voter-points">{{ vt.total.toFixed(1) }} Punkte ({{ vt.count }} bewertet)</span>
          </div>
        </div>
      </div>

      <!-- Participants -->
      <div class="participants-section">
        <h3>Teilnehmer ({{ tasting.participants.length }})</h3>
        <div class="participant-list">
          <span v-for="p in tasting.participants" :key="p.user_id" class="participant-chip">
            {{ p.user_name }}
          </span>
        </div>
      </div>
    </template>
  </div>
</template>

<style scoped>
.detail-page {
  max-width: 900px;
  margin: 0 auto;
  padding: var(--space-lg);
}

.loading {
  color: var(--color-text-muted);
  text-align: center;
  padding: var(--space-3xl);
}

.page-header {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  margin-bottom: var(--space-xl);
  flex-wrap: wrap;
  gap: var(--space-md);
}

.page-header h2 {
  margin: 0 0 var(--space-xs) 0;
  color: var(--color-text-heading);
}

.meta {
  display: flex;
  gap: var(--space-md);
  font-size: var(--font-size-sm);
  color: var(--color-text-muted);
  flex-wrap: wrap;
  align-items: center;
}

.back-link {
  color: var(--color-text-muted);
  text-decoration: none;
  font-size: var(--font-size-sm);
  white-space: nowrap;
}
.back-link:hover { color: var(--color-text); }

.badge {
  font-size: var(--font-size-xs);
  padding: 2px var(--space-sm);
  border-radius: var(--radius-sm);
  font-weight: var(--font-weight-medium);
}
.badge.open {
  background: rgba(46, 204, 113, 0.15);
  color: var(--color-success);
}
.badge.locked {
  background: rgba(255, 255, 255, 0.08);
  color: var(--color-text-muted);
}

.error-text {
  color: var(--color-error);
  font-size: var(--font-size-sm);
}

.join-section {
  background: var(--color-bg-raised);
  border: 1px solid var(--color-border);
  border-radius: var(--radius-lg);
  padding: var(--space-lg);
  text-align: center;
  margin-bottom: var(--space-xl);
}
.join-section p {
  margin: 0 0 var(--space-md) 0;
  color: var(--color-text-muted);
}

.btn-primary {
  background: var(--color-btn-bg);
  color: var(--color-btn-text);
  border: none;
  padding: var(--space-sm) var(--space-lg);
  border-radius: var(--radius-md);
  font-size: var(--font-size-sm);
  font-weight: var(--font-weight-medium);
  cursor: pointer;
}
.btn-primary:hover { background: var(--color-btn-bg-hover); }
.btn-primary:disabled { opacity: 0.5; cursor: not-allowed; }

.add-item-form {
  background: var(--color-bg-raised);
  border: 1px solid var(--color-border);
  border-radius: var(--radius-lg);
  padding: var(--space-lg);
  margin-bottom: var(--space-xl);
}
.add-item-form h3 {
  margin: 0 0 var(--space-md) 0;
  font-size: var(--font-size-base);
  color: var(--color-text-heading);
}

.form-row {
  display: flex;
  gap: var(--space-sm);
  flex-wrap: wrap;
}

.input {
  flex: 1;
  min-width: 150px;
  padding: var(--space-sm) var(--space-md);
  background: var(--color-input-bg);
  border: 1px solid var(--color-input-border);
  border-radius: var(--radius-md);
  color: var(--color-input-text);
  font-size: var(--font-size-sm);
}
.input::placeholder { color: var(--color-input-placeholder); }
.input-price { max-width: 120px; flex: 0 0 auto; }

.items-section {
  margin-bottom: var(--space-xl);
}
.items-section h3 {
  margin: 0 0 var(--space-md) 0;
  color: var(--color-text-heading);
}

.items-table-wrapper {
  overflow-x: auto;
  border: 1px solid var(--color-border);
  border-radius: var(--radius-lg);
}

.items-table {
  width: 100%;
  border-collapse: collapse;
  font-size: var(--font-size-sm);
}

.items-table th {
  text-align: left;
  padding: var(--space-sm) var(--space-md);
  background: var(--color-bg-raised);
  color: var(--color-text-muted);
  font-weight: var(--font-weight-medium);
  font-size: var(--font-size-xs);
  text-transform: uppercase;
  letter-spacing: 0.05em;
  white-space: nowrap;
  border-bottom: 1px solid var(--color-border);
}

.items-table td {
  padding: var(--space-sm) var(--space-md);
  border-bottom: 1px solid var(--color-border);
  color: var(--color-text);
  white-space: nowrap;
}

.items-table tr:last-child td {
  border-bottom: none;
}

.rank-cell {
  font-weight: var(--font-weight-bold);
  color: var(--color-text-muted);
}

.avg-cell {
  font-weight: var(--font-weight-semibold);
  color: var(--color-brand-red);
}

.col-rank { width: 40px; text-align: center; }
.col-price { width: 80px; }
.col-avg { width: 50px; text-align: center; }
.col-voter { width: 70px; text-align: center; }
.col-actions { width: 40px; text-align: center; }

.score-select {
  width: 56px;
  padding: 2px 4px;
  background: var(--color-input-bg);
  border: 1px solid var(--color-input-border);
  border-radius: var(--radius-sm);
  color: var(--color-input-text);
  font-size: var(--font-size-sm);
  text-align: center;
}

.btn-icon {
  background: none;
  border: none;
  color: var(--color-text-muted);
  cursor: pointer;
  font-size: var(--font-size-lg);
  padding: 0;
  line-height: 1;
}
.btn-icon:hover { color: var(--color-error); }

.submit-votes-btn {
  margin-top: var(--space-md);
}

.empty {
  color: var(--color-text-muted);
  text-align: center;
  padding: var(--space-xl);
}

.stats-section {
  margin-bottom: var(--space-xl);
}
.stats-section h3 {
  margin: 0 0 var(--space-md) 0;
  color: var(--color-text-heading);
}
.stats-section h4 {
  margin: var(--space-lg) 0 var(--space-sm) 0;
  color: var(--color-text-heading);
  font-size: var(--font-size-sm);
}

.stats-grid {
  display: flex;
  gap: var(--space-md);
  flex-wrap: wrap;
}

.stat-card {
  background: var(--color-bg-raised);
  border: 1px solid var(--color-border);
  border-radius: var(--radius-md);
  padding: var(--space-md) var(--space-lg);
  display: flex;
  flex-direction: column;
  align-items: center;
  min-width: 100px;
}

.stat-label {
  font-size: var(--font-size-xs);
  color: var(--color-text-muted);
  text-transform: uppercase;
  letter-spacing: 0.05em;
}

.stat-value {
  font-size: var(--font-size-xl);
  font-weight: var(--font-weight-bold);
  color: var(--color-text-heading);
}

.voter-totals {
  background: var(--color-bg-raised);
  border: 1px solid var(--color-border);
  border-radius: var(--radius-md);
  overflow: hidden;
}

.voter-total-row {
  display: flex;
  justify-content: space-between;
  padding: var(--space-sm) var(--space-md);
  border-bottom: 1px solid var(--color-border);
}
.voter-total-row:last-child { border-bottom: none; }

.voter-name { color: var(--color-text); }
.voter-points {
  color: var(--color-text-muted);
  font-size: var(--font-size-sm);
}

.participants-section {
  margin-bottom: var(--space-xl);
}
.participants-section h3 {
  margin: 0 0 var(--space-md) 0;
  color: var(--color-text-heading);
}

.participant-list {
  display: flex;
  flex-wrap: wrap;
  gap: var(--space-sm);
}

.participant-chip {
  background: var(--color-bg-surface);
  border: 1px solid var(--color-border);
  padding: var(--space-xs) var(--space-md);
  border-radius: var(--radius-xl);
  font-size: var(--font-size-sm);
  color: var(--color-text);
}

@media (max-width: 640px) {
  .col-price { display: none; }
  .items-table th.col-price,
  .items-table td.col-price { display: none; }
}
</style>
