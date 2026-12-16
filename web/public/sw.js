// Service worker: shows the "rate your bike" reminder and opens the report page.
const TEXT = {
  en: (id) => ({ title: 'How was your bike?', body: `Tap to rate bike #${id}` }),
  es: (id) => ({ title: '¿Qué tal la bici?', body: `Toca para valorar la bici #${id}` }),
  ca: (id) => ({ title: 'Com ha anat la bici?', body: `Toca per valorar la bici #${id}` }),
}

// Only ever open our own report pages, whatever the payload says.
function safeUrl(u) {
  return typeof u === 'string' && /^\/report\/[A-Za-z0-9-]{1,32}\?t=[^\s]{1,200}$/.test(u) ? u : '/'
}

self.addEventListener('install', () => self.skipWaiting())
self.addEventListener('activate', (e) => e.waitUntil(self.clients.claim()))

// Pass-through fetch handler: no caching, but keeps the app installable.
self.addEventListener('fetch', () => {})

self.addEventListener('push', (event) => {
  let data = {}
  try {
    data = event.data.json()
  } catch {
    /* fall through with defaults */
  }
  const lang = (self.navigator.language || 'en').slice(0, 2)
  const { title, body } = (TEXT[lang] || TEXT.en)(String(data.bike_id ?? '').slice(0, 32))
  event.waitUntil(
    self.registration.showNotification(title, {
      body,
      icon: '/icon-192.png',
      badge: '/icon-192.png',
      tag: 'report-' + data.bike_id,
      data: { url: safeUrl(data.url) },
    }),
  )
})

self.addEventListener('notificationclick', (event) => {
  event.notification.close()
  const url = event.notification.data?.url || '/'
  event.waitUntil(
    (async () => {
      const all = await self.clients.matchAll({ type: 'window', includeUncontrolled: true })
      for (const c of all) {
        if (new URL(c.url).origin === self.location.origin && 'focus' in c) {
          await c.focus()
          if ('navigate' in c) return c.navigate(url)
        }
      }
      return self.clients.openWindow(url)
    })(),
  )
})
