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
  <div class="setup-container">
    <div class="setup-card">
      <img :src="logoUrl" alt="Grillomillo" class="logo" />
      <h1>Willkommen bei Grillomillo!</h1>
      <p class="subtitle">Richte dein Konto ein, um loszulegen.</p>
      <form @submit.prevent="handleSetup">
        <input v-model="name" type="text" placeholder="Dein Name" required />
        <input
          v-model="password"
          type="password"
          placeholder="Passwort wählen"
          required
        />
        <input
          v-model="passwordConfirm"
          type="password"
          placeholder="Passwort bestätigen"
          required
        />
        <p v-if="error" class="error">{{ error }}</p>
        <button type="submit" :disabled="loading">
          {{ loading ? 'Wird eingerichtet...' : 'Konto erstellen' }}
        </button>
      </form>
    </div>
  </div>
</template>

<style scoped>
.setup-container {
  display: flex;
  align-items: center;
  justify-content: center;
  min-height: 100vh;
  padding: var(--space-lg);
}

.setup-card {
  background: var(--color-bg-raised);
  border-radius: var(--radius-xl);
  padding: var(--space-xl);
  box-shadow: var(--shadow-card);
  width: 100%;
  max-width: 420px;
  text-align: center;
}

.logo {
  height: 56px;
  margin-bottom: var(--space-lg);
}

h1 {
  margin: 0 0 var(--space-xs);
  font-size: var(--font-size-lg);
}

.subtitle {
  color: var(--color-text-muted);
  margin-bottom: var(--space-xl);
}

form {
  display: flex;
  flex-direction: column;
  gap: var(--space-md);
}

input {
  padding: var(--space-md);
  border: 1px solid var(--color-input-border);
  border-radius: var(--radius-md);
  font-size: var(--font-size-base);
  font-family: var(--font-family);
  background: var(--color-input-bg);
  color: var(--color-input-text);
}

button {
  padding: var(--space-md);
  background: var(--color-btn-bg);
  color: var(--color-btn-text);
  border: none;
  border-radius: var(--radius-md);
  font-size: var(--font-size-base);
  font-family: var(--font-family);
  font-weight: var(--font-weight-semibold);
  cursor: pointer;
}

button:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}

button:hover:not(:disabled) {
  background: var(--color-btn-bg-hover);
}

.error {
  color: var(--color-error);
  margin: 0;
}

@media (min-width: 768px) {
  .setup-card {
    padding: var(--space-3xl);
  }

  .logo {
    height: 72px;
  }

  h1 {
    font-size: var(--font-size-xl);
  }
}
</style>
