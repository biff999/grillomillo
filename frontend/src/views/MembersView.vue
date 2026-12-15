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
.invite-section {
  background: #f8f9fa;
  padding: 1.25rem;
  border-radius: 8px;
  margin-bottom: 2rem;
}

.invite-section h3 {
  margin: 0 0 0.75rem;
}

.invite-form {
  display: flex;
  gap: 0.5rem;
}

.invite-form input {
  flex: 1;
  padding: 0.6rem 0.75rem;
  border: 1px solid #ddd;
  border-radius: 6px;
  font-size: 0.95rem;
}

.invite-form button {
  padding: 0.6rem 1.25rem;
  background: #1a1a2e;
  color: #fff;
  border: none;
  border-radius: 6px;
  cursor: pointer;
  white-space: nowrap;
}

.invite-form button:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}

.invite-form button:hover:not(:disabled) {
  background: #16213e;
}

.success {
  color: #27ae60;
  margin: 0.5rem 0 0;
}

.error {
  color: #e74c3c;
  margin: 0.5rem 0 0;
}

.members-table {
  width: 100%;
  border-collapse: collapse;
}

.members-table th,
.members-table td {
  text-align: left;
  padding: 0.75rem;
  border-bottom: 1px solid #eee;
}

.members-table th {
  font-weight: 600;
  color: #666;
  font-size: 0.85rem;
  text-transform: uppercase;
  letter-spacing: 0.05em;
}
</style>
