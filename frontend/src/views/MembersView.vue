<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useAuthStore } from '@/stores/auth'
import { api } from '@/api'

const auth = useAuthStore()

interface Member {
  id: number
  email: string
  name: string
  role: string
  created_at: string
}

const members = ref<Member[]>([])
const inviteEmail = ref('')
const inviteMessage = ref('')
const inviteError = ref('')
const inviting = ref(false)

async function fetchMembers() {
  const { data } = await api.get('/members', {
    headers: { Authorization: `Bearer ${auth.token}` },
  })
  members.value = data || []
}

async function sendInvite() {
  inviteMessage.value = ''
  inviteError.value = ''
  inviting.value = true
  try {
    const { data } = await api.post(
      '/auth/invite',
      { email: inviteEmail.value },
      { headers: { Authorization: `Bearer ${auth.token}` } },
    )
    inviteMessage.value = data.message
    inviteEmail.value = ''
  } catch (err: any) {
    inviteError.value = err.response?.data?.error || 'Einladung konnte nicht gesendet werden'
  } finally {
    inviting.value = false
  }
}

onMounted(fetchMembers)
</script>

<template>
  <div>
    <h2>Mitglieder</h2>

    <div v-if="auth.isAdmin" class="invite-section">
      <h3>Neues Mitglied einladen</h3>
      <form @submit.prevent="sendInvite" class="invite-form">
        <input
          v-model="inviteEmail"
          type="email"
          placeholder="E-Mail-Adresse"
          required
        />
        <button type="submit" :disabled="inviting">
          {{ inviting ? 'Wird gesendet...' : 'Einladung senden' }}
        </button>
      </form>
      <p v-if="inviteMessage" class="success">{{ inviteMessage }}</p>
      <p v-if="inviteError" class="error">{{ inviteError }}</p>
    </div>

    <!-- Card layout on mobile, table on desktop -->
    <div class="members-cards">
      <div v-for="member in members" :key="member.id" class="member-card">
        <div class="member-name">{{ member.name }}</div>
        <div class="member-detail">{{ member.email }}</div>
        <div class="member-meta">
          <span class="member-role">{{ member.role }}</span>
          <span>{{ new Date(member.created_at).toLocaleDateString() }}</span>
        </div>
      </div>
    </div>

    <table class="members-table">
      <thead>
        <tr>
          <th>Name</th>
          <th>E-Mail</th>
          <th>Rolle</th>
          <th>Beigetreten</th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="member in members" :key="member.id">
          <td>{{ member.name }}</td>
          <td>{{ member.email }}</td>
          <td>{{ member.role }}</td>
          <td>{{ new Date(member.created_at).toLocaleDateString() }}</td>
        </tr>
      </tbody>
    </table>
  </div>
</template>

<style scoped>
h2 {
  margin-bottom: var(--space-xl);
}

.invite-section {
  background: var(--color-bg-surface);
  padding: var(--space-lg);
  border-radius: var(--radius-lg);
  margin-bottom: var(--space-2xl);
}

.invite-section h3 {
  margin: 0 0 var(--space-md);
}

.invite-form {
  display: flex;
  flex-direction: column;
  gap: var(--space-sm);
}

.invite-form input {
  padding: var(--space-md);
  border: 1px solid var(--color-input-border);
  border-radius: var(--radius-md);
  font-size: var(--font-size-base);
  font-family: var(--font-family);
  background: var(--color-input-bg);
  color: var(--color-input-text);
}

.invite-form button {
  padding: var(--space-md) var(--space-xl);
  background: var(--color-btn-bg);
  color: var(--color-btn-text);
  border: none;
  border-radius: var(--radius-md);
  cursor: pointer;
  font-family: var(--font-family);
  font-weight: var(--font-weight-semibold);
}

.invite-form button:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}

.invite-form button:hover:not(:disabled) {
  background: var(--color-btn-bg-hover);
}

.success {
  color: var(--color-success);
  margin: var(--space-sm) 0 0;
}

.error {
  color: var(--color-error);
  margin: var(--space-sm) 0 0;
}

/* Mobile: card layout */
.members-cards {
  display: flex;
  flex-direction: column;
  gap: var(--space-md);
}

.member-card {
  background: var(--color-bg-surface);
  border-radius: var(--radius-lg);
  padding: var(--space-lg);
}

.member-name {
  font-weight: var(--font-weight-semibold);
  font-size: var(--font-size-lg);
  margin-bottom: var(--space-xs);
}

.member-detail {
  color: var(--color-text-muted);
  font-size: var(--font-size-sm);
  margin-bottom: var(--space-sm);
}

.member-meta {
  display: flex;
  justify-content: space-between;
  font-size: var(--font-size-sm);
  color: var(--color-text-muted);
}

.member-role {
  text-transform: capitalize;
}

/* Desktop: table */
.members-table {
  display: none;
  width: 100%;
  border-collapse: collapse;
}

.members-table th,
.members-table td {
  text-align: left;
  padding: var(--space-md);
  border-bottom: 1px solid var(--color-border);
}

.members-table th {
  font-weight: var(--font-weight-semibold);
  color: var(--color-text-muted);
  font-size: var(--font-size-sm);
  text-transform: uppercase;
  letter-spacing: 0.05em;
}

@media (min-width: 768px) {
  .invite-section {
    padding: var(--space-xl);
  }

  .invite-form {
    flex-direction: row;
  }

  .invite-form input {
    flex: 1;
  }

  .members-cards {
    display: none;
  }

  .members-table {
    display: table;
  }
}
</style>
