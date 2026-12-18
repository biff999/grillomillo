import { ref, computed } from 'vue'
import { api } from '@/api'
import type { BackupOverview, BackupRun, RemoteBackup, RestoreResult } from '@/api'
import { defineController, onScopeDispose } from './defineController'

export type RemoteList = { backups: RemoteBackup[]; loading: boolean; error: string }

export type RestoreSource = 'remote' | 'file'
export type RestoreTarget = { kind: 'remote'; key: string } | { kind: 'file'; file: File }

/** What happened after a backup or restore finished. */
export type FollowOutcome =
  | { kind: 'backup'; status: 'success' | 'failed'; run: BackupRun }
  | { kind: 'restore'; result: RestoreResult }

const POLL_INTERVAL_MS = 1500

/**
 * Backup administration. Owns the overview, the live status and the polling
 * that follows a running backup or restore until it finishes.
 */
export const useBackupController = defineController(() => {
  const settings = ref<BackupOverview['settings']>({
    enabled: false,
    endpoint: '',
    bucket: '',
    prefix: '',
    key_id: '',
    has_app_key: false,
    retention: 0,
    weekday: 0,
    hour: 0,
  })
  const hasAppKey = ref(false)
  const encryptionAvailable = ref(true)
  const runs = ref<BackupOverview['runs']>([])
  const nextRunAt = ref<string | null>(null)
  const status = ref<BackupOverview['status']>({ running: false, phase: 'idle', progress: 0 })

  // While a restore file is uploaded, the server knows nothing yet.
  const uploadProgress = ref<number | null>(null)
  const restoreSource = ref<RestoreSource>('remote')

  // Remote backups are fetched on demand; the view decides when to refresh.
  const remote = ref<RemoteList>({ backups: [], loading: false, error: '' })

  let pollTimer: ReturnType<typeof setTimeout> | null = null
  let stopped = false

  const isConfigured = computed(
    () => !!settings.value.endpoint && !!settings.value.bucket && !!settings.value.key_id && hasAppKey.value,
  )

  // A restore in progress on the server was started from a remote backup or an uploaded file.
  const displayStatus = computed(() =>
    uploadProgress.value !== null
      ? { running: true, operation: 'restore' as const, phase: 'transfer' as const, progress: uploadProgress.value }
      : status.value,
  )

  const lastRun = computed(() => runs.value.find((r) => r.status !== 'running'))

  function applyOverview(data: BackupOverview) {
    const s = data.settings
    settings.value = {
      enabled: s.enabled,
      endpoint: s.endpoint,
      bucket: s.bucket,
      prefix: s.prefix,
      key_id: s.key_id,
      has_app_key: s.has_app_key,
      retention: s.retention,
      weekday: s.weekday,
      hour: s.hour,
    }
    hasAppKey.value = s.has_app_key
    encryptionAvailable.value = data.encryption_available
    runs.value = data.runs ?? []
    nextRunAt.value = data.next_run_at
    status.value = data.status
    if (data.status.running && data.status.operation === 'restore') {
      restoreSource.value = data.status.phase === 'download' ? 'remote' : 'file'
    }
  }

  /** The settings to send; `appKey` empty keeps the stored key. */
  function settingsInput(appKey = '') {
    return { ...settings.value, retention: Number(settings.value.retention), app_key: appKey }
  }

  async function load() {
    applyOverview(await api.backup.getOverview())
  }

  async function saveSettings(appKey = '') {
    applyOverview(await api.backup.updateSettings(settingsInput(appKey)))
  }

  async function loadRemote(): Promise<RemoteBackup[]> {
    remote.value = { ...remote.value, loading: true, error: '' }
    try {
      const backups = await api.backup.getRemote()
      remote.value = { backups, loading: false, error: '' }
      return backups
    } catch (error) {
      remote.value = { backups: [], loading: false, error: error instanceof Error ? error.message : 'Fehler' }
      throw error
    }
  }

  async function testConnection(appKey = ''): Promise<string> {
    return api.backup.testConnection(settingsInput(appKey))
  }

  async function startBackup() {
    await api.backup.run()
    status.value = { running: true, phase: 'dump', progress: 0 }
  }

  async function startRestore(target: RestoreTarget): Promise<BackupOverview['status']> {
    if (target.kind === 'remote') {
      const started = await api.backup.restoreRemote(target.key)
      status.value = started
      return started
    }
    uploadProgress.value = 0
    try {
      const started = await api.backup.restoreUpload(target.file, (progress) => {
        uploadProgress.value = progress
      })
      status.value = started
      return started
    } finally {
      uploadProgress.value = null
    }
  }

  function schedulePoll() {
    stopPolling()
    if (stopped) return
    pollTimer = setTimeout(() => {
      pollTimer = null
      void followStatus()
    }, POLL_INTERVAL_MS)
  }

  function stopPolling() {
    if (pollTimer) clearTimeout(pollTimer)
    pollTimer = null
  }

  /**
   * Follows the current run: fetches the status and, while it runs, polls
   * until it finishes. Resolves with what happened; a transient error keeps
   * polling. Call again after starting a new run.
   */
  async function followStatus(): Promise<FollowOutcome | null> {
    const operation = status.value.operation
    try {
      status.value = await api.backup.getStatus()
      if (status.value.running) {
        schedulePoll()
        return null
      }
      applyOverview(await api.backup.getOverview())
    } catch {
      // Transient error (e.g. network): keep trying.
      schedulePoll()
      return null
    }
    if (operation === 'restore') {
      const result = status.value.last_restore
      return result ? { kind: 'restore', result } : null
    }
    const run = runs.value[0]
    if (!run) return null
    return { kind: 'backup', status: run.status === 'success' ? 'success' : 'failed', run }
  }

  /** Stops following the current run. Call when leaving the view. */
  function stopFollowing() {
    stopped = true
    stopPolling()
  }

  onScopeDispose(stopFollowing)

  return {
    settings,
    hasAppKey,
    encryptionAvailable,
    runs,
    nextRunAt,
    status,
    displayStatus,
    uploadProgress,
    restoreSource,
    isConfigured,
    lastRun,
    load,
    remote,
    loadRemote,
    saveSettings,
    testConnection,
    startBackup,
    startRestore,
    followStatus,
    stopFollowing,
  }
})