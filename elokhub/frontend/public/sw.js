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
    tag: data.tag || 'elokhub-push',
    renotify: true,
    data: {
      url: data.url || '/',
    },
  }

  event.waitUntil(self.registration.showNotification(data.title, options))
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
