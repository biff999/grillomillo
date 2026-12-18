import { ref } from 'vue'
import { api } from '@/api'
import type { NotificationPreferences as Preferences } from '@/api'
import { defineController } from './defineController'

export const useNotificationsController = defineController(() => {
  const preferences = ref<Preferences>({ event_reminders: true, birthday_reminders: true })

  /** Loads the preferences. On failure the defaults are kept. */
  async function load() {
    const loaded = await api.notifications.getPreferences()
    preferences.value = loaded
  }

  async function save(next: Preferences) {
    preferences.value = await api.notifications.updatePreferences(next)
  }

  return { preferences, load, save }
})