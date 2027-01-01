import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { apiRequest } from '../api/client'
import { useParticipantStore } from './participant'
import { applyHubThemeToDOM, parseHubThemeJSON } from '../composables/useHubTheme'
import type { EventInfo, MaterialItem, PhotoItem, PhotoboothTemplateItem, StageState, TimerState } from '../types/elok'

export const useEventStore = defineStore('event', () => {
  const info = ref<EventInfo | null>(null)
  const materials = ref<MaterialItem[]>([])
  const photos = ref<PhotoItem[]>([])
  const photoboothTemplates = ref<PhotoboothTemplateItem[]>([])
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
    screen_id: 1,
    screen_label: 'Utama · Slide',
    blackout: false,
    mode: 'WELCOME',
    launch_step: 3,
    custom_badge: 'ELOK 2027 XPANSION',
    custom_title: 'Selamat Datang di Annual Meeting 2027',
    custom_subtitle: 'Grand Launching · Company Vision · Strategic Direction',
    updated_at_ms: 0,
  })
  const stageScreens = ref<Record<string, StageState>>({
    '1': { ...stage.value },
    '2': { ...stage.value, screen_id: 2, screen_label: 'Timer & Sesi', mode: 'TIMER_FOCUS' },
    '3': { ...stage.value, screen_id: 3, screen_label: 'Photo Wall', mode: 'PHOTO_WALL' },
    '4': { ...stage.value, screen_id: 4, screen_label: 'Rundown', mode: 'RUNDOWN_DAY1' },
  })
  const sseConnected = ref(false)
  const realtimeMode = ref<'sse' | 'polling'>('sse')
  const latestPushAlert = ref<any>(null)
  let eventSource: EventSource | null = null
  let pollTimer: number | null = null
  let sseErrorCount = 0
  let pollInFlight = false
  let infoFetchInFlight: Promise<void> | null = null
  let lastStageUpdatedMs = 0
  let lastTimerUpdatedMs = 0
  let lastPhotoCount = -1
  let lastAttendanceCount = -1
  let lastQuizSig = ''
  let lastSettingsSig = ''
  let lastPushAlertId = 0
  let visibilityBound = false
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
        if (payload?.screens) {
          stageScreens.value = payload.screens
          if (payload.screens['1']) stage.value = payload.screens['1']
        } else if (payload?.stage) {
          const sid = String(payload.screen_id || payload.stage.screen_id || 1)
          stageScreens.value = { ...stageScreens.value, [sid]: payload.stage }
          if (sid === '1') stage.value = payload.stage
        } else if (payload) {
          const sid = String(payload.screen_id || 1)
          stageScreens.value = { ...stageScreens.value, [sid]: payload }
          if (sid === '1') stage.value = payload
        }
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
    if (infoFetchInFlight) return infoFetchInFlight
    infoFetchInFlight = (async () => {
      const res = await apiRequest<EventInfo>('/api/public/event-info')
      info.value = res.data
      if (res.data.hub_theme) {
        applyHubThemeToDOM(res.data.hub_theme)
      }
      if (res.data.realtime_mode === 'polling') {
        realtimeMode.value = 'polling'
        if (eventSource) {
          eventSource.close()
          eventSource = null
        }
        startSmartPolling()
      }
      if (res.data.timer) {
        timer.value = res.data.timer
        lastTimerUpdatedMs = res.data.timer.updated_at_ms || 0
      }
      if (res.data.stage_screens) {
        stageScreens.value = res.data.stage_screens
      }
      if (res.data.stage) {
        stage.value = res.data.stage
        const maxUpd = Math.max(
          res.data.stage.updated_at_ms || 0,
          ...Object.values(res.data.stage_screens || {}).map((s) => s.updated_at_ms || 0)
        )
        lastStageUpdatedMs = maxUpd
      }
    })().finally(() => {
      infoFetchInFlight = null
    })
    return infoFetchInFlight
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

  function getSmartPollIntervalMs(): number {
    if (typeof window === 'undefined') return 6000
    const p = window.location.pathname
    if (p.startsWith('/quiz')) return 2000
    if (p.startsWith('/stage') || p.startsWith('/wall')) return 2500
    if (p.startsWith('/operator') || p.startsWith('/acara') || p.startsWith('/dokumentasi') || p.startsWith('/admin')) {
      return 4500
    }
    return 6500
  }

  async function runSmartPollOnce() {
    if (pollInFlight) return
    if (typeof document !== 'undefined' && document.hidden) return
    pollInFlight = true
    try {
      const res = await apiRequest<{
        realtime_mode: 'sse' | 'polling'
        stage: StageState
        stage_screens?: Record<string, StageState>
        timer: TimerState
        quiz?: {
          status: string
          active_question_id: number
          opened_at_unix_ms: number
          ends_at_unix_ms: number
        }
        quiz_answers_count?: number
        photo_count: number
        attendance_count: number
        live_announcement: string
        checkin_enabled: boolean
        active_checkin_session: string
        room_reveal_enabled: boolean
        hub_theme_json?: string
        latest_push_alert: any
      }>('/api/public/sync')
      const d = res.data
      sseConnected.value = true

      if (d.timer && d.timer.updated_at_ms !== lastTimerUpdatedMs) {
        lastTimerUpdatedMs = d.timer.updated_at_ms
        timer.value = d.timer
        activeCallbacks.onTimerUpdated?.()
      }

      const nextStageMaxMs = Math.max(
        d.stage?.updated_at_ms || 0,
        ...Object.values(d.stage_screens || {}).map((s) => s.updated_at_ms || 0)
      )
      if (nextStageMaxMs > 0 && nextStageMaxMs !== lastStageUpdatedMs) {
        lastStageUpdatedMs = nextStageMaxMs
        if (d.stage_screens) stageScreens.value = d.stage_screens
        if (d.stage) stage.value = d.stage
        activeCallbacks.onStageUpdated?.()
      }

      const settingsSig = `${d.checkin_enabled}|${d.active_checkin_session}|${d.room_reveal_enabled}|${d.live_announcement}|${d.hub_theme_json || ''}`
      if (lastSettingsSig && settingsSig !== lastSettingsSig) {
        if (d.hub_theme_json) {
          applyHubThemeToDOM(parseHubThemeJSON(d.hub_theme_json))
        }
        await fetchEventInfo().catch(() => {})
        activeCallbacks.onSettingsUpdated?.()
      }
      lastSettingsSig = settingsSig

      if (lastPhotoCount >= 0 && d.photo_count !== lastPhotoCount) {
        await fetchPhotos('Semua', useParticipantStore().token).catch(() => {})
        activeCallbacks.onWallUpdated?.()
      }
      lastPhotoCount = d.photo_count

      if (lastAttendanceCount >= 0 && d.attendance_count !== lastAttendanceCount) {
        activeCallbacks.onAttendanceUpdated?.()
      }
      lastAttendanceCount = d.attendance_count

      if (d.quiz) {
        const quizSig = `${d.quiz.status}|${d.quiz.active_question_id}|${d.quiz.opened_at_unix_ms}|${d.quiz_answers_count ?? 0}`
        if (lastQuizSig && quizSig !== lastQuizSig) {
          activeCallbacks.onQuizUpdated?.()
        }
        lastQuizSig = quizSig
      }

      if (d.latest_push_alert) {
        const aid = Number(d.latest_push_alert.id || d.latest_push_alert.sent_at_ms || 0)
        if (aid > 0 && aid !== lastPushAlertId) {
          lastPushAlertId = aid
          latestPushAlert.value = d.latest_push_alert
        }
      }
    } catch {
      sseConnected.value = false
    } finally {
      pollInFlight = false
    }
  }

  function handleVisibilityChange() {
    if (typeof document !== 'undefined' && !document.hidden && realtimeMode.value === 'polling') {
      runSmartPollOnce()
    }
  }

  function startSmartPolling() {
    if (pollTimer !== null || typeof window === 'undefined') return
    realtimeMode.value = 'polling'
    if (!visibilityBound && typeof document !== 'undefined') {
      document.addEventListener('visibilitychange', handleVisibilityChange)
      visibilityBound = true
    }
    runSmartPollOnce()
    pollTimer = window.setInterval(() => {
      runSmartPollOnce()
    }, getSmartPollIntervalMs())
  }

  function connectSSE(callbacks?: SSECallbacks) {
    if (callbacks) {
      activeCallbacks = callbacks
    }
    ensureSyncChannel()
    if (realtimeMode.value === 'polling' || info.value?.realtime_mode === 'polling') {
      startSmartPolling()
      return
    }
    // Wait for /api/public/event-info before opening EventSource so shared-hosting
    // polling mode never triggers a spurious EventSource MIME-type error in Console
    if (!info.value) {
      fetchEventInfo()
        .then(() => {
          if (realtimeMode.value === 'polling' || info.value?.realtime_mode === 'polling') {
            startSmartPolling()
          } else {
            connectSSE()
          }
        })
        .catch(() => {})
      return
    }
    if (eventSource) return
    eventSource = new EventSource('/api/public/stream')

    eventSource.addEventListener('connected', () => {
      sseConnected.value = true
      sseErrorCount = 0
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
        const p = parsed.payload
        if (p?.screens) {
          stageScreens.value = p.screens
          if (p.screens['1']) stage.value = p.screens['1']
        } else if (p?.stage) {
          const sid = String(p.screen_id || p.stage.screen_id || 1)
          stageScreens.value = { ...stageScreens.value, [sid]: p.stage }
          if (sid === '1') stage.value = p.stage
        } else if (p) {
          const sid = String(p.screen_id || 1)
          stageScreens.value = { ...stageScreens.value, [sid]: p }
          if (sid === '1') stage.value = p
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
      sseErrorCount++
      // Graceful fallback to Smart Polling on shared hosting / proxy timeouts
      if (sseErrorCount >= 2 && eventSource) {
        eventSource.close()
        eventSource = null
        startSmartPolling()
      }
    }
  }

  function disconnectSSE() {
    if (eventSource) {
      eventSource.close()
      eventSource = null
      sseConnected.value = false
    }
    if (pollTimer !== null) {
      clearInterval(pollTimer)
      pollTimer = null
    }
    if (visibilityBound && typeof document !== 'undefined') {
      document.removeEventListener('visibilitychange', handleVisibilityChange)
      visibilityBound = false
    }
    if (syncChannel) {
      syncChannel.close()
      syncChannel = null
    }
  }

  async function fetchPhotoboothTemplates() {
    try {
      const res = await apiRequest<PhotoboothTemplateItem[]>('/api/public/photobooth/templates')
      photoboothTemplates.value = res.data || []
    } catch {
      // keep fallback built-in template
    }
  }

  return {
    info,
    materials,
    photos,
    photoboothTemplates,
    timer,
    stage,
    stageScreens,
    sseConnected,
    realtimeMode,
    latestPushAlert,
    activeRundownItem,
    fetchEventInfo,
    fetchMaterials,
    fetchPhotos,
    fetchPhotoboothTemplates,
    connectSSE,
    disconnectSSE,
    broadcastLocalSync,
  }
})
