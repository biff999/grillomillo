<script setup lang="ts">
import { ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { api } from '@/api'
import logoUrl from '@/assets/logo.svg'

const route = useRoute()
const router = useRouter()
const auth = useAuthStore()

const name = ref('')
const password = ref('')
const passwordConfirm = ref('')
const error = ref('')
const loading = ref(false)

async function handleSetup() {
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
    const { data } = await api.post('/auth/setup', {
      token: route.params.token,
      name: name.value,
      password: password.value,
    })
    auth.token = data.token
    auth.user = data.user
    localStorage.setItem('token', data.token)
    router.push('/')
  } catch (err: any) {
    error.value = err.response?.data?.error || 'Konto konnte nicht eingerichtet werden'
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div class="d-flex align-center justify-center" style="min-height: 100vh">
    <v-card class="pa-6 pa-md-10 text-center" max-width="460" width="100%">
      <img :src="logoUrl" alt="Grillomillo" style="height: 64px; width: auto; border-radius: 8px" class="mb-4" />
      <h1 class="text-h5 font-weight-bold mb-1">Willkommen bei Grillomillo!</h1>
      <p class="text-body-2 text-medium-emphasis mb-6">
        Richte dein Konto ein, um loszulegen.
      </p>

      <v-form @submit.prevent="handleSetup">
        <v-text-field
          v-model="name"
          label="Dein Name"
          prepend-inner-icon="mdi-account-outline"
          required
          class="mb-1"
        />
        <v-text-field
          v-model="password"
          label="Passwort wählen"
          type="password"
          prepend-inner-icon="mdi-lock-outline"
          required
          class="mb-1"
        />
        <v-text-field
          v-model="passwordConfirm"
          label="Passwort bestätigen"
          type="password"
          prepend-inner-icon="mdi-lock-check-outline"
          required
          class="mb-1"
        />
        <v-alert v-if="error" type="error" density="compact" class="mb-4">
          {{ error }}
        </v-alert>
        <v-btn type="submit" color="primary" size="large" block :loading="loading">
          Konto erstellen
        </v-btn>
      </v-form>
    </v-card>
  </div>
</template>
