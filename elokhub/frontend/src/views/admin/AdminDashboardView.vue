<script setup lang="ts">
import { ref, computed, defineAsyncComponent, onMounted, onUnmounted } from 'vue'
import { useRouter, RouterLink } from 'vue-router'
import QRCode from 'qrcode'
import { useAdminStore } from '../../stores/admin'
import { useEventStore } from '../../stores/event'
import { usePanitiaTheme } from '../../composables/useTheme'
import { useCheckinQR } from '../../composables/useCheckinQR'
import { confirmAction } from '../../composables/useConfirmDialog'
import { apiRequest } from '../../api/client'
const HubThemeEditorModal = defineAsyncComponent(() => import('../../components/HubThemeEditorModal.vue'))
import type { QuizPayload } from '../../types/elok'
import {
  PhShieldCheck,
  PhKey,
  PhTimer,
  PhTrophy,
  PhFolderOpen,
  PhQrCode,
  PhSignOut,
  PhDownloadSimple,
  PhPlay,
  PhPause,
  PhArrowCounterClockwise,
  PhEye,
  PhEyeSlash,
  PhTrash,
  PhMonitorPlay,
  PhPalette,
  PhPlus,
  PhPencilSimple,
  PhX,
  PhCamera,
  PhAperture,
  PhCalendarCheck,
  PhSlidersHorizontal,
  PhSun,
  PhMoon,
  PhArrowClockwise,
  PhArrowSquareOut,
  PhDeviceMobile,
  PhLockKey,
} from '@phosphor-icons/vue'

const router = useRouter()
const adminStore = useAdminStore()
const eventStore = useEventStore()
const { isDark, toggleTheme } = usePanitiaTheme()
const showThemeModal = ref(false)

type RoleKey = 'acara' | 'operator' | 'dokumentasi'
type AdminTab = 'overview' | 'attendance' | 'rooms' | 'timekeeper' | 'stage' | 'quiz' | 'materials' | 'dokumentasi'
const activeRole = ref<RoleKey>('acara')
const activeTab = ref<AdminTab>('overview')

const ROLE_CONFIG: Record<RoleKey, { title: string; subtitle: string; defaultTab: AdminTab; tabs: { id: AdminTab; label: string }[] }> = {
  acara: {
    title: 'Acara',
    subtitle: 'Presensi, Kamar & Timer',
    defaultTab: 'overview',
    tabs: [
      { id: 'overview', label: 'Pengaturan' },
      { id: 'attendance', label: 'Peserta' },
      { id: 'rooms', label: 'Kamar' },
      { id: 'timekeeper', label: 'Timer' },
    ],
  },
  operator: {
    title: 'Operator',
    subtitle: 'Proyektor, Quiz & Materi',
    defaultTab: 'stage',
    tabs: [
      { id: 'stage', label: 'Proyektor' },
      { id: 'quiz', label: 'Quiz' },
      { id: 'materials', label: 'Materi' },
    ],
  },
  dokumentasi: {
    title: 'Dokumentasi',
    subtitle: 'Galeri & Photo Wall',
    defaultTab: 'dokumentasi',
    tabs: [],
  },
}

function selectRole(role: RoleKey) {
  activeRole.value = role
  activeTab.value = ROLE_CONFIG[role].defaultTab
}

// Stage Operator State
const stageMode = ref('PPT_SLIDE')

// Overview & Live Settings
const settingsDraft = ref<Record<string, string>>({})
const contactsDraft = ref<{ name: string; role: string; phone: string }[]>([])
// Dynamic attendance QR (card on the overview tab; full screen at /admin/qr-absen)
const checkinQR = useCheckinQR(320)
const QR_ROTATE_CHOICES = [10, 15, 20]
const qrPreviewParticipant = ref<any>(null)
const resettingDevice = ref(false)
const showPhotoTrash = ref(false)
const qrPreviewDataUrl = ref('')
const searchParticipant = ref('')
const attendanceFilter = ref<'ALL' | 'UNCHECKED_MORNING' | 'UNCHECKED_NIGHT'>('ALL')
const statusMsg = ref('')
const statusIsError = ref(false)
const nowMs = ref(Date.now())
const quizLiveState = ref<QuizPayload | null>(null)
let adminTicker: number | null = null

const adminRemSec = computed(() => {
  const st = eventStore.timer
  if (st.status === 'RUNNING' && st.ends_at_unix_ms > 0) {
    return Math.max(0, Math.ceil((st.ends_at_unix_ms - nowMs.value) / 1000))
  }
  return Math.max(0, st.remaining_sec || 0)
})

const formattedAdminTime = computed(() => {
  const m = Math.floor(adminRemSec.value / 60)
  const s = adminRemSec.value % 60
  return `${String(m).padStart(2, '0')}:${String(s).padStart(2, '0')}`
})

// Participant Modal (Add / Edit)
const showParticipantModal = ref(false)
const participantForm = ref<any>({
  id: 0,
  full_name: '',
  gender: 'L',
  participant_type: 'TIM_ELOK',
  arrival_slot: 'PAGI',
  division: 'Operational',
  role_title: '',
  committee_notes: '',
  table_label: '',
  hall_name: '',
  hall_floor: '',
  room_number: '',
  room_floor: '',
  room_notes: '',
  children_count: 0,
  is_staying: true,
})

// Rundown Edit Modal
const editingRundown = ref<any>(null)

// Timekeeper
const customCue = ref('')

// New Material Upload
const matTitle = ref('')
const matCategory = ref('Materi Paparan')
const matDesc = ref('')
const matPublic = ref(true)
const matLink = ref('')
const matFile = ref<File | null>(null)
const uploadingMat = ref(false)

// Official Photo Upload (FG Andra / Panitia)
const officialPhotoFile = ref<File | null>(null)
const officialPhotoCaption = ref('')
const officialPhotoCat = ref('Dokumentasi Panitia')
const uploadingPhoto = ref(false)

// New Quiz Question
const newQ = ref({
  sort_order: 0,
  question_text: '',
  option_a: '',
  option_b: '',
  option_c: '',
  option_d: '',
  correct_option: 'A',
  time_limit_sec: 20,
})

const filteredParticipants = computed(() => {
  const q = searchParticipant.value.trim().toLowerCase()
  return adminStore.participants.filter((p) => {
    const matchText = !q || p.full_name.toLowerCase().includes(q) || p.division.toLowerCase().includes(q)
    if (!matchText) return false
    if (attendanceFilter.value === 'UNCHECKED_MORNING') return !p.morning_checked_in
    if (attendanceFilter.value === 'UNCHECKED_NIGHT') return !p.night_checked_in
    return true
  })
})

function notify(msg: string, isError = false) {
  statusMsg.value = msg
  statusIsError.value = isError
  setTimeout(() => {
    if (statusMsg.value === msg) statusMsg.value = ''
  }, 5500)
}

async function refreshQuizLiveState() {
  try {
    const res = await apiRequest<QuizPayload>('/api/public/quiz/state')
    quizLiveState.value = res.data
  } catch {
    // ignore transient fetch error
  }
}

async function loadAll() {
  await Promise.all([
    adminStore.fetchDashboard(),
    adminStore.fetchParticipants(),
    adminStore.fetchRooms(),
    adminStore.fetchRundown(),
    adminStore.fetchQuizQuestions(),
    adminStore.fetchMaterials(),
    adminStore.fetchPPTDecks(),
    adminStore.fetchAdminPhotos(),
    adminStore.fetchTrashedPhotos(),
    eventStore.fetchEventInfo(),
    refreshQuizLiveState(),
  ])
  const s = adminStore.dashboard?.settings || {}
  settingsDraft.value = {
    live_announcement: s.live_announcement || '',
    default_hall_name: s.default_hall_name || '',
    default_hall_floor: s.default_hall_floor || '',
    dining_location: s.dining_location || '',
    prayer_location: s.prayer_location || '',
    luggage_location: s.luggage_location || '',
    checkout_info: s.checkout_info || '',
    dresscode_day: s.dresscode_day || '',
    dresscode_night: s.dresscode_night || '',
    yel_yel_lyrics: s.yel_yel_lyrics || '',
    gdrive_documentation_url: s.gdrive_documentation_url || '',
    event_dates: s.event_dates || '',
  }
  try {
    const parsed = JSON.parse(s.contacts_json || '[]')
    contactsDraft.value = Array.isArray(parsed)
      ? parsed.map((c: any) => ({ name: String(c.name || ''), role: String(c.role || ''), phone: String(c.phone || '') }))
      : []
  } catch {
    contactsDraft.value = []
  }
  if (eventStore.stage) {
    stageMode.value = eventStore.stage.mode
  }
}

async function rotateCheckinQR() {
  const ok = await confirmAction({
    title: 'Ganti QR Absen Sekarang?',
    message: 'QR lama (termasuk screenshot yang beredar) langsung tidak berlaku.',
    confirmLabel: 'Ganti QR',
    variant: 'warning',
  })
  if (!ok) return
  try {
    notify((await checkinQR.rotateNow()) || 'QR absen diganti.')
  } catch (e: any) {
    notify(e.message || 'Gagal mengganti QR absen', true)
  }
}

async function changeCheckinQRMinutes(e: Event) {
  const m = Number((e.target as HTMLSelectElement).value)
  try {
    await checkinQR.setRotateMinutes(m)
    notify(`QR Absen kini berganti otomatis tiap ${m} menit.`)
  } catch (err: any) {
    notify(err.message || 'Gagal mengubah durasi QR', true)
  }
}

async function setStageMode(mode: string) {
  try {
    const res = await adminStore.controlStage({ mode })
    stageMode.value = res?.mode || mode
    notify(`Layar Proyektor (/stage) → ${stageMode.value}`)
  } catch (e: any) {
    notify(e.message || 'Gagal mengganti layar proyektor', true)
  }
}

async function runTimerAction(payload: Record<string, any>, successMsg: string) {
  try {
    await adminStore.controlTimekeeper(payload)
    notify(successMsg)
  } catch (e: any) {
    notify(e.message || 'Gagal mengontrol timer', true)
  }
}

async function runQuizAction(action: string, questionId = 0, successMsg = 'Status quiz diperbarui!') {
  try {
    await adminStore.controlQuiz(action, questionId)
    await refreshQuizLiveState()
    notify(successMsg)
  } catch (e: any) {
    notify(e.message || 'Gagal mengontrol quiz', true)
  }
}

async function toggleSetting(key: string, currentVal: string) {
  try {
    const next = currentVal === 'true' ? 'false' : 'true'
    await adminStore.updateSettings({ [key]: next })
    notify(`Pengaturan ${key} diubah ke ${next}`)
  } catch (e: any) {
    notify(e.message || 'Gagal mengubah pengaturan', true)
  }
}

function addLOContact() {
  contactsDraft.value.push({ name: '', role: 'LO Acara', phone: '' })
}

function removeLOContact(idx: number) {
  contactsDraft.value.splice(idx, 1)
}

async function openParticipantQR(p: any) {
  qrPreviewParticipant.value = p
  const url = `${window.location.origin}/p/${p.qr_token}`
  qrPreviewDataUrl.value = await QRCode.toDataURL(url, {
    width: 320,
    margin: 2,
    color: { dark: '#2B0942', light: '#FFFFFF' },
  })
}

// "Pindah Perangkat": the participant lost their phone/browser data (or someone
// else took their name). A new token is issued; the old phone stops working and
// the participant scans the new personal QR shown in the modal.
async function resetParticipantDevice() {
  const p = qrPreviewParticipant.value
  if (!p) return
  const ok = await confirmAction({
    title: `Pindahkan Kartu ${p.full_name}?`,
    message:
      'HP lama langsung tidak bisa membuka kartu ini lagi.\n\n' +
      'Setelah itu minta peserta scan QR pribadi yang muncul.',
    confirmLabel: 'Pindahkan Perangkat',
    variant: 'warning',
  })
  if (!ok) return
  resettingDevice.value = true
  try {
    const res = await adminStore.resetParticipantDevice(p.id)
    const updated = adminStore.participants.find((x: any) => x.id === p.id) || { ...p, qr_token: res.data.qr_token }
    await openParticipantQR(updated)
    notify(res.message)
  } catch (e: any) {
    notify(e.message || 'Gagal memindahkan perangkat', true)
  } finally {
    resettingDevice.value = false
  }
}

async function saveQuickSettings() {
  try {
    const cleanedContacts = contactsDraft.value
      .filter((c) => c.name.trim() || c.phone.trim())
      .map((c) => ({ name: c.name.trim(), role: c.role.trim(), phone: c.phone.trim() }))
    await adminStore.updateSettings({
      ...settingsDraft.value,
      contacts_json: JSON.stringify(cleanedContacts),
    })
    notify('Seluruh pengaturan & info acara berhasil disimpan & disiarkan!')
  } catch (e: any) {
    notify(e.message || 'Gagal menyimpan pengaturan', true)
  }
}

async function switchCheckinSession(sess: 'MORNING' | 'NIGHT') {
  try {
    await adminStore.updateSettings({ active_checkin_session: sess })
    notify(`Sesi presensi aktif: ${sess}`)
  } catch (e: any) {
    notify(e.message || 'Gagal mengganti sesi presensi', true)
  }
}

function openAddParticipant() {
  participantForm.value = {
    id: 0,
    full_name: '',
    gender: 'L',
    participant_type: 'TIM_ELOK',
    arrival_slot: 'PAGI',
    division: 'Operational',
    role_title: '',
    committee_notes: '',
    table_label: '',
    hall_name: '',
    hall_floor: '',
    room_number: '',
    room_floor: '',
    room_notes: '',
    children_count: 0,
    is_staying: true,
  }
  showParticipantModal.value = true
}

function openEditParticipant(p: any) {
  participantForm.value = { ...p }
  showParticipantModal.value = true
}

async function submitParticipant() {
  try {
    await adminStore.saveParticipant(participantForm.value)
    showParticipantModal.value = false
    notify('Data peserta disimpan!')
  } catch (e: any) {
    notify(e.message || 'Gagal menyimpan peserta', true)
  }
}

async function removeParticipant(p: any) {
  const ok = await confirmAction({
    title: 'Hapus Peserta?',
    message: `Hapus peserta "${p.full_name}" dari daftar?`,
    confirmLabel: 'Hapus',
    variant: 'danger',
  })
  if (!ok) return
  try {
    await adminStore.deleteParticipant(p.id)
    notify(`Peserta ${p.full_name} dihapus`)
  } catch (e: any) {
    notify(e.message || 'Gagal menghapus peserta', true)
  }
}

async function saveRundownEdit() {
  if (!editingRundown.value) return
  try {
    await adminStore.updateRundownItem(editingRundown.value.id, editingRundown.value)
    editingRundown.value = null
    notify('Jadwal rundown diperbarui!')
  } catch (e: any) {
    notify(e.message || 'Gagal memperbarui rundown', true)
  }
}

async function saveRoom(rm: any, status: string) {
  try {
    await adminStore.updateRoomHandover(rm.room_number, {
      physical_room_number: rm.physical_room_number,
      bed_type: rm.bed_type,
      status,
      picked_up_by_name: rm.picked_up_by_name,
      // Default the returner to whoever picked the key up, but only when returning.
      returned_by_name: status === 'RETURNED' ? rm.returned_by_name || rm.picked_up_by_name : rm.returned_by_name,
      notes: rm.notes,
    })
    notify(`Kamar ${rm.room_number} diperbarui (${status})`)
  } catch (e: any) {
    notify(e.message || 'Gagal menyimpan data kamar', true)
  }
}

async function selectRundownForTimer(item: any, switchToLiveAgenda = false) {
  try {
    await apiRequest(`/api/admin/rundown/${item.id}/activate`, { method: 'POST' }, adminStore.token)
    await adminStore.controlTimekeeper({
      action: 'set_session',
      session_title: item.public_title || item.title,
      pic_label: item.pic_label,
      duration_sec: (item.duration_mins || 15) * 60,
    })
    if (switchToLiveAgenda) {
      await setStageMode('LIVE_AGENDA')
    }
    await adminStore.fetchRundown()
    notify(`Timer disetel ke: ${item.title} (${item.duration_mins} mnt)`)
  } catch (e: any) {
    notify(e.message || 'Gagal menyetel sesi timer', true)
  }
}

async function handleMaterialSubmit() {
  uploadingMat.value = true
  try {
    const fd = new FormData()
    fd.append('title', matTitle.value)
    fd.append('category', matCategory.value)
    fd.append('description', matDesc.value)
    fd.append('is_public', matPublic.value ? 'true' : 'false')
    if (matFile.value) {
      fd.append('file', matFile.value)
    } else if (matLink.value.trim()) {
      fd.append('external_url', matLink.value.trim())
    }
    await apiRequest('/api/admin/materials', { method: 'POST', body: fd }, adminStore.token)
    matTitle.value = ''
    matDesc.value = ''
    matLink.value = ''
    matFile.value = null
    await Promise.all([adminStore.fetchMaterials(), adminStore.fetchDashboard()])
    notify('Materi/bahan berhasil ditambahkan!')
  } catch (e: any) {
    notify(e.message || 'Gagal mengunggah materi', true)
  } finally {
    uploadingMat.value = false
  }
}

async function deleteMaterial(id: number) {
  const ok = await confirmAction({
    title: 'Hapus Materi?',
    message: 'Materi/bahan ini akan dihapus dari daftar publik & panitia.',
    confirmLabel: 'Hapus',
    variant: 'danger',
  })
  if (!ok) return
  try {
    await apiRequest(`/api/admin/materials/${id}`, { method: 'DELETE' }, adminStore.token)
    await Promise.all([adminStore.fetchMaterials(), adminStore.fetchDashboard()])
    notify('Materi dihapus.')
  } catch (e: any) {
    notify(e.message || 'Gagal menghapus materi', true)
  }
}

async function exportAttendanceCSV() {
  try {
    const res = await fetch('/api/admin/attendance/export', {
      headers: { Authorization: `Bearer ${adminStore.token}` },
    })
    if (!res.ok) {
      throw new Error('Gagal mengunduh CSV presensi')
    }
    const blob = await res.blob()
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = 'presensi-elokhub.csv'
    document.body.appendChild(a)
    a.click()
    document.body.removeChild(a)
    URL.revokeObjectURL(url)
  } catch (e: any) {
    notify(e.message || 'Gagal mengunduh CSV', true)
  }
}

async function handleOfficialPhotoUpload() {
  if (!officialPhotoFile.value) return
  uploadingPhoto.value = true
  try {
    const fd = new FormData()
    fd.append('photo', officialPhotoFile.value)
    fd.append('caption', officialPhotoCaption.value)
    fd.append('category', officialPhotoCat.value)
    fd.append('uploader_name', 'FG Andra / Panitia')
    await apiRequest('/api/admin/photos', { method: 'POST', body: fd }, adminStore.token)
    officialPhotoFile.value = null
    officialPhotoCaption.value = ''
    await Promise.all([adminStore.fetchAdminPhotos(), eventStore.fetchPhotos(), adminStore.fetchDashboard()])
    notify('Foto resmi diunggah ke Galeri & /stage!')
  } catch (e: any) {
    notify(e.message || 'Gagal mengunggah foto resmi', true)
  } finally {
    uploadingPhoto.value = false
  }
}

async function saveQuizQuestion() {
  try {
    await apiRequest(
      '/api/admin/quiz/questions',
      { method: 'POST', body: JSON.stringify(newQ.value) },
      adminStore.token
    )
    newQ.value.question_text = ''
    newQ.value.option_a = ''
    newQ.value.option_b = ''
    newQ.value.option_c = ''
    newQ.value.option_d = ''
    await adminStore.fetchQuizQuestions()
    notify('Soal quiz ditambahkan!')
  } catch (e: any) {
    notify(e.message || 'Gagal menambahkan soal quiz', true)
  }
}

async function togglePhotoApprove(ph: any) {
  try {
    await apiRequest(
      `/api/admin/photos/${ph.id}/visibility`,
      { method: 'PUT', body: JSON.stringify({ is_approved: !ph.is_approved }) },
      adminStore.token
    )
    await Promise.all([adminStore.fetchAdminPhotos(), eventStore.fetchPhotos()])
    notify(ph.is_approved ? 'Foto disembunyikan dari publik.' : 'Foto ditampilkan kembali.')
  } catch (e: any) {
    notify(e.message || 'Gagal mengubah visibilitas foto', true)
  }
}

async function deletePhoto(id: number) {
  const ok = await confirmAction({
    title: 'Pindahkan Foto ke Sampah?',
    message: 'Foto hilang dari Galeri & Photo Wall, tapi masih bisa dipulihkan.',
    confirmLabel: 'Pindahkan',
    variant: 'warning',
  })
  if (!ok) return
  try {
    await apiRequest(`/api/admin/photos/${id}`, { method: 'DELETE' }, adminStore.token)
    await Promise.all([
      adminStore.fetchAdminPhotos(),
      adminStore.fetchTrashedPhotos(),
      eventStore.fetchPhotos(),
      adminStore.fetchDashboard(),
    ])
    notify('Foto dipindahkan ke Sampah.')
  } catch (e: any) {
    notify(e.message || 'Gagal menghapus foto', true)
  }
}

async function restoreTrashedPhoto(id: number) {
  try {
    await adminStore.restorePhoto(id)
    await adminStore.fetchDashboard()
    notify('Foto dipulihkan ke Galeri.')
  } catch (e: any) {
    notify(e.message || 'Gagal memulihkan foto', true)
  }
}

async function purgeTrashedPhoto(id: number) {
  const ok = await confirmAction({
    title: 'Hapus Foto Permanen?',
    message: 'File foto dihapus dari server dan tidak bisa dikembalikan.',
    confirmLabel: 'Hapus Permanen',
    variant: 'danger',
  })
  if (!ok) return
  try {
    await adminStore.purgePhoto(id)
    notify('Foto dihapus permanen.')
  } catch (e: any) {
    notify(e.message || 'Gagal menghapus foto permanen', true)
  }
}

async function handleLogout() {
  await adminStore.logout()
  router.push('/')
}

async function handleUnauthorizedEvent() {
  await adminStore.logout()
  router.replace('/admin/login')
}

onMounted(async () => {
  if (!adminStore.isAuthenticated) {
    router.replace('/admin/login')
    return
  }
  window.addEventListener('elokhub:unauthorized', handleUnauthorizedEvent)
  try {
    await loadAll()
    eventStore.connectSSE({
      onStageUpdated: () => {
        if (eventStore.stage) {
          stageMode.value = eventStore.stage.mode
        }
      },
      onQuizUpdated: refreshQuizLiveState,
      onWallUpdated: () => {
        adminStore.fetchAdminPhotos()
        adminStore.fetchDashboard()
      },
      onAttendanceUpdated: () => adminStore.fetchDashboard(),
    })
    adminTicker = window.setInterval(() => {
      nowMs.value = Date.now()
    }, 500)
  } catch (e: any) {
    notify(e?.message || 'Sebagian data gagal dimuat, silakan muat ulang', true)
  }
})

onUnmounted(() => {
  window.removeEventListener('elokhub:unauthorized', handleUnauthorizedEvent)
  if (adminTicker) clearInterval(adminTicker)
})
</script>

<template>
  <div
    class="panitia-studio min-h-[100dvh] p-3 sm:p-6 pb-16 transition-colors duration-200"
    :class="isDark ? 'panitia-dark' : 'panitia-light'"
  >
    <div class="max-w-6xl mx-auto space-y-4">
      <!-- Top Bar (Clean Header + Screen Launcher Strip) -->
      <div style="--d: 0ms" class="elok-card-in bg-white rounded-2xl border border-[#DCDFF2] p-4 space-y-3 shadow-xs">
        <div class="flex items-center justify-between gap-3">
          <div class="flex items-center gap-3 min-w-0">
            <div class="w-10 h-10 rounded-xl elok-purple-grad text-white flex items-center justify-center shrink-0">
              <PhShieldCheck :size="22" weight="duotone" class="elok-float" />
            </div>
            <div class="min-w-0">
              <h1 class="text-base sm:text-lg font-extrabold truncate">Panel Panitia</h1>
            </div>
          </div>

          <div class="flex items-center gap-2 shrink-0">
            <button
              type="button"
              title="Ubah tema warna ElokHub (Peserta)"
              class="px-3 py-2 rounded-xl border border-[#DCDFF2] bg-white hover:bg-[#F4F2FA] text-[#661190] text-xs font-bold flex items-center gap-1.5 whitespace-nowrap transition-colors"
              @click="showThemeModal = true"
            >
              <PhPalette :size="15" weight="duotone" />
              <span>Tema Hub</span>
            </button>
            <button
              type="button"
              :title="isDark ? 'Tema Terang' : 'Tema Gelap'"
              class="px-3 py-2 rounded-xl border border-[#DCDFF2] bg-white hover:bg-[#F4F2FA] text-[#661190] text-xs font-bold flex items-center gap-1.5 whitespace-nowrap transition-colors"
              @click="toggleTheme"
            >
              <PhSun v-if="isDark" :size="15" weight="duotone" />
              <PhMoon v-else :size="15" weight="duotone" />
              <span>{{ isDark ? 'Terang' : 'Gelap' }}</span>
            </button>
            <button
              @click="handleLogout"
              class="px-3 py-2 rounded-xl border border-[#DCDFF2] hover:bg-rose-50 hover:text-rose-700 hover:border-rose-200 text-[#6B5B7B] text-xs font-bold flex items-center gap-1.5 shrink-0 whitespace-nowrap transition-colors"
            >
              <PhSignOut :size="15" weight="bold" /> Keluar
            </button>
          </div>
        </div>

        <div class="pt-3 border-t border-[#DCDFF2]/70 flex flex-wrap items-center justify-between gap-2 text-xs">
          <div class="flex flex-wrap items-center gap-2">
            <RouterLink
              to="/operator"
              class="px-3.5 py-2 rounded-xl elok-purple-grad text-white font-bold flex items-center gap-1.5 shadow-xs whitespace-nowrap"
            >
              <PhSlidersHorizontal :size="16" weight="duotone" /> Operator
            </RouterLink>
            <RouterLink
              to="/stage"
              target="_blank"
              class="px-3.5 py-2 rounded-xl bg-[#2B0942] text-[#FDE68A] font-bold flex items-center gap-1.5 shadow-xs whitespace-nowrap"
            >
              <PhMonitorPlay :size="16" weight="duotone" /> Proyektor
            </RouterLink>

            <div class="inline-flex items-center rounded-xl bg-[#F4F2FA] p-1 gap-1 border border-[#DCDFF2]/80">
              <RouterLink
                to="/wall"
                target="_blank"
                class="px-2.5 py-1.5 rounded-lg hover:bg-white text-[#661190] font-bold flex items-center gap-1.5 whitespace-nowrap transition-colors"
              >
                <PhAperture :size="14" weight="duotone" /> Photo Wall
              </RouterLink>
              <RouterLink
                to="/stage-timer"
                target="_blank"
                class="px-2.5 py-1.5 rounded-lg hover:bg-white text-[#661190] font-bold flex items-center gap-1.5 whitespace-nowrap transition-colors"
              >
                <PhTimer :size="14" weight="duotone" /> Timer
              </RouterLink>
              <RouterLink
                to="/stage-quiz"
                target="_blank"
                class="px-2.5 py-1.5 rounded-lg hover:bg-white text-[#661190] font-bold flex items-center gap-1.5 whitespace-nowrap transition-colors"
              >
                <PhTrophy :size="14" weight="duotone" /> Quiz
              </RouterLink>
            </div>
          </div>

          <div class="flex items-center gap-2 px-3 py-1.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2] text-[11px] font-bold text-[#661190]">
            <span class="w-2 h-2 rounded-full" :class="eventStore.sseConnected ? 'bg-emerald-500 animate-pulse' : 'bg-amber-500'"></span>
            <span class="tabular-nums">Timer: {{ formattedAdminTime }} ({{ eventStore.timer.status === 'RUNNING' ? 'Jalan' : eventStore.timer.status === 'PAUSED' ? 'Jeda' : 'Siap' }})</span>
          </div>
        </div>
      </div>

      <!-- Bento Stats -->
      <div v-if="adminStore.dashboard" class="elok-stagger grid grid-cols-2 lg:grid-cols-4 gap-3">
        <div class="elok-hover-lift bg-white p-4 rounded-2xl border border-[#DCDFF2] shadow-xs">
          <div class="text-xs text-[#6B5B7B] font-semibold">Presensi Pagi</div>
          <div class="text-2xl font-extrabold text-[#661190] mt-1">
            {{ adminStore.dashboard.morning_count }} / {{ adminStore.dashboard.tim_elok_count || adminStore.dashboard.total_participants }}
          </div>
          <div class="text-[11px] text-[#6B5B7B] mt-1">
            Tim Elok: {{ adminStore.dashboard.tim_elok_count }} · Pendamping: {{ adminStore.dashboard.pendamping_count }}
          </div>
        </div>
        <div class="elok-hover-lift bg-white p-4 rounded-2xl border border-[#DCDFF2] shadow-xs">
          <div class="text-xs text-[#6B5B7B] font-semibold">Presensi Malam</div>
          <div class="text-2xl font-extrabold text-[#911CCB] mt-1">
            {{ adminStore.dashboard.night_count }} / {{ adminStore.dashboard.tim_elok_count || adminStore.dashboard.total_participants }}
          </div>
          <div class="text-[11px] text-[#6B5B7B] mt-1">Sesi aktif: {{ adminStore.dashboard.settings?.active_checkin_session === 'NIGHT' ? 'Malam' : 'Pagi' }}</div>
        </div>
        <div class="elok-hover-lift bg-white p-4 rounded-2xl border border-[#DCDFF2] shadow-xs">
          <div class="text-xs text-[#6B5B7B] font-semibold">Kamar</div>
          <div class="text-2xl font-extrabold text-[#661190] mt-1">
            {{ adminStore.dashboard.handed_rooms }} / {{ adminStore.dashboard.total_rooms }}
          </div>
          <div class="text-[11px] text-[#6B5B7B] mt-1">Check-out: {{ adminStore.dashboard.returned_rooms }}</div>
        </div>
        <div class="elok-hover-lift bg-white p-4 rounded-2xl border border-[#DCDFF2] shadow-xs">
          <div class="text-xs text-[#6B5B7B] font-semibold">Foto &amp; Materi</div>
          <div class="text-2xl font-extrabold text-[#661190] mt-1">
            {{ adminStore.dashboard.photos_count }} Foto
          </div>
          <div class="text-[11px] text-[#6B5B7B] mt-1">
            {{ adminStore.dashboard.materials_count }} Materi · {{ adminStore.dashboard.resolutions_count }} Resolusi
          </div>
        </div>
      </div>

      <!-- Role Workspace Switcher (Acara · Operator · Dokumentasi) -->
      <div style="--d: 160ms" class="elok-card-in bg-white rounded-2xl border border-[#DCDFF2] p-3 space-y-3 shadow-xs">
        <div class="grid grid-cols-1 sm:grid-cols-3 gap-2.5">
          <button
            @click="selectRole('acara')"
            class="p-3 rounded-2xl border text-left transition-all flex items-center gap-3"
            :class="activeRole === 'acara' ? 'elok-purple-grad text-white border-transparent shadow-sm' : 'bg-[#F4F2FA] border-[#DCDFF2] hover:border-[#911CCB]'"
          >
            <div class="w-10 h-10 rounded-xl flex items-center justify-center shrink-0" :class="activeRole === 'acara' ? 'bg-white/20 text-white' : 'bg-white text-[#661190]'">
              <PhCalendarCheck :size="22" weight="duotone" />
            </div>
            <div class="min-w-0">
              <div class="text-xs font-extrabold truncate">{{ ROLE_CONFIG.acara.title }}</div>
              <div class="text-[11px] truncate" :class="activeRole === 'acara' ? 'text-[#E9D5FF]' : 'text-[#6B5B7B]'">
                {{ ROLE_CONFIG.acara.subtitle }}
              </div>
            </div>
          </button>

          <button
            @click="selectRole('operator')"
            class="p-3 rounded-2xl border text-left transition-all flex items-center gap-3"
            :class="activeRole === 'operator' ? 'elok-purple-grad text-white border-transparent shadow-sm' : 'bg-[#F4F2FA] border-[#DCDFF2] hover:border-[#911CCB]'"
          >
            <div class="w-10 h-10 rounded-xl flex items-center justify-center shrink-0" :class="activeRole === 'operator' ? 'bg-white/20 text-white' : 'bg-white text-[#661190]'">
              <PhMonitorPlay :size="22" weight="duotone" />
            </div>
            <div class="min-w-0">
              <div class="text-xs font-extrabold truncate">{{ ROLE_CONFIG.operator.title }}</div>
              <div class="text-[11px] truncate" :class="activeRole === 'operator' ? 'text-[#E9D5FF]' : 'text-[#6B5B7B]'">
                {{ ROLE_CONFIG.operator.subtitle }}
              </div>
            </div>
          </button>

          <button
            @click="selectRole('dokumentasi')"
            class="p-3 rounded-2xl border text-left transition-all flex items-center gap-3"
            :class="activeRole === 'dokumentasi' ? 'elok-purple-grad text-white border-transparent shadow-sm' : 'bg-[#F4F2FA] border-[#DCDFF2] hover:border-[#911CCB]'"
          >
            <div class="w-10 h-10 rounded-xl flex items-center justify-center shrink-0" :class="activeRole === 'dokumentasi' ? 'bg-white/20 text-white' : 'bg-white text-[#661190]'">
              <PhCamera :size="22" weight="duotone" />
            </div>
            <div class="min-w-0">
              <div class="text-xs font-extrabold truncate">{{ ROLE_CONFIG.dokumentasi.title }}</div>
              <div class="text-[11px] truncate" :class="activeRole === 'dokumentasi' ? 'text-[#E9D5FF]' : 'text-[#6B5B7B]'">
                {{ ROLE_CONFIG.dokumentasi.subtitle }}
              </div>
            </div>
          </button>
        </div>

        <!-- Sub-Menu per Role -->
        <div v-if="ROLE_CONFIG[activeRole].tabs.length > 0" class="flex flex-wrap items-center justify-between gap-2 pt-2 border-t border-[#DCDFF2]/70">
          <div class="flex flex-wrap gap-2">
            <button
              v-for="t in ROLE_CONFIG[activeRole].tabs"
              :key="t.id"
              @click="activeTab = t.id"
              class="px-3.5 py-2 rounded-xl text-xs font-bold transition-all border shrink-0"
              :class="activeTab === t.id ? 'bg-[#2B0942] text-[#FDE68A] border-transparent shadow-xs' : 'bg-[#F4F2FA] text-[#6B5B7B] border-[#DCDFF2] hover:text-[#2B0942]'"
            >
              {{ t.label }}
            </button>
          </div>

          <RouterLink
            v-if="activeRole === 'acara'"
            to="/acara"
            class="px-3.5 py-2 rounded-xl elok-purple-grad text-white text-xs font-bold flex items-center gap-1.5 whitespace-nowrap shadow-xs"
          >
            <PhCalendarCheck :size="15" weight="duotone" /> Buka Acara
          </RouterLink>
          <RouterLink
            v-if="activeRole === 'operator'"
            to="/operator"
            class="px-3.5 py-2 rounded-xl elok-purple-grad text-white text-xs font-bold flex items-center gap-1.5 whitespace-nowrap shadow-xs"
          >
            <PhSlidersHorizontal :size="15" weight="duotone" /> Buka Operator
          </RouterLink>
        </div>
      </div>

      <!-- TAB 0: KENDALI PROYEKTOR & DECK PPT -->
      <Transition name="elok-tab" mode="out-in">
      <div v-if="activeTab === 'stage'" key="adm-stage" class="elok-stagger grid grid-cols-1 lg:grid-cols-12 gap-4 text-xs">
        <div class="lg:col-span-7 bg-white rounded-2xl border border-[#DCDFF2] p-5 space-y-4">
          <div class="flex flex-wrap items-center justify-between gap-2">
            <div>
              <h2 class="text-sm font-extrabold">Proyektor</h2>
            </div>
          </div>

          <div class="p-4 rounded-2xl bg-[#F4F2FA] border border-[#DCDFF2] flex flex-wrap items-center justify-between gap-3">
            <div>
              <div class="font-extrabold text-sm text-[#2B0942]">Slide Tersimpan: {{ adminStore.pptDecks.length }} Deck</div>
            </div>
            <RouterLink
              to="/operator"
              class="px-4 py-2.5 rounded-xl elok-purple-grad text-white font-bold flex items-center gap-1.5 shadow-xs"
            >
              <PhMonitorPlay :size="16" weight="duotone" /> Buka Operator
            </RouterLink>
          </div>

          <div>
            <div class="font-bold text-[#6B5B7B] mb-2">Mode Layar</div>
            <div class="grid grid-cols-2 sm:grid-cols-4 gap-2.5">
              <button
                @click="setStageMode('WELCOME')"
                class="p-3 rounded-2xl border text-left transition-all"
                :class="stageMode === 'WELCOME' ? 'elok-purple-grad text-white border-transparent shadow-md' : 'bg-[#F4F2FA] border-[#DCDFF2] hover:border-[#911CCB]'"
              >
                <div class="font-extrabold text-sm">Welcome</div>
                <div class="text-[11px] mt-0.5" :class="stageMode === 'WELCOME' ? 'text-[#E9D5FF]' : 'text-[#6B5B7B]'">Sambutan &amp; Live Pax</div>
              </button>
              <button
                @click="setStageMode('RUNDOWN_DAY1')"
                class="p-3 rounded-2xl border text-left transition-all"
                :class="stageMode === 'RUNDOWN_DAY1' ? 'elok-purple-grad text-white border-transparent shadow-md' : 'bg-[#F4F2FA] border-[#DCDFF2] hover:border-[#911CCB]'"
              >
                <div class="font-extrabold text-sm">Rundown H1</div>
                <div class="text-[11px] mt-0.5" :class="stageMode === 'RUNDOWN_DAY1' ? 'text-[#E9D5FF]' : 'text-[#6B5B7B]'">Jadwal Hari Pertama</div>
              </button>
              <button
                @click="setStageMode('RUNDOWN_DAY2')"
                class="p-3 rounded-2xl border text-left transition-all"
                :class="stageMode === 'RUNDOWN_DAY2' ? 'elok-purple-grad text-white border-transparent shadow-md' : 'bg-[#F4F2FA] border-[#DCDFF2] hover:border-[#911CCB]'"
              >
                <div class="font-extrabold text-sm">Rundown H2</div>
                <div class="text-[11px] mt-0.5" :class="stageMode === 'RUNDOWN_DAY2' ? 'text-[#E9D5FF]' : 'text-[#6B5B7B]'">Jadwal Hari Kedua</div>
              </button>
              <button
                @click="setStageMode('LIVE_AGENDA')"
                class="p-3 rounded-2xl border text-left transition-all"
                :class="stageMode === 'LIVE_AGENDA' ? 'elok-purple-grad text-white border-transparent shadow-md' : 'bg-[#F4F2FA] border-[#DCDFF2] hover:border-[#911CCB]'"
              >
                <div class="font-extrabold text-sm">Agenda Aktif</div>
                <div class="text-[11px] mt-0.5" :class="stageMode === 'LIVE_AGENDA' ? 'text-[#E9D5FF]' : 'text-[#6B5B7B]'">Sesi &amp; Next Up</div>
              </button>
              <button
                @click="setStageMode('PPT_SLIDE')"
                class="p-3 rounded-2xl border text-left transition-all"
                :class="stageMode === 'PPT_SLIDE' ? 'elok-purple-grad text-white border-transparent shadow-md' : 'bg-[#F4F2FA] border-[#DCDFF2] hover:border-[#911CCB]'"
              >
                <div class="font-extrabold text-sm">Slide PPT</div>
                <div class="text-[11px] mt-0.5" :class="stageMode === 'PPT_SLIDE' ? 'text-[#E9D5FF]' : 'text-[#6B5B7B]'">Ikuti PPT Impor</div>
              </button>
              <button
                @click="setStageMode('TIMER_FOCUS')"
                class="p-3 rounded-2xl border text-left transition-all"
                :class="stageMode === 'TIMER_FOCUS' ? 'elok-purple-grad text-white border-transparent shadow-md' : 'bg-[#F4F2FA] border-[#DCDFF2] hover:border-[#911CCB]'"
              >
                <div class="font-extrabold text-sm">Timer Penuh</div>
                <div class="text-[11px] mt-0.5" :class="stageMode === 'TIMER_FOCUS' ? 'text-[#E9D5FF]' : 'text-[#6B5B7B]'">Sisa Waktu Sesi</div>
              </button>
              <button
                @click="setStageMode('PHOTO_WALL')"
                class="p-3 rounded-2xl border text-left transition-all"
                :class="stageMode === 'PHOTO_WALL' ? 'elok-purple-grad text-white border-transparent shadow-md' : 'bg-[#F4F2FA] border-[#DCDFF2] hover:border-[#911CCB]'"
              >
                <div class="font-extrabold text-sm">Photo Wall</div>
                <div class="text-[11px] mt-0.5" :class="stageMode === 'PHOTO_WALL' ? 'text-[#E9D5FF]' : 'text-[#6B5B7B]'">Foto &amp; Resolusi</div>
              </button>
              <button
                @click="setStageMode('QUIZ_LIVE')"
                class="p-3 rounded-2xl border text-left transition-all"
                :class="stageMode === 'QUIZ_LIVE' ? 'elok-purple-grad text-white border-transparent shadow-md' : 'bg-[#F4F2FA] border-[#DCDFF2] hover:border-[#911CCB]'"
              >
                <div class="font-extrabold text-sm">Live Quiz</div>
                <div class="text-[11px] mt-0.5" :class="stageMode === 'QUIZ_LIVE' ? 'text-[#E9D5FF]' : 'text-[#6B5B7B]'">Soal &amp; Klasemen</div>
              </button>
            </div>
          </div>
        </div>

        <div class="lg:col-span-5 bg-white rounded-2xl border border-[#DCDFF2] p-5 space-y-3">
          <h2 class="text-sm font-extrabold">Timer</h2>
          <div class="p-4 rounded-2xl bg-[#F4F2FA] border border-[#DCDFF2] flex flex-wrap items-center justify-between gap-2">
            <div>
              <div class="text-[11px] font-bold text-[#6B5B7B]">{{ eventStore.timer.session_title }}</div>
              <div class="text-2xl font-black text-[#661190] tabular-nums">
                {{ formattedAdminTime }}
                <span class="text-xs font-bold px-2 py-0.5 rounded-md bg-white border border-[#DCDFF2] ml-1">{{ eventStore.timer.status === 'RUNNING' ? 'Jalan' : eventStore.timer.status === 'PAUSED' ? 'Jeda' : 'Siap' }}</span>
              </div>
            </div>
            <button
              @click="runTimerAction({ action: eventStore.timer.status === 'RUNNING' ? 'pause' : 'start' }, eventStore.timer.status === 'RUNNING' ? 'Timer dijeda' : 'Timer dijalankan!')"
              class="px-3.5 py-2.5 rounded-xl font-bold text-white flex items-center gap-1.5"
              :class="eventStore.timer.status === 'RUNNING' ? 'bg-amber-500' : 'bg-emerald-600'"
            >
              <PhPause v-if="eventStore.timer.status === 'RUNNING'" :size="15" weight="fill" />
              <PhPlay v-else :size="15" weight="fill" />
              {{ eventStore.timer.status === 'RUNNING' ? 'Jeda' : 'Mulai' }}
            </button>
          </div>
          <div class="grid grid-cols-2 gap-2">
            <RouterLink to="/stage" target="_blank" class="py-2.5 rounded-xl bg-[#2B0942] text-[#FDE68A] font-bold text-center">
              Proyektor
            </RouterLink>
            <RouterLink to="/stage-timer" target="_blank" class="py-2.5 rounded-xl bg-[#F4F2FA] text-[#661190] border border-[#DCDFF2] font-bold text-center">
              Layar Timer
            </RouterLink>
          </div>
        </div>
      </div>

      <!-- TAB 1: LIVE CONTROLS & 1-QR POSTER -->
      <div v-else-if="activeTab === 'overview' && adminStore.dashboard" key="adm-overview" class="elok-stagger grid grid-cols-1 lg:grid-cols-12 gap-4">
        <div class="lg:col-span-7 bg-white rounded-2xl border border-[#DCDFF2] p-5 space-y-4 text-xs">
          <h2 class="text-sm font-extrabold">Pengaturan</h2>

          <div class="grid grid-cols-1 sm:grid-cols-3 gap-3">
            <button
              @click="toggleSetting('checkin_enabled', adminStore.dashboard.settings.checkin_enabled || 'true')"
              class="p-3.5 rounded-2xl border text-left transition-all"
              :class="(adminStore.dashboard.settings.checkin_enabled || 'true') === 'true' ? 'bg-emerald-50 border-emerald-300' : 'bg-rose-50 border-rose-300'"
            >
              <div class="font-bold">Akses Presensi QR</div>
              <div class="mt-1 font-extrabold text-[#661190]">
                {{ (adminStore.dashboard.settings.checkin_enabled || 'true') === 'true' ? 'DIBUKA' : 'DITUTUP PANITIA' }}
              </div>
            </button>

            <button
              @click="toggleSetting('room_reveal_enabled', adminStore.dashboard.settings.room_reveal_enabled)"
              class="p-3.5 rounded-2xl border text-left transition-all"
              :class="adminStore.dashboard.settings.room_reveal_enabled === 'true' ? 'bg-emerald-50 border-emerald-300' : 'bg-[#F4F2FA] border-[#DCDFF2]'"
            >
              <div class="font-bold">Pasangan Kamar (17.05)</div>
              <div class="mt-1 font-extrabold text-[#661190]">
                {{ adminStore.dashboard.settings.room_reveal_enabled === 'true' ? 'TERBUKA' : 'TERKUNCI' }}
              </div>
            </button>

            <button
              @click="toggleSetting('reveal_venue_name', adminStore.dashboard.settings.reveal_venue_name)"
              class="p-3.5 rounded-2xl border text-left transition-all"
              :class="adminStore.dashboard.settings.reveal_venue_name === 'true' ? 'bg-emerald-50 border-emerald-300' : 'bg-[#F4F2FA] border-[#DCDFF2]'"
            >
              <div class="font-bold">Nama Hotel (ASTON)</div>
              <div class="mt-1 font-extrabold text-[#661190]">
                {{ adminStore.dashboard.settings.reveal_venue_name === 'true' ? 'DITAMPILKAN' : 'DISAMARKAN' }}
              </div>
            </button>
          </div>

          <div class="flex flex-wrap items-center gap-2">
            <span class="font-bold">Sesi QR Presensi Aktif:</span>
            <button
              @click="switchCheckinSession('MORNING')"
              class="px-3 py-1.5 rounded-xl font-bold border"
              :class="adminStore.dashboard.settings.active_checkin_session === 'MORNING' ? 'bg-[#661190] text-white border-[#661190]' : 'bg-white border-[#DCDFF2]'"
            >
              Sesi Pagi
            </button>
            <button
              @click="switchCheckinSession('NIGHT')"
              class="px-3 py-1.5 rounded-xl font-bold border"
              :class="adminStore.dashboard.settings.active_checkin_session === 'NIGHT' ? 'bg-[#661190] text-white border-[#661190]' : 'bg-white border-[#DCDFF2]'"
            >
              Sesi Malam
            </button>
          </div>

          <div class="space-y-2.5 pt-2 border-t border-[#DCDFF2]">
            <div>
              <label class="font-bold block mb-1">Pengumuman Live Banner</label>
              <input v-model="settingsDraft.live_announcement" type="text" class="w-full p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
            </div>
            <div class="grid grid-cols-2 gap-2">
              <div>
                <label class="font-bold block mb-1">Nama Ruang Meeting</label>
                <input v-model="settingsDraft.default_hall_name" type="text" class="w-full p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
              </div>
              <div>
                <label class="font-bold block mb-1">Lantai Meeting</label>
                <input v-model="settingsDraft.default_hall_floor" type="text" class="w-full p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
              </div>
            </div>
            <div class="grid grid-cols-1 sm:grid-cols-2 gap-2">
              <div>
                <label class="font-bold block mb-1">Tanggal Acara</label>
                <input v-model="settingsDraft.event_dates" type="text" placeholder="Sabtu–Minggu, 2–3 Januari 2027" class="w-full p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
              </div>
              <div>
                <label class="font-bold block mb-1">Info Check-Out Minggu</label>
                <input v-model="settingsDraft.checkout_info" type="text" class="w-full p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
              </div>
              <div>
                <label class="font-bold block mb-1">Lokasi Makan / Buffet</label>
                <input v-model="settingsDraft.dining_location" type="text" class="w-full p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
              </div>
              <div>
                <label class="font-bold block mb-1">Lokasi Salat</label>
                <input v-model="settingsDraft.prayer_location" type="text" class="w-full p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
              </div>
              <div class="sm:col-span-2">
                <label class="font-bold block mb-1">Penitipan Barang</label>
                <input v-model="settingsDraft.luggage_location" type="text" class="w-full p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
              </div>
            </div>

            <!-- Kontak LO Dinamis -->
            <div class="pt-2 border-t border-[#DCDFF2] space-y-2">
              <div class="flex items-center justify-between">
                <label class="font-bold text-[#2B0942]">Kontak Darurat &amp; LO Panitia (WhatsApp)</label>
                <button
                  type="button"
                  @click="addLOContact"
                  class="px-2.5 py-1 rounded-lg bg-[#F3E8FF] text-[#661190] font-bold flex items-center gap-1"
                >
                  <PhPlus :size="13" weight="bold" /> Tambah LO
                </button>
              </div>
              <div v-if="contactsDraft.length === 0" class="text-[11px] text-[#6B5B7B] italic">
                Belum ada kontak LO. Klik "Tambah LO" untuk menambahkan narahubung.
              </div>
              <div v-for="(c, idx) in contactsDraft" :key="idx" class="grid grid-cols-1 sm:grid-cols-12 gap-1.5 items-center">
                <input v-model="c.name" placeholder="Nama LO" class="sm:col-span-4 p-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
                <input v-model="c.role" placeholder="Peran (mis. LO Acara)" class="sm:col-span-4 p-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
                <input v-model="c.phone" placeholder="62812..." class="sm:col-span-3 p-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
                <button
                  type="button"
                  @click="removeLOContact(idx)"
                  class="sm:col-span-1 p-2 rounded-xl text-rose-600 hover:bg-rose-50 flex items-center justify-center"
                  title="Hapus LO"
                >
                  <PhTrash :size="15" weight="duotone" />
                </button>
              </div>
            </div>

            <button @click="saveQuickSettings" class="px-4 py-2.5 rounded-xl elok-purple-grad text-white font-bold">
              Simpan &amp; Siarkan Live
            </button>
          </div>
        </div>

        <!-- Dynamic Attendance QR Card -->
        <div class="lg:col-span-5 bg-white rounded-2xl border border-[#DCDFF2] p-5 flex flex-col items-center text-center space-y-3">
          <div class="text-xs font-extrabold text-[#911CCB] flex items-center gap-1.5">
            <PhQrCode :size="18" weight="duotone" /> QR Absen Dinamis
          </div>
          <img
            v-if="checkinQR.qrDataUrl.value"
            :src="checkinQR.qrDataUrl.value"
            class="w-48 h-48 rounded-2xl border border-[#DCDFF2] p-2"
          />
          <div v-if="checkinQR.state.value" class="text-[11px] font-bold text-[#2B0942] tabular-nums">
            Berganti dalam {{ checkinQR.remainingLabel.value }}
          </div>
          <div v-if="checkinQR.error.value" class="text-[11px] font-semibold text-rose-600">{{ checkinQR.error.value }}</div>
          <p class="text-[11px] text-[#6B5B7B] leading-relaxed max-w-xs">
            Tampilkan di tablet/proyektor lokasi acara. QR berganti otomatis, jadi screenshot yang disebar cepat kedaluwarsa.
            Poster QR cetak lama tidak berlaku lagi.
          </p>
          <RouterLink
            to="/admin/qr-absen"
            target="_blank"
            class="w-full px-4 py-2.5 rounded-xl elok-purple-grad text-white text-xs font-bold flex items-center justify-center gap-1.5"
          >
            <PhArrowSquareOut :size="15" weight="bold" /> Buka Layar QR Absen
          </RouterLink>
          <div class="w-full flex flex-wrap gap-2">
            <label class="flex-1 flex items-center justify-between gap-1.5 px-3 py-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2] text-[11px] font-bold">
              Ganti tiap
              <select
                class="bg-transparent font-extrabold text-[#661190] focus:outline-none"
                :value="checkinQR.state.value?.rotate_minutes || 15"
                @change="changeCheckinQRMinutes"
              >
                <option v-for="m in QR_ROTATE_CHOICES" :key="m" :value="m">{{ m }} menit</option>
              </select>
            </label>
            <button
              type="button"
              :disabled="checkinQR.rotating.value"
              class="flex-1 px-3 py-2 rounded-xl bg-[#2B0942] text-[#FDE68A] text-[11px] font-bold flex items-center justify-center gap-1.5 disabled:opacity-60"
              @click="rotateCheckinQR"
            >
              <PhArrowClockwise :size="14" weight="bold" /> Ganti QR Sekarang
            </button>
          </div>
        </div>
      </div>

      <!-- TAB 2: ATTENDANCE CHECKLIST & CRUD PESERTA -->
      <div v-else-if="activeTab === 'attendance'" key="adm-attendance" class="elok-stagger bg-white rounded-2xl border border-[#DCDFF2] p-5 space-y-4 text-xs">
        <div class="flex flex-wrap items-center justify-between gap-2">
          <div class="flex flex-wrap items-center gap-2">
            <input
              v-model="searchParticipant"
              type="text"
              placeholder="Cari nama peserta atau divisi..."
              class="w-full sm:w-64 p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]"
            />
            <select v-model="attendanceFilter" class="p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2] font-semibold">
              <option value="ALL">Semua Peserta ({{ adminStore.participants.length }})</option>
              <option value="UNCHECKED_MORNING">Belum Absen Pagi</option>
              <option value="UNCHECKED_NIGHT">Belum Absen Malam</option>
            </select>
          </div>
          <div class="flex flex-wrap gap-2">
            <button
              @click="openAddParticipant"
              class="px-3.5 py-2 rounded-xl elok-purple-grad text-white font-bold flex items-center gap-1"
            >
              <PhPlus :size="15" weight="bold" /> Tambah Peserta
            </button>
            <button
              type="button"
              @click="exportAttendanceCSV"
              class="px-3.5 py-2 rounded-xl bg-[#F3E8FF] text-[#661190] font-bold flex items-center gap-1.5"
            >
              <PhDownloadSimple :size="16" weight="duotone" /> Export CSV
            </button>
          </div>
        </div>

        <div class="overflow-x-auto">
          <table class="w-full text-left border-collapse">
            <thead>
              <tr class="border-b border-[#DCDFF2] text-[#6B5B7B]">
                <th class="py-2 pr-3">Nama &amp; Kategori</th>
                <th class="py-2 pr-3">Divisi &amp; Meja</th>
                <th class="py-2 pr-3">Kamar</th>
                <th class="py-2 pr-3 text-center">Pagi</th>
                <th class="py-2 pr-3 text-center">Malam</th>
                <th class="py-2 text-right">Aksi</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="p in filteredParticipants" :key="p.id" class="border-b border-[#DCDFF2]/60">
                <td class="py-2.5 pr-3">
                  <div class="font-bold text-[#2B0942] flex items-center gap-1.5">
                    {{ p.full_name }}
                    <span
                      v-if="p.device_bound"
                      class="px-1.5 py-0.5 rounded-md bg-[#F3E8FF] text-[#661190] text-[10px] font-bold flex items-center gap-0.5"
                      :title="`Terdaftar di HP sejak ${p.device_bound_at}`"
                    >
                      <PhLockKey :size="10" weight="duotone" /> HP
                    </span>
                  </div>
                  <div class="text-[11px] text-[#6B5B7B]">
                    {{ p.participant_type }} · Datang: {{ p.arrival_slot }}
                  </div>
                </td>
                <td class="py-2.5 pr-3">
                  <div>{{ p.division }}</div>
                  <div class="text-[11px] text-[#6B5B7B]">{{ p.table_label }}</div>
                </td>
                <td class="py-2.5 pr-3 font-bold text-[#661190]">Kamar {{ p.room_number }}</td>
                <td class="py-2.5 pr-3 text-center">
                  <span
                    v-if="p.participant_type === 'PENDAMPING'"
                    class="px-2.5 py-1 rounded-lg bg-slate-100 text-slate-600 text-[11px] font-bold"
                  >
                    Bebas Absen
                  </span>
                  <button
                    v-else
                    @click="adminStore.toggleAttendance(p.id, 'MORNING', !p.morning_checked_in)"
                    class="px-3 py-1 rounded-lg font-bold"
                    :class="p.morning_checked_in ? 'bg-emerald-100 text-emerald-800' : 'bg-[#F4F2FA] text-[#6B5B7B]'"
                  >
                    {{ p.morning_checked_in ? 'Hadir' : 'Belum' }}
                  </button>
                </td>
                <td class="py-2.5 pr-3 text-center">
                  <span
                    v-if="p.participant_type === 'PENDAMPING'"
                    class="px-2.5 py-1 rounded-lg bg-slate-100 text-slate-600 text-[11px] font-bold"
                  >
                    Bebas Absen
                  </span>
                  <button
                    v-else
                    @click="adminStore.toggleAttendance(p.id, 'NIGHT', !p.night_checked_in)"
                    class="px-3 py-1 rounded-lg font-bold"
                    :class="p.night_checked_in ? 'bg-[#F3E8FF] text-[#661190]' : 'bg-[#F4F2FA] text-[#6B5B7B]'"
                  >
                    {{ p.night_checked_in ? 'Hadir' : 'Belum' }}
                  </button>
                </td>
                <td class="py-2.5 text-right whitespace-nowrap">
                  <button @click="openParticipantQR(p)" class="p-1.5 rounded-lg text-[#661190] hover:bg-[#F3E8FF]" title="QR Pribadi & Pindah Perangkat">
                    <PhQrCode :size="15" weight="duotone" />
                  </button>
                  <button @click="openEditParticipant(p)" class="p-1.5 rounded-lg text-[#661190] hover:bg-[#F3E8FF]" title="Edit">
                    <PhPencilSimple :size="15" weight="duotone" />
                  </button>
                  <button @click="removeParticipant(p)" class="p-1.5 rounded-lg text-rose-600 hover:bg-rose-50" title="Hapus">
                    <PhTrash :size="15" weight="duotone" />
                  </button>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>

      <!-- TAB 3: TRACKER 17 KAMAR -->
      <div v-else-if="activeTab === 'rooms'" key="adm-rooms" class="elok-stagger grid grid-cols-1 md:grid-cols-2 gap-3 text-xs">
        <div v-for="rm in adminStore.rooms" :key="rm.room_number" class="bg-white rounded-2xl border border-[#DCDFF2] p-4 space-y-2.5">
          <div class="flex items-center justify-between">
            <div class="font-extrabold text-sm text-[#661190] flex items-center gap-1.5">
              <PhKey :size="18" weight="duotone" /> Urut Kamar {{ rm.room_number }}
            </div>
            <span class="px-2 py-0.5 rounded-full bg-[#F4F2FA] text-[#2B0942] font-bold">
              {{ rm.bed_type }} <span v-if="rm.children_count > 0">· +{{ rm.children_count }} Anak</span>
            </span>
          </div>

          <div class="text-[#2B0942] font-semibold">
            Penghuni: {{ rm.occupants.map((o: any) => o.full_name).join(', ') }}
          </div>

          <div class="grid grid-cols-2 gap-2">
            <input
              v-model="rm.physical_room_number"
              type="text"
              placeholder="No. Kamar Fisik ASTON"
              class="p-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]"
            />
            <select v-model="rm.bed_type" class="p-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]">
              <option value="TWIN">TWIN</option>
              <option value="KING">KING</option>
              <option value="KING + EXTRA BED">KING + EXTRA BED</option>
              <option value="SUITE">SUITE</option>
            </select>
            <select v-model="rm.picked_up_by_name" class="p-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]">
              <option value="">-- Pengambil Kunci --</option>
              <option v-for="o in rm.occupants" :key="o.id" :value="o.full_name">{{ o.full_name }}</option>
            </select>
            <select v-model="rm.returned_by_name" class="p-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]">
              <option value="">-- Pengembali Kunci --</option>
              <option v-for="o in rm.occupants" :key="o.id" :value="o.full_name">{{ o.full_name }}</option>
            </select>
          </div>
          <input
            v-model="rm.notes"
            type="text"
            placeholder="Catatan kamar / extra bed / kunci..."
            class="w-full p-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]"
          />

          <div class="flex gap-2">
            <button @click="saveRoom(rm, 'HANDED_OVER')" class="flex-1 py-2 rounded-xl bg-emerald-600 text-white font-bold">
              Serahkan Kunci (17.05)
            </button>
            <button @click="saveRoom(rm, 'RETURNED')" class="flex-1 py-2 rounded-xl bg-[#661190] text-white font-bold">
              Kembali (Check-Out)
            </button>
            <button
              v-if="rm.status !== 'WAITING'"
              @click="saveRoom(rm, 'WAITING')"
              class="px-3 py-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2] text-[#6B5B7B] font-bold"
              title="Reset status kamar ke Menunggu"
            >
              Reset
            </button>
          </div>
        </div>
      </div>

      <!-- TAB 4: REMOTE TIMEKEEPER ADINDA & EDIT RUNDOWN -->
      <div v-else-if="activeTab === 'timekeeper'" key="adm-timekeeper" class="elok-stagger grid grid-cols-1 lg:grid-cols-12 gap-4 text-xs">
        <div class="lg:col-span-5 bg-white rounded-2xl border border-[#DCDFF2] p-5 space-y-4">
          <div class="flex items-center justify-between gap-2">
            <h2 class="text-sm font-extrabold">Timer</h2>
            <button @click="setStageMode('TIMER_FOCUS')" class="px-2.5 py-1.5 rounded-lg bg-[#F3E8FF] text-[#661190] font-bold">
              Tayangkan
            </button>
          </div>

          <!-- Live Countdown Preview right inside Admin -->
          <div class="p-4 rounded-2xl elok-deep-grad text-white text-center space-y-1.5">
            <div class="text-[11px] font-bold tracking-wider uppercase text-[#FDE68A] truncate">
              {{ eventStore.timer.session_title || 'Sesi Acara' }}
            </div>
            <div class="text-4xl font-black tabular-nums tracking-tight">{{ formattedAdminTime }}</div>
            <div class="flex items-center justify-center gap-2 text-[11px]">
              <span class="px-2 py-0.5 rounded-full bg-white/15 font-bold">{{ eventStore.timer.status === 'RUNNING' ? 'Jalan' : eventStore.timer.status === 'PAUSED' ? 'Jeda' : 'Siap' }}</span>
              <span v-if="eventStore.timer.flash_cue_text" class="px-2 py-0.5 rounded-full bg-[#FB4E6B] font-bold">
                Cue: {{ eventStore.timer.flash_cue_text }}
              </span>
            </div>
          </div>

          <div class="grid grid-cols-3 gap-2">
            <button @click="runTimerAction({ action: 'start' }, 'Timer dimulai!')" class="py-3 rounded-xl bg-emerald-600 text-white font-bold flex items-center justify-center gap-1">
              <PhPlay :size="16" weight="fill" /> Start
            </button>
            <button @click="runTimerAction({ action: 'pause' }, 'Timer dijeda')" class="py-3 rounded-xl bg-amber-500 text-white font-bold flex items-center justify-center gap-1">
              <PhPause :size="16" weight="fill" /> Pause
            </button>
            <button @click="runTimerAction({ action: 'reset' }, 'Timer di-reset')" class="py-3 rounded-xl bg-[#F4F2FA] text-[#2B0942] font-bold flex items-center justify-center gap-1">
              <PhArrowCounterClockwise :size="16" weight="bold" /> Reset
            </button>
          </div>
          <div class="grid grid-cols-3 gap-2">
            <button @click="runTimerAction({ action: 'adjust_sec', delta_sec: -60 }, 'Durasi dikurangi 1 menit')" class="py-2 rounded-xl border border-[#DCDFF2] font-bold">-1 Menit</button>
            <button @click="runTimerAction({ action: 'adjust_sec', delta_sec: 60 }, 'Durasi ditambah 1 menit')" class="py-2 rounded-xl border border-[#DCDFF2] font-bold">+1 Menit</button>
            <button @click="runTimerAction({ action: 'adjust_sec', delta_sec: 300 }, 'Durasi ditambah 5 menit')" class="py-2 rounded-xl border border-[#DCDFF2] font-bold">+5 Menit</button>
          </div>
          <div class="space-y-2 pt-2 border-t border-[#DCDFF2]">
            <div class="font-bold">Flash Cue ke Pemateri:</div>
            <div class="flex flex-wrap gap-1.5">
              <button @click="runTimerAction({ action: 'flash_cue', flash_cue_text: 'SISA 5 MENIT' }, 'Cue Sisa 5 Menit dikirim!')" class="px-2.5 py-1.5 rounded-lg bg-amber-100 text-amber-900 font-bold">Sisa 5 Menit</button>
              <button @click="runTimerAction({ action: 'flash_cue', flash_cue_text: 'WAKTU HABIS — MOHON DIRANGKUM' }, 'Cue Waktu Habis dikirim!')" class="px-2.5 py-1.5 rounded-lg bg-rose-100 text-rose-900 font-bold">Waktu Habis</button>
              <button @click="runTimerAction({ action: 'flash_cue', flash_cue_text: '' }, 'Cue dibersihkan')" class="px-2.5 py-1.5 rounded-lg bg-[#F4F2FA] font-bold">Bersihkan</button>
            </div>
            <div class="flex gap-2">
              <input v-model="customCue" type="text" placeholder="Pesan cue singkat..." class="flex-1 p-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
              <button @click="runTimerAction({ action: 'flash_cue', flash_cue_text: customCue }, 'Cue kustom dikirim!')" class="px-3 py-2 rounded-xl elok-purple-grad text-white font-bold">Kirim</button>
            </div>
          </div>
        </div>

        <div class="lg:col-span-7 bg-white rounded-2xl border border-[#DCDFF2] p-5 space-y-2 max-h-[540px] overflow-y-auto">
          <h2 class="text-sm font-extrabold mb-2">Daftar Sesi</h2>
          <div
            v-for="r in adminStore.rundown"
            :key="r.id"
            class="p-2.5 rounded-xl border flex flex-wrap items-center justify-between gap-2"
            :class="r.is_active ? 'bg-[#F3E8FF] border-[#911CCB]' : 'border-[#DCDFF2]'"
          >
            <div class="min-w-0 flex-1">
              <div class="font-bold truncate">{{ r.start_time }} · {{ r.title }}</div>
              <div class="text-[11px] text-[#6B5B7B]">{{ r.duration_mins }} menit · {{ r.is_public ? 'Publik' : 'Khusus Panitia' }}</div>
            </div>
            <div class="flex items-center gap-1.5 shrink-0">
              <button @click="editingRundown = { ...r }" class="p-1.5 rounded-lg bg-[#F4F2FA] text-[#661190]" title="Edit Jam / Durasi">
                <PhPencilSimple :size="15" weight="duotone" />
              </button>
              <button @click="selectRundownForTimer(r, true)" class="px-3 py-1.5 rounded-xl elok-purple-grad text-white font-bold">
                Muat &amp; Tayangkan
              </button>
            </div>
          </div>
        </div>
      </div>

      <!-- TAB 5: LIVE QUIZ CONTROLLER -->
      <div v-else-if="activeTab === 'quiz'" key="adm-quiz" class="elok-stagger grid grid-cols-1 lg:grid-cols-12 gap-4 text-xs">
        <div class="lg:col-span-7 bg-white rounded-2xl border border-[#DCDFF2] p-5 space-y-3">
          <div class="flex flex-wrap items-center justify-between gap-2">
            <h2 class="text-sm font-extrabold">Bank Soal</h2>
            <div class="flex flex-wrap gap-2">
              <button @click="setStageMode('QUIZ_LIVE')" class="px-3 py-1.5 rounded-xl bg-[#F3E8FF] text-[#661190] font-bold">Tayangkan</button>
              <button @click="runQuizAction('show_leaderboard', 0, 'Klasemen ditampilkan')" class="px-3 py-1.5 rounded-xl bg-[#F5CB5C] text-[#2B0942] font-bold">Klasemen</button>
              <button @click="runQuizAction('reset_quiz', 0, 'Skor di-reset')" class="px-3 py-1.5 rounded-xl bg-rose-100 text-rose-800 font-bold">Reset Skor</button>
            </div>
          </div>

          <div v-if="quizLiveState" class="p-3 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2] flex flex-wrap items-center justify-between gap-2">
            <div>
              <span class="font-extrabold text-[#661190]">Status: {{ quizLiveState.state.status === 'QUESTION_OPEN' ? 'Soal Dibuka' : quizLiveState.state.status === 'ANSWER_REVEALED' ? 'Jawaban Dibuka' : quizLiveState.state.status === 'LEADERBOARD' ? 'Klasemen' : 'Siap' }}</span>
              <span v-if="quizLiveState.active_question" class="text-[#6B5B7B] ml-2">· Soal #{{ quizLiveState.active_question.sort_order }}</span>
            </div>
            <span class="font-bold text-[#661190]">{{ quizLiveState.total_answers }} Jawaban Masuk</span>
          </div>

          <div
            v-for="q in adminStore.quizQuestions"
            :key="q.id"
            class="p-3.5 rounded-2xl space-y-2 border"
            :class="quizLiveState?.active_question?.id === q.id ? 'bg-[#F3E8FF] border-[#911CCB]' : 'bg-[#F4F2FA] border-transparent'"
          >
            <div class="flex items-start justify-between gap-2">
              <div class="font-bold text-sm">{{ q.sort_order }}. {{ q.question_text }}</div>
              <button @click="adminStore.deleteQuizQuestion(q.id)" class="p-1 rounded-lg text-rose-600 hover:bg-rose-50" title="Hapus Soal">
                <PhTrash :size="15" weight="duotone" />
              </button>
            </div>
            <div class="text-[#6B5B7B]">Kunci: <strong>{{ q.correct_option }}</strong> · {{ q.time_limit_sec }} detik</div>
            <div class="flex gap-2">
              <button @click="runQuizAction('open_question', q.id, `Soal #${q.sort_order} dibuka ke layar & HP peserta!`)" class="px-3 py-1.5 rounded-xl elok-purple-grad text-white font-bold">Buka Soal</button>
              <button @click="runQuizAction('reveal_answer', q.id, `Jawaban benar (${q.correct_option}) dibuka!`)" class="px-3 py-1.5 rounded-xl bg-emerald-600 text-white font-bold">Buka Jawaban</button>
            </div>
          </div>
        </div>

        <div class="lg:col-span-5 bg-white rounded-2xl border border-[#DCDFF2] p-5 space-y-2.5">
          <h2 class="text-sm font-extrabold">Tambah Soal</h2>
          <input v-model="newQ.question_text" placeholder="Pertanyaan..." class="w-full p-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
          <input v-model="newQ.option_a" placeholder="Opsi A" class="w-full p-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
          <input v-model="newQ.option_b" placeholder="Opsi B" class="w-full p-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
          <input v-model="newQ.option_c" placeholder="Opsi C" class="w-full p-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
          <input v-model="newQ.option_d" placeholder="Opsi D" class="w-full p-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
          <div class="grid grid-cols-2 gap-2">
            <select v-model="newQ.correct_option" class="p-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]">
              <option value="A">Benar: A</option>
              <option value="B">Benar: B</option>
              <option value="C">Benar: C</option>
              <option value="D">Benar: D</option>
            </select>
            <input v-model.number="newQ.time_limit_sec" type="number" class="p-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
          </div>
          <button @click="saveQuizQuestion" class="w-full py-2.5 rounded-xl elok-purple-grad text-white font-bold">Simpan Soal</button>
        </div>
      </div>

      <!-- TAB OPERATOR: BANK MATERI, PPT & VIDEO -->
      <div v-else-if="activeTab === 'materials'" key="adm-materials" class="elok-stagger grid grid-cols-1 lg:grid-cols-12 gap-4 text-xs">
        <div class="lg:col-span-5 bg-white rounded-2xl border border-[#DCDFF2] p-5 space-y-3">
          <h2 class="text-sm font-extrabold flex items-center gap-2">
            <PhFolderOpen :size="18" weight="duotone" class="text-[#911CCB]" />
            Upload Materi
          </h2>
          <input v-model="matTitle" placeholder="Judul materi" class="w-full p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
          <div class="grid grid-cols-2 gap-2">
            <select v-model="matCategory" class="p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]">
              <option>Materi Paparan</option>
              <option>Panduan &amp; Starter Pack</option>
              <option>Video &amp; Media</option>
              <option>Dokumen Panitia</option>
            </select>
            <label class="flex items-center gap-2 p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2] font-semibold">
              <input v-model="matPublic" type="checkbox" class="accent-[#661190]" />
              Tampil ke Peserta
            </label>
          </div>
          <input v-model="matDesc" placeholder="Keterangan singkat (opsional)" class="w-full p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
          <input
            type="file"
            @change="(e: any) => (matFile = e.target.files?.[0] || null)"
            class="w-full p-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]"
          />
          <input v-model="matLink" placeholder="Atau tempel Tautan Drive / YouTube (jika bukan file)" class="w-full p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
          <button
            @click="handleMaterialSubmit"
            :disabled="uploadingMat"
            class="w-full py-2.5 rounded-xl elok-purple-grad text-white font-bold"
          >
            {{ uploadingMat ? 'Mengunggah...' : 'Simpan Materi / Bahan' }}
          </button>
        </div>

        <div class="lg:col-span-7 bg-white rounded-2xl border border-[#DCDFF2] p-5 space-y-2.5">
          <h2 class="text-sm font-extrabold">Daftar Materi ({{ adminStore.materials.length }})</h2>
          <div v-if="adminStore.materials.length === 0" class="p-6 rounded-2xl bg-[#F4F2FA] text-center text-[#6B5B7B]">
            Belum ada materi.
          </div>
          <div v-for="m in adminStore.materials" :key="m.id" class="p-3 rounded-xl bg-[#F4F2FA] flex items-center justify-between gap-2">
            <div class="min-w-0">
              <div class="font-bold truncate">{{ m.title }}</div>
              <div class="text-[11px] text-[#6B5B7B]">{{ m.category }} · {{ m.is_public ? 'Publik' : 'Khusus Panitia' }}</div>
            </div>
            <button @click="deleteMaterial(m.id)" class="p-1.5 rounded-lg text-rose-600 hover:bg-rose-50" title="Hapus Materi">
              <PhTrash :size="16" weight="duotone" />
            </button>
          </div>
        </div>
      </div>

      <!-- ROLE DOKUMENTASI: FOTO RESMI FG ANDRA, WALL & ARSIP DRIVE -->
      <div v-else-if="activeTab === 'dokumentasi'" key="adm-doc" class="elok-stagger space-y-4 text-xs">
        <div class="bg-white rounded-2xl border border-[#DCDFF2] p-4 flex flex-wrap items-center justify-between gap-3">
          <div class="flex flex-wrap items-center gap-2">
            <RouterLink to="/dokumentasi" class="px-3.5 py-2 rounded-xl elok-purple-grad text-white font-bold flex items-center gap-1.5">
              <PhCamera :size="16" weight="duotone" /> Buka Dokumentasi
            </RouterLink>
            <RouterLink to="/wall" target="_blank" class="px-3.5 py-2 rounded-xl bg-[#2B0942] text-[#FDE68A] font-bold flex items-center gap-1.5">
              <PhAperture :size="16" weight="duotone" /> Photo Wall
            </RouterLink>
            <button @click="setStageMode('PHOTO_WALL')" class="px-3.5 py-2 rounded-xl bg-[#F3E8FF] text-[#661190] font-bold">
              Tayangkan
            </button>
          </div>

          <button
            v-if="adminStore.dashboard"
            @click="toggleSetting('allow_participant_photo_upload', adminStore.dashboard.settings.allow_participant_photo_upload || 'true')"
            class="px-3.5 py-2 rounded-xl border font-bold"
            :class="(adminStore.dashboard.settings.allow_participant_photo_upload || 'true') === 'true' ? 'bg-emerald-50 border-emerald-300 text-emerald-800' : 'bg-rose-50 border-rose-300 text-rose-800'"
          >
            Upload Peserta: {{ (adminStore.dashboard.settings.allow_participant_photo_upload || 'true') === 'true' ? 'Dibuka' : 'Ditutup' }}
          </button>
        </div>

        <div class="grid grid-cols-1 lg:grid-cols-12 gap-4">
          <div class="lg:col-span-5 space-y-4">
            <div class="bg-white rounded-2xl border border-[#DCDFF2] p-5 space-y-3">
              <h2 class="text-sm font-extrabold flex items-center gap-2">
                <PhCamera :size="18" weight="duotone" class="text-[#911CCB]" />
                Upload Foto
              </h2>
              <div class="p-3 rounded-2xl bg-[#F4F2FA] space-y-2.5">
                <input type="file" accept="image/*" @change="(e: any) => (officialPhotoFile = e.target.files?.[0] || null)" class="w-full" />
                <div class="grid grid-cols-2 gap-2">
                  <input v-model="officialPhotoCaption" placeholder="Caption momen..." class="p-2 rounded-xl bg-white border border-[#DCDFF2]" />
                  <select v-model="officialPhotoCat" class="p-2 rounded-xl bg-white border border-[#DCDFF2]">
                    <option>Dokumentasi Panitia</option>
                    <option>Pembukaan</option>
                    <option>Evaluasi &amp; Launching</option>
                    <option>Awarding &amp; Malam</option>
                  </select>
                </div>
                <button @click="handleOfficialPhotoUpload" :disabled="uploadingPhoto" class="w-full py-2.5 rounded-xl elok-purple-grad text-white font-bold">
                  {{ uploadingPhoto ? 'Mengunggah...' : 'Unggah ke Galeri & Photobooth' }}
                </button>
              </div>
            </div>

            <div class="bg-white rounded-2xl border border-[#DCDFF2] p-5 space-y-3">
              <h2 class="text-sm font-extrabold">Link Google Drive</h2>
              <input v-model="settingsDraft.gdrive_documentation_url" placeholder="https://drive.google.com/..." class="w-full p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
              <button @click="saveQuickSettings" class="w-full py-2.5 rounded-xl bg-[#2B0942] text-[#FDE68A] font-bold">
                Simpan Link
              </button>
            </div>
          </div>

          <div class="lg:col-span-7 bg-white rounded-2xl border border-[#DCDFF2] p-5 space-y-3">
            <div class="flex items-center gap-2">
              <button
                type="button"
                class="px-3 py-1.5 rounded-xl text-xs font-extrabold"
                :class="!showPhotoTrash ? 'bg-[#2B0942] text-[#FDE68A]' : 'bg-[#F4F2FA] text-[#6B5B7B]'"
                @click="showPhotoTrash = false"
              >
                Galeri ({{ adminStore.adminPhotos.length }})
              </button>
              <button
                type="button"
                class="px-3 py-1.5 rounded-xl text-xs font-extrabold flex items-center gap-1"
                :class="showPhotoTrash ? 'bg-[#2B0942] text-[#FDE68A]' : 'bg-[#F4F2FA] text-[#6B5B7B]'"
                @click="showPhotoTrash = true; adminStore.fetchTrashedPhotos()"
              >
                <PhTrash :size="13" weight="duotone" /> Sampah ({{ adminStore.trashedPhotos.length }})
              </button>
            </div>

            <template v-if="showPhotoTrash">
              <p class="text-[11px] text-[#6B5B7B]">
                Foto yang dihapus peserta atau panitia. Tidak tampil di Galeri &amp; Photo Wall, tapi filenya masih tersimpan.
              </p>
              <div v-if="adminStore.trashedPhotos.length === 0" class="p-8 rounded-2xl bg-[#F4F2FA] text-center text-[#6B5B7B]">
                Sampah kosong.
              </div>
              <div v-else class="grid grid-cols-2 sm:grid-cols-3 gap-2.5 max-h-[500px] overflow-y-auto">
                <div v-for="ph in adminStore.trashedPhotos" :key="ph.id" class="rounded-xl border border-[#DCDFF2] overflow-hidden">
                  <img :src="ph.url" class="w-full aspect-square object-cover opacity-70" />
                  <div class="p-2 space-y-1.5 bg-[#F4F2FA]">
                    <div class="text-[10px] text-[#6B5B7B] leading-snug">
                      <div class="font-semibold text-[#2B0942] truncate">{{ ph.uploader_name }}</div>
                      <div class="truncate">Dihapus: {{ ph.deleted_by }}</div>
                      <div class="truncate">{{ ph.deleted_at }}</div>
                    </div>
                    <div class="flex items-center gap-1">
                      <button
                        @click="restoreTrashedPhoto(ph.id)"
                        class="flex-1 px-2 py-1 rounded-lg bg-emerald-100 text-emerald-800 text-[10px] font-bold"
                      >
                        Pulihkan
                      </button>
                      <button
                        @click="purgeTrashedPhoto(ph.id)"
                        class="px-2 py-1 rounded-lg bg-rose-100 text-rose-700 text-[10px] font-bold"
                        title="Hapus permanen"
                      >
                        Permanen
                      </button>
                    </div>
                  </div>
                </div>
              </div>
            </template>
            <div v-else-if="adminStore.adminPhotos.length === 0" class="p-8 rounded-2xl bg-[#F4F2FA] text-center text-[#6B5B7B]">
              Belum ada foto.
            </div>
            <div v-else class="grid grid-cols-2 sm:grid-cols-3 gap-2.5 max-h-[500px] overflow-y-auto">
              <div v-for="ph in adminStore.adminPhotos" :key="ph.id" class="rounded-xl border border-[#DCDFF2] overflow-hidden">
                <div class="relative">
                  <img :src="ph.url" class="w-full aspect-square object-cover" :class="{ 'opacity-45 grayscale': !ph.is_approved }" />
                  <span
                    v-if="!ph.is_approved"
                    class="absolute top-1.5 left-1.5 px-2 py-0.5 rounded-full bg-rose-600 text-white text-[10px] font-bold"
                  >
                    Tersembunyi
                  </span>
                </div>
                <div class="p-2 flex items-center justify-between bg-[#F4F2FA]">
                  <span class="truncate font-semibold text-[11px] max-w-[90px]">{{ ph.uploader_name }}</span>
                  <div class="flex items-center gap-1">
                    <button @click="togglePhotoApprove(ph)" class="p-1 rounded text-[#661190]" title="Toggle Tampil">
                      <PhEye v-if="ph.is_approved" :size="15" weight="duotone" />
                      <PhEyeSlash v-else :size="15" weight="duotone" />
                    </button>
                    <button @click="deletePhoto(ph.id)" class="p-1 rounded text-rose-600" title="Pindahkan ke Sampah">
                      <PhTrash :size="15" weight="duotone" />
                    </button>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>
      </Transition>
    </div>

    <!-- Modal Tambah/Edit Peserta -->
    <Transition name="elok-modal">
    <div v-if="showParticipantModal" class="fixed inset-0 z-50 bg-[#2B0942]/50 backdrop-blur-xs flex items-center justify-center p-4">
      <div class="w-full max-w-md max-h-[90dvh] overflow-y-auto rounded-3xl bg-white p-5 space-y-3 text-xs border border-[#DCDFF2] shadow-xl">
        <div class="flex items-center justify-between">
          <h3 class="text-sm font-extrabold">{{ participantForm.id ? 'Edit Peserta' : 'Tambah Peserta Baru' }}</h3>
          <button @click="showParticipantModal = false" class="p-1 rounded-lg bg-[#F4F2FA]"><PhX :size="16" /></button>
        </div>
        <input v-model="participantForm.full_name" placeholder="Nama Lengkap" class="w-full p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
        <div class="grid grid-cols-3 gap-2">
          <select v-model="participantForm.gender" class="p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" title="Gender untuk Avatar 3D">
            <option value="L">Laki-Laki</option>
            <option value="P">Perempuan</option>
          </select>
          <select v-model="participantForm.participant_type" class="p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]">
            <option value="TIM_ELOK">Tim Elok</option>
            <option value="PENDAMPING">Pendamping / Keluarga</option>
          </select>
          <select v-model="participantForm.arrival_slot" class="p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]">
            <option value="PAGI">Datang Pagi</option>
            <option value="SIANG">Datang Siang</option>
            <option value="SORE">Datang Sore</option>
          </select>
        </div>
        <div class="grid grid-cols-2 gap-2">
          <input v-model="participantForm.division" placeholder="Divisi" class="p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
          <input v-model="participantForm.role_title" placeholder="Jabatan / Peran Petugas" class="p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
        </div>
        <div class="grid grid-cols-2 gap-2">
          <input v-model="participantForm.table_label" placeholder="Meja (mis. Meja FHC - 01)" class="p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
          <input v-model.number="participantForm.children_count" type="number" min="0" placeholder="Jumlah Anak" class="p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
        </div>
        <div class="grid grid-cols-2 gap-2">
          <input v-model="participantForm.hall_name" placeholder="Ruang Meeting (opsional)" class="p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
          <input v-model="participantForm.hall_floor" placeholder="Lantai Meeting (opsional)" class="p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
        </div>
        <div class="grid grid-cols-2 gap-2">
          <input v-model="participantForm.room_number" placeholder="Urut Kamar (01–17)" class="p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
          <input v-model="participantForm.room_floor" placeholder="Lantai Kamar" class="p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
        </div>
        <input v-model="participantForm.room_notes" placeholder="Catatan Kamar (extra bed / khusus)" class="w-full p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
        <input v-model="participantForm.committee_notes" placeholder="Catatan khusus petugas (opsional)" class="w-full p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
        <label class="flex items-center gap-2 font-bold text-[#2B0942]">
          <input v-model="participantForm.is_staying" type="checkbox" class="accent-[#661190]" />
          Peserta Menginap di Hotel
        </label>
        <button @click="submitParticipant" class="w-full py-3 rounded-xl elok-purple-grad text-white font-bold">
          Simpan Peserta
        </button>
      </div>
    </div>
    </Transition>

    <!-- Modal Kartu QR Pass Unik Peserta -->
    <Transition name="elok-modal">
    <div v-if="qrPreviewParticipant" class="fixed inset-0 z-50 bg-[#2B0942]/50 backdrop-blur-xs flex items-center justify-center p-4">
      <div class="w-full max-w-sm rounded-3xl bg-white p-5 space-y-3 text-xs border border-[#DCDFF2] shadow-xl text-center">
        <div class="flex items-center justify-between text-left">
          <h3 class="text-sm font-extrabold text-[#2B0942]">QR Peserta</h3>
          <button @click="qrPreviewParticipant = null" class="p-1 rounded-lg bg-[#F4F2FA]"><PhX :size="16" /></button>
        </div>
        <div class="font-extrabold text-base text-[#661190]">{{ qrPreviewParticipant.full_name }}</div>
        <div class="text-[11px] text-[#6B5B7B]">
          {{ qrPreviewParticipant.division }} · Kamar {{ qrPreviewParticipant.room_number || '-' }}
        </div>
        <img v-if="qrPreviewDataUrl" :src="qrPreviewDataUrl" class="w-48 h-48 mx-auto rounded-2xl border border-[#DCDFF2] p-2 bg-white" />
        <div class="p-2 rounded-xl bg-[#F4F2FA] text-[10px] break-all font-mono text-[#661190]">
          /p/{{ qrPreviewParticipant.qr_token }}
        </div>
        <p class="text-[10px] text-[#6B5B7B] leading-relaxed text-left">
          QR pribadi ini membuka kartu akses peserta tanpa memilih nama. Tunjukkan hanya ke peserta yang bersangkutan.
        </p>
        <a
          v-if="qrPreviewDataUrl"
          :href="qrPreviewDataUrl"
          :download="`QR_Pass_${qrPreviewParticipant.full_name.replace(/\\s+/g, '_')}.png`"
          class="w-full py-2.5 rounded-xl elok-purple-grad text-white font-bold flex items-center justify-center gap-1.5"
        >
          <PhDownloadSimple :size="15" weight="duotone" /> Unduh QR
        </a>
        <button
          type="button"
          :disabled="resettingDevice"
          class="w-full py-2.5 rounded-xl bg-amber-50 border border-amber-300 text-amber-900 font-bold flex items-center justify-center gap-1.5 disabled:opacity-60"
          @click="resetParticipantDevice"
        >
          <PhDeviceMobile :size="15" weight="duotone" />
          {{ resettingDevice ? 'Memproses...' : 'Pindah Perangkat (HP Baru)' }}
        </button>
      </div>
    </div>
    </Transition>

    <!-- Modal Edit Rundown Item -->
    <Transition name="elok-modal">
    <div v-if="editingRundown" class="fixed inset-0 z-50 bg-[#2B0942]/50 backdrop-blur-xs flex items-center justify-center p-4">
      <div class="w-full max-w-md rounded-3xl bg-white p-5 space-y-3 text-xs border border-[#DCDFF2] shadow-xl">
        <div class="flex items-center justify-between">
          <h3 class="text-sm font-extrabold">Edit Sesi Rundown</h3>
          <button @click="editingRundown = null" class="p-1 rounded-lg bg-[#F4F2FA]"><PhX :size="16" /></button>
        </div>
        <div class="grid grid-cols-3 gap-2">
          <input v-model="editingRundown.start_time" placeholder="Mulai" class="p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
          <input v-model="editingRundown.end_time" placeholder="Selesai" class="p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
          <input v-model.number="editingRundown.duration_mins" type="number" placeholder="Menit" class="p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
        </div>
        <input v-model="editingRundown.title" placeholder="Judul Detail Panitia" class="w-full p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
        <input v-model="editingRundown.public_title" placeholder="Judul Versi Publik Peserta" class="w-full p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
        <input v-model="editingRundown.pic_label" placeholder="PIC / Pemateri" class="w-full p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
        <label class="flex items-center gap-2 font-bold">
          <input v-model="editingRundown.is_public" type="checkbox" class="accent-[#661190]" />
          Tampilkan di Rundown Publik Peserta
        </label>
        <button @click="saveRundownEdit" class="w-full py-3 rounded-xl elok-purple-grad text-white font-bold">
          Simpan Perubahan Rundown
        </button>
      </div>
    </div>
    </Transition>

    <!-- ElokHub Theme Manager Modal -->
    <HubThemeEditorModal
      :open="showThemeModal"
      @close="showThemeModal = false"
      @saved="(msg) => notify(msg)"
    />

    <!-- Non-shifting Floating Status Toast -->
    <Transition name="toast-slide">
      <div
        v-if="statusMsg"
        class="fixed bottom-5 right-5 z-50 pointer-events-none px-4 py-2.5 rounded-2xl border shadow-lg text-xs font-bold backdrop-blur-md flex items-center gap-2"
        :class="statusIsError ? 'bg-rose-600/95 border-rose-400 text-white' : 'bg-[#181B24]/95 border-white/15 text-[#F4F5F7]'"
      >
        <span class="w-2 h-2 rounded-full" :class="statusIsError ? 'bg-white' : 'bg-emerald-400'"></span>
        <span>{{ statusMsg }}</span>
      </div>
    </Transition>
  </div>
</template>
