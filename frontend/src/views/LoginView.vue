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
  <div class="login-container">
    <div class="login-card">
      <img :src="logoUrl" alt="Grillomillo" class="logo" />
      <h1>Grillomillo</h1>
      <p class="subtitle">Mitgliederbereich</p>
      <form @submit.prevent="handleLogin">
        <input v-model="email" type="email" placeholder="E-Mail" required />
        <input v-model="password" type="password" placeholder="Passwort" required />
        <p v-if="error" class="error">{{ error }}</p>
        <button type="submit">Anmelden</button>
      </form>
    </div>
  </div>
</template>

<style scoped>
.login-container {
  display: flex;
  align-items: center;
  justify-content: center;
  min-height: 100vh;
  padding: var(--space-lg);
}

.login-card {
  background: var(--color-bg-raised);
  border-radius: var(--radius-xl);
  padding: var(--space-xl);
  box-shadow: var(--shadow-card);
  width: 100%;
  max-width: 380px;
  text-align: center;
}

.logo {
  height: 56px;
  margin-bottom: var(--space-lg);
}

h1 {
  margin: 0 0 var(--space-xs);
  font-size: var(--font-size-xl);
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

button:hover {
  background: var(--color-btn-bg-hover);
}

.error {
  color: var(--color-error);
  margin: 0;
}

@media (min-width: 768px) {
  .login-card {
    padding: var(--space-3xl);
  }

  .logo {
    height: 72px;
  }

  h1 {
    font-size: var(--font-size-2xl);
  }
}
</style>
