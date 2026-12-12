import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { apiRequest } from '../api/client'

const ADMIN_TOKEN_KEY = 'elokhub_admin_token'

export const useAdminStore = defineStore('admin', () => {
  const token = ref<string>(localStorage.getItem(ADMIN_TOKEN_KEY) || '')
  const dashboard = ref<any>(null)
  const participants = ref<any[]>([])
  const rooms = ref<any[]>([])
  const rundown = ref<any[]>([])
  const quizQuestions = ref<any[]>([])
  const materials = ref<any[]>([])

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

  async function toggleAttendance(participantId: number, sessionCode: 'MORNING' | 'NIGHT', present: boolean) {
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
    await fetchDashboard()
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
    const res = await apiRequest(
      '/api/admin/timekeeper/control',
      {
        method: 'POST',
        body: JSON.stringify(payload),
      },
      token.value
    )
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
    return res.data
  }

  return {
    token,
    dashboard,
    participants,
    rooms,
    rundown,
    quizQuestions,
    materials,
    isAuthenticated,
    login,
    logout,
    fetchDashboard,
    fetchParticipants,
    fetchRooms,
    fetchRundown,
    fetchQuizQuestions,
    fetchMaterials,
    toggleAttendance,
    updateSettings,
    updateRoomHandover,
    controlTimekeeper,
    controlQuiz,
  }
})
