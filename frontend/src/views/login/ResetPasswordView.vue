<script setup lang="ts">
import { ref } from 'vue'
import { useRoute } from 'vue-router'
import { errorMessage } from '@/api'
import { useAuthController } from '@/controllers/auth'
import AppLogo from '@/components/AppLogo.vue'

const route = useRoute()
const auth = useAuthController()

const password = ref('')
const passwordConfirm = ref('')
const showPassword = ref(false)
const error = ref('')
const loading = ref(false)
const success = ref(false)

async function handleReset() {
  error.value = ''

  if (password.value !== passwordConfirm.value) {
    error.value = 'Passwörter stimmen nicht überein'
    return
  }

  if (password.value.length < 8) {
    error.value = 'Passwort muss mindestens 8 Zeichen lang sein'
    return
  }

  loading.value = true
  try {
    await auth.resetPassword(String(route.params.token), password.value)
    success.value = true
  } catch (err) {
    error.value = errorMessage(err, 'Passwort konnte nicht zurückgesetzt werden')
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div class="d-flex align-center justify-center min-h-screen">
    <v-card class="pa-6 pa-md-10 text-center" max-width="460" width="100%">
      <AppLogo class="mb-4 mx-auto" />
      <h1 class="text-h5 font-weight-bold mb-1">Neues Passwort</h1>
      <p class="text-body-2 text-medium-emphasis mb-6">
        Wähle ein neues Passwort für dein Konto.
      </p>

      <template v-if="success">
        <v-alert type="success" density="compact" class="mb-4">
          Passwort wurde zurückgesetzt.
        </v-alert>
        <v-btn to="/login" color="primary" size="large" block>Zum Login</v-btn>
      </template>

      <v-form v-else @submit.prevent="handleReset">
        <v-text-field
          v-model="password"
          label="Neues Passwort"
          :type="showPassword ? 'text' : 'password'"
          prepend-inner-icon="mdi-lock-outline"
          :append-inner-icon="showPassword ? 'mdi-eye-off' : 'mdi-eye'"
          required
          class="mb-1"
          @click:append-inner="showPassword = !showPassword"
        />
        <v-text-field
          v-model="passwordConfirm"
          label="Passwort bestätigen"
          :type="showPassword ? 'text' : 'password'"
          prepend-inner-icon="mdi-lock-check-outline"
          required
          class="mb-1"
        />
        <v-alert v-if="error" type="error" density="compact" class="mb-4">
          {{ error }}
        </v-alert>
        <v-btn type="submit" color="primary" size="large" block :loading="loading">
          Passwort zurücksetzen
        </v-btn>
      </v-form>
    </v-card>
  </div>
</template>
