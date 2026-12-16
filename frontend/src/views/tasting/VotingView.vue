<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { api } from '@/api'
import { useSnackbar } from '@/composables/useSnackbar'
import type { TastingEntry } from './types'

const auth = useAuthStore()
const router = useRouter()
const snackbar = useSnackbar()

const tastings = ref<TastingEntry[]>([])
const showForm = ref(false)
const formName = ref('')
const saving = ref(false)
const reloading = ref(false)

async function loadTastings() {
  reloading.value = true
  try {
    const { data } = await api.get('/tastings', {
      headers: { Authorization: `Bearer ${auth.token}` },
    })
    tastings.value = data || []
  } catch {
    snackbar.error('Tastings konnten nicht geladen werden.')
  } finally {
    reloading.value = false
  }
}

async function createTasting() {
  if (!formName.value.trim()) return
  saving.value = true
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
    snackbar.error('Tasting konnte nicht erstellt werden.')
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
  <div>
    <div class="d-flex justify-space-between align-center mb-4 flex-wrap ga-2">
      <h2 class="text-h5 font-weight-bold">Tastings</h2>
      <div class="d-flex align-center ga-2">
        <v-btn
          icon="mdi-refresh"
          variant="text"
          aria-label="Neu laden"
          :loading="reloading"
          @click="loadTastings"
        />
        <v-btn color="primary" prepend-icon="mdi-plus" @click="showForm = !showForm">
          {{ showForm ? 'Abbrechen' : 'Neues Tasting' }}
        </v-btn>
      </div>
    </div>

    <v-card v-if="showForm" class="mb-6 pa-4">
      <v-form @submit.prevent="createTasting" class="d-flex flex-column flex-sm-row ga-2">
        <v-text-field
          v-model="formName"
          label="Name des Tasting"
          prepend-inner-icon="mdi-glass-wine"
          hide-details
          density="comfortable"
          required
        />
        <v-btn type="submit" color="primary" :loading="saving" :disabled="!formName.trim()" class="align-self-start">
          Erstellen
        </v-btn>
      </v-form>
    </v-card>

    <div v-if="tastings.length === 0 && !showForm" class="text-center text-medium-emphasis pa-8">
      Noch keine Tastings vorhanden.
    </div>

    <div class="d-flex flex-column ga-3">
      <v-card
        v-for="t in tastings"
        :key="t.id"
        :to="{ name: 'tasting-detail', params: { id: t.id } }"
      >
        <v-card-item>
          <template #append>
            <v-chip :color="t.locked ? 'default' : 'success'" size="small" variant="tonal">
              {{ t.locked ? 'Abgeschlossen' : 'Offen' }}
            </v-chip>
          </template>
          <v-card-title>{{ t.name }}</v-card-title>
          <v-card-subtitle>
            {{ formatDate(t.created_at) }} · von {{ t.creator_name }}
          </v-card-subtitle>
        </v-card-item>
        <v-card-text class="pt-0">
          <v-chip size="x-small" class="mr-2" prepend-icon="mdi-bottle-wine">
            {{ t.item_count }} Artikel
          </v-chip>
          <v-chip size="x-small" prepend-icon="mdi-account-multiple">
            {{ t.participant_count }} Teilnehmer
          </v-chip>
        </v-card-text>
      </v-card>
    </div>
  </div>
</template>
