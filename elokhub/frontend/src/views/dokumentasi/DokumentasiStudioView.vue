<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useRouter } from 'vue-router'
import { useAdminStore } from '../../stores/admin'
import { useEventStore } from '../../stores/event'
import {
  PhAperture,
  PhArchive,
  PhArrowSquareOut,
  PhArrowsClockwise,
  PhCalendarCheck,
  PhCamera,
  PhCheckCircle,
  PhCircle,
  PhCloudArrowUp,
  PhDownloadSimple,
  PhEye,
  PhEyeSlash,
  PhFlame,
  PhHeart,
  PhImages,
  PhMagnifyingGlass,
  PhMonitorPlay,
  PhPencilSimple,
  PhPlus,
  PhQuotes,
  PhSignOut,
  PhSlidersHorizontal,
  PhSparkle,
  PhStar,
  PhTelevisionSimple,
  PhThumbsUp,
  PhTrash,
  PhTrophy,
  PhWarning,
  PhX,
} from '@phosphor-icons/vue'

const router = useRouter()
const adminStore = useAdminStore()
const eventStore = useEventStore()

type DocTab = 'gallery' | 'top' | 'resolutions' | 'checklist'
const activeTab = ref<DocTab>('gallery')

const PHOTO_CATEGORIES = [
  'Pembukaan',
  'Evaluasi & Launching',
  'Wisuda LDP',
  'Awarding & Malam',
  'Free-Q-Me Time',
  'Dokumentasi Panitia',
  'Instan Momen',
]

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

// Batch Upload State
const pendingFiles = ref<File[]>([])
const uploadCategory = ref('Pembukaan')
const uploadUploader = ref('FG Andra')
const uploadCaption = ref('')
const uploadFeatured = ref(true)
const uploadingBatch = ref(false)
const fileInputRef = ref<HTMLInputElement | null>(null)

// Settings / Google Drive Link & Live Photo Wall Studio Config
const gdriveUrlDraft = ref('')
const savingDrive = ref(false)
const wallConfigDraft = ref({
  wall_source_mode: 'ALL',
  wall_animation_style: 'MORPH_ZOOM',
  wall_interval_sec: '6',
  wall_grid_limit: '8',
  allow_audience_wall_spotlight: 'true',
})
const savingWallConfig = ref(false)

function syncDriveDraft() {
  const s = adminStore.dashboard?.settings || {}
  gdriveUrlDraft.value = s.gdrive_documentation_url || ''
  wallConfigDraft.value = {
    wall_source_mode: s.wall_source_mode || 'ALL',
    wall_animation_style: s.wall_animation_style || 'MORPH_ZOOM',
    wall_interval_sec: s.wall_interval_sec || '6',
    wall_grid_limit: s.wall_grid_limit || '8',
    allow_audience_wall_spotlight: s.allow_audience_wall_spotlight || 'true',
  }
}

async function saveWallConfig() {
  savingWallConfig.value = true
  try {
    await adminStore.updateSettings({ ...wallConfigDraft.value })
    notify('Pengaturan animasi & sumber Live Photo Wall (/wall) disimpan!')
  } catch (e: any) {
    notify(e.message || 'Gagal menyimpan pengaturan Photo Wall', true)
  } finally {
    savingWallConfig.value = false
  }
}

async function triggerAdminSpotlight(ph: any) {
  try {
    await adminStore.spotlightPhotoAdmin(ph.id)
    notify(`Foto "${ph.uploader_name}" ditayangkan Spotlight ke /wall!`)
  } catch (e: any) {
    notify(e.message || 'Gagal menayangkan spotlight', true)
  }
}

// Gallery Filter & Edit
const sourceFilter = ref<'ALL' | 'OFFICIAL_FG' | 'INSTAN_CAMERA' | 'FEATURED' | 'HIDDEN'>('ALL')
const catFilter = ref('ALL')
const searchPhoto = ref('')
const editingPhoto = ref<any>(null)

// Checklist Momen Dokumentasi (from acaraChecklists category === 'Dokumentasi & Foto')
const showNewCheckModal = ref(false)
const newCheckForm = ref({
  id: 0,
  category: 'Dokumentasi & Foto',
  title: '',
  pic_name: 'FG Andra',
  due_date: '2 Jan 2027',
  notes: '',
})

function openNewDocCheck() {
  newCheckForm.value = {
    id: 0,
    category: 'Dokumentasi & Foto',
    title: '',
    pic_name: 'FG Andra',
    due_date: '2 Jan 2027',
    notes: '',
  }
  showNewCheckModal.value = true
}

function openEditDocCheck(it: any) {
  newCheckForm.value = {
    id: it.id,
    category: it.category || 'Dokumentasi & Foto',
    title: it.title || '',
    pic_name: it.pic_name || 'FG Andra',
    due_date: it.due_date || '',
    notes: it.notes || '',
  }
  showNewCheckModal.value = true
}

async function deleteDocCheck(it: any) {
  if (!window.confirm(`Hapus target momen "${it.title}"?`)) return
  try {
    await adminStore.deleteAcaraChecklist(it.id)
    notify('Target momen dokumentasi dihapus')
  } catch (e: any) {
    notify(e.message || 'Gagal menghapus target momen', true)
  }
}

// Resolutions Search
const searchResolution = ref('')

// Stats
function photoTotalReactions(ph: any): number {
  const r = ph.reactions || {}
  return (r.FIRE || 0) + (r.HEART || 0) + (r.CLAP || 0) + (r.SPARKLE || 0)
}

const stats = computed(() => {
  const list = adminStore.adminPhotos
  const official = list.filter((p) => p.source_type === 'OFFICIAL_FG').length
  const instan = list.filter((p) => p.source_type === 'INSTAN_CAMERA').length
  const featured = list.filter((p) => p.is_featured).length
  const hidden = list.filter((p) => !p.is_approved).length
  const totalReactions = list.reduce((sum, p) => sum + photoTotalReactions(p), 0)
  return { total: list.length, official, instan, featured, hidden, totalReactions }
})

const filteredPhotos = computed(() => {
  const q = searchPhoto.value.trim().toLowerCase()
  return adminStore.adminPhotos.filter((p) => {
    if (sourceFilter.value === 'OFFICIAL_FG' && p.source_type !== 'OFFICIAL_FG') return false
    if (sourceFilter.value === 'INSTAN_CAMERA' && p.source_type !== 'INSTAN_CAMERA') return false
    if (sourceFilter.value === 'FEATURED' && !p.is_featured) return false
    if (sourceFilter.value === 'HIDDEN' && p.is_approved) return false
    if (catFilter.value !== 'ALL' && p.category !== catFilter.value) return false
    if (q) {
      const hay = `${p.caption || ''} ${p.uploader_name || ''} ${p.category || ''}`.toLowerCase()
      if (!hay.includes(q)) return false
    }
    return true
  })
})

const topPhotos = computed(() => {
  return [...adminStore.adminPhotos]
    .sort((a, b) => photoTotalReactions(b) - photoTotalReactions(a) || b.id - a.id)
    .slice(0, 12)
})

const docChecklists = computed(() => {
  return adminStore.acaraChecklists.filter((c) => c.category === 'Dokumentasi & Foto')
})
const docChecklistDone = computed(() => docChecklists.value.filter((c) => c.is_done).length)

const filteredResolutions = computed(() => {
  const q = searchResolution.value.trim().toLowerCase()
  return adminStore.resolutions.filter((r) => {
    if (!q) return true
    return (
      r.participant_name?.toLowerCase().includes(q) ||
      r.division?.toLowerCase().includes(q) ||
      r.content?.toLowerCase().includes(q)
    )
  })
})

// Actions
function onFilesSelected(e: Event) {
  const list = (e.target as HTMLInputElement).files
  if (!list) return
  pendingFiles.value = Array.from(list)
}

function clearPendingFiles() {
  pendingFiles.value = []
  if (fileInputRef.value) fileInputRef.value.value = ''
}

async function handleBatchUpload() {
  if (pendingFiles.value.length === 0) {
    notify('Pilih minimal 1 file foto untuk diunggah!', true)
    return
  }
  uploadingBatch.value = true
  try {
    const res = await adminStore.batchUploadPhotos(pendingFiles.value, {
      category: uploadCategory.value,
      caption: uploadCaption.value,
      uploader_name: uploadUploader.value,
      is_featured: uploadFeatured.value,
    })
    clearPendingFiles()
    uploadCaption.value = ''
    notify(`${res.uploaded} foto berhasil diunggah ke Galeri & Photo Wall!`)
  } catch (e: any) {
    notify(e.message || 'Gagal mengunggah batch foto', true)
  } finally {
    uploadingBatch.value = false
  }
}

async function toggleApproved(ph: any) {
  try {
    await adminStore.updatePhotoMeta(ph.id, { is_approved: !ph.is_approved })
    notify(ph.is_approved ? 'Foto disembunyikan dari publik' : 'Foto ditayangkan kembali')
  } catch (e: any) {
    notify(e.message || 'Gagal mengubah visibilitas foto', true)
  }
}

async function toggleFeatured(ph: any) {
  try {
    await adminStore.updatePhotoMeta(ph.id, { is_featured: !ph.is_featured })
    notify(ph.is_featured ? 'Sorotan foto dilepas' : 'Foto disorot utama di Photo Wall!')
  } catch (e: any) {
    notify(e.message || 'Gagal mengubah status sorotan', true)
  }
}

function openEditPhoto(ph: any) {
  editingPhoto.value = { ...ph }
}

async function savePhotoEdit() {
  if (!editingPhoto.value) return
  try {
    await adminStore.updatePhotoMeta(editingPhoto.value.id, {
      caption: editingPhoto.value.caption,
      category: editingPhoto.value.category,
      uploader_name: editingPhoto.value.uploader_name,
      is_approved: editingPhoto.value.is_approved,
      is_featured: editingPhoto.value.is_featured,
    })
    editingPhoto.value = null
    notify('Metadata foto diperbarui')
  } catch (e: any) {
    notify(e.message || 'Gagal menyimpan perubahan foto', true)
  }
}

async function removePhoto(ph: any) {
  if (!confirm(`Hapus permanen foto oleh ${ph.uploader_name}?`)) return
  try {
    await adminStore.deletePhotoAdmin(ph.id)
    notify('Foto dihapus permanen')
  } catch (e: any) {
    notify(e.message || 'Gagal menghapus foto', true)
  }
}

async function toggleParticipantUpload() {
  try {
    const cur = adminStore.dashboard?.settings?.allow_participant_photo_upload || 'true'
    const next = cur === 'true' ? 'false' : 'true'
    await adminStore.updateSettings({ allow_participant_photo_upload: next })
    notify(`Upload foto Instan peserta: ${next === 'true' ? 'DIIZINKAN' : 'DITUTUP'}`)
  } catch (e: any) {
    notify(e.message || 'Gagal mengubah izin unggah peserta', true)
  }
}

async function showWallOnStage() {
  try {
    await adminStore.controlStage({ mode: 'PHOTO_WALL' })
    notify('Layar /stage dialihkan ke Live Photo Wall!')
  } catch (e: any) {
    notify(e.message || 'Gagal memindahkan layar proyektor', true)
  }
}

async function saveDriveUrl() {
  savingDrive.value = true
  try {
    await adminStore.updateSettings({ gdrive_documentation_url: gdriveUrlDraft.value.trim() })
    notify('Tautan Google Drive Dokumentasi Utama disimpan!')
  } catch (e: any) {
    notify(e.message || 'Gagal menyimpan tautan Drive', true)
  } finally {
    savingDrive.value = false
  }
}

async function downloadZipArchive(onlyApproved = false) {
  try {
    const params = new URLSearchParams()
    if (catFilter.value !== 'ALL') params.set('category', catFilter.value)
    if (onlyApproved) params.set('only_approved', 'true')
    const url = `/api/admin/photos/export.zip?${params.toString()}`
    const res = await fetch(url, { headers: { Authorization: `Bearer ${adminStore.token}` } })
    if (!res.ok) {
      const errData = await res.json().catch(() => null)
      throw new Error(errData?.message || 'Belum ada foto siap ekspor')
    }
    const blob = await res.blob()
    const objUrl = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = objUrl
    a.download = 'dokumentasi_elok2027_xpansion.zip'
    document.body.appendChild(a)
    a.click()
    a.remove()
    URL.revokeObjectURL(objUrl)
    notify('Arsip foto .zip berhasil diunduh!')
  } catch (e: any) {
    notify(e.message || 'Gagal mengunduh arsip ZIP', true)
  }
}

async function toggleResWall(r: any) {
  try {
    await adminStore.toggleResolutionWall(r.id)
    notify(r.show_on_wall ? 'Resolusi disembunyikan dari Wall' : 'Resolusi ditampilkan ke Wall')
  } catch (e: any) {
    notify(e.message || 'Gagal mengubah status resolusi', true)
  }
}

async function removeRes(r: any) {
  if (!confirm(`Hapus resolusi dari ${r.participant_name}?`)) return
  try {
    await adminStore.deleteResolution(r.id)
    notify('Resolusi dihapus')
  } catch (e: any) {
    notify(e.message || 'Gagal menghapus resolusi', true)
  }
}

async function toggleDocChecklist(it: any) {
  try {
    await adminStore.toggleAcaraChecklist(it.id, !it.is_done)
    notify(`${it.is_done ? 'Dibuka ulang' : 'Selesai'}: ${it.title}`)
  } catch (e: any) {
    notify(e.message || 'Gagal memperbarui target momen', true)
  }
}

async function submitNewDocCheck() {
  if (!newCheckForm.value.title.trim()) {
    notify('Judul momen dokumentasi wajib diisi', true)
    return
  }
  try {
    const isEdit = newCheckForm.value.id > 0
    await adminStore.saveAcaraChecklist(newCheckForm.value)
    newCheckForm.value.id = 0
    newCheckForm.value.title = ''
    newCheckForm.value.notes = ''
    showNewCheckModal.value = false
    notify(isEdit ? 'Target momen dokumentasi diperbarui' : 'Target momen dokumentasi ditambahkan')
  } catch (e: any) {
    notify(e.message || 'Gagal menyimpan momen dokumentasi', true)
  }
}

async function refreshAllDoc() {
  await Promise.all([
    adminStore.fetchDashboard(),
    adminStore.fetchAdminPhotos(),
    adminStore.fetchResolutions(),
    adminStore.fetchAcaraChecklists(),
    eventStore.fetchEventInfo(),
  ])
  syncDriveDraft()
}

async function handleUnauthorized() {
  await adminStore.logout()
  router.replace('/admin/login?redirect=/dokumentasi')
}

async function handleLogout() {
  await adminStore.logout()
  router.push('/')
}

onMounted(async () => {
  if (!adminStore.isAuthenticated) {
    router.replace('/admin/login?redirect=/dokumentasi')
    return
  }
  window.addEventListener('elokhub:unauthorized', handleUnauthorized)
  try {
    await refreshAllDoc()
    eventStore.connectSSE({
      onWallUpdated: () => {
        adminStore.fetchAdminPhotos()
        adminStore.fetchResolutions()
        adminStore.fetchDashboard()
      },
      onSettingsUpdated: () => {
        adminStore.fetchDashboard().then(syncDriveDraft)
      },
      onAcaraChecklistUpdated: () => {
        adminStore.fetchAcaraChecklists()
      },
    })
  } catch (e: any) {
    notify(e?.message || 'Sebagian data dokumentasi gagal dimuat', true)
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
      <!-- Top Studio Header -->
      <header class="bg-white rounded-3xl border border-[#DCDFF2] p-4 sm:p-5 shadow-xs space-y-3">
        <div class="flex flex-wrap items-center justify-between gap-3">
          <div class="flex items-center gap-3 min-w-0">
            <div class="w-11 h-11 rounded-2xl elok-purple-grad text-white flex items-center justify-center shrink-0 shadow-sm">
              <PhCamera weight="duotone" class="w-5 h-5" />
            </div>
            <div class="min-w-0">
              <div class="text-[11px] font-extrabold tracking-wider uppercase text-[#911CCB]">
                TIM DOKUMENTASI &amp; PUBLIKASI · FG ANDRA &amp; ADINDA
              </div>
              <h1 class="text-base sm:text-xl font-extrabold truncate">Dokumentasi Studio</h1>
            </div>
          </div>

          <div class="flex flex-wrap items-center gap-2">
            <button
              @click="refreshAllDoc()"
              class="px-3 py-2 rounded-xl border border-[#DCDFF2] bg-white hover:bg-[#F4F2FA] text-[#661190] text-xs font-bold flex items-center gap-1.5"
            >
              <PhArrowsClockwise weight="bold" class="w-3.5 h-3.5" /> Sync
            </button>
            <RouterLink
              to="/acara"
              class="px-3 py-2 rounded-xl bg-[#F4F2FA] hover:bg-[#E9D5FF]/60 text-[#661190] text-xs font-bold flex items-center gap-1.5"
            >
              <PhCalendarCheck weight="duotone" class="w-4 h-4" /> Acara Studio
            </RouterLink>
            <RouterLink
              to="/operator"
              class="px-3 py-2 rounded-xl bg-[#F4F2FA] hover:bg-[#E9D5FF]/60 text-[#661190] text-xs font-bold flex items-center gap-1.5"
            >
              <PhMonitorPlay weight="duotone" class="w-4 h-4" /> Operator Studio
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

        <!-- Quick Live Photo Wall & Archive Action Bar -->
        <div class="pt-3 border-t border-[#DCDFF2]/70 flex flex-wrap items-center justify-between gap-2 text-xs">
          <div class="flex flex-wrap items-center gap-2">
            <RouterLink
              to="/wall"
              target="_blank"
              class="px-3.5 py-2 rounded-xl elok-purple-grad text-white font-bold flex items-center gap-1.5 shadow-xs"
            >
              <PhAperture weight="duotone" class="w-4 h-4" /> Buka Live Photo Wall
            </RouterLink>
            <button
              @click="showWallOnStage"
              class="px-3.5 py-2 rounded-xl bg-[#F3E8FF] hover:bg-[#E9D5FF] text-[#661190] font-bold flex items-center gap-1.5"
            >
              <PhMonitorPlay weight="duotone" class="w-4 h-4" /> Tayangkan Wall ke /stage
            </button>
            <button
              v-if="adminStore.dashboard"
              @click="toggleParticipantUpload"
              class="px-3.5 py-2 rounded-xl border font-bold transition-all"
              :class="
                (adminStore.dashboard.settings.allow_participant_photo_upload || 'true') === 'true'
                  ? 'bg-emerald-50 border-emerald-300 text-emerald-800'
                  : 'bg-rose-50 border-rose-300 text-rose-800'
              "
            >
              Instan Peserta:
              {{ (adminStore.dashboard.settings.allow_participant_photo_upload || 'true') === 'true' ? 'DIIZINKAN' : 'DITUTUP' }}
            </button>
            <button
              @click="downloadZipArchive(false)"
              class="px-3.5 py-2 rounded-xl bg-[#2B0942] text-[#FDE68A] font-bold flex items-center gap-1.5"
            >
              <PhArchive weight="duotone" class="w-4 h-4" /> Unduh Semua Foto (.zip)
            </button>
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

      <!-- 4 Bento KPI Strip -->
      <section class="grid grid-cols-2 lg:grid-cols-4 gap-3 text-xs">
        <button
          @click="activeTab = 'gallery'; sourceFilter = 'ALL'"
          class="bg-white p-4 rounded-2xl border border-[#DCDFF2] hover:border-[#911CCB] text-left shadow-xs space-y-1 transition-all"
        >
          <div class="flex items-center justify-between text-[#6B5B7B] font-semibold">
            <span>Total Koleksi Foto</span>
            <PhImages weight="duotone" class="w-4 h-4 text-[#661190]" />
          </div>
          <div class="text-2xl font-black text-[#661190] tabular-nums">{{ stats.total }} Foto</div>
          <div class="text-[11px] text-[#6B5B7B]">
            Resmi FG: <b>{{ stats.official }}</b> · Instan Peserta: <b>{{ stats.instan }}</b>
          </div>
        </button>

        <button
          @click="activeTab = 'gallery'; sourceFilter = 'FEATURED'"
          class="bg-white p-4 rounded-2xl border border-[#DCDFF2] hover:border-[#911CCB] text-left shadow-xs space-y-1 transition-all"
        >
          <div class="flex items-center justify-between text-[#6B5B7B] font-semibold">
            <span>Sorotan &amp; Moderasi</span>
            <PhStar weight="duotone" class="w-4 h-4 text-amber-500" />
          </div>
          <div class="text-2xl font-black text-amber-600 tabular-nums">{{ stats.featured }} Sorotan</div>
          <div class="text-[11px] text-[#6B5B7B]">
            Disembunyikan: <b>{{ stats.hidden }} foto</b>
          </div>
        </button>

        <button
          @click="activeTab = 'top'"
          class="bg-white p-4 rounded-2xl border border-[#DCDFF2] hover:border-[#911CCB] text-left shadow-xs space-y-1 transition-all"
        >
          <div class="flex items-center justify-between text-[#6B5B7B] font-semibold">
            <span>Apresiasi Peserta</span>
            <PhTrophy weight="duotone" class="w-4 h-4 text-[#911CCB]" />
          </div>
          <div class="text-2xl font-black text-[#911CCB] tabular-nums">{{ stats.totalReactions }} Reaksi</div>
          <div class="text-[11px] text-[#6B5B7B]">Lihat peringkat foto terfavorit</div>
        </button>

        <button
          @click="activeTab = 'checklist'"
          class="bg-white p-4 rounded-2xl border border-[#DCDFF2] hover:border-[#911CCB] text-left shadow-xs space-y-1 transition-all"
        >
          <div class="flex items-center justify-between text-[#6B5B7B] font-semibold">
            <span>Momen Wajib &amp; Resolusi</span>
            <PhSparkle weight="duotone" class="w-4 h-4 text-[#661190]" />
          </div>
          <div class="text-2xl font-black text-[#661190] tabular-nums">
            {{ docChecklistDone }}/{{ docChecklists.length }}
          </div>
          <div class="text-[11px] text-[#6B5B7B]">
            {{ adminStore.resolutions.length }} Resolusi 2027 siap di Wall
          </div>
        </button>
      </section>

      <!-- Workspace Tabs -->
      <nav class="bg-white rounded-2xl border border-[#DCDFF2] p-2 shadow-xs grid grid-cols-1 sm:grid-cols-2 lg:flex lg:flex-wrap gap-2">
        <button
          @click="activeTab = 'gallery'"
          class="px-4 py-2.5 rounded-xl text-xs font-extrabold flex items-center justify-center sm:justify-start gap-2 transition-all shrink-0"
          :class="activeTab === 'gallery' ? 'elok-purple-grad text-white shadow-sm' : 'text-[#6B5B7B] hover:bg-[#F4F2FA]'"
        >
          <PhCloudArrowUp weight="duotone" class="w-4 h-4 shrink-0" /> Batch Upload &amp; Moderasi Galeri
        </button>
        <button
          @click="activeTab = 'top'"
          class="px-4 py-2.5 rounded-xl text-xs font-extrabold flex items-center justify-center sm:justify-start gap-2 transition-all shrink-0"
          :class="activeTab === 'top' ? 'elok-purple-grad text-white shadow-sm' : 'text-[#6B5B7B] hover:bg-[#F4F2FA]'"
        >
          <PhTrophy weight="duotone" class="w-4 h-4 shrink-0" /> Rekap Foto Terfavorit
        </button>
        <button
          @click="activeTab = 'resolutions'"
          class="px-4 py-2.5 rounded-xl text-xs font-extrabold flex items-center justify-center sm:justify-start gap-2 transition-all shrink-0"
          :class="activeTab === 'resolutions' ? 'elok-purple-grad text-white shadow-sm' : 'text-[#6B5B7B] hover:bg-[#F4F2FA]'"
        >
          <PhQuotes weight="duotone" class="w-4 h-4 shrink-0" /> Moderasi Resolusi 2027 ({{ adminStore.resolutions.length }})
        </button>
        <button
          @click="activeTab = 'checklist'"
          class="px-4 py-2.5 rounded-xl text-xs font-extrabold flex items-center justify-center sm:justify-start gap-2 transition-all shrink-0"
          :class="activeTab === 'checklist' ? 'elok-purple-grad text-white shadow-sm' : 'text-[#6B5B7B] hover:bg-[#F4F2FA]'"
        >
          <PhCheckCircle weight="duotone" class="w-4 h-4 shrink-0" /> Target Momen &amp; Live Report ({{ docChecklistDone }}/{{ docChecklists.length }})
        </button>
      </nav>

      <!-- ================= TAB 1: BATCH UPLOAD & FULL GALLERY MODERATION ================= -->
      <Transition name="elok-tab" mode="out-in">
      <div v-if="activeTab === 'gallery'" key="doc-gallery" class="grid grid-cols-1 lg:grid-cols-12 gap-4 text-xs">
        <!-- Left Rail: Multi-Upload FG Andra & Google Drive Utama -->
        <div class="lg:col-span-4 space-y-4">
          <div class="bg-white rounded-3xl border border-[#DCDFF2] p-5 space-y-3 shadow-xs">
            <h2 class="text-sm font-extrabold flex items-center gap-2">
              <PhCamera weight="duotone" class="w-4 h-4 text-[#911CCB]" />
              Batch Upload Foto Resmi (FG Andra / Panitia)
            </h2>
            <p class="text-[11px] text-[#6B5B7B]">
              Pilih banyak foto sekaligus dari kamera/laptop untuk langsung tampil di Galeri Peserta, Photobooth &amp; Photo Wall.
            </p>

            <label class="block p-4 rounded-2xl border-2 border-dashed border-[#DCDFF2] hover:border-[#911CCB] bg-[#F4F2FA]/70 text-center cursor-pointer transition-all space-y-1.5">
              <PhCloudArrowUp weight="duotone" class="w-6 h-6 text-[#661190] mx-auto" />
              <div class="font-extrabold text-[#2B0942]">
                {{ pendingFiles.length ? `${pendingFiles.length} foto dipilih siap unggah` : 'Pilih Banyak Foto (JPG / PNG / WebP)' }}
              </div>
              <div class="text-[11px] text-[#6B5B7B]">Maks. 12 MB per foto · Bisa langsung 10–50 foto</div>
              <input
                ref="fileInputRef"
                type="file"
                accept="image/jpeg,image/png,image/webp"
                multiple
                class="hidden"
                @change="onFilesSelected"
              />
            </label>

            <div v-if="pendingFiles.length" class="flex items-center justify-between px-3 py-2 rounded-xl bg-[#F3E8FF] text-[#661190] font-bold">
              <span class="truncate">{{ pendingFiles.map((f) => f.name).slice(0, 2).join(', ') }}<span v-if="pendingFiles.length > 2"> +{{ pendingFiles.length - 2 }} lainnya</span></span>
              <button @click="clearPendingFiles" class="text-rose-600 shrink-0 ml-2">Batal</button>
            </div>

            <div class="grid grid-cols-2 gap-2">
              <div>
                <label class="font-bold text-[11px] text-[#6B5B7B] block mb-1">Kategori Sesi</label>
                <select v-model="uploadCategory" class="w-full p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2] font-semibold">
                  <option v-for="c in PHOTO_CATEGORIES" :key="c" :value="c">{{ c }}</option>
                </select>
              </div>
              <div>
                <label class="font-bold text-[11px] text-[#6B5B7B] block mb-1">Fotografer / Pengunggah</label>
                <input v-model="uploadUploader" type="text" placeholder="FG Andra" class="w-full p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
              </div>
            </div>

            <div>
              <label class="font-bold text-[11px] text-[#6B5B7B] block mb-1">Caption Batch (Opsional)</label>
              <input
                v-model="uploadCaption"
                type="text"
                placeholder="Mis. Prosesi Wisuda LDP Batch 1..."
                class="w-full p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]"
              />
            </div>

            <label class="flex items-center gap-2 font-bold text-[#2B0942]">
              <input v-model="uploadFeatured" type="checkbox" class="accent-[#661190]" />
              Langsung sorot utama di Live Photo Wall (/wall)
            </label>

            <button
              @click="handleBatchUpload"
              :disabled="uploadingBatch || pendingFiles.length === 0"
              class="w-full py-3 rounded-xl elok-purple-grad text-white font-bold shadow-sm disabled:opacity-50"
            >
              {{ uploadingBatch ? 'Mengunggah Foto...' : `Unggah ${pendingFiles.length || ''} Foto ke Galeri` }}
            </button>
          </div>

          <!-- Pengaturan Live Photo Wall (/wall & /stage) -->
          <div class="bg-white rounded-3xl border border-[#DCDFF2] p-5 space-y-3 shadow-xs">
            <h2 class="text-sm font-extrabold flex items-center gap-2">
              <PhTelevisionSimple weight="duotone" class="w-4 h-4 text-[#911CCB]" /> Pengaturan Live Photo Wall (/wall)
            </h2>
            <div class="grid grid-cols-2 gap-2">
              <div>
                <label class="font-bold text-[11px] text-[#6B5B7B] block mb-1">Sumber Foto Wall</label>
                <select v-model="wallConfigDraft.wall_source_mode" class="w-full p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2] font-semibold">
                  <option value="ALL">Semua Foto (FG + Instan)</option>
                  <option value="FEATURED">Khusus Sorotan (Bintang)</option>
                  <option value="OFFICIAL_FG">Khusus Foto Resmi FG</option>
                </select>
              </div>
              <div>
                <label class="font-bold text-[11px] text-[#6B5B7B] block mb-1">Animasi Masuk Kartu</label>
                <select v-model="wallConfigDraft.wall_animation_style" class="w-full p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2] font-semibold">
                  <option value="MORPH_ZOOM">Grand Morph Zoom</option>
                  <option value="PARALLAX_GLIDE">Parallax Glide</option>
                  <option value="POLAROID_DROP">Polaroid Scatter</option>
                  <option value="CASCADE_RISE">Cascade Rise</option>
                </select>
              </div>
              <div>
                <label class="font-bold text-[11px] text-[#6B5B7B] block mb-1">Rotasi Slide</label>
                <select v-model="wallConfigDraft.wall_interval_sec" class="w-full p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2] font-semibold">
                  <option value="4">Setiap 4 Detik</option>
                  <option value="6">Setiap 6 Detik</option>
                  <option value="8">Setiap 8 Detik</option>
                  <option value="12">Setiap 12 Detik</option>
                </select>
              </div>
              <div>
                <label class="font-bold text-[11px] text-[#6B5B7B] block mb-1">Foto per Layar</label>
                <select v-model="wallConfigDraft.wall_grid_limit" class="w-full p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2] font-semibold">
                  <option value="4">4 Foto Besar</option>
                  <option value="6">6 Foto (3x2)</option>
                  <option value="8">8 Foto (4x2)</option>
                </select>
              </div>
            </div>
            <label class="flex items-center gap-2 font-bold text-[#2B0942] pt-1">
              <input
                type="checkbox"
                :checked="wallConfigDraft.allow_audience_wall_spotlight === 'true'"
                @change="wallConfigDraft.allow_audience_wall_spotlight = ($event.target as HTMLInputElement).checked ? 'true' : 'false'"
                class="accent-[#661190]"
              />
              Izinkan peserta klik "Ke Wall" di Feed IG (Spotlight)
            </label>
            <button
              @click="saveWallConfig"
              :disabled="savingWallConfig"
              class="w-full py-2.5 rounded-xl elok-purple-grad text-white font-bold disabled:opacity-60"
            >
              Terapkan Pengaturan Photo Wall Live
            </button>
          </div>

          <!-- Google Drive Archive Link -->
          <div class="bg-white rounded-3xl border border-[#DCDFF2] p-5 space-y-3 shadow-xs">
            <h2 class="text-sm font-extrabold flex items-center gap-2">
              <PhArrowSquareOut weight="bold" class="w-4 h-4 text-[#661190]" /> Tautan Google Drive Dokumentasi Utama
            </h2>
            <p class="text-[11px] text-[#6B5B7B]">
              Tampil di tombol <b>Drive</b> pada Galeri HP peserta untuk unduhan foto &amp; video resolusi mentah dari vendor Andra.
            </p>
            <input
              v-model="gdriveUrlDraft"
              type="url"
              placeholder="https://drive.google.com/drive/folders/..."
              class="w-full p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]"
            />
            <button
              @click="saveDriveUrl"
              :disabled="savingDrive"
              class="w-full py-2.5 rounded-xl bg-[#2B0942] text-[#FDE68A] font-bold disabled:opacity-60"
            >
              Simpan Tautan Google Drive
            </button>
          </div>
        </div>

        <!-- Right Panel: Full Gallery & Moderation -->
        <div class="lg:col-span-8 bg-white rounded-3xl border border-[#DCDFF2] p-4 sm:p-5 space-y-4 shadow-xs">
          <div class="flex flex-wrap items-center justify-between gap-2">
            <h2 class="text-sm font-extrabold">
              Moderasi Galeri Lengkap ({{ filteredPhotos.length }} / {{ adminStore.adminPhotos.length }} Foto)
            </h2>
            <button
              @click="downloadZipArchive(true)"
              class="px-3 py-1.5 rounded-xl bg-[#F4F2FA] hover:bg-[#E9D5FF] text-[#661190] font-bold flex items-center gap-1.5"
            >
              <PhDownloadSimple weight="bold" class="w-3.5 h-3.5" /> Unduh ZIP Foto Tayang
            </button>
          </div>

          <div class="flex flex-wrap items-center gap-2">
            <div class="relative flex-1 min-w-[180px]">
              <PhMagnifyingGlass weight="bold" class="w-4 h-4 text-[#6B5B7B] absolute left-3 top-1/2 -translate-y-1/2" />
              <input
                v-model="searchPhoto"
                type="text"
                placeholder="Cari pengunggah, caption..."
                class="w-full pl-9 pr-3 py-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]"
              />
            </div>
            <select v-model="sourceFilter" class="p-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2] font-bold">
              <option value="ALL">Semua Sumber</option>
              <option value="OFFICIAL_FG">Foto Resmi FG ({{ stats.official }})</option>
              <option value="INSTAN_CAMERA">Instan Peserta ({{ stats.instan }})</option>
              <option value="FEATURED">Disorot Utama ({{ stats.featured }})</option>
              <option value="HIDDEN">Disembunyikan ({{ stats.hidden }})</option>
            </select>
            <select v-model="catFilter" class="p-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2] font-bold">
              <option value="ALL">Semua Kategori</option>
              <option v-for="c in PHOTO_CATEGORIES" :key="c" :value="c">{{ c }}</option>
            </select>
          </div>

          <div v-if="filteredPhotos.length === 0" class="p-10 rounded-2xl bg-[#F4F2FA] text-center text-[#6B5B7B]">
            Belum ada foto pada filter ini. Unggah foto resmi FG Andra di panel kiri atau tunggu unggahan Instan peserta.
          </div>

          <div v-else class="grid grid-cols-1 sm:grid-cols-2 xl:grid-cols-3 gap-3 max-h-[680px] overflow-y-auto pr-1">
            <div
              v-for="ph in filteredPhotos"
              :key="ph.id"
              class="rounded-2xl border overflow-hidden flex flex-col bg-white transition-all"
              :class="!ph.is_approved ? 'border-rose-300 opacity-75' : ph.is_featured ? 'border-amber-400 ring-2 ring-amber-200/70' : 'border-[#DCDFF2]'"
            >
              <div class="relative aspect-[4/3] bg-[#EDEAF5]">
                <img :src="ph.url" class="w-full h-full object-cover" loading="lazy" />
                <div class="absolute top-2 left-2 flex flex-wrap gap-1">
                  <span
                    class="px-2 py-0.5 rounded-md text-[10px] font-extrabold shadow-xs"
                    :class="ph.source_type === 'OFFICIAL_FG' ? 'bg-[#2B0942]/90 text-[#FDE68A]' : 'bg-white/90 text-[#661190]'"
                  >
                    {{ ph.source_type === 'OFFICIAL_FG' ? 'FG RESMI' : 'INSTAN' }}
                  </span>
                  <span v-if="ph.is_featured" class="px-2 py-0.5 rounded-md bg-amber-400 text-[#2B0942] text-[10px] font-extrabold">
                    SOROTAN
                  </span>
                  <span v-if="!ph.is_approved" class="px-2 py-0.5 rounded-md bg-rose-600 text-white text-[10px] font-extrabold">
                    TERSEMBUNYI
                  </span>
                </div>
                <div class="absolute bottom-2 right-2 px-2 py-0.5 rounded-md bg-black/65 text-white text-[10px] font-bold flex items-center gap-1">
                  <PhFlame weight="duotone" class="w-3 h-3 text-amber-300" /> {{ photoTotalReactions(ph) }}
                </div>
              </div>

              <div class="p-3 space-y-2 flex-1 flex flex-col justify-between">
                <div>
                  <div class="flex items-center justify-between gap-1">
                    <span class="font-extrabold text-[#2B0942] truncate">{{ ph.uploader_name }}</span>
                    <span class="text-[10px] font-bold text-[#911CCB] shrink-0">{{ ph.category }}</span>
                  </div>
                  <p v-if="ph.caption" class="text-[11px] text-[#6B5B7B] line-clamp-2 mt-0.5">{{ ph.caption }}</p>
                </div>

                <div class="flex items-center justify-between gap-1 pt-2 border-t border-[#DCDFF2]/70">
                  <button
                    @click="toggleFeatured(ph)"
                    class="px-2 py-1.5 rounded-lg font-bold flex items-center gap-1 text-[11px]"
                    :class="ph.is_featured ? 'bg-amber-100 text-amber-900' : 'bg-[#F4F2FA] text-[#6B5B7B]'"
                    title="Sorot di Live Photo Wall"
                  >
                    <PhStar weight="duotone" class="w-3.5 h-3.5" /> Sorot
                  </button>
                  <button
                    @click="triggerAdminSpotlight(ph)"
                    class="px-2 py-1.5 rounded-lg bg-[#2B0942] text-[#FDE68A] font-bold flex items-center gap-1 text-[11px]"
                    title="Tampilkan Popup Spotlight sekarang di /wall"
                  >
                    <PhTelevisionSimple weight="duotone" class="w-3.5 h-3.5" /> Spot
                  </button>
                  <button
                    @click="toggleApproved(ph)"
                    class="px-2 py-1.5 rounded-lg font-bold flex items-center gap-1 text-[11px]"
                    :class="ph.is_approved ? 'bg-emerald-50 text-emerald-700' : 'bg-rose-50 text-rose-700'"
                    :title="ph.is_approved ? 'Sembunyikan' : 'Tayangkan lagi'"
                  >
                    <PhEye weight="duotone" v-if="ph.is_approved" class="w-3.5 h-3.5" />
                    <PhEyeSlash weight="duotone" v-else class="w-3.5 h-3.5" />
                    {{ ph.is_approved ? 'Tayang' : 'Hidden' }}
                  </button>
                  <div class="flex items-center gap-1">
                    <button @click="openEditPhoto(ph)" class="p-1.5 rounded-lg text-[#661190] hover:bg-[#F3E8FF]" title="Edit caption/kategori">
                      <PhPencilSimple weight="duotone" class="w-3.5 h-3.5" />
                    </button>
                    <button @click="removePhoto(ph)" class="p-1.5 rounded-lg text-rose-600 hover:bg-rose-50" title="Hapus">
                      <PhTrash weight="duotone" class="w-3.5 h-3.5" />
                    </button>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- ================= TAB 2: TOP FOTO TERFAVORIT ================= -->
      <div v-else-if="activeTab === 'top'" key="doc-top" class="bg-white rounded-3xl border border-[#DCDFF2] p-5 space-y-4 text-xs shadow-xs">
        <div>
          <h2 class="text-sm font-extrabold flex items-center gap-2">
            <PhTrophy weight="duotone" class="w-4 h-4 text-amber-500" /> Peringkat Foto Terfavorit (Berdasarkan Apresiasi Peserta)
          </h2>
          <p class="text-[11px] text-[#6B5B7B] mt-0.5">
            Otomatis mengurutkan momen dengan total reaksi tertinggi untuk ditayangkan saat penutupan atau dipilih menjadi thumbnail utama.
          </p>
        </div>

        <div v-if="topPhotos.length === 0" class="p-10 rounded-2xl bg-[#F4F2FA] text-center text-[#6B5B7B]">
          Belum ada foto yang dinilai peserta.
        </div>

        <div v-else class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-4">
          <div
            v-for="(ph, idx) in topPhotos"
            :key="ph.id"
            class="rounded-2xl border border-[#DCDFF2] overflow-hidden bg-[#F4F2FA]/40 flex flex-col"
          >
            <div class="relative aspect-[4/3]">
              <img :src="ph.url" class="w-full h-full object-cover" />
              <div class="absolute top-2.5 left-2.5 px-2.5 py-1 rounded-xl bg-[#2B0942]/90 text-[#FDE68A] font-black text-xs">
                #{{ idx + 1 }} · {{ photoTotalReactions(ph) }} Reaksi
              </div>
            </div>
            <div class="p-3.5 space-y-2 flex-1 flex flex-col justify-between bg-white">
              <div>
                <div class="font-extrabold text-[#2B0942]">{{ ph.uploader_name }} · <span class="text-[#911CCB]">{{ ph.category }}</span></div>
                <div v-if="ph.caption" class="text-[11px] text-[#6B5B7B] mt-0.5">{{ ph.caption }}</div>
              </div>
              <div class="flex items-center justify-between gap-2 pt-2 border-t border-[#DCDFF2]/70">
                <div class="flex items-center gap-2 text-[11px] font-bold text-[#661190]">
                  <span class="flex items-center gap-0.5"><PhFlame weight="duotone" class="w-3.5 h-3.5" /> {{ ph.reactions?.FIRE || 0 }}</span>
                  <span class="flex items-center gap-0.5"><PhHeart weight="duotone" class="w-3.5 h-3.5" /> {{ ph.reactions?.HEART || 0 }}</span>
                  <span class="flex items-center gap-0.5"><PhThumbsUp weight="duotone" class="w-3.5 h-3.5" /> {{ ph.reactions?.CLAP || 0 }}</span>
                  <span class="flex items-center gap-0.5"><PhSparkle weight="duotone" class="w-3.5 h-3.5" /> {{ ph.reactions?.SPARKLE || 0 }}</span>
                </div>
                <button
                  @click="toggleFeatured(ph)"
                  class="px-2.5 py-1 rounded-lg font-bold text-[11px]"
                  :class="ph.is_featured ? 'bg-amber-100 text-amber-900' : 'bg-[#F4F2FA] text-[#661190]'"
                >
                  {{ ph.is_featured ? 'Disorot' : '+ Sorot' }}
                </button>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- ================= TAB 3: MODERASI RESOLUSI 2027 ================= -->
      <div v-else-if="activeTab === 'resolutions'" key="doc-resolutions" class="bg-white rounded-3xl border border-[#DCDFF2] p-5 space-y-4 text-xs shadow-xs">
        <div class="flex flex-wrap items-center justify-between gap-2">
          <div>
            <h2 class="text-sm font-extrabold flex items-center gap-2">
              <PhQuotes weight="duotone" class="w-4 h-4 text-[#661190]" /> Moderasi Resolusi 2027 di Live Photo Wall (/wall)
            </h2>
            <p class="text-[11px] text-[#6B5B7B] mt-0.5">
              Kurasi pesan resolusi peserta yang berputar di footer layar proyektor Photo Wall.
            </p>
          </div>
          <div class="relative min-w-[220px]">
            <PhMagnifyingGlass weight="bold" class="w-4 h-4 text-[#6B5B7B] absolute left-3 top-1/2 -translate-y-1/2" />
            <input
              v-model="searchResolution"
              type="text"
              placeholder="Cari nama peserta atau isi resolusi..."
              class="w-full pl-9 pr-3 py-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]"
            />
          </div>
        </div>

        <div v-if="filteredResolutions.length === 0" class="p-10 rounded-2xl bg-[#F4F2FA] text-center text-[#6B5B7B]">
          Belum ada resolusi 2027 yang dikirimkan oleh peserta melalui menu Quiz &amp; Resolusi.
        </div>

        <div v-else class="space-y-2.5">
          <div
            v-for="r in filteredResolutions"
            :key="r.id"
            class="p-4 rounded-2xl border flex flex-wrap items-start justify-between gap-3"
            :class="r.show_on_wall ? 'bg-white border-[#DCDFF2]' : 'bg-rose-50/40 border-rose-200 opacity-75'"
          >
            <div class="min-w-0 flex-1 space-y-1">
              <div class="flex items-center gap-2">
                <span class="font-extrabold text-[#2B0942]">{{ r.participant_name }}</span>
                <span class="px-2 py-0.5 rounded-md bg-[#F4F2FA] text-[#661190] font-bold text-[10px]">{{ r.division }}</span>
                <span class="text-[10px] text-[#6B5B7B]">{{ r.updated_at }}</span>
              </div>
              <p class="text-sm font-medium text-[#2B0942]">"{{ r.content }}"</p>
            </div>
            <div class="flex items-center gap-1.5 shrink-0">
              <button
                @click="toggleResWall(r)"
                class="px-3 py-1.5 rounded-xl font-bold flex items-center gap-1"
                :class="r.show_on_wall ? 'bg-emerald-100 text-emerald-800' : 'bg-rose-100 text-rose-800'"
              >
                <PhEye weight="duotone" v-if="r.show_on_wall" class="w-3.5 h-3.5" />
                <PhEyeSlash weight="duotone" v-else class="w-3.5 h-3.5" />
                {{ r.show_on_wall ? 'Tampil di Wall' : 'Disembunyikan' }}
              </button>
              <button @click="removeRes(r)" class="p-1.5 rounded-lg text-rose-600 hover:bg-rose-50" title="Hapus resolusi">
                <PhTrash weight="duotone" class="w-4 h-4" />
              </button>
            </div>
          </div>
        </div>
      </div>

      <!-- ================= TAB 4: TARGET MOMEN DOKUMENTASI & LIVE REPORT ================= -->
      <div v-else-if="activeTab === 'checklist'" key="doc-checklist" class="bg-white rounded-3xl border border-[#DCDFF2] p-5 space-y-4 text-xs shadow-xs">
        <div class="flex flex-wrap items-center justify-between gap-2">
          <div>
            <h2 class="text-sm font-extrabold flex items-center gap-2">
              <PhSparkle weight="duotone" class="w-4 h-4 text-[#911CCB]" /> Target Momen Wajib Fotografer Andra &amp; Publikasi Adinda
            </h2>
            <p class="text-[11px] text-[#6B5B7B] mt-0.5">
              {{ docChecklistDone }} dari {{ docChecklists.length }} momen dokumentasi &amp; live report terselesaikan.
            </p>
          </div>
          <button
            @click="openNewDocCheck"
            class="px-3.5 py-2 rounded-xl elok-purple-grad text-white font-bold flex items-center gap-1.5"
          >
            <PhPlus weight="bold" class="w-4 h-4" /> Tambah Target Momen
          </button>
        </div>

        <div class="space-y-2">
          <div
            v-for="it in docChecklists"
            :key="it.id"
            class="p-3.5 rounded-2xl border flex items-start justify-between gap-3 transition-all"
            :class="it.is_done ? 'bg-emerald-50/70 border-emerald-200' : 'bg-white border-[#DCDFF2]'"
          >
            <button @click="toggleDocChecklist(it)" class="flex items-start gap-3 text-left flex-1 min-w-0">
              <div
                class="w-6 h-6 rounded-lg flex items-center justify-center shrink-0 mt-0.5"
                :class="it.is_done ? 'bg-emerald-600 text-white' : 'bg-[#F4F2FA] text-[#6B5B7B] border border-[#DCDFF2]'"
              >
                <PhCheckCircle weight="duotone" v-if="it.is_done" class="w-4 h-4" />
                <PhCircle weight="bold" v-else class="w-4 h-4" />
              </div>
              <div class="min-w-0 space-y-1">
                <div class="flex flex-wrap items-center gap-1.5">
                  <span class="px-2 py-0.5 rounded-md bg-[#F4F2FA] text-[#2B0942] font-bold text-[10px]">PIC: {{ it.pic_name }}</span>
                  <span v-if="it.due_date" class="px-2 py-0.5 rounded-md bg-amber-100 text-amber-900 font-bold text-[10px]">Waktu: {{ it.due_date }}</span>
                </div>
                <div class="font-bold text-sm" :class="it.is_done ? 'line-through text-emerald-900/70' : 'text-[#2B0942]'">
                  {{ it.title }}
                </div>
                <div v-if="it.notes" class="text-[11px] text-[#6B5B7B]">{{ it.notes }}</div>
              </div>
            </button>
            <div class="flex items-center gap-1 shrink-0">
              <button
                type="button"
                @click="openEditDocCheck(it)"
                class="p-1.5 rounded-lg text-[#661190] hover:bg-[#F3E8FF]"
                title="Edit Target"
              >
                <PhPencilSimple weight="duotone" class="w-4 h-4" />
              </button>
              <button
                type="button"
                @click="deleteDocCheck(it)"
                class="p-1.5 rounded-lg text-rose-600 hover:bg-rose-50"
                title="Hapus Target"
              >
                <PhTrash weight="duotone" class="w-4 h-4" />
              </button>
            </div>
          </div>
        </div>
      </div>
      </Transition>

      <!-- MODAL EDIT METADATA FOTO -->
      <Transition name="elok-modal">
      <div v-if="editingPhoto" class="fixed inset-0 z-50 bg-black/50 flex items-center justify-center p-4">
        <div class="w-full max-w-md bg-white rounded-3xl p-5 space-y-3 text-xs shadow-2xl">
          <div class="flex items-center justify-between">
            <h3 class="font-extrabold text-sm">Edit Informasi Foto</h3>
            <button @click="editingPhoto = null" class="p-1 rounded-lg bg-[#F4F2FA]">
              <PhX weight="bold" class="w-4 h-4" />
            </button>
          </div>
          <img :src="editingPhoto.url" class="w-full h-44 object-cover rounded-2xl border border-[#DCDFF2]" />
          <div class="grid grid-cols-2 gap-2">
            <div>
              <label class="font-bold text-[11px] text-[#6B5B7B]">Pengunggah / FG</label>
              <input v-model="editingPhoto.uploader_name" type="text" class="w-full p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
            </div>
            <div>
              <label class="font-bold text-[11px] text-[#6B5B7B]">Kategori</label>
              <select v-model="editingPhoto.category" class="w-full p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]">
                <option v-for="c in PHOTO_CATEGORIES" :key="c" :value="c">{{ c }}</option>
              </select>
            </div>
          </div>
          <div>
            <label class="font-bold text-[11px] text-[#6B5B7B]">Caption</label>
            <textarea v-model="editingPhoto.caption" rows="2" class="w-full p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]"></textarea>
          </div>
          <div class="flex items-center gap-4 font-bold">
            <label class="flex items-center gap-1.5"><input v-model="editingPhoto.is_approved" type="checkbox" /> Tampilkan di Galeri</label>
            <label class="flex items-center gap-1.5"><input v-model="editingPhoto.is_featured" type="checkbox" /> Sorot Utama (/wall)</label>
          </div>
          <div class="flex justify-end gap-2 pt-2">
            <button @click="editingPhoto = null" class="px-4 py-2 rounded-xl bg-[#F4F2FA] font-bold">Batal</button>
            <button @click="savePhotoEdit" class="px-4 py-2 rounded-xl elok-purple-grad text-white font-bold">Simpan Foto</button>
          </div>
        </div>
      </div>
      </Transition>

      <!-- MODAL TAMBAH TARGET MOMEN DOKUMENTASI -->
      <Transition name="elok-modal">
      <div v-if="showNewCheckModal" class="fixed inset-0 z-50 bg-black/50 flex items-center justify-center p-4">
        <div class="w-full max-w-md bg-white rounded-3xl p-5 space-y-3 text-xs shadow-2xl">
          <div class="flex items-center justify-between">
            <h3 class="font-extrabold text-sm">
              {{ newCheckForm.id ? 'Edit Target Momen Dokumentasi' : 'Tambah Target Momen Dokumentasi' }}
            </h3>
            <button @click="showNewCheckModal = false" class="p-1 rounded-lg bg-[#F4F2FA]">
              <PhX weight="bold" class="w-4 h-4" />
            </button>
          </div>
          <input v-model="newCheckForm.title" type="text" placeholder="Nama momen wajib (mis. Foto Divisi Operational)..." class="w-full p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
          <div class="grid grid-cols-2 gap-2">
            <input v-model="newCheckForm.pic_name" type="text" placeholder="PIC (mis. FG Andra)" class="p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
            <input v-model="newCheckForm.due_date" type="text" placeholder="Waktu / Target" class="p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
          </div>
          <textarea v-model="newCheckForm.notes" rows="2" placeholder="Catatan teknis angle/jumlah..." class="w-full p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]"></textarea>
          <div class="flex justify-end gap-2 pt-2">
            <button @click="showNewCheckModal = false" class="px-4 py-2 rounded-xl bg-[#F4F2FA] font-bold">Batal</button>
            <button @click="submitNewDocCheck" class="px-4 py-2 rounded-xl elok-purple-grad text-white font-bold">Simpan Target</button>
          </div>
        </div>
      </div>
      </Transition>
    </div>
  </div>
</template>
