<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useAuthStore } from '@/stores/auth'
import { api } from '@/api'

const auth = useAuthStore()

const name = ref('')
const birthday = ref('')
const saving = ref(false)
const success = ref(false)
const error = ref('')

const prefs = ref({ event_reminders: true, birthday_reminders: true })
const prefsLoading = ref(true)
const prefsSaving = ref(false)
const prefsSuccess = ref(false)

onMounted(async () => {
  if (auth.user) {
    name.value = auth.user.name
    birthday.value = auth.user.birthday || ''
  }
  try {
    const { data } = await api.get('/notifications/preferences', {
      headers: { Authorization: `Bearer ${auth.token}` },
    })
    prefs.value = data
  } catch {
    // defaults are fine
  } finally {
    prefsLoading.value = false
  }
})

async function save() {
  if (!name.value.trim()) return
  saving.value = true
  success.value = false
  error.value = ''
  try {
    const { data } = await api.put(
      '/auth/me',
      { name: name.value.trim(), birthday: birthday.value || null },
      { headers: { Authorization: `Bearer ${auth.token}` } },
    )
    auth.user = data
    success.value = true
  } catch {
    error.value = 'Profil konnte nicht geändert werden.'
  } finally {
    saving.value = false
  }
}

async function savePrefs() {
  prefsSaving.value = true
  prefsSuccess.value = false
  try {
    const { data } = await api.put('/notifications/preferences', prefs.value, {
      headers: { Authorization: `Bearer ${auth.token}` },
    })
    prefs.value = data
    prefsSuccess.value = true
  } catch {
    // silent
  } finally {
    prefsSaving.value = false
  }
}
</script>

<template>
  <div class="max-w-120">
    <h2 class="text-h5 font-weight-bold mb-4">Konto</h2>

    <v-card class="mb-4 pa-4">
      <v-card-title class="px-0 pt-0">Profil</v-card-title>
      <v-form @submit.prevent="save">
        <v-text-field
          :model-value="auth.user?.email"
          label="E-Mail"
          prepend-inner-icon="mdi-email-outline"
          disabled
          class="mb-1"
        />
        <v-text-field
          v-model="name"
          label="Name"
          prepend-inner-icon="mdi-account-outline"
          required
          class="mb-1"
        />
        <v-text-field
          v-model="birthday"
          label="Geburtstag"
          type="date"
          prepend-inner-icon="mdi-cake-variant-outline"
          clearable
          class="mb-1"
        />
        <v-btn type="submit" color="primary" :loading="saving" :disabled="!name.trim()">
          Speichern
        </v-btn>
        <v-alert v-if="success" type="success" density="compact" class="mt-3">
          Profil wurde geändert.
        </v-alert>
        <v-alert v-if="error" type="error" density="compact" class="mt-3">
          {{ error }}
        </v-alert>
      </v-form>
    </v-card>

    <v-card class="pa-4">
      <v-card-title class="px-0 pt-0">E-Mail Benachrichtigungen</v-card-title>
      <div v-if="prefsLoading" class="text-medium-emphasis">Laden...</div>
      <template v-else>
        <v-switch
          v-model="prefs.event_reminders"
          label="Events (1 Woche vorher)"
          color="primary"
          hide-details
          density="compact"
          class="mb-2"
          @update:model-value="savePrefs"
        />
        <v-switch
          v-model="prefs.birthday_reminders"
          label="Geburtstage"
          color="primary"
          hide-details
          density="compact"
          @update:model-value="savePrefs"
        />
        <v-alert v-if="prefsSuccess" type="success" density="compact" class="mt-3">
          Einstellungen gespeichert.
        </v-alert>
      </template>
    </v-card>
  </div>
</template>
