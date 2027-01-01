<script setup lang="ts">
import { ref, computed, watch, nextTick, defineAsyncComponent, onMounted, onUnmounted } from 'vue'
import { useRouter } from 'vue-router'
import { useAdminStore } from '../../stores/admin'
import { useEventStore } from '../../stores/event'
import { usePanitiaTheme } from '../../composables/useTheme'
import { confirmAction } from '../../composables/useConfirmDialog'
const HubThemeEditorModal = defineAsyncComponent(() => import('../../components/HubThemeEditorModal.vue'))
import {
  renderPhotoboothCanvas,
  createSampleBoothImages,
  DEFAULT_PHOTOBOOTH_TEMPLATE,
  type PhotoboothLayout,
} from '../../composables/usePhotobooth'
import type { PhotoboothTemplateItem } from '../../types/elok'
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
  PhFilmStrip,
  PhHeart,
  PhImages,
  PhMagnifyingGlass,
  PhMonitorPlay,
  PhPalette,
  PhPencilSimple,
  PhPlus,
  PhQuotes,
  PhSignOut,
  PhSlidersHorizontal,
  PhStar,
  PhTelevisionSimple,
  PhTrash,
  PhTrophy,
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

type DocTab = 'gallery' | 'booth' | 'top' | 'resolutions' | 'checklist'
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
  }, 6000)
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
  wall_animation_style: 'POLAROID_PILE',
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
    wall_animation_style: s.wall_animation_style || 'POLAROID_PILE',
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
  const ok = await confirmAction({
    title: 'Hapus Target Momen?',
    message: `Hapus target momen "${it.title}"?`,
    confirmLabel: 'Hapus',
    variant: 'danger',
  })
  if (!ok) return
  try {
    await adminStore.deleteAcaraChecklist(it.id)
    notify('Target momen dokumentasi dihapus')
  } catch (e: any) {
    notify(e.message || 'Gagal menghapus target momen', true)
  }
}

// Resolutions Search
const searchResolution = ref('')

// ==================== PHOTOBOOTH TEMPLATE MANAGER ====================
const boothPreviewCanvas = ref<HTMLCanvasElement | null>(null)
const boothPreviewLayout = ref<PhotoboothLayout>('story1')
const selectedBoothId = ref<number | null>(null)
const boothPreviewRendering = ref(false)
const sampleBoothImages = createSampleBoothImages()

const selectedBoothTemplate = computed<PhotoboothTemplateItem>(() => {
  const list = adminStore.photoboothTemplates
  return (
    list.find((t) => t.id === selectedBoothId.value) ||
    list.find((t) => t.is_default) ||
    list[0] ||
    DEFAULT_PHOTOBOOTH_TEMPLATE
  )
})

const showBoothModal = ref(false)
const savingBooth = ref(false)
const boothFileInput = ref<HTMLInputElement | null>(null)
const boothPendingFile = ref<File | null>(null)
const boothForm = ref({
  id: 0,
  name: '',
  subtitle: '',
  kind: 'CUSTOM_OVERLAY' as 'BUILTIN_XPANSION' | 'CUSTOM_OVERLAY' | 'CUSTOM_BG',
  layout_scope: 'ALL' as 'ALL' | 'strip3' | 'strip4' | 'grid2x2' | 'story1',
  border_start: '#B51ED8',
  border_end: '#38BDF8',
  is_default: false,
})

function openCreateBoothModal() {
  boothPendingFile.value = null
  boothForm.value = {
    id: 0,
    name: '',
    subtitle: '',
    kind: 'CUSTOM_OVERLAY',
    layout_scope: 'ALL',
    border_start: '#B51ED8',
    border_end: '#38BDF8',
    is_default: false,
  }
  showBoothModal.value = true
}

function openEditBoothModal(tpl: PhotoboothTemplateItem) {
  boothPendingFile.value = null
  boothForm.value = {
    id: tpl.id,
    name: tpl.name,
    subtitle: tpl.subtitle || '',
    kind: tpl.kind,
    layout_scope: tpl.layout_scope,
    border_start: tpl.border_start || '#B51ED8',
    border_end: tpl.border_end || '#38BDF8',
    is_default: tpl.is_default,
  }
  showBoothModal.value = true
}

function onBoothFileChange(e: Event) {
  const f = (e.target as HTMLInputElement).files?.[0] || null
  boothPendingFile.value = f
}

async function submitBoothTemplate() {
  if (!boothForm.value.name.trim()) {
    notify('Nama template booth wajib diisi', true)
    return
  }
  if (!boothForm.value.id && !boothPendingFile.value) {
    notify('Pilih file gambar template (PNG/JPG/WebP) terlebih dahulu', true)
    return
  }
  savingBooth.value = true
  try {
    const fd = new FormData()
    fd.append('name', boothForm.value.name.trim())
    fd.append('subtitle', boothForm.value.subtitle.trim())
    fd.append('subtitle_set', '1')
    fd.append('kind', boothForm.value.kind)
    fd.append('layout_scope', boothForm.value.layout_scope)
    fd.append('border_start', boothForm.value.border_start)
    fd.append('border_end', boothForm.value.border_end)
    fd.append('is_default', boothForm.value.is_default ? 'true' : 'false')
    if (boothPendingFile.value) {
      fd.append('image', boothPendingFile.value)
    }

    if (boothForm.value.id) {
      const updated = await adminStore.updatePhotoboothTemplate(boothForm.value.id, fd)
      if (updated?.id) selectedBoothId.value = updated.id
      notify('Template photobooth diperbarui!')
    } else {
      const created = await adminStore.createPhotoboothTemplate(fd)
      if (created?.id) selectedBoothId.value = created.id
      notify('Template photobooth baru ditambahkan!')
    }
    showBoothModal.value = false
    boothPendingFile.value = null
    if (boothFileInput.value) boothFileInput.value.value = ''
    await nextTick()
    renderBoothPreview()
  } catch (e: any) {
    notify(e.message || 'Gagal menyimpan template photobooth', true)
  } finally {
    savingBooth.value = false
  }
}

async function setBoothDefault(tpl: PhotoboothTemplateItem) {
  try {
    await adminStore.updatePhotoboothTemplate(tpl.id, { is_default: true, is_active: true })
    selectedBoothId.value = tpl.id
    notify(`"${tpl.name}" dijadikan template default Photobooth!`)
  } catch (e: any) {
    notify(e.message || 'Gagal mengatur template default', true)
  }
}

async function toggleBoothActive(tpl: PhotoboothTemplateItem) {
  try {
    await adminStore.updatePhotoboothTemplate(tpl.id, { is_active: !tpl.is_active })
    notify(tpl.is_active ? `"${tpl.name}" disembunyikan dari peserta` : `"${tpl.name}" diaktifkan untuk peserta`)
  } catch (e: any) {
    notify(e.message || 'Gagal mengubah status template', true)
  }
}

async function removeBoothTemplate(tpl: PhotoboothTemplateItem) {
  const ok = await confirmAction({
    title: 'Hapus Template Photobooth?',
    message: `Hapus template photobooth "${tpl.name}"?`,
    confirmLabel: 'Hapus',
    variant: 'danger',
  })
  if (!ok) return
  try {
    await adminStore.deletePhotoboothTemplate(tpl.id)
    if (selectedBoothId.value === tpl.id) selectedBoothId.value = null
    notify('Template photobooth dihapus')
  } catch (e: any) {
    notify(e.message || 'Gagal menghapus template photobooth', true)
  }
}

async function renderBoothPreview() {
  if (activeTab.value !== 'booth' || !boothPreviewCanvas.value) return
  boothPreviewRendering.value = true
  try {
    const realUrls = adminStore.adminPhotos.filter((p) => p.is_approved).slice(0, 4).map((p) => p.url)
    const previewImgs = [...realUrls, ...sampleBoothImages].slice(0, 4)
    await renderPhotoboothCanvas(boothPreviewCanvas.value, {
      imageUrls: previewImgs,
      layout: boothPreviewLayout.value,
      template: selectedBoothTemplate.value,
      customLabel: '',
      venueLabel: eventStore.info?.venue_name || 'ASTON Hotel Jambi',
    })
  } catch {
    // ignore transient image load errors during preview
  } finally {
    boothPreviewRendering.value = false
  }
}

watch([activeTab, selectedBoothTemplate, boothPreviewLayout], async () => {
  if (activeTab.value === 'booth') {
    if (selectedBoothTemplate.value.layout_scope !== 'ALL' && boothPreviewLayout.value !== selectedBoothTemplate.value.layout_scope) {
      boothPreviewLayout.value = selectedBoothTemplate.value.layout_scope
    }
    await nextTick()
    renderBoothPreview()
  }
})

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
  const ok = await confirmAction({
    title: 'Pindahkan Foto ke Sampah?',
    message: `Pindahkan foto oleh ${ph.uploader_name} ke Sampah?\n\nFoto bisa dipulihkan dari Admin → Dokumentasi → Sampah.`,
    confirmLabel: 'Pindahkan',
    variant: 'warning',
  })
  if (!ok) return
  try {
    await adminStore.deletePhotoAdmin(ph.id)
    notify('Foto dipindahkan ke Sampah')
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
  const ok = await confirmAction({
    title: 'Hapus Resolusi?',
    message: `Hapus resolusi dari ${r.participant_name}?`,
    confirmLabel: 'Hapus',
    variant: 'danger',
  })
  if (!ok) return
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
    adminStore.fetchAdminPhotoboothTemplates(),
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
        adminStore.fetchAdminPhotoboothTemplates()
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
          <PhCamera weight="duotone" class="w-4 h-4" />
        </div>
        <h1 class="text-sm font-extrabold">Dokumentasi</h1>
        <div class="hidden sm:flex items-center gap-1 ml-1 pl-2 border-l border-[#DCDFF2]">
          <RouterLink to="/acara" class="px-2.5 py-1 rounded-lg hover:bg-[#F4F2FA] text-[#661190] font-bold flex items-center gap-1">
            <PhCalendarCheck weight="duotone" class="w-3.5 h-3.5" /> Acara
          </RouterLink>
          <RouterLink to="/operator" class="px-2.5 py-1 rounded-lg hover:bg-[#F4F2FA] text-[#661190] font-bold flex items-center gap-1">
            <PhMonitorPlay weight="duotone" class="w-3.5 h-3.5" /> Operator
          </RouterLink>
          <RouterLink to="/admin" class="px-2.5 py-1 rounded-lg hover:bg-[#F4F2FA] text-[#661190] font-bold flex items-center gap-1">
            <PhSlidersHorizontal weight="duotone" class="w-3.5 h-3.5" /> Panel
          </RouterLink>
        </div>
      </div>

      <div class="flex flex-wrap items-center gap-1.5">
        <RouterLink to="/wall" target="_blank" class="px-2.5 py-1 rounded-lg elok-purple-grad text-white font-extrabold flex items-center gap-1">
          <PhAperture weight="duotone" class="w-3.5 h-3.5" /> Photo Wall
        </RouterLink>
        <button
          type="button"
          class="px-2.5 py-1 rounded-lg bg-[#F3E8FF] hover:bg-[#E9D5FF] text-[#661190] font-extrabold flex items-center gap-1"
          @click="showWallOnStage"
        >
          <PhMonitorPlay weight="duotone" class="w-3.5 h-3.5" /> Tayangkan
        </button>
        <button
          type="button"
          class="hidden md:inline-flex px-2.5 py-1 rounded-lg bg-[#2B0942] text-[#FDE68A] font-extrabold items-center gap-1"
          @click="downloadZipArchive(false)"
        >
          <PhArchive weight="duotone" class="w-3.5 h-3.5" /> ZIP
        </button>
        <button
          type="button"
          class="px-2.5 py-1 rounded-lg border border-[#DCDFF2] bg-white hover:bg-[#F4F2FA] text-[#661190] font-bold flex items-center gap-1"
          @click="refreshAllDoc()"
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
         MAIN 3-DOCK OBS WORKSPACE (Menu & Filter | Media | Upload & Wall)
         ======================================================================= -->
    <section class="flex-1 min-h-0 p-2 grid grid-cols-1 lg:grid-cols-12 gap-2">
      <!-- DOCK 1: MENU, FILTER & KONTROL -->
      <div class="lg:col-span-2 bg-white rounded-xl border border-[#DCDFF2] flex flex-col min-h-0 overflow-hidden">
        <div class="px-2.5 py-1.5 border-b border-[#DCDFF2] font-extrabold text-[11px] uppercase tracking-wider text-[#6B5B7B] shrink-0">
          Menu &amp; Filter
        </div>
        <div class="flex-1 overflow-y-auto p-1.5 space-y-2">
          <!-- Vertical OBS Nav -->
          <div class="space-y-0.5">
            <button
              type="button"
              class="w-full px-2.5 py-1.5 rounded-lg text-left font-bold flex items-center justify-between transition-colors"
              :class="activeTab === 'gallery' ? 'elok-purple-grad text-white' : 'hover:bg-[#F4F2FA] text-[#2B0942]'"
              @click="activeTab = 'gallery'"
            >
              <span class="flex items-center gap-1.5 truncate"><PhImages weight="duotone" class="w-3.5 h-3.5 shrink-0" /> Galeri</span>
              <span class="text-[10px] opacity-80 tabular-nums">{{ stats.total }}</span>
            </button>
            <button
              type="button"
              class="w-full px-2.5 py-1.5 rounded-lg text-left font-bold flex items-center justify-between transition-colors"
              :class="activeTab === 'booth' ? 'elok-purple-grad text-white' : 'hover:bg-[#F4F2FA] text-[#2B0942]'"
              @click="activeTab = 'booth'"
            >
              <span class="flex items-center gap-1.5 truncate"><PhFilmStrip weight="duotone" class="w-3.5 h-3.5 shrink-0" /> Booth</span>
              <span class="text-[10px] opacity-80 tabular-nums">{{ adminStore.photoboothTemplates.length }}</span>
            </button>
            <button
              type="button"
              class="w-full px-2.5 py-1.5 rounded-lg text-left font-bold flex items-center justify-between transition-colors"
              :class="activeTab === 'top' ? 'elok-purple-grad text-white' : 'hover:bg-[#F4F2FA] text-[#2B0942]'"
              @click="activeTab = 'top'"
            >
              <span class="flex items-center gap-1.5 truncate"><PhTrophy weight="duotone" class="w-3.5 h-3.5 shrink-0" /> Top</span>
              <span class="text-[10px] opacity-80 tabular-nums">{{ stats.totalReactions }}</span>
            </button>
            <button
              type="button"
              class="w-full px-2.5 py-1.5 rounded-lg text-left font-bold flex items-center justify-between transition-colors"
              :class="activeTab === 'resolutions' ? 'elok-purple-grad text-white' : 'hover:bg-[#F4F2FA] text-[#2B0942]'"
              @click="activeTab = 'resolutions'"
            >
              <span class="flex items-center gap-1.5 truncate"><PhQuotes weight="duotone" class="w-3.5 h-3.5 shrink-0" /> Resolusi</span>
              <span class="text-[10px] opacity-80 tabular-nums">{{ adminStore.resolutions.length }}</span>
            </button>
            <button
              type="button"
              class="w-full px-2.5 py-1.5 rounded-lg text-left font-bold flex items-center justify-between transition-colors"
              :class="activeTab === 'checklist' ? 'elok-purple-grad text-white' : 'hover:bg-[#F4F2FA] text-[#2B0942]'"
              @click="activeTab = 'checklist'"
            >
              <span class="flex items-center gap-1.5 truncate"><PhCheckCircle weight="duotone" class="w-3.5 h-3.5 shrink-0" /> Target</span>
              <span class="text-[10px] opacity-80 tabular-nums">{{ docChecklistDone }}/{{ docChecklists.length }}</span>
            </button>
          </div>

          <!-- Source Filters -->
          <div class="pt-2 border-t border-[#DCDFF2] space-y-0.5">
            <div class="px-1 text-[10px] font-extrabold uppercase tracking-wider text-[#6B5B7B] mb-1">Sumber</div>
            <button
              v-for="sf in [
                { id: 'ALL', label: 'Semua', count: stats.total },
                { id: 'OFFICIAL_FG', label: 'FG Resmi', count: stats.official },
                { id: 'INSTAN_CAMERA', label: 'Instan', count: stats.instan },
                { id: 'FEATURED', label: 'Sorotan', count: stats.featured },
                { id: 'HIDDEN', label: 'Hidden', count: stats.hidden },
              ]"
              :key="sf.id"
              type="button"
              class="w-full px-2 py-1 rounded-lg text-left font-bold text-[11px] flex items-center justify-between"
              :class="sourceFilter === sf.id && activeTab === 'gallery' ? 'bg-[#F3E8FF] text-[#661190]' : 'hover:bg-[#F4F2FA] text-[#6B5B7B]'"
              @click="activeTab = 'gallery'; sourceFilter = sf.id as any"
            >
              <span>{{ sf.label }}</span>
              <span class="tabular-nums text-[10px]">{{ sf.count }}</span>
            </button>
          </div>

          <!-- Category Filter -->
          <div class="pt-2 border-t border-[#DCDFF2] space-y-0.5">
            <div class="px-1 text-[10px] font-extrabold uppercase tracking-wider text-[#6B5B7B] mb-1">Kategori</div>
            <button
              type="button"
              class="w-full px-2 py-1 rounded-lg text-left font-bold text-[11px] truncate"
              :class="catFilter === 'ALL' ? 'bg-[#F3E8FF] text-[#661190]' : 'hover:bg-[#F4F2FA] text-[#6B5B7B]'"
              @click="activeTab = 'gallery'; catFilter = 'ALL'"
            >
              Semua
            </button>
            <button
              v-for="c in PHOTO_CATEGORIES"
              :key="c"
              type="button"
              class="w-full px-2 py-1 rounded-lg text-left font-bold text-[11px] truncate"
              :class="catFilter === c ? 'bg-[#F3E8FF] text-[#661190]' : 'hover:bg-[#F4F2FA] text-[#6B5B7B]'"
              @click="activeTab = 'gallery'; catFilter = c"
            >
              {{ c }}
            </button>
          </div>

          <!-- Quick Toggle -->
          <div v-if="adminStore.dashboard" class="pt-2 border-t border-[#DCDFF2] space-y-1">
            <div class="px-1 text-[10px] font-extrabold uppercase tracking-wider text-[#6B5B7B]">Kontrol</div>
            <button
              type="button"
              class="w-full px-2.5 py-1.5 rounded-lg border flex items-center justify-between font-bold text-[11px]"
              :class="(adminStore.dashboard.settings.allow_participant_photo_upload || 'true') === 'true' ? 'bg-emerald-50 border-emerald-300 text-emerald-800' : 'bg-rose-50 border-rose-300 text-rose-800'"
              @click="toggleParticipantUpload"
            >
              <span>Upload</span>
              <span>{{ (adminStore.dashboard.settings.allow_participant_photo_upload || 'true') === 'true' ? 'Buka' : 'Tutup' }}</span>
            </button>
          </div>
        </div>
      </div>

      <!-- DOCK 2: MEDIA / GRID WORKSPACE -->
      <div class="lg:col-span-7 bg-white rounded-xl border border-[#DCDFF2] flex flex-col min-h-0 overflow-hidden">
        <!-- Dock 2 Header Bar -->
        <div class="px-2.5 py-1.5 border-b border-[#DCDFF2] flex flex-wrap items-center justify-between gap-2 shrink-0">
          <span class="font-extrabold text-[11px] uppercase tracking-wider text-[#6B5B7B]">
            {{ activeTab === 'gallery' ? `Galeri (${filteredPhotos.length}/${stats.total})` : activeTab === 'booth' ? `Template Booth (${adminStore.photoboothTemplates.length})` : activeTab === 'top' ? 'Terfavorit' : activeTab === 'resolutions' ? `Resolusi (${filteredResolutions.length})` : `Target (${docChecklistDone}/${docChecklists.length})` }}
          </span>

          <div class="flex items-center gap-1.5">
            <div v-if="activeTab === 'gallery'" class="relative w-44 sm:w-56">
              <PhMagnifyingGlass weight="bold" class="w-3.5 h-3.5 text-[#6B5B7B] absolute left-2 top-1/2 -translate-y-1/2" />
              <input v-model="searchPhoto" type="text" placeholder="Cari foto..." class="w-full pl-7 pr-2 py-1 rounded-lg bg-[#F4F2FA] border border-[#DCDFF2] text-[11px]" />
            </div>
            <button
              v-if="activeTab === 'gallery'"
              type="button"
              class="px-2 py-1 rounded-lg bg-[#F3E8FF] text-[#661190] font-bold flex items-center gap-1 text-[11px]"
              @click="downloadZipArchive(true)"
            >
              <PhDownloadSimple weight="bold" class="w-3.5 h-3.5" /> ZIP
            </button>

            <button
              v-else-if="activeTab === 'booth'"
              type="button"
              class="px-2.5 py-1 rounded-lg elok-purple-grad text-white font-bold flex items-center gap-1 text-[11px]"
              @click="openCreateBoothModal"
            >
              <PhPlus weight="bold" class="w-3.5 h-3.5" /> Tambah Template
            </button>

            <div v-else-if="activeTab === 'resolutions'" class="relative w-48 sm:w-60">
              <PhMagnifyingGlass weight="bold" class="w-3.5 h-3.5 text-[#6B5B7B] absolute left-2 top-1/2 -translate-y-1/2" />
              <input v-model="searchResolution" type="text" placeholder="Cari resolusi..." class="w-full pl-7 pr-2 py-1 rounded-lg bg-[#F4F2FA] border border-[#DCDFF2] text-[11px]" />
            </div>

            <button
              v-else-if="activeTab === 'checklist'"
              type="button"
              class="px-2.5 py-1 rounded-lg elok-purple-grad text-white font-bold flex items-center gap-1 text-[11px]"
              @click="openNewDocCheck"
            >
              <PhPlus weight="bold" class="w-3 h-3" /> Tambah
            </button>
          </div>
        </div>

        <!-- TAB 1: GALERI GRID -->
        <div v-if="activeTab === 'gallery'" class="flex-1 overflow-y-auto p-2">
          <div v-if="filteredPhotos.length === 0" class="h-full flex items-center justify-center p-8 rounded-xl bg-[#F4F2FA] text-[#6B5B7B] font-semibold">
            Belum ada foto pada filter ini.
          </div>
          <div v-else class="grid grid-cols-1 sm:grid-cols-2 xl:grid-cols-3 gap-2">
            <div
              v-for="ph in filteredPhotos"
              :key="ph.id"
              class="rounded-xl border overflow-hidden flex flex-col bg-white"
              :class="!ph.is_approved ? 'border-rose-300 opacity-75' : ph.is_featured ? 'border-amber-400' : 'border-[#DCDFF2]'"
            >
              <div class="relative aspect-[4/3] bg-[#EDEAF5]">
                <img :src="ph.url" class="w-full h-full object-cover" loading="lazy" />
                <div class="absolute top-1.5 left-1.5 flex flex-wrap gap-1">
                  <span
                    class="px-1.5 py-0.5 rounded text-[9px] font-black"
                    :class="ph.source_type === 'OFFICIAL_FG' ? 'bg-[#2B0942]/90 text-[#FDE68A]' : 'bg-white/90 text-[#661190]'"
                  >
                    {{ ph.source_type === 'OFFICIAL_FG' ? 'FG' : 'INSTAN' }}
                  </span>
                  <span v-if="ph.is_featured" class="px-1.5 py-0.5 rounded bg-amber-400 text-[#2B0942] text-[9px] font-black">SOROT</span>
                  <span v-if="!ph.is_approved" class="px-1.5 py-0.5 rounded bg-rose-600 text-white text-[9px] font-black">HIDDEN</span>
                </div>
                <div class="absolute bottom-1.5 right-1.5 px-1.5 py-0.5 rounded bg-black/70 text-white text-[10px] font-bold flex items-center gap-1">
                  <PhHeart weight="fill" class="w-3 h-3 text-rose-400" /> {{ photoTotalReactions(ph) }}
                </div>
              </div>

              <div class="p-2 space-y-1.5 flex-1 flex flex-col justify-between">
                <div>
                  <div class="flex items-center justify-between gap-1 text-[11px]">
                    <span class="font-extrabold truncate">{{ ph.uploader_name }}</span>
                    <span class="text-[10px] font-bold text-[#911CCB] shrink-0">{{ ph.category }}</span>
                  </div>
                  <p v-if="ph.caption" class="text-[10px] text-[#6B5B7B] line-clamp-1 mt-0.5">{{ ph.caption }}</p>
                </div>

                <div class="flex items-center justify-between gap-1 pt-1.5 border-t border-[#DCDFF2]/70">
                  <button
                    type="button"
                    class="px-1.5 py-1 rounded font-bold flex items-center gap-0.5 text-[10px]"
                    :class="ph.is_featured ? 'bg-amber-100 text-amber-900' : 'bg-[#F4F2FA] text-[#6B5B7B]'"
                    title="Sorot"
                    @click="toggleFeatured(ph)"
                  >
                    <PhStar weight="duotone" class="w-3 h-3" /> Sorot
                  </button>
                  <button
                    type="button"
                    class="px-1.5 py-1 rounded bg-[#2B0942] text-[#FDE68A] font-bold flex items-center gap-0.5 text-[10px]"
                    title="Spotlight ke Wall"
                    @click="triggerAdminSpotlight(ph)"
                  >
                    <PhTelevisionSimple weight="duotone" class="w-3 h-3" /> Spot
                  </button>
                  <button
                    type="button"
                    class="px-1.5 py-1 rounded font-bold flex items-center gap-0.5 text-[10px]"
                    :class="ph.is_approved ? 'bg-emerald-50 text-emerald-700' : 'bg-rose-50 text-rose-700'"
                    @click="toggleApproved(ph)"
                  >
                    <PhEye v-if="ph.is_approved" weight="duotone" class="w-3 h-3" />
                    <PhEyeSlash v-else weight="duotone" class="w-3 h-3" />
                  </button>
                  <div class="flex items-center gap-0.5">
                    <button type="button" class="p-1 rounded text-[#661190] hover:bg-[#F3E8FF]" title="Edit" @click="openEditPhoto(ph)">
                      <PhPencilSimple weight="duotone" class="w-3.5 h-3.5" />
                    </button>
                    <button type="button" class="p-1 rounded text-rose-600 hover:bg-rose-50" title="Hapus" @click="removePhoto(ph)">
                      <PhTrash weight="duotone" class="w-3.5 h-3.5" />
                    </button>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </div>

        <!-- TAB 1B: TEMPLATE PHOTOBOOTH -->
        <div v-else-if="activeTab === 'booth'" class="flex-1 overflow-y-auto p-2.5">
          <div class="grid grid-cols-1 xl:grid-cols-12 gap-3 items-start">
            <!-- Daftar Template -->
            <div class="xl:col-span-7 space-y-2">
              <div class="p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2] text-[11px] text-[#6B5B7B] leading-relaxed">
                Atur bingkai Photobooth peserta (<strong>Strip 3</strong>, <strong>Strip 4</strong>, <strong>Grid 2×2</strong>). Upload bingkai PNG transparan (<em>Overlay</em>) atau gambar latar (<em>Background</em>), lalu tentukan template default.
              </div>

              <div
                v-for="tpl in adminStore.photoboothTemplates"
                :key="tpl.id"
                class="p-2.5 rounded-xl border transition-all flex items-center gap-2.5 cursor-pointer"
                :class="[
                  selectedBoothTemplate.id === tpl.id ? 'border-[#911CCB] bg-[#F3E8FF]/40' : 'border-[#DCDFF2] bg-white hover:bg-[#F4F2FA]/60',
                  !tpl.is_active ? 'opacity-65' : ''
                ]"
                @click="selectedBoothId = tpl.id"
              >
                <div
                  class="w-11 h-16 rounded-lg shrink-0 border overflow-hidden flex items-center justify-center text-[10px] font-black"
                  :style="{
                    background: tpl.image_url ? '#F7FAFF' : 'linear-gradient(145deg, #F0DEFF 0%, #F7FAFF 48%, #CBE5FF 100%)',
                    borderColor: tpl.border_start || '#B51ED8',
                    color: tpl.border_start || '#B51ED8',
                  }"
                >
                  <img v-if="tpl.image_url" :src="tpl.image_url" class="w-full h-full object-cover" />
                  <span v-else>27</span>
                </div>

                <div class="min-w-0 flex-1 space-y-1">
                  <div class="flex flex-wrap items-center gap-1">
                    <span class="font-extrabold text-xs text-[#2B0942] truncate">{{ tpl.name }}</span>
                    <span v-if="tpl.is_default" class="px-1.5 py-0.5 rounded bg-amber-100 text-amber-900 font-extrabold text-[9px]">DEFAULT</span>
                    <span v-if="!tpl.is_active" class="px-1.5 py-0.5 rounded bg-rose-100 text-rose-800 font-bold text-[9px]">HIDDEN</span>
                  </div>
                  <div class="text-[11px] text-[#6B5B7B] truncate">{{ tpl.subtitle || 'Template kustom dokumentasi' }}</div>
                  <div class="flex flex-wrap items-center gap-1 text-[9px] font-bold">
                    <span class="px-1.5 py-0.5 rounded bg-[#F4F2FA] text-[#661190] border border-[#DCDFF2]">
                      {{ tpl.kind === 'BUILTIN_XPANSION' ? 'Resmi 2027' : tpl.kind === 'CUSTOM_OVERLAY' ? 'Overlay PNG' : 'Latar Bingkai' }}
                    </span>
                    <span class="px-1.5 py-0.5 rounded bg-[#F4F2FA] text-[#6B5B7B] border border-[#DCDFF2]">
                      {{ tpl.layout_scope === 'ALL' ? 'Semua Layout' : tpl.layout_scope === 'strip3' ? 'Khusus Strip 3' : tpl.layout_scope === 'strip4' ? 'Khusus Strip 4' : tpl.layout_scope === 'story1' ? 'Khusus Add Yours IG' : 'Khusus Grid 2×2' }}
                    </span>
                  </div>
                </div>

                <div class="flex flex-col sm:flex-row items-center gap-1 shrink-0" @click.stop>
                  <button
                    v-if="!tpl.is_default"
                    type="button"
                    class="p-1.5 rounded-lg bg-amber-50 hover:bg-amber-100 text-amber-700"
                    title="Jadikan Default"
                    @click="setBoothDefault(tpl)"
                  >
                    <PhStar weight="duotone" class="w-3.5 h-3.5" />
                  </button>
                  <button
                    type="button"
                    class="p-1.5 rounded-lg"
                    :class="tpl.is_active ? 'bg-emerald-50 text-emerald-700 hover:bg-emerald-100' : 'bg-rose-50 text-rose-700 hover:bg-rose-100'"
                    :title="tpl.is_active ? 'Sembunyikan dari peserta' : 'Aktifkan untuk peserta'"
                    @click="toggleBoothActive(tpl)"
                  >
                    <PhEye v-if="tpl.is_active" weight="duotone" class="w-3.5 h-3.5" />
                    <PhEyeSlash v-else weight="duotone" class="w-3.5 h-3.5" />
                  </button>
                  <button
                    type="button"
                    class="p-1.5 rounded-lg bg-[#F4F2FA] hover:bg-[#E9D5FF] text-[#661190]"
                    title="Edit Template"
                    @click="openEditBoothModal(tpl)"
                  >
                    <PhPencilSimple weight="duotone" class="w-3.5 h-3.5" />
                  </button>
                  <button
                    v-if="adminStore.photoboothTemplates.length > 1"
                    type="button"
                    class="p-1.5 rounded-lg bg-rose-50 hover:bg-rose-100 text-rose-600"
                    title="Hapus Template"
                    @click="removeBoothTemplate(tpl)"
                  >
                    <PhTrash weight="duotone" class="w-3.5 h-3.5" />
                  </button>
                </div>
              </div>
            </div>

            <!-- Live Preview Canvas -->
            <div class="xl:col-span-5 p-3 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2] flex flex-col items-center space-y-2.5">
              <div class="w-full flex items-center justify-between gap-2">
                <span class="font-extrabold text-[11px] text-[#2B0942] truncate">Pratinjau: {{ selectedBoothTemplate.name }}</span>
                <span v-if="boothPreviewRendering" class="text-[10px] font-bold text-[#911CCB]">Render...</span>
              </div>
              <div class="w-full grid grid-cols-2 sm:grid-cols-4 gap-1">
                <button
                  v-for="ly in ([
                    { id: 'strip3', label: 'Strip 3' },
                    { id: 'strip4', label: 'Strip 4' },
                    { id: 'grid2x2', label: 'Grid 2×2' },
                    { id: 'story1', label: 'Add Yours IG' },
                  ] as const)"
                  :key="ly.id"
                  type="button"
                  class="py-1 px-1.5 rounded-lg font-bold text-[10px] border transition-colors"
                  :class="boothPreviewLayout === ly.id ? 'elok-purple-grad text-white border-transparent' : 'bg-white text-[#6B5B7B] border-[#DCDFF2]'"
                  @click="boothPreviewLayout = ly.id"
                >
                  {{ ly.label }}
                </button>
              </div>
              <canvas
                ref="boothPreviewCanvas"
                class="w-full max-w-[210px] rounded-xl shadow-md border border-[#DCDFF2] bg-white"
              ></canvas>
            </div>
          </div>
        </div>

        <!-- TAB 2: TOP FOTO -->
        <div v-else-if="activeTab === 'top'" class="flex-1 overflow-y-auto p-2">
          <div v-if="topPhotos.length === 0" class="h-full flex items-center justify-center p-8 rounded-xl bg-[#F4F2FA] text-[#6B5B7B] font-semibold">
            Belum ada foto yang dinilai peserta.
          </div>
          <div v-else class="grid grid-cols-1 sm:grid-cols-2 xl:grid-cols-3 gap-2">
            <div v-for="(ph, idx) in topPhotos" :key="ph.id" class="rounded-xl border border-[#DCDFF2] overflow-hidden bg-white flex flex-col">
              <div class="relative aspect-[4/3]">
                <img :src="ph.url" class="w-full h-full object-cover" loading="lazy" />
                <div class="absolute top-1.5 left-1.5 px-2 py-0.5 rounded-lg bg-[#2B0942]/90 text-[#FDE68A] font-black text-[11px]">
                  #{{ idx + 1 }} · {{ photoTotalReactions(ph) }}
                </div>
              </div>
              <div class="p-2 space-y-1.5 flex-1 flex flex-col justify-between">
                <div class="font-extrabold truncate text-[11px]">{{ ph.uploader_name }} · <span class="text-[#911CCB]">{{ ph.category }}</span></div>
                <div class="flex items-center justify-between pt-1 border-t border-[#DCDFF2]/70">
                  <div class="flex items-center gap-1 text-[10px] font-bold text-[#661190]">
                    <PhHeart weight="fill" class="w-3 h-3 text-rose-500" />
                    <span>{{ photoTotalReactions(ph) }} suka</span>
                  </div>
                  <button
                    type="button"
                    class="px-2 py-0.5 rounded font-bold text-[10px]"
                    :class="ph.is_featured ? 'bg-amber-100 text-amber-900' : 'bg-[#F4F2FA] text-[#661190]'"
                    @click="toggleFeatured(ph)"
                  >
                    {{ ph.is_featured ? 'Disorot' : '+ Sorot' }}
                  </button>
                </div>
              </div>
            </div>
          </div>
        </div>

        <!-- TAB 3: RESOLUSI -->
        <div v-else-if="activeTab === 'resolutions'" class="flex-1 overflow-y-auto p-2 space-y-1.5">
          <div v-if="filteredResolutions.length === 0" class="h-full flex items-center justify-center p-8 rounded-xl bg-[#F4F2FA] text-[#6B5B7B] font-semibold">
            Belum ada resolusi 2027.
          </div>
          <div
            v-for="r in filteredResolutions"
            :key="r.id"
            class="p-2.5 rounded-xl border flex flex-wrap items-start justify-between gap-2"
            :class="r.show_on_wall ? 'bg-[#F4F2FA]/60 border-[#DCDFF2]' : 'bg-rose-50/40 border-rose-200 opacity-75'"
          >
            <div class="min-w-0 flex-1 space-y-0.5">
              <div class="flex items-center gap-1.5 text-[10px]">
                <span class="font-extrabold text-[11px]">{{ r.participant_name }}</span>
                <span class="px-1.5 py-0.5 rounded bg-white border border-[#DCDFF2] text-[#661190] font-bold">{{ r.division }}</span>
              </div>
              <p class="font-medium">"{{ r.content }}"</p>
            </div>
            <div class="flex items-center gap-1 shrink-0">
              <button
                type="button"
                class="px-2 py-1 rounded-lg font-bold text-[10px] flex items-center gap-1"
                :class="r.show_on_wall ? 'bg-emerald-100 text-emerald-800' : 'bg-rose-100 text-rose-800'"
                @click="toggleResWall(r)"
              >
                <PhEye v-if="r.show_on_wall" weight="duotone" class="w-3 h-3" />
                <PhEyeSlash v-else weight="duotone" class="w-3 h-3" />
                {{ r.show_on_wall ? 'Tampil' : 'Hidden' }}
              </button>
              <button type="button" class="p-1 rounded text-rose-600" @click="removeRes(r)"><PhTrash weight="duotone" class="w-3.5 h-3.5" /></button>
            </div>
          </div>
        </div>

        <!-- TAB 4: TARGET MOMEN -->
        <div v-else-if="activeTab === 'checklist'" class="flex-1 overflow-y-auto p-2 space-y-1.5">
          <div
            v-for="it in docChecklists"
            :key="it.id"
            class="p-2.5 rounded-xl border flex items-start justify-between gap-2"
            :class="it.is_done ? 'bg-emerald-50/70 border-emerald-200' : 'bg-[#F4F2FA]/60 border-[#DCDFF2]'"
          >
            <button type="button" class="flex items-start gap-2 text-left flex-1 min-w-0" @click="toggleDocChecklist(it)">
              <div class="w-5 h-5 rounded flex items-center justify-center shrink-0 mt-0.5" :class="it.is_done ? 'bg-emerald-600 text-white' : 'bg-white border border-[#DCDFF2] text-[#6B5B7B]'">
                <PhCheckCircle v-if="it.is_done" weight="duotone" class="w-3.5 h-3.5" />
                <PhCircle v-else weight="bold" class="w-3.5 h-3.5" />
              </div>
              <div class="min-w-0">
                <div class="flex flex-wrap gap-1 text-[10px]">
                  <span class="font-bold text-[#6B5B7B]">{{ it.pic_name }}</span>
                  <span v-if="it.due_date" class="px-1.5 py-0.5 rounded bg-amber-100 text-amber-900 font-bold">{{ it.due_date }}</span>
                </div>
                <div class="font-bold mt-0.5" :class="it.is_done ? 'line-through opacity-70' : ''">{{ it.title }}</div>
                <div v-if="it.notes" class="text-[10px] text-[#6B5B7B]">{{ it.notes }}</div>
              </div>
            </button>
            <div class="flex items-center gap-1 shrink-0">
              <button type="button" class="p-1 rounded text-[#661190]" @click="openEditDocCheck(it)"><PhPencilSimple weight="duotone" class="w-3.5 h-3.5" /></button>
              <button type="button" class="p-1 rounded text-rose-600" @click="deleteDocCheck(it)"><PhTrash weight="duotone" class="w-3.5 h-3.5" /></button>
            </div>
          </div>
        </div>
      </div>

      <!-- DOCK 3: UPLOAD, WALL & DRIVE -->
      <div class="lg:col-span-3 bg-white rounded-xl border border-[#DCDFF2] flex flex-col min-h-0 overflow-hidden">
        <div class="px-2.5 py-1.5 border-b border-[#DCDFF2] font-extrabold text-[11px] uppercase tracking-wider text-[#6B5B7B] shrink-0">
          Upload &amp; Wall
        </div>

        <div class="flex-1 overflow-y-auto p-2 space-y-2">
          <!-- Batch Upload Panel -->
          <div class="p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2] space-y-2">
            <div class="font-extrabold flex items-center gap-1.5">
              <PhCloudArrowUp weight="duotone" class="w-4 h-4 text-[#911CCB]" /> Upload Foto
            </div>

            <label class="block p-2.5 rounded-lg border-2 border-dashed border-[#DCDFF2] hover:border-[#911CCB] bg-white text-center cursor-pointer">
              <div class="font-extrabold text-[#661190]">
                {{ pendingFiles.length ? `${pendingFiles.length} foto dipilih` : '+ Pilih Foto' }}
              </div>
              <input ref="fileInputRef" type="file" accept="image/jpeg,image/png,image/webp" multiple class="hidden" @change="onFilesSelected" />
            </label>

            <div v-if="pendingFiles.length" class="flex items-center justify-between px-2 py-1 rounded bg-[#F3E8FF] text-[#661190] font-bold text-[10px]">
              <span class="truncate">{{ pendingFiles.map((f) => f.name).slice(0, 2).join(', ') }}</span>
              <button type="button" class="text-rose-600 shrink-0 ml-1" @click="clearPendingFiles">Batal</button>
            </div>

            <div class="grid grid-cols-2 gap-1.5">
              <select v-model="uploadCategory" class="p-1.5 rounded-lg bg-white border border-[#DCDFF2] font-semibold text-[11px]">
                <option v-for="c in PHOTO_CATEGORIES" :key="c" :value="c">{{ c }}</option>
              </select>
              <input v-model="uploadUploader" type="text" placeholder="FG Andra" class="p-1.5 rounded-lg bg-white border border-[#DCDFF2] text-[11px]" />
            </div>

            <input v-model="uploadCaption" type="text" placeholder="Caption (opsional)..." class="w-full p-1.5 rounded-lg bg-white border border-[#DCDFF2] text-[11px]" />

            <div class="flex items-center justify-between gap-2">
              <label class="flex items-center gap-1.5 font-bold text-[11px]">
                <input v-model="uploadFeatured" type="checkbox" class="accent-[#661190]" /> Sorotan
              </label>
              <button
                type="button"
                :disabled="uploadingBatch || pendingFiles.length === 0"
                class="px-3 py-1.5 rounded-lg elok-purple-grad text-white font-extrabold disabled:opacity-50"
                @click="handleBatchUpload"
              >
                {{ uploadingBatch ? 'Upload...' : 'Upload' }}
              </button>
            </div>
          </div>

          <!-- Live Photo Wall Settings -->
          <div class="p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2] space-y-2">
            <div class="font-extrabold flex items-center gap-1.5">
              <PhTelevisionSimple weight="duotone" class="w-4 h-4 text-[#911CCB]" /> Photo Wall
            </div>
            <div class="grid grid-cols-2 gap-1.5">
              <select v-model="wallConfigDraft.wall_source_mode" class="p-1.5 rounded-lg bg-white border border-[#DCDFF2] font-semibold text-[11px]">
                <option value="ALL">Semua</option>
                <option value="FEATURED">Sorotan</option>
                <option value="OFFICIAL_FG">FG Resmi</option>
              </select>
              <select v-model="wallConfigDraft.wall_animation_style" class="p-1.5 rounded-lg bg-white border border-[#DCDFF2] font-semibold text-[11px]">
                <option value="POLAROID_PILE">Tumpuk Acak</option>
                <option value="MORPH_ZOOM">Grid Morph</option>
                <option value="PARALLAX_GLIDE">Grid Parallax</option>
                <option value="POLAROID_DROP">Grid Polaroid</option>
                <option value="CASCADE_RISE">Grid Cascade</option>
              </select>
              <select v-model="wallConfigDraft.wall_interval_sec" class="p-1.5 rounded-lg bg-white border border-[#DCDFF2] font-semibold text-[11px]">
                <option value="4">4 Detik</option>
                <option value="6">6 Detik</option>
                <option value="8">8 Detik</option>
                <option value="12">12 Detik</option>
              </select>
              <select v-model="wallConfigDraft.wall_grid_limit" class="p-1.5 rounded-lg bg-white border border-[#DCDFF2] font-semibold text-[11px]">
                <option value="4">4 Foto</option>
                <option value="6">6 Foto</option>
                <option value="8">8 Foto</option>
              </select>
            </div>
            <label class="flex items-center gap-1.5 font-bold text-[11px]">
              <input
                type="checkbox"
                :checked="wallConfigDraft.allow_audience_wall_spotlight === 'true'"
                class="accent-[#661190]"
                @change="wallConfigDraft.allow_audience_wall_spotlight = ($event.target as HTMLInputElement).checked ? 'true' : 'false'"
              />
              Spotlight Peserta
            </label>
            <button
              type="button"
              :disabled="savingWallConfig"
              class="w-full py-1.5 rounded-lg elok-purple-grad text-white font-extrabold disabled:opacity-60"
              @click="saveWallConfig"
            >
              Simpan Wall
            </button>
          </div>

          <!-- Arsip & Google Drive -->
          <div class="p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2] space-y-1.5">
            <div class="font-extrabold flex items-center gap-1.5">
              <PhArrowSquareOut weight="bold" class="w-3.5 h-3.5 text-[#661190]" /> Google Drive
            </div>
            <div class="flex items-center gap-1">
              <input v-model="gdriveUrlDraft" type="url" placeholder="https://drive.google.com/..." class="flex-1 min-w-0 p-1.5 rounded-lg bg-white border border-[#DCDFF2] text-[11px]" />
              <button type="button" :disabled="savingDrive" class="px-2.5 py-1.5 rounded-lg bg-[#2B0942] text-[#FDE68A] font-bold shrink-0" @click="saveDriveUrl">
                Simpan
              </button>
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
        <span>Foto: <strong class="text-[#2B0942] tabular-nums">{{ stats.total }}</strong> (FG {{ stats.official }} · Instan {{ stats.instan }})</span>
        <span>Sorotan: <strong class="text-[#2B0942] tabular-nums">{{ stats.featured }}</strong></span>
        <span class="hidden sm:inline">Reaksi: <strong class="text-[#2B0942] tabular-nums">{{ stats.totalReactions }}</strong></span>
      </div>
      <div class="text-[10px]">ElokHub · Studio Dokumentasi</div>
    </footer>

    <!-- MODAL EDIT METADATA FOTO -->
    <div v-if="editingPhoto" class="fixed inset-0 z-50 bg-black/55 backdrop-blur-xs flex items-center justify-center p-4" @click.self="editingPhoto = null">
      <div class="w-full max-w-md bg-white rounded-2xl border border-[#DCDFF2] p-5 space-y-3 shadow-2xl">
        <div class="flex items-center justify-between">
          <h3 class="font-extrabold text-sm">Edit Foto</h3>
          <button type="button" class="p-1 rounded-lg bg-[#F4F2FA]" @click="editingPhoto = null"><PhX weight="bold" class="w-4 h-4" /></button>
        </div>
        <img :src="editingPhoto.url" class="w-full h-44 object-cover rounded-xl border border-[#DCDFF2]" />
        <div class="grid grid-cols-2 gap-2">
          <input v-model="editingPhoto.uploader_name" type="text" placeholder="Pengunggah" class="p-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
          <select v-model="editingPhoto.category" class="p-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]">
            <option v-for="c in PHOTO_CATEGORIES" :key="c" :value="c">{{ c }}</option>
          </select>
        </div>
        <textarea v-model="editingPhoto.caption" rows="2" placeholder="Caption..." class="w-full p-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]"></textarea>
        <div class="flex items-center gap-4 font-bold">
          <label class="flex items-center gap-1.5"><input v-model="editingPhoto.is_approved" type="checkbox" class="accent-[#661190]" /> Tayang</label>
          <label class="flex items-center gap-1.5"><input v-model="editingPhoto.is_featured" type="checkbox" class="accent-[#661190]" /> Sorotan</label>
        </div>
        <div class="flex justify-end gap-2 pt-1">
          <button type="button" class="px-4 py-2 rounded-xl bg-[#F4F2FA] font-bold" @click="editingPhoto = null">Batal</button>
          <button type="button" class="px-4 py-2 rounded-xl elok-purple-grad text-white font-bold" @click="savePhotoEdit">Simpan</button>
        </div>
      </div>
    </div>

    <!-- MODAL TAMBAH / EDIT TEMPLATE PHOTOBOOTH -->
    <div v-if="showBoothModal" class="fixed inset-0 z-50 bg-black/55 backdrop-blur-xs flex items-center justify-center p-4" @click.self="showBoothModal = false">
      <div class="w-full max-w-md bg-white rounded-2xl border border-[#DCDFF2] p-5 space-y-3 shadow-2xl">
        <div class="flex items-center justify-between">
          <h3 class="font-extrabold text-sm">{{ boothForm.id ? 'Edit Template Booth' : 'Tambah Template Booth' }}</h3>
          <button type="button" class="p-1 rounded-lg bg-[#F4F2FA]" @click="showBoothModal = false"><PhX weight="bold" class="w-4 h-4" /></button>
        </div>

        <div class="space-y-2">
          <input v-model="boothForm.name" type="text" placeholder="Nama template (mis. Xpansion Gala)" class="w-full p-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2] font-semibold" />
          <input v-model="boothForm.subtitle" type="text" placeholder="Keterangan singkat (opsional)" class="w-full p-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />

          <div class="grid grid-cols-2 gap-2">
            <div v-if="boothForm.kind !== 'BUILTIN_XPANSION'">
              <label class="block text-[10px] font-bold text-[#6B5B7B] mb-1">Mode Bingkai</label>
              <select v-model="boothForm.kind" class="w-full p-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2] font-semibold">
                <option value="CUSTOM_OVERLAY">Overlay PNG Transparan</option>
                <option value="CUSTOM_BG">Latar Bingkai (Background)</option>
              </select>
            </div>
            <div :class="boothForm.kind === 'BUILTIN_XPANSION' ? 'col-span-2' : ''">
              <label class="block text-[10px] font-bold text-[#6B5B7B] mb-1">Layout Target</label>
              <select v-model="boothForm.layout_scope" class="w-full p-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2] font-semibold">
                <option value="ALL">Semua Layout</option>
                <option value="strip3">Khusus Strip 3 Foto (666×2000)</option>
                <option value="strip4">Khusus Strip 4 Foto (666×2000)</option>
                <option value="grid2x2">Khusus Grid 2×2 (1333×2000)</option>
                <option value="story1">Khusus Add Yours IG 9:16 (1125×2000)</option>
              </select>
            </div>
          </div>

          <div v-if="boothForm.kind !== 'BUILTIN_XPANSION'">
            <label class="block text-[10px] font-bold text-[#6B5B7B] mb-1">
              File Gambar Bingkai {{ boothForm.id ? '(opsional jika tidak ganti)' : '(wajib PNG/JPG/WebP)' }}
            </label>
            <label class="block p-3 rounded-xl border-2 border-dashed border-[#DCDFF2] hover:border-[#911CCB] bg-[#F4F2FA]/60 text-center cursor-pointer">
              <div class="font-extrabold text-[#661190]">
                {{ boothPendingFile ? boothPendingFile.name : '+ Pilih File Bingkai (PNG/JPG/WebP)' }}
              </div>
              <input ref="boothFileInput" type="file" accept="image/png,image/jpeg,image/webp" class="hidden" @change="onBoothFileChange" />
            </label>
          </div>

          <div class="grid grid-cols-2 gap-2">
            <div>
              <label class="block text-[10px] font-bold text-[#6B5B7B] mb-1">Warna Border Kiri</label>
              <div class="flex items-center gap-1.5">
                <input v-model="boothForm.border_start" type="color" class="w-9 h-8 rounded cursor-pointer border border-[#DCDFF2]" />
                <input v-model="boothForm.border_start" type="text" class="flex-1 min-w-0 p-1.5 rounded-lg bg-[#F4F2FA] border border-[#DCDFF2] font-mono text-[11px]" />
              </div>
            </div>
            <div>
              <label class="block text-[10px] font-bold text-[#6B5B7B] mb-1">Warna Border Kanan</label>
              <div class="flex items-center gap-1.5">
                <input v-model="boothForm.border_end" type="color" class="w-9 h-8 rounded cursor-pointer border border-[#DCDFF2]" />
                <input v-model="boothForm.border_end" type="text" class="flex-1 min-w-0 p-1.5 rounded-lg bg-[#F4F2FA] border border-[#DCDFF2] font-mono text-[11px]" />
              </div>
            </div>
          </div>

          <label class="flex items-center gap-2 font-bold pt-1">
            <input v-model="boothForm.is_default" type="checkbox" class="accent-[#661190]" />
            Jadikan template default untuk peserta
          </label>
        </div>

        <div class="flex justify-end gap-2 pt-1">
          <button type="button" class="px-4 py-2 rounded-xl bg-[#F4F2FA] font-bold" @click="showBoothModal = false">Batal</button>
          <button type="button" :disabled="savingBooth" class="px-4 py-2 rounded-xl elok-purple-grad text-white font-bold disabled:opacity-60" @click="submitBoothTemplate">
            {{ savingBooth ? 'Menyimpan...' : 'Simpan' }}
          </button>
        </div>
      </div>
    </div>

    <!-- MODAL TARGET MOMEN -->
    <div v-if="showNewCheckModal" class="fixed inset-0 z-50 bg-black/55 backdrop-blur-xs flex items-center justify-center p-4" @click.self="showNewCheckModal = false">
      <div class="w-full max-w-md bg-white rounded-2xl border border-[#DCDFF2] p-5 space-y-2.5 shadow-2xl">
        <div class="flex items-center justify-between">
          <h3 class="font-extrabold text-sm">{{ newCheckForm.id ? 'Edit Target' : 'Tambah Target' }}</h3>
          <button type="button" class="p-1 rounded-lg bg-[#F4F2FA]" @click="showNewCheckModal = false"><PhX weight="bold" class="w-4 h-4" /></button>
        </div>
        <input v-model="newCheckForm.title" type="text" placeholder="Nama momen..." class="w-full p-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
        <div class="grid grid-cols-2 gap-2">
          <input v-model="newCheckForm.pic_name" type="text" placeholder="PIC" class="p-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
          <input v-model="newCheckForm.due_date" type="text" placeholder="Waktu" class="p-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
        </div>
        <textarea v-model="newCheckForm.notes" rows="2" placeholder="Catatan..." class="w-full p-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]"></textarea>
        <div class="flex justify-end gap-2 pt-1">
          <button type="button" class="px-4 py-2 rounded-xl bg-[#F4F2FA] font-bold" @click="showNewCheckModal = false">Batal</button>
          <button type="button" class="px-4 py-2 rounded-xl elok-purple-grad text-white font-bold" @click="submitNewDocCheck">Simpan</button>
        </div>
      </div>
    </div>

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
