<script setup lang="ts">
import { ref, reactive, computed, watch, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthController } from '@/controllers/auth'
import { useAvatarController } from '@/controllers/avatar'
import { useNotificationsController } from '@/controllers/notifications'
import { useSnackbar } from '@/composables/useSnackbar'
import { useThemeChoice } from '@/composables/useThemeChoice'
import UserAvatar from '@/components/UserAvatar.vue'
import AvatarCropDialog from '@/components/AvatarCropDialog.vue'

const auth = useAuthController()
const avatars = useAvatarController()
const notifications = useNotificationsController()
const snackbar = useSnackbar()
const router = useRouter()
const { choice: themeChoice, setChoice: setThemeChoice } = useThemeChoice()

async function logout() {
  await auth.logout()
  router.push('/login')
}

const name = ref('')
const birthday = ref('')

// The API uses 'YYYY-MM-DD'; the date input works with Date objects in local time.
const birthdayDate = computed<Date | null>({
  get: () => {
    if (!birthday.value) return null
    const [y, m, d] = birthday.value.split('-').map(Number)
    return new Date(y!, m! - 1, d!)
  },
  set: (date) => {
    birthday.value = date
      ? `${date.getFullYear()}-${String(date.getMonth() + 1).padStart(2, '0')}-${String(date.getDate()).padStart(2, '0')}`
      : ''
  },
})
const saving = ref(false)

const fileInput = ref<HTMLInputElement | null>(null)
const avatarBusy = ref(false)

// The picked file; while set, the crop dialog is open.
const cropFile = ref<File | null>(null)

function onAvatarSelected(event: Event) {
  const input = event.target as HTMLInputElement
  cropFile.value = input.files?.[0] ?? null
  input.value = '' // allow picking the same file again
}

function onCropError() {
  cropFile.value = null
  snackbar.error('Dieses Bildformat wird nicht unterstützt.')
}

async function uploadAvatar(blob: Blob) {
  avatarBusy.value = true
  try {
    await avatars.upload(blob)
    cropFile.value = null
    snackbar.success('Profilbild wurde geändert.')
  } catch {
    snackbar.error('Profilbild konnte nicht gespeichert werden.')
  } finally {
    avatarBusy.value = false
  }
}

async function removeAvatar() {
  avatarBusy.value = true
  try {
    await avatars.remove()
    snackbar.success('Profilbild wurde entfernt.')
  } catch {
    snackbar.error('Profilbild konnte nicht entfernt werden.')
  } finally {
    avatarBusy.value = false
  }
}

// Editable copy of the saved preferences for the switches.
const notificationPrefs = reactive({ ...notifications.preferences })

const prefsLoading = ref(true)
const prefsSaving = ref(false)

// On a page reload the user is fetched asynchronously, so fill the form once it arrives.
watch(
  () => auth.user,
  (user) => {
    if (user) {
      name.value = user.name
      birthday.value = user.birthday || ''
    }
  },
  { immediate: true },
)

onMounted(async () => {
  try {
    await notifications.load()
    Object.assign(notificationPrefs, notifications.preferences)
  } catch {
    // defaults are fine
  } finally {
    prefsLoading.value = false
  }
})

async function save() {
  if (!name.value.trim()) return
  saving.value = true
  try {
    await auth.updateProfile({ name: name.value.trim(), birthday: birthday.value || null })
    snackbar.success('Profil wurde geändert.')
  } catch {
    snackbar.error('Profil konnte nicht geändert werden.')
  } finally {
    saving.value = false
  }
}

async function savePrefs(preferences: { event_reminders: boolean; birthday_reminders: boolean }) {
  prefsSaving.value = true
  try {
    await notifications.save(preferences)
    Object.assign(notificationPrefs, notifications.preferences)
  } catch {
    snackbar.error('Einstellungen konnten nicht gespeichert werden.')
  } finally {
    prefsSaving.value = false
  }
}
</script>

<template>
  <div class="max-w-120">
    <h2 class="text-h5 font-weight-bold mb-4">Konto</h2>

    <v-card class="mb-4 pa-4">
      <v-card-title class="px-0 pt-0">Profil</v-card-title>
      <div class="d-flex align-center ga-4 mb-4">
        <UserAvatar :name="auth.user?.name ?? ''" :avatar="auth.user?.avatar" :size="80" />
        <div class="d-flex flex-wrap ga-2">
          <v-btn
            variant="tonal"
            prepend-icon="mdi-camera-outline"
            :loading="avatarBusy"
            @click="fileInput?.click()"
          >
            Foto ändern
          </v-btn>
          <v-btn
            v-if="auth.user?.avatar"
            variant="text"
            prepend-icon="mdi-delete-outline"
            :disabled="avatarBusy"
            @click="removeAvatar"
          >
            Entfernen
          </v-btn>
        </div>
        <input ref="fileInput" type="file" accept="image/*" class="d-none" @change="onAvatarSelected" />
      </div>
      <AvatarCropDialog
        :file="cropFile"
        :loading="avatarBusy"
        @cancel="cropFile = null"
        @confirm="uploadAvatar"
        @error="onCropError"
      />
      <v-form @submit.prevent="save">
        <v-text-field
          :model-value="auth.user?.email"
          label="E-Mail"
          prepend-inner-icon="mdi-email-outline"
          disabled
          class="mb-1"
        />
        <v-text-field
          v-model="name"
          label="Name"
          prepend-inner-icon="mdi-account-outline"
          required
          class="mb-1"
        />
        <v-date-input
          v-model="birthdayDate"
          label="Geburtstag"
          prepend-icon=""
          prepend-inner-icon="mdi-cake-variant-outline"
          append-inner-icon="$calendar"
          density="comfortable"
          clearable
          class="mb-1"
        />
        <v-btn type="submit" color="primary" :loading="saving" :disabled="!name.trim()">
          Speichern
        </v-btn>
      </v-form>
    </v-card>

    <v-card class="mb-4 pa-4">
      <v-card-title class="px-0 pt-0">E-Mail Benachrichtigungen</v-card-title>
      <div v-if="prefsLoading" class="text-medium-emphasis">Laden...</div>
      <template v-else>
        <v-switch
          v-model="notificationPrefs.event_reminders"
          label="Events (1 Woche vorher)"
          hide-details
          density="compact"
          class="mb-2"
          @update:model-value="savePrefs(notificationPrefs)"
        />
        <v-switch
          v-model="notificationPrefs.birthday_reminders"
          label="Geburtstage"
          hide-details
          density="compact"
          @update:model-value="savePrefs(notificationPrefs)"
        />
      </template>
    </v-card>

    <v-card class="mb-4 pa-4">
      <v-card-title class="px-0 pt-0">Darstellung</v-card-title>
      <v-btn-toggle
        :model-value="themeChoice"
        mandatory
        divided
        variant="outlined"
        color="primary"
        density="comfortable"
        @update:model-value="setThemeChoice"
      >
        <v-btn value="light" prepend-icon="mdi-white-balance-sunny">Hell</v-btn>
        <v-btn value="dark" prepend-icon="mdi-moon-waning-crescent">Dunkel</v-btn>
        <v-btn value="system" prepend-icon="mdi-theme-light-dark">System</v-btn>
      </v-btn-toggle>
    </v-card>

    <v-btn block variant="outlined" color="error" prepend-icon="mdi-logout" @click="logout">
      Abmelden
    </v-btn>
  </div>
</template>
