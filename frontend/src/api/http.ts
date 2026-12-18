import axios from 'axios'
import type { InternalAxiosRequestConfig } from 'axios'
import { ApiError, toApiError } from './errors'

/** Public base URL of the API. */
export const API_BASE_URL = import.meta.env.VITE_API_URL || '/api'

const http = axios.create({ baseURL: API_BASE_URL })

interface HttpConfig {
  getToken: () => string
  /** Called when an authenticated request is answered with 401 (expired or invalid token). */
  onUnauthorized: () => void
}

let config: HttpConfig | null = null

/** Must be called once during app startup. */
export function configureHttp(config_: HttpConfig) {
  config = config_

  http.interceptors.request.use((request: InternalAxiosRequestConfig) => {
    const token = config?.getToken()
    if (token) request.headers.set('Authorization', `Bearer ${token}`)
    return request
  })

  http.interceptors.response.use(
    (response) => response,
    (error: unknown) => {
      if (axios.isAxiosError(error)) {
        const status = error.response?.status
        const wasAuthenticated = !!error.config?.headers?.hasHeader('Authorization')
        if (status === 401 && wasAuthenticated) config?.onUnauthorized()
        return Promise.reject(toApiError(error, 'Anfrage fehlgeschlagen.'))
      }
      return Promise.reject(new ApiError(error as never, 'Anfrage fehlgeschlagen.'))
    },
  )
}

export default http