<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useAuthStore } from '@/stores/auth'
import { api } from '@/api'

const auth = useAuthStore()

const name = ref('')
const saving = ref(false)
const success = ref(false)
const error = ref('')

onMounted(() => {
  if (auth.user) {
    name.value = auth.user.name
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
      { name: name.value.trim() },
      { headers: { Authorization: `Bearer ${auth.token}` } },
    )
    auth.user = data
    success.value = true
  } catch {
    error.value = 'Name konnte nicht geändert werden.'
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <div style="max-width: 480px">
    <h2 class="text-h5 font-weight-bold mb-4">Konto</h2>

    <v-card class="pa-4">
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
        <v-btn type="submit" color="primary" :loading="saving" :disabled="!name.trim()">
          Speichern
        </v-btn>
        <v-alert v-if="success" type="success" density="compact" class="mt-3">
          Name wurde geändert.
        </v-alert>
        <v-alert v-if="error" type="error" density="compact" class="mt-3">
          {{ error }}
        </v-alert>
      </v-form>
    </v-card>
  </div>
</template>
