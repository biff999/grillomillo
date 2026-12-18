import http from './http'

export interface NotificationPreferences {
  event_reminders: boolean
  birthday_reminders: boolean
}

export const notifications = {
  async getPreferences(): Promise<NotificationPreferences> {
    const { data } = await http.get<NotificationPreferences>('/notifications/preferences')
    return data
  },

  async updatePreferences(preferences: NotificationPreferences): Promise<NotificationPreferences> {
    const { data } = await http.put<NotificationPreferences>('/notifications/preferences', preferences)
    return data
  },
}