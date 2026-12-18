<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthController } from '@/controllers/auth'
import AppLogo from '@/components/AppLogo.vue'

const auth = useAuthController()
const router = useRouter()
const email = ref('')
const password = ref('')
const showPassword = ref(false)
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
  <div class="d-flex align-center justify-center min-h-screen">
    <v-card class="pa-6 pa-md-10 text-center" max-width="420" width="100%">
      <AppLogo class="mb-4 mx-auto" />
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
          :type="showPassword ? 'text' : 'password'"
          prepend-inner-icon="mdi-lock-outline"
          :append-inner-icon="showPassword ? 'mdi-eye-off' : 'mdi-eye'"
          required
          class="mb-1"
          @click:append-inner="showPassword = !showPassword"
        />
        <v-alert v-if="error" type="error" density="compact" class="mb-4">
          {{ error }}
        </v-alert>
        <v-btn type="submit" color="primary" size="large" block class="mb-3">
          Anmelden
        </v-btn>
        <v-btn to="/forgot-password" variant="text" size="small">
          Passwort vergessen?
        </v-btn>
      </v-form>
    </v-card>
  </div>
</template>
