<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useAuthStore } from '@/stores/auth'
import { api } from '@/api'
import { useSnackbar } from '@/composables/useSnackbar'
import UserAvatar from '@/components/UserAvatar.vue'

const auth = useAuthStore()
const snackbar = useSnackbar()

interface Member {
  id: number
  email: string
  name: string
  role: string
  avatar: string | null
  created_at: string
}

const roles = [
  { title: 'Mitglied', value: 'member' },
  { title: 'Schreiberling', value: 'scribbler' },
  { title: 'Admin', value: 'admin' },
]

interface Invite {
  id: number
  email: string
  role: string
  expires_at: string
  created_at: string
}

const inviteRoles = [
  { title: 'Mitglied', value: 'member' },
  { title: 'Schreiberling', value: 'scribbler' },
]

const members = ref<Member[]>([])
const invites = ref<Invite[]>([])
const inviteEmail = ref('')
const inviteRole = ref('member')
const inviting = ref(false)

async function fetchMembers() {
  const { data } = await api.get('/members', {
    headers: { Authorization: `Bearer ${auth.token}` },
  })
  members.value = data || []
}

async function fetchInvites() {
  if (!auth.isAdmin) return
  const { data } = await api.get('/invites', {
    headers: { Authorization: `Bearer ${auth.token}` },
  })
  invites.value = data || []
}

function isExpired(invite: Invite) {
  return new Date(invite.expires_at) < new Date()
}

function roleTitle(role: string) {
  return roles.find((r) => r.value === role)?.title ?? role
}

async function revokeInvite(invite: Invite) {
  if (!confirm(`Einladung für ${invite.email} zurückziehen?`)) return
  try {
    await api.delete(`/invites/${invite.id}`, {
      headers: { Authorization: `Bearer ${auth.token}` },
    })
    invites.value = invites.value.filter((i) => i.id !== invite.id)
    snackbar.success('Einladung zurückgezogen')
  } catch (err: any) {
    snackbar.error(err.response?.data?.error || 'Einladung konnte nicht zurückgezogen werden')
  }
}

async function sendInvite() {
  inviting.value = true
  try {
    const { data } = await api.post(
      '/auth/invite',
      { email: inviteEmail.value, role: inviteRole.value },
      { headers: { Authorization: `Bearer ${auth.token}` } },
    )
    snackbar.success(data.message)
    inviteEmail.value = ''
    inviteRole.value = 'member'
    await fetchInvites()
  } catch (err: any) {
    snackbar.error(err.response?.data?.error || 'Einladung konnte nicht gesendet werden')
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
    snackbar.error('Rolle konnte nicht geändert werden')
    // revert on error
    await fetchMembers()
  }
}

async function deleteMember(member: Member) {
  if (!confirm(`${member.name || member.email} wirklich löschen? Das kann nicht rückgängig gemacht werden.`)) return
  try {
    await api.delete(`/members/${member.id}`, {
      headers: { Authorization: `Bearer ${auth.token}` },
    })
    members.value = members.value.filter((m) => m.id !== member.id)
    snackbar.success('Mitglied gelöscht')
  } catch (err: any) {
    snackbar.error(err.response?.data?.error || 'Mitglied konnte nicht gelöscht werden')
  }
}

function roleColor(role: string) {
  if (role === 'admin') return 'primary'
  if (role === 'scribbler') return 'secondary'
  return 'default'
}

onMounted(() => {
  fetchMembers()
  fetchInvites()
})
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
          class="shrink-0 max-w-45"
        />
        <v-btn type="submit" color="primary" :loading="inviting" class="align-self-center">
          Einladung senden
        </v-btn>
      </v-form>
    </v-card>

    <v-card v-if="auth.isAdmin && invites.length" class="mb-6">
      <v-card-title>Offene Einladungen</v-card-title>
      <v-list lines="two">
        <v-list-item v-for="invite in invites" :key="invite.id" prepend-icon="mdi-email-fast-outline">
          <v-list-item-title class="text-truncate">{{ invite.email }}</v-list-item-title>
          <v-list-item-subtitle>
            {{ roleTitle(invite.role) }} · eingeladen am
            {{ new Date(invite.created_at).toLocaleDateString('de-DE') }}
          </v-list-item-subtitle>
          <template #append>
            <v-chip
              size="small"
              :color="isExpired(invite) ? 'error' : 'secondary'"
              class="mr-1"
            >
              {{ isExpired(invite) ? 'Abgelaufen' : 'Ausstehend' }}
            </v-chip>
            <v-btn
              icon="mdi-close"
              variant="text"
              size="small"
              aria-label="Einladung zurückziehen"
              @click="revokeInvite(invite)"
            />
          </template>
        </v-list-item>
      </v-list>
    </v-card>

    <!-- Mobile: cards -->
    <div class="d-sm-none">
      <v-card v-for="member in members" :key="member.id" class="mb-3 pa-4">
        <div class="d-flex align-center ga-3">
          <UserAvatar :name="member.name" :avatar="member.avatar" />
          <div class="min-w-0">
            <div class="text-subtitle-1 font-weight-medium">{{ member.name }}</div>
            <div class="text-body-2 text-medium-emphasis text-truncate">{{ member.email }}</div>
          </div>
          <v-spacer />
          <v-btn
            v-if="auth.isAdmin && member.id !== auth.user?.id"
            icon="mdi-delete"
            variant="text"
            color="error"
            size="small"
            aria-label="Mitglied löschen"
            @click="deleteMember(member)"
          />
        </div>
        <div class="d-flex justify-space-between align-center mt-2">
          <v-select
            v-if="auth.isAdmin && member.id !== auth.user?.id"
            :model-value="member.role"
            :items="roles"
            hide-details
            density="compact"
            variant="outlined"
            class="max-w-40"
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
          <th v-if="auth.isAdmin"></th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="member in members" :key="member.id">
          <td>
            <div class="d-flex align-center ga-3">
              <UserAvatar :name="member.name" :avatar="member.avatar" :size="32" />
              {{ member.name }}
            </div>
          </td>
          <td>{{ member.email }}</td>
          <td>
            <v-select
              v-if="auth.isAdmin && member.id !== auth.user?.id"
              :model-value="member.role"
              :items="roles"
              hide-details
              density="compact"
              variant="outlined"
              class="max-w-40"
              @update:model-value="changeRole(member, $event)"
            />
            <v-chip v-else size="small" :color="roleColor(member.role)">
              {{ member.role }}
            </v-chip>
          </td>
          <td>{{ new Date(member.created_at).toLocaleDateString('de-DE') }}</td>
          <td v-if="auth.isAdmin" class="text-right">
            <v-btn
              v-if="member.id !== auth.user?.id"
              icon="mdi-delete"
              variant="text"
              color="error"
              size="small"
              aria-label="Mitglied löschen"
              @click="deleteMember(member)"
            />
          </td>
        </tr>
      </tbody>
    </v-table>
  </div>
</template>
