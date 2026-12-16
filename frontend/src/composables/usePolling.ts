import { onScopeDispose } from 'vue'
import { useSnackbar } from './useSnackbar'

export interface PollingOptions {
  /** Pause between the end of one poll and the start of the next. */
  intervalMs?: number
  /** Consecutive failures after which polling stops. */
  maxFailures?: number
  /** Shown once when polling stops after too many failures. */
  errorMessage: string
  /** While this returns true, polls are skipped (e.g. during a write request). */
  skip?: () => boolean
}

/**
 * Calls `fn` repeatedly while the page is visible. `fn` must throw on failure.
 * Polls never overlap: the next one is scheduled after the previous one finished.
 * After `maxFailures` failures in a row polling stops with one error message;
 * it resumes quietly when the tab becomes visible again.
 * Call `start()` to begin; polling stops automatically when the component unmounts.
 */
export function usePolling(fn: () => Promise<void>, options: PollingOptions) {
  const { intervalMs = 4000, maxFailures = 3, errorMessage, skip } = options
  const snackbar = useSnackbar()

  let active = false
  let failed = false
  let failures = 0
  let polling = false
  let timer: ReturnType<typeof setTimeout> | undefined

  function clearTimer() {
    clearTimeout(timer)
    timer = undefined
  }

  function schedule() {
    clearTimer()
    if (active && !failed && !document.hidden) timer = setTimeout(tick, intervalMs)
  }

  async function tick() {
    timer = undefined
    if (!active || failed || polling || document.hidden) return
    if (!skip?.()) {
      polling = true
      try {
        await fn()
        failures = 0
      } catch {
        failures++
        if (failures >= maxFailures) {
          failed = true
          snackbar.error(errorMessage)
        }
      } finally {
        polling = false
      }
    }
    schedule()
  }

  function onVisibilityChange() {
    if (!active) return
    if (document.hidden) {
      clearTimer()
    } else {
      // Back on the tab: resume, even after giving up, and refresh right away.
      failed = false
      failures = 0
      clearTimer()
      tick()
    }
  }

  function start() {
    if (active) return
    active = true
    failed = false
    failures = 0
    document.addEventListener('visibilitychange', onVisibilityChange)
    schedule()
  }

  function stop() {
    active = false
    clearTimer()
    document.removeEventListener('visibilitychange', onVisibilityChange)
  }

  onScopeDispose(stop)

  return { start, stop }
}
