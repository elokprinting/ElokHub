<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import QRCode from 'qrcode'
import { useAdminStore } from '../../stores/admin'
import { useEventStore } from '../../stores/event'
import { apiRequest } from '../../api/client'
import {
  PhShieldCheck,
  PhUsersThree,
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
} from '@phosphor-icons/vue'

const router = useRouter()
const adminStore = useAdminStore()
const eventStore = useEventStore()

type AdminTab = 'overview' | 'attendance' | 'rooms' | 'timekeeper' | 'quiz' | 'materials'
const activeTab = ref<AdminTab>('overview')

// Overview & Live Settings
const announcementDraft = ref('')
const hallNameDraft = ref('')
const hallFloorDraft = ref('')
const qrPosterDataUrl = ref('')
const searchParticipant = ref('')
const statusMsg = ref('')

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

// New Quiz Question
const newQ = ref({
  sort_order: 4,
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
  if (!q) return adminStore.participants
  return adminStore.participants.filter(
    (p) => p.full_name.toLowerCase().includes(q) || p.division.toLowerCase().includes(q)
  )
})

function notify(msg: string) {
  statusMsg.value = msg
  setTimeout(() => {
    if (statusMsg.value === msg) statusMsg.value = ''
  }, 3500)
}

async function loadAll() {
  await Promise.all([
    adminStore.fetchDashboard(),
    adminStore.fetchParticipants(),
    adminStore.fetchRooms(),
    adminStore.fetchRundown(),
    adminStore.fetchQuizQuestions(),
    adminStore.fetchMaterials(),
    eventStore.fetchPhotos(),
  ])
  const s = adminStore.dashboard?.settings || {}
  announcementDraft.value = s.live_announcement || ''
  hallNameDraft.value = s.default_hall_name || ''
  hallFloorDraft.value = s.default_hall_floor || ''

  const checkinURL = `${window.location.origin}/checkin`
  qrPosterDataUrl.value = await QRCode.toDataURL(checkinURL, {
    width: 320,
    margin: 2,
    color: { dark: '#2B0942', light: '#FFFFFF' },
  })
}

async function toggleSetting(key: string, currentVal: string) {
  const next = currentVal === 'true' ? 'false' : 'true'
  await adminStore.updateSettings({ [key]: next })
  notify(`Pengaturan ${key} diubah ke ${next}`)
}

async function saveQuickSettings() {
  await adminStore.updateSettings({
    live_announcement: announcementDraft.value,
    default_hall_name: hallNameDraft.value,
    default_hall_floor: hallFloorDraft.value,
  })
  notify('Pengaturan acara berhasil disimpan & disiarkan!')
}

async function switchCheckinSession(sess: 'MORNING' | 'NIGHT') {
  await adminStore.updateSettings({ active_checkin_session: sess })
  notify(`Sesi presensi aktif: ${sess}`)
}

async function saveRoom(rm: any, status: string) {
  await adminStore.updateRoomHandover(rm.room_number, {
    physical_room_number: rm.physical_room_number,
    bed_type: rm.bed_type,
    status,
    picked_up_by_name: rm.picked_up_by_name,
    returned_by_name: rm.returned_by_name,
    notes: rm.notes,
  })
  notify(`Kamar ${rm.room_number} diperbarui (${status})`)
}

async function selectRundownForTimer(item: any) {
  await apiRequest(`/api/admin/rundown/${item.id}/activate`, { method: 'POST' }, adminStore.token)
  await adminStore.controlTimekeeper({
    action: 'set_session',
    session_title: item.title,
    pic_label: item.pic_label,
    duration_sec: (item.duration_mins || 15) * 60,
  })
  await adminStore.fetchRundown()
  notify(`Timer disetel ke: ${item.title} (${item.duration_mins} mnt)`)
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
    await adminStore.fetchMaterials()
    notify('Materi/bahan berhasil ditambahkan!')
  } catch (e: any) {
    notify(e.message)
  } finally {
    uploadingMat.value = false
  }
}

async function deleteMaterial(id: number) {
  await apiRequest(`/api/admin/materials/${id}`, { method: 'DELETE' }, adminStore.token)
  await adminStore.fetchMaterials()
}

async function saveQuizQuestion() {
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
}

async function togglePhotoApprove(ph: any) {
  await apiRequest(
    `/api/admin/photos/${ph.id}/visibility`,
    { method: 'PUT', body: JSON.stringify({ is_approved: !ph.is_approved }) },
    adminStore.token
  )
  await eventStore.fetchPhotos()
}

async function deletePhoto(id: number) {
  await apiRequest(`/api/admin/photos/${id}`, { method: 'DELETE' }, adminStore.token)
  await eventStore.fetchPhotos()
}

async function handleLogout() {
  await adminStore.logout()
  router.push('/')
}

onMounted(async () => {
  if (!adminStore.isAuthenticated) {
    router.replace('/admin/login')
    return
  }
  try {
    await loadAll()
  } catch {
    await adminStore.logout()
    router.replace('/admin/login')
  }
})
</script>

<template>
  <div class="min-h-screen elok-grid-bg text-[#2B0942] p-4 sm:p-6 pb-16">
    <div class="max-w-6xl mx-auto space-y-5">
      <!-- Top Bar -->
      <div class="bg-white rounded-2xl border border-[#DCDFF2] p-4 flex flex-wrap items-center justify-between gap-3 shadow-xs">
        <div class="flex items-center gap-3">
          <div class="w-10 h-10 rounded-xl elok-purple-grad text-white flex items-center justify-center">
            <PhShieldCheck :size="22" weight="duotone" />
          </div>
          <div>
            <div class="text-[11px] font-extrabold tracking-wider uppercase text-[#911CCB]">ELOKHUB · MODE PANITIA</div>
            <h1 class="text-base sm:text-lg font-extrabold">Bento Control Dashboard</h1>
          </div>
        </div>

        <div class="flex flex-wrap items-center gap-2 text-xs">
          <RouterLink to="/wall" target="_blank" class="px-3 py-1.5 rounded-xl bg-[#F4F2FA] text-[#661190] font-bold flex items-center gap-1">
            <PhMonitorPlay :size="15" weight="duotone" /> Layar /wall
          </RouterLink>
          <RouterLink to="/stage-timer" target="_blank" class="px-3 py-1.5 rounded-xl bg-[#F4F2FA] text-[#661190] font-bold flex items-center gap-1">
            <PhTimer :size="15" weight="duotone" /> Layar Timer
          </RouterLink>
          <RouterLink to="/stage-quiz" target="_blank" class="px-3 py-1.5 rounded-xl bg-[#F4F2FA] text-[#661190] font-bold flex items-center gap-1">
            <PhTrophy :size="15" weight="duotone" /> Layar Quiz
          </RouterLink>
          <button @click="handleLogout" class="px-3 py-1.5 rounded-xl border border-[#DCDFF2] text-[#6B5B7B] font-bold flex items-center gap-1">
            <PhSignOut :size="15" weight="bold" /> Keluar
          </button>
        </div>
      </div>

      <div v-if="statusMsg" class="p-3 rounded-xl bg-emerald-50 border border-emerald-200 text-emerald-800 text-xs font-bold">
        {{ statusMsg }}
      </div>

      <!-- Bento Stats -->
      <div v-if="adminStore.dashboard" class="grid grid-cols-2 lg:grid-cols-4 gap-3">
        <div class="bg-white p-4 rounded-2xl border border-[#DCDFF2] shadow-xs">
          <div class="text-xs text-[#6B5B7B] font-semibold">Presensi Pagi</div>
          <div class="text-2xl font-extrabold text-[#661190] mt-1">
            {{ adminStore.dashboard.morning_count }} / {{ adminStore.dashboard.total_participants }}
          </div>
          <div class="text-[11px] text-[#6B5B7B] mt-1">
            Tim Elok: {{ adminStore.dashboard.tim_elok_count }} · Pendamping: {{ adminStore.dashboard.pendamping_count }}
          </div>
        </div>
        <div class="bg-white p-4 rounded-2xl border border-[#DCDFF2] shadow-xs">
          <div class="text-xs text-[#6B5B7B] font-semibold">Presensi Malam</div>
          <div class="text-2xl font-extrabold text-[#911CCB] mt-1">
            {{ adminStore.dashboard.night_count }} / {{ adminStore.dashboard.total_participants }}
          </div>
          <div class="text-[11px] text-[#6B5B7B] mt-1">Sesi aktif: {{ adminStore.dashboard.settings?.active_checkin_session }}</div>
        </div>
        <div class="bg-white p-4 rounded-2xl border border-[#DCDFF2] shadow-xs">
          <div class="text-xs text-[#6B5B7B] font-semibold">Kunci 17 Kamar</div>
          <div class="text-2xl font-extrabold text-[#661190] mt-1">
            {{ adminStore.dashboard.handed_rooms }} / {{ adminStore.dashboard.total_rooms }}
          </div>
          <div class="text-[11px] text-[#6B5B7B] mt-1">Dikembalikan: {{ adminStore.dashboard.returned_rooms }}</div>
        </div>
        <div class="bg-white p-4 rounded-2xl border border-[#DCDFF2] shadow-xs">
          <div class="text-xs text-[#6B5B7B] font-semibold">Foto Instan &amp; Materi</div>
          <div class="text-2xl font-extrabold text-[#661190] mt-1">
            {{ adminStore.dashboard.photos_count }} Foto
          </div>
          <div class="text-[11px] text-[#6B5B7B] mt-1">
            {{ adminStore.dashboard.materials_count }} Materi · {{ adminStore.dashboard.resolutions_count }} Resolusi
          </div>
        </div>
      </div>

      <!-- Navigation Tabs -->
      <div class="flex gap-2 overflow-x-auto whitespace-nowrap pb-1">
        <button
          v-for="t in ([
            { id: 'overview', label: 'Kontrol Live & 1-QR' },
            { id: 'attendance', label: 'Checklist LO & Peserta' },
            { id: 'rooms', label: 'Tracker 17 Kamar' },
            { id: 'timekeeper', label: 'Remote Timekeeper' },
            { id: 'quiz', label: 'Live Quiz Recall' },
            { id: 'materials', label: 'Materi, Video & Galeri' },
          ] as const)"
          :key="t.id"
          @click="activeTab = t.id"
          class="px-4 py-2.5 rounded-xl text-xs font-bold transition-all border"
          :class="activeTab === t.id ? 'elok-purple-grad text-white border-transparent shadow-xs' : 'bg-white text-[#6B5B7B] border-[#DCDFF2]'"
        >
          {{ t.label }}
        </button>
      </div>

      <!-- TAB 1: LIVE CONTROLS & 1-QR POSTER -->
      <div v-if="activeTab === 'overview' && adminStore.dashboard" class="grid grid-cols-1 lg:grid-cols-12 gap-4">
        <div class="lg:col-span-7 bg-white rounded-2xl border border-[#DCDFF2] p-5 space-y-4 text-xs">
          <h2 class="text-sm font-extrabold">Sakelar Hari-H &amp; Kerahasiaan</h2>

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
              <div class="font-bold">Pasangan Kamar (17.00)</div>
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

          <div class="flex items-center gap-2">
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
              <input v-model="announcementDraft" type="text" class="w-full p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
            </div>
            <div class="grid grid-cols-2 gap-2">
              <div>
                <label class="font-bold block mb-1">Nama Ruang Meeting</label>
                <input v-model="hallNameDraft" type="text" class="w-full p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
              </div>
              <div>
                <label class="font-bold block mb-1">Lantai Meeting</label>
                <input v-model="hallFloorDraft" type="text" class="w-full p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
              </div>
            </div>
            <button @click="saveQuickSettings" class="px-4 py-2.5 rounded-xl elok-purple-grad text-white font-bold">
              Simpan &amp; Siarkan Live
            </button>
          </div>
        </div>

        <!-- 1-QR Poster Card -->
        <div class="lg:col-span-5 bg-white rounded-2xl border border-[#DCDFF2] p-5 flex flex-col items-center text-center space-y-3">
          <div class="text-xs font-extrabold text-[#911CCB] flex items-center gap-1.5">
            <PhQrCode :size="18" weight="duotone" /> 1 QR PRESENSI UNTUK SEMUA
          </div>
          <img v-if="qrPosterDataUrl" :src="qrPosterDataUrl" class="w-48 h-48 rounded-2xl border border-[#DCDFF2] p-2" />
          <p class="text-xs text-[#6B5B7B]">
            Cetak atau tampilkan QR ini di meja registrasi. Peserta scan → klik namanya → langsung masuk &amp; tercatat hadir.
          </p>
          <a
            v-if="qrPosterDataUrl"
            :href="qrPosterDataUrl"
            download="QR_Presensi_Elok2027.png"
            class="px-4 py-2 rounded-xl elok-purple-grad text-white text-xs font-bold flex items-center gap-1.5"
          >
            <PhDownloadSimple :size="15" weight="duotone" /> Unduh Gambar QR
          </a>
        </div>
      </div>

      <!-- TAB 2: ATTENDANCE CHECKLIST -->
      <div v-if="activeTab === 'attendance'" class="bg-white rounded-2xl border border-[#DCDFF2] p-5 space-y-4 text-xs">
        <div class="flex flex-wrap items-center justify-between gap-3">
          <input
            v-model="searchParticipant"
            type="text"
            placeholder="Cari nama peserta atau divisi..."
            class="w-full sm:w-72 p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]"
          />
          <a
            :href="`/api/admin/attendance/export`"
            class="px-3.5 py-2 rounded-xl bg-[#F3E8FF] text-[#661190] font-bold flex items-center gap-1.5"
          >
            <PhDownloadSimple :size="16" weight="duotone" /> Export CSV Rekap
          </a>
        </div>

        <div class="overflow-x-auto">
          <table class="w-full text-left border-collapse">
            <thead>
              <tr class="border-b border-[#DCDFF2] text-[#6B5B7B]">
                <th class="py-2 pr-3">Nama &amp; Kategori</th>
                <th class="py-2 pr-3">Divisi &amp; Meja</th>
                <th class="py-2 pr-3">Urut Kamar</th>
                <th class="py-2 pr-3 text-center">Hadir Pagi</th>
                <th class="py-2 text-center">Hadir Malam</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="p in filteredParticipants" :key="p.id" class="border-b border-[#DCDFF2]/60">
                <td class="py-2.5 pr-3">
                  <div class="font-bold text-[#2B0942]">{{ p.full_name }}</div>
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
                  <button
                    @click="adminStore.toggleAttendance(p.id, 'MORNING', !p.morning_checked_in)"
                    class="px-3 py-1 rounded-lg font-bold"
                    :class="p.morning_checked_in ? 'bg-emerald-100 text-emerald-800' : 'bg-[#F4F2FA] text-[#6B5B7B]'"
                  >
                    {{ p.morning_checked_in ? 'Hadir' : 'Belum' }}
                  </button>
                </td>
                <td class="py-2.5 text-center">
                  <button
                    @click="adminStore.toggleAttendance(p.id, 'NIGHT', !p.night_checked_in)"
                    class="px-3 py-1 rounded-lg font-bold"
                    :class="p.night_checked_in ? 'bg-[#F3E8FF] text-[#661190]' : 'bg-[#F4F2FA] text-[#6B5B7B]'"
                  >
                    {{ p.night_checked_in ? 'Hadir' : 'Belum' }}
                  </button>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>

      <!-- TAB 3: TRACKER 17 KAMAR -->
      <div v-if="activeTab === 'rooms'" class="grid grid-cols-1 md:grid-cols-2 gap-3 text-xs">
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
            <select v-model="rm.picked_up_by_name" class="p-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]">
              <option value="">-- Pengambil Kunci --</option>
              <option v-for="o in rm.occupants" :key="o.id" :value="o.full_name">{{ o.full_name }}</option>
            </select>
          </div>

          <div class="flex gap-2">
            <button @click="saveRoom(rm, 'HANDED_OVER')" class="flex-1 py-2 rounded-xl bg-emerald-600 text-white font-bold">
              Serahkan Kunci (17.00)
            </button>
            <button @click="saveRoom(rm, 'RETURNED')" class="flex-1 py-2 rounded-xl bg-[#661190] text-white font-bold">
              Kembali (Check-Out)
            </button>
          </div>
        </div>
      </div>

      <!-- TAB 4: REMOTE TIMEKEEPER ADINDA -->
      <div v-if="activeTab === 'timekeeper'" class="grid grid-cols-1 lg:grid-cols-12 gap-4 text-xs">
        <div class="lg:col-span-5 bg-white rounded-2xl border border-[#DCDFF2] p-5 space-y-4">
          <h2 class="text-sm font-extrabold">Remote Control Adinda → /stage-timer</h2>
          <div class="grid grid-cols-3 gap-2">
            <button @click="adminStore.controlTimekeeper({ action: 'start' })" class="py-3 rounded-xl bg-emerald-600 text-white font-bold flex items-center justify-center gap-1">
              <PhPlay :size="16" weight="fill" /> Start
            </button>
            <button @click="adminStore.controlTimekeeper({ action: 'pause' })" class="py-3 rounded-xl bg-amber-500 text-white font-bold flex items-center justify-center gap-1">
              <PhPause :size="16" weight="fill" /> Pause
            </button>
            <button @click="adminStore.controlTimekeeper({ action: 'reset' })" class="py-3 rounded-xl bg-[#F4F2FA] text-[#2B0942] font-bold flex items-center justify-center gap-1">
              <PhArrowCounterClockwise :size="16" weight="bold" /> Reset
            </button>
          </div>
          <div class="grid grid-cols-3 gap-2">
            <button @click="adminStore.controlTimekeeper({ action: 'adjust_sec', delta_sec: -60 })" class="py-2 rounded-xl border border-[#DCDFF2] font-bold">-1 Menit</button>
            <button @click="adminStore.controlTimekeeper({ action: 'adjust_sec', delta_sec: 60 })" class="py-2 rounded-xl border border-[#DCDFF2] font-bold">+1 Menit</button>
            <button @click="adminStore.controlTimekeeper({ action: 'adjust_sec', delta_sec: 300 })" class="py-2 rounded-xl border border-[#DCDFF2] font-bold">+5 Menit</button>
          </div>
          <div class="space-y-2 pt-2 border-t border-[#DCDFF2]">
            <div class="font-bold">Flash Cue ke Pemateri:</div>
            <div class="flex flex-wrap gap-1.5">
              <button @click="adminStore.controlTimekeeper({ action: 'flash_cue', flash_cue_text: 'SISA 5 MENIT' })" class="px-2.5 py-1.5 rounded-lg bg-amber-100 text-amber-900 font-bold">Sisa 5 Menit</button>
              <button @click="adminStore.controlTimekeeper({ action: 'flash_cue', flash_cue_text: 'WAKTU HABIS — MOHON DIRANGKUM' })" class="px-2.5 py-1.5 rounded-lg bg-rose-100 text-rose-900 font-bold">Waktu Habis</button>
              <button @click="adminStore.controlTimekeeper({ action: 'flash_cue', flash_cue_text: '' })" class="px-2.5 py-1.5 rounded-lg bg-[#F4F2FA] font-bold">Bersihkan</button>
            </div>
            <div class="flex gap-2">
              <input v-model="customCue" type="text" placeholder="Pesan cue singkat..." class="flex-1 p-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
              <button @click="adminStore.controlTimekeeper({ action: 'flash_cue', flash_cue_text: customCue })" class="px-3 py-2 rounded-xl elok-purple-grad text-white font-bold">Kirim</button>
            </div>
          </div>
        </div>

        <div class="lg:col-span-7 bg-white rounded-2xl border border-[#DCDFF2] p-5 space-y-2 max-h-[520px] overflow-y-auto">
          <h2 class="text-sm font-extrabold mb-2">Pilih Sesi dari Detail Durasi (40 Baris)</h2>
          <div
            v-for="r in adminStore.rundown"
            :key="r.id"
            class="p-2.5 rounded-xl border flex items-center justify-between gap-2"
            :class="r.is_active ? 'bg-[#F3E8FF] border-[#911CCB]' : 'border-[#DCDFF2]'"
          >
            <div class="min-w-0">
              <div class="font-bold truncate">{{ r.start_time }} · {{ r.title }}</div>
              <div class="text-[11px] text-[#6B5B7B]">{{ r.duration_mins }} menit · {{ r.is_public ? 'Publik' : 'Khusus Panitia' }}</div>
            </div>
            <button @click="selectRundownForTimer(r)" class="px-3 py-1.5 rounded-xl elok-purple-grad text-white font-bold shrink-0">
              Muat ke Timer
            </button>
          </div>
        </div>
      </div>

      <!-- TAB 5: LIVE QUIZ CONTROLLER -->
      <div v-if="activeTab === 'quiz'" class="grid grid-cols-1 lg:grid-cols-12 gap-4 text-xs">
        <div class="lg:col-span-7 bg-white rounded-2xl border border-[#DCDFF2] p-5 space-y-3">
          <div class="flex items-center justify-between">
            <h2 class="text-sm font-extrabold">Bank Soal &amp; Kontrol Panggung</h2>
            <div class="flex gap-2">
              <button @click="adminStore.controlQuiz('show_leaderboard')" class="px-3 py-1.5 rounded-xl bg-[#F5CB5C] text-[#2B0942] font-bold">Tampil Klasemen</button>
              <button @click="adminStore.controlQuiz('reset_quiz')" class="px-3 py-1.5 rounded-xl bg-rose-100 text-rose-800 font-bold">Reset Skor</button>
            </div>
          </div>
          <div v-for="q in adminStore.quizQuestions" :key="q.id" class="p-3.5 rounded-2xl bg-[#F4F2FA] space-y-2">
            <div class="font-bold text-sm">{{ q.sort_order }}. {{ q.question_text }}</div>
            <div class="text-[#6B5B7B]">Kunci: <strong>{{ q.correct_option }}</strong> · {{ q.time_limit_sec }} detik</div>
            <div class="flex gap-2">
              <button @click="adminStore.controlQuiz('open_question', q.id)" class="px-3 py-1.5 rounded-xl elok-purple-grad text-white font-bold">Buka Soal</button>
              <button @click="adminStore.controlQuiz('reveal_answer', q.id)" class="px-3 py-1.5 rounded-xl bg-emerald-600 text-white font-bold">Buka Jawaban</button>
            </div>
          </div>
        </div>

        <div class="lg:col-span-5 bg-white rounded-2xl border border-[#DCDFF2] p-5 space-y-2.5">
          <h2 class="text-sm font-extrabold">Tambah Soal Quiz Recall</h2>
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

      <!-- TAB 6: MATERIALS UPLOAD & PHOTO MODERATION -->
      <div v-if="activeTab === 'materials'" class="grid grid-cols-1 lg:grid-cols-12 gap-4 text-xs">
        <div class="lg:col-span-6 bg-white rounded-2xl border border-[#DCDFF2] p-5 space-y-3">
          <h2 class="text-sm font-extrabold flex items-center gap-2">
            <PhFolderOpen :size="18" weight="duotone" class="text-[#911CCB]" />
            Import Materi, Bahan, PPT, atau Video (Tanpa Database)
          </h2>
          <input v-model="matTitle" placeholder="Judul materi / file" class="w-full p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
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

          <div class="pt-3 border-t border-[#DCDFF2] space-y-2">
            <div v-for="m in adminStore.materials" :key="m.id" class="p-2.5 rounded-xl bg-[#F4F2FA] flex items-center justify-between gap-2">
              <div class="min-w-0">
                <div class="font-bold truncate">{{ m.title }}</div>
                <div class="text-[11px] text-[#6B5B7B]">{{ m.category }} · {{ m.is_public ? 'Publik' : 'Khusus Panitia' }}</div>
              </div>
              <button @click="deleteMaterial(m.id)" class="p-1.5 rounded-lg text-rose-600 hover:bg-rose-50">
                <PhTrash :size="16" weight="duotone" />
              </button>
            </div>
          </div>
        </div>

        <div class="lg:col-span-6 bg-white rounded-2xl border border-[#DCDFF2] p-5 space-y-3">
          <h2 class="text-sm font-extrabold">Moderasi Foto Instan &amp; /wall ({{ eventStore.photos.length }})</h2>
          <div class="grid grid-cols-3 gap-2 max-h-[460px] overflow-y-auto">
            <div v-for="ph in eventStore.photos" :key="ph.id" class="rounded-xl border border-[#DCDFF2] overflow-hidden">
              <img :src="ph.url" class="w-full aspect-square object-cover" />
              <div class="p-1.5 flex items-center justify-between bg-[#F4F2FA]">
                <button @click="togglePhotoApprove(ph)" class="p-1 rounded text-[#661190]" title="Toggle Tampil">
                  <PhEye v-if="ph.is_approved" :size="15" weight="duotone" />
                  <PhEyeSlash v-else :size="15" weight="duotone" />
                </button>
                <button @click="deletePhoto(ph.id)" class="p-1 rounded text-rose-600" title="Hapus">
                  <PhTrash :size="15" weight="duotone" />
                </button>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>
