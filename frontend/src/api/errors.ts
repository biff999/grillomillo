import type { AxiosError } from 'axios'

/**
 * Normalized error for every failed API call.
 * `serverMessage` is the `error` field of the backend's JSON error body.
 */
export class ApiError extends Error {
  readonly status?: number
  readonly serverMessage?: string

  constructor(error: AxiosError, fallback: string) {
    const serverMessage = (error.response?.data as { error?: unknown } | undefined)?.error
    super(typeof serverMessage === 'string' && serverMessage ? serverMessage : fallback)
    this.name = 'ApiError'
    this.status = error.response?.status
    this.serverMessage = typeof serverMessage === 'string' && serverMessage ? serverMessage : undefined
  }
}

export function toApiError(error: unknown, fallback: string): ApiError {
  if (error instanceof ApiError) return error
  return new ApiError(error as AxiosError, fallback)
}

/** The message to show to the user: the server's message or `fallback`. */
export function errorMessage(error: unknown, fallback: string): string {
  return toApiError(error, fallback).message
}