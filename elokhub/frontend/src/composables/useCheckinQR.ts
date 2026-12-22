import { ref, computed, onMounted, onUnmounted } from 'vue'
import QRCode from 'qrcode'
import { apiRequest } from '../api/client'
import { useAdminStore } from '../stores/admin'
import type { CheckinQRState } from '../types/elok'

/**
 * Committee side of the dynamic attendance QR. Fetches the current code,
 * renders it as a QR image, counts down to the next rotation and fetches the
 * new code by itself when the window ends.
 */
export function useCheckinQR(qrWidth = 480) {
  const adminStore = useAdminStore()
  const state = ref<CheckinQRState | null>(null)
  const qrDataUrl = ref('')
  const loading = ref(false)
  const rotating = ref(false)
  const error = ref('')
  const nowMs = ref(Date.now())

  // Difference between the server clock and this device's clock.
  let clockOffsetMs = 0
  let tickTimer: ReturnType<typeof setInterval> | null = null
  let refreshTimer: ReturnType<typeof setTimeout> | null = null

  const checkinURL = computed(() => (state.value ? `${window.location.origin}${state.value.checkin_path}` : ''))

  const remainingSec = computed(() => {
    if (!state.value) return 0
    return Math.max(0, Math.ceil((state.value.expires_at_ms - (nowMs.value + clockOffsetMs)) / 1000))
  })

  const remainingLabel = computed(() => {
    const s = remainingSec.value
    const m = Math.floor(s / 60)
    return `${m}:${String(s % 60).padStart(2, '0')}`
  })

  async function apply(next: CheckinQRState) {
    clockOffsetMs = next.server_now_ms - Date.now()
    state.value = next
    qrDataUrl.value = await QRCode.toDataURL(`${window.location.origin}${next.checkin_path}`, {
      width: qrWidth,
      margin: 2,
      errorCorrectionLevel: 'M',
      color: { dark: '#2B0942', light: '#FFFFFF' },
    })
    scheduleRefresh()
  }

  function scheduleRefresh() {
    if (refreshTimer) clearTimeout(refreshTimer)
    if (!state.value) return
    // Fetch the next code just after the current window ends.
    const waitMs = Math.max(1000, state.value.expires_at_ms - (Date.now() + clockOffsetMs) + 1500)
    refreshTimer = setTimeout(() => {
      fetchCode().catch(() => {})
    }, waitMs)
  }

  async function fetchCode() {
    loading.value = true
    error.value = ''
    try {
      const res = await apiRequest<CheckinQRState>('/api/admin/checkin-qr', {}, adminStore.token)
      await apply(res.data)
    } catch (e: any) {
      error.value = e?.message || 'Gagal memuat QR absen'
      // Retry so an unattended screen recovers from a network blip.
      if (refreshTimer) clearTimeout(refreshTimer)
      refreshTimer = setTimeout(() => fetchCode().catch(() => {}), 10000)
    } finally {
      loading.value = false
    }
  }

  async function rotateNow() {
    rotating.value = true
    error.value = ''
    try {
      const res = await apiRequest<CheckinQRState>('/api/admin/checkin-qr/rotate', { method: 'POST' }, adminStore.token)
      await apply(res.data)
      return res.message
    } catch (e: any) {
      error.value = e?.message || 'Gagal mengganti QR'
      throw e
    } finally {
      rotating.value = false
    }
  }

  async function setRotateMinutes(minutes: number) {
    await adminStore.updateSettings({ checkin_qr_rotate_minutes: String(minutes) })
    await fetchCode()
  }

  onMounted(() => {
    fetchCode().catch(() => {})
    tickTimer = setInterval(() => {
      nowMs.value = Date.now()
    }, 1000)
  })

  onUnmounted(() => {
    if (tickTimer) clearInterval(tickTimer)
    if (refreshTimer) clearTimeout(refreshTimer)
  })

  return {
    state,
    qrDataUrl,
    checkinURL,
    loading,
    rotating,
    error,
    remainingSec,
    remainingLabel,
    fetchCode,
    rotateNow,
    setRotateMinutes,
  }
}
