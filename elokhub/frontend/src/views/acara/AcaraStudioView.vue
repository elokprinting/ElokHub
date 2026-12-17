<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useRouter } from 'vue-router'
import QRCode from 'qrcode'
import { useAdminStore } from '../../stores/admin'
import { useEventStore } from '../../stores/event'
import { apiRequest } from '../../api/client'
import {
  PhArrowsClockwise,
  PhBuildings,
  PhCalendarCheck,
  PhCamera,
  PhCheckCircle,
  PhCircle,
  PhClipboardText,
  PhClock,
  PhCloudArrowUp,
  PhDownloadSimple,
  PhFileXls,
  PhKey,
  PhMagnifyingGlass,
  PhMegaphone,
  PhMonitorPlay,
  PhPackage,
  PhPencilSimple,
  PhPlay,
  PhPlus,
  PhQrCode,
  PhShieldCheck,
  PhSignOut,
  PhSkipForward,
  PhSlidersHorizontal,
  PhSquaresFour,
  PhTimer,
  PhTrash,
  PhUsers,
  PhWarning,
  PhX,
} from '@phosphor-icons/vue'

const router = useRouter()
const adminStore = useAdminStore()
const eventStore = useEventStore()

type AcaraTab = 'attendance' | 'rundown' | 'seating' | 'rooms' | 'checklist'
const activeTab = ref<AcaraTab>('attendance')

const statusMsg = ref('')
const statusIsError = ref(false)
let statusTimer: number | null = null

function notify(msg: string, isErr = false) {
  statusMsg.value = msg
  statusIsError.value = isErr
  if (statusTimer) clearTimeout(statusTimer)
  statusTimer = window.setTimeout(() => {
    statusMsg.value = ''
  }, 4500)
}

// QR & Live Settings
const qrPosterDataUrl = ref('')
const qrPreviewParticipant = ref<any>(null)
const qrPreviewDataUrl = ref('')
const settingsDraft = ref<Record<string, string>>({})
const contactsDraft = ref<{ name: string; role: string; phone: string }[]>([])
const savingSettings = ref(false)

const quickBroadcastPresets = [
  { label: 'Registrasi & ATK', text: 'Silakan scan QR presensi, ambil ATK & Starter Pack sesuai meja divisi.' },
  { label: 'Coffee Break', text: 'Coffee break telah tersedia di area foyer. Silakan menikmati hidangan.' },
  { label: 'Launching 13.00', text: 'Sesi siang Grand Launching dimulai pukul 13.00 WIB. Mohon kembali ke kursi.' },
  { label: 'Ambil Kunci 17.00', text: 'Daftar pasangan kamar sudah dibuka. Ambil kunci kamar melalui LO pukul 16.50–17.00 WIB.' },
  { label: 'Acara Malam 20.00', text: 'Exciting Night Event (Wisuda LDP, Awarding & Quiz) dimulai pukul 20.00 WIB.' },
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

async function generateQRPoster() {
  const target = `${window.location.origin}/checkin`
  qrPosterDataUrl.value = await QRCode.toDataURL(target, {
    width: 560,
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
  if (!confirm(`Hapus ${p.full_name} dari daftar peserta?`)) return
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
  if (
    pImportMode.value === 'replace' &&
    !confirm('Mode Ganti Semua akan menghapus data peserta & presensi sebelumnya. Lanjutkan?')
  ) {
    if (pImportRef.value) pImportRef.value.value = ''
    return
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
  if (!confirm(`Hapus sesi "${r.title}" dari rundown?`)) return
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
  if (!confirm(`Hapus item "${it.title}"?`)) return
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
    await Promise.all([refreshAllAcara(), generateQRPoster()])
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
  <div class="min-h-[100dvh] elok-grid-bg text-[#2B0942] p-3 sm:p-6 pb-20">
    <div class="max-w-7xl mx-auto space-y-4">
      <!-- Header Acara & LO Studio -->
      <header class="bg-white rounded-3xl border border-[#DCDFF2] p-4 sm:p-5 shadow-xs space-y-3">
        <div class="flex flex-wrap items-center justify-between gap-3">
          <div class="flex items-center gap-3 min-w-0">
            <div class="w-11 h-11 rounded-2xl elok-purple-grad text-white flex items-center justify-center shrink-0 shadow-sm">
              <PhCalendarCheck weight="duotone" class="w-5 h-5" />
            </div>
            <div class="min-w-0">
              <div class="text-[11px] font-extrabold tracking-wider uppercase text-[#911CCB]">
                KENDALI ACARA, LO &amp; LAPANGAN · HARI-H COMMAND
              </div>
              <h1 class="text-base sm:text-xl font-extrabold truncate">Acara &amp; LO Studio</h1>
            </div>
          </div>

          <div class="flex flex-wrap items-center gap-2">
            <button
              @click="refreshAllAcara()"
              class="px-3 py-2 rounded-xl border border-[#DCDFF2] bg-white hover:bg-[#F4F2FA] text-[#661190] text-xs font-bold flex items-center gap-1.5"
              title="Muat ulang data"
            >
              <PhArrowsClockwise weight="bold" class="w-3.5 h-3.5" /> Sync
            </button>
            <RouterLink
              to="/operator"
              class="px-3 py-2 rounded-xl bg-[#F4F2FA] hover:bg-[#E9D5FF]/60 text-[#661190] text-xs font-bold flex items-center gap-1.5"
            >
              <PhMonitorPlay weight="duotone" class="w-4 h-4" /> Operator Studio
            </RouterLink>
            <RouterLink
              to="/dokumentasi"
              class="px-3 py-2 rounded-xl bg-[#F4F2FA] hover:bg-[#E9D5FF]/60 text-[#661190] text-xs font-bold flex items-center gap-1.5"
            >
              <PhCamera weight="duotone" class="w-4 h-4" /> Dokumentasi
            </RouterLink>
            <RouterLink
              to="/admin"
              class="px-3 py-2 rounded-xl bg-[#F4F2FA] hover:bg-[#E9D5FF]/60 text-[#661190] text-xs font-bold flex items-center gap-1.5"
            >
              <PhSlidersHorizontal weight="duotone" class="w-4 h-4" /> Semua Panel
            </RouterLink>
            <button
              @click="handleLogout"
              class="px-3 py-2 rounded-xl border border-[#DCDFF2] hover:bg-rose-50 hover:text-rose-700 text-[#6B5B7B] text-xs font-bold flex items-center gap-1.5"
            >
              <PhSignOut weight="duotone" class="w-4 h-4" /> Keluar
            </button>
          </div>
        </div>

        <!-- Status Toast & Live Bar -->
        <div class="pt-3 border-t border-[#DCDFF2]/70 flex flex-wrap items-center justify-between gap-2 text-xs">
          <div class="flex flex-wrap items-center gap-2">
            <span
              class="px-3 py-1.5 rounded-xl font-bold flex items-center gap-1.5"
              :class="quorumReached ? 'bg-emerald-100 text-emerald-800' : 'bg-amber-100 text-amber-800'"
            >
              <PhUsers weight="duotone" class="w-3.5 h-3.5" />
              {{
                quorumReached
                  ? `Kuorum 50% Pembukaan Tercapai (${morningCount}/${totalPax} hadir)`
                  : `Menuju Kuorum 50%: ${morningCount}/${quorumHalfTarget} hadir (${morningPct}%)`
              }}
            </span>
            <span class="px-3 py-1.5 rounded-xl bg-[#F4F2FA] text-[#661190] font-bold flex items-center gap-1.5">
              <PhTimer weight="duotone" class="w-3.5 h-3.5" />
              Operator Timer: {{ eventStore.timer.session_title || 'Standby' }} ({{ eventStore.timer.status }})
            </span>
          </div>

          <div
            v-if="statusMsg"
            class="px-3 py-1.5 rounded-xl font-bold flex items-center gap-1.5"
            :class="statusIsError ? 'bg-rose-100 text-rose-800' : 'bg-emerald-100 text-emerald-800'"
          >
            <PhWarning weight="duotone" v-if="statusIsError" class="w-3.5 h-3.5 shrink-0" />
            <PhCheckCircle weight="duotone" v-else class="w-3.5 h-3.5 shrink-0" />
            {{ statusMsg }}
          </div>
        </div>
      </header>

      <!-- 4 Bento KPI Live Strip -->
      <section class="grid grid-cols-2 lg:grid-cols-4 gap-3 text-xs">
        <button
          @click="activeTab = 'attendance'"
          class="bg-white p-4 rounded-2xl border border-[#DCDFF2] hover:border-[#911CCB] text-left shadow-xs space-y-2 transition-all"
        >
          <div class="flex items-center justify-between text-[#6B5B7B] font-semibold">
            <span>Presensi Pagi &amp; Kuorum</span>
            <PhUsers weight="duotone" class="w-4 h-4 text-[#661190]" />
          </div>
          <div class="text-2xl font-black text-[#661190] tabular-nums">
            {{ morningCount }} <span class="text-sm font-bold text-[#6B5B7B]">/ {{ totalPax }}</span>
          </div>
          <div class="relative w-full h-2 rounded-full bg-[#F4F2FA] overflow-hidden">
            <div class="h-full rounded-full elok-purple-grad transition-all" :style="{ width: `${morningPct}%` }"></div>
            <div class="absolute top-0 bottom-0 left-1/2 w-0.5 bg-amber-500" title="Batas Kuorum 50%"></div>
          </div>
          <div class="text-[11px] text-[#6B5B7B]">
            {{ morningPct }}% hadir · Target pembukaan min. {{ quorumHalfTarget }} org
          </div>
        </button>

        <button
          @click="activeTab = 'attendance'"
          class="bg-white p-4 rounded-2xl border border-[#DCDFF2] hover:border-[#911CCB] text-left shadow-xs space-y-2 transition-all"
        >
          <div class="flex items-center justify-between text-[#6B5B7B] font-semibold">
            <span>Presensi Malam &amp; ATK</span>
            <PhPackage weight="duotone" class="w-4 h-4 text-[#911CCB]" />
          </div>
          <div class="flex items-baseline gap-3">
            <div class="text-2xl font-black text-[#911CCB] tabular-nums">
              {{ nightCount }}<span class="text-xs font-bold text-[#6B5B7B]">/{{ totalPax }} Mlm</span>
            </div>
            <div class="text-lg font-extrabold text-emerald-700 tabular-nums">
              {{ atkCount }}<span class="text-xs font-bold text-[#6B5B7B]">/{{ totalPax }} ATK</span>
            </div>
          </div>
          <div class="w-full h-2 rounded-full bg-[#F4F2FA] overflow-hidden flex">
            <div class="h-full bg-emerald-500 transition-all" :style="{ width: `${atkPct}%` }"></div>
          </div>
          <div class="text-[11px] text-[#6B5B7B]">
            QR Aktif: <b>{{ adminStore.dashboard?.settings?.active_checkin_session || 'MORNING' }}</b> · ATK {{ atkPct }}%
          </div>
        </button>

        <button
          @click="activeTab = 'rooms'"
          class="bg-white p-4 rounded-2xl border border-[#DCDFF2] hover:border-[#911CCB] text-left shadow-xs space-y-2 transition-all"
        >
          <div class="flex items-center justify-between text-[#6B5B7B] font-semibold">
            <span>Kunci 17 Kamar (17.00)</span>
            <PhKey weight="duotone" class="w-4 h-4 text-[#661190]" />
          </div>
          <div class="text-2xl font-black text-[#661190] tabular-nums">
            {{ adminStore.dashboard?.handed_rooms || 0 }}
            <span class="text-sm font-bold text-[#6B5B7B]">/ {{ adminStore.dashboard?.total_rooms || 17 }}</span>
          </div>
          <div class="text-[11px] font-bold" :class="adminStore.dashboard?.settings?.room_reveal_enabled === 'true' ? 'text-emerald-700' : 'text-amber-700'">
            Info Kamar: {{ adminStore.dashboard?.settings?.room_reveal_enabled === 'true' ? 'TERBUKA KE PESERTA' : 'MASIH DIKUNCI' }}
          </div>
          <div class="text-[11px] text-[#6B5B7B]">
            Check-out kembali: {{ adminStore.dashboard?.returned_rooms || 0 }} kamar
          </div>
        </button>

        <button
          @click="activeTab = 'rundown'"
          class="bg-white p-4 rounded-2xl border border-[#DCDFF2] hover:border-[#911CCB] text-left shadow-xs space-y-2 transition-all"
        >
          <div class="flex items-center justify-between text-[#6B5B7B] font-semibold">
            <span>Checklist Rundown &amp; ASTON</span>
            <PhClipboardText weight="duotone" class="w-4 h-4 text-[#661190]" />
          </div>
          <div class="flex items-baseline gap-3">
            <div class="text-2xl font-black text-[#661190] tabular-nums">
              {{ rundownStats.done }}<span class="text-xs font-bold text-[#6B5B7B]">/{{ rundownStats.total }} Sesi</span>
            </div>
            <div class="text-lg font-extrabold text-amber-600 tabular-nums">
              {{ checklistProgress.done }}<span class="text-xs font-bold text-[#6B5B7B]">/{{ checklistProgress.total }} Prep</span>
            </div>
          </div>
          <div class="w-full h-2 rounded-full bg-[#F4F2FA] overflow-hidden">
            <div class="h-full bg-amber-500 transition-all" :style="{ width: `${checklistProgress.pct}%` }"></div>
          </div>
          <div class="text-[11px] text-[#6B5B7B]">
            {{ rundownStats.running }} berjalan · Kesiapan {{ checklistProgress.pct }}%
          </div>
        </button>
      </section>

      <!-- Workspace Navigation Tabs -->
      <nav class="bg-white rounded-2xl border border-[#DCDFF2] p-2 shadow-xs grid grid-cols-1 sm:grid-cols-2 lg:flex lg:flex-wrap gap-2">
        <button
          @click="activeTab = 'attendance'"
          class="px-4 py-2.5 rounded-xl text-xs font-extrabold flex items-center justify-center sm:justify-start gap-2 transition-all shrink-0"
          :class="activeTab === 'attendance' ? 'elok-purple-grad text-white shadow-sm' : 'text-[#6B5B7B] hover:bg-[#F4F2FA] hover:text-[#2B0942]'"
        >
          <PhQrCode weight="duotone" class="w-4 h-4 shrink-0" /> Presensi, ATK &amp; QR
        </button>
        <button
          @click="activeTab = 'rundown'"
          class="px-4 py-2.5 rounded-xl text-xs font-extrabold flex items-center justify-center sm:justify-start gap-2 transition-all shrink-0"
          :class="activeTab === 'rundown' ? 'elok-purple-grad text-white shadow-sm' : 'text-[#6B5B7B] hover:bg-[#F4F2FA] hover:text-[#2B0942]'"
        >
          <PhClock weight="duotone" class="w-4 h-4 shrink-0" /> Checklist Rundown ({{ rundownStats.done }}/{{ rundownStats.total }})
        </button>
        <button
          @click="activeTab = 'seating'"
          class="px-4 py-2.5 rounded-xl text-xs font-extrabold flex items-center justify-center sm:justify-start gap-2 transition-all shrink-0"
          :class="activeTab === 'seating' ? 'elok-purple-grad text-white shadow-sm' : 'text-[#6B5B7B] hover:bg-[#F4F2FA] hover:text-[#2B0942]'"
        >
          <PhSquaresFour weight="duotone" class="w-4 h-4 shrink-0" /> Denah Meja &amp; Divisi
        </button>
        <button
          @click="activeTab = 'rooms'"
          class="px-4 py-2.5 rounded-xl text-xs font-extrabold flex items-center justify-center sm:justify-start gap-2 transition-all shrink-0"
          :class="activeTab === 'rooms' ? 'elok-purple-grad text-white shadow-sm' : 'text-[#6B5B7B] hover:bg-[#F4F2FA] hover:text-[#2B0942]'"
        >
          <PhKey weight="duotone" class="w-4 h-4 shrink-0" /> 17 Kamar &amp; Keluarga
        </button>
        <button
          @click="activeTab = 'checklist'"
          class="px-4 py-2.5 rounded-xl text-xs font-extrabold flex items-center justify-center sm:justify-start gap-2 transition-all shrink-0"
          :class="activeTab === 'checklist' ? 'elok-purple-grad text-white shadow-sm' : 'text-[#6B5B7B] hover:bg-[#F4F2FA] hover:text-[#2B0942]'"
        >
          <PhBuildings weight="duotone" class="w-4 h-4 shrink-0" /> Checklist ASTON &amp; Perlengkapan ({{ checklistProgress.done }}/{{ checklistProgress.total }})
        </button>
      </nav>

      <!-- ================= TAB 1: PRESENSI, ATK, QR & BROADCAST ================= -->
      <Transition name="elok-tab" mode="out-in">
      <div v-if="activeTab === 'attendance'" key="acara-attendance" class="grid grid-cols-1 lg:grid-cols-12 gap-4 text-xs">
        <!-- Left Rail: Sakelar Hari-H, 1-QR Poster, Broadcast & Breakdown Divisi -->
        <div class="lg:col-span-4 space-y-4">
          <div v-if="adminStore.dashboard" class="bg-white rounded-3xl border border-[#DCDFF2] p-5 space-y-3 shadow-xs">
            <h2 class="text-sm font-extrabold flex items-center gap-2">
              <PhShieldCheck weight="duotone" class="w-4 h-4 text-[#661190]" /> Sakelar Hari-H &amp; Sesi QR
            </h2>

            <div class="grid grid-cols-2 gap-2">
              <button
                @click="toggleSetting('checkin_enabled', adminStore.dashboard.settings.checkin_enabled || 'true')"
                class="p-3 rounded-2xl border text-left transition-all"
                :class="(adminStore.dashboard.settings.checkin_enabled || 'true') === 'true' ? 'bg-emerald-50 border-emerald-300' : 'bg-rose-50 border-rose-300'"
              >
                <div class="text-[11px] font-bold text-[#6B5B7B]">Akses Scan QR</div>
                <div class="font-extrabold mt-0.5 text-[#2B0942]">
                  {{ (adminStore.dashboard.settings.checkin_enabled || 'true') === 'true' ? 'DIBUKA' : 'DITUTUP' }}
                </div>
              </button>

              <button
                @click="toggleSetting('room_reveal_enabled', adminStore.dashboard.settings.room_reveal_enabled)"
                class="p-3 rounded-2xl border text-left transition-all"
                :class="adminStore.dashboard.settings.room_reveal_enabled === 'true' ? 'bg-emerald-50 border-emerald-300' : 'bg-[#F4F2FA] border-[#DCDFF2]'"
              >
                <div class="text-[11px] font-bold text-[#6B5B7B]">Kamar (17.00)</div>
                <div class="font-extrabold mt-0.5 text-[#2B0942]">
                  {{ adminStore.dashboard.settings.room_reveal_enabled === 'true' ? 'TERBUKA' : 'TERKUNCI' }}
                </div>
              </button>

              <button
                @click="toggleSetting('reveal_venue_name', adminStore.dashboard.settings.reveal_venue_name)"
                class="p-3 rounded-2xl border text-left transition-all col-span-2"
                :class="adminStore.dashboard.settings.reveal_venue_name === 'true' ? 'bg-emerald-50 border-emerald-300' : 'bg-[#F4F2FA] border-[#DCDFF2]'"
              >
                <div class="text-[11px] font-bold text-[#6B5B7B]">Nama Venue di Kartu Peserta</div>
                <div class="font-extrabold mt-0.5 text-[#2B0942]">
                  {{ adminStore.dashboard.settings.reveal_venue_name === 'true' ? 'ASTON Jambi (Ditampilkan)' : 'Disamarkan (Hotel Bintang 4 Jambi)' }}
                </div>
              </button>
            </div>

            <div class="pt-1 flex items-center justify-between gap-2">
              <span class="font-bold text-[#6B5B7B]">Sesi Aktif Scan QR:</span>
              <div class="flex gap-1.5">
                <button
                  @click="switchCheckinSession('MORNING')"
                  class="px-3 py-1.5 rounded-xl font-bold border transition-all"
                  :class="adminStore.dashboard.settings.active_checkin_session !== 'NIGHT' ? 'bg-[#661190] text-white border-[#661190]' : 'bg-white border-[#DCDFF2] text-[#6B5B7B]'"
                >
                  Pagi
                </button>
                <button
                  @click="switchCheckinSession('NIGHT')"
                  class="px-3 py-1.5 rounded-xl font-bold border transition-all"
                  :class="adminStore.dashboard.settings.active_checkin_session === 'NIGHT' ? 'bg-[#661190] text-white border-[#661190]' : 'bg-white border-[#DCDFF2] text-[#6B5B7B]'"
                >
                  Malam
                </button>
              </div>
            </div>
          </div>

          <!-- Broadcast Banner Cepat ke HP Peserta -->
          <div class="bg-white rounded-3xl border border-[#DCDFF2] p-5 space-y-3 shadow-xs">
            <h2 class="text-sm font-extrabold flex items-center gap-2">
              <PhMegaphone weight="duotone" class="w-4 h-4 text-[#911CCB]" /> Broadcast Banner ke HP Peserta
            </h2>
            <div class="flex flex-wrap gap-1.5">
              <button
                v-for="pre in quickBroadcastPresets"
                :key="pre.label"
                @click="sendQuickBanner(pre.text)"
                class="px-2.5 py-1.5 rounded-lg bg-[#F4F2FA] hover:bg-[#E9D5FF] text-[#661190] font-bold text-[11px]"
              >
                {{ pre.label }}
              </button>
            </div>
            <textarea
              v-model="settingsDraft.live_announcement"
              rows="2"
              placeholder="Ketik pengumuman langsung untuk semua peserta..."
              class="w-full p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2] focus:outline-none focus:border-[#911CCB]"
            ></textarea>
            <button
              @click="saveVenueSettings()"
              :disabled="savingSettings"
              class="w-full py-2.5 rounded-xl elok-purple-grad text-white font-bold shadow-xs disabled:opacity-60"
            >
              Siarkan Banner Live
            </button>
          </div>

          <!-- 1-QR Poster -->
          <div class="bg-white rounded-3xl border border-[#DCDFF2] p-5 flex flex-col items-center text-center space-y-3 shadow-xs">
            <div class="text-xs font-extrabold text-[#911CCB] flex items-center gap-1.5">
              <PhQrCode weight="duotone" class="w-4 h-4" /> 1-QR PRESENSI PESERTA (/checkin)
            </div>
            <img v-if="qrPosterDataUrl" :src="qrPosterDataUrl" class="w-44 h-44 rounded-2xl border border-[#DCDFF2] p-2 bg-white" />
            <p class="text-[11px] text-[#6B5B7B]">
              Peserta scan 1 QR -> cari nama -> otomatis tercatat hadir sesuai sesi aktif dan langsung melihat meja &amp; ruangnya.
            </p>
            <a
              v-if="qrPosterDataUrl"
              :href="qrPosterDataUrl"
              download="QR_Presensi_Elok2027.png"
              class="w-full py-2.5 rounded-xl bg-[#F4F2FA] hover:bg-[#E9D5FF] text-[#661190] font-bold flex items-center justify-center gap-1.5"
            >
              <PhDownloadSimple weight="bold" class="w-4 h-4" /> Unduh Poster QR PNG
            </a>
          </div>

          <!-- Breakdown Hadir per Divisi -->
          <div v-if="adminStore.dashboard?.division_stats?.length" class="bg-white rounded-3xl border border-[#DCDFF2] p-5 space-y-3 shadow-xs">
            <h2 class="text-sm font-extrabold">Rekap Kehadiran per Divisi</h2>
            <div v-for="d in adminStore.dashboard.division_stats" :key="d.division" class="space-y-1">
              <div class="flex items-center justify-between text-[11px]">
                <span class="font-bold truncate pr-2">{{ d.division }}</span>
                <span class="text-[#6B5B7B] tabular-nums shrink-0">
                  Pagi {{ d.morning_in }}/{{ d.total }} · ATK {{ d.atk_in ?? 0 }}/{{ d.total }}
                </span>
              </div>
              <div class="w-full h-1.5 rounded-full bg-[#F4F2FA] overflow-hidden">
                <div
                  class="h-full elok-purple-grad transition-all"
                  :style="{ width: `${d.total ? Math.round((d.morning_in / d.total) * 100) : 0}%` }"
                ></div>
              </div>
            </div>
          </div>
        </div>

        <!-- Right Column: Checklist Peserta Pagi / Malam / ATK + Import Excel -->
        <div class="lg:col-span-8 space-y-4">
          <!-- Import Excel Peserta & Kamar Card -->
          <div class="bg-white rounded-3xl border border-[#DCDFF2] p-4 sm:p-5 space-y-3 shadow-xs">
            <div class="flex flex-wrap items-center justify-between gap-2">
              <div>
                <h2 class="text-sm font-extrabold flex items-center gap-1.5">
                  <PhFileXls weight="duotone" class="w-4 h-4 text-[#661190]" /> Import Daftar Peserta, Meja &amp; Pasangan Kamar (.xlsx / .csv)
                </h2>
                <p class="text-[11px] text-[#6B5B7B] mt-0.5">
                  Mode <b>Update/Gabung</b> memperbarui meja, divisi &amp; kamar berdasarkan nama tanpa menghapus riwayat absen peserta.
                </p>
              </div>
              <button
                @click="downloadAuthenticatedFile('/api/admin/templates/participants.xlsx', 'template_peserta_elokhub.xlsx')"
                class="px-3 py-2 rounded-xl bg-[#F4F2FA] hover:bg-[#E9D5FF] text-[#661190] font-bold flex items-center gap-1.5"
              >
                <PhDownloadSimple weight="bold" class="w-4 h-4" /> Template Peserta.xlsx
              </button>
            </div>

            <div class="flex flex-wrap items-center gap-2 pt-1">
              <select v-model="pImportMode" class="px-3 py-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2] font-bold">
                <option value="upsert">Update / Gabung Data</option>
                <option value="replace">Ganti Semua Peserta</option>
              </select>
              <label class="px-4 py-2 rounded-xl elok-purple-grad text-white font-bold flex items-center gap-1.5 cursor-pointer shadow-xs">
                <PhCloudArrowUp weight="duotone" class="w-4 h-4" />
                {{ importingParticipants ? 'Mengimpor...' : 'Upload Excel / CSV Peserta' }}
                <input
                  ref="pImportRef"
                  type="file"
                  accept=".xlsx,.csv"
                  class="hidden"
                  :disabled="importingParticipants"
                  @change="onParticipantFilePicked"
                />
              </label>
              <button
                @click="openAddParticipant"
                class="px-3.5 py-2 rounded-xl border border-[#DCDFF2] hover:bg-[#F4F2FA] text-[#2B0942] font-bold flex items-center gap-1.5"
              >
                <PhPlus weight="bold" class="w-4 h-4" /> Tambah Manual
              </button>
              <button
                @click="downloadAuthenticatedFile('/api/admin/attendance/export', 'rekap_kehadiran_elok2027.csv')"
                class="px-3.5 py-2 rounded-xl bg-emerald-50 hover:bg-emerald-100 text-emerald-800 border border-emerald-200 font-bold flex items-center gap-1.5 ml-auto"
              >
                <PhDownloadSimple weight="bold" class="w-4 h-4" /> Export Rekap CSV
              </button>
            </div>
          </div>

          <!-- Participant Checklist Table -->
          <div class="bg-white rounded-3xl border border-[#DCDFF2] p-4 sm:p-5 space-y-4 shadow-xs">
            <div class="flex flex-wrap items-center justify-between gap-2">
              <div class="relative flex-1 min-w-[200px]">
                <PhMagnifyingGlass weight="bold" class="w-4 h-4 text-[#6B5B7B] absolute left-3 top-1/2 -translate-y-1/2" />
                <input
                  v-model="searchParticipant"
                  type="text"
                  placeholder="Cari nama, divisi, meja, atau no. kamar..."
                  class="w-full pl-9 pr-3 py-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2] focus:outline-none focus:border-[#911CCB]"
                />
              </div>
              <select v-model="attendanceFilter" class="p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2] font-bold">
                <option value="ALL">Semua ({{ adminStore.participants.length }})</option>
                <option value="UNCHECKED_MORNING">Belum Absen Pagi</option>
                <option value="UNCHECKED_NIGHT">Belum Absen Malam</option>
                <option value="UNCHECKED_ATK">Belum Terima ATK</option>
                <option value="PENDAMPING">Khusus Pendamping / Keluarga</option>
              </select>
            </div>

            <div class="overflow-x-auto">
              <table class="w-full text-left border-collapse">
                <thead>
                  <tr class="border-b border-[#DCDFF2] text-[#6B5B7B] text-[11px] uppercase">
                    <th class="py-2.5 pr-3">Peserta &amp; Kedatangan</th>
                    <th class="py-2.5 pr-3">Divisi, Meja &amp; Kamar</th>
                    <th class="py-2.5 px-2 text-center">Pagi</th>
                    <th class="py-2.5 px-2 text-center">Malam</th>
                    <th class="py-2.5 px-2 text-center">Terima ATK</th>
                    <th class="py-2.5 pl-2 text-right">Aksi</th>
                  </tr>
                </thead>
                <tbody>
                  <tr
                    v-for="p in filteredParticipants"
                    :key="p.id"
                    class="border-b border-[#DCDFF2]/60 hover:bg-[#F4F2FA]/50 transition-colors"
                  >
                    <td class="py-2.5 pr-3">
                      <div class="font-bold text-[#2B0942]">{{ p.full_name }}</div>
                      <div class="text-[11px] text-[#6B5B7B] flex items-center gap-1.5 mt-0.5">
                        <span
                          class="px-1.5 py-0.5 rounded-md font-bold text-[10px]"
                          :class="p.participant_type === 'PENDAMPING' ? 'bg-amber-100 text-amber-900' : 'bg-[#F3E8FF] text-[#661190]'"
                        >
                          {{ p.participant_type }}
                        </span>
                        <span>Datang {{ p.arrival_slot }}</span>
                      </div>
                    </td>
                    <td class="py-2.5 pr-3">
                      <div class="font-semibold text-[#2B0942]">{{ p.division }}</div>
                      <div class="text-[11px] text-[#6B5B7B]">
                        {{ p.table_label || 'Meja belum diatur' }} · <b>Kamar {{ p.room_number || '-' }}</b>
                      </div>
                    </td>
                    <td class="py-2.5 px-2 text-center">
                      <span
                        v-if="p.participant_type === 'PENDAMPING'"
                        class="px-2 py-1 rounded-lg bg-amber-50 text-amber-800 text-[11px] font-semibold"
                      >
                        Bebas Absen
                      </span>
                      <button
                        v-else
                        @click="adminStore.toggleAttendance(p.id, 'MORNING', !p.morning_checked_in)"
                        class="px-2.5 py-1.5 rounded-lg font-bold transition-all"
                        :class="p.morning_checked_in ? 'bg-emerald-100 text-emerald-800' : 'bg-[#F4F2FA] text-[#6B5B7B] hover:bg-emerald-50'"
                      >
                        {{ p.morning_checked_in ? 'Hadir' : 'Belum' }}
                      </button>
                    </td>
                    <td class="py-2.5 px-2 text-center">
                      <span
                        v-if="p.participant_type === 'PENDAMPING'"
                        class="px-2 py-1 rounded-lg bg-amber-50 text-amber-800 text-[11px] font-semibold"
                      >
                        Bebas Absen
                      </span>
                      <button
                        v-else
                        @click="adminStore.toggleAttendance(p.id, 'NIGHT', !p.night_checked_in)"
                        class="px-2.5 py-1.5 rounded-lg font-bold transition-all"
                        :class="p.night_checked_in ? 'bg-[#F3E8FF] text-[#661190]' : 'bg-[#F4F2FA] text-[#6B5B7B] hover:bg-[#F3E8FF]/60'"
                      >
                        {{ p.night_checked_in ? 'Hadir' : 'Belum' }}
                      </button>
                    </td>
                    <td class="py-2.5 px-2 text-center">
                      <button
                        @click="adminStore.toggleAttendance(p.id, 'ATK', !p.atk_received)"
                        class="px-2.5 py-1.5 rounded-lg font-bold transition-all"
                        :class="p.atk_received ? 'bg-amber-100 text-amber-900' : 'bg-[#F4F2FA] text-[#6B5B7B] hover:bg-amber-50'"
                      >
                        {{ p.atk_received ? 'Sudah' : 'Belum' }}
                      </button>
                    </td>
                    <td class="py-2.5 pl-2 text-right whitespace-nowrap">
                      <button @click="openParticipantQR(p)" class="p-1.5 rounded-lg text-[#661190] hover:bg-[#F3E8FF]" title="Kartu QR Unik">
                        <PhQrCode weight="duotone" class="w-4 h-4" />
                      </button>
                      <button @click="openEditParticipant(p)" class="p-1.5 rounded-lg text-[#661190] hover:bg-[#F3E8FF]" title="Edit">
                        <PhPencilSimple weight="duotone" class="w-4 h-4" />
                      </button>
                      <button @click="removeParticipant(p)" class="p-1.5 rounded-lg text-rose-600 hover:bg-rose-50" title="Hapus">
                        <PhTrash weight="duotone" class="w-4 h-4" />
                      </button>
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>
          </div>
        </div>
      </div>

      <!-- ================= TAB 2: CHECKLIST & PELAKSANAAN RUNDOWN ================= -->
      <div v-else-if="activeTab === 'rundown'" key="acara-rundown" class="space-y-4 text-xs">
        <div class="bg-white rounded-3xl border border-[#DCDFF2] p-4 sm:p-5 space-y-4 shadow-xs">
          <div class="flex flex-wrap items-center justify-between gap-3">
            <div>
              <h2 class="text-sm font-extrabold">Checklist Pelaksanaan Rundown Acara &amp; Catatan Realisasi</h2>
              <p class="text-[11px] text-[#6B5B7B] mt-0.5">
                Centang tiap sesi saat berjalan/selesai untuk mencatat jam realisasi aktual dan mendeteksi keterlambatan otomatis.
              </p>
            </div>
            <div class="flex flex-wrap items-center gap-2">
              <button
                @click="downloadAuthenticatedFile('/api/admin/templates/rundown.xlsx', 'template_rundown_elokhub.xlsx')"
                class="px-3 py-2 rounded-xl bg-[#F4F2FA] hover:bg-[#E9D5FF] text-[#661190] font-bold flex items-center gap-1.5"
              >
                <PhDownloadSimple weight="bold" class="w-4 h-4" /> Template.xlsx
              </button>
              <select v-model="rundownImportMode" class="px-2.5 py-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2] font-bold">
                <option value="replace">Ganti Rundown</option>
                <option value="append">Tambah Baris</option>
              </select>
              <label class="px-3.5 py-2 rounded-xl bg-[#2B0942] text-[#FDE68A] font-bold flex items-center gap-1.5 cursor-pointer">
                <PhCloudArrowUp weight="duotone" class="w-4 h-4" />
                {{ importingRundown ? 'Mengimpor...' : 'Import Excel' }}
                <input ref="rundownFileRef" type="file" accept=".xlsx,.csv" class="hidden" :disabled="importingRundown" @change="onRundownFilePicked" />
              </label>
              <button
                @click="showNewRundownModal = true"
                class="px-3.5 py-2 rounded-xl elok-purple-grad text-white font-bold flex items-center gap-1.5"
              >
                <PhPlus weight="bold" class="w-4 h-4" /> Tambah Sesi
              </button>
            </div>
          </div>

          <!-- Filter & Search Rundown -->
          <div class="flex flex-wrap items-center gap-2 pt-2 border-t border-[#DCDFF2]/70">
            <div class="relative flex-1 min-w-[200px]">
              <PhMagnifyingGlass weight="bold" class="w-4 h-4 text-[#6B5B7B] absolute left-3 top-1/2 -translate-y-1/2" />
              <input
                v-model="searchRundown"
                type="text"
                placeholder="Cari kegiatan, PIC, atau blok sesi..."
                class="w-full pl-9 pr-3 py-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2] focus:outline-none focus:border-[#911CCB]"
              />
            </div>
            <div class="flex flex-wrap gap-1.5">
              <button
                v-for="f in [
                  { id: 'ALL', label: `Semua (${rundownStats.total})` },
                  { id: 'DAY1', label: 'Hari 1' },
                  { id: 'DAY2', label: 'Hari 2' },
                  { id: 'INTERNAL', label: 'Khusus Panitia' },
                  { id: 'PENDING', label: `Belum (${rundownStats.pending})` },
                  { id: 'RUNNING', label: `Berjalan (${rundownStats.running})` },
                  { id: 'DONE', label: `Selesai (${rundownStats.done})` },
                ]"
                :key="f.id"
                @click="rundownFilter = f.id as any"
                class="px-3 py-1.5 rounded-xl font-bold border transition-all"
                :class="rundownFilter === f.id ? 'bg-[#661190] text-white border-[#661190]' : 'bg-[#F4F2FA] text-[#6B5B7B] border-[#DCDFF2]'"
              >
                {{ f.label }}
              </button>
            </div>
          </div>

          <!-- Rundown Rows -->
          <div class="space-y-2.5">
            <div
              v-for="r in filteredRundown"
              :key="r.id"
              class="p-3.5 rounded-2xl border transition-all space-y-2"
              :class="
                r.exec_status === 'RUNNING'
                  ? 'bg-[#F3E8FF]/70 border-[#911CCB] shadow-xs'
                  : r.exec_status === 'DONE'
                  ? 'bg-emerald-50/60 border-emerald-200'
                  : r.exec_status === 'SKIPPED'
                  ? 'bg-slate-50 border-slate-200 opacity-75'
                  : 'bg-white border-[#DCDFF2]'
              "
            >
              <div class="flex flex-wrap items-start justify-between gap-3">
                <div class="min-w-0 flex-1 space-y-1">
                  <div class="flex flex-wrap items-center gap-1.5">
                    <span class="px-2 py-0.5 rounded-md bg-[#2B0942] text-[#FDE68A] font-bold tabular-nums">
                      {{ r.start_time }}–{{ r.end_time }} ({{ r.duration_mins }} mnt)
                    </span>
                    <span class="px-2 py-0.5 rounded-md bg-[#F4F2FA] text-[#661190] font-bold">{{ r.day_label }}</span>
                    <span
                      v-if="!r.is_public"
                      class="px-2 py-0.5 rounded-md bg-amber-100 text-amber-900 font-bold"
                    >
                      Internal Panitia
                    </span>
                    <span
                      v-if="r.actual_start || r.actual_end"
                      class="px-2 py-0.5 rounded-md bg-white border border-[#DCDFF2] text-[#2B0942] font-bold tabular-nums"
                    >
                      Aktual: {{ r.actual_start || '—' }} → {{ r.actual_end || 'Berlangsung' }}
                    </span>
                    <span
                      v-if="getRundownDrift(r)"
                      class="px-2 py-0.5 rounded-md font-extrabold"
                      :class="getRundownDrift(r)?.cls"
                    >
                      {{ getRundownDrift(r)?.label }}
                    </span>
                  </div>

                  <div class="text-sm font-extrabold text-[#2B0942]">{{ r.title }}</div>
                  <div class="text-[11px] text-[#6B5B7B] flex flex-wrap gap-3">
                    <span>PIC: <b class="text-[#2B0942]">{{ r.pic_label || 'Panitia' }}</b></span>
                    <span v-if="r.block_name">Blok: {{ r.block_name }}</span>
                    <span v-if="r.dress_code">Dress Code: {{ r.dress_code }}</span>
                  </div>
                  <div v-if="r.committee_note" class="text-[11px] text-[#661190] font-semibold bg-white/80 px-2.5 py-1 rounded-lg border border-[#DCDFF2]/70 inline-block">
                    Catatan: {{ r.committee_note }}
                  </div>
                </div>

                <!-- Checklist Action Buttons -->
                <div class="flex flex-wrap items-center gap-1.5 shrink-0">
                  <button
                    @click="setRundownExecStatus(r, 'PENDING')"
                    class="px-2.5 py-1.5 rounded-xl font-bold border flex items-center gap-1"
                    :class="(!r.exec_status || r.exec_status === 'PENDING') ? 'bg-[#2B0942] text-white border-[#2B0942]' : 'bg-white text-[#6B5B7B] border-[#DCDFF2]'"
                  >
                    <PhCircle weight="bold" class="w-3.5 h-3.5" /> Belum
                  </button>
                  <button
                    @click="setRundownExecStatus(r, 'RUNNING')"
                    class="px-2.5 py-1.5 rounded-xl font-bold border flex items-center gap-1"
                    :class="r.exec_status === 'RUNNING' ? 'bg-[#911CCB] text-white border-[#911CCB]' : 'bg-white text-[#661190] border-[#DCDFF2]'"
                  >
                    <PhPlay weight="bold" class="w-3.5 h-3.5" /> Berjalan
                  </button>
                  <button
                    @click="setRundownExecStatus(r, 'DONE')"
                    class="px-2.5 py-1.5 rounded-xl font-bold border flex items-center gap-1"
                    :class="r.exec_status === 'DONE' ? 'bg-emerald-600 text-white border-emerald-600' : 'bg-white text-emerald-700 border-[#DCDFF2]'"
                  >
                    <PhCheckCircle weight="duotone" class="w-3.5 h-3.5" /> Selesai
                  </button>
                  <button
                    @click="setRundownExecStatus(r, 'SKIPPED')"
                    class="px-2.5 py-1.5 rounded-xl font-bold border flex items-center gap-1"
                    :class="r.exec_status === 'SKIPPED' ? 'bg-slate-600 text-white border-slate-600' : 'bg-white text-[#6B5B7B] border-[#DCDFF2]'"
                    title="Lewati sesi"
                  >
                    <PhSkipForward weight="bold" class="w-3.5 h-3.5" />
                  </button>
                  <button
                    @click="pushRundownToTimer(r)"
                    class="px-2.5 py-1.5 rounded-xl bg-[#F5CB5C] hover:bg-amber-300 text-[#2B0942] font-bold flex items-center gap-1"
                    title="Kirim durasi sesi ke Timer Operator & tandai berjalan"
                  >
                    <PhTimer weight="duotone" class="w-3.5 h-3.5" /> Timer
                  </button>
                  <button
                    @click="openInlineNote(r)"
                    class="px-2.5 py-1.5 rounded-xl bg-[#F4F2FA] text-[#661190] font-bold"
                    title="Catatan kendala/penyesuaian sesi"
                  >
                    Catatan
                  </button>
                  <button @click="editingRundown = { ...r }" class="p-1.5 rounded-lg bg-[#F4F2FA] text-[#661190]" title="Edit sesi">
                    <PhPencilSimple weight="duotone" class="w-3.5 h-3.5" />
                  </button>
                  <button @click="removeRundownRow(r)" class="p-1.5 rounded-lg bg-rose-50 text-rose-600" title="Hapus sesi">
                    <PhTrash weight="duotone" class="w-3.5 h-3.5" />
                  </button>
                </div>
              </div>

              <div v-if="noteEditingId === r.id" class="pt-2 border-t border-[#DCDFF2]/70 flex flex-wrap gap-2">
                <input
                  v-model="noteDraft"
                  type="text"
                  placeholder="Tulis catatan lapangan (mis. peserta masih registrasi, tunggu MC)..."
                  class="flex-1 min-w-[220px] p-2 rounded-xl bg-white border border-[#DCDFF2]"
                />
                <button @click="saveInlineNote(r)" class="px-3 py-1.5 rounded-xl elok-purple-grad text-white font-bold">
                  Simpan Catatan
                </button>
                <button @click="noteEditingId = null" class="px-3 py-1.5 rounded-xl bg-white border border-[#DCDFF2] font-bold">
                  Batal
                </button>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- ================= TAB 3: DENAH MEJA & FASILITAS ASTON ================= -->
      <div v-else-if="activeTab === 'seating'" key="acara-seating" class="space-y-4 text-xs">
        <div class="bg-white rounded-3xl border border-[#DCDFF2] p-4 sm:p-5 space-y-4 shadow-xs">
          <div class="flex flex-wrap items-center justify-between gap-2">
            <div>
              <h2 class="text-sm font-extrabold flex items-center gap-1.5">
                <PhSquaresFour weight="duotone" class="w-4 h-4 text-[#661190]" /> Denah Meja per Divisi &amp; Status Kursi Live
              </h2>
              <p class="text-[11px] text-[#6B5B7B] mt-0.5">
                Klik nama peserta pada kartu meja untuk langsung edit tempat duduk atau menandai hadir/terima ATK.
              </p>
            </div>
            <select v-model="selectedDivisionSeating" class="p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2] font-bold">
              <option value="ALL">Semua Divisi ({{ adminStore.participants.length }} orang)</option>
              <option v-for="div in divisionOptions" :key="div" :value="div">{{ div }}</option>
            </select>
          </div>

          <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-3">
            <div
              v-for="g in seatingGroups"
              :key="g.tableLabel"
              class="rounded-2xl border border-[#DCDFF2] bg-[#F4F2FA]/60 p-4 space-y-3"
            >
              <div class="flex items-start justify-between gap-2">
                <div>
                  <div class="text-sm font-extrabold text-[#2B0942]">{{ g.tableLabel }}</div>
                  <div class="text-[11px] font-bold text-[#911CCB]">{{ g.divisions.join(' · ') || 'Campuran' }}</div>
                </div>
                <div class="text-right shrink-0">
                  <span class="px-2 py-0.5 rounded-lg bg-white border border-[#DCDFF2] font-extrabold text-[#661190]">
                    Hadir {{ g.morningCount }}/{{ g.timElokCount || g.members.length }}
                  </span>
                </div>
              </div>

              <div class="space-y-1.5">
                <div
                  v-for="m in g.members"
                  :key="m.id"
                  class="flex items-center justify-between gap-2 p-2 rounded-xl bg-white border border-[#DCDFF2]"
                >
                  <button @click="openEditParticipant(m)" class="text-left min-w-0 flex-1">
                    <div class="font-bold text-[#2B0942] truncate">{{ m.full_name }}</div>
                    <div class="text-[10px] text-[#6B5B7B] truncate">
                      {{ m.role_title || m.participant_type }} · Kamar {{ m.room_number || '-' }}
                    </div>
                  </button>
                  <div class="flex items-center gap-1 shrink-0">
                    <span
                      v-if="m.participant_type === 'PENDAMPING'"
                      class="px-2 py-1 rounded-md text-[10px] font-bold bg-slate-100 text-slate-600"
                    >
                      Keluarga
                    </span>
                    <button
                      v-else
                      @click="adminStore.toggleAttendance(m.id, 'MORNING', !m.morning_checked_in)"
                      class="px-2 py-1 rounded-md text-[10px] font-bold"
                      :class="m.morning_checked_in ? 'bg-emerald-100 text-emerald-800' : 'bg-[#F4F2FA] text-[#6B5B7B]'"
                    >
                      {{ m.morning_checked_in ? 'Hadir' : 'Belum' }}
                    </button>
                    <button
                      @click="adminStore.toggleAttendance(m.id, 'ATK', !m.atk_received)"
                      class="px-2 py-1 rounded-md text-[10px] font-bold"
                      :class="m.atk_received ? 'bg-amber-100 text-amber-900' : 'bg-[#F4F2FA] text-[#6B5B7B]'"
                    >
                      ATK
                    </button>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </div>

        <!-- Info Fasilitas Ruang Meeting & Hotel ke Kartu Peserta -->
        <div class="bg-white rounded-3xl border border-[#DCDFF2] p-5 space-y-3 shadow-xs">
          <h2 class="text-sm font-extrabold flex items-center gap-1.5">
            <PhBuildings weight="duotone" class="w-4 h-4 text-[#661190]" /> Info Lokasi Ruang Meeting, Makan, Salat &amp; Check-Out (Tampil di Pass Peserta)
          </h2>
          <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-3">
            <div>
              <label class="font-bold block mb-1">Nama Ruang Meeting</label>
              <input v-model="settingsDraft.default_hall_name" type="text" class="w-full p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
            </div>
            <div>
              <label class="font-bold block mb-1">Lantai Meeting</label>
              <input v-model="settingsDraft.default_hall_floor" type="text" class="w-full p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
            </div>
            <div>
              <label class="font-bold block mb-1">Lokasi Makan / Buffet</label>
              <input v-model="settingsDraft.dining_location" type="text" class="w-full p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
            </div>
            <div>
              <label class="font-bold block mb-1">Lokasi Salat</label>
              <input v-model="settingsDraft.prayer_location" type="text" class="w-full p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
            </div>
            <div>
              <label class="font-bold block mb-1">Penitipan Barang</label>
              <input v-model="settingsDraft.luggage_location" type="text" class="w-full p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
            </div>
            <div>
              <label class="font-bold block mb-1">Tanggal Acara</label>
              <input v-model="settingsDraft.event_dates" type="text" placeholder="Sabtu–Minggu, 2–3 Januari 2027" class="w-full p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
            </div>
            <div>
              <label class="font-bold block mb-1">Info Check-Out Minggu</label>
              <input v-model="settingsDraft.checkout_info" type="text" class="w-full p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
            </div>
          </div>
          <div class="pt-2 border-t border-[#DCDFF2] space-y-2">
            <div class="flex items-center justify-between">
              <label class="font-bold text-[#2B0942]">Kontak Darurat &amp; LO Panitia (WhatsApp)</label>
              <button
                type="button"
                @click="addLOContact"
                class="px-2.5 py-1 rounded-lg bg-[#F3E8FF] text-[#661190] font-bold flex items-center gap-1"
              >
                <PhPlus weight="bold" class="w-3.5 h-3.5" /> Tambah LO
              </button>
            </div>
            <div v-for="(c, idx) in contactsDraft" :key="idx" class="grid grid-cols-1 sm:grid-cols-12 gap-2 items-center">
              <input v-model="c.name" placeholder="Nama LO" class="sm:col-span-4 p-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
              <input v-model="c.role" placeholder="Peran LO" class="sm:col-span-4 p-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
              <input v-model="c.phone" placeholder="62812..." class="sm:col-span-3 p-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
              <button type="button" @click="removeLOContact(idx)" class="sm:col-span-1 p-2 rounded-xl text-rose-600 hover:bg-rose-50 flex justify-center">
                <PhTrash weight="duotone" class="w-4 h-4" />
              </button>
            </div>
          </div>
          <button
            @click="saveVenueSettings('Info lokasi ruang & kontak LO disimpan!')"
            class="px-5 py-2.5 rounded-xl elok-purple-grad text-white font-bold shadow-xs"
          >
            Simpan Info Lokasi ASTON &amp; LO
          </button>
        </div>
      </div>

      <!-- ================= TAB 4: 17 KAMAR & KELUARGA ================= -->
      <div v-else-if="activeTab === 'rooms'" key="acara-rooms" class="space-y-4 text-xs">
        <div class="bg-white rounded-3xl border border-[#DCDFF2] p-4 flex flex-wrap items-center justify-between gap-2 shadow-xs">
          <div class="flex flex-wrap items-center gap-1.5">
            <button
              v-for="rf in [
                { id: 'ALL', label: `Semua 17 Kamar (${adminStore.rooms.length})` },
                { id: 'WAITING', label: 'Belum Diambil' },
                { id: 'HANDED_OVER', label: 'Sudah Diserahkan' },
                { id: 'RETURNED', label: 'Sudah Check-Out' },
              ]"
              :key="rf.id"
              @click="roomFilter = rf.id as any"
              class="px-3 py-1.5 rounded-xl font-bold border"
              :class="roomFilter === rf.id ? 'bg-[#661190] text-white border-[#661190]' : 'bg-[#F4F2FA] text-[#6B5B7B] border-[#DCDFF2]'"
            >
              {{ rf.label }}
            </button>
          </div>

          <button
            v-if="adminStore.dashboard"
            @click="toggleSetting('room_reveal_enabled', adminStore.dashboard.settings.room_reveal_enabled)"
            class="px-4 py-2 rounded-xl font-bold border transition-all"
            :class="adminStore.dashboard.settings.room_reveal_enabled === 'true' ? 'bg-emerald-600 text-white border-emerald-600' : 'bg-amber-100 text-amber-900 border-amber-300'"
          >
            {{ adminStore.dashboard.settings.room_reveal_enabled === 'true' ? 'Kunci Kamar Terbuka ke Peserta' : 'Buka Pembagian Kamar ke Peserta (17.00)' }}
          </button>
        </div>

        <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-3">
          <div
            v-for="rm in filteredRooms"
            :key="rm.room_number"
            class="bg-white rounded-2xl border p-4 space-y-2.5 shadow-xs"
            :class="rm.status === 'HANDED_OVER' ? 'border-emerald-300 bg-emerald-50/30' : rm.status === 'RETURNED' ? 'border-[#911CCB]/40' : 'border-[#DCDFF2]'"
          >
            <div class="flex items-center justify-between gap-2">
              <div class="font-extrabold text-sm text-[#661190] flex items-center gap-1.5">
                <PhKey weight="duotone" class="w-4 h-4" /> Kamar Urut {{ rm.room_number }}
              </div>
              <span class="px-2 py-0.5 rounded-full bg-[#F4F2FA] text-[#2B0942] font-bold">
                {{ rm.bed_type }}<span v-if="rm.children_count > 0"> · +{{ rm.children_count }} Anak</span>
              </span>
            </div>

            <div class="space-y-1">
              <div
                v-for="o in rm.occupants"
                :key="o.id"
                class="flex items-center justify-between text-[11px] bg-[#F4F2FA] px-2.5 py-1.5 rounded-lg"
              >
                <span class="font-bold text-[#2B0942]">{{ o.full_name }}</span>
                <span class="text-[#6B5B7B]">{{ o.participant_type === 'PENDAMPING' ? 'Keluarga' : o.division }} · {{ o.arrival_slot }}</span>
              </div>
            </div>

            <div class="grid grid-cols-2 gap-2">
              <input
                v-model="rm.physical_room_number"
                type="text"
                placeholder="No. Kamar Fisik"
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
              placeholder="Catatan kamar (extra bed / pesan khusus)..."
              class="w-full p-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]"
            />

            <div class="flex gap-2">
              <button
                @click="saveRoom(rm, 'HANDED_OVER')"
                class="flex-1 py-2 rounded-xl bg-emerald-600 hover:bg-emerald-700 text-white font-bold"
              >
                Serahkan Kunci
              </button>
              <button
                @click="saveRoom(rm, 'RETURNED')"
                class="flex-1 py-2 rounded-xl bg-[#661190] hover:bg-[#520d75] text-white font-bold"
              >
                Check-Out
              </button>
              <button
                v-if="rm.status !== 'WAITING'"
                @click="saveRoom(rm, 'WAITING')"
                class="px-3 py-2 rounded-xl bg-[#F4F2FA] hover:bg-[#EAE6F7] border border-[#DCDFF2] text-[#6B5B7B] font-bold"
                title="Reset status kamar ke Menunggu"
              >
                Reset
              </button>
            </div>
          </div>
        </div>
      </div>

      <!-- ================= TAB 5: CHECKLIST ASTON, KELUARGA & PERLENGKAPAN ================= -->
      <div v-else-if="activeTab === 'checklist'" key="acara-checklist" class="space-y-4 text-xs">
        <div class="bg-white rounded-3xl border border-[#DCDFF2] p-4 sm:p-5 space-y-4 shadow-xs">
          <div class="flex flex-wrap items-center justify-between gap-3">
            <div>
              <h2 class="text-sm font-extrabold flex items-center gap-1.5">
                <PhBuildings weight="duotone" class="w-4 h-4 text-[#661190]" /> Checklist Persiapan ASTON, Perlengkapan, Wisuda &amp; Keluarga
              </h2>
              <p class="text-[11px] text-[#6B5B7B] mt-0.5">
                Seluruh poin Checkpoint 1 &amp; persiapan Hari-H: {{ checklistProgress.done }} dari {{ checklistProgress.total }} item selesai ({{ checklistProgress.pct }}%).
              </p>
            </div>

            <div class="flex flex-wrap items-center gap-2">
              <button
                @click="downloadAuthenticatedFile('/api/admin/templates/checklist.xlsx', 'template_checklist_acara_elokhub.xlsx')"
                class="px-3 py-2 rounded-xl bg-[#F4F2FA] hover:bg-[#E9D5FF] text-[#661190] font-bold flex items-center gap-1.5"
              >
                <PhDownloadSimple weight="bold" class="w-4 h-4" /> Template.xlsx
              </button>
              <select v-model="chkImportMode" class="px-2.5 py-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2] font-bold">
                <option value="append">Tambah Item</option>
                <option value="replace">Ganti Semua</option>
              </select>
              <label class="px-3.5 py-2 rounded-xl bg-[#2B0942] text-[#FDE68A] font-bold flex items-center gap-1.5 cursor-pointer">
                <PhCloudArrowUp weight="duotone" class="w-4 h-4" />
                {{ importingChk ? 'Mengimpor...' : 'Import Excel' }}
                <input ref="chkFileRef" type="file" accept=".xlsx,.csv" class="hidden" :disabled="importingChk" @change="onChecklistFilePicked" />
              </label>
              <button
                @click="openAddChecklist"
                class="px-3.5 py-2 rounded-xl elok-purple-grad text-white font-bold flex items-center gap-1.5"
              >
                <PhPlus weight="bold" class="w-4 h-4" /> Tambah Item
              </button>
            </div>
          </div>

          <div class="flex flex-wrap gap-1.5 pt-1 border-t border-[#DCDFF2]/70">
            <button
              @click="checklistCatFilter = 'ALL'"
              class="px-3 py-1.5 rounded-xl font-bold border"
              :class="checklistCatFilter === 'ALL' ? 'bg-[#661190] text-white border-[#661190]' : 'bg-[#F4F2FA] text-[#6B5B7B] border-[#DCDFF2]'"
            >
              Semua Kategori ({{ adminStore.acaraChecklists.length }})
            </button>
            <button
              v-for="cat in checklistCategories"
              :key="cat"
              @click="checklistCatFilter = cat"
              class="px-3 py-1.5 rounded-xl font-bold border"
              :class="checklistCatFilter === cat ? 'bg-[#661190] text-white border-[#661190]' : 'bg-[#F4F2FA] text-[#6B5B7B] border-[#DCDFF2]'"
            >
              {{ cat }}
            </button>
          </div>

          <div class="space-y-2">
            <div
              v-for="it in filteredChecklists"
              :key="it.id"
              class="p-3.5 rounded-2xl border flex items-start justify-between gap-3 transition-all"
              :class="it.is_done ? 'bg-emerald-50/70 border-emerald-200' : 'bg-white border-[#DCDFF2]'"
            >
              <button
                @click="toggleChecklist(it)"
                class="flex items-start gap-3 text-left flex-1 min-w-0"
              >
                <div
                  class="w-6 h-6 rounded-lg flex items-center justify-center shrink-0 mt-0.5 transition-all"
                  :class="it.is_done ? 'bg-emerald-600 text-white' : 'bg-[#F4F2FA] text-[#6B5B7B] border border-[#DCDFF2]'"
                >
                  <PhCheckCircle weight="duotone" v-if="it.is_done" class="w-4 h-4" />
                  <PhCircle weight="bold" v-else class="w-4 h-4" />
                </div>
                <div class="min-w-0 space-y-1">
                  <div class="flex flex-wrap items-center gap-1.5">
                    <span class="px-2 py-0.5 rounded-md bg-[#F3E8FF] text-[#661190] font-extrabold text-[10px]">{{ it.category }}</span>
                    <span class="px-2 py-0.5 rounded-md bg-[#F4F2FA] text-[#2B0942] font-bold text-[10px]">PIC: {{ it.pic_name }}</span>
                    <span v-if="it.due_date" class="px-2 py-0.5 rounded-md bg-amber-100 text-amber-900 font-bold text-[10px]">Target: {{ it.due_date }}</span>
                  </div>
                  <div class="font-bold text-sm" :class="it.is_done ? 'line-through text-emerald-900/70' : 'text-[#2B0942]'">
                    {{ it.title }}
                  </div>
                  <div v-if="it.notes" class="text-[11px] text-[#6B5B7B]">{{ it.notes }}</div>
                </div>
              </button>

              <div class="flex items-center gap-1 shrink-0">
                <button @click="openEditChecklist(it)" class="p-1.5 rounded-lg text-[#661190] hover:bg-[#F3E8FF]" title="Edit item">
                  <PhPencilSimple weight="duotone" class="w-4 h-4" />
                </button>
                <button @click="removeChecklist(it)" class="p-1.5 rounded-lg text-rose-600 hover:bg-rose-50" title="Hapus item">
                  <PhTrash weight="duotone" class="w-4 h-4" />
                </button>
              </div>
            </div>
          </div>
        </div>
      </div>
      </Transition>

      <!-- MODAL TAMBAH / EDIT PESERTA -->
      <Transition name="elok-modal">
      <div v-if="showParticipantModal" class="fixed inset-0 z-50 bg-black/50 flex items-center justify-center p-4">
        <div class="w-full max-w-md max-h-[90dvh] overflow-y-auto bg-white rounded-3xl p-5 space-y-3 text-xs shadow-2xl">
          <div class="flex items-center justify-between">
            <h3 class="font-extrabold text-sm">{{ participantForm.id ? 'Edit Data Peserta' : 'Tambah Peserta / Pendamping' }}</h3>
            <button @click="showParticipantModal = false" class="p-1 rounded-lg bg-[#F4F2FA]">
              <PhX weight="bold" class="w-4 h-4" />
            </button>
          </div>
          <input v-model="participantForm.full_name" type="text" placeholder="Nama lengkap..." class="w-full p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
          <div class="grid grid-cols-2 gap-2">
            <select v-model="participantForm.participant_type" class="p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]">
              <option value="TIM_ELOK">TIM ELOK</option>
              <option value="PENDAMPING">PENDAMPING / KELUARGA</option>
            </select>
            <select v-model="participantForm.arrival_slot" class="p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]">
              <option value="PAGI">Datang Pagi</option>
              <option value="SIANG">Datang Siang</option>
              <option value="SORE">Datang Sore</option>
            </select>
          </div>
          <div class="grid grid-cols-2 gap-2">
            <input v-model="participantForm.division" type="text" placeholder="Divisi..." class="p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
            <input v-model="participantForm.role_title" type="text" placeholder="Peran / Jabatan..." class="p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
          </div>
          <div class="grid grid-cols-2 gap-2">
            <input v-model="participantForm.table_label" type="text" placeholder="Meja (mis. Meja Ops - 01)..." class="p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
            <input v-model.number="participantForm.children_count" type="number" min="0" placeholder="Jumlah anak..." class="p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
          </div>
          <div class="grid grid-cols-2 gap-2">
            <input v-model="participantForm.hall_name" type="text" placeholder="Ruang Meeting (opsional)..." class="p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
            <input v-model="participantForm.hall_floor" type="text" placeholder="Lantai Meeting (opsional)..." class="p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
          </div>
          <div class="grid grid-cols-2 gap-2">
            <input v-model="participantForm.room_number" type="text" placeholder="Urut Kamar (01-17)..." class="p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
            <input v-model="participantForm.room_floor" type="text" placeholder="Lantai Kamar..." class="p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
          </div>
          <input v-model="participantForm.room_notes" type="text" placeholder="Catatan kamar peserta (opsional)..." class="w-full p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
          <input v-model="participantForm.committee_notes" type="text" placeholder="Catatan panitia (opsional)..." class="w-full p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
          <label class="flex items-center gap-2 font-bold text-[#2B0942]">
            <input v-model="participantForm.is_staying" type="checkbox" class="accent-[#661190]" />
            Peserta Menginap di Hotel
          </label>
          <div class="flex justify-end gap-2 pt-2">
            <button @click="showParticipantModal = false" class="px-4 py-2 rounded-xl bg-[#F4F2FA] font-bold">Batal</button>
            <button @click="submitParticipant" class="px-4 py-2 rounded-xl elok-purple-grad text-white font-bold">Simpan</button>
          </div>
        </div>
      </div>
      </Transition>

      <!-- MODAL KARTU QR UNIK PESERTA -->
      <Transition name="elok-modal">
      <div v-if="qrPreviewParticipant" class="fixed inset-0 z-50 bg-black/50 flex items-center justify-center p-4">
        <div class="w-full max-w-sm bg-white rounded-3xl p-5 space-y-3 text-xs shadow-2xl text-center">
          <div class="flex items-center justify-between text-left">
            <h3 class="font-extrabold text-sm text-[#2B0942]">Kartu QR E-Pass Unik</h3>
            <button @click="qrPreviewParticipant = null" class="p-1 rounded-lg bg-[#F4F2FA]">
              <PhX weight="bold" class="w-4 h-4" />
            </button>
          </div>
          <div class="font-extrabold text-base text-[#661190]">{{ qrPreviewParticipant.full_name }}</div>
          <div class="text-[11px] text-[#6B5B7B]">
            {{ qrPreviewParticipant.division }} · Kamar {{ qrPreviewParticipant.room_number || '-' }}
          </div>
          <img v-if="qrPreviewDataUrl" :src="qrPreviewDataUrl" class="w-48 h-48 mx-auto rounded-2xl border border-[#DCDFF2] p-2 bg-white" />
          <div class="p-2 rounded-xl bg-[#F4F2FA] text-[10px] break-all font-mono text-[#661190]">
            /p/{{ qrPreviewParticipant.qr_token }}
          </div>
          <a
            v-if="qrPreviewDataUrl"
            :href="qrPreviewDataUrl"
            :download="`QR_Pass_${qrPreviewParticipant.full_name.replace(/\\s+/g, '_')}.png`"
            class="w-full py-2.5 rounded-xl elok-purple-grad text-white font-bold flex items-center justify-center gap-1.5"
          >
            <PhDownloadSimple weight="bold" class="w-4 h-4" /> Unduh PNG QR Pass
          </a>
        </div>
      </div>
      </Transition>

      <!-- MODAL EDIT RUNDOWN & REALISASI -->
      <Transition name="elok-modal">
      <div v-if="editingRundown" class="fixed inset-0 z-50 bg-black/50 flex items-center justify-center p-4">
        <div class="w-full max-w-md bg-white rounded-3xl p-5 space-y-3 text-xs shadow-2xl">
          <div class="flex items-center justify-between">
            <h3 class="font-extrabold text-sm">Edit Sesi &amp; Realisasi Rundown</h3>
            <button @click="editingRundown = null" class="p-1 rounded-lg bg-[#F4F2FA]">
              <PhX weight="bold" class="w-4 h-4" />
            </button>
          </div>
          <input v-model="editingRundown.title" type="text" placeholder="Judul resmi" class="w-full p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
          <input v-model="editingRundown.public_title" type="text" placeholder="Judul publik peserta" class="w-full p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
          <div class="grid grid-cols-3 gap-2">
            <div>
              <label class="font-bold text-[10px] text-[#6B5B7B]">Rencana Mulai</label>
              <input v-model="editingRundown.start_time" type="text" class="w-full p-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
            </div>
            <div>
              <label class="font-bold text-[10px] text-[#6B5B7B]">Rencana Selesai</label>
              <input v-model="editingRundown.end_time" type="text" class="w-full p-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
            </div>
            <div>
              <label class="font-bold text-[10px] text-[#6B5B7B]">Durasi (Mnt)</label>
              <input v-model.number="editingRundown.duration_mins" type="number" class="w-full p-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
            </div>
          </div>
          <div class="grid grid-cols-2 gap-2">
            <div>
              <label class="font-bold text-[10px] text-[#6B5B7B]">Aktual Mulai (WIB)</label>
              <input v-model="editingRundown.actual_start" type="text" placeholder="08.05" class="w-full p-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
            </div>
            <div>
              <label class="font-bold text-[10px] text-[#6B5B7B]">Aktual Selesai (WIB)</label>
              <input v-model="editingRundown.actual_end" type="text" placeholder="08.25" class="w-full p-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
            </div>
          </div>
          <input v-model="editingRundown.pic_label" type="text" placeholder="PIC Sesi" class="w-full p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
          <input v-model="editingRundown.committee_note" type="text" placeholder="Catatan kendala / penyesuaian..." class="w-full p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
          <label class="flex items-center gap-2 font-bold">
            <input v-model="editingRundown.is_public" type="checkbox" /> Tampilkan sesi ini ke peserta
          </label>
          <div class="flex justify-end gap-2 pt-2">
            <button @click="editingRundown = null" class="px-4 py-2 rounded-xl bg-[#F4F2FA] font-bold">Batal</button>
            <button @click="saveRundownEdit" class="px-4 py-2 rounded-xl elok-purple-grad text-white font-bold">Simpan Perubahan</button>
          </div>
        </div>
      </div>
      </Transition>

      <!-- MODAL TAMBAH SESI RUNDOWN -->
      <Transition name="elok-modal">
      <div v-if="showNewRundownModal" class="fixed inset-0 z-50 bg-black/50 flex items-center justify-center p-4">
        <div class="w-full max-w-md bg-white rounded-3xl p-5 space-y-3 text-xs shadow-2xl">
          <div class="flex items-center justify-between">
            <h3 class="font-extrabold text-sm">Tambah Sesi Rundown Baru</h3>
            <button @click="showNewRundownModal = false" class="p-1 rounded-lg bg-[#F4F2FA]">
              <PhX weight="bold" class="w-4 h-4" />
            </button>
          </div>
          <input v-model="newRundown.day_label" type="text" placeholder="Hari (mis. Sabtu, 2 Januari 2027)" class="w-full p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
          <div class="grid grid-cols-3 gap-2">
            <input v-model="newRundown.start_time" type="text" placeholder="09.00" class="p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
            <input v-model="newRundown.end_time" type="text" placeholder="09.30" class="p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
            <input v-model.number="newRundown.duration_mins" type="number" min="1" placeholder="Durasi" class="p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
          </div>
          <input v-model="newRundown.title" type="text" placeholder="Judul kegiatan..." class="w-full p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
          <input v-model="newRundown.pic_label" type="text" placeholder="PIC (mis. Ariyanto / MC)..." class="w-full p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
          <div class="flex justify-end gap-2 pt-2">
            <button @click="showNewRundownModal = false" class="px-4 py-2 rounded-xl bg-[#F4F2FA] font-bold">Batal</button>
            <button @click="submitNewRundown" class="px-4 py-2 rounded-xl elok-purple-grad text-white font-bold">Tambah Sesi</button>
          </div>
        </div>
      </div>
      </Transition>

      <!-- MODAL TAMBAH / EDIT CHECKLIST ASTON & PERLENGKAPAN -->
      <Transition name="elok-modal">
      <div v-if="showChecklistModal" class="fixed inset-0 z-50 bg-black/50 flex items-center justify-center p-4">
        <div class="w-full max-w-md bg-white rounded-3xl p-5 space-y-3 text-xs shadow-2xl">
          <div class="flex items-center justify-between">
            <h3 class="font-extrabold text-sm">{{ checklistForm.id ? 'Edit Item Checklist' : 'Tambah Item Checklist Acara' }}</h3>
            <button @click="showChecklistModal = false" class="p-1 rounded-lg bg-[#F4F2FA]">
              <PhX weight="bold" class="w-4 h-4" />
            </button>
          </div>
          <select v-model="checklistForm.category" class="w-full p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2] font-bold">
            <option v-for="cat in checklistCategories" :key="cat" :value="cat">{{ cat }}</option>
          </select>
          <input v-model="checklistForm.title" type="text" placeholder="Nama tugas / item perlengkapan..." class="w-full p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
          <div class="grid grid-cols-2 gap-2">
            <input v-model="checklistForm.pic_name" type="text" placeholder="PIC (mis. Ariyanto)" class="p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
            <input v-model="checklistForm.due_date" type="text" placeholder="Deadline (mis. 19 Des 2026)" class="p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
          </div>
          <textarea v-model="checklistForm.notes" rows="2" placeholder="Catatan koordinasi atau detail jumlah..." class="w-full p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]"></textarea>
          <div class="flex justify-end gap-2 pt-2">
            <button @click="showChecklistModal = false" class="px-4 py-2 rounded-xl bg-[#F4F2FA] font-bold">Batal</button>
            <button @click="submitChecklist" class="px-4 py-2 rounded-xl elok-purple-grad text-white font-bold">Simpan Checklist</button>
          </div>
        </div>
      </div>
      </Transition>
    </div>
  </div>
</template>
