import http from './http'

export type BackupPhase =
  | 'idle'
  | 'dump'
  | 'archive'
  | 'upload'
  | 'cleanup'
  | 'transfer'
  | 'download'
  | 'extract'
  | 'database'
  | 'files'

export type BackupOperation = 'backup' | 'restore'

export interface BackupSettings {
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

/** The settings as sent to the server. An empty `app_key` keeps the stored key. */
export interface BackupSettingsInput extends BackupSettings {
  app_key: string
}

export interface BackupRun {
  id: number
  trigger: string
  status: string
  started_at: string
  finished_at?: string
  object_key?: string
  size_bytes?: number
  error?: string
}

export interface RestoreResult {
  source: string
  finished_at: string
  error?: string
}

export interface BackupStatus {
  running: boolean
  operation?: BackupOperation
  phase: BackupPhase
  progress: number
  run_id?: number
  started_at?: string
  last_restore?: RestoreResult
}

export interface RemoteBackup {
  key: string
  size: number
  last_modified: string
}

export interface BackupOverview {
  settings: BackupSettings
  runs: BackupRun[]
  next_run_at: string | null
  encryption_available: boolean
  status: BackupStatus
}

export const backup = {
  async getOverview(): Promise<BackupOverview> {
    const { data } = await http.get<BackupOverview>('/admin/backup')
    return data
  },

  async updateSettings(settings: BackupSettingsInput): Promise<BackupOverview> {
    const { data } = await http.put<BackupOverview>('/admin/backup/settings', settings)
    return data
  },

  /** Tests the given settings and returns the server's confirmation message. */
  async testConnection(settings: BackupSettingsInput): Promise<string> {
    const { data } = await http.post<{ message: string }>('/admin/backup/test', settings)
    return data.message
  },

  async run(): Promise<void> {
    await http.post('/admin/backup/run', {})
  },

  async getStatus(): Promise<BackupStatus> {
    const { data } = await http.get<BackupStatus>('/admin/backup/status')
    return data
  },

  async getRemote(): Promise<RemoteBackup[]> {
    const { data } = await http.get<RemoteBackup[]>('/admin/backup/remote')
    return data ?? []
  },

  async restoreRemote(key: string): Promise<BackupStatus> {
    const { data } = await http.post<BackupStatus>('/admin/backup/restore', { key })
    return data
  },

  async restoreUpload(file: File, onProgress: (progress: number) => void): Promise<BackupStatus> {
    const form = new FormData()
    form.append('file', file)
    const { data } = await http.post<BackupStatus>('/admin/backup/restore/upload', form, {
      onUploadProgress: (e) => onProgress(e.total ? e.loaded / e.total : 0),
    })
    return data
  },
}