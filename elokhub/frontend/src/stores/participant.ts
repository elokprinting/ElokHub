import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { apiRequest, ApiError } from '../api/client'
import type { ParticipantLookupItem, ParticipantNote, ParticipantPass, ReactionCode } from '../types/elok'

const TOKEN_STORAGE_KEY = 'elokhub_pass_token'

export const useParticipantStore = defineStore('participant', () => {
  const token = ref<string>(localStorage.getItem(TOKEN_STORAGE_KEY) || '')
  const pass = ref<ParticipantPass | null>(null)
  const notes = ref<ParticipantNote[]>([])
  const loading = ref(false)

  const isLoggedIn = computed(() => Boolean(token.value && pass.value))

  async function lookup(query = '') {
    const res = await apiRequest<ParticipantLookupItem[]>(
      `/api/public/participants/lookup?q=${encodeURIComponent(query)}`
    )
    return res.data
  }

  /**
   * First check-in on this phone: claims the chosen name. `checkinCode` comes
   * from the dynamic QR at the venue (/checkin?k=...). The server records the
   * committee's active session.
   */
  async function selfCheckIn(participantId: number, checkinCode: string) {
    loading.value = true
    try {
      const res = await apiRequest<ParticipantPass & { checked_in_session?: string }>('/api/public/checkin/self', {
        method: 'POST',
        body: JSON.stringify({
          participant_id: participantId,
          checkin_code: checkinCode,
        }),
      })
      pass.value = res.data
      token.value = res.data.qr_token
      localStorage.setItem(TOKEN_STORAGE_KEY, res.data.qr_token)
      return res
    } finally {
      loading.value = false
    }
  }

  /** Later check-ins (e.g. the night session) from the phone that holds the pass. */
  async function checkInWithToken(checkinCode: string) {
    if (!token.value) throw new Error('Silakan pilih nama peserta terlebih dahulu')
    loading.value = true
    try {
      const res = await apiRequest<ParticipantPass & { checked_in_session?: string }>('/api/public/checkin/self', {
        method: 'POST',
        body: JSON.stringify({
          qr_token: token.value,
          checkin_code: checkinCode,
        }),
      })
      pass.value = res.data
      return res
    } finally {
      loading.value = false
    }
  }

  async function refreshPass(overrideToken?: string) {
    const t = overrideToken || token.value
    if (!t) return null
    loading.value = true
    try {
      const res = await apiRequest<ParticipantPass>(`/api/public/pass/${encodeURIComponent(t)}`)
      pass.value = res.data
      token.value = res.data.qr_token
      localStorage.setItem(TOKEN_STORAGE_KEY, res.data.qr_token)
      return res.data
    } catch (e) {
      // Only forget the stored pass when the server says the token is unknown.
      // Network blips / server errors must not log the participant out, since
      // an already checked-in participant cannot re-select their name.
      if (e instanceof ApiError && e.status === 404) {
        if (t === token.value) clearSession()
        return null
      }
      throw e
    } finally {
      loading.value = false
    }
  }

  async function fetchNotes() {
    if (!token.value) return
    const res = await apiRequest<ParticipantNote[]>(`/api/public/notes/${encodeURIComponent(token.value)}`)
    notes.value = res.data
  }

  async function saveNote(payload: {
    id?: number
    note_type: 'SESSION_NOTE' | 'RESOLUTION_2027'
    session_ref?: string
    content: string
    show_on_wall?: boolean
  }) {
    if (!token.value) throw new Error('Silakan pilih nama peserta terlebih dahulu')
    await apiRequest(`/api/public/notes/${encodeURIComponent(token.value)}`, {
      method: 'POST',
      body: JSON.stringify(payload),
    })
    await fetchNotes()
  }

  async function deleteNote(noteId: number) {
    if (!token.value) throw new Error('Silakan pilih nama peserta terlebih dahulu')
    await apiRequest(`/api/public/notes/${encodeURIComponent(token.value)}/${noteId}`, {
      method: 'DELETE',
    })
    await fetchNotes()
  }

  async function reactPhoto(photoId: number, emoji: ReactionCode) {
    if (!token.value) throw new Error('Silakan absen terlebih dahulu untuk memberi apresiasi')
    return apiRequest(`/api/public/photos/${photoId}/react`, {
      method: 'POST',
      body: JSON.stringify({ qr_token: token.value, emoji }),
    })
  }

  /** Moves one of the participant's own Instan photos to the committee "Sampah". */
  async function trashPhoto(photoId: number) {
    if (!token.value) throw new Error('Silakan absen terlebih dahulu')
    return apiRequest(`/api/public/photos/${photoId}/trash`, {
      method: 'POST',
      body: JSON.stringify({ qr_token: token.value }),
    })
  }

  function clearSession() {
    token.value = ''
    pass.value = null
    notes.value = []
    localStorage.removeItem(TOKEN_STORAGE_KEY)
  }

  return {
    token,
    pass,
    notes,
    loading,
    isLoggedIn,
    lookup,
    selfCheckIn,
    checkInWithToken,
    refreshPass,
    fetchNotes,
    saveNote,
    deleteNote,
    reactPhoto,
    trashPhoto,
    clearSession,
  }
})
