import http, { API_BASE_URL } from './http'
import type { User } from './auth'

/** Public URL of an avatar file name as returned by the API. */
export function avatarUrl(name: string | null | undefined): string | undefined {
  return name ? `${API_BASE_URL}/avatars/${name}` : undefined
}

export const avatar = {
  async upload(blob: Blob): Promise<User> {
    const form = new FormData()
    form.append('avatar', blob, 'avatar.jpg')
    const { data } = await http.post<User>('/auth/me/avatar', form)
    return data
  },

  async remove(): Promise<User> {
    const { data } = await http.delete<User>('/auth/me/avatar')
    return data
  },
}