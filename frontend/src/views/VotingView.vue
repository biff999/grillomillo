<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { api } from '@/api'

const auth = useAuthStore()
const router = useRouter()

interface TastingEntry {
  id: number
  name: string
  created_by: number
  creator_name: string
  created_at: string
  locked: boolean
  item_count: number
  participant_count: number
}

const tastings = ref<TastingEntry[]>([])
const showForm = ref(false)
const formName = ref('')
const saving = ref(false)
const error = ref('')

async function loadTastings() {
  const { data } = await api.get('/tastings', {
    headers: { Authorization: `Bearer ${auth.token}` },
  })
  tastings.value = data || []
}

async function createTasting() {
  if (!formName.value.trim()) return
  saving.value = true
  error.value = ''
  try {
    const { data } = await api.post(
      '/tastings',
      { name: formName.value.trim() },
      { headers: { Authorization: `Bearer ${auth.token}` } },
    )
    formName.value = ''
    showForm.value = false
    router.push({ name: 'tasting-detail', params: { id: data.id } })
  } catch {
    error.value = 'Verkostung konnte nicht erstellt werden.'
  } finally {
    saving.value = false
  }
}

function formatDate(dateStr: string) {
  return new Date(dateStr).toLocaleDateString('de-DE', {
    day: '2-digit',
    month: '2-digit',
    year: 'numeric',
  })
}

onMounted(loadTastings)
</script>

<template>
  <div class="voting-page">
    <div class="page-header">
      <h2>Verkostungen</h2>
      <button class="btn-primary" @click="showForm = !showForm">
        {{ showForm ? 'Abbrechen' : '+ Neue Verkostung' }}
      </button>
    </div>

    <form v-if="showForm" class="create-form" @submit.prevent="createTasting">
      <input
        v-model="formName"
        type="text"
        placeholder="Name der Verkostung"
        class="input"
        required
      />
      <button type="submit" class="btn-primary" :disabled="saving || !formName.trim()">
        {{ saving ? 'Erstelle...' : 'Erstellen' }}
      </button>
      <p v-if="error" class="error-text">{{ error }}</p>
    </form>

    <div v-if="tastings.length === 0 && !showForm" class="empty">
      <p>Noch keine Verkostungen vorhanden.</p>
    </div>

    <div class="tasting-list">
      <router-link
        v-for="t in tastings"
        :key="t.id"
        :to="{ name: 'tasting-detail', params: { id: t.id } }"
        class="tasting-card"
      >
        <div class="card-header">
          <h3>{{ t.name }}</h3>
          <span v-if="t.locked" class="badge locked">Abgeschlossen</span>
          <span v-else class="badge open">Offen</span>
        </div>
        <div class="card-meta">
          <span>{{ formatDate(t.created_at) }}</span>
          <span>von {{ t.creator_name }}</span>
        </div>
        <div class="card-stats">
          <span>{{ t.item_count }} {{ t.item_count === 1 ? 'Artikel' : 'Artikel' }}</span>
          <span>{{ t.participant_count }} {{ t.participant_count === 1 ? 'Teilnehmer' : 'Teilnehmer' }}</span>
        </div>
      </router-link>
    </div>
  </div>
</template>

<style scoped>
.voting-page {
  max-width: 800px;
  margin: 0 auto;
  padding: var(--space-lg);
}

.page-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: var(--space-xl);
  flex-wrap: wrap;
  gap: var(--space-md);
}

.page-header h2 {
  margin: 0;
  color: var(--color-text-heading);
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

.create-form {
  display: flex;
  gap: var(--space-md);
  align-items: center;
  margin-bottom: var(--space-xl);
  flex-wrap: wrap;
}

.input {
  flex: 1;
  min-width: 200px;
  padding: var(--space-sm) var(--space-md);
  background: var(--color-input-bg);
  border: 1px solid var(--color-input-border);
  border-radius: var(--radius-md);
  color: var(--color-input-text);
  font-size: var(--font-size-base);
}
.input::placeholder { color: var(--color-input-placeholder); }

.error-text {
  color: var(--color-error);
  font-size: var(--font-size-sm);
  width: 100%;
}

.empty {
  color: var(--color-text-muted);
  text-align: center;
  padding: var(--space-3xl);
}

.tasting-list {
  display: flex;
  flex-direction: column;
  gap: var(--space-md);
}

.tasting-card {
  display: block;
  background: var(--color-bg-raised);
  border: 1px solid var(--color-border);
  border-radius: var(--radius-lg);
  padding: var(--space-lg);
  text-decoration: none;
  color: var(--color-text);
  transition: border-color 0.15s, background 0.15s;
}
.tasting-card:hover {
  border-color: var(--color-border-hover);
  background: var(--color-bg-surface);
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: var(--space-sm);
}

.card-header h3 {
  margin: 0;
  font-size: var(--font-size-lg);
  color: var(--color-text-heading);
}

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

.card-meta {
  display: flex;
  gap: var(--space-md);
  font-size: var(--font-size-sm);
  color: var(--color-text-muted);
  margin-bottom: var(--space-xs);
}

.card-stats {
  display: flex;
  gap: var(--space-lg);
  font-size: var(--font-size-sm);
  color: var(--color-text-muted);
}
</style>
