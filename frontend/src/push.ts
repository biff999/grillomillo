import { api } from '@/api'

// Web Push for this device. Subscriptions belong to the browser, not the account,
// so everything here is per device; the backend links them to the logged-in member.

export type PushSupport =
  | 'supported'
  | 'ios-install' // iPhone/iPad: only works after "Zum Home-Bildschirm" and opening from there
  | 'unsupported'

function authHeaders(token: string) {
  return { headers: { Authorization: `Bearer ${token}` } }
}

function isIos(): boolean {
  return (
    /iPad|iPhone|iPod/.test(navigator.userAgent) ||
    (navigator.platform === 'MacIntel' && navigator.maxTouchPoints > 1)
  )
}

function isStandalone(): boolean {
  return (
    window.matchMedia('(display-mode: standalone)').matches ||
    (navigator as Navigator & { standalone?: boolean }).standalone === true
  )
}

export function pushSupport(): PushSupport {
  const apis = 'serviceWorker' in navigator && 'PushManager' in window && 'Notification' in window
  if (isIos() && !isStandalone()) return 'ios-install'
  return apis ? 'supported' : 'unsupported'
}

// The service worker only exists in production builds, so don't wait forever in dev.
async function getRegistration(): Promise<ServiceWorkerRegistration | undefined> {
  if (!('serviceWorker' in navigator)) return undefined
  const existing = await navigator.serviceWorker.getRegistration()
  if (existing) return existing
  return Promise.race([
    navigator.serviceWorker.ready,
    new Promise<undefined>((resolve) => setTimeout(() => resolve(undefined), 3000)),
  ])
}

export async function getSubscription(): Promise<PushSubscription | null> {
  if (pushSupport() !== 'supported') return null
  // No waiting here: without a registered service worker there is no subscription either.
  const registration = await navigator.serviceWorker.getRegistration()
  return (await registration?.pushManager.getSubscription()) ?? null
}

export interface PushConfig {
  enabled: boolean
  public_key: string
}

export async function fetchPushConfig(token: string): Promise<PushConfig> {
  const { data } = await api.get<PushConfig>('/push/config', authHeaders(token))
  return data
}

function base64UrlToBytes(value: string): Uint8Array<ArrayBuffer> {
  const base64 = (value + '='.repeat((4 - (value.length % 4)) % 4)).replace(/-/g, '+').replace(/_/g, '/')
  const raw = atob(base64)
  const bytes = new Uint8Array(new ArrayBuffer(raw.length))
  for (let i = 0; i < raw.length; i++) bytes[i] = raw.charCodeAt(i)
  return bytes
}

async function saveSubscription(token: string, subscription: PushSubscription) {
  await api.post('/push/subscriptions', subscription.toJSON(), authHeaders(token))
}

/**
 * Turns push on for this device. Must be called directly from a tap/click:
 * Safari only shows the permission prompt in response to a user action.
 */
export async function enablePush(token: string, publicKey: string): Promise<void> {
  // Ask first, before any other await, so the browser still sees the user action.
  const permission = await Notification.requestPermission()
  if (permission !== 'granted') throw new Error('permission-denied')

  const registration = await getRegistration()
  if (!registration) throw new Error('no-service-worker')

  let subscription = await registration.pushManager.getSubscription()
  if (!subscription) {
    subscription = await registration.pushManager.subscribe({
      userVisibleOnly: true,
      applicationServerKey: base64UrlToBytes(publicKey),
    })
  }
  await saveSubscription(token, subscription)
}

/** Turns push off for this device, in the browser and on the server. */
export async function disablePush(token: string): Promise<void> {
  const subscription = await getSubscription()
  if (!subscription) return
  try {
    await api.delete('/push/subscriptions', { ...authHeaders(token), data: { endpoint: subscription.endpoint } })
  } finally {
    // Unsubscribing invalidates the endpoint; if the DELETE failed the server drops it on the next send.
    await subscription.unsubscribe()
  }
}

/**
 * Re-sends an existing subscription after app start, so the server knows about it even if
 * it was lost or another member used this device before.
 */
export async function syncPushSubscription(token: string): Promise<void> {
  if (pushSupport() !== 'supported' || Notification.permission !== 'granted') return
  const subscription = await getSubscription()
  if (subscription) await saveSubscription(token, subscription)
}
