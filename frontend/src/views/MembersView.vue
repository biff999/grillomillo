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

const roles = [
  { title: 'Mitglied', value: 'member' },
  { title: 'Schreiberling', value: 'scribbler' },
  { title: 'Admin', value: 'admin' },
]

const inviteRoles = [
  { title: 'Mitglied', value: 'member' },
  { title: 'Schreiberling', value: 'scribbler' },
]

const members = ref<Member[]>([])
const inviteEmail = ref('')
const inviteRole = ref('member')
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
      { email: inviteEmail.value, role: inviteRole.value },
      { headers: { Authorization: `Bearer ${auth.token}` } },
    )
    inviteMessage.value = data.message
    inviteEmail.value = ''
    inviteRole.value = 'member'
  } catch (err: any) {
    inviteError.value = err.response?.data?.error || 'Einladung konnte nicht gesendet werden'
  } finally {
    inviting.value = false
  }
}

async function changeRole(member: Member, newRole: string) {
  try {
    await api.put(
      `/members/${member.id}/role`,
      { role: newRole },
      { headers: { Authorization: `Bearer ${auth.token}` } },
    )
    member.role = newRole
  } catch {
    // revert on error
    await fetchMembers()
  }
}

function roleColor(role: string) {
  if (role === 'admin') return 'primary'
  if (role === 'scribbler') return 'secondary'
  return 'default'
}

onMounted(fetchMembers)
</script>

<template>
  <div>
    <h2 class="text-h5 font-weight-bold mb-4">Mitglieder</h2>

    <v-card v-if="auth.isAdmin" class="mb-6 pa-4">
      <v-card-title class="px-0 pt-0">Neues Mitglied einladen</v-card-title>
      <v-form @submit.prevent="sendInvite" class="d-flex flex-column flex-sm-row ga-2">
        <v-text-field
          v-model="inviteEmail"
          label="E-Mail-Adresse"
          type="email"
          prepend-inner-icon="mdi-email-outline"
          required
          hide-details
          density="comfortable"
        />
        <v-select
          v-model="inviteRole"
          :items="inviteRoles"
          label="Rolle"
          hide-details
          density="comfortable"
          class="shrink-0"
          style="max-width: 180px"
        />
        <v-btn type="submit" color="primary" :loading="inviting" class="align-self-center">
          Einladung senden
        </v-btn>
      </v-form>
      <v-alert v-if="inviteMessage" type="success" density="compact" class="mt-3">
        {{ inviteMessage }}
      </v-alert>
      <v-alert v-if="inviteError" type="error" density="compact" class="mt-3">
        {{ inviteError }}
      </v-alert>
    </v-card>

    <!-- Mobile: cards -->
    <div class="d-sm-none">
      <v-card v-for="member in members" :key="member.id" class="mb-3 pa-4">
        <div class="text-subtitle-1 font-weight-medium">{{ member.name }}</div>
        <div class="text-body-2 text-medium-emphasis">{{ member.email }}</div>
        <div class="d-flex justify-space-between align-center mt-2">
          <v-select
            v-if="auth.isAdmin && member.id !== auth.user?.id"
            :model-value="member.role"
            :items="roles"
            hide-details
            density="compact"
            variant="outlined"
            style="max-width: 160px"
            @update:model-value="changeRole(member, $event)"
          />
          <v-chip v-else size="small" :color="roleColor(member.role)">
            {{ member.role }}
          </v-chip>
          <span class="text-body-2 text-medium-emphasis">
            {{ new Date(member.created_at).toLocaleDateString('de-DE') }}
          </span>
        </div>
      </v-card>
    </div>

    <!-- Desktop: table -->
    <v-table class="d-none d-sm-block">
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
          <td>
            <v-select
              v-if="auth.isAdmin && member.id !== auth.user?.id"
              :model-value="member.role"
              :items="roles"
              hide-details
              density="compact"
              variant="outlined"
              style="max-width: 160px"
              @update:model-value="changeRole(member, $event)"
            />
            <v-chip v-else size="small" :color="roleColor(member.role)">
              {{ member.role }}
            </v-chip>
          </td>
          <td>{{ new Date(member.created_at).toLocaleDateString('de-DE') }}</td>
        </tr>
      </tbody>
    </v-table>
  </div>
</template>
