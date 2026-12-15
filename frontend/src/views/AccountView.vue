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
  <div class="account-page">
    <h2>Konto</h2>

    <form class="account-form" @submit.prevent="save">
      <label class="field">
        <span class="label">E-Mail</span>
        <input type="email" :value="auth.user?.email" class="input" disabled />
      </label>

      <label class="field">
        <span class="label">Name</span>
        <input v-model="name" type="text" class="input" required />
      </label>

      <button type="submit" class="btn-primary" :disabled="saving || !name.trim()">
        {{ saving ? 'Speichere...' : 'Speichern' }}
      </button>

      <p v-if="success" class="success-text">Name wurde geändert.</p>
      <p v-if="error" class="error-text">{{ error }}</p>
    </form>
  </div>
</template>

<style scoped>
.account-page {
  max-width: 480px;
  margin: 0 auto;
  padding: var(--space-lg);
}

.account-page h2 {
  margin: 0 0 var(--space-xl) 0;
  color: var(--color-text-heading);
}

.account-form {
  display: flex;
  flex-direction: column;
  gap: var(--space-lg);
}

.field {
  display: flex;
  flex-direction: column;
  gap: var(--space-xs);
}

.label {
  font-size: var(--font-size-sm);
  color: var(--color-text-muted);
}

.input {
  padding: var(--space-sm) var(--space-md);
  background: var(--color-input-bg);
  border: 1px solid var(--color-input-border);
  border-radius: var(--radius-md);
  color: var(--color-input-text);
  font-size: var(--font-size-base);
}
.input:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.btn-primary {
  align-self: flex-start;
  background: var(--color-btn-bg);
  color: var(--color-btn-text);
  border: none;
  padding: var(--space-sm) var(--space-lg);
  border-radius: var(--radius-md);
  font-size: var(--font-size-sm);
  font-weight: var(--font-weight-medium);
  cursor: pointer;
}
.btn-primary:hover { background: var(--color-btn-bg-hover); }
.btn-primary:disabled { opacity: 0.5; cursor: not-allowed; }

.success-text {
  color: var(--color-success);
  font-size: var(--font-size-sm);
  margin: 0;
}

.error-text {
  color: var(--color-error);
  font-size: var(--font-size-sm);
  margin: 0;
}
</style>
