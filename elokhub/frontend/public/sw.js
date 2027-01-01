self.addEventListener('install', () => {
  self.skipWaiting()
})

self.addEventListener('activate', (event) => {
  event.waitUntil(self.clients.claim())
})

self.addEventListener('push', (event) => {
  let data = {
    title: 'Panggilan Elok 2027',
    body: 'Ada pemberitahuan baru dari Panitia.',
    url: '/',
    urgent: true,
    tag: 'elokhub-push',
  }

  try {
    if (event.data) {
      const parsed = event.data.json()
      data = { ...data, ...parsed }
    }
  } catch {
    try {
      const text = event.data ? event.data.text() : ''
      if (text) data.body = text
    } catch {
      // ignore fallback parse error
    }
  }

  const options = {
    body: data.body,
    icon: '/apple-touch-icon.png',
    badge: '/favicon.png',
    vibrate: data.urgent ? [260, 120, 260, 120, 380] : [200, 100, 200],
    requireInteraction: Boolean(data.urgent),
    silent: false,
    timestamp: Date.now(),
    tag: data.tag || 'elokhub-push',
    renotify: true,
    data: {
      url: data.url || '/',
    },
  }

  event.waitUntil(self.registration.showNotification(data.title, options))
})

// Auto-resubscribe if the browser rotates the push subscription in the background
self.addEventListener('pushsubscriptionchange', (event) => {
  event.waitUntil(
    (async () => {
      try {
        const res = await fetch('/api/public/push/vapid-key')
        if (!res.ok) return
        const json = await res.json()
        const pubKey = json && json.data && json.data.public_key
        if (!pubKey) return
        const padding = '='.repeat((4 - (pubKey.length % 4)) % 4)
        const b64 = (pubKey + padding).replace(/-/g, '+').replace(/_/g, '/')
        const raw = atob(b64)
        const keyBytes = new Uint8Array(raw.length)
        for (let i = 0; i < raw.length; i++) keyBytes[i] = raw.charCodeAt(i)

        const newSub = await self.registration.pushManager.subscribe({
          userVisibleOnly: true,
          applicationServerKey: keyBytes,
        })
        const subJson = newSub.toJSON()
        if (!subJson.endpoint || !subJson.keys) return
        await fetch('/api/public/push/subscribe', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({
            endpoint: subJson.endpoint,
            keys: { p256dh: subJson.keys.p256dh, auth: subJson.keys.auth },
          }),
        })
      } catch {
        // will retry on next page load
      }
    })()
  )
})

self.addEventListener('notificationclick', (event) => {
  event.notification.close()
  const targetUrl = (event.notification.data && event.notification.data.url) || '/'

  event.waitUntil(
    self.clients.matchAll({ type: 'window', includeUncontrolled: true }).then((clientList) => {
      for (const client of clientList) {
        if ('focus' in client) {
          client.focus()
          if ('navigate' in client && targetUrl && !client.url.endsWith(targetUrl)) {
            return client.navigate(targetUrl).catch(() => client)
          }
          return client
        }
      }
      if (self.clients.openWindow) {
        return self.clients.openWindow(targetUrl)
      }
    })
  )
})
