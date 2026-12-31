import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { apiRequest } from '../api/client'
import { useEventStore } from './event'
import type { AudioCuePayload, AudioTrack, PhotoboothTemplateItem, StageVideo, VenueSpace } from '../types/elok'

const ADMIN_TOKEN_KEY = 'elokhub_admin_token'

export const useAdminStore = defineStore('admin', () => {
  const token = ref<string>(localStorage.getItem(ADMIN_TOKEN_KEY) || '')
  const dashboard = ref<any>(null)
  const participants = ref<any[]>([])
  const rooms = ref<any[]>([])
  const rundown = ref<any[]>([])
  const quizQuestions = ref<any[]>([])
  const materials = ref<any[]>([])
  const pptDecks = ref<any[]>([])
  const activePPTDeck = ref<any>(null)
  const activePPTSlides = ref<any[]>([])
  const acaraChecklists = ref<any[]>([])
  const adminPhotos = ref<any[]>([])
  const trashedPhotos = ref<any[]>([])
  const resolutions = ref<any[]>([])
  const venueSpaces = ref<VenueSpace[]>([])
  const audioTracks = ref<AudioTrack[]>([])
  const stageVideos = ref<StageVideo[]>([])
  const photoboothTemplates = ref<PhotoboothTemplateItem[]>([])

  const isAuthenticated = computed(() => Boolean(token.value))

  async function login(passcode: string) {
    const res = await apiRequest<{ token: string }>('/api/admin/login', {
      method: 'POST',
      body: JSON.stringify({ passcode }),
    })
    token.value = res.data.token
    localStorage.setItem(ADMIN_TOKEN_KEY, res.data.token)
  }

  async function logout() {
    try {
      await apiRequest('/api/admin/logout', { method: 'POST' })
    } finally {
      token.value = ''
      localStorage.removeItem(ADMIN_TOKEN_KEY)
    }
  }

  async function fetchDashboard() {
    const res = await apiRequest('/api/admin/dashboard', {}, token.value)
    dashboard.value = res.data
  }

  async function fetchParticipants() {
    const res = await apiRequest<any[]>('/api/admin/participants', {}, token.value)
    participants.value = res.data
  }

  async function fetchRooms() {
    const res = await apiRequest<any[]>('/api/admin/rooms', {}, token.value)
    rooms.value = res.data
  }

  async function fetchRundown() {
    const res = await apiRequest<any[]>('/api/admin/rundown', {}, token.value)
    rundown.value = res.data
  }

  async function fetchQuizQuestions() {
    const res = await apiRequest<any[]>('/api/admin/quiz/questions', {}, token.value)
    quizQuestions.value = res.data
  }

  async function fetchMaterials() {
    const res = await apiRequest<any[]>('/api/admin/materials', {}, token.value)
    materials.value = res.data
  }

  async function toggleAttendance(participantId: number, sessionCode: 'MORNING' | 'NIGHT' | 'ATK', present: boolean) {
    await apiRequest(
      '/api/admin/attendance/toggle',
      {
        method: 'POST',
        body: JSON.stringify({ participant_id: participantId, session_code: sessionCode, present }),
      },
      token.value
    )
    await Promise.all([fetchParticipants(), fetchDashboard()])
  }

  async function updateSettings(updates: Record<string, string>) {
    await apiRequest(
      '/api/admin/settings',
      {
        method: 'PUT',
        body: JSON.stringify(updates),
      },
      token.value
    )
    const eventStore = useEventStore()
    await Promise.all([fetchDashboard(), eventStore.fetchEventInfo()])
    eventStore.broadcastLocalSync('settings_updated')
  }

  async function updateRoomHandover(roomNumber: string, payload: Record<string, any>) {
    await apiRequest(
      `/api/admin/rooms/${encodeURIComponent(roomNumber)}/handover`,
      {
        method: 'PUT',
        body: JSON.stringify(payload),
      },
      token.value
    )
    await Promise.all([fetchRooms(), fetchDashboard()])
  }

  async function controlTimekeeper(payload: Record<string, any>) {
    const res = await apiRequest<any>(
      '/api/admin/timekeeper/control',
      {
        method: 'POST',
        body: JSON.stringify(payload),
      },
      token.value
    )
    const eventStore = useEventStore()
    if (res.data) {
      eventStore.timer = res.data
    }
    eventStore.broadcastLocalSync('timer_updated', res.data)
    return res.data
  }

  async function controlQuiz(action: string, questionId = 0) {
    const res = await apiRequest(
      '/api/admin/quiz/control',
      {
        method: 'POST',
        body: JSON.stringify({ action, question_id: questionId }),
      },
      token.value
    )
    const eventStore = useEventStore()
    eventStore.broadcastLocalSync('quiz_updated', res.data)
    return res.data
  }

  async function controlStage(payload: Record<string, any>) {
    const res = await apiRequest<any>(
      '/api/admin/stage/control',
      {
        method: 'POST',
        body: JSON.stringify(payload),
      },
      token.value
    )
    const eventStore = useEventStore()
    if (res.data) {
      const sid = String(res.data.screen_id || payload.screen_id || 1)
      if (payload.apply_all) {
        const nextScreens: Record<string, any> = { ...eventStore.stageScreens }
        for (const k of ['1', '2', '3', '4']) {
          const prev = nextScreens[k] || {}
          nextScreens[k] = {
            ...res.data,
            screen_id: Number(k),
            screen_label: prev.screen_label || res.data.screen_label,
          }
        }
        eventStore.stageScreens = nextScreens
        eventStore.stage = nextScreens['1']
        eventStore.broadcastLocalSync('stage_updated', { screen_id: Number(sid), apply_all: true, stage: res.data, screens: nextScreens })
      } else {
        const nextScreens = { ...eventStore.stageScreens, [sid]: res.data }
        eventStore.stageScreens = nextScreens
        if (sid === '1') eventStore.stage = res.data
        eventStore.broadcastLocalSync('stage_updated', { screen_id: Number(sid), apply_all: false, stage: res.data, screens: nextScreens })
      }
    }
    if (dashboard.value) {
      dashboard.value.stage = eventStore.stage
      dashboard.value.stage_screens = eventStore.stageScreens
    }
    return res.data
  }

  async function saveParticipant(payload: Record<string, any>) {
    if (payload.id) {
      await apiRequest(`/api/admin/participants/${payload.id}`, {
        method: 'PUT',
        body: JSON.stringify(payload),
      }, token.value)
    } else {
      await apiRequest('/api/admin/participants', {
        method: 'POST',
        body: JSON.stringify(payload),
      }, token.value)
    }
    await Promise.all([fetchParticipants(), fetchDashboard(), fetchRooms()])
  }

  async function deleteParticipant(id: number) {
    await apiRequest(`/api/admin/participants/${id}`, { method: 'DELETE' }, token.value)
    await Promise.all([fetchParticipants(), fetchDashboard(), fetchRooms()])
  }

  async function importParticipants(rows: any[]) {
    const res = await apiRequest<{ inserted: number }>('/api/admin/participants/import', {
      method: 'POST',
      body: JSON.stringify({ rows }),
    }, token.value)
    await Promise.all([fetchParticipants(), fetchDashboard(), fetchRooms()])
    return res.data
  }

  async function updateRundownItem(id: number, payload: Record<string, any>) {
    await apiRequest(`/api/admin/rundown/${id}`, {
      method: 'PUT',
      body: JSON.stringify(payload),
    }, token.value)
    await fetchRundown()
  }

  async function deleteQuizQuestion(id: number) {
    await apiRequest(`/api/admin/quiz/questions/${id}`, { method: 'DELETE' }, token.value)
    await fetchQuizQuestions()
  }

  async function fetchPPTDecks() {
    const res = await apiRequest<any[]>('/api/admin/ppt/decks', {}, token.value)
    pptDecks.value = res.data || []
  }

  async function fetchPPTDeck(deckId: number) {
    if (!deckId || deckId <= 0) {
      activePPTDeck.value = null
      activePPTSlides.value = []
      return null
    }
    const res = await apiRequest<{ deck: any; slides: any[] }>(`/api/admin/ppt/decks/${deckId}`, {}, token.value)
    activePPTDeck.value = res.data.deck
    activePPTSlides.value = res.data.slides || []
    return res.data
  }

  async function importPPT(file: File, customTitle = '', applyTheme = false) {
    const fd = new FormData()
    fd.append('file', file)
    if (customTitle.trim()) fd.append('title', customTitle.trim())
    if (applyTheme) fd.append('apply_theme', 'true')
    const res = await apiRequest<{ deck: any; slides: any[]; rendered_full?: boolean }>(
      '/api/admin/ppt/import',
      { method: 'POST', body: fd },
      token.value
    )
    activePPTDeck.value = res.data.deck
    activePPTSlides.value = res.data.slides || []
    await fetchPPTDecks()
    const eventStore = useEventStore()
    if (applyTheme) await eventStore.fetchEventInfo()
    eventStore.broadcastLocalSync('ppt_updated', res.data.deck)
    return res.data
  }

  async function applyPPTDeckTheme(deckId: number) {
    const res = await apiRequest<any>(`/api/admin/ppt/decks/${deckId}/apply-theme`, { method: 'POST' }, token.value)
    const eventStore = useEventStore()
    if (res.data) eventStore.stage = res.data
    eventStore.broadcastLocalSync('stage_updated', res.data)
    return res.data
  }

  async function uploadLaunchingLogo(file: File) {
    const fd = new FormData()
    fd.append('file', file)
    const res = await apiRequest<any>('/api/admin/stage/launching-logo', { method: 'POST', body: fd }, token.value)
    const eventStore = useEventStore()
    if (res.data) eventStore.stage = res.data
    eventStore.broadcastLocalSync('stage_updated', res.data)
    return res.data
  }

  async function importRundownFile(file: File, mode: 'replace' | 'append' = 'replace') {
    const fd = new FormData()
    fd.append('file', file)
    fd.append('mode', mode)
    const res = await apiRequest<{ inserted: number }>('/api/admin/rundown/import', { method: 'POST', body: fd }, token.value)
    await fetchRundown()
    const eventStore = useEventStore()
    await eventStore.fetchEventInfo()
    eventStore.broadcastLocalSync('settings_updated')
    return res.data
  }

  async function createRundownItem(payload: Record<string, any>) {
    await apiRequest('/api/admin/rundown', { method: 'POST', body: JSON.stringify(payload) }, token.value)
    await fetchRundown()
    const eventStore = useEventStore()
    eventStore.broadcastLocalSync('settings_updated')
  }

  async function deleteRundownItem(id: number) {
    await apiRequest(`/api/admin/rundown/${id}`, { method: 'DELETE' }, token.value)
    await fetchRundown()
    const eventStore = useEventStore()
    eventStore.broadcastLocalSync('settings_updated')
  }

  async function updateRundownStatus(
    id: number,
    payload: { exec_status: string; actual_start?: string; actual_end?: string; committee_note?: string }
  ) {
    const res = await apiRequest(`/api/admin/rundown/${id}/status`, {
      method: 'POST',
      body: JSON.stringify(payload),
    }, token.value)
    await fetchRundown()
    const eventStore = useEventStore()
    eventStore.broadcastLocalSync('settings_updated')
    return res.data
  }

  async function importParticipantsFile(file: File, mode: 'upsert' | 'replace' = 'upsert') {
    const fd = new FormData()
    fd.append('file', file)
    fd.append('mode', mode)
    const res = await apiRequest<{ inserted: number; updated: number; total: number }>(
      '/api/admin/participants/import-file',
      { method: 'POST', body: fd },
      token.value
    )
    await Promise.all([fetchParticipants(), fetchDashboard(), fetchRooms()])
    return res.data
  }

  async function fetchAcaraChecklists() {
    const res = await apiRequest<any[]>('/api/admin/acara/checklists', {}, token.value)
    acaraChecklists.value = res.data || []
  }

  async function saveAcaraChecklist(payload: Record<string, any>) {
    const res = await apiRequest('/api/admin/acara/checklists', {
      method: 'POST',
      body: JSON.stringify(payload),
    }, token.value)
    await fetchAcaraChecklists()
    return res.data
  }

  async function toggleAcaraChecklist(id: number, isDone?: boolean) {
    await apiRequest(
      `/api/admin/acara/checklists/${id}/toggle`,
      {
        method: 'POST',
        body: isDone === undefined ? '{}' : JSON.stringify({ is_done: isDone }),
      },
      token.value
    )
    await fetchAcaraChecklists()
  }

  async function deleteAcaraChecklist(id: number) {
    await apiRequest(`/api/admin/acara/checklists/${id}`, { method: 'DELETE' }, token.value)
    await fetchAcaraChecklists()
  }

  async function importAcaraChecklistFile(file: File, mode: 'append' | 'replace' = 'append') {
    const fd = new FormData()
    fd.append('file', file)
    fd.append('mode', mode)
    const res = await apiRequest<{ inserted: number }>('/api/admin/acara/checklists/import', { method: 'POST', body: fd }, token.value)
    await fetchAcaraChecklists()
    return res.data
  }

  async function saveQuizQuestion(payload: Record<string, any>) {
    const res = await apiRequest('/api/admin/quiz/questions', { method: 'POST', body: JSON.stringify(payload) }, token.value)
    await fetchQuizQuestions()
    const eventStore = useEventStore()
    eventStore.broadcastLocalSync('quiz_updated')
    return res.data
  }

  async function importQuizFile(file: File, mode: 'replace' | 'append' = 'replace') {
    const fd = new FormData()
    fd.append('file', file)
    fd.append('mode', mode)
    const res = await apiRequest<{ inserted: number }>('/api/admin/quiz/import', { method: 'POST', body: fd }, token.value)
    await fetchQuizQuestions()
    const eventStore = useEventStore()
    eventStore.broadcastLocalSync('quiz_updated')
    return res.data
  }

  async function updatePPTSlide(slideId: number, payload: Record<string, any>) {
    await apiRequest(
      `/api/admin/ppt/slides/${slideId}`,
      { method: 'PUT', body: JSON.stringify(payload) },
      token.value
    )
    if (activePPTDeck.value?.id) {
      await fetchPPTDeck(activePPTDeck.value.id)
    }
    const eventStore = useEventStore()
    eventStore.broadcastLocalSync('ppt_updated')
  }

  async function importPPTImages(files: File[], customTitle = '') {
    const fd = new FormData()
    files.forEach((f) => fd.append('files', f))
    if (customTitle.trim()) fd.append('title', customTitle.trim())
    const res = await apiRequest<{ deck: any; slides: any[] }>(
      '/api/admin/ppt/import-images',
      { method: 'POST', body: fd },
      token.value
    )
    activePPTDeck.value = res.data.deck
    activePPTSlides.value = res.data.slides || []
    await fetchPPTDecks()
    const eventStore = useEventStore()
    eventStore.broadcastLocalSync('ppt_updated', res.data.deck)
    return res.data
  }

  async function uploadStageBackground(file: File, screenId = 1, applyAll = false) {
    const fd = new FormData()
    fd.append('file', file)
    fd.append('screen_id', String(screenId))
    if (applyAll) fd.append('apply_all', 'true')
    const res = await apiRequest<any>(
      '/api/admin/stage/background',
      { method: 'POST', body: fd },
      token.value
    )
    const eventStore = useEventStore()
    if (res.data) {
      const sid = String(res.data.screen_id || screenId || 1)
      if (applyAll) {
        const nextScreens: Record<string, any> = { ...eventStore.stageScreens }
        for (const k of ['1', '2', '3', '4']) {
          nextScreens[k] = {
            ...(nextScreens[k] || {}),
            bg_preset: res.data.bg_preset,
            bg_image_url: res.data.bg_image_url,
            bg_overlay_alpha: res.data.bg_overlay_alpha,
            updated_at_ms: res.data.updated_at_ms,
          }
        }
        eventStore.stageScreens = nextScreens
        eventStore.stage = nextScreens['1']
        eventStore.broadcastLocalSync('stage_updated', { screen_id: Number(sid), apply_all: true, stage: res.data, screens: nextScreens })
      } else {
        const nextScreens = { ...eventStore.stageScreens, [sid]: res.data }
        eventStore.stageScreens = nextScreens
        if (sid === '1') eventStore.stage = res.data
        eventStore.broadcastLocalSync('stage_updated', { screen_id: Number(sid), apply_all: false, stage: res.data, screens: nextScreens })
      }
    }
    if (dashboard.value) {
      dashboard.value.stage = eventStore.stage
      dashboard.value.stage_screens = eventStore.stageScreens
    }
    return res.data
  }

  async function deletePPTDeck(deckId: number) {
    await apiRequest(`/api/admin/ppt/decks/${deckId}`, { method: 'DELETE' }, token.value)
    if (activePPTDeck.value?.id === deckId) {
      activePPTDeck.value = null
      activePPTSlides.value = []
    }
    await fetchPPTDecks()
    const eventStore = useEventStore()
    eventStore.broadcastLocalSync('ppt_updated')
  }

  async function fetchAdminPhotos() {
    const res = await apiRequest<any[]>('/api/admin/photos', {}, token.value)
    adminPhotos.value = res.data || []
  }

  /** Photos in "Sampah": deleted by a participant or the committee, file kept. */
  async function fetchTrashedPhotos() {
    const res = await apiRequest<any[]>('/api/admin/photos/trash', {}, token.value)
    trashedPhotos.value = res.data || []
  }

  async function restorePhoto(id: number) {
    await apiRequest(`/api/admin/photos/${id}/restore`, { method: 'POST' }, token.value)
    await Promise.all([fetchAdminPhotos(), fetchTrashedPhotos(), useEventStore().fetchPhotos()])
  }

  async function purgePhoto(id: number) {
    await apiRequest(`/api/admin/photos/${id}/permanent`, { method: 'DELETE' }, token.value)
    await fetchTrashedPhotos()
  }

  /** "Pindah Perangkat": new token for the participant; the old phone stops working. */
  async function resetParticipantDevice(id: number) {
    const res = await apiRequest<{ id: number; full_name: string; qr_token: string; pass_path: string }>(
      `/api/admin/participants/${id}/reset-device`,
      { method: 'POST' },
      token.value
    )
    await fetchParticipants()
    return res
  }

  async function batchUploadPhotos(
    files: File[],
    meta: { category: string; caption?: string; uploader_name?: string; is_featured?: boolean }
  ) {
    const fd = new FormData()
    files.forEach((f) => fd.append('photos', f))
    fd.append('category', meta.category)
    if (meta.caption) fd.append('caption', meta.caption)
    if (meta.uploader_name) fd.append('uploader_name', meta.uploader_name)
    fd.append('is_featured', meta.is_featured ? 'true' : 'false')
    const res = await apiRequest<{ uploaded: number; skipped: number; photos: any[] }>(
      '/api/admin/photos/batch',
      { method: 'POST', body: fd },
      token.value
    )
    const eventStore = useEventStore()
    await Promise.all([fetchAdminPhotos(), fetchDashboard(), eventStore.fetchPhotos()])
    eventStore.broadcastLocalSync('wall_updated')
    return res.data
  }

  async function updatePhotoMeta(
    id: number,
    payload: { caption?: string; category?: string; uploader_name?: string; is_approved?: boolean; is_featured?: boolean }
  ) {
    await apiRequest(`/api/admin/photos/${id}`, {
      method: 'PUT',
      body: JSON.stringify(payload),
    }, token.value)
    const eventStore = useEventStore()
    await Promise.all([fetchAdminPhotos(), fetchDashboard(), eventStore.fetchPhotos()])
    eventStore.broadcastLocalSync('wall_updated')
  }

  async function deletePhotoAdmin(id: number) {
    await apiRequest(`/api/admin/photos/${id}`, { method: 'DELETE' }, token.value)
    const eventStore = useEventStore()
    await Promise.all([fetchAdminPhotos(), fetchTrashedPhotos(), fetchDashboard(), eventStore.fetchPhotos()])
    eventStore.broadcastLocalSync('wall_updated')
  }

  async function fetchResolutions() {
    const res = await apiRequest<any[]>('/api/admin/resolutions', {}, token.value)
    resolutions.value = res.data || []
  }

  async function toggleResolutionWall(id: number) {
    await apiRequest(`/api/admin/resolutions/${id}/toggle`, { method: 'POST', body: '{}' }, token.value)
    const eventStore = useEventStore()
    await Promise.all([fetchResolutions(), fetchDashboard()])
    eventStore.broadcastLocalSync('wall_updated')
  }

  async function deleteResolution(id: number) {
    await apiRequest(`/api/admin/resolutions/${id}`, { method: 'DELETE' }, token.value)
    const eventStore = useEventStore()
    await Promise.all([fetchResolutions(), fetchDashboard()])
    eventStore.broadcastLocalSync('wall_updated')
  }

  async function spotlightPhotoAdmin(photoId: number) {
    const res = await apiRequest(`/api/admin/photos/${photoId}/spotlight`, { method: 'POST', body: '{}' }, token.value)
    const eventStore = useEventStore()
    eventStore.broadcastLocalSync('wall_spotlight', res.data)
    return res.data
  }

  async function fetchVenueSpaces() {
    const res = await apiRequest<VenueSpace[]>('/api/admin/venue-3d', {}, token.value)
    venueSpaces.value = res.data || []
    return venueSpaces.value
  }

  async function uploadVenue3DAsset(file: File, kind: 'model' | 'photo') {
    const fd = new FormData()
    fd.append('file', file)
    fd.append('kind', kind)
    const res = await apiRequest<{ url: string; file_name: string; kind: string; size: number }>(
      '/api/admin/venue-3d/upload',
      { method: 'POST', body: fd },
      token.value
    )
    return res.data
  }

  async function saveVenueSpace(payload: Partial<VenueSpace> & { id?: number }) {
    const isEdit = Boolean(payload.id && payload.id > 0)
    const url = isEdit ? `/api/admin/venue-3d/${payload.id}` : '/api/admin/venue-3d'
    const res = await apiRequest<VenueSpace>(
      url,
      {
        method: isEdit ? 'PUT' : 'POST',
        body: JSON.stringify(payload),
      },
      token.value
    )
    await fetchVenueSpaces()
    const eventStore = useEventStore()
    eventStore.broadcastLocalSync('venue_updated', res.data)
    return res.data
  }

  async function activateVenueSpace(id: number) {
    await apiRequest(`/api/admin/venue-3d/${id}/activate`, { method: 'POST', body: '{}' }, token.value)
    await fetchVenueSpaces()
    const eventStore = useEventStore()
    eventStore.broadcastLocalSync('venue_updated', { active_id: id })
  }

  async function deleteVenueSpace(id: number) {
    await apiRequest(`/api/admin/venue-3d/${id}`, { method: 'DELETE' }, token.value)
    await fetchVenueSpaces()
    const eventStore = useEventStore()
    eventStore.broadcastLocalSync('venue_updated', { deleted_id: id })
  }

  async function fetchAudioTracks() {
    const res = await apiRequest<AudioTrack[]>('/api/admin/audio/tracks', {}, token.value)
    audioTracks.value = res.data || []
    return audioTracks.value
  }

  async function uploadAudioTrack(
    file: File,
    meta: { title?: string; channel: 'BGM' | 'SFX'; category?: string; duration_sec?: number; hotkey?: string }
  ) {
    const fd = new FormData()
    fd.append('file', file)
    if (meta.title) fd.append('title', meta.title)
    fd.append('channel', meta.channel)
    if (meta.category) fd.append('category', meta.category)
    if (meta.duration_sec && meta.duration_sec > 0) fd.append('duration_sec', String(meta.duration_sec))
    if (meta.hotkey) fd.append('hotkey', meta.hotkey)
    const res = await apiRequest<AudioTrack>(
      '/api/admin/audio/upload',
      { method: 'POST', body: fd },
      token.value
    )
    await fetchAudioTracks()
    return res.data
  }

  async function updateAudioTrack(id: number, payload: Partial<AudioTrack>) {
    await apiRequest(`/api/admin/audio/tracks/${id}`, {
      method: 'PUT',
      body: JSON.stringify(payload),
    }, token.value)
    await fetchAudioTracks()
  }

  async function deleteAudioTrack(id: number) {
    await apiRequest(`/api/admin/audio/tracks/${id}`, { method: 'DELETE' }, token.value)
    await fetchAudioTracks()
  }

  async function sendAudioCue(payload: AudioCuePayload) {
    await apiRequest('/api/admin/audio/cue', {
      method: 'POST',
      body: JSON.stringify(payload),
    }, token.value)
  }

  async function fetchPushStatus() {
    const res = await apiRequest<{
      total_subscriptions: number
      unique_participants: number
      subscribed_participant_ids: number[]
      sse_clients: number
      recent_logs: any[]
    }>('/api/admin/push/status', {}, token.value)
    return res.data
  }

  async function sendPushNotification(payload: {
    title: string
    body: string
    target_type: 'ALL' | 'UNCHECKED' | 'DIVISION' | 'PARTICIPANT'
    target_value?: string
    participant_ids?: number[]
    url?: string
    urgent?: boolean
    sent_by?: string
  }) {
    const res = await apiRequest<{
      log_id: number
      target_label: string
      push_total: number
      delivered: number
      failed: number
      sse_broadcast: boolean
    }>('/api/admin/push/send', {
      method: 'POST',
      body: JSON.stringify(payload),
    }, token.value)
    const eventStore = useEventStore()
    eventStore.broadcastLocalSync('push_alert', {
      id: Date.now(),
      ...payload,
      target_label: res.data.target_label,
      target_participant_ids: payload.participant_ids || [],
      sent_at_ms: Date.now(),
    })
    return res
  }

  async function fetchAdminPhotoboothTemplates() {
    const res = await apiRequest<PhotoboothTemplateItem[]>('/api/admin/photobooth/templates', {}, token.value)
    photoboothTemplates.value = res.data || []
    return photoboothTemplates.value
  }

  async function createPhotoboothTemplate(fd: FormData) {
    const res = await apiRequest<PhotoboothTemplateItem>(
      '/api/admin/photobooth/templates',
      { method: 'POST', body: fd },
      token.value
    )
    await fetchAdminPhotoboothTemplates()
    const eventStore = useEventStore()
    await eventStore.fetchPhotoboothTemplates()
    eventStore.broadcastLocalSync('settings_updated')
    return res.data
  }

  async function updatePhotoboothTemplate(id: number, payload: Record<string, any> | FormData) {
    const isFD = payload instanceof FormData
    const res = await apiRequest<PhotoboothTemplateItem>(
      `/api/admin/photobooth/templates/${id}`,
      {
        method: 'PUT',
        body: isFD ? payload : JSON.stringify(payload),
      },
      token.value
    )
    await fetchAdminPhotoboothTemplates()
    const eventStore = useEventStore()
    await eventStore.fetchPhotoboothTemplates()
    eventStore.broadcastLocalSync('settings_updated')
    return res.data
  }

  async function deletePhotoboothTemplate(id: number) {
    await apiRequest(`/api/admin/photobooth/templates/${id}`, { method: 'DELETE' }, token.value)
    await fetchAdminPhotoboothTemplates()
    const eventStore = useEventStore()
    await eventStore.fetchPhotoboothTemplates()
    eventStore.broadcastLocalSync('settings_updated')
  }

  async function fetchStageVideos() {
    const res = await apiRequest<StageVideo[]>('/api/admin/videos', {}, token.value)
    stageVideos.value = res.data || []
    return stageVideos.value
  }

  async function uploadStageVideo(file: File, title = '', durationSec = 0) {
    const fd = new FormData()
    fd.append('file', file)
    if (title.trim()) fd.append('title', title.trim())
    if (durationSec > 0) fd.append('duration_sec', String(durationSec))
    const res = await apiRequest<StageVideo>(
      '/api/admin/videos/upload',
      { method: 'POST', body: fd },
      token.value
    )
    await fetchStageVideos()
    return res.data
  }

  async function deleteStageVideo(id: number) {
    await apiRequest(`/api/admin/videos/${id}`, { method: 'DELETE' }, token.value)
    await fetchStageVideos()
  }

  return {
    token,
    dashboard,
    participants,
    rooms,
    rundown,
    quizQuestions,
    materials,
    pptDecks,
    activePPTDeck,
    activePPTSlides,
    acaraChecklists,
    adminPhotos,
    trashedPhotos,
    resolutions,
    venueSpaces,
    audioTracks,
    stageVideos,
    photoboothTemplates,
    isAuthenticated,
    login,
    logout,
    fetchDashboard,
    fetchParticipants,
    fetchRooms,
    fetchRundown,
    fetchQuizQuestions,
    fetchMaterials,
    fetchPPTDecks,
    fetchPPTDeck,
    importPPT,
    applyPPTDeckTheme,
    uploadLaunchingLogo,
    importRundownFile,
    createRundownItem,
    deleteRundownItem,
    updateRundownStatus,
    importParticipantsFile,
    fetchAcaraChecklists,
    saveAcaraChecklist,
    toggleAcaraChecklist,
    deleteAcaraChecklist,
    importAcaraChecklistFile,
    saveQuizQuestion,
    importQuizFile,
    importPPTImages,
    uploadStageBackground,
    updatePPTSlide,
    deletePPTDeck,
    fetchAdminPhotos,
    fetchTrashedPhotos,
    restorePhoto,
    purgePhoto,
    resetParticipantDevice,
    batchUploadPhotos,
    updatePhotoMeta,
    deletePhotoAdmin,
    fetchResolutions,
    toggleResolutionWall,
    deleteResolution,
    spotlightPhotoAdmin,
    fetchVenueSpaces,
    uploadVenue3DAsset,
    saveVenueSpace,
    activateVenueSpace,
    deleteVenueSpace,
    fetchAudioTracks,
    uploadAudioTrack,
    updateAudioTrack,
    deleteAudioTrack,
    sendAudioCue,
    fetchStageVideos,
    uploadStageVideo,
    deleteStageVideo,
    fetchPushStatus,
    sendPushNotification,
    fetchAdminPhotoboothTemplates,
    createPhotoboothTemplate,
    updatePhotoboothTemplate,
    deletePhotoboothTemplate,
    toggleAttendance,
    updateSettings,
    updateRoomHandover,
    controlTimekeeper,
    controlQuiz,
    controlStage,
    saveParticipant,
    deleteParticipant,
    importParticipants,
    updateRundownItem,
    deleteQuizQuestion,
  }
})
