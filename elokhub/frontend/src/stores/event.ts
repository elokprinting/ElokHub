import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { apiRequest } from '../api/client'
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
  let eventSource: EventSource | null = null

  const activeRundownItem = computed(() => {
    return info.value?.rundown.find((r) => r.is_active) || null
  })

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

  function connectSSE(callbacks?: {
    onQuizUpdated?: () => void
    onAttendanceUpdated?: () => void
    onWallUpdated?: () => void
    onSettingsUpdated?: () => void
    onStageUpdated?: () => void
  }) {
    if (eventSource) return
    eventSource = new EventSource('/api/public/stream')

    eventSource.addEventListener('connected', () => {
      sseConnected.value = true
    })

    eventSource.addEventListener('settings_updated', async () => {
      await fetchEventInfo()
      await fetchMaterials()
      callbacks?.onSettingsUpdated?.()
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
      callbacks?.onStageUpdated?.()
    })

    eventSource.addEventListener('photo_added', async () => {
      await fetchPhotos()
      callbacks?.onWallUpdated?.()
    })

    eventSource.addEventListener('photo_moderated', async () => {
      await fetchPhotos()
      callbacks?.onWallUpdated?.()
    })

    eventSource.addEventListener('wall_updated', () => {
      callbacks?.onWallUpdated?.()
    })

    eventSource.addEventListener('quiz_updated', () => {
      callbacks?.onQuizUpdated?.()
    })

    eventSource.addEventListener('attendance_updated', () => {
      callbacks?.onAttendanceUpdated?.()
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
  }

  return {
    info,
    materials,
    photos,
    timer,
    stage,
    sseConnected,
    activeRundownItem,
    fetchEventInfo,
    fetchMaterials,
    fetchPhotos,
    connectSSE,
    disconnectSSE,
  }
})
