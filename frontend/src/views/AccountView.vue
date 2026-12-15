<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useAuthStore } from '@/stores/auth'
import { api } from '@/api'
import { disablePush, enablePush, fetchPushConfig, getSubscription, pushSupport } from '@/push'

const auth = useAuthStore()

const name = ref('')
const birthday = ref('')
const saving = ref(false)
const success = ref(false)
const error = ref('')

const prefs = ref({ event_reminders: true, birthday_reminders: true, email_enabled: true })
const prefsLoading = ref(true)
const prefsSaving = ref(false)
const prefsSuccess = ref(false)

const support = pushSupport()
const pushAvailable = ref(false) // server has VAPID keys
const pushKey = ref('')
const pushOn = ref(false)
const pushBusy = ref(false)
const pushError = ref('')
const testResult = ref('')

onMounted(async () => {
  if (auth.user) {
    name.value = auth.user.name
    birthday.value = auth.user.birthday || ''
  }
  try {
    const { data } = await api.get('/notifications/preferences', {
      headers: { Authorization: `Bearer ${auth.token}` },
    })
    prefs.value = data
  } catch {
    // defaults are fine
  } finally {
    prefsLoading.value = false
  }

  try {
    const config = await fetchPushConfig(auth.token)
    pushAvailable.value = config.enabled
    pushKey.value = config.public_key
    pushOn.value = config.enabled && !!(await getSubscription())
  } catch {
    pushAvailable.value = false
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
      { name: name.value.trim(), birthday: birthday.value || null },
      { headers: { Authorization: `Bearer ${auth.token}` } },
    )
    auth.user = data
    success.value = true
  } catch {
    error.value = 'Profil konnte nicht geändert werden.'
  } finally {
    saving.value = false
  }
}

async function savePrefs() {
  prefsSaving.value = true
  prefsSuccess.value = false
  try {
    const { data } = await api.put('/notifications/preferences', prefs.value, {
      headers: { Authorization: `Bearer ${auth.token}` },
    })
    prefs.value = data
    prefsSuccess.value = true
  } catch {
    // silent
  } finally {
    prefsSaving.value = false
  }
}

// Called straight from the switch: enablePush must start inside the tap so iOS shows the prompt.
function togglePush(on: boolean | null) {
  pushError.value = ''
  testResult.value = ''
  pushBusy.value = true
  const action = on ? enablePush(auth.token, pushKey.value) : disablePush(auth.token)
  action
    .then(() => {
      pushOn.value = !!on
    })
    .catch((e: unknown) => {
      pushOn.value = !on
      pushError.value =
        e instanceof Error && e.message === 'permission-denied'
          ? 'Benachrichtigungen sind für Grillomillo blockiert. Bitte in den Einstellungen des Browsers bzw. Geräts erlauben.'
          : 'Push konnte nicht geändert werden.'
    })
    .finally(() => {
      pushBusy.value = false
    })
}

async function sendTest() {
  testResult.value = ''
  try {
    const { data } = await api.post('/push/test', null, {
      headers: { Authorization: `Bearer ${auth.token}` },
    })
    testResult.value =
      data.delivered > 0
        ? 'Test gesendet – sollte gleich ankommen.'
        : 'Kein Gerät erreicht. Push bitte aus- und wieder einschalten.'
  } catch {
    testResult.value = 'Test konnte nicht gesendet werden.'
  }
}
</script>

<template>
  <div class="max-w-120">
    <h2 class="text-h5 font-weight-bold mb-4">Konto</h2>

    <v-card class="mb-4 pa-4">
      <v-card-title class="px-0 pt-0">Profil</v-card-title>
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
        <v-text-field
          v-model="birthday"
          label="Geburtstag"
          type="date"
          prepend-inner-icon="mdi-cake-variant-outline"
          clearable
          class="mb-1"
        />
        <v-btn type="submit" color="primary" :loading="saving" :disabled="!name.trim()">
          Speichern
        </v-btn>
        <v-alert v-if="success" type="success" density="compact" class="mt-3">
          Profil wurde geändert.
        </v-alert>
        <v-alert v-if="error" type="error" density="compact" class="mt-3">
          {{ error }}
        </v-alert>
      </v-form>
    </v-card>

    <v-card class="pa-4">
      <v-card-title class="px-0 pt-0">Benachrichtigungen</v-card-title>
      <div v-if="prefsLoading" class="text-medium-emphasis">Laden...</div>
      <template v-else>
        <div class="text-subtitle-2 text-medium-emphasis mb-1">Worüber</div>
        <v-switch
          v-model="prefs.event_reminders"
          label="Events (1 Woche vorher)"
          color="primary"
          hide-details
          density="compact"
          class="mb-2"
          @update:model-value="savePrefs"
        />
        <v-switch
          v-model="prefs.birthday_reminders"
          label="Geburtstage"
          color="primary"
          hide-details
          density="compact"
          @update:model-value="savePrefs"
        />

        <v-divider class="my-4" />

        <div class="text-subtitle-2 text-medium-emphasis mb-1">Wie</div>
        <v-switch
          v-model="prefs.email_enabled"
          label="Per E-Mail"
          color="primary"
          hide-details
          density="compact"
          class="mb-2"
          @update:model-value="savePrefs"
        />

        <template v-if="pushAvailable">
          <v-switch
            v-if="support === 'supported'"
            :model-value="pushOn"
            label="Push auf diesem Gerät"
            color="primary"
            hide-details
            density="compact"
            :loading="pushBusy"
            :disabled="pushBusy"
            @update:model-value="togglePush"
          />
          <v-alert
            v-else-if="support === 'ios-install'"
            type="info"
            variant="tonal"
            density="compact"
            class="mt-2"
          >
            Push gibt es auf iPhone und iPad nur in der installierten App: In Safari auf
            „Teilen“ und dann „Zum Home-Bildschirm“ tippen. Danach Grillomillo über das neue
            Symbol öffnen und Push hier einschalten.
          </v-alert>
          <div v-else class="text-body-2 text-medium-emphasis mt-2">
            Dieser Browser unterstützt keine Push-Benachrichtigungen.
          </div>

          <div v-if="pushOn" class="d-flex align-center flex-wrap ga-2 mt-3">
            <v-btn size="small" variant="tonal" prepend-icon="mdi-bell-ring-outline" @click="sendTest">
              Test senden
            </v-btn>
            <span v-if="testResult" class="text-body-2 text-medium-emphasis">{{ testResult }}</span>
          </div>

          <v-alert v-if="pushError" type="warning" density="compact" class="mt-3">
            {{ pushError }}
          </v-alert>
        </template>

        <div
          v-if="!prefs.email_enabled && !pushOn"
          class="text-body-2 text-medium-emphasis mt-3"
        >
          Ohne E-Mail kommen Erinnerungen nur auf Geräten an, auf denen Push eingeschaltet ist.
        </div>

        <v-alert v-if="prefsSuccess" type="success" density="compact" class="mt-3">
          Einstellungen gespeichert.
        </v-alert>
      </template>
    </v-card>
  </div>
</template>
