<script setup lang="ts">
import { ref } from 'vue'
import { useAuthController } from '@/controllers/auth'
import AppLogo from '@/components/AppLogo.vue'

const auth = useAuthController()

const email = ref('')
const sent = ref(false)
const error = ref('')
const loading = ref(false)

async function handleSubmit() {
  error.value = ''
  loading.value = true
  try {
    await auth.forgotPassword(email.value)
    sent.value = true
  } catch {
    error.value = 'Anfrage konnte nicht gesendet werden.'
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div class="d-flex align-center justify-center min-h-screen">
    <v-card class="pa-6 pa-md-10 text-center" max-width="420" width="100%">
      <AppLogo class="mb-4 mx-auto" />
      <h1 class="text-h5 font-weight-bold mb-1">Passwort vergessen</h1>
      <p class="text-body-2 text-medium-emphasis mb-6">
        Gib deine E-Mail-Adresse ein und wir senden dir einen Link zum Zurücksetzen.
      </p>

      <template v-if="sent">
        <v-alert type="success" density="compact" class="mb-4">
          Falls ein Konto mit dieser E-Mail existiert, wurde ein Link zum Zurücksetzen gesendet.
        </v-alert>
        <v-btn to="/login" variant="text">Zurück zum Login</v-btn>
      </template>

      <v-form v-else @submit.prevent="handleSubmit">
        <v-text-field
          v-model="email"
          label="E-Mail"
          type="email"
          prepend-inner-icon="mdi-email-outline"
          required
          class="mb-1"
        />
        <v-alert v-if="error" type="error" density="compact" class="mb-4">
          {{ error }}
        </v-alert>
        <v-btn type="submit" color="primary" size="large" block :loading="loading" class="mb-3">
          Link senden
        </v-btn>
        <v-btn to="/login" variant="text" size="small">Zurück zum Login</v-btn>
      </v-form>
    </v-card>
  </div>
</template>
