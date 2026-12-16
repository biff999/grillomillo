import axios from 'axios'

export const api = axios.create({
  baseURL: import.meta.env.VITE_API_URL || `http://${window.location.hostname}:8080/api`,
})

/** Public URL of an avatar file name as returned by the API (`avatar`, `user_avatar`). */
export function avatarUrl(name: string | null | undefined): string | undefined {
  return name ? `${api.defaults.baseURL}/avatars/${name}` : undefined
}
