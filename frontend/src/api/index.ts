import { auth } from './auth'
import { avatar } from './avatar'
import { members } from './members'
import { invites } from './invites'
import { events } from './events'
import { galleries } from './galleries'
import { tastings } from './tastings'
import { rules } from './rules'
import { notifications } from './notifications'
import { backup } from './backup'

/** All API endpoints grouped by domain, e.g. `api.galleries.getAll()`. */
export const api = {
  auth,
  avatar,
  members,
  invites,
  events,
  galleries,
  tastings,
  rules,
  notifications,
  backup,
}

// Only for app startup (main.ts); controllers use the API, never HTTP directly.
export { configureHttp } from './http'
export { avatarUrl } from './avatar'
export { ApiError, errorMessage } from './errors'

export type { User, AuthSession, Profile } from './auth'
export type { Member } from './members'
export type { Invite } from './invites'
export type { EventDetail, EventResponse, EventStatus, EventInput } from './events'
export type { Gallery, GalleryInput, GalleryMetadata } from './galleries'
export type {
  TastingDetail,
  TastingEntry,
  Item,
  Vote,
  Participant,
} from './tastings'
export type { Rules } from './rules'
export type { NotificationPreferences } from './notifications'
export type {
  BackupOverview,
  BackupSettings,
  BackupSettingsInput,
  BackupRun,
  BackupStatus,
  BackupPhase,
  BackupOperation,
  RemoteBackup,
  RestoreResult,
} from './backup'