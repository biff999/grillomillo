<script setup lang="ts">
import { ref, computed, onMounted, onBeforeUnmount } from 'vue'
import { useRouter } from 'vue-router'
import { errorMessage } from '@/api'
import type { BackupRun } from '@/api'
import { useAuthController } from '@/controllers/auth'
import { useBackupController } from '@/controllers/backup'
import type { RestoreTarget } from '@/controllers/backup'
import { useSnackbar } from '@/composables/useSnackbar'

type Phase =
  | 'idle'
  | 'dump'
  | 'archive'
  | 'upload'
  | 'cleanup'
  | 'transfer' // client-side only: uploading a file for restore
  | 'download'
  | 'extract'
  | 'database'
  | 'files'

type Operation = 'backup' | 'restore'

type PhaseInfo = { key: Exclude<Phase, 'idle'>; label: string; icon: string }

const backupPhases: PhaseInfo[] = [
  { key: 'dump', label: 'Datenbank exportieren', icon: 'mdi-database-export' },
  { key: 'archive', label: 'Archiv packen', icon: 'mdi-package-variant' },
  { key: 'upload', label: 'Hochladen', icon: 'mdi-cloud-upload' },
  { key: 'cleanup', label: 'Aufräumen', icon: 'mdi-broom' },
]

const restoreFetchPhases: Record<'remote' | 'file', PhaseInfo> = {
  remote: { key: 'download', label: 'Herunterladen', icon: 'mdi-cloud-download' },
  file: { key: 'transfer', label: 'Datei hochladen', icon: 'mdi-file-upload' },
}
const restorePhases: PhaseInfo[] = [
  { key: 'extract', label: 'Archiv entpacken', icon: 'mdi-package-variant' },
  { key: 'database', label: 'Datenbank einspielen', icon: 'mdi-database-import' },
  { key: 'files', label: 'Dateien ersetzen', icon: 'mdi-folder-sync' },
]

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

const auth = useAuthController()
const backup = useBackupController()
const router = useRouter()
const snackbar = useSnackbar()

const loading = ref(true)

// Editable copy of the settings; the app key is only ever entered here.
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

const saving = ref(false)
const testing = ref(false)
const starting = ref(false)


// Restore
const restoreFile = ref<File | null>(null)
const restoreTarget = ref<RestoreTarget | null>(null)
const restoreConfirmed = ref(false)

const isRestore = computed(() => backup.displayStatus.operation === 'restore')

const phases = computed(() =>
  isRestore.value
    ? [restoreFetchPhases[backup.restoreSource], ...restorePhases]
    : backupPhases,
)

const activePhaseIndex = computed(() =>
  phases.value.findIndex((p) => p.key === backup.displayStatus.phase),
)

const showsProgress = computed(() =>
  ['upload', 'download', 'transfer'].includes(backup.displayStatus.phase),
)

const phaseText = computed(() => {
  const percent = `${Math.round(backup.displayStatus.progress * 100)} %`
  switch (backup.displayStatus.phase) {
    case 'transfer':
      return `Datei wird hochgeladen … ${percent}`
    case 'download':
      return `Wird von Backblaze heruntergeladen … ${percent}`
    case 'extract':
      return 'Archiv wird geprüft und entpackt …'
    case 'database':
      return 'Datenbank wird eingespielt …'
    case 'files':
      return 'Bilder und Dateien werden ersetzt …'
    case 'dump':
      return 'Datenbank wird exportiert …'
    case 'archive':
      return 'Archiv wird erstellt …'
    case 'upload':
      return `Wird zu Backblaze hochgeladen … ${percent}`
    case 'cleanup':
      return 'Alte Backups werden aufgeräumt …'
    default:
      return isRestore.value
        ? 'Wiederherstellung wird gestartet …'
        : 'Backup wird gestartet …'
  }
})

function fillForm() {
  form.value = {
    enabled: backup.settings.enabled,
    endpoint: backup.settings.endpoint,
    bucket: backup.settings.bucket,
    prefix: backup.settings.prefix,
    key_id: backup.settings.key_id,
    app_key: '',
    retention: backup.settings.retention,
    weekday: backup.settings.weekday,
    hour: backup.settings.hour,
  }
}

async function loadRemote() {
  if (!backup.isConfigured) return
  try {
    await backup.loadRemote()
  } catch (err) {
    snackbar.error(errorMessage(err, 'Backups konnten nicht geladen werden'))
  }
}

async function saveSettings() {
  saving.value = true
  try {
    await backup.saveSettings(form.value.app_key)
    fillForm()
    snackbar.success('Einstellungen gespeichert')
    loadRemote()
  } catch (err) {
    snackbar.error(errorMessage(err, 'Speichern fehlgeschlagen'))
  } finally {
    saving.value = false
  }
}

async function testConnection() {
  testing.value = true
  try {
    snackbar.success(await backup.testConnection(form.value.app_key))
  } catch (err) {
    snackbar.error(errorMessage(err, 'Verbindung fehlgeschlagen'))
  } finally {
    testing.value = false
  }
}

async function startBackup() {
  starting.value = true
  try {
    await backup.startBackup()
    followStatus()
  } catch (err) {
    snackbar.error(errorMessage(err, 'Backup konnte nicht gestartet werden'))
  } finally {
    starting.value = false
  }
}

function openRestore(source: RestoreTarget) {
  restoreConfirmed.value = false
  restoreTarget.value = source
}

async function startRestore() {
  const target = restoreTarget.value
  if (!target) return
  restoreTarget.value = null
  try {
    await backup.startRestore(target)
    if (target.kind === 'file') restoreFile.value = null
    followStatus()
  } catch (err) {
    snackbar.error(errorMessage(err, 'Wiederherstellung konnte nicht gestartet werden'))
  }
}

/**
 * Follows the running backup/restore until it finishes, then reports it.
 * The controller polls while the run is going; this just waits for the outcome.
 */
async function followStatus() {
  let outcome = await backup.followStatus()
  while (!outcome && backup.displayStatus.running) {
    outcome = await backup.followStatus()
  }
  if (outcome) reportOutcome(outcome)
}

function reportOutcome(outcome: NonNullable<Awaited<ReturnType<typeof backup.followStatus>>>) {
  if (outcome.kind === 'backup') {
    if (outcome.status === 'success') {
      snackbar.success('Backup erfolgreich hochgeladen')
    } else if (outcome.status === 'failed') {
      snackbar.error('Backup fehlgeschlagen')
    }
  } else if (outcome.result.error) {
    snackbar.error('Wiederherstellung fehlgeschlagen')
  } else {
    snackbar.success('Backup erfolgreich wiederhergestellt')
    // The user table was replaced: the own account may have changed or be gone.
    void auth.fetchMe().then(() => {
      if (!auth.isAuthenticated) router.push({ name: 'login' })
    })
  }
  loadRemote()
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
    await backup.load()
    fillForm()
  } finally {
    loading.value = false
  }
  if (backup.status.running) followStatus()
  loadRemote()
})

onBeforeUnmount(backup.stopFollowing)
</script>

<template>
  <div>
    <h2 class="text-h5 font-weight-bold mb-4">Backups</h2>

    <v-progress-linear v-if="loading" indeterminate color="primary" />

    <template v-else>
      <!-- Status -->
      <v-card class="mb-6 pa-4 pa-sm-6">
        <div v-if="backup.displayStatus.running" class="d-flex flex-column align-center text-center">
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

          <div class="text-h6 mb-1">{{ isRestore ? 'Wiederherstellung läuft' : 'Backup läuft' }}</div>
          <div class="text-body-2 text-medium-emphasis mb-4">{{ phaseText }}</div>

          <v-progress-linear
            :model-value="backup.displayStatus.progress * 100"
            :indeterminate="!showsProgress"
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
            <v-avatar :color="backup.lastRun ? runIcon(backup.lastRun).color : 'surface-variant'" variant="tonal" size="56">
              <v-icon size="28">{{ backup.lastRun ? runIcon(backup.lastRun).icon : 'mdi-cloud-off-outline' }}</v-icon>
            </v-avatar>
            <div>
              <div class="text-subtitle-1 font-weight-medium">
                <template v-if="!backup.lastRun">Noch kein Backup erstellt</template>
                <template v-else-if="backup.lastRun.status === 'success'">Letztes Backup erfolgreich</template>
                <template v-else>Letztes Backup fehlgeschlagen</template>
              </div>
              <div v-if="backup.lastRun" class="text-body-2 text-medium-emphasis">
                {{ formatDate(backup.lastRun.started_at) }}
                <template v-if="backup.lastRun.size_bytes"> · {{ formatBytes(backup.lastRun.size_bytes) }}</template>
              </div>
              <div class="text-body-2 text-medium-emphasis">
                Nächstes Backup:
                {{ backup.nextRunAt ? formatDate(backup.nextRunAt) : 'automatische Backups deaktiviert' }}
              </div>
            </div>
          </div>
          <v-btn
            color="primary"
            prepend-icon="mdi-cloud-upload"
            :loading="starting"
            :disabled="!backup.isConfigured || backup.displayStatus.running"
            @click="startBackup"
          >
            Jetzt sichern
          </v-btn>
        </div>
        <v-alert v-if="!backup.displayStatus.running && backup.lastRun?.status === 'failed'" type="error" variant="tonal" density="compact" class="mt-4">
          {{ backup.lastRun.error }}
        </v-alert>
        <v-alert
          v-if="!backup.displayStatus.running && backup.status.last_restore"
          :type="backup.status.last_restore.error ? 'error' : 'success'"
          variant="tonal"
          density="compact"
          class="mt-4"
        >
          <template v-if="backup.status.last_restore.error">
            Wiederherstellung von {{ backup.status.last_restore.source }} fehlgeschlagen: {{ backup.status.last_restore.error }}
          </template>
          <template v-else>
            {{ backup.status.last_restore.source }} wurde am {{ formatDate(backup.status.last_restore.finished_at) }} wiederhergestellt.
          </template>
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

            <v-alert v-if="!backup.encryptionAvailable" type="warning" variant="tonal" density="compact" class="mb-4">
              <code>BACKUP_ENCRYPTION_KEY</code> ist auf dem Server nicht gesetzt. Zugangsdaten können erst
              gespeichert werden, wenn der Schlüssel konfiguriert ist.
            </v-alert>

            <v-form @submit.prevent="saveSettings">
              <v-switch
                v-model="form.enabled"
                label="Automatische wöchentliche Backups"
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
                :placeholder="backup.hasAppKey ? '•••••••• gespeichert' : ''"
                :hint="backup.hasAppKey ? 'Leer lassen, um den gespeicherten Schlüssel zu behalten' : ''"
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
                color="on-surface-variant"
                :loading="backup.remote.loading"
                :disabled="!backup.isConfigured"
                aria-label="Aktualisieren"
                @click="loadRemote"
              />
            </div>
            <div v-if="!backup.isConfigured" class="text-body-2 text-medium-emphasis">
              Noch nicht konfiguriert.
            </div>
            <v-alert v-else-if="backup.remote.error" type="error" variant="tonal" density="compact">
              {{ backup.remote.error }}
            </v-alert>
            <div v-else-if="!backup.remote.loading && backup.remote.backups.length === 0" class="text-body-2 text-medium-emphasis">
              Keine Backups im Bucket gefunden.
            </div>
            <v-list v-else density="compact" class="pa-0">
              <v-list-item
                v-for="b in backup.remote.backups"
                :key="b.key"
                prepend-icon="mdi-zip-box-outline"
                :title="fileName(b.key)"
                :subtitle="`${formatDate(b.last_modified)} · ${formatBytes(b.size)}`"
                class="px-0"
              >
                <template #append>
                  <v-btn
                    v-tooltip="'Wiederherstellen'"
                    icon="mdi-backup-restore"
                    variant="text"
                    size="small"
                    color="on-surface-variant"
                    :disabled="backup.displayStatus.running"
                    aria-label="Wiederherstellen"
                    @click="openRestore({ kind: 'remote', key: b.key })"
                  />
                </template>
              </v-list-item>
            </v-list>
          </v-card>

          <!-- Restore from file -->
          <v-card class="pa-4">
            <v-card-title class="px-0 pt-0">Aus Datei wiederherstellen</v-card-title>
            <v-card-subtitle class="px-0 mb-4 whitespace-normal">
              Ein heruntergeladenes Backup (.tar.gz) hochladen und einspielen.
            </v-card-subtitle>
            <v-file-input
              v-model="restoreFile"
              label="Backup-Datei"
              accept=".tar.gz,.tgz,application/gzip"
              prepend-icon=""
              prepend-inner-icon="mdi-zip-box-outline"
              :disabled="backup.displayStatus.running"
              show-size
            />
            <div class="d-flex justify-end">
              <v-btn
                variant="outlined"
                prepend-icon="mdi-backup-restore"
                :disabled="!restoreFile || backup.displayStatus.running"
                @click="restoreFile && openRestore({ kind: 'file', file: restoreFile })"
              >
                Wiederherstellen
              </v-btn>
            </div>
          </v-card>

          <!-- History -->
          <v-card class="pa-4">
            <v-card-title class="px-0 pt-0">Verlauf</v-card-title>
            <div v-if="backup.runs.length === 0" class="text-body-2 text-medium-emphasis">Noch keine Durchläufe.</div>
            <v-list v-else density="compact" class="pa-0">
              <v-list-item v-for="run in backup.runs" :key="run.id" class="px-0">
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

    <v-dialog :model-value="!!restoreTarget" max-width="480" @update:model-value="restoreTarget = null">
      <v-card v-if="restoreTarget">
        <v-card-title class="d-flex align-center ga-2">
          <v-icon color="error">mdi-alert</v-icon>
          Backup wiederherstellen?
        </v-card-title>
        <v-card-text>
          <p class="mb-3">
            <strong>
              {{ restoreTarget.kind === 'remote' ? fileName(restoreTarget.key) : restoreTarget.file.name }}
            </strong>
            wird eingespielt. Alle aktuellen Daten (Mitglieder, Events, Tastings, Bilder, …) werden durch den
            Stand des Backups ersetzt. Änderungen seit dem Backup gehen verloren.
          </p>
          <p class="mb-3 text-medium-emphasis">
            Tipp: Vorher mit „Jetzt sichern“ ein aktuelles Backup erstellen. Backup-Einstellungen und Verlauf
            bleiben erhalten.
          </p>
          <v-checkbox
            v-model="restoreConfirmed"
            label="Ich verstehe, dass die aktuellen Daten überschrieben werden"
            color="error"
            hide-details
          />
        </v-card-text>
        <v-card-actions>
          <v-spacer />
          <v-btn @click="restoreTarget = null">Abbrechen</v-btn>
          <v-btn color="error" variant="flat" :disabled="!restoreConfirmed" @click="startRestore">
            Wiederherstellen
          </v-btn>
        </v-card-actions>
      </v-card>
    </v-dialog>
  </div>
</template>
