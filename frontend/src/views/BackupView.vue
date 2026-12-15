<script setup lang="ts">
import { ref, computed, onMounted, onBeforeUnmount } from 'vue'
import { useAuthStore } from '@/stores/auth'
import { api } from '@/api'

const auth = useAuthStore()

type Phase = 'idle' | 'dump' | 'archive' | 'upload' | 'cleanup'

interface BackupSettings {
  enabled: boolean
  endpoint: string
  bucket: string
  prefix: string
  key_id: string
  has_app_key: boolean
  retention: number
  weekday: number
  hour: number
}

interface BackupRun {
  id: number
  trigger: 'manual' | 'scheduled'
  status: 'running' | 'success' | 'failed'
  started_at: string
  finished_at?: string
  object_key?: string
  size_bytes?: number
  error?: string
}

interface BackupStatus {
  running: boolean
  phase: Phase
  progress: number
  run_id?: number
  started_at?: string
}

interface RemoteBackup {
  key: string
  size: number
  last_modified: string
}

const POLL_INTERVAL_MS = 1500

const weekdays = [
  { title: 'Montag', value: 1 },
  { title: 'Dienstag', value: 2 },
  { title: 'Mittwoch', value: 3 },
  { title: 'Donnerstag', value: 4 },
  { title: 'Freitag', value: 5 },
  { title: 'Samstag', value: 6 },
  { title: 'Sonntag', value: 0 },
]
const hours = Array.from({ length: 24 }, (_, h) => ({
  title: `${String(h).padStart(2, '0')}:00 Uhr`,
  value: h,
}))

const phases: { key: Exclude<Phase, 'idle'>; label: string; icon: string }[] = [
  { key: 'dump', label: 'Datenbank exportieren', icon: 'mdi-database-export' },
  { key: 'archive', label: 'Archiv packen', icon: 'mdi-package-variant-closed' },
  { key: 'upload', label: 'Hochladen', icon: 'mdi-cloud-upload' },
  { key: 'cleanup', label: 'Aufräumen', icon: 'mdi-broom' },
]

const loading = ref(true)
const form = ref({
  enabled: false,
  endpoint: '',
  bucket: '',
  prefix: 'grillomillo/',
  key_id: '',
  app_key: '',
  retention: 4,
  weekday: 0,
  hour: 3,
})
const hasAppKey = ref(false)
const encryptionAvailable = ref(true)
const runs = ref<BackupRun[]>([])
const nextRunAt = ref<string | null>(null)
const status = ref<BackupStatus>({ running: false, phase: 'idle', progress: 0 })

const saving = ref(false)
const testing = ref(false)
const starting = ref(false)
const formMessage = ref<{ type: 'success' | 'error'; text: string } | null>(null)

const remote = ref<RemoteBackup[]>([])
const remoteLoading = ref(false)
const remoteError = ref('')

const snackbar = ref({ show: false, color: 'success', text: '' })

let pollTimer: ReturnType<typeof setTimeout> | null = null

function authHeaders() {
  return { headers: { Authorization: `Bearer ${auth.token}` } }
}

function errorText(err: any, fallback: string): string {
  return err.response?.data?.error || fallback
}

const isConfigured = computed(
  () => !!form.value.endpoint && !!form.value.bucket && !!form.value.key_id && hasAppKey.value,
)

const lastRun = computed(() => runs.value.find((r) => r.status !== 'running'))

const activePhaseIndex = computed(() => phases.findIndex((p) => p.key === status.value.phase))

const phaseText = computed(() => {
  switch (status.value.phase) {
    case 'dump':
      return 'Datenbank wird exportiert …'
    case 'archive':
      return 'Archiv wird erstellt …'
    case 'upload':
      return `Wird zu Backblaze hochgeladen … ${Math.round(status.value.progress * 100)} %`
    case 'cleanup':
      return 'Alte Backups werden aufgeräumt …'
    default:
      return 'Backup wird gestartet …'
  }
})

function applyOverview(data: any) {
  const s: BackupSettings = data.settings
  form.value = {
    enabled: s.enabled,
    endpoint: s.endpoint,
    bucket: s.bucket,
    prefix: s.prefix,
    key_id: s.key_id,
    app_key: '',
    retention: s.retention,
    weekday: s.weekday,
    hour: s.hour,
  }
  hasAppKey.value = s.has_app_key
  encryptionAvailable.value = data.encryption_available
  runs.value = data.runs || []
  nextRunAt.value = data.next_run_at
  status.value = data.status
}

async function fetchOverview() {
  const { data } = await api.get('/admin/backup', authHeaders())
  applyOverview(data)
}

async function fetchRemote() {
  if (!isConfigured.value) return
  remoteLoading.value = true
  remoteError.value = ''
  try {
    const { data } = await api.get('/admin/backup/remote', authHeaders())
    remote.value = data || []
  } catch (err: any) {
    remoteError.value = errorText(err, 'Backups konnten nicht geladen werden')
  } finally {
    remoteLoading.value = false
  }
}

function settingsPayload() {
  return { ...form.value, retention: Number(form.value.retention) }
}

async function saveSettings() {
  saving.value = true
  formMessage.value = null
  try {
    const { data } = await api.put('/admin/backup/settings', settingsPayload(), authHeaders())
    applyOverview(data)
    formMessage.value = { type: 'success', text: 'Einstellungen gespeichert' }
    fetchRemote()
  } catch (err: any) {
    formMessage.value = { type: 'error', text: errorText(err, 'Speichern fehlgeschlagen') }
  } finally {
    saving.value = false
  }
}

async function testConnection() {
  testing.value = true
  formMessage.value = null
  try {
    const { data } = await api.post('/admin/backup/test', settingsPayload(), authHeaders())
    formMessage.value = { type: 'success', text: data.message }
  } catch (err: any) {
    formMessage.value = { type: 'error', text: errorText(err, 'Verbindung fehlgeschlagen') }
  } finally {
    testing.value = false
  }
}

async function startBackup() {
  starting.value = true
  try {
    await api.post('/admin/backup/run', {}, authHeaders())
    status.value = { running: true, phase: 'dump', progress: 0 }
    schedulePoll()
  } catch (err: any) {
    snackbar.value = { show: true, color: 'error', text: errorText(err, 'Backup konnte nicht gestartet werden') }
  } finally {
    starting.value = false
  }
}

function schedulePoll() {
  stopPolling()
  pollTimer = setTimeout(poll, POLL_INTERVAL_MS)
}

function stopPolling() {
  if (pollTimer) {
    clearTimeout(pollTimer)
    pollTimer = null
  }
}

async function poll() {
  pollTimer = null
  try {
    const { data } = await api.get<BackupStatus>('/admin/backup/status', authHeaders())
    status.value = data
    if (data.running) {
      schedulePoll()
    } else {
      await onFinished()
    }
  } catch {
    // Transient error (e.g. network): keep trying.
    schedulePoll()
  }
}

async function onFinished() {
  await fetchOverview()
  const run = runs.value[0]
  if (run?.status === 'success') {
    snackbar.value = { show: true, color: 'success', text: 'Backup erfolgreich hochgeladen' }
  } else if (run?.status === 'failed') {
    snackbar.value = { show: true, color: 'error', text: 'Backup fehlgeschlagen' }
  }
  fetchRemote()
}

function formatDate(iso?: string | null) {
  if (!iso) return '–'
  return new Date(iso).toLocaleString('de-DE', {
    weekday: 'short',
    day: '2-digit',
    month: '2-digit',
    year: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
  })
}

function formatBytes(bytes?: number) {
  if (bytes == null) return '–'
  const units = ['B', 'KB', 'MB', 'GB']
  let v = bytes
  let i = 0
  while (v >= 1024 && i < units.length - 1) {
    v /= 1024
    i++
  }
  return `${v.toLocaleString('de-DE', { maximumFractionDigits: i === 0 ? 0 : 1 })} ${units[i]}`
}

function fileName(key: string) {
  return key.split('/').pop() || key
}

function runIcon(run: BackupRun) {
  if (run.status === 'success') return { icon: 'mdi-check-circle', color: 'success' }
  if (run.status === 'failed') return { icon: 'mdi-alert-circle', color: 'error' }
  return { icon: 'mdi-progress-upload', color: 'primary' }
}

onMounted(async () => {
  try {
    await fetchOverview()
  } finally {
    loading.value = false
  }
  if (status.value.running) schedulePoll()
  fetchRemote()
})

onBeforeUnmount(stopPolling)
</script>

<template>
  <div>
    <h2 class="text-h5 font-weight-bold mb-4">Backups</h2>

    <v-progress-linear v-if="loading" indeterminate color="primary" />

    <template v-else>
      <!-- Status -->
      <v-card class="mb-6 pa-4 pa-sm-6">
        <div v-if="status.running" class="d-flex flex-column align-center text-center">
          <div class="position-relative d-flex align-center justify-center my-4 w-24 h-24">
            <span
              class="position-absolute rounded-circle bg-primary opacity-20 w-full h-full motion-safe:animate-ping"
            />
            <v-avatar color="primary" size="80">
              <v-icon size="40" class="motion-safe:animate-bounce">
                {{ phases[activePhaseIndex]?.icon ?? 'mdi-cloud-upload' }}
              </v-icon>
            </v-avatar>
          </div>

          <div class="text-h6 mb-1">Backup läuft</div>
          <div class="text-body-2 text-medium-emphasis mb-4">{{ phaseText }}</div>

          <v-progress-linear
            :model-value="status.progress * 100"
            :indeterminate="status.phase !== 'upload'"
            color="primary"
            rounded
            height="8"
            class="mb-4 max-w-md"
          />

          <div class="d-flex flex-wrap justify-center ga-2">
            <v-chip
              v-for="(p, i) in phases"
              :key="p.key"
              size="small"
              :color="i < activePhaseIndex ? 'success' : i === activePhaseIndex ? 'primary' : undefined"
              :variant="i === activePhaseIndex ? 'flat' : 'tonal'"
              :prepend-icon="i < activePhaseIndex ? 'mdi-check' : p.icon"
            >
              {{ p.label }}
            </v-chip>
          </div>
        </div>

        <div
          v-else
          class="d-flex flex-column flex-sm-row align-sm-center justify-space-between ga-4"
        >
          <div class="d-flex align-center ga-4">
            <v-avatar :color="lastRun ? runIcon(lastRun).color : 'surface-variant'" variant="tonal" size="56">
              <v-icon size="28">{{ lastRun ? runIcon(lastRun).icon : 'mdi-cloud-off-outline' }}</v-icon>
            </v-avatar>
            <div>
              <div class="text-subtitle-1 font-weight-medium">
                <template v-if="!lastRun">Noch kein Backup erstellt</template>
                <template v-else-if="lastRun.status === 'success'">Letztes Backup erfolgreich</template>
                <template v-else>Letztes Backup fehlgeschlagen</template>
              </div>
              <div v-if="lastRun" class="text-body-2 text-medium-emphasis">
                {{ formatDate(lastRun.started_at) }}
                <template v-if="lastRun.size_bytes"> · {{ formatBytes(lastRun.size_bytes) }}</template>
              </div>
              <div class="text-body-2 text-medium-emphasis">
                Nächstes Backup:
                {{ nextRunAt ? formatDate(nextRunAt) : 'automatische Backups deaktiviert' }}
              </div>
            </div>
          </div>
          <v-btn
            color="primary"
            prepend-icon="mdi-cloud-upload"
            :loading="starting"
            :disabled="!isConfigured"
            @click="startBackup"
          >
            Jetzt sichern
          </v-btn>
        </div>
        <v-alert v-if="!status.running && lastRun?.status === 'failed'" type="error" variant="tonal" density="compact" class="mt-4">
          {{ lastRun.error }}
        </v-alert>
      </v-card>

      <v-row>
        <!-- Settings -->
        <v-col cols="12" md="6">
          <v-card class="pa-4">
            <v-card-title class="px-0 pt-0">Backblaze B2</v-card-title>
            <v-card-subtitle class="px-0 mb-4 whitespace-normal">
              Wöchentliche Sicherung der Datenbank und Bilder in einen B2-Bucket (S3-kompatible API).
            </v-card-subtitle>

            <v-alert v-if="!encryptionAvailable" type="warning" variant="tonal" density="compact" class="mb-4">
              <code>BACKUP_ENCRYPTION_KEY</code> ist auf dem Server nicht gesetzt. Zugangsdaten können erst
              gespeichert werden, wenn der Schlüssel konfiguriert ist.
            </v-alert>

            <v-form @submit.prevent="saveSettings">
              <v-switch
                v-model="form.enabled"
                label="Automatische wöchentliche Backups"
                color="primary"
                inset
                hide-details
                class="mb-2"
              />

              <v-text-field
                v-model="form.endpoint"
                label="S3-Endpoint"
                placeholder="s3.eu-central-003.backblazeb2.com"
                hint="Steht in der Bucket-Übersicht von Backblaze unter „Endpoint“"
                persistent-hint
                prepend-inner-icon="mdi-web"
                class="mb-2"
              />
              <v-text-field v-model="form.bucket" label="Bucket" prepend-inner-icon="mdi-bucket-outline" />
              <v-text-field
                v-model="form.prefix"
                label="Ordner im Bucket"
                hint="Optional, z.B. grillomillo/"
                persistent-hint
                prepend-inner-icon="mdi-folder-outline"
                class="mb-2"
              />
              <v-text-field v-model="form.key_id" label="Key ID" prepend-inner-icon="mdi-identifier" autocomplete="off" />
              <v-text-field
                v-model="form.app_key"
                label="Application Key"
                type="password"
                autocomplete="new-password"
                prepend-inner-icon="mdi-key-outline"
                :placeholder="hasAppKey ? '•••••••• gespeichert' : ''"
                :hint="hasAppKey ? 'Leer lassen, um den gespeicherten Schlüssel zu behalten' : ''"
                persistent-hint
                persistent-placeholder
                class="mb-2"
              />

              <v-divider class="my-4" />

              <div class="d-flex flex-column flex-sm-row ga-sm-2">
                <v-select v-model="form.weekday" :items="weekdays" label="Wochentag" prepend-inner-icon="mdi-calendar-week" />
                <v-select v-model="form.hour" :items="hours" label="Uhrzeit" prepend-inner-icon="mdi-clock-outline" />
              </div>
              <v-text-field
                v-model.number="form.retention"
                label="Aufbewahrte Backups"
                type="number"
                min="1"
                max="52"
                hint="Ältere Backups werden nach jedem erfolgreichen Upload gelöscht"
                persistent-hint
                prepend-inner-icon="mdi-history"
              />

              <v-alert
                v-if="formMessage"
                :type="formMessage.type"
                variant="tonal"
                density="compact"
                class="mt-4"
              >
                {{ formMessage.text }}
              </v-alert>

              <div class="d-flex flex-wrap justify-end ga-2 mt-4">
                <v-btn variant="outlined" prepend-icon="mdi-lan-connect" :loading="testing" @click="testConnection">
                  Verbindung testen
                </v-btn>
                <v-btn type="submit" color="primary" :loading="saving">Speichern</v-btn>
              </div>
            </v-form>
          </v-card>
        </v-col>

        <v-col cols="12" md="6" class="d-flex flex-column ga-6">
          <!-- Backups in bucket -->
          <v-card class="pa-4">
            <div class="d-flex align-center justify-space-between">
              <v-card-title class="px-0 pt-0">Im Bucket</v-card-title>
              <v-btn
                icon="mdi-refresh"
                variant="text"
                size="small"
                :loading="remoteLoading"
                :disabled="!isConfigured"
                aria-label="Aktualisieren"
                @click="fetchRemote"
              />
            </div>
            <div v-if="!isConfigured" class="text-body-2 text-medium-emphasis">
              Noch nicht konfiguriert.
            </div>
            <v-alert v-else-if="remoteError" type="error" variant="tonal" density="compact">
              {{ remoteError }}
            </v-alert>
            <div v-else-if="!remoteLoading && remote.length === 0" class="text-body-2 text-medium-emphasis">
              Keine Backups im Bucket gefunden.
            </div>
            <v-list v-else density="compact" class="pa-0">
              <v-list-item
                v-for="b in remote"
                :key="b.key"
                prepend-icon="mdi-zip-box-outline"
                :title="fileName(b.key)"
                :subtitle="`${formatDate(b.last_modified)} · ${formatBytes(b.size)}`"
                class="px-0"
              />
            </v-list>
          </v-card>

          <!-- History -->
          <v-card class="pa-4">
            <v-card-title class="px-0 pt-0">Verlauf</v-card-title>
            <div v-if="runs.length === 0" class="text-body-2 text-medium-emphasis">Noch keine Durchläufe.</div>
            <v-list v-else density="compact" class="pa-0">
              <v-list-item v-for="run in runs" :key="run.id" class="px-0">
                <template #prepend>
                  <v-icon :color="runIcon(run).color">{{ runIcon(run).icon }}</v-icon>
                </template>
                <v-list-item-title>
                  {{ formatDate(run.started_at) }}
                </v-list-item-title>
                <v-list-item-subtitle class="whitespace-normal">
                  {{ run.trigger === 'scheduled' ? 'Automatisch' : 'Manuell' }}
                  <template v-if="run.size_bytes"> · {{ formatBytes(run.size_bytes) }}</template>
                  <template v-if="run.error"> · {{ run.error }}</template>
                </v-list-item-subtitle>
              </v-list-item>
            </v-list>
          </v-card>
        </v-col>
      </v-row>
    </template>

    <v-snackbar v-model="snackbar.show" :color="snackbar.color" timeout="4000">
      {{ snackbar.text }}
    </v-snackbar>
  </div>
</template>
