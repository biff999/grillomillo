<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import logoUrl from '@/assets/logo.svg'

const auth = useAuthStore()
const router = useRouter()
const email = ref('')
const password = ref('')
const error = ref('')

async function handleLogin() {
  error.value = ''
  try {
    await auth.login(email.value, password.value)
    router.push('/')
  } catch {
    error.value = 'Ungültige E-Mail oder Passwort'
  }
}
</script>

<template>
  <div class="d-flex align-center justify-center" style="min-height: 100vh">
    <v-card class="pa-6 pa-md-10 text-center" max-width="420" width="100%">
      <img :src="logoUrl" alt="Grillomillo" style="height: 64px; width: auto; border-radius: 8px" class="mb-4" />
      <h1 class="text-h5 font-weight-bold mb-1">Grillomillo</h1>
      <p class="text-body-2 text-medium-emphasis mb-6">Mitgliederbereich</p>

      <v-form @submit.prevent="handleLogin">
        <v-text-field
          v-model="email"
          label="E-Mail"
          type="email"
          prepend-inner-icon="mdi-email-outline"
          required
          class="mb-1"
        />
        <v-text-field
          v-model="password"
          label="Passwort"
          type="password"
          prepend-inner-icon="mdi-lock-outline"
          required
          class="mb-1"
        />
        <v-alert v-if="error" type="error" density="compact" class="mb-4">
          {{ error }}
        </v-alert>
        <v-btn type="submit" color="primary" size="large" block>
          Anmelden
        </v-btn>
      </v-form>
    </v-card>
  </div>
</template>
