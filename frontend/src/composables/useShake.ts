import { ref, onBeforeUnmount } from 'vue'

// Acceleration (without gravity, m/s²) that counts as one violent jolt.
const JOLT_THRESHOLD = 18
// Jolts needed before it counts as shaking, so bumping the phone does nothing.
const JOLTS_TO_START = 3
// Quiet time after the last jolt before the shake is considered over.
const SETTLE_MS = 500

type PermissionResult = 'granted' | 'denied' | 'unsupported'

// iOS 13+ only exposes motion data after an explicit permission request.
type DeviceMotionEventIOS = typeof DeviceMotionEvent & {
  requestPermission?: () => Promise<'granted' | 'denied'>
}

/**
 * Detects violent shaking via the accelerometer.
 * `shaking` is true while the phone is being shaken; `onShakeEnd` fires once it settles.
 */
export function useShake(onShakeEnd: () => void) {
  const shaking = ref(false)
  const listening = ref(false)

  let jolts = 0
  let lastJolt = 0
  let settleTimer: ReturnType<typeof setTimeout> | undefined

  function handleMotion(e: DeviceMotionEvent) {
    let x: number, y: number, z: number
    if (e.acceleration?.x != null) {
      x = e.acceleration.x
      y = e.acceleration.y ?? 0
      z = e.acceleration.z ?? 0
    } else if (e.accelerationIncludingGravity?.x != null) {
      x = e.accelerationIncludingGravity.x
      y = e.accelerationIncludingGravity.y ?? 0
      z = (e.accelerationIncludingGravity.z ?? 0) - 9.81
    } else {
      return
    }
    if (Math.hypot(x, y, z) < JOLT_THRESHOLD) return

    const now = Date.now()
    if (now - lastJolt > SETTLE_MS) jolts = 0
    lastJolt = now
    jolts++

    if (jolts >= JOLTS_TO_START) shaking.value = true
    if (!shaking.value) return

    clearTimeout(settleTimer)
    settleTimer = setTimeout(() => {
      shaking.value = false
      jolts = 0
      onShakeEnd()
    }, SETTLE_MS)
  }

  /** Must be called from a user gesture (tap) so iOS can show its permission prompt. */
  async function start(): Promise<PermissionResult> {
    if (!('DeviceMotionEvent' in window)) return 'unsupported'
    const DME = DeviceMotionEvent as DeviceMotionEventIOS
    if (typeof DME.requestPermission === 'function') {
      try {
        if ((await DME.requestPermission()) !== 'granted') return 'denied'
      } catch {
        return 'denied'
      }
    }
    window.addEventListener('devicemotion', handleMotion)
    listening.value = true
    return 'granted'
  }

  function stop() {
    window.removeEventListener('devicemotion', handleMotion)
    clearTimeout(settleTimer)
    listening.value = false
    shaking.value = false
  }

  onBeforeUnmount(stop)

  return { shaking, listening, start, stop }
}
