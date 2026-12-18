import axios from 'axios'
import { ApiError, toApiError } from './errors'

/** Public base URL of the API. */
export const API_BASE_URL = import.meta.env.VITE_API_URL || '/api'

// Authentication is an HttpOnly session cookie, which the browser sends on its own.
const http = axios.create({ baseURL: API_BASE_URL })

interface HttpConfig {
  /** Called when a request is answered with 401 (not logged in, or the session expired). */
  onUnauthorized: () => void
}

/** Must be called once during app startup. */
export function configureHttp(config: HttpConfig) {
  http.interceptors.response.use(
    (response) => response,
    (error: unknown) => {
      if (axios.isAxiosError(error)) {
        if (error.response?.status === 401) config.onUnauthorized()
        return Promise.reject(toApiError(error, 'Anfrage fehlgeschlagen.'))
      }
      return Promise.reject(new ApiError(error as never, 'Anfrage fehlgeschlagen.'))
    },
  )
}

export default http
