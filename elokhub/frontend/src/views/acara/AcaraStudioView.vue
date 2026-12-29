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
const PushNotifyModal = defineAsyncComponent(() => import('../../components/PushNotifyModal.vue'))
const HubThemeEditorModal = defineAsyncComponent(() => import('../../components/HubThemeEditorModal.vue'))
const CommitteeSeatingMapPanel = defineAsyncComponent(() => import('../../components/CommitteeSeatingMapPanel.vue'))
import {
  PhArrowsClockwise,
  PhBellRinging,
  PhBuildings,
  PhCalendarCheck,
  PhCamera,
  PhCheckCircle,
  PhCircle,
  PhClock,
  PhCloudArrowUp,
  PhDownloadSimple,
  PhFileXls,
  PhKey,
  PhMagnifyingGlass,
  PhMegaphone,
  PhMonitorPlay,
  PhPalette,
  PhPencilSimple,
  PhPlus,
  PhQrCode,
  PhSignOut,
  PhSkipForward,
  PhSlidersHorizontal,
  PhSquaresFour,
  PhTimer,
  PhTrash,
  PhUsers,
  PhWarning,
  PhX,
  PhSun,
  PhMoon,
} from '@phosphor-icons/vue'

const router = useRouter()
const adminStore = useAdminStore()
const eventStore = useEventStore()
const { isDark, toggleTheme } = usePanitiaTheme()
const showThemeModal = ref(false)

type AcaraTab = 'attendance' | 'rundown' | 'seating' | 'rooms' | 'checklist'
const activeTab = ref<AcaraTab>('attendance')
const showVenueInfoModal = ref(false)
const activeImportModal = ref<'none' | 'participants' | 'rundown' | 'checklist'>('none')
const showPushModal = ref(false)
const pushPresetParticipant = ref<{ id: number; full_name: string; division?: string } | null>(null)

function openBroadcastPush() {
  pushPresetParticipant.value = null
  showPushModal.value = true
}

function openColekParticipant(p: any) {
  pushPresetParticipant.value = { id: p.id, full_name: p.full_name, division: p.division }
  showPushModal.value = true
}

const ACARA_TAB_TITLE: Record<AcaraTab, string> = {
  attendance: 'Presensi',
  rundown: 'Rundown',
  seating: 'Meja',
  rooms: 'Kamar',
  checklist: 'Persiapan',
}

const statusMsg = ref('')
const statusIsError = ref(false)
let statusTimer: number | null = null

function notify(msg: string, isErr = false) {
  statusMsg.value = msg
  statusIsError.value = isErr
  if (statusTimer) clearTimeout(statusTimer)
  statusTimer = window.setTimeout(() => {
    statusMsg.value = ''
  }, 6000)
}

// QR & Live Settings
// Dynamic attendance QR preview (full screen at /admin/qr-absen)
const checkinQR = useCheckinQR(240)
const qrPreviewParticipant = ref<any>(null)
const qrPreviewDataUrl = ref('')
const settingsDraft = ref<Record<string, string>>({})
const contactsDraft = ref<{ name: string; role: string; phone: string }[]>([])
const savingSettings = ref(false)

const quickBroadcastPresets = [
  { label: 'Registrasi & ATK', text: 'Silakan presensi GajiHub & ambil ATK di meja registrasi paling lambat pukul 08.10 WIB.' },
  { label: 'Coffee Break', text: 'Coffee break telah tersedia di area foyer. Mohon kembali ke Ballroom tepat waktu.' },
  { label: 'Peluncuran 11.50', text: 'Sesi Peluncuran Elok Expansion dimulai pukul 11.50 WIB. Mohon tetap berada di kursi.' },
  { label: 'Ambil Kunci 17.05', text: 'Daftar pasangan kamar sudah dibuka. Satu perwakilan kamar mengambil kunci melalui LO pukul 17.05–17.15 WIB.' },
  { label: 'Acara Malam 19.55', text: 'Acara Malam (Wisuda LDP, Awarding & Kuis Wajib) dimulai pukul 19.55 WIB. Gunakan Baseball Jersey.' },
]

type LOContact = { name: string; role: string; phone: string }

// Last values received from the server; used to tell which draft fields the
// user has edited, so realtime refreshes never wipe unsaved input.
let settingsBaseline: Record<string, string> = {}
let contactsBaseline = '[]'

function parseContacts(raw: string | undefined): LOContact[] {
  try {
    const parsed = JSON.parse(raw || '[]')
    return Array.isArray(parsed)
      ? parsed.map((c: any) => ({ name: String(c.name || ''), role: String(c.role || ''), phone: String(c.phone || '') }))
      : []
  } catch {
    return []
  }
}

/**
 * Copy server settings into the form. With force=false (realtime refresh),
 * fields the user has changed since the last sync are left untouched.
 */
function syncSettingsDraft(force = false) {
  const s = adminStore.dashboard?.settings || {}
  const server: Record<string, string> = {
    live_announcement: s.live_announcement || '',
    default_hall_name: s.default_hall_name || '',
    default_hall_floor: s.default_hall_floor || '',
    dining_location: s.dining_location || '',
    prayer_location: s.prayer_location || '',
    luggage_location: s.luggage_location || '',
    checkout_info: s.checkout_info || '',
    event_dates: s.event_dates || '',
  }
  const next: Record<string, string> = {}
  for (const [key, val] of Object.entries(server)) {
    const draft = settingsDraft.value[key]
    const dirty = !force && draft !== undefined && draft !== settingsBaseline[key] && draft !== val
    next[key] = dirty ? draft : val
  }
  settingsDraft.value = next
  settingsBaseline = server

  const serverContacts = parseContacts(s.contacts_json)
  const serverContactsJSON = JSON.stringify(serverContacts)
  const draftContactsJSON = JSON.stringify(contactsDraft.value)
  const contactsDirty = !force && draftContactsJSON !== contactsBaseline && draftContactsJSON !== serverContactsJSON
  if (!contactsDirty) contactsDraft.value = serverContacts
  contactsBaseline = serverContactsJSON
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

async function toggleSetting(key: string, currentVal: string) {
  try {
    const next = currentVal === 'true' ? 'false' : 'true'
    await adminStore.updateSettings({ [key]: next })
    syncSettingsDraft()
    notify(`Pengaturan diperbarui (${key} -> ${next})`)
  } catch (e: any) {
    notify(e.message || 'Gagal memperbarui pengaturan', true)
  }
}

async function switchCheckinSession(sess: 'MORNING' | 'NIGHT') {
  try {
    await adminStore.updateSettings({ active_checkin_session: sess })
    syncSettingsDraft()
    notify(`Sesi QR Presensi diubah ke ${sess === 'NIGHT' ? 'Malam' : 'Pagi'}`)
  } catch (e: any) {
    notify(e.message || 'Gagal mengganti sesi presensi', true)
  }
}

async function saveVenueSettings(msg = 'Informasi acara & banner berhasil disiarkan live!') {
  savingSettings.value = true
  try {
    const cleanedContacts = contactsDraft.value
      .filter((c) => c.name.trim() || c.phone.trim())
      .map((c) => ({ name: c.name.trim(), role: c.role.trim(), phone: c.phone.trim() }))
    await adminStore.updateSettings({
      ...settingsDraft.value,
      contacts_json: JSON.stringify(cleanedContacts),
    })
    syncSettingsDraft(true)
    notify(msg)
  } catch (e: any) {
    notify(e.message || 'Gagal menyimpan pengaturan', true)
  } finally {
    savingSettings.value = false
  }
}

async function sendQuickBanner(text: string) {
  settingsDraft.value.live_announcement = text
  await saveVenueSettings(`Banner disiarkan: "${text}"`)
}

// Metrics & Quorum 50%
const totalPax = computed(
  () =>
    adminStore.dashboard?.tim_elok_count ||
    adminStore.participants.filter((p) => p.participant_type !== 'PENDAMPING').length ||
    adminStore.dashboard?.total_participants ||
    0
)
const morningCount = computed(() => adminStore.dashboard?.morning_count || 0)
const nightCount = computed(() => adminStore.dashboard?.night_count || 0)
const atkCount = computed(() => adminStore.dashboard?.atk_count || 0)
const morningPct = computed(() => (totalPax.value ? Math.round((morningCount.value / totalPax.value) * 100) : 0))
const nightPct = computed(() => (totalPax.value ? Math.round((nightCount.value / totalPax.value) * 100) : 0))
const atkPct = computed(() => (totalPax.value ? Math.round((atkCount.value / totalPax.value) * 100) : 0))
const quorumHalfTarget = computed(() => Math.ceil(totalPax.value * 0.5))
const quorumReached = computed(() => totalPax.value > 0 && morningCount.value >= quorumHalfTarget.value)

// Tab 1: Attendance, ATK & Participants Import/CRUD
const searchParticipant = ref('')
const attendanceFilter = ref<'ALL' | 'UNCHECKED_MORNING' | 'UNCHECKED_NIGHT' | 'UNCHECKED_ATK' | 'PENDAMPING'>('ALL')
const pImportMode = ref<'upsert' | 'replace'>('upsert')
const pImportRef = ref<HTMLInputElement | null>(null)
const importingParticipants = ref(false)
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

const filteredParticipants = computed(() => {
  const q = searchParticipant.value.trim().toLowerCase()
  return adminStore.participants.filter((p) => {
    const matchText =
      !q ||
      p.full_name?.toLowerCase().includes(q) ||
      p.division?.toLowerCase().includes(q) ||
      p.table_label?.toLowerCase().includes(q) ||
      p.room_number?.toLowerCase().includes(q)
    if (!matchText) return false
    if (attendanceFilter.value === 'UNCHECKED_MORNING') return p.participant_type !== 'PENDAMPING' && !p.morning_checked_in
    if (attendanceFilter.value === 'UNCHECKED_NIGHT') return p.participant_type !== 'PENDAMPING' && !p.night_checked_in
    if (attendanceFilter.value === 'UNCHECKED_ATK') return p.participant_type !== 'PENDAMPING' && !p.atk_received
    if (attendanceFilter.value === 'PENDAMPING') return p.participant_type === 'PENDAMPING'
    return true
  })
})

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
  if (!participantForm.value.full_name?.trim()) {
    notify('Nama peserta wajib diisi', true)
    return
  }
  try {
    await adminStore.saveParticipant(participantForm.value)
    showParticipantModal.value = false
    notify('Data peserta disimpan')
  } catch (e: any) {
    notify(e.message || 'Gagal menyimpan peserta', true)
  }
}

async function removeParticipant(p: any) {
  const ok = await confirmAction({
    title: 'Hapus Peserta?',
    message: `Hapus "${p.full_name}" dari daftar peserta?`,
    confirmLabel: 'Hapus',
    variant: 'danger',
  })
  if (!ok) return
  try {
    await adminStore.deleteParticipant(p.id)
    notify(`${p.full_name} dihapus`)
  } catch (e: any) {
    notify(e.message || 'Gagal menghapus peserta', true)
  }
}

async function onParticipantFilePicked(e: Event) {
  const file = (e.target as HTMLInputElement).files?.[0]
  if (!file) return
  if (pImportMode.value === 'replace') {
    const ok = await confirmAction({
      title: 'Ganti Semua Peserta?',
      message: 'Mode Ganti Semua akan menghapus data peserta & presensi sebelumnya. Lanjutkan?',
      confirmLabel: 'Ya, Ganti Semua',
      variant: 'danger',
    })
    if (!ok) {
      if (pImportRef.value) pImportRef.value.value = ''
      return
    }
  }
  importingParticipants.value = true
  try {
    const res = await adminStore.importParticipantsFile(file, pImportMode.value)
    notify(`Import peserta sukses: ${res.inserted} baru, ${res.updated} diperbarui`)
  } catch (err: any) {
    notify(err.message || 'Gagal mengimpor file peserta Excel', true)
  } finally {
    importingParticipants.value = false
    if (pImportRef.value) pImportRef.value.value = ''
  }
}

async function downloadAuthenticatedFile(url: string, fallbackName: string) {
  try {
    const res = await fetch(url, {
      headers: { Authorization: `Bearer ${adminStore.token}` },
    })
    if (!res.ok) throw new Error('Gagal mengunduh berkas')
    const blob = await res.blob()
    const objUrl = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = objUrl
    a.download = fallbackName
    document.body.appendChild(a)
    a.click()
    a.remove()
    URL.revokeObjectURL(objUrl)
    notify(`Berhasil mengunduh ${fallbackName}`)
  } catch (e: any) {
    notify(e.message || 'Gagal mengunduh file', true)
  }
}

// Tab 2: Rundown Checklist & Monitoring
const rundownFilter = ref<'ALL' | 'DAY1' | 'DAY2' | 'INTERNAL' | 'PENDING' | 'RUNNING' | 'DONE'>('ALL')
const searchRundown = ref('')
const rundownImportMode = ref<'replace' | 'append'>('replace')
const rundownFileRef = ref<HTMLInputElement | null>(null)
const importingRundown = ref(false)
const editingRundown = ref<any>(null)
const noteEditingId = ref<number | null>(null)
const noteDraft = ref('')
const showNewRundownModal = ref(false)
const newRundown = ref({
  day_label: 'Sabtu, 2 Januari 2027',
  block_name: 'Agenda Utama',
  start_time: '09.00',
  end_time: '09.30',
  duration_mins: 30,
  title: '',
  public_title: '',
  pic_label: 'Acara',
  dress_code: 'Kemeja Elok Corp',
  is_public: true,
})

function parseTimeToMinutes(raw?: string): number | null {
  if (!raw) return null
  const norm = raw.trim().replace(':', '.')
  const parts = norm.split('.')
  if (parts.length < 2) return null
  const h = Number(parts[0])
  const m = Number(parts[1])
  if (Number.isNaN(h) || Number.isNaN(m)) return null
  return h * 60 + m
}

function getRundownDrift(r: any): { label: string; cls: string } | null {
  const planEnd = parseTimeToMinutes(r.end_time)
  const actEnd = parseTimeToMinutes(r.actual_end)
  const planStart = parseTimeToMinutes(r.start_time)
  const actStart = parseTimeToMinutes(r.actual_start)
  if (actEnd !== null && planEnd !== null) {
    const diff = actEnd - planEnd
    if (diff === 0) return { label: 'Tepat Waktu', cls: 'bg-emerald-100 text-emerald-800' }
    if (diff > 0) return { label: `Molor +${diff} mnt`, cls: 'bg-rose-100 text-rose-800' }
    return { label: `Lebih cepat ${Math.abs(diff)} mnt`, cls: 'bg-sky-100 text-sky-800' }
  }
  if (actStart !== null && planStart !== null && r.exec_status === 'RUNNING') {
    const diff = actStart - planStart
    if (diff <= 0) return { label: 'Mulai Tepat Waktu', cls: 'bg-emerald-100 text-emerald-800' }
    return { label: `Mulai telat +${diff} mnt`, cls: 'bg-amber-100 text-amber-800' }
  }
  return null
}

const rundownStats = computed(() => {
  const list = adminStore.rundown
  return {
    total: list.length,
    done: list.filter((r) => r.exec_status === 'DONE').length,
    running: list.filter((r) => r.exec_status === 'RUNNING').length,
    pending: list.filter((r) => !r.exec_status || r.exec_status === 'PENDING').length,
  }
})

const filteredRundown = computed(() => {
  const q = searchRundown.value.trim().toLowerCase()
  return adminStore.rundown.filter((r) => {
    const matchText =
      !q ||
      r.title?.toLowerCase().includes(q) ||
      r.pic_label?.toLowerCase().includes(q) ||
      r.block_name?.toLowerCase().includes(q)
    if (!matchText) return false
    if (rundownFilter.value === 'DAY1') {
      return r.day_label?.toLowerCase().includes('1') || r.day_label?.toLowerCase().includes('sabtu')
    }
    if (rundownFilter.value === 'DAY2') {
      return r.day_label?.toLowerCase().includes('2') || r.day_label?.toLowerCase().includes('minggu')
    }
    if (rundownFilter.value === 'INTERNAL') return !r.is_public
    if (rundownFilter.value === 'PENDING') return !r.exec_status || r.exec_status === 'PENDING'
    if (rundownFilter.value === 'RUNNING') return r.exec_status === 'RUNNING'
    if (rundownFilter.value === 'DONE') return r.exec_status === 'DONE'
    return true
  })
})

async function setRundownExecStatus(r: any, execStatus: 'PENDING' | 'RUNNING' | 'DONE' | 'SKIPPED') {
  try {
    await adminStore.updateRundownStatus(r.id, { exec_status: execStatus })
    const labelMap: Record<string, string> = {
      PENDING: 'Belum Mulai',
      RUNNING: 'Sedang Berjalan',
      DONE: 'Selesai',
      SKIPPED: 'Dilewati',
    }
    notify(`"${r.title}" ditandai ${labelMap[execStatus]}`)
  } catch (e: any) {
    notify(e.message || 'Gagal memperbarui status sesi', true)
  }
}

function openInlineNote(r: any) {
  noteEditingId.value = r.id
  noteDraft.value = r.committee_note || ''
}

async function saveInlineNote(r: any) {
  try {
    await adminStore.updateRundownStatus(r.id, {
      exec_status: r.exec_status || 'PENDING',
      committee_note: noteDraft.value,
    })
    noteEditingId.value = null
    notify('Catatan sesi disimpan')
  } catch (e: any) {
    notify(e.message || 'Gagal menyimpan catatan sesi', true)
  }
}

async function pushRundownToTimer(r: any) {
  try {
    await apiRequest(`/api/admin/rundown/${r.id}/activate`, { method: 'POST' }, adminStore.token)
    await adminStore.controlTimekeeper({
      action: 'set_session',
      session_title: r.public_title || r.title,
      pic_label: r.pic_label,
      duration_sec: (r.duration_mins || 15) * 60,
    })
    await adminStore.updateRundownStatus(r.id, { exec_status: 'RUNNING' })
    notify(`Sesi "${r.title}" dimuat ke Timer Operator & ditandai Berjalan`)
  } catch (e: any) {
    notify(e.message || 'Gagal mengirim sesi ke timer', true)
  }
}

async function saveRundownEdit() {
  if (!editingRundown.value) return
  try {
    await adminStore.updateRundownItem(editingRundown.value.id, editingRundown.value)
    await adminStore.updateRundownStatus(editingRundown.value.id, {
      exec_status: editingRundown.value.exec_status || 'PENDING',
      actual_start: editingRundown.value.actual_start || '',
      actual_end: editingRundown.value.actual_end || '',
      committee_note: editingRundown.value.committee_note || '',
    })
    editingRundown.value = null
    notify('Detail & realisasi sesi rundown diperbarui')
  } catch (e: any) {
    notify(e.message || 'Gagal memperbarui rundown', true)
  }
}

async function submitNewRundown() {
  if (!newRundown.value.title.trim()) {
    notify('Judul sesi wajib diisi', true)
    return
  }
  try {
    await adminStore.createRundownItem(newRundown.value)
    newRundown.value.title = ''
    newRundown.value.public_title = ''
    showNewRundownModal.value = false
    notify('Sesi baru ditambahkan ke rundown')
  } catch (e: any) {
    notify(e.message || 'Gagal menambah sesi rundown', true)
  }
}

async function removeRundownRow(r: any) {
  const ok = await confirmAction({
    title: 'Hapus Sesi Rundown?',
    message: `Hapus sesi "${r.title}" dari rundown?`,
    confirmLabel: 'Hapus',
    variant: 'danger',
  })
  if (!ok) return
  try {
    await adminStore.deleteRundownItem(r.id)
    notify('Sesi rundown dihapus')
  } catch (e: any) {
    notify(e.message || 'Gagal menghapus sesi', true)
  }
}

async function onRundownFilePicked(e: Event) {
  const file = (e.target as HTMLInputElement).files?.[0]
  if (!file) return
  importingRundown.value = true
  try {
    const res = await adminStore.importRundownFile(file, rundownImportMode.value)
    notify(`Berhasil impor ${res.inserted} baris rundown!`)
  } catch (err: any) {
    notify(err.message || 'Gagal mengimpor file rundown', true)
  } finally {
    importingRundown.value = false
    if (rundownFileRef.value) rundownFileRef.value.value = ''
  }
}

// Tab 3: Denah Meja & Divisi (Seating Plan)
const selectedDivisionSeating = ref('ALL')
const seatingViewMode = ref<'map3d' | 'cards'>('map3d')
const seatingGroups = computed(() => {
  const map = new Map<
    string,
    {
      tableLabel: string
      divisions: Set<string>
      members: any[]
      timElokCount: number
      morningCount: number
      atkCount: number
    }
  >()
  for (const p of adminStore.participants) {
    if (selectedDivisionSeating.value !== 'ALL' && p.division !== selectedDivisionSeating.value) {
      continue
    }
    const lbl = p.table_label?.trim() || 'Belum Diatur Meja'
    if (!map.has(lbl)) {
      map.set(lbl, {
        tableLabel: lbl,
        divisions: new Set<string>(),
        members: [],
        timElokCount: 0,
        morningCount: 0,
        atkCount: 0,
      })
    }
    const g = map.get(lbl)!
    if (p.division) g.divisions.add(p.division)
    g.members.push(p)
    if (p.participant_type !== 'PENDAMPING') {
      g.timElokCount++
      if (p.morning_checked_in) g.morningCount++
    }
    if (p.atk_received) g.atkCount++
  }
  return Array.from(map.values())
    .map((g) => ({
      tableLabel: g.tableLabel,
      divisions: Array.from(g.divisions),
      members: g.members,
      timElokCount: g.timElokCount,
      morningCount: g.morningCount,
      atkCount: g.atkCount,
    }))
    .sort((a, b) => a.tableLabel.localeCompare(b.tableLabel))
})

const divisionOptions = computed(() => {
  const s = new Set<string>()
  for (const p of adminStore.participants) {
    if (p.division) s.add(p.division)
  }
  return Array.from(s).sort()
})

// Tab 4: 17 Kamar
const roomFilter = ref<'ALL' | 'WAITING' | 'HANDED_OVER' | 'RETURNED'>('ALL')
const filteredRooms = computed(() => {
  return adminStore.rooms.filter((rm) => {
    if (roomFilter.value === 'ALL') return true
    return rm.status === roomFilter.value
  })
})

async function saveRoom(rm: any, status: 'WAITING' | 'HANDED_OVER' | 'RETURNED') {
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
    notify(`Kamar urut ${rm.room_number} disimpan (${status})`)
  } catch (e: any) {
    notify(e.message || 'Gagal memperbarui status kamar', true)
  }
}

// Tab 5: Checklist ASTON & Perlengkapan
const checklistCatFilter = ref('ALL')
const checklistCategories = computed(() => {
  const set = new Set<string>(['Koordinasi ASTON', 'Keluarga & Kamar', 'Perlengkapan Acara', 'Wisuda & Awarding', 'Teknis & Gladi'])
  for (const c of adminStore.acaraChecklists) {
    if (c.category) set.add(c.category)
  }
  return Array.from(set)
})
const filteredChecklists = computed(() => {
  if (checklistCatFilter.value === 'ALL') return adminStore.acaraChecklists
  return adminStore.acaraChecklists.filter((c) => c.category === checklistCatFilter.value)
})
const checklistProgress = computed(() => {
  const total = adminStore.acaraChecklists.length
  const done = adminStore.acaraChecklists.filter((c) => c.is_done).length
  const pct = total ? Math.round((done / total) * 100) : 0
  return { total, done, pct }
})

const showChecklistModal = ref(false)
const checklistForm = ref({
  id: 0,
  category: 'Koordinasi ASTON',
  title: '',
  pic_name: 'Ariyanto',
  due_date: '19 Des 2026',
  notes: '',
  is_done: false,
})
const chkFileRef = ref<HTMLInputElement | null>(null)
const chkImportMode = ref<'append' | 'replace'>('append')
const importingChk = ref(false)

function openAddChecklist() {
  checklistForm.value = {
    id: 0,
    category: checklistCatFilter.value !== 'ALL' ? checklistCatFilter.value : 'Koordinasi ASTON',
    title: '',
    pic_name: 'Ariyanto',
    due_date: '19 Des 2026',
    notes: '',
    is_done: false,
  }
  showChecklistModal.value = true
}

function openEditChecklist(it: any) {
  checklistForm.value = { ...it }
  showChecklistModal.value = true
}

async function submitChecklist() {
  if (!checklistForm.value.title.trim()) {
    notify('Judul item checklist wajib diisi', true)
    return
  }
  try {
    await adminStore.saveAcaraChecklist(checklistForm.value)
    showChecklistModal.value = false
    notify('Item checklist acara disimpan')
  } catch (e: any) {
    notify(e.message || 'Gagal menyimpan item checklist', true)
  }
}

async function toggleChecklist(it: any) {
  try {
    await adminStore.toggleAcaraChecklist(it.id, !it.is_done)
    notify(`${it.is_done ? 'Dibuka ulang' : 'Selesai'}: ${it.title}`)
  } catch (e: any) {
    notify(e.message || 'Gagal mengubah checklist', true)
  }
}

async function removeChecklist(it: any) {
  const ok = await confirmAction({
    title: 'Hapus Item Checklist?',
    message: `Hapus item "${it.title}"?`,
    confirmLabel: 'Hapus',
    variant: 'danger',
  })
  if (!ok) return
  try {
    await adminStore.deleteAcaraChecklist(it.id)
    notify('Item checklist dihapus')
  } catch (e: any) {
    notify(e.message || 'Gagal menghapus checklist', true)
  }
}

async function onChecklistFilePicked(e: Event) {
  const file = (e.target as HTMLInputElement).files?.[0]
  if (!file) return
  importingChk.value = true
  try {
    const res = await adminStore.importAcaraChecklistFile(file, chkImportMode.value)
    notify(`Berhasil impor ${res.inserted} item checklist ASTON/Acara!`)
  } catch (err: any) {
    notify(err.message || 'Gagal mengimpor checklist Excel', true)
  } finally {
    importingChk.value = false
    if (chkFileRef.value) chkFileRef.value.value = ''
  }
}

async function refreshAllAcara() {
  await Promise.all([
    adminStore.fetchDashboard(),
    adminStore.fetchParticipants(),
    adminStore.fetchRooms(),
    adminStore.fetchRundown(),
    adminStore.fetchAcaraChecklists(),
    eventStore.fetchEventInfo(),
  ])
  syncSettingsDraft()
}

async function handleUnauthorized() {
  await adminStore.logout()
  router.replace('/admin/login?redirect=/acara')
}

async function handleLogout() {
  await adminStore.logout()
  router.push('/')
}

onMounted(async () => {
  if (!adminStore.isAuthenticated) {
    router.replace('/admin/login?redirect=/acara')
    return
  }
  window.addEventListener('elokhub:unauthorized', handleUnauthorized)
  try {
    await refreshAllAcara()
    eventStore.connectSSE({
      onAttendanceUpdated: () => {
        adminStore.fetchDashboard()
        adminStore.fetchParticipants()
      },
      onSettingsUpdated: () => {
        adminStore.fetchDashboard().then(() => syncSettingsDraft())
        adminStore.fetchRooms()
        adminStore.fetchRundown()
      },
      onAcaraChecklistUpdated: () => {
        adminStore.fetchAcaraChecklists()
      },
    })
  } catch (e: any) {
    notify(e?.message || 'Sebagian data acara gagal dimuat', true)
  }
})

onUnmounted(() => {
  window.removeEventListener('elokhub:unauthorized', handleUnauthorized)
  if (statusTimer) clearTimeout(statusTimer)
})
</script>

<template>
  <div
    class="panitia-studio min-h-[100dvh] lg:h-[100dvh] lg:overflow-hidden flex flex-col text-xs transition-colors duration-200"
    :class="isDark ? 'panitia-dark' : 'panitia-light'"
  >
    <!-- =======================================================================
         TOP OBS MENU BAR (Compact Single Strip)
         ======================================================================= -->
    <header class="shrink-0 bg-white border-b border-[#DCDFF2] px-3 py-1.5 flex flex-wrap items-center justify-between gap-2">
      <div class="flex items-center gap-2 min-w-0">
        <div class="w-7 h-7 rounded-lg elok-purple-grad text-white flex items-center justify-center shrink-0">
          <PhCalendarCheck weight="duotone" class="w-4 h-4" />
        </div>
        <h1 class="text-sm font-extrabold">Acara</h1>
        <div class="hidden sm:flex items-center gap-1 ml-1 pl-2 border-l border-[#DCDFF2]">
          <RouterLink to="/operator" class="px-2.5 py-1 rounded-lg hover:bg-[#F4F2FA] text-[#661190] font-bold flex items-center gap-1">
            <PhMonitorPlay weight="duotone" class="w-3.5 h-3.5" /> Operator
          </RouterLink>
          <RouterLink to="/dokumentasi" class="px-2.5 py-1 rounded-lg hover:bg-[#F4F2FA] text-[#661190] font-bold flex items-center gap-1">
            <PhCamera weight="duotone" class="w-3.5 h-3.5" /> Dokumentasi
          </RouterLink>
          <RouterLink to="/admin" class="px-2.5 py-1 rounded-lg hover:bg-[#F4F2FA] text-[#661190] font-bold flex items-center gap-1">
            <PhSlidersHorizontal weight="duotone" class="w-3.5 h-3.5" /> Panel
          </RouterLink>
        </div>
      </div>

      <div class="flex flex-wrap items-center gap-1.5">
        <span
          class="px-2.5 py-1 rounded-lg font-extrabold flex items-center gap-1 text-[11px]"
          :class="quorumReached ? 'bg-emerald-100 text-emerald-800' : 'bg-amber-100 text-amber-800'"
        >
          <PhUsers weight="duotone" class="w-3.5 h-3.5" />
          {{ quorumReached ? `Kuorum ${morningCount}/${totalPax}` : `Kuorum ${morningCount}/${quorumHalfTarget}` }}
        </span>
        <span class="hidden md:inline-flex px-2.5 py-1 rounded-lg bg-[#F4F2FA] border border-[#DCDFF2] text-[#661190] font-bold items-center gap-1 text-[11px] max-w-[220px] truncate">
          <PhTimer weight="duotone" class="w-3.5 h-3.5 shrink-0" />
          <span class="truncate">{{ eventStore.timer.session_title || 'Siap' }}</span>
        </span>
        <button
          type="button"
          class="px-2.5 py-1 rounded-lg bg-amber-400 hover:bg-amber-300 text-[#0A0D14] font-extrabold flex items-center gap-1"
          @click="openBroadcastPush"
        >
          <PhBellRinging weight="fill" class="w-3.5 h-3.5" /> Notif
        </button>
        <button
          type="button"
          class="px-2.5 py-1 rounded-lg border border-[#DCDFF2] bg-white hover:bg-[#F4F2FA] text-[#661190] font-bold flex items-center gap-1"
          @click="refreshAllAcara()"
        >
          <PhArrowsClockwise weight="bold" class="w-3.5 h-3.5" /> Sync
        </button>
        <button
          type="button"
          class="px-2.5 py-1 rounded-lg border border-[#DCDFF2] bg-white hover:bg-[#F4F2FA] text-[#661190] font-bold flex items-center gap-1"
          title="Ubah tema warna ElokHub (Peserta)"
          @click="showThemeModal = true"
        >
          <PhPalette weight="duotone" class="w-3.5 h-3.5" />
          <span class="hidden sm:inline">Tema Hub</span>
        </button>
        <button
          type="button"
          class="px-2.5 py-1 rounded-lg border border-[#DCDFF2] bg-white hover:bg-[#F4F2FA] text-[#661190] font-bold flex items-center gap-1"
          @click="toggleTheme"
        >
          <PhSun v-if="isDark" weight="duotone" class="w-3.5 h-3.5" />
          <PhMoon v-else weight="duotone" class="w-3.5 h-3.5" />
          <span class="hidden sm:inline">{{ isDark ? 'Terang' : 'Gelap' }}</span>
        </button>
        <button
          type="button"
          class="px-2.5 py-1 rounded-lg border border-[#DCDFF2] hover:bg-rose-50 hover:text-rose-700 text-[#6B5B7B] font-bold flex items-center gap-1"
          @click="handleLogout"
        >
          <PhSignOut weight="duotone" class="w-3.5 h-3.5" /> Keluar
        </button>
      </div>
    </header>

    <!-- =======================================================================
         TOP COMPACT STRIP: 4 KPI TILES + LIVE PENGUMUMAN BAR
         ======================================================================= -->
    <section class="shrink-0 px-2 pt-2 grid grid-cols-1 lg:grid-cols-12 gap-2">
      <!-- 4 Compact Metric Tiles -->
      <div class="lg:col-span-6 grid grid-cols-2 sm:grid-cols-4 gap-1.5">
        <button
          type="button"
          class="bg-white rounded-xl border p-2 text-left transition-colors"
          :class="activeTab === 'attendance' ? 'border-[#911CCB]' : 'border-[#DCDFF2] hover:border-[#911CCB]'"
          @click="activeTab = 'attendance'"
        >
          <div class="flex items-center justify-between text-[10px] font-bold text-[#6B5B7B]">
            <span>Pagi</span>
            <span class="text-[#661190]">{{ morningPct }}%</span>
          </div>
          <div class="text-base font-black text-[#661190] tabular-nums leading-tight mt-0.5">
            {{ morningCount }}<span class="text-[11px] font-bold text-[#6B5B7B]">/{{ totalPax }}</span>
          </div>
          <div class="mt-1 h-1.5 rounded-full bg-[#F4F2FA] overflow-hidden">
            <div class="h-full elok-purple-grad" :style="{ width: `${morningPct}%` }"></div>
          </div>
        </button>

        <button
          type="button"
          class="bg-white rounded-xl border border-[#DCDFF2] hover:border-[#911CCB] p-2 text-left transition-colors"
          @click="activeTab = 'attendance'"
        >
          <div class="flex items-center justify-between text-[10px] font-bold text-[#6B5B7B]">
            <span>Malam · ATK</span>
            <span class="text-emerald-700">{{ atkPct }}%</span>
          </div>
          <div class="text-base font-black text-[#911CCB] tabular-nums leading-tight mt-0.5">
            {{ nightCount }} <span class="text-[11px] font-bold text-emerald-700">· {{ atkCount }}</span>
          </div>
          <div class="mt-1 h-1.5 rounded-full bg-[#F4F2FA] overflow-hidden">
            <div class="h-full bg-emerald-500" :style="{ width: `${atkPct}%` }"></div>
          </div>
        </button>

        <button
          type="button"
          class="bg-white rounded-xl border p-2 text-left transition-colors"
          :class="activeTab === 'rooms' ? 'border-[#911CCB]' : 'border-[#DCDFF2] hover:border-[#911CCB]'"
          @click="activeTab = 'rooms'"
        >
          <div class="flex items-center justify-between text-[10px] font-bold text-[#6B5B7B]">
            <span>Kamar</span>
            <span :class="adminStore.dashboard?.settings?.room_reveal_enabled === 'true' ? 'text-emerald-700' : 'text-amber-700'">
              {{ adminStore.dashboard?.settings?.room_reveal_enabled === 'true' ? 'Buka' : 'Kunci' }}
            </span>
          </div>
          <div class="text-base font-black text-[#661190] tabular-nums leading-tight mt-0.5">
            {{ adminStore.dashboard?.handed_rooms || 0 }}<span class="text-[11px] font-bold text-[#6B5B7B]">/{{ adminStore.dashboard?.total_rooms || 17 }}</span>
          </div>
          <div class="text-[10px] text-[#6B5B7B] truncate mt-0.5">
            Out: {{ adminStore.dashboard?.returned_rooms || 0 }}
          </div>
        </button>

        <button
          type="button"
          class="bg-white rounded-xl border p-2 text-left transition-colors"
          :class="activeTab === 'rundown' || activeTab === 'checklist' ? 'border-[#911CCB]' : 'border-[#DCDFF2] hover:border-[#911CCB]'"
          @click="activeTab = 'rundown'"
        >
          <div class="flex items-center justify-between text-[10px] font-bold text-[#6B5B7B]">
            <span>Sesi · Prep</span>
            <span class="text-amber-600">{{ checklistProgress.pct }}%</span>
          </div>
          <div class="text-base font-black text-[#661190] tabular-nums leading-tight mt-0.5">
            {{ rundownStats.done }}/{{ rundownStats.total }}
            <span class="text-[11px] font-bold text-amber-600">· {{ checklistProgress.done }}</span>
          </div>
          <div class="mt-1 h-1.5 rounded-full bg-[#F4F2FA] overflow-hidden">
            <div class="h-full bg-amber-500" :style="{ width: `${checklistProgress.pct}%` }"></div>
          </div>
        </button>
      </div>

      <!-- Compact Live Pengumuman Strip -->
      <div class="lg:col-span-6 bg-white rounded-xl border border-[#DCDFF2] p-2 flex flex-col justify-between gap-1.5">
        <div class="flex items-center gap-1 overflow-x-auto no-scrollbar">
          <PhMegaphone weight="duotone" class="w-3.5 h-3.5 text-[#911CCB] shrink-0" />
          <button
            v-for="pre in quickBroadcastPresets"
            :key="pre.label"
            type="button"
            class="px-2 py-0.5 rounded bg-[#F4F2FA] hover:bg-[#F3E8FF] border border-[#DCDFF2] text-[#661190] font-bold text-[10px] shrink-0"
            @click="sendQuickBanner(pre.text)"
          >
            {{ pre.label }}
          </button>
        </div>
        <div class="flex items-center gap-1.5">
          <input
            v-model="settingsDraft.live_announcement"
            type="text"
            placeholder="Ketik pengumuman langsung ke HP peserta..."
            class="flex-1 min-w-0 px-2.5 py-1.5 rounded-lg bg-[#F4F2FA] border border-[#DCDFF2] focus:outline-none focus:border-[#911CCB]"
            @keyup.enter="saveVenueSettings()"
          />
          <button
            type="button"
            :disabled="savingSettings"
            class="px-3 py-1.5 rounded-lg elok-purple-grad text-white font-extrabold shrink-0 disabled:opacity-60"
            @click="saveVenueSettings()"
          >
            Kirim
          </button>
        </div>
      </div>
    </section>

    <!-- =======================================================================
         MAIN 3-DOCK OBS WORKSPACE (Menu & Kontrol | Utama | QR & Info)
         ======================================================================= -->
    <section class="flex-1 min-h-0 p-2 grid grid-cols-1 lg:grid-cols-12 gap-2">
      <!-- DOCK 1: MENU & KONTROL -->
      <div class="lg:col-span-2 bg-white rounded-xl border border-[#DCDFF2] flex flex-col min-h-0 overflow-hidden">
        <div class="px-2.5 py-1.5 border-b border-[#DCDFF2] font-extrabold text-[11px] uppercase tracking-wider text-[#6B5B7B] shrink-0">
          Menu
        </div>
        <div class="flex-1 overflow-y-auto p-1.5 space-y-2">
          <!-- Vertical OBS Scene-Style Tabs -->
          <div class="space-y-0.5">
            <button
              type="button"
              class="w-full px-2.5 py-1.5 rounded-lg text-left font-bold flex items-center justify-between transition-colors"
              :class="activeTab === 'attendance' ? 'elok-purple-grad text-white' : 'hover:bg-[#F4F2FA] text-[#2B0942]'"
              @click="activeTab = 'attendance'"
            >
              <span class="flex items-center gap-1.5 truncate"><PhQrCode weight="duotone" class="w-3.5 h-3.5 shrink-0" /> Presensi</span>
              <span class="text-[10px] opacity-80 tabular-nums">{{ adminStore.participants.length }}</span>
            </button>
            <button
              type="button"
              class="w-full px-2.5 py-1.5 rounded-lg text-left font-bold flex items-center justify-between transition-colors"
              :class="activeTab === 'rundown' ? 'elok-purple-grad text-white' : 'hover:bg-[#F4F2FA] text-[#2B0942]'"
              @click="activeTab = 'rundown'"
            >
              <span class="flex items-center gap-1.5 truncate"><PhClock weight="duotone" class="w-3.5 h-3.5 shrink-0" /> Rundown</span>
              <span class="text-[10px] opacity-80 tabular-nums">{{ rundownStats.done }}/{{ rundownStats.total }}</span>
            </button>
            <button
              type="button"
              class="w-full px-2.5 py-1.5 rounded-lg text-left font-bold flex items-center justify-between transition-colors"
              :class="activeTab === 'seating' ? 'elok-purple-grad text-white' : 'hover:bg-[#F4F2FA] text-[#2B0942]'"
              @click="activeTab = 'seating'"
            >
              <span class="flex items-center gap-1.5 truncate"><PhSquaresFour weight="duotone" class="w-3.5 h-3.5 shrink-0" /> Meja</span>
              <span class="text-[10px] opacity-80 tabular-nums">{{ seatingGroups.length }}</span>
            </button>
            <button
              type="button"
              class="w-full px-2.5 py-1.5 rounded-lg text-left font-bold flex items-center justify-between transition-colors"
              :class="activeTab === 'rooms' ? 'elok-purple-grad text-white' : 'hover:bg-[#F4F2FA] text-[#2B0942]'"
              @click="activeTab = 'rooms'"
            >
              <span class="flex items-center gap-1.5 truncate"><PhKey weight="duotone" class="w-3.5 h-3.5 shrink-0" /> Kamar</span>
              <span class="text-[10px] opacity-80 tabular-nums">{{ adminStore.rooms.length }}</span>
            </button>
            <button
              type="button"
              class="w-full px-2.5 py-1.5 rounded-lg text-left font-bold flex items-center justify-between transition-colors"
              :class="activeTab === 'checklist' ? 'elok-purple-grad text-white' : 'hover:bg-[#F4F2FA] text-[#2B0942]'"
              @click="activeTab = 'checklist'"
            >
              <span class="flex items-center gap-1.5 truncate"><PhBuildings weight="duotone" class="w-3.5 h-3.5 shrink-0" /> Persiapan</span>
              <span class="text-[10px] opacity-80 tabular-nums">{{ checklistProgress.done }}/{{ checklistProgress.total }}</span>
            </button>
          </div>

          <!-- Quick Live Switches -->
          <div v-if="adminStore.dashboard" class="pt-2 border-t border-[#DCDFF2] space-y-1.5">
            <div class="px-1 text-[10px] font-extrabold uppercase tracking-wider text-[#6B5B7B]">Kontrol</div>

            <button
              type="button"
              class="w-full px-2.5 py-1.5 rounded-lg border flex items-center justify-between font-bold"
              :class="(adminStore.dashboard.settings.checkin_enabled || 'true') === 'true' ? 'bg-emerald-50 border-emerald-300 text-emerald-800' : 'bg-rose-50 border-rose-300 text-rose-800'"
              @click="toggleSetting('checkin_enabled', adminStore.dashboard.settings.checkin_enabled || 'true')"
            >
              <span>Scan QR</span>
              <span>{{ (adminStore.dashboard.settings.checkin_enabled || 'true') === 'true' ? 'Buka' : 'Tutup' }}</span>
            </button>

            <div class="grid grid-cols-2 gap-1">
              <button
                type="button"
                class="py-1.5 rounded-lg font-extrabold border"
                :class="adminStore.dashboard.settings.active_checkin_session !== 'NIGHT' ? 'bg-[#661190] text-white border-[#661190]' : 'bg-[#F4F2FA] border-[#DCDFF2] text-[#6B5B7B]'"
                @click="switchCheckinSession('MORNING')"
              >
                Pagi
              </button>
              <button
                type="button"
                class="py-1.5 rounded-lg font-extrabold border"
                :class="adminStore.dashboard.settings.active_checkin_session === 'NIGHT' ? 'bg-[#661190] text-white border-[#661190]' : 'bg-[#F4F2FA] border-[#DCDFF2] text-[#6B5B7B]'"
                @click="switchCheckinSession('NIGHT')"
              >
                Malam
              </button>
            </div>

            <button
              type="button"
              class="w-full px-2.5 py-1.5 rounded-lg border flex items-center justify-between font-bold"
              :class="adminStore.dashboard.settings.room_reveal_enabled === 'true' ? 'bg-emerald-50 border-emerald-300 text-emerald-800' : 'bg-[#F4F2FA] border-[#DCDFF2] text-[#2B0942]'"
              @click="toggleSetting('room_reveal_enabled', adminStore.dashboard.settings.room_reveal_enabled)"
            >
              <span>Kamar</span>
              <span>{{ adminStore.dashboard.settings.room_reveal_enabled === 'true' ? 'Terbuka' : 'Terkunci' }}</span>
            </button>

            <button
              type="button"
              class="w-full px-2.5 py-1.5 rounded-lg border flex items-center justify-between font-bold"
              :class="adminStore.dashboard.settings.reveal_venue_name === 'true' ? 'bg-emerald-50 border-emerald-300 text-emerald-800' : 'bg-[#F4F2FA] border-[#DCDFF2] text-[#2B0942]'"
              @click="toggleSetting('reveal_venue_name', adminStore.dashboard.settings.reveal_venue_name)"
            >
              <span>Hotel</span>
              <span>{{ adminStore.dashboard.settings.reveal_venue_name === 'true' ? 'ASTON' : 'Samarkan' }}</span>
            </button>
          </div>
        </div>
      </div>

      <!-- DOCK 2: WORKSPACE UTAMA -->
      <div class="lg:col-span-7 bg-white rounded-xl border border-[#DCDFF2] flex flex-col min-h-0 overflow-hidden">
        <!-- Dock 2 Header Bar -->
        <div class="px-2.5 py-1.5 border-b border-[#DCDFF2] flex flex-wrap items-center justify-between gap-2 shrink-0">
          <span class="font-extrabold text-[11px] uppercase tracking-wider text-[#6B5B7B]">
            {{ ACARA_TAB_TITLE[activeTab] }}
          </span>

          <div class="flex flex-wrap items-center gap-1">
            <template v-if="activeTab === 'attendance'">
              <button type="button" class="px-2 py-1 rounded-lg elok-purple-grad text-white font-bold flex items-center gap-1" @click="openAddParticipant">
                <PhPlus weight="bold" class="w-3 h-3" /> Tambah
              </button>
              <button type="button" class="px-2 py-1 rounded-lg bg-[#F3E8FF] text-[#661190] font-bold flex items-center gap-1" @click="activeImportModal = 'participants'">
                <PhFileXls weight="duotone" class="w-3.5 h-3.5" /> Import
              </button>
              <button type="button" class="px-2 py-1 rounded-lg bg-emerald-50 border border-emerald-200 text-emerald-800 font-bold flex items-center gap-1" @click="downloadAuthenticatedFile('/api/admin/attendance/export', 'rekap_kehadiran_elok2027.csv')">
                <PhDownloadSimple weight="bold" class="w-3 h-3" /> Export
              </button>
            </template>
            <template v-else-if="activeTab === 'rundown'">
              <button type="button" class="px-2 py-1 rounded-lg elok-purple-grad text-white font-bold flex items-center gap-1" @click="showNewRundownModal = true">
                <PhPlus weight="bold" class="w-3 h-3" /> Tambah
              </button>
              <button type="button" class="px-2 py-1 rounded-lg bg-[#F3E8FF] text-[#661190] font-bold flex items-center gap-1" @click="activeImportModal = 'rundown'">
                <PhFileXls weight="duotone" class="w-3.5 h-3.5" /> Import
              </button>
            </template>
            <template v-else-if="activeTab === 'seating'">
              <div class="inline-flex rounded-lg border border-[#DCDFF2] bg-[#F4F2FA] p-0.5 text-[10px] font-bold">
                <button
                  type="button"
                  class="px-2 py-0.5 rounded-md transition-colors"
                  :class="seatingViewMode === 'map3d' ? 'bg-[#661190] text-white' : 'text-[#6B5B7B]'"
                  @click="seatingViewMode = 'map3d'"
                >
                  Denah 3D Absen
                </button>
                <button
                  type="button"
                  class="px-2 py-0.5 rounded-md transition-colors"
                  :class="seatingViewMode === 'cards' ? 'bg-[#661190] text-white' : 'text-[#6B5B7B]'"
                  @click="seatingViewMode = 'cards'"
                >
                  Daftar Meja
                </button>
              </div>
              <select v-model="selectedDivisionSeating" class="px-2 py-1 rounded-lg bg-[#F4F2FA] border border-[#DCDFF2] font-bold text-[11px]">
                <option value="ALL">Semua Divisi</option>
                <option v-for="div in divisionOptions" :key="div" :value="div">{{ div }}</option>
              </select>
            </template>
            <template v-else-if="activeTab === 'rooms'">
              <div class="flex items-center gap-1">
                <button
                  v-for="rf in [
                    { id: 'ALL', label: 'Semua' },
                    { id: 'WAITING', label: 'Belum' },
                    { id: 'HANDED_OVER', label: 'Serah' },
                    { id: 'RETURNED', label: 'Out' },
                  ]"
                  :key="rf.id"
                  type="button"
                  class="px-2 py-0.5 rounded font-bold text-[10px] border"
                  :class="roomFilter === rf.id ? 'bg-[#661190] text-white border-[#661190]' : 'bg-[#F4F2FA] text-[#6B5B7B] border-[#DCDFF2]'"
                  @click="roomFilter = rf.id as any"
                >
                  {{ rf.label }}
                </button>
              </div>
            </template>
            <template v-else-if="activeTab === 'checklist'">
              <button type="button" class="px-2 py-1 rounded-lg elok-purple-grad text-white font-bold flex items-center gap-1" @click="openAddChecklist">
                <PhPlus weight="bold" class="w-3 h-3" /> Tambah
              </button>
              <button type="button" class="px-2 py-1 rounded-lg bg-[#F3E8FF] text-[#661190] font-bold flex items-center gap-1" @click="activeImportModal = 'checklist'">
                <PhFileXls weight="duotone" class="w-3.5 h-3.5" /> Import
              </button>
            </template>
          </div>
        </div>

        <!-- TAB 1: PRESENSI -->
        <template v-if="activeTab === 'attendance'">
          <div class="p-2 border-b border-[#DCDFF2] flex flex-wrap items-center gap-1.5 shrink-0">
            <div class="relative flex-1 min-w-[160px]">
              <PhMagnifyingGlass weight="bold" class="w-3.5 h-3.5 text-[#6B5B7B] absolute left-2.5 top-1/2 -translate-y-1/2" />
              <input
                v-model="searchParticipant"
                type="text"
                placeholder="Cari nama, divisi, meja, kamar..."
                class="w-full pl-8 pr-2.5 py-1.5 rounded-lg bg-[#F4F2FA] border border-[#DCDFF2] focus:outline-none focus:border-[#911CCB]"
              />
            </div>
            <select v-model="attendanceFilter" class="px-2.5 py-1.5 rounded-lg bg-[#F4F2FA] border border-[#DCDFF2] font-bold">
              <option value="ALL">Semua ({{ adminStore.participants.length }})</option>
              <option value="UNCHECKED_MORNING">Belum Pagi</option>
              <option value="UNCHECKED_NIGHT">Belum Malam</option>
              <option value="UNCHECKED_ATK">Belum ATK</option>
              <option value="PENDAMPING">Keluarga</option>
            </select>
          </div>
          <div class="flex-1 overflow-y-auto px-2">
            <table class="w-full text-left border-collapse">
              <thead class="sticky top-0 bg-white z-10">
                <tr class="border-b border-[#DCDFF2] text-[#6B5B7B] text-[10px] uppercase">
                  <th class="py-2 pr-2">Peserta</th>
                  <th class="py-2 pr-2">Divisi · Meja · Kamar</th>
                  <th class="py-2 px-1 text-center">Pagi</th>
                  <th class="py-2 px-1 text-center">Malam</th>
                  <th class="py-2 px-1 text-center">ATK</th>
                  <th class="py-2 pl-1 text-right">Aksi</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="p in filteredParticipants" :key="p.id" class="border-b border-[#DCDFF2]/60 hover:bg-[#F4F2FA]/60">
                  <td class="py-1.5 pr-2">
                    <div class="font-bold leading-tight">{{ p.full_name }}</div>
                    <div class="text-[10px] text-[#6B5B7B]">{{ p.participant_type }} · {{ p.arrival_slot }}</div>
                  </td>
                  <td class="py-1.5 pr-2">
                    <div class="font-semibold leading-tight">{{ p.division }}</div>
                    <div class="text-[10px] text-[#6B5B7B]">{{ p.table_label || '-' }} · Kmr {{ p.room_number || '-' }}</div>
                  </td>
                  <td class="py-1.5 px-1 text-center">
                    <span v-if="p.participant_type === 'PENDAMPING'" class="px-1.5 py-0.5 rounded bg-amber-50 text-amber-800 text-[10px] font-bold">Bebas</span>
                    <button
                      v-else
                      type="button"
                      class="px-2 py-1 rounded font-bold text-[10px]"
                      :class="p.morning_checked_in ? 'bg-emerald-100 text-emerald-800' : 'bg-[#F4F2FA] text-[#6B5B7B]'"
                      @click="adminStore.toggleAttendance(p.id, 'MORNING', !p.morning_checked_in)"
                    >
                      {{ p.morning_checked_in ? 'Hadir' : 'Belum' }}
                    </button>
                  </td>
                  <td class="py-1.5 px-1 text-center">
                    <span v-if="p.participant_type === 'PENDAMPING'" class="px-1.5 py-0.5 rounded bg-amber-50 text-amber-800 text-[10px] font-bold">Bebas</span>
                    <button
                      v-else
                      type="button"
                      class="px-2 py-1 rounded font-bold text-[10px]"
                      :class="p.night_checked_in ? 'bg-[#F3E8FF] text-[#661190]' : 'bg-[#F4F2FA] text-[#6B5B7B]'"
                      @click="adminStore.toggleAttendance(p.id, 'NIGHT', !p.night_checked_in)"
                    >
                      {{ p.night_checked_in ? 'Hadir' : 'Belum' }}
                    </button>
                  </td>
                  <td class="py-1.5 px-1 text-center">
                    <button
                      type="button"
                      class="px-2 py-1 rounded font-bold text-[10px]"
                      :class="p.atk_received ? 'bg-amber-100 text-amber-900' : 'bg-[#F4F2FA] text-[#6B5B7B]'"
                      @click="adminStore.toggleAttendance(p.id, 'ATK', !p.atk_received)"
                    >
                      {{ p.atk_received ? 'Sudah' : 'Belum' }}
                    </button>
                  </td>
                  <td class="py-1.5 pl-1 text-right whitespace-nowrap">
                    <button type="button" class="p-1 rounded text-amber-600 hover:bg-amber-50" title="Colek / Panggil Notif" @click="openColekParticipant(p)">
                      <PhBellRinging weight="duotone" class="w-3.5 h-3.5" />
                    </button>
                    <button type="button" class="p-1 rounded text-[#661190] hover:bg-[#F3E8FF]" title="QR" @click="openParticipantQR(p)">
                      <PhQrCode weight="duotone" class="w-3.5 h-3.5" />
                    </button>
                    <button type="button" class="p-1 rounded text-[#661190] hover:bg-[#F3E8FF]" title="Edit" @click="openEditParticipant(p)">
                      <PhPencilSimple weight="duotone" class="w-3.5 h-3.5" />
                    </button>
                    <button type="button" class="p-1 rounded text-rose-600 hover:bg-rose-50" title="Hapus" @click="removeParticipant(p)">
                      <PhTrash weight="duotone" class="w-3.5 h-3.5" />
                    </button>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </template>

        <!-- TAB 2: RUNDOWN -->
        <template v-else-if="activeTab === 'rundown'">
          <div class="p-2 border-b border-[#DCDFF2] flex flex-wrap items-center gap-1.5 shrink-0">
            <div class="relative flex-1 min-w-[150px]">
              <PhMagnifyingGlass weight="bold" class="w-3.5 h-3.5 text-[#6B5B7B] absolute left-2.5 top-1/2 -translate-y-1/2" />
              <input v-model="searchRundown" type="text" placeholder="Cari sesi atau PIC..." class="w-full pl-8 pr-2.5 py-1.5 rounded-lg bg-[#F4F2FA] border border-[#DCDFF2]" />
            </div>
            <div class="flex flex-wrap gap-1">
              <button
                v-for="f in [
                  { id: 'ALL', label: 'Semua' },
                  { id: 'DAY1', label: 'H1' },
                  { id: 'DAY2', label: 'H2' },
                  { id: 'RUNNING', label: 'Jalan' },
                  { id: 'DONE', label: 'Selesai' },
                ]"
                :key="f.id"
                type="button"
                class="px-2 py-1 rounded font-bold text-[10px] border"
                :class="rundownFilter === f.id ? 'bg-[#661190] text-white border-[#661190]' : 'bg-[#F4F2FA] text-[#6B5B7B] border-[#DCDFF2]'"
                @click="rundownFilter = f.id as any"
              >
                {{ f.label }}
              </button>
            </div>
          </div>
          <div class="flex-1 overflow-y-auto p-2 space-y-1.5">
            <div
              v-for="r in filteredRundown"
              :key="r.id"
              class="p-2.5 rounded-xl border space-y-1.5"
              :class="
                r.exec_status === 'RUNNING'
                  ? 'bg-[#F3E8FF]/70 border-[#911CCB]'
                  : r.exec_status === 'DONE'
                  ? 'bg-emerald-50/60 border-emerald-200'
                  : 'bg-[#F4F2FA]/60 border-[#DCDFF2]'
              "
            >
              <div class="flex flex-wrap items-center justify-between gap-2">
                <div class="min-w-0 flex-1">
                  <div class="flex flex-wrap items-center gap-1 text-[10px]">
                    <span class="px-1.5 py-0.5 rounded bg-[#2B0942] text-[#FDE68A] font-bold tabular-nums">{{ r.start_time }}–{{ r.end_time }}</span>
                    <span class="font-bold text-[#6B5B7B]">{{ r.pic_label }}</span>
                    <span v-if="!r.is_public" class="px-1.5 py-0.5 rounded bg-amber-100 text-amber-900 font-bold">Internal</span>
                    <span v-if="getRundownDrift(r)" class="px-1.5 py-0.5 rounded font-bold" :class="getRundownDrift(r)?.cls">{{ getRundownDrift(r)?.label }}</span>
                  </div>
                  <div class="font-extrabold mt-0.5">{{ r.title }}</div>
                  <div v-if="r.committee_note" class="text-[10px] text-[#661190] font-semibold">Catatan: {{ r.committee_note }}</div>
                </div>
                <div class="flex flex-wrap items-center gap-1 shrink-0">
                  <button type="button" class="px-2 py-1 rounded font-bold text-[10px] border" :class="(!r.exec_status || r.exec_status === 'PENDING') ? 'bg-[#2B0942] text-white border-[#2B0942]' : 'bg-white border-[#DCDFF2]'" @click="setRundownExecStatus(r, 'PENDING')">Belum</button>
                  <button type="button" class="px-2 py-1 rounded font-bold text-[10px] border" :class="r.exec_status === 'RUNNING' ? 'bg-[#911CCB] text-white border-[#911CCB]' : 'bg-white border-[#DCDFF2]'" @click="setRundownExecStatus(r, 'RUNNING')">Jalan</button>
                  <button type="button" class="px-2 py-1 rounded font-bold text-[10px] border" :class="r.exec_status === 'DONE' ? 'bg-emerald-600 text-white border-emerald-600' : 'bg-white border-[#DCDFF2]'" @click="setRundownExecStatus(r, 'DONE')">Selesai</button>
                  <button type="button" class="p-1 rounded bg-white border border-[#DCDFF2]" title="Lewati" @click="setRundownExecStatus(r, 'SKIPPED')"><PhSkipForward weight="bold" class="w-3 h-3" /></button>
                  <button type="button" class="px-2 py-1 rounded bg-[#F5CB5C] text-[#2B0942] font-bold text-[10px]" @click="pushRundownToTimer(r)">Timer</button>
                  <button type="button" class="px-2 py-1 rounded bg-white border border-[#DCDFF2] font-bold text-[10px]" @click="openInlineNote(r)">Catatan</button>
                  <button type="button" class="p-1 rounded text-[#661190]" @click="editingRundown = { ...r }"><PhPencilSimple weight="duotone" class="w-3.5 h-3.5" /></button>
                  <button type="button" class="p-1 rounded text-rose-600" @click="removeRundownRow(r)"><PhTrash weight="duotone" class="w-3.5 h-3.5" /></button>
                </div>
              </div>
              <div v-if="noteEditingId === r.id" class="flex gap-1.5 pt-1 border-t border-[#DCDFF2]">
                <input v-model="noteDraft" type="text" placeholder="Catatan sesi..." class="flex-1 px-2 py-1 rounded bg-white border border-[#DCDFF2]" />
                <button type="button" class="px-2.5 py-1 rounded elok-purple-grad text-white font-bold" @click="saveInlineNote(r)">Simpan</button>
                <button type="button" class="px-2 py-1 rounded bg-white border border-[#DCDFF2]" @click="noteEditingId = null">Batal</button>
              </div>
            </div>
          </div>
        </template>

        <!-- TAB 3: MEJA -->
        <template v-else-if="activeTab === 'seating'">
          <div v-if="seatingViewMode === 'map3d'" class="flex-1 overflow-y-auto p-2.5">
            <CommitteeSeatingMapPanel
              :division-filter="selectedDivisionSeating"
              height-class="h-[460px] lg:h-[520px]"
              @notify="notify"
            />
          </div>
          <div v-else class="flex-1 overflow-y-auto p-2 grid grid-cols-1 md:grid-cols-2 gap-2 content-start">
            <div v-for="g in seatingGroups" :key="g.tableLabel" class="rounded-xl border border-[#DCDFF2] bg-[#F4F2FA]/60 p-2.5 space-y-2">
              <div class="flex items-center justify-between gap-2">
                <div>
                  <div class="font-extrabold">{{ g.tableLabel }}</div>
                  <div class="text-[10px] font-bold text-[#911CCB]">{{ g.divisions.join(' · ') || 'Campuran' }}</div>
                </div>
                <span class="px-2 py-0.5 rounded bg-white border border-[#DCDFF2] font-extrabold text-[10px] text-[#661190]">
                  {{ g.morningCount }}/{{ g.timElokCount || g.members.length }}
                </span>
              </div>
              <div class="space-y-1">
                <div v-for="m in g.members" :key="m.id" class="flex items-center justify-between gap-1.5 px-2 py-1 rounded-lg bg-white border border-[#DCDFF2]">
                  <button type="button" class="text-left min-w-0 flex-1" @click="openEditParticipant(m)">
                    <div class="font-bold truncate">{{ m.full_name }}</div>
                    <div class="text-[10px] text-[#6B5B7B] truncate">Kmr {{ m.room_number || '-' }}</div>
                  </button>
                  <div class="flex items-center gap-1 shrink-0">
                    <span v-if="m.participant_type === 'PENDAMPING'" class="px-1.5 py-0.5 rounded text-[10px] font-bold bg-slate-100 text-slate-600">Klg</span>
                    <button
                      v-else
                      type="button"
                      class="px-1.5 py-0.5 rounded text-[10px] font-bold"
                      :class="m.morning_checked_in ? 'bg-emerald-100 text-emerald-800' : 'bg-[#F4F2FA] text-[#6B5B7B]'"
                      @click="adminStore.toggleAttendance(m.id, 'MORNING', !m.morning_checked_in)"
                    >
                      {{ m.morning_checked_in ? 'Hadir' : 'Belum' }}
                    </button>
                    <button
                      type="button"
                      class="px-1.5 py-0.5 rounded text-[10px] font-bold"
                      :class="m.atk_received ? 'bg-amber-100 text-amber-900' : 'bg-[#F4F2FA] text-[#6B5B7B]'"
                      @click="adminStore.toggleAttendance(m.id, 'ATK', !m.atk_received)"
                    >
                      ATK
                    </button>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </template>

        <!-- TAB 4: KAMAR -->
        <template v-else-if="activeTab === 'rooms'">
          <div class="flex-1 overflow-y-auto p-2 grid grid-cols-1 md:grid-cols-2 gap-2 content-start">
            <div
              v-for="rm in filteredRooms"
              :key="rm.room_number"
              class="rounded-xl border p-2.5 space-y-2"
              :class="rm.status === 'HANDED_OVER' ? 'border-emerald-300 bg-emerald-50/30' : rm.status === 'RETURNED' ? 'border-[#911CCB]/40 bg-[#F3E8FF]/20' : 'border-[#DCDFF2] bg-[#F4F2FA]/40'"
            >
              <div class="flex items-center justify-between gap-2">
                <div class="font-extrabold text-[#661190] flex items-center gap-1">
                  <PhKey weight="duotone" class="w-3.5 h-3.5" /> Kamar {{ rm.room_number }}
                </div>
                <span class="px-2 py-0.5 rounded bg-white border border-[#DCDFF2] font-bold text-[10px]">
                  {{ rm.bed_type }}<span v-if="rm.children_count > 0"> +{{ rm.children_count }}A</span>
                </span>
              </div>
              <div class="space-y-1">
                <div v-for="o in rm.occupants" :key="o.id" class="flex items-center justify-between text-[10px] bg-white px-2 py-1 rounded border border-[#DCDFF2]">
                  <span class="font-bold truncate">{{ o.full_name }}</span>
                  <span class="text-[#6B5B7B] shrink-0">{{ o.participant_type === 'PENDAMPING' ? 'Klg' : o.division }}</span>
                </div>
              </div>
              <div class="grid grid-cols-2 gap-1.5">
                <input v-model="rm.physical_room_number" type="text" placeholder="No. Kamar" class="p-1.5 rounded-lg bg-white border border-[#DCDFF2]" />
                <select v-model="rm.bed_type" class="p-1.5 rounded-lg bg-white border border-[#DCDFF2]">
                  <option value="TWIN">TWIN</option>
                  <option value="KING">KING</option>
                  <option value="KING + EXTRA BED">KING + EB</option>
                  <option value="SUITE">SUITE</option>
                </select>
                <select v-model="rm.picked_up_by_name" class="p-1.5 rounded-lg bg-white border border-[#DCDFF2]">
                  <option value="">Pengambil...</option>
                  <option v-for="o in rm.occupants" :key="o.id" :value="o.full_name">{{ o.full_name }}</option>
                </select>
                <select v-model="rm.returned_by_name" class="p-1.5 rounded-lg bg-white border border-[#DCDFF2]">
                  <option value="">Pengembali...</option>
                  <option v-for="o in rm.occupants" :key="o.id" :value="o.full_name">{{ o.full_name }}</option>
                </select>
              </div>
              <input v-model="rm.notes" type="text" placeholder="Catatan kamar..." class="w-full p-1.5 rounded-lg bg-white border border-[#DCDFF2]" />
              <div class="flex gap-1">
                <button type="button" class="flex-1 py-1.5 rounded-lg bg-emerald-600 text-white font-bold text-[11px]" @click="saveRoom(rm, 'HANDED_OVER')">Serahkan</button>
                <button type="button" class="flex-1 py-1.5 rounded-lg bg-[#661190] text-white font-bold text-[11px]" @click="saveRoom(rm, 'RETURNED')">Check-Out</button>
                <button v-if="rm.status !== 'WAITING'" type="button" class="px-2 py-1.5 rounded-lg bg-white border border-[#DCDFF2] font-bold text-[11px]" @click="saveRoom(rm, 'WAITING')">Reset</button>
              </div>
            </div>
          </div>
        </template>

        <!-- TAB 5: PERSIAPAN -->
        <template v-else-if="activeTab === 'checklist'">
          <div class="p-2 border-b border-[#DCDFF2] flex flex-wrap gap-1 shrink-0">
            <button
              type="button"
              class="px-2 py-1 rounded font-bold text-[10px] border"
              :class="checklistCatFilter === 'ALL' ? 'bg-[#661190] text-white border-[#661190]' : 'bg-[#F4F2FA] text-[#6B5B7B] border-[#DCDFF2]'"
              @click="checklistCatFilter = 'ALL'"
            >
              Semua ({{ adminStore.acaraChecklists.length }})
            </button>
            <button
              v-for="cat in checklistCategories"
              :key="cat"
              type="button"
              class="px-2 py-1 rounded font-bold text-[10px] border"
              :class="checklistCatFilter === cat ? 'bg-[#661190] text-white border-[#661190]' : 'bg-[#F4F2FA] text-[#6B5B7B] border-[#DCDFF2]'"
              @click="checklistCatFilter = cat"
            >
              {{ cat }}
            </button>
          </div>
          <div class="flex-1 overflow-y-auto p-2 space-y-1.5">
            <div
              v-for="it in filteredChecklists"
              :key="it.id"
              class="p-2.5 rounded-xl border flex items-start justify-between gap-2"
              :class="it.is_done ? 'bg-emerald-50/70 border-emerald-200' : 'bg-[#F4F2FA]/60 border-[#DCDFF2]'"
            >
              <button type="button" class="flex items-start gap-2 text-left flex-1 min-w-0" @click="toggleChecklist(it)">
                <div class="w-5 h-5 rounded flex items-center justify-center shrink-0 mt-0.5" :class="it.is_done ? 'bg-emerald-600 text-white' : 'bg-white border border-[#DCDFF2] text-[#6B5B7B]'">
                  <PhCheckCircle v-if="it.is_done" weight="duotone" class="w-3.5 h-3.5" />
                  <PhCircle v-else weight="bold" class="w-3.5 h-3.5" />
                </div>
                <div class="min-w-0">
                  <div class="flex flex-wrap gap-1 text-[10px]">
                    <span class="px-1.5 py-0.5 rounded bg-[#F3E8FF] text-[#661190] font-bold">{{ it.category }}</span>
                    <span class="font-bold text-[#6B5B7B]">{{ it.pic_name }}</span>
                    <span v-if="it.due_date" class="px-1.5 py-0.5 rounded bg-amber-100 text-amber-900 font-bold">{{ it.due_date }}</span>
                  </div>
                  <div class="font-bold mt-0.5" :class="it.is_done ? 'line-through opacity-70' : ''">{{ it.title }}</div>
                  <div v-if="it.notes" class="text-[10px] text-[#6B5B7B]">{{ it.notes }}</div>
                </div>
              </button>
              <div class="flex items-center gap-1 shrink-0">
                <button type="button" class="p-1 rounded text-[#661190]" @click="openEditChecklist(it)"><PhPencilSimple weight="duotone" class="w-3.5 h-3.5" /></button>
                <button type="button" class="p-1 rounded text-rose-600" @click="removeChecklist(it)"><PhTrash weight="duotone" class="w-3.5 h-3.5" /></button>
              </div>
            </div>
          </div>
        </template>
      </div>

      <!-- DOCK 3: QR, INFO & DIVISI -->
      <div class="lg:col-span-3 bg-white rounded-xl border border-[#DCDFF2] flex flex-col min-h-0 overflow-hidden">
        <div class="px-2.5 py-1.5 border-b border-[#DCDFF2] flex items-center justify-between shrink-0">
          <span class="font-extrabold text-[11px] uppercase tracking-wider text-[#6B5B7B]">QR &amp; Info</span>
          <button type="button" class="px-2 py-0.5 rounded bg-[#F3E8FF] text-[#661190] font-extrabold text-[10px]" @click="showVenueInfoModal = true">
            Edit Info
          </button>
        </div>

        <div class="flex-1 overflow-y-auto p-2 space-y-2">
          <!-- Compact Dynamic Attendance QR -->
          <div class="p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2] flex items-center gap-2.5">
            <img
              v-if="checkinQR.qrDataUrl.value"
              :src="checkinQR.qrDataUrl.value"
              class="w-20 h-20 rounded-lg border border-[#DCDFF2] p-1 bg-white shrink-0"
            />
            <div class="min-w-0 flex-1 space-y-1.5">
              <div class="font-extrabold">QR Absen Dinamis</div>
              <div class="text-[10px] text-[#6B5B7B] tabular-nums">
                <template v-if="checkinQR.state.value">Berganti dalam {{ checkinQR.remainingLabel.value }}</template>
                <template v-else>{{ checkinQR.error.value || 'Memuat...' }}</template>
              </div>
              <RouterLink
                to="/admin/qr-absen"
                target="_blank"
                class="w-full py-1.5 px-2 rounded-lg elok-purple-grad text-white font-bold flex items-center justify-center gap-1 text-[11px]"
              >
                Buka Layar QR
              </RouterLink>
            </div>
          </div>

          <!-- Venue & LO Summary -->
          <div class="p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2] space-y-1 text-[11px]">
            <div class="flex items-center justify-between">
              <span class="font-extrabold">Info Lokasi &amp; LO</span>
              <span class="text-[10px] font-bold text-[#661190]">{{ contactsDraft.length }} LO</span>
            </div>
            <div class="text-[#6B5B7B] truncate">Ruang: <strong class="text-[#2B0942]">{{ settingsDraft.default_hall_name || '-' }}</strong></div>
            <div class="text-[#6B5B7B] truncate">Lantai: <strong class="text-[#2B0942]">{{ settingsDraft.default_hall_floor || '-' }}</strong></div>
            <div class="text-[#6B5B7B] truncate">Makan: <strong class="text-[#2B0942]">{{ settingsDraft.dining_location || '-' }}</strong></div>
          </div>

          <!-- Division Breakdown -->
          <div v-if="adminStore.dashboard?.division_stats?.length" class="p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2] space-y-2">
            <div class="font-extrabold text-[11px]">Divisi</div>
            <div v-for="d in adminStore.dashboard.division_stats" :key="d.division" class="space-y-0.5">
              <div class="flex items-center justify-between text-[10px]">
                <span class="font-bold truncate pr-1">{{ d.division }}</span>
                <span class="text-[#6B5B7B] tabular-nums shrink-0">{{ d.morning_in }}/{{ d.total }} · ATK {{ d.atk_in ?? 0 }}</span>
              </div>
              <div class="h-1.5 rounded-full bg-white overflow-hidden">
                <div class="h-full elok-purple-grad" :style="{ width: `${d.total ? Math.round((d.morning_in / d.total) * 100) : 0}%` }"></div>
              </div>
            </div>
          </div>
        </div>
      </div>
    </section>

    <!-- =======================================================================
         BOTTOM OBS STATUS BAR
         ======================================================================= -->
    <footer class="shrink-0 bg-white border-t border-[#DCDFF2] px-3 py-1 flex flex-wrap items-center justify-between gap-2 text-[11px] font-bold text-[#6B5B7B]">
      <div class="flex items-center gap-3">
        <span class="flex items-center gap-1.5 text-emerald-700">
          <span class="w-2 h-2 rounded-full bg-emerald-500"></span> LIVE
        </span>
        <span>Pagi: <strong class="text-[#2B0942] tabular-nums">{{ morningCount }}/{{ totalPax }}</strong></span>
        <span>Malam: <strong class="text-[#2B0942] tabular-nums">{{ nightCount }}/{{ totalPax }}</strong></span>
        <span>ATK: <strong class="text-[#2B0942] tabular-nums">{{ atkCount }}/{{ totalPax }}</strong></span>
        <span class="hidden sm:inline">Kamar: <strong class="text-[#2B0942] tabular-nums">{{ adminStore.dashboard?.handed_rooms || 0 }}/{{ adminStore.dashboard?.total_rooms || 17 }}</strong></span>
      </div>
      <div class="text-[10px]">ElokHub · Studio Acara</div>
    </footer>

    <!-- =======================================================================
         MODALS (Import, Info Lokasi & LO, CRUD Peserta/Rundown/Checklist, QR)
         ======================================================================= -->
    <!-- Import Excel Modal -->
    <div v-if="activeImportModal !== 'none'" class="fixed inset-0 z-50 bg-black/55 backdrop-blur-xs flex items-center justify-center p-4" @click.self="activeImportModal = 'none'">
      <div class="w-full max-w-md bg-white rounded-2xl border border-[#DCDFF2] p-5 space-y-3 shadow-2xl">
        <div class="flex items-center justify-between">
          <h3 class="font-extrabold text-sm">
            {{ activeImportModal === 'participants' ? 'Import Peserta' : activeImportModal === 'rundown' ? 'Import Rundown' : 'Import Persiapan' }}
          </h3>
          <button type="button" class="p-1 rounded-lg bg-[#F4F2FA]" @click="activeImportModal = 'none'"><PhX weight="bold" class="w-4 h-4" /></button>
        </div>

        <template v-if="activeImportModal === 'participants'">
          <div class="flex items-center gap-2">
            <select v-model="pImportMode" class="flex-1 p-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2] font-bold">
              <option value="upsert">Update / Gabung</option>
              <option value="replace">Ganti Semua</option>
            </select>
            <button type="button" class="px-3 py-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2] text-[#661190] font-bold flex items-center gap-1" @click="downloadAuthenticatedFile('/api/admin/templates/participants.xlsx', 'template_peserta_elokhub.xlsx')">
              <PhDownloadSimple weight="bold" class="w-4 h-4" /> Template
            </button>
          </div>
          <label class="w-full py-3 rounded-xl elok-purple-grad text-white font-extrabold flex items-center justify-center gap-1.5 cursor-pointer">
            <PhCloudArrowUp weight="duotone" class="w-4 h-4" />
            {{ importingParticipants ? 'Mengimpor...' : 'Upload Excel / CSV' }}
            <input ref="pImportRef" type="file" accept=".xlsx,.csv" class="hidden" :disabled="importingParticipants" @change="onParticipantFilePicked" />
          </label>
        </template>

        <template v-else-if="activeImportModal === 'rundown'">
          <div class="flex items-center gap-2">
            <select v-model="rundownImportMode" class="flex-1 p-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2] font-bold">
              <option value="replace">Ganti Rundown</option>
              <option value="append">Tambah Baris</option>
            </select>
            <button type="button" class="px-3 py-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2] text-[#661190] font-bold flex items-center gap-1" @click="downloadAuthenticatedFile('/api/admin/templates/rundown.xlsx', 'template_rundown_elokhub.xlsx')">
              <PhDownloadSimple weight="bold" class="w-4 h-4" /> Template
            </button>
          </div>
          <label class="w-full py-3 rounded-xl elok-purple-grad text-white font-extrabold flex items-center justify-center gap-1.5 cursor-pointer">
            <PhCloudArrowUp weight="duotone" class="w-4 h-4" />
            {{ importingRundown ? 'Mengimpor...' : 'Upload Excel / CSV' }}
            <input ref="rundownFileRef" type="file" accept=".xlsx,.csv" class="hidden" :disabled="importingRundown" @change="onRundownFilePicked" />
          </label>
        </template>

        <template v-else>
          <div class="flex items-center gap-2">
            <select v-model="chkImportMode" class="flex-1 p-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2] font-bold">
              <option value="append">Tambah Item</option>
              <option value="replace">Ganti Semua</option>
            </select>
            <button type="button" class="px-3 py-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2] text-[#661190] font-bold flex items-center gap-1" @click="downloadAuthenticatedFile('/api/admin/templates/checklist.xlsx', 'template_checklist_acara_elokhub.xlsx')">
              <PhDownloadSimple weight="bold" class="w-4 h-4" /> Template
            </button>
          </div>
          <label class="w-full py-3 rounded-xl elok-purple-grad text-white font-extrabold flex items-center justify-center gap-1.5 cursor-pointer">
            <PhCloudArrowUp weight="duotone" class="w-4 h-4" />
            {{ importingChk ? 'Mengimpor...' : 'Upload Excel / CSV' }}
            <input ref="chkFileRef" type="file" accept=".xlsx,.csv" class="hidden" :disabled="importingChk" @change="onChecklistFilePicked" />
          </label>
        </template>
      </div>
    </div>

    <!-- Modal Info Lokasi & Kontak LO -->
    <div v-if="showVenueInfoModal" class="fixed inset-0 z-50 bg-black/55 backdrop-blur-xs flex items-center justify-center p-4" @click.self="showVenueInfoModal = false">
      <div class="w-full max-w-2xl max-h-[88dvh] overflow-y-auto bg-white rounded-2xl border border-[#DCDFF2] p-5 space-y-3 shadow-2xl">
        <div class="flex items-center justify-between">
          <h3 class="font-extrabold text-sm">Info Lokasi &amp; Kontak LO</h3>
          <button type="button" class="p-1 rounded-lg bg-[#F4F2FA]" @click="showVenueInfoModal = false"><PhX weight="bold" class="w-4 h-4" /></button>
        </div>
        <div class="grid grid-cols-1 sm:grid-cols-2 gap-2.5">
          <div>
            <label class="font-bold block mb-1">Ruang Meeting</label>
            <input v-model="settingsDraft.default_hall_name" type="text" class="w-full p-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
          </div>
          <div>
            <label class="font-bold block mb-1">Lantai Meeting</label>
            <input v-model="settingsDraft.default_hall_floor" type="text" class="w-full p-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
          </div>
          <div>
            <label class="font-bold block mb-1">Lokasi Makan</label>
            <input v-model="settingsDraft.dining_location" type="text" class="w-full p-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
          </div>
          <div>
            <label class="font-bold block mb-1">Lokasi Salat</label>
            <input v-model="settingsDraft.prayer_location" type="text" class="w-full p-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
          </div>
          <div>
            <label class="font-bold block mb-1">Penitipan Barang</label>
            <input v-model="settingsDraft.luggage_location" type="text" class="w-full p-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
          </div>
          <div>
            <label class="font-bold block mb-1">Tanggal Acara</label>
            <input v-model="settingsDraft.event_dates" type="text" class="w-full p-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
          </div>
          <div class="sm:col-span-2">
            <label class="font-bold block mb-1">Info Check-Out</label>
            <input v-model="settingsDraft.checkout_info" type="text" class="w-full p-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
          </div>
        </div>
        <div class="pt-2 border-t border-[#DCDFF2] space-y-2">
          <div class="flex items-center justify-between">
            <span class="font-extrabold">Kontak LO</span>
            <button type="button" class="px-2.5 py-1 rounded-lg bg-[#F3E8FF] text-[#661190] font-bold flex items-center gap-1" @click="addLOContact">
              <PhPlus weight="bold" class="w-3.5 h-3.5" /> Tambah LO
            </button>
          </div>
          <div v-for="(c, idx) in contactsDraft" :key="idx" class="grid grid-cols-12 gap-1.5 items-center">
            <input v-model="c.name" placeholder="Nama" class="col-span-4 p-2 rounded-lg bg-[#F4F2FA] border border-[#DCDFF2]" />
            <input v-model="c.role" placeholder="Peran" class="col-span-4 p-2 rounded-lg bg-[#F4F2FA] border border-[#DCDFF2]" />
            <input v-model="c.phone" placeholder="628..." class="col-span-3 p-2 rounded-lg bg-[#F4F2FA] border border-[#DCDFF2]" />
            <button type="button" class="col-span-1 p-1.5 rounded-lg text-rose-600 flex justify-center" @click="removeLOContact(idx)"><PhTrash weight="duotone" class="w-4 h-4" /></button>
          </div>
        </div>
        <div class="flex justify-end gap-2 pt-2">
          <button type="button" class="px-4 py-2 rounded-xl bg-[#F4F2FA] font-bold" @click="showVenueInfoModal = false">Batal</button>
          <button type="button" class="px-4 py-2 rounded-xl elok-purple-grad text-white font-bold" @click="saveVenueSettings('Info lokasi & LO disimpan').then(() => (showVenueInfoModal = false))">Simpan</button>
        </div>
      </div>
    </div>

    <!-- MODAL TAMBAH / EDIT PESERTA -->
    <div v-if="showParticipantModal" class="fixed inset-0 z-50 bg-black/55 backdrop-blur-xs flex items-center justify-center p-4" @click.self="showParticipantModal = false">
      <div class="w-full max-w-md max-h-[90dvh] overflow-y-auto bg-white rounded-2xl border border-[#DCDFF2] p-5 space-y-2.5 shadow-2xl">
        <div class="flex items-center justify-between">
          <h3 class="font-extrabold text-sm">{{ participantForm.id ? 'Edit Peserta' : 'Tambah Peserta' }}</h3>
          <button type="button" class="p-1 rounded-lg bg-[#F4F2FA]" @click="showParticipantModal = false"><PhX weight="bold" class="w-4 h-4" /></button>
        </div>
        <input v-model="participantForm.full_name" type="text" placeholder="Nama lengkap..." class="w-full p-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
        <div class="grid grid-cols-3 gap-2">
          <select v-model="participantForm.gender" class="p-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" title="Gender untuk Avatar 3D">
            <option value="L">Laki-Laki</option>
            <option value="P">Perempuan</option>
          </select>
          <select v-model="participantForm.participant_type" class="p-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]">
            <option value="TIM_ELOK">TIM ELOK</option>
            <option value="PENDAMPING">KELUARGA</option>
          </select>
          <select v-model="participantForm.arrival_slot" class="p-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]">
            <option value="PAGI">Pagi</option>
            <option value="SIANG">Siang</option>
            <option value="SORE">Sore</option>
          </select>
        </div>
        <div class="grid grid-cols-2 gap-2">
          <input v-model="participantForm.division" type="text" placeholder="Divisi" class="p-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
          <input v-model="participantForm.role_title" type="text" placeholder="Jabatan" class="p-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
        </div>
        <div class="grid grid-cols-2 gap-2">
          <input v-model="participantForm.table_label" type="text" placeholder="Meja" class="p-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
          <input v-model.number="participantForm.children_count" type="number" min="0" placeholder="Anak" class="p-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
        </div>
        <div class="grid grid-cols-2 gap-2">
          <input v-model="participantForm.hall_name" type="text" placeholder="Ruang Meeting" class="p-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
          <input v-model="participantForm.hall_floor" type="text" placeholder="Lantai Meeting" class="p-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
        </div>
        <div class="grid grid-cols-2 gap-2">
          <input v-model="participantForm.room_number" type="text" placeholder="Kamar (01-17)" class="p-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
          <input v-model="participantForm.room_floor" type="text" placeholder="Lantai Kamar" class="p-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
        </div>
        <input v-model="participantForm.room_notes" type="text" placeholder="Catatan kamar..." class="w-full p-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
        <input v-model="participantForm.committee_notes" type="text" placeholder="Catatan panitia..." class="w-full p-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
        <label class="flex items-center gap-2 font-bold">
          <input v-model="participantForm.is_staying" type="checkbox" class="accent-[#661190]" /> Menginap
        </label>
        <div class="flex justify-end gap-2 pt-1">
          <button type="button" class="px-4 py-2 rounded-xl bg-[#F4F2FA] font-bold" @click="showParticipantModal = false">Batal</button>
          <button type="button" class="px-4 py-2 rounded-xl elok-purple-grad text-white font-bold" @click="submitParticipant">Simpan</button>
        </div>
      </div>
    </div>

    <!-- MODAL QR PESERTA -->
    <div v-if="qrPreviewParticipant" class="fixed inset-0 z-50 bg-black/55 backdrop-blur-xs flex items-center justify-center p-4" @click.self="qrPreviewParticipant = null">
      <div class="w-full max-w-sm bg-white rounded-2xl border border-[#DCDFF2] p-5 space-y-3 text-center shadow-2xl">
        <div class="flex items-center justify-between text-left">
          <h3 class="font-extrabold text-sm">QR Peserta</h3>
          <button type="button" class="p-1 rounded-lg bg-[#F4F2FA]" @click="qrPreviewParticipant = null"><PhX weight="bold" class="w-4 h-4" /></button>
        </div>
        <div class="font-extrabold text-base text-[#661190]">{{ qrPreviewParticipant.full_name }}</div>
        <div class="text-[11px] text-[#6B5B7B]">{{ qrPreviewParticipant.division }} · Kamar {{ qrPreviewParticipant.room_number || '-' }}</div>
        <img v-if="qrPreviewDataUrl" :src="qrPreviewDataUrl" class="w-44 h-44 mx-auto rounded-xl border border-[#DCDFF2] p-2 bg-white" />
        <a
          v-if="qrPreviewDataUrl"
          :href="qrPreviewDataUrl"
          :download="`QR_Pass_${qrPreviewParticipant.full_name.replace(/\s+/g, '_')}.png`"
          class="w-full py-2.5 rounded-xl elok-purple-grad text-white font-bold flex items-center justify-center gap-1.5"
        >
          <PhDownloadSimple weight="bold" class="w-4 h-4" /> Unduh QR
        </a>
      </div>
    </div>

    <!-- MODAL EDIT RUNDOWN -->
    <div v-if="editingRundown" class="fixed inset-0 z-50 bg-black/55 backdrop-blur-xs flex items-center justify-center p-4" @click.self="editingRundown = null">
      <div class="w-full max-w-md bg-white rounded-2xl border border-[#DCDFF2] p-5 space-y-2.5 shadow-2xl">
        <div class="flex items-center justify-between">
          <h3 class="font-extrabold text-sm">Edit Sesi</h3>
          <button type="button" class="p-1 rounded-lg bg-[#F4F2FA]" @click="editingRundown = null"><PhX weight="bold" class="w-4 h-4" /></button>
        </div>
        <input v-model="editingRundown.title" type="text" placeholder="Judul" class="w-full p-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
        <input v-model="editingRundown.public_title" type="text" placeholder="Judul publik" class="w-full p-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
        <div class="grid grid-cols-3 gap-2">
          <input v-model="editingRundown.start_time" type="text" placeholder="Mulai" class="p-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
          <input v-model="editingRundown.end_time" type="text" placeholder="Selesai" class="p-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
          <input v-model.number="editingRundown.duration_mins" type="number" placeholder="Mnt" class="p-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
        </div>
        <div class="grid grid-cols-2 gap-2">
          <input v-model="editingRundown.actual_start" type="text" placeholder="Aktual Mulai" class="p-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
          <input v-model="editingRundown.actual_end" type="text" placeholder="Aktual Selesai" class="p-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
        </div>
        <input v-model="editingRundown.pic_label" type="text" placeholder="PIC" class="w-full p-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
        <input v-model="editingRundown.committee_note" type="text" placeholder="Catatan..." class="w-full p-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
        <label class="flex items-center gap-2 font-bold">
          <input v-model="editingRundown.is_public" type="checkbox" class="accent-[#661190]" /> Tampil ke peserta
        </label>
        <div class="flex justify-end gap-2 pt-1">
          <button type="button" class="px-4 py-2 rounded-xl bg-[#F4F2FA] font-bold" @click="editingRundown = null">Batal</button>
          <button type="button" class="px-4 py-2 rounded-xl elok-purple-grad text-white font-bold" @click="saveRundownEdit">Simpan</button>
        </div>
      </div>
    </div>

    <!-- MODAL TAMBAH SESI -->
    <div v-if="showNewRundownModal" class="fixed inset-0 z-50 bg-black/55 backdrop-blur-xs flex items-center justify-center p-4" @click.self="showNewRundownModal = false">
      <div class="w-full max-w-md bg-white rounded-2xl border border-[#DCDFF2] p-5 space-y-2.5 shadow-2xl">
        <div class="flex items-center justify-between">
          <h3 class="font-extrabold text-sm">Tambah Sesi</h3>
          <button type="button" class="p-1 rounded-lg bg-[#F4F2FA]" @click="showNewRundownModal = false"><PhX weight="bold" class="w-4 h-4" /></button>
        </div>
        <input v-model="newRundown.day_label" type="text" placeholder="Hari" class="w-full p-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
        <div class="grid grid-cols-3 gap-2">
          <input v-model="newRundown.start_time" type="text" placeholder="09.00" class="p-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
          <input v-model="newRundown.end_time" type="text" placeholder="09.30" class="p-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
          <input v-model.number="newRundown.duration_mins" type="number" min="1" placeholder="Mnt" class="p-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
        </div>
        <input v-model="newRundown.title" type="text" placeholder="Judul kegiatan..." class="w-full p-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
        <input v-model="newRundown.pic_label" type="text" placeholder="PIC" class="w-full p-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
        <div class="flex justify-end gap-2 pt-1">
          <button type="button" class="px-4 py-2 rounded-xl bg-[#F4F2FA] font-bold" @click="showNewRundownModal = false">Batal</button>
          <button type="button" class="px-4 py-2 rounded-xl elok-purple-grad text-white font-bold" @click="submitNewRundown">Tambah</button>
        </div>
      </div>
    </div>

    <!-- MODAL CHECKLIST PERSIAPAN -->
    <div v-if="showChecklistModal" class="fixed inset-0 z-50 bg-black/55 backdrop-blur-xs flex items-center justify-center p-4" @click.self="showChecklistModal = false">
      <div class="w-full max-w-md bg-white rounded-2xl border border-[#DCDFF2] p-5 space-y-2.5 shadow-2xl">
        <div class="flex items-center justify-between">
          <h3 class="font-extrabold text-sm">{{ checklistForm.id ? 'Edit Item' : 'Tambah Item' }}</h3>
          <button type="button" class="p-1 rounded-lg bg-[#F4F2FA]" @click="showChecklistModal = false"><PhX weight="bold" class="w-4 h-4" /></button>
        </div>
        <select v-model="checklistForm.category" class="w-full p-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2] font-bold">
          <option v-for="cat in checklistCategories" :key="cat" :value="cat">{{ cat }}</option>
        </select>
        <input v-model="checklistForm.title" type="text" placeholder="Nama item..." class="w-full p-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
        <div class="grid grid-cols-2 gap-2">
          <input v-model="checklistForm.pic_name" type="text" placeholder="PIC" class="p-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
          <input v-model="checklistForm.due_date" type="text" placeholder="Deadline" class="p-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
        </div>
        <textarea v-model="checklistForm.notes" rows="2" placeholder="Catatan..." class="w-full p-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]"></textarea>
        <div class="flex justify-end gap-2 pt-1">
          <button type="button" class="px-4 py-2 rounded-xl bg-[#F4F2FA] font-bold" @click="showChecklistModal = false">Batal</button>
          <button type="button" class="px-4 py-2 rounded-xl elok-purple-grad text-white font-bold" @click="submitChecklist">Simpan</button>
        </div>
      </div>
    </div>

    <!-- Push Notification Modal -->
    <PushNotifyModal
      :open="showPushModal"
      sent-by="Acara"
      :preset-participant="pushPresetParticipant"
      @close="showPushModal = false"
      @notify="notify"
    />

    <!-- ElokHub Theme Manager Modal -->
    <HubThemeEditorModal
      :open="showThemeModal"
      @close="showThemeModal = false"
      @saved="(msg) => notify(msg)"
    />

    <!-- Floating Status Toast -->
    <Transition name="toast-slide">
      <div
        v-if="statusMsg"
        class="fixed bottom-9 right-4 z-50 pointer-events-none px-3.5 py-2 rounded-xl border shadow-lg text-xs font-bold backdrop-blur-md flex items-center gap-2"
        :class="statusIsError ? 'bg-rose-600/95 border-rose-400 text-white' : 'bg-[#181B24]/95 border-white/15 text-[#F4F5F7]'"
      >
        <PhWarning v-if="statusIsError" weight="duotone" class="w-3.5 h-3.5 shrink-0" />
        <PhCheckCircle v-else weight="duotone" class="w-3.5 h-3.5 shrink-0 text-emerald-400" />
        <span>{{ statusMsg }}</span>
      </div>
    </Transition>
  </div>
</template>
