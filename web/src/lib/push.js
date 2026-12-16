import { deviceId } from './device.js'

// What the invite should show on this device:
//   unsupported  - no push here (or the server has push off): rely on the in-app reminder
//   install-ios  - iPhone/iPad in a Safari tab: push only works once added to the home screen
//   denied       - the user blocked notifications
//   granted      - permission already given: reminders can be scheduled silently
//   prompt       - ask the user
export function pushState() {
  const ua = navigator.userAgent
  const ios = /iPad|iPhone|iPod/.test(ua) || (navigator.platform === 'MacIntel' && navigator.maxTouchPoints > 1)
  const standalone = matchMedia('(display-mode: standalone)').matches || navigator.standalone === true
  if (ios && !standalone) return 'install-ios'
  if (!('serviceWorker' in navigator) || !('PushManager' in window) || !('Notification' in window)) return 'unsupported'
  if (Notification.permission === 'denied') return 'denied'
  return Notification.permission === 'granted' ? 'granted' : 'prompt'
}

let keyPromise
// null when the server has push disabled.
export function serverKey() {
  keyPromise ??= fetch('/api/vapid-public-key')
    .then((r) => (r.ok ? r.json().then((j) => j.key) : null))
    .catch(() => (keyPromise = undefined, null))
  return keyPromise
}

function keyBytes(b64url) {
  const pad = '='.repeat((4 - (b64url.length % 4)) % 4)
  const raw = atob((b64url + pad).replace(/-/g, '+').replace(/_/g, '/'))
  return Uint8Array.from(raw, (c) => c.charCodeAt(0))
}

// Must be called from a click handler the first time (permission prompt).
// Resolves with the scheduled time (unix seconds); throws if it didn't work.
export async function scheduleReminder(scanToken) {
  const key = await serverKey()
  if (!key) throw new Error('push disabled on server')
  if (Notification.permission !== 'granted' && (await Notification.requestPermission()) !== 'granted') {
    throw Object.assign(new Error('permission not granted'), { denied: true })
  }
  await navigator.serviceWorker.register('/sw.js')
  const reg = await navigator.serviceWorker.ready
  const sub =
    (await reg.pushManager.getSubscription()) ??
    (await reg.pushManager.subscribe({ userVisibleOnly: true, applicationServerKey: keyBytes(key) }))

  const res = await fetch('/api/push/subscribe', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ subscription: sub.toJSON(), scan_token: scanToken, device_id: deviceId() }),
  })
  if (!res.ok) throw new Error('subscribe failed: ' + res.status)
  return (await res.json()).due_at
}
