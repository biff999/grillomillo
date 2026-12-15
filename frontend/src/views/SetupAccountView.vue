<script setup lang="ts">
import { ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import axios from 'axios'
import { useAuthStore } from '@/stores/auth'

const route = useRoute()
const router = useRouter()
const auth = useAuthStore()
const api = axios.create({ baseURL: 'http://localhost:8080/api' })

const name = ref('')
const password = ref('')
const passwordConfirm = ref('')
const error = ref('')
const loading = ref(false)

async function handleSetup() {
  error.value = ''

  if (password.value !== passwordConfirm.value) {
    error.value = 'Passwords do not match'
    return
  }

  if (password.value.length < 8) {
    error.value = 'Password must be at least 8 characters'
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
    error.value = err.response?.data?.error || 'Failed to set up account'
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div class="setup-container">
    <div class="setup-card">
      <h1>Welcome to Grillomillo!</h1>
      <p class="subtitle">Set up your account to get started.</p>
      <form @submit.prevent="handleSetup">
        <input v-model="name" type="text" placeholder="Your name" required />
        <input
          v-model="password"
          type="password"
          placeholder="Choose a password"
          required
        />
        <input
          v-model="passwordConfirm"
          type="password"
          placeholder="Confirm password"
          required
        />
        <p v-if="error" class="error">{{ error }}</p>
        <button type="submit" :disabled="loading">
          {{ loading ? 'Setting up...' : 'Create Account' }}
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
}

.setup-card {
  background: #fff;
  border-radius: 12px;
  padding: 2.5rem;
  box-shadow: 0 4px 24px rgba(0, 0, 0, 0.1);
  width: 100%;
  max-width: 420px;
  text-align: center;
}

h1 {
  margin: 0 0 0.25rem;
  font-size: 1.6rem;
}

.subtitle {
  color: #888;
  margin-bottom: 1.5rem;
}

form {
  display: flex;
  flex-direction: column;
  gap: 0.75rem;
}

input {
  padding: 0.75rem;
  border: 1px solid #ddd;
  border-radius: 6px;
  font-size: 1rem;
}

button {
  padding: 0.75rem;
  background: #1a1a2e;
  color: #fff;
  border: none;
  border-radius: 6px;
  font-size: 1rem;
  cursor: pointer;
}

button:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}

button:hover:not(:disabled) {
  background: #16213e;
}

.error {
  color: #e74c3c;
  margin: 0;
}
</style>
