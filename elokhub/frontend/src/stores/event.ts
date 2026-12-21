import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { apiRequest } from '../api/client'
import { useParticipantStore } from './participant'
import type { EventInfo, MaterialItem, PhotoItem, StageState, TimerState } from '../types/elok'

export const useEventStore = defineStore('event', () => {
  const info = ref<EventInfo | null>(null)
  const materials = ref<MaterialItem[]>([])
  const photos = ref<PhotoItem[]>([])
  const timer = ref<TimerState>({
    status: 'STOPPED',
    session_title: 'Annual Meeting Elok 2027',
    pic_label: '',
    duration_sec: 1200,
    remaining_sec: 1200,
    ends_at_unix_ms: 0,
    flash_cue_text: '',
    updated_at_ms: 0,
  })
  const stage = ref<StageState>({
    mode: 'WELCOME',
    launch_step: 3,
    custom_badge: 'ELOK 2027 XPANSION',
    custom_title: 'Selamat Datang di Annual Meeting 2027',
    custom_subtitle: 'Grand Launching · Company Vision · Strategic Direction',
    updated_at_ms: 0,
  })
  const sseConnected = ref(false)
  const latestPushAlert = ref<any>(null)
  let eventSource: EventSource | null = null
  let syncChannel: BroadcastChannel | null = null
  interface SSECallbacks {
    onQuizUpdated?: () => void
    onAttendanceUpdated?: () => void
    onWallUpdated?: () => void
    onSettingsUpdated?: () => void
    onStageUpdated?: () => void
    onTimerUpdated?: () => void
    onPPTUpdated?: () => void
    onAcaraChecklistUpdated?: () => void
    onVenueUpdated?: () => void
    onAudioUpdated?: () => void
    onAudioCue?: (payload: any) => void
    onWallSpotlight?: (payload: any) => void
  }
  let activeCallbacks: SSECallbacks = {}

  const activeRundownItem = computed(() => {
    return info.value?.rundown.find((r) => r.is_active) || null
  })

  function ensureSyncChannel() {
    if (typeof window === 'undefined' || !('BroadcastChannel' in window) || syncChannel) return
    syncChannel = new BroadcastChannel('elokhub_sync')
    syncChannel.onmessage = async (ev: MessageEvent) => {
      const { type, payload } = ev.data || {}
      if (type === 'stage_updated') {
        if (payload) stage.value = payload
        activeCallbacks.onStageUpdated?.()
      } else if (type === 'timer_updated') {
        if (payload) timer.value = payload
        activeCallbacks.onTimerUpdated?.()
      } else if (type === 'quiz_updated') {
        activeCallbacks.onQuizUpdated?.()
      } else if (type === 'wall_updated') {
        await fetchPhotos('Semua', useParticipantStore().token)
        activeCallbacks.onWallUpdated?.()
      } else if (type === 'wall_spotlight') {
        activeCallbacks.onWallSpotlight?.(payload)
      } else if (type === 'settings_updated') {
        await fetchEventInfo()
        await fetchMaterials()
        activeCallbacks.onSettingsUpdated?.()
      } else if (type === 'attendance_updated') {
        activeCallbacks.onAttendanceUpdated?.()
      } else if (type === 'ppt_updated') {
        activeCallbacks.onPPTUpdated?.()
      } else if (type === 'venue_updated') {
        activeCallbacks.onVenueUpdated?.()
      } else if (type === 'push_alert' && payload) {
        latestPushAlert.value = payload
      }
    }
  }

  function broadcastLocalSync(type: string, payload?: any) {
    if (typeof window === 'undefined' || !('BroadcastChannel' in window)) return
    try {
      const ch = new BroadcastChannel('elokhub_sync')
      ch.postMessage({ type, payload })
      ch.close()
    } catch {
      // ignore broadcast failures
    }
  }

  async function fetchEventInfo() {
    const res = await apiRequest<EventInfo>('/api/public/event-info')
    info.value = res.data
    if (res.data.timer) {
      timer.value = res.data.timer
    }
    if (res.data.stage) {
      stage.value = res.data.stage
    }
  }

  async function fetchMaterials() {
    const res = await apiRequest<MaterialItem[]>('/api/public/materials')
    materials.value = res.data
  }

  async function fetchPhotos(category = 'Semua', qrToken = '') {
    const params = new URLSearchParams()
    if (category) params.set('category', category)
    if (qrToken) params.set('qr_token', qrToken)
    const res = await apiRequest<PhotoItem[]>(`/api/public/photos?${params.toString()}`)
    photos.value = res.data
  }

  function connectSSE(callbacks?: SSECallbacks) {
    if (callbacks) {
      activeCallbacks = callbacks
    }
    ensureSyncChannel()
    if (eventSource) return
    eventSource = new EventSource('/api/public/stream')

    eventSource.addEventListener('connected', () => {
      sseConnected.value = true
    })

    eventSource.addEventListener('settings_updated', async () => {
      await fetchEventInfo()
      await fetchMaterials()
      activeCallbacks.onSettingsUpdated?.()
    })

    eventSource.addEventListener('timer_updated', (e: MessageEvent) => {
      try {
        const parsed = JSON.parse(e.data)
        if (parsed.payload) {
          timer.value = parsed.payload
        }
      } catch {
        // ignore parse error
      }
      activeCallbacks.onTimerUpdated?.()
    })

    eventSource.addEventListener('stage_updated', (e: MessageEvent) => {
      try {
        const parsed = JSON.parse(e.data)
        if (parsed.payload) {
          stage.value = parsed.payload
        }
      } catch {
        // ignore parse error
      }
      activeCallbacks.onStageUpdated?.()
    })

    eventSource.addEventListener('photo_added', async () => {
      await fetchPhotos('Semua', useParticipantStore().token)
      activeCallbacks.onWallUpdated?.()
    })

    eventSource.addEventListener('photo_moderated', async () => {
      await fetchPhotos('Semua', useParticipantStore().token)
      activeCallbacks.onWallUpdated?.()
    })

    eventSource.addEventListener('wall_updated', () => {
      activeCallbacks.onWallUpdated?.()
    })

    eventSource.addEventListener('wall_spotlight', (e: MessageEvent) => {
      try {
        const parsed = JSON.parse(e.data)
        if (parsed.payload) {
          activeCallbacks.onWallSpotlight?.(parsed.payload)
        }
      } catch {
        // ignore parse error
      }
    })

    eventSource.addEventListener('quiz_updated', () => {
      activeCallbacks.onQuizUpdated?.()
    })

    eventSource.addEventListener('attendance_updated', () => {
      activeCallbacks.onAttendanceUpdated?.()
    })

    eventSource.addEventListener('ppt_updated', () => {
      activeCallbacks.onPPTUpdated?.()
    })

    eventSource.addEventListener('acara_checklist_updated', () => {
      activeCallbacks.onAcaraChecklistUpdated?.()
    })

    eventSource.addEventListener('venue_updated', () => {
      activeCallbacks.onVenueUpdated?.()
    })

    eventSource.addEventListener('audio_updated', () => {
      activeCallbacks.onAudioUpdated?.()
    })

    eventSource.addEventListener('audio_cue', (e: MessageEvent) => {
      try {
        const parsed = JSON.parse(e.data)
        if (parsed.payload) {
          activeCallbacks.onAudioCue?.(parsed.payload)
        }
      } catch {
        // ignore parse error
      }
    })

    eventSource.addEventListener('push_alert', (e: MessageEvent) => {
      try {
        const parsed = JSON.parse(e.data)
        if (parsed.payload) {
          latestPushAlert.value = parsed.payload
        }
      } catch {
        // ignore parse error
      }
    })

    eventSource.onerror = () => {
      sseConnected.value = false
    }
  }

  function disconnectSSE() {
    if (eventSource) {
      eventSource.close()
      eventSource = null
      sseConnected.value = false
    }
    if (syncChannel) {
      syncChannel.close()
      syncChannel = null
    }
  }

  return {
    info,
    materials,
    photos,
    timer,
    stage,
    sseConnected,
    latestPushAlert,
    activeRundownItem,
    fetchEventInfo,
    fetchMaterials,
    fetchPhotos,
    connectSSE,
    disconnectSSE,
    broadcastLocalSync,
  }
})
