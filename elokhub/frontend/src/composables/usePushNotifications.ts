import { ref } from 'vue'
import { apiRequest } from '../api/client'

export type PushPermissionState = 'default' | 'granted' | 'denied' | 'unsupported'

const isSupported = ref(false)
const isIOS = ref(false)
const isStandalone = ref(false)
const isSecureCtx = ref(true)
const permission = ref<PushPermissionState>('default')
const isSubscribed = ref(false)
const enabling = ref(false)
const lastError = ref('')

let initialized = false

function urlBase64ToUint8Array(base64String: string): Uint8Array {
  const padding = '='.repeat((4 - (base64String.length % 4)) % 4)
  const base64 = (base64String + padding).replace(/-/g, '+').replace(/_/g, '/')
  const rawData = window.atob(base64)
  const outputArray = new Uint8Array(rawData.length)
  for (let i = 0; i < rawData.length; ++i) {
    outputArray[i] = rawData.charCodeAt(i)
  }
  return outputArray
}

function detectEnvironment() {
  if (typeof window === 'undefined') return
  const ua = navigator.userAgent || ''
  isIOS.value = /iPad|iPhone|iPod/i.test(ua) && !(window as any).MSStream
  isStandalone.value =
    window.matchMedia?.('(display-mode: standalone)')?.matches === true ||
    (navigator as any).standalone === true
  isSecureCtx.value =
    window.isSecureContext ||
    window.location.hostname === 'localhost' ||
    window.location.hostname === '127.0.0.1'

  isSupported.value =
    'serviceWorker' in navigator && 'PushManager' in window && 'Notification' in window

  if (!isSupported.value) {
    permission.value = 'unsupported'
  } else {
    permission.value = Notification.permission as PushPermissionState
  }
}

async function syncSubscriptionWithServer(sub: PushSubscription, qrToken?: string) {
  const json = sub.toJSON()
  if (!json.endpoint || !json.keys?.p256dh || !json.keys?.auth) return
  await apiRequest('/api/public/push/subscribe', {
    method: 'POST',
    body: JSON.stringify({
      endpoint: json.endpoint,
      keys: {
        p256dh: json.keys.p256dh,
        auth: json.keys.auth,
      },
      qr_token: qrToken || '',
    }),
  })
}

export function playAlertChime(urgent = true) {
  if (typeof navigator !== 'undefined' && typeof navigator.vibrate === 'function') {
    try {
      navigator.vibrate(urgent ? [260, 110, 260, 110, 320] : [180, 90, 180])
    } catch {
      // ignore vibration errors
    }
  }
  if (typeof window === 'undefined') return
  try {
    const AudioCtx = window.AudioContext || (window as any).webkitAudioContext
    if (!AudioCtx) return
    const ctx = new AudioCtx()
    const notes = urgent ? [880, 1174.66, 880, 1318.51] : [783.99, 1046.5]
    notes.forEach((freq, idx) => {
      const osc = ctx.createOscillator()
      const gain = ctx.createGain()
      osc.type = 'triangle'
      osc.frequency.value = freq
      const startAt = ctx.currentTime + idx * 0.14
      gain.gain.setValueAtTime(0.001, startAt)
      gain.gain.exponentialRampToValueAtTime(0.24, startAt + 0.025)
      gain.gain.exponentialRampToValueAtTime(0.001, startAt + 0.22)
      osc.connect(gain)
      gain.connect(ctx.destination)
      osc.start(startAt)
      osc.stop(startAt + 0.24)
    })
    window.setTimeout(() => {
      ctx.close().catch(() => {})
    }, 1200)
  } catch {
    // autoplay might be blocked until user gesture; visual modal still shows
  }
}

function uint8ArraysEqual(a: Uint8Array, b: Uint8Array): boolean {
  if (a.length !== b.length) return false
  for (let i = 0; i < a.length; i++) {
    if (a[i] !== b[i]) return false
  }
  return true
}

async function fetchServerVapidKey(): Promise<Uint8Array> {
  const keyRes = await apiRequest<{ public_key: string }>('/api/public/push/vapid-key')
  return urlBase64ToUint8Array(keyRes.data.public_key)
}

async function ensureActiveSubscription(reg: ServiceWorkerRegistration, qrToken?: string): Promise<PushSubscription> {
  const serverKey = await fetchServerVapidKey()
  let sub = await reg.pushManager.getSubscription()

  // If an existing subscription uses a different VAPID public key, recreate it cleanly
  if (sub && sub.options?.applicationServerKey) {
    const existingKey = new Uint8Array(sub.options.applicationServerKey)
    if (!uint8ArraysEqual(existingKey, serverKey)) {
      try {
        await sub.unsubscribe()
      } catch {
        // ignore unsubscribe error
      }
      sub = null
    }
  }

  if (!sub) {
    sub = await reg.pushManager.subscribe({
      userVisibleOnly: true,
      applicationServerKey: serverKey as BufferSource,
    })
  }

  await syncSubscriptionWithServer(sub, qrToken)
  isSubscribed.value = true
  return sub
}

export function usePushNotifications() {
  if (!initialized) {
    detectEnvironment()
    initialized = true
  }

  async function initAndSync(qrToken?: string) {
    detectEnvironment()
    if (!isSupported.value || !isSecureCtx.value) return
    try {
      const reg = await navigator.serviceWorker.register('/sw.js', { scope: '/' })
      await navigator.serviceWorker.ready
      const existing = await reg.pushManager.getSubscription()
      if (existing) {
        // Verify VAPID key match & keep server record fresh
        await ensureActiveSubscription(reg, qrToken)
      } else if (Notification.permission === 'granted') {
        // Permission was already granted in browser — automatically create background push subscription
        await ensureActiveSubscription(reg, qrToken)
      } else {
        isSubscribed.value = false
      }
    } catch {
      isSubscribed.value = false
    }
  }

  async function enablePush(qrToken?: string): Promise<boolean> {
    detectEnvironment()
    lastError.value = ''

    if (!isSecureCtx.value) {
      lastError.value = 'Web Push memerlukan koneksi HTTPS (atau localhost). Alarm dalam web tetap aktif.'
      return false
    }
    if (isIOS.value && !isStandalone.value) {
      lastError.value = 'Di iPhone, tekan Bagikan (Share) -> Tambah ke Layar Utama dulu agar notifikasi HP bisa aktif.'
      return false
    }
    if (!isSupported.value) {
      lastError.value = 'Browser ini belum mendukung Web Push. Alarm langsung dalam web tetap aktif.'
      return false
    }

    enabling.value = true
    try {
      const perm = await Notification.requestPermission()
      permission.value = perm as PushPermissionState
      if (perm !== 'granted') {
        lastError.value =
          perm === 'denied'
            ? 'Izin notifikasi diblokir di browser. Aktifkan di pengaturan situs untuk menerima notif layar kunci.'
            : 'Izin notifikasi belum disetujui.'
        return false
      }

      const reg = await navigator.serviceWorker.register('/sw.js', { scope: '/' })
      await navigator.serviceWorker.ready
      await ensureActiveSubscription(reg, qrToken)
      return true
    } catch (e: any) {
      lastError.value = e?.message || 'Gagal mengaktifkan notifikasi push'
      return false
    } finally {
      enabling.value = false
    }
  }

  return {
    isSupported,
    isIOS,
    isStandalone,
    isSecureCtx,
    permission,
    isSubscribed,
    enabling,
    lastError,
    initAndSync,
    enablePush,
  }
}
