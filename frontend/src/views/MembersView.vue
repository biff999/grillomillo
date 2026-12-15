<script setup lang="ts">
import { ref, onMounted } from 'vue'
import axios from 'axios'
import { useAuthStore } from '@/stores/auth'

const auth = useAuthStore()
const api = axios.create({ baseURL: 'http://localhost:8080/api' })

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
    inviteError.value = err.response?.data?.error || 'Failed to send invite'
  } finally {
    inviting.value = false
  }
}

onMounted(fetchMembers)
</script>

<template>
  <div>
    <h2>Members</h2>

    <div v-if="auth.isAdmin" class="invite-section">
      <h3>Invite a new member</h3>
      <form @submit.prevent="sendInvite" class="invite-form">
        <input
          v-model="inviteEmail"
          type="email"
          placeholder="Email address"
          required
        />
        <button type="submit" :disabled="inviting">
          {{ inviting ? 'Sending...' : 'Send Invite' }}
        </button>
      </form>
      <p v-if="inviteMessage" class="success">{{ inviteMessage }}</p>
      <p v-if="inviteError" class="error">{{ inviteError }}</p>
    </div>

    <table class="members-table">
      <thead>
        <tr>
          <th>Name</th>
          <th>Email</th>
          <th>Role</th>
          <th>Joined</th>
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
  padding: var(--space-xl);
  border-radius: var(--radius-lg);
  margin-bottom: var(--space-2xl);
}

.invite-section h3 {
  margin: 0 0 var(--space-md);
}

.invite-form {
  display: flex;
  gap: var(--space-sm);
}

.invite-form input {
  flex: 1;
  padding: var(--space-md) var(--space-md);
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
  white-space: nowrap;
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

.members-table {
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
</style>
