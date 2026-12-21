<script setup lang="ts">
import { ref, computed, watch, onMounted, onUnmounted } from 'vue'
import { useRouter } from 'vue-router'
import { useAdminStore } from '../../stores/admin'
import { useEventStore } from '../../stores/event'
import { useTheme } from '../../composables/useTheme'
import { useSoundEngine } from '../../composables/useSoundEngine'
import { apiRequest } from '../../api/client'
import type { QuizPayload } from '../../types/elok'
import {
  STAGE_BG_PRESETS,
  getStageBackdropGradient,
  getStageBackdropTint,
  type StageBgPresetId,
} from '../../utils/stageThemes'
import stageBgPpt from '../../assets/brand/stage_bg_ppt.png'
import elokOfficialLogo from '../../assets/brand/elok_official_logo.png'
import xpansionHeroImg from '../../assets/brand/xpansion_hero.png'
import Venue3DOperatorTab from '../../components/Venue3DOperatorTab.vue'
import SoundDeskOperatorTab from '../../components/SoundDeskOperatorTab.vue'
import {
  PhAperture,
  PhArrowCounterClockwise,
  PhArrowsClockwise,
  PhBroadcast,
  PhCalendarCheck,
  PhCamera,
  PhCaretLeft,
  PhCaretRight,
  PhCheckCircle,
  PhClock,
  PhCloudArrowUp,
  PhCube,
  PhDownloadSimple,
  PhEye,
  PhEyeSlash,
  PhFileXls,
  PhImage,
  PhImages,
  PhKeyboard,
  PhMegaphone,
  PhMonitorPlay,
  PhNote,
  PhPalette,
  PhPause,
  PhPencilSimple,
  PhPlay,
  PhPlus,
  PhPresentation,
  PhSignOut,
  PhSlidersHorizontal,
  PhSparkle,
  PhTimer,
  PhTrash,
  PhTrophy,
  PhX,
  PhSun,
  PhMoon,
  PhSpeakerHigh,
  PhMicrophoneStage,
  PhStop,
} from '@phosphor-icons/vue'

const router = useRouter()
const adminStore = useAdminStore()
const eventStore = useEventStore()
const { isDark, toggleTheme } = useTheme()
const sound = useSoundEngine()

type StudioTab = 'slides' | 'theme' | 'rundown' | 'quiz' | 'venue3d' | 'audio'
const studioTab = ref<StudioTab>('slides')
const layerSubTab = ref<'launching' | 'banner' | 'bg'>('launching')
const showTimerAdvanced = ref(false)
const showSlideImport = ref(false)
const showRundownManage = ref(false)
const showQuizManage = ref(false)

const stageMode = ref('PPT_SLIDE')
const customCue = ref('')
const syncStageWithRundown = ref(false)

// Custom Timer Controls
const customMinutes = ref(15)
const customSeconds = ref(0)
const customTimerTitle = ref('')

// Real-Time Stage Background & Banner
const uploadingBg = ref(false)
const bgInputRef = ref<HTMLInputElement | null>(null)
const customSlideBadge = ref('PENGUMUMAN')
const customSlideTitle = ref('COFFEE BREAK')
const customSlideSubtitle = ref('Silakan nikmati hidangan yang telah disiapkan panitia.')

// Reusable Custom Grand Launching Form
const launchForm = ref({
  kicker: 'GRAND LAUNCHING',
  preTitle: 'DENGAN BANGGA MELUNCURKAN',
  title: 'ELOK 2027 XPANSION',
  subtitle: 'Grand Launching · Company Vision · Strategic Direction',
  countdownFrom: 3,
})
const uploadingLaunchLogo = ref(false)
const launchLogoInputRef = ref<HTMLInputElement | null>(null)
const savingLaunchConfig = ref(false)

// Multi-Format Deck Importer (.pptx + Exported Slide Images)
interface PendingPPTFile {
  file: File
  title: string
}
const pendingPPTFiles = ref<PendingPPTFile[]>([])
const pendingImageFiles = ref<File[]>([])
const imageDeckTitle = ref('Deck Slide Full HD')
const applyPPTThemeOnImport = ref(true)
const isDragging = ref(false)
const importingDeck = ref(false)
const importProgressText = ref('')
const activePPTDeckId = ref<number>(0)
const activePPTSlideNum = ref<number>(1)
const fileInputRef = ref<HTMLInputElement | null>(null)

const editingSlide = ref<{
  id: number
  slide_number: number
  badge: string
  title: string
  subtitle: string
  bulletsText: string
  notes: string
  layout_hint: string
} | null>(null)

// Rundown Excel Import & Inline Form
const rundownImportMode = ref<'replace' | 'append'>('replace')
const importingRundown = ref(false)
const rundownFileRef = ref<HTMLInputElement | null>(null)
const newRundown = ref({
  day_label: 'Hari 1',
  start_time: '08.00',
  end_time: '08.30',
  duration_mins: 30,
  title: '',
  public_title: '',
})

// Quiz Studio: Excel Import + Direct Question Builder
const quizImportMode = ref<'replace' | 'append'>('replace')
const importingQuiz = ref(false)
const quizFileRef = ref<HTMLInputElement | null>(null)
const quizForm = ref({
  id: 0,
  sort_order: 0,
  question_text: '',
  option_a: '',
  option_b: '',
  option_c: '',
  option_d: '',
  correct_option: 'A' as 'A' | 'B' | 'C' | 'D',
  time_limit_sec: 20,
  points_base: 500,
})
const savingQuiz = ref(false)

const statusMsg = ref('')
const statusIsError = ref(false)
const nowMs = ref(Date.now())
const quizLiveState = ref<QuizPayload | null>(null)
const wallSummary = ref({ photos: 0, resolutions: 0 })
let opTicker: number | null = null

const remSec = computed(() => {
  const st = eventStore.timer
  if (st.status === 'RUNNING' && st.ends_at_unix_ms > 0) {
    return Math.max(0, Math.ceil((st.ends_at_unix_ms - nowMs.value) / 1000))
  }
  return Math.max(0, st.remaining_sec || 0)
})

const formattedTime = computed(() => {
  const m = Math.floor(remSec.value / 60)
  const s = remSec.value % 60
  return `${String(m).padStart(2, '0')}:${String(s).padStart(2, '0')}`
})

const timerProgressPct = computed(() => {
  const total = eventStore.timer.duration_sec || 1
  return Math.min(100, Math.max(0, (remSec.value / total) * 100))
})

const activeRundownIndex = computed(() => adminStore.rundown.findIndex((r) => r.is_active))
const activeRundown = computed(() => {
  if (activeRundownIndex.value >= 0) return adminStore.rundown[activeRundownIndex.value]
  return adminStore.rundown[0] || null
})
const nextRundown = computed(() => {
  const list = adminStore.rundown
  if (!list.length) return null
  if (activeRundownIndex.value >= 0 && activeRundownIndex.value + 1 < list.length) {
    return list[activeRundownIndex.value + 1]
  }
  return null
})

const activeSessionLabel = computed(() => {
  if (activeRundown.value) {
    return `${activeRundown.value.start_time} · ${activeRundown.value.public_title || activeRundown.value.title}`
  }
  return eventStore.timer.session_title || 'Sesi Acara'
})

const currentPPTSlide = computed(() => {
  return adminStore.activePPTSlides.find((s) => s.slide_number === activePPTSlideNum.value) || adminStore.activePPTSlides[0] || null
})

const activeBgPreset = computed(() => eventStore.stage?.bg_preset || 'ROYAL_PURPLE')
const activeBgGradient = computed(() => getStageBackdropGradient(activeBgPreset.value))
const activeBgTint = computed(() => getStageBackdropTint(activeBgPreset.value))
const activeBgImageURL = computed(() => eventStore.stage?.bg_image_url || '')
const activeBgOverlayAlpha = computed(() => eventStore.stage?.bg_overlay_alpha ?? 45)
const hideStageTimer = computed(() => Boolean(eventStore.stage?.hide_stage_timer))
const isFullBleedPreview = computed(
  () =>
    stageMode.value === 'PPT_SLIDE' &&
    currentPPTSlide.value?.layout_hint === 'FULL_IMAGE' &&
    Boolean(currentPPTSlide.value?.image_url)
)

const launchCountdownSteps = computed(() => {
  const n = Math.min(10, Math.max(3, launchForm.value.countdownFrom || 3))
  return Array.from({ length: n }, (_, i) => n - i)
})

function notify(msg: string, isError = false) {
  statusMsg.value = msg
  statusIsError.value = isError
  setTimeout(() => {
    if (statusMsg.value === msg) statusMsg.value = ''
  }, 5000)
}

function syncLaunchFormFromStage() {
  const st = eventStore.stage
  if (!st) return
  if (st.launch_kicker) launchForm.value.kicker = st.launch_kicker
  if (st.launch_pre_title) launchForm.value.preTitle = st.launch_pre_title
  if (st.launch_title) launchForm.value.title = st.launch_title
  if (st.launch_subtitle) launchForm.value.subtitle = st.launch_subtitle
  if (st.launch_countdown_from) launchForm.value.countdownFrom = st.launch_countdown_from
}

function enqueueMixedFiles(fileList: FileList | null | undefined) {
  if (!fileList || fileList.length === 0) return
  let skipped = 0
  const addedImgs: File[] = []
  for (let i = 0; i < fileList.length; i++) {
    const f = fileList.item(i)
    if (!f) continue
    const low = f.name.toLowerCase()
    if (low.endsWith('.pptx')) {
      const baseTitle = f.name.replace(/\.pptx$/i, '').replace(/_/g, ' ')
      if (!pendingPPTFiles.value.some((p) => p.file.name === f.name && p.file.size === f.size)) {
        pendingPPTFiles.value.push({ file: f, title: baseTitle })
      }
    } else if (low.endsWith('.png') || low.endsWith('.jpg') || low.endsWith('.jpeg') || low.endsWith('.webp')) {
      if (!pendingImageFiles.value.some((img) => img.name === f.name && img.size === f.size)) {
        addedImgs.push(f)
      }
    } else {
      skipped++
    }
  }
  if (addedImgs.length > 0) {
    pendingImageFiles.value = [...pendingImageFiles.value, ...addedImgs].sort((a, b) =>
      a.name.localeCompare(b.name, undefined, { numeric: true, sensitivity: 'base' })
    )
    if (imageDeckTitle.value === 'Deck Slide Full HD' && pendingImageFiles.value[0]) {
      const cleanName = pendingImageFiles.value[0].name.replace(/\.(png|jpe?g|webp)$/i, '').replace(/_/g, ' ')
      if (cleanName) imageDeckTitle.value = cleanName
    }
  }
  if (skipped > 0) {
    notify(`${skipped} file dilewati (gunakan .pptx atau gambar .png/.jpg/.webp)`, true)
  }
}

function onFileInputChange(e: Event) {
  const input = e.target as HTMLInputElement
  enqueueMixedFiles(input.files)
  if (fileInputRef.value) fileInputRef.value.value = ''
}

function onDropFiles(e: DragEvent) {
  isDragging.value = false
  enqueueMixedFiles(e.dataTransfer?.files)
}

function removePendingPPT(idx: number) {
  pendingPPTFiles.value.splice(idx, 1)
}

function clearPendingImages() {
  pendingImageFiles.value = []
}

async function refreshExtras() {
  try {
    const [qRes, wRes] = await Promise.all([
      apiRequest<QuizPayload>('/api/public/quiz/state'),
      apiRequest<{ photos: any[]; resolutions: any[] }>('/api/public/wall'),
    ])
    quizLiveState.value = qRes.data
    wallSummary.value = {
      photos: wRes.data.photos?.length || 0,
      resolutions: wRes.data.resolutions?.length || 0,
    }
  } catch {
    // ignore transient fetch errors
  }
}

async function loadOperatorData() {
  await Promise.all([
    adminStore.fetchDashboard(),
    adminStore.fetchRundown(),
    adminStore.fetchQuizQuestions(),
    adminStore.fetchPPTDecks(),
    eventStore.fetchEventInfo(),
    refreshExtras(),
  ])
  if (eventStore.stage) {
    stageMode.value = eventStore.stage.mode
    if (eventStore.stage.ppt_slide_number) activePPTSlideNum.value = eventStore.stage.ppt_slide_number
    syncLaunchFormFromStage()
  }
  if (eventStore.timer?.duration_sec) {
    customMinutes.value = Math.floor(eventStore.timer.duration_sec / 60)
    customSeconds.value = eventStore.timer.duration_sec % 60
  }
  const stageDeckId = eventStore.stage?.ppt_deck_id || 0
  const matchedDeck =
    adminStore.pptDecks.find((d) => d.id === stageDeckId) || adminStore.pptDecks[0]
  if (matchedDeck?.id) {
    activePPTDeckId.value = matchedDeck.id
    try {
      await adminStore.fetchPPTDeck(matchedDeck.id)
    } catch {
      activePPTDeckId.value = 0
      activePPTSlideNum.value = 1
      adminStore.activePPTDeck = null
      adminStore.activePPTSlides = []
    }
  } else {
    activePPTDeckId.value = 0
    activePPTSlideNum.value = 1
    adminStore.activePPTDeck = null
    adminStore.activePPTSlides = []
  }
}

async function switchMode(mode: string) {
  try {
    const res = await adminStore.controlStage({ mode })
    stageMode.value = res?.mode || mode
    notify(`Layar /stage → ${stageMode.value.replace('_', ' ')}`)
  } catch (e: any) {
    notify(e.message || 'Gagal mengganti layar proyektor', true)
  }
}

async function applyBgPreset(presetId: StageBgPresetId) {
  try {
    await adminStore.controlStage({ bg_preset: presetId })
    const meta = STAGE_BG_PRESETS.find((p) => p.id === presetId)
    notify(`Background panggung → ${meta?.label || presetId}`)
  } catch (e: any) {
    notify(e.message || 'Gagal mengganti background panggung', true)
  }
}

async function onBgFilePicked(e: Event) {
  const file = (e.target as HTMLInputElement).files?.[0]
  if (!file) return
  uploadingBg.value = true
  try {
    await adminStore.uploadStageBackground(file)
    notify('Background gambar custom aktif real-time di semua layar!')
  } catch (err: any) {
    notify(err.message || 'Gagal mengunggah gambar background', true)
  } finally {
    uploadingBg.value = false
    if (bgInputRef.value) bgInputRef.value.value = ''
  }
}

async function updateBgOverlayAlpha(alpha: number) {
  try {
    await adminStore.controlStage({ bg_overlay_alpha: alpha })
  } catch (e: any) {
    notify(e.message || 'Gagal mengatur kontras latar', true)
  }
}

async function toggleStageHeaderTimer() {
  try {
    const nextHide = !hideStageTimer.value
    await adminStore.controlStage({ hide_stage_timer: nextHide })
    notify(nextHide ? 'Timer di header /stage disembunyikan' : 'Timer di header /stage ditampilkan')
  } catch (e: any) {
    notify(e.message || 'Gagal mengatur visibilitas timer', true)
  }
}

async function saveLaunchSettings() {
  savingLaunchConfig.value = true
  try {
    await adminStore.controlStage({
      launch_kicker: launchForm.value.kicker,
      launch_pre_title: launchForm.value.preTitle,
      launch_title: launchForm.value.title,
      launch_subtitle: launchForm.value.subtitle,
      launch_countdown_from: launchForm.value.countdownFrom,
    })
    notify('Pengaturan Grand Launching disimpan!')
  } catch (e: any) {
    notify(e.message || 'Gagal menyimpan pengaturan Grand Launching', true)
  } finally {
    savingLaunchConfig.value = false
  }
}

async function onLaunchLogoPicked(e: Event) {
  const file = (e.target as HTMLInputElement).files?.[0]
  if (!file) return
  uploadingLaunchLogo.value = true
  try {
    await adminStore.uploadLaunchingLogo(file)
    notify('Logo reveal Grand Launching diperbarui!')
  } catch (err: any) {
    notify(err.message || 'Gagal mengunggah logo launching', true)
  } finally {
    uploadingLaunchLogo.value = false
    if (launchLogoInputRef.value) launchLogoInputRef.value.value = ''
  }
}

async function clearLaunchLogo() {
  try {
    await adminStore.controlStage({ launch_logo_url: '' })
    notify('Logo gambar dihapus (memakai judul teks animasi)')
  } catch (e: any) {
    notify(e.message || 'Gagal menghapus logo', true)
  }
}

async function triggerLaunching(step: number) {
  try {
    const res = await adminStore.controlStage({
      mode: 'LAUNCHING',
      launch_step: step,
      launch_kicker: launchForm.value.kicker,
      launch_pre_title: launchForm.value.preTitle,
      launch_title: launchForm.value.title,
      launch_subtitle: launchForm.value.subtitle,
      launch_countdown_from: launchForm.value.countdownFrom,
    })
    stageMode.value = res?.mode || 'LAUNCHING'
    notify(step === 0 ? `LAUNCHING REVEAL: ${launchForm.value.title}!` : `Hitungan Mundur ${step}...`)
  } catch (e: any) {
    notify(e.message || 'Gagal menjalankan animasi launching', true)
  }
}

async function sendCustomSlide() {
  try {
    const res = await adminStore.controlStage({
      mode: 'CUSTOM_SLIDE',
      custom_badge: customSlideBadge.value,
      custom_title: customSlideTitle.value,
      custom_subtitle: customSlideSubtitle.value,
    })
    stageMode.value = res?.mode || 'CUSTOM_SLIDE'
    notify(`Slide pengumuman "${customSlideTitle.value}" ditayangkan`)
  } catch (e: any) {
    notify(e.message || 'Gagal menayangkan pengumuman kustom', true)
  }
}

function applyCustomPreset(badge: string, title: string, subtitle: string) {
  customSlideBadge.value = badge
  customSlideTitle.value = title
  customSlideSubtitle.value = subtitle
  sendCustomSlide()
}

async function selectPPTDeck(deckId: number) {
  try {
    activePPTDeckId.value = deckId
    activePPTSlideNum.value = 1
    await adminStore.fetchPPTDeck(deckId)
    await showPPTSlide(deckId, 1)
  } catch (e: any) {
    notify(e.message || 'Gagal memuat deck slide', true)
  }
}

async function handleApplyDeckTheme(deckId: number) {
  try {
    await adminStore.applyPPTDeckTheme(deckId)
    notify('Tema background panggung disamakan dengan file PPT ini!')
  } catch (e: any) {
    notify(e.message || 'Deck ini tidak memiliki gambar latar khusus', true)
  }
}

async function handleImportAllPending() {
  if (pendingPPTFiles.value.length === 0 && pendingImageFiles.value.length === 0) {
    notify('Pilih minimal 1 file .pptx atau kumpulan gambar slide!', true)
    return
  }
  importingDeck.value = true
  let lastDeckId = 0
  const summaryParts: string[] = []
  try {
    if (pendingPPTFiles.value.length > 0) {
      const total = pendingPPTFiles.value.length
      let slidesSum = 0
      let renderedCount = 0
      for (let i = 0; i < total; i++) {
        const item = pendingPPTFiles.value[i]
        if (!item) continue
        importProgressText.value = `Merender & mengimpor PPTX ${i + 1}/${total}: ${item.file.name}`
        const res = await adminStore.importPPT(item.file, item.title, applyPPTThemeOnImport.value)
        if (res?.deck?.id) lastDeckId = res.deck.id
        slidesSum += res.slides?.length || 0
        if (res.rendered_full) renderedCount++
      }
      pendingPPTFiles.value = []
      summaryParts.push(
        renderedCount > 0
          ? `${total} PPTX (${slidesSum} slide presisi Full HD)`
          : `${total} PPTX (${slidesSum} slide)`
      )
    }

    if (pendingImageFiles.value.length > 0) {
      importProgressText.value = `Mengimpor ${pendingImageFiles.value.length} slide gambar full...`
      const res = await adminStore.importPPTImages(pendingImageFiles.value, imageDeckTitle.value)
      if (res?.deck?.id) lastDeckId = res.deck.id
      const count = res.slides?.length || pendingImageFiles.value.length
      pendingImageFiles.value = []
      summaryParts.push(`1 Deck Gambar (${count} slide)`)
    }

    if (lastDeckId) {
      activePPTDeckId.value = lastDeckId
      activePPTSlideNum.value = 1
      await showPPTSlide(lastDeckId, 1)
    }
    notify(`Berhasil impor ${summaryParts.join(' & ')}!`)
  } catch (e: any) {
    notify(e.message || 'Gagal mengimpor materi slide', true)
  } finally {
    importingDeck.value = false
    importProgressText.value = ''
  }
}

async function showPPTSlide(deckId: number, slideNum: number) {
  try {
    activePPTDeckId.value = deckId
    activePPTSlideNum.value = slideNum
    const res = await adminStore.controlStage({
      mode: 'PPT_SLIDE',
      ppt_deck_id: deckId,
      ppt_slide_number: slideNum,
    })
    stageMode.value = res?.mode || 'PPT_SLIDE'
    const s = adminStore.activePPTSlides.find((x) => x.slide_number === slideNum)
    notify(`Slide ${slideNum}/${adminStore.activePPTSlides.length}${s?.title ? `: ${s.title}` : ''}`)
  } catch (e: any) {
    notify(e.message || 'Gagal menayangkan slide', true)
  }
}

async function stepPPTSlide(delta: number) {
  const total = adminStore.activePPTSlides.length
  if (!total || !activePPTDeckId.value) return
  const next = Math.min(total, Math.max(1, activePPTSlideNum.value + delta))
  await showPPTSlide(activePPTDeckId.value, next)
}

function openSlideEditor(s: any) {
  editingSlide.value = {
    id: s.id,
    slide_number: s.slide_number,
    badge: s.badge || '',
    title: s.title || '',
    subtitle: s.subtitle || '',
    bulletsText: (s.bullets || []).join('\n'),
    notes: s.notes || '',
    layout_hint: s.layout_hint || 'CONTENT',
  }
}

async function saveSlideEdit() {
  if (!editingSlide.value) return
  try {
    const bullets = editingSlide.value.bulletsText
      .split('\n')
      .map((line) => line.trim())
      .filter(Boolean)
    await adminStore.updatePPTSlide(editingSlide.value.id, {
      badge: editingSlide.value.badge,
      title: editingSlide.value.title,
      subtitle: editingSlide.value.subtitle,
      bullets,
      notes: editingSlide.value.notes,
      layout_hint: editingSlide.value.layout_hint,
    })
    editingSlide.value = null
    notify('Isi slide diperbarui!')
  } catch (e: any) {
    notify(e.message || 'Gagal menyimpan slide', true)
  }
}

async function removePPTDeck(deckId: number) {
  if (!confirm('Hapus deck slide ini beserta seluruh isinya?')) return
  try {
    await adminStore.deletePPTDeck(deckId)
    if (adminStore.pptDecks.length > 0) {
      await selectPPTDeck(adminStore.pptDecks[0].id)
    } else {
      activePPTDeckId.value = 0
      activePPTSlideNum.value = 1
    }
    notify('Deck slide dihapus')
  } catch (e: any) {
    notify(e.message || 'Gagal menghapus deck', true)
  }
}

async function activateRundownSession(item: any) {
  if (!item) return
  try {
    await apiRequest(`/api/admin/rundown/${item.id}/activate`, { method: 'POST' }, adminStore.token)
    const sec = (item.duration_mins || 15) * 60
    await adminStore.controlTimekeeper({
      action: 'set_session',
      session_title: item.public_title || item.title,
      pic_label: item.pic_label,
      duration_sec: sec,
    })
    customMinutes.value = Math.floor(sec / 60)
    customSeconds.value = sec % 60
    await adminStore.fetchRundown()
    if (syncStageWithRundown.value) {
      await switchMode('LIVE_AGENDA')
    }
    notify(`Sesi timer aktif: ${item.start_time} · ${item.title}`)
  } catch (e: any) {
    notify(e.message || 'Gagal berpindah sesi rundown', true)
  }
}

async function stepRundown(delta: number) {
  const list = adminStore.rundown
  if (!list.length) return
  const curr = activeRundownIndex.value >= 0 ? activeRundownIndex.value : 0
  const targetIdx = Math.min(list.length - 1, Math.max(0, curr + delta))
  if (targetIdx === curr && activeRundownIndex.value >= 0) return
  await activateRundownSession(list[targetIdx])
}

async function applyCustomTimerDuration(mins?: number, secs = 0) {
  const m = mins !== undefined ? mins : Number(customMinutes.value) || 0
  const s = mins !== undefined ? secs : Number(customSeconds.value) || 0
  const totalSec = Math.max(0, m * 60 + s)
  if (totalSec <= 0) {
    notify('Masukkan durasi timer minimal 1 detik!', true)
    return
  }
  customMinutes.value = Math.floor(totalSec / 60)
  customSeconds.value = totalSec % 60
  try {
    await adminStore.controlTimekeeper({
      action: 'set_duration',
      duration_sec: totalSec,
      session_title: customTimerTitle.value.trim(),
    })
    notify(`Durasi timer diatur menjadi ${Math.floor(totalSec / 60)}m ${totalSec % 60}d`)
  } catch (e: any) {
    notify(e.message || 'Gagal mengatur durasi timer', true)
  }
}

async function runTimer(payload: Record<string, any>, msg: string) {
  try {
    await adminStore.controlTimekeeper(payload)
    notify(msg)
  } catch (e: any) {
    notify(e.message || 'Gagal mengontrol timer', true)
  }
}

// Excel Template Downloader & Importers for Rundown & Quiz
async function downloadTemplateXLSX(kind: 'rundown' | 'quiz') {
  try {
    const res = await fetch(`/api/admin/templates/${kind}.xlsx`, {
      headers: { Authorization: `Bearer ${adminStore.token}` },
    })
    if (!res.ok) throw new Error('Gagal mengunduh template')
    const blob = await res.blob()
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = `template_${kind}_elokhub.xlsx`
    document.body.appendChild(a)
    a.click()
    a.remove()
    URL.revokeObjectURL(url)
    notify(`Template ${kind}.xlsx diunduh`)
  } catch (e: any) {
    notify(e.message || 'Gagal mengunduh template Excel', true)
  }
}

async function onRundownFilePicked(e: Event) {
  const file = (e.target as HTMLInputElement).files?.[0]
  if (!file) return
  importingRundown.value = true
  try {
    const res = await adminStore.importRundownFile(file, rundownImportMode.value)
    notify(`Berhasil impor ${res.inserted} sesi rundown ke sistem!`)
  } catch (err: any) {
    notify(err.message || 'Gagal mengimpor file rundown', true)
  } finally {
    importingRundown.value = false
    if (rundownFileRef.value) rundownFileRef.value.value = ''
  }
}

async function addSingleRundown() {
  if (!newRundown.value.title.trim()) {
    notify('Judul kegiatan wajib diisi!', true)
    return
  }
  try {
    await adminStore.createRundownItem({ ...newRundown.value, is_public: true })
    newRundown.value.title = ''
    newRundown.value.public_title = ''
    notify('Sesi rundown baru ditambahkan')
  } catch (e: any) {
    notify(e.message || 'Gagal menambah sesi rundown', true)
  }
}

async function removeRundownRow(item: { id: number; title: string }) {
  if (!confirm(`Hapus sesi "${item.title}" dari rundown?`)) return
  try {
    await adminStore.deleteRundownItem(item.id)
    notify('Sesi rundown dihapus')
  } catch (e: any) {
    notify(e.message || 'Gagal menghapus sesi rundown', true)
  }
}

async function onQuizFilePicked(e: Event) {
  const file = (e.target as HTMLInputElement).files?.[0]
  if (!file) return
  importingQuiz.value = true
  try {
    const res = await adminStore.importQuizFile(file, quizImportMode.value)
    await refreshExtras()
    notify(`Berhasil impor ${res.inserted} soal quiz ke Bank Soal!`)
  } catch (err: any) {
    notify(err.message || 'Gagal mengimpor file soal quiz', true)
  } finally {
    importingQuiz.value = false
    if (quizFileRef.value) quizFileRef.value.value = ''
  }
}

function editQuizQuestionRow(q: any) {
  quizForm.value = {
    id: q.id,
    sort_order: q.sort_order || 0,
    question_text: q.question_text || '',
    option_a: q.option_a || '',
    option_b: q.option_b || '',
    option_c: q.option_c || '',
    option_d: q.option_d || '',
    correct_option: q.correct_option || 'A',
    time_limit_sec: q.time_limit_sec || 20,
    points_base: q.points_base || 500,
  }
}

function resetQuizForm() {
  quizForm.value = {
    id: 0,
    sort_order: 0,
    question_text: '',
    option_a: '',
    option_b: '',
    option_c: '',
    option_d: '',
    correct_option: 'A',
    time_limit_sec: 20,
    points_base: 500,
  }
}

async function saveQuizQuestionDirect() {
  if (!quizForm.value.question_text.trim()) {
    notify('Isi pertanyaan quiz terlebih dahulu!', true)
    return
  }
  savingQuiz.value = true
  try {
    await adminStore.saveQuizQuestion({ ...quizForm.value })
    await refreshExtras()
    notify(quizForm.value.id ? 'Soal quiz diperbarui' : 'Soal quiz baru berhasil ditambahkan!')
    resetQuizForm()
  } catch (e: any) {
    notify(e.message || 'Gagal menyimpan soal quiz', true)
  } finally {
    savingQuiz.value = false
  }
}

async function deleteQuizRow(id: number) {
  if (!confirm('Hapus soal quiz ini?')) return
  try {
    await adminStore.deleteQuizQuestion(id)
    await refreshExtras()
    notify('Soal quiz dihapus')
  } catch (e: any) {
    notify(e.message || 'Gagal menghapus soal quiz', true)
  }
}

async function runQuiz(action: string, qId = 0, msg = 'Quiz diperbarui') {
  try {
    await adminStore.controlQuiz(action, qId)
    if (action === 'open_question' || action === 'show_leaderboard' || action === 'reveal_answer') {
      if (stageMode.value !== 'QUIZ_LIVE') {
        await switchMode('QUIZ_LIVE')
      }
    }
    await refreshExtras()
    notify(msg)
  } catch (e: any) {
    notify(e.message || 'Gagal mengontrol quiz', true)
  }
}

function handleKeydown(e: KeyboardEvent) {
  const target = e.target as HTMLElement | null
  const tag = target?.tagName
  if (tag === 'INPUT' || tag === 'TEXTAREA' || tag === 'SELECT' || target?.isContentEditable) return
  if (e.ctrlKey || e.metaKey || e.altKey) return

  const isNext = e.key === 'ArrowRight' || e.key === 'PageDown'
  const isPrev = e.key === 'ArrowLeft' || e.key === 'PageUp'
  if ((isNext || isPrev) && adminStore.activePPTSlides.length > 0) {
    e.preventDefault()
    // Never yank the projector out of Quiz/Launching/Timer etc. with a stray
    // arrow or clicker press: slide navigation only works while PPT is live.
    if (stageMode.value !== 'PPT_SLIDE') {
      notify('Tombol panah hanya aktif saat proyektor di mode Slide PPT. Tayangkan slide dulu dari panel PPT.', true)
      return
    }
    stepPPTSlide(isNext ? 1 : -1)
    return
  }
  // Space on a focused button already "clicks" it; don't also toggle the timer.
  if (e.code === 'Space' && tag !== 'BUTTON' && tag !== 'A') {
    e.preventDefault()
    if (eventStore.timer.status === 'RUNNING') {
      runTimer({ action: 'pause' }, 'Timer dijeda (Spasi)')
    } else {
      runTimer({ action: 'start' }, 'Timer dimulai (Spasi)')
    }
  }
}

async function handleUnauthorized() {
  await adminStore.logout()
  router.replace('/admin/login?redirect=/operator')
}

async function handleLogout() {
  await adminStore.logout()
  router.push('/')
}

onMounted(async () => {
  if (!adminStore.isAuthenticated) {
    router.replace('/admin/login?redirect=/operator')
    return
  }
  window.addEventListener('elokhub:unauthorized', handleUnauthorized)
  window.addEventListener('keydown', handleKeydown)
  try {
    await loadOperatorData()
    eventStore.connectSSE({
      onStageUpdated: () => {
        if (eventStore.stage) {
          stageMode.value = eventStore.stage.mode
          if (eventStore.stage.ppt_deck_id) activePPTDeckId.value = eventStore.stage.ppt_deck_id
          if (eventStore.stage.ppt_slide_number) activePPTSlideNum.value = eventStore.stage.ppt_slide_number
          syncLaunchFormFromStage()
        }
      },
      onQuizUpdated: async () => {
        await Promise.all([refreshExtras(), adminStore.fetchQuizQuestions()])
      },
      onWallUpdated: refreshExtras,
      onTimerUpdated: () => adminStore.fetchRundown(),
      onSettingsUpdated: () => adminStore.fetchRundown(),
      onVenueUpdated: () => adminStore.fetchVenueSpaces(),
      onAudioUpdated: () => adminStore.fetchAudioTracks(),
      onPPTUpdated: async () => {
        await adminStore.fetchPPTDecks()
        const validDeck =
          adminStore.pptDecks.find((d) => d.id === activePPTDeckId.value) || adminStore.pptDecks[0]
        if (validDeck?.id) {
          activePPTDeckId.value = validDeck.id
          try {
            await adminStore.fetchPPTDeck(validDeck.id)
          } catch {
            adminStore.activePPTDeck = null
            adminStore.activePPTSlides = []
          }
        } else {
          activePPTDeckId.value = 0
          activePPTSlideNum.value = 1
          adminStore.activePPTDeck = null
          adminStore.activePPTSlides = []
        }
      },
    })
    opTicker = window.setInterval(() => {
      if (eventStore.timer.status === 'RUNNING') {
        nowMs.value = Date.now()
      }
    }, 350)
  } catch (e: any) {
    notify(e?.message || 'Sebagian data operator gagal dimuat', true)
  }
})

const stageModeLabel = computed(() => {
  const map: Record<string, string> = {
    WELCOME: 'Welcome',
    RUNDOWN_DAY1: 'Rundown H1',
    RUNDOWN_DAY2: 'Rundown H2',
    PPT_SLIDE: 'Slide',
    LIVE_AGENDA: 'Sesi',
    TIMER_FOCUS: 'Timer',
    PHOTO_WALL: 'Photo Wall',
    QUIZ_LIVE: 'Quiz',
    LAUNCHING: 'Launching',
    CUSTOM_SLIDE: 'Banner',
  }
  return map[stageMode.value] || stageMode.value
})

const timerStatusLabel = computed(() => {
  const s = eventStore.timer.status
  return s === 'RUNNING' ? 'Jalan' : s === 'PAUSED' ? 'Jeda' : 'Siap'
})

const quizStatusLabel = computed(() => {
  const s = quizLiveState.value?.state.status || 'IDLE'
  const map: Record<string, string> = {
    IDLE: 'Siap',
    QUESTION_OPEN: 'Soal Dibuka',
    ANSWER_REVEALED: 'Jawaban Dibuka',
    LEADERBOARD: 'Klasemen',
  }
  return map[s] || s
})

// Optional Auto-Cue Audio Hooks (Bell on Timer 00:00 & Launching Stinger)
watch(
  () => remSec.value,
  (next, prev) => {
    if (sound.autoCueTimerBell.value && prev > 0 && next === 0 && eventStore.timer.status === 'RUNNING') {
      if (sound.outputTarget.value !== 'stage') sound.playSynthSfx('bell')
      if (sound.outputTarget.value !== 'operator') {
        adminStore.sendAudioCue({ action: 'play_synth', synth: 'bell' }).catch(() => {})
      }
    }
  }
)

watch(
  () => `${eventStore.stage?.mode || ''}:${eventStore.stage?.launch_step ?? ''}`,
  (next, prev) => {
    if (!sound.autoCueLaunching.value || !next.startsWith('LAUNCHING:') || next === prev) return
    const step = Number(eventStore.stage?.launch_step ?? 0)
    const synthKey = step === 0 ? 'launching' : 'countdown'
    if (sound.outputTarget.value !== 'stage') sound.playSynthSfx(synthKey)
    if (sound.outputTarget.value !== 'operator') {
      adminStore.sendAudioCue({ action: 'play_synth', synth: synthKey }).catch(() => {})
    }
  }
)

onUnmounted(() => {
  window.removeEventListener('elokhub:unauthorized', handleUnauthorized)
  window.removeEventListener('keydown', handleKeydown)
  if (opTicker) clearInterval(opTicker)
})
</script>

<template>
  <div
    class="min-h-[100dvh] p-3 sm:p-6 pb-20 overflow-x-hidden transition-colors duration-300"
    :class="isDark ? 'elok-studio-dark' : 'elok-grid-bg text-[#2B0942]'"
  >
    <div class="max-w-7xl mx-auto space-y-4">
      <!-- Top Studio Director Header -->
      <header style="--d: 0ms" class="elok-card-in bg-white rounded-2xl border border-[#DCDFF2] p-4 shadow-xs space-y-3">
        <div class="flex flex-wrap items-center justify-between gap-3">
          <div class="flex items-center gap-3 min-w-0">
            <div class="w-10 h-10 rounded-xl elok-purple-grad text-white flex items-center justify-center shrink-0 shadow-xs">
              <PhMonitorPlay weight="duotone" class="elok-float w-5 h-5" />
            </div>
            <div class="min-w-0">
              <h1 class="text-base sm:text-lg font-extrabold truncate">Operator</h1>
            </div>
          </div>

          <div class="flex flex-wrap items-center gap-2 w-full sm:w-auto">
            <button
              type="button"
              :title="isDark ? 'Tema Terang' : 'Tema Gelap'"
              class="px-3 py-2 rounded-xl border border-[#DCDFF2] bg-white hover:bg-[#F4F2FA] text-[#661190] text-xs font-bold flex items-center gap-1.5 whitespace-nowrap"
              @click="toggleTheme"
            >
              <PhSun v-if="isDark" weight="duotone" class="w-4 h-4 text-[#FFCB80]" />
              <PhMoon v-else weight="duotone" class="w-4 h-4" />
              <span>{{ isDark ? 'Terang' : 'Gelap' }}</span>
            </button>
            <RouterLink
              to="/acara"
              class="px-3 py-2 rounded-xl bg-[#F4F2FA] hover:bg-[#E9D5FF]/60 text-[#661190] text-xs font-bold flex items-center gap-1.5 whitespace-nowrap"
            >
              <PhCalendarCheck weight="duotone" class="w-4 h-4" /> Acara
            </RouterLink>
            <RouterLink
              to="/dokumentasi"
              class="px-3 py-2 rounded-xl bg-[#F4F2FA] hover:bg-[#E9D5FF]/60 text-[#661190] text-xs font-bold flex items-center gap-1.5 whitespace-nowrap"
            >
              <PhCamera weight="duotone" class="w-4 h-4" /> Dokumentasi
            </RouterLink>
            <RouterLink
              to="/admin"
              class="px-3 py-2 rounded-xl bg-[#F4F2FA] hover:bg-[#E9D5FF]/60 text-[#661190] text-xs font-bold flex items-center gap-1.5 whitespace-nowrap"
            >
              <PhSlidersHorizontal weight="duotone" class="w-4 h-4" /> Panel
            </RouterLink>
            <button
              @click="handleLogout"
              class="px-3 py-2 rounded-xl border border-[#DCDFF2] hover:bg-rose-50 hover:text-rose-700 text-[#6B5B7B] text-xs font-bold flex items-center gap-1.5 whitespace-nowrap"
            >
              <PhSignOut weight="duotone" class="w-4 h-4" /> Keluar
            </button>
          </div>
        </div>

        <div class="pt-3 border-t border-[#DCDFF2]/70 flex flex-wrap items-center justify-between gap-2 text-xs">
          <div class="flex flex-wrap items-center gap-2 w-full sm:w-auto">
            <RouterLink
              to="/stage"
              target="_blank"
              class="px-3.5 py-2 rounded-xl elok-purple-grad text-white font-bold flex items-center justify-center gap-1.5 shadow-xs whitespace-nowrap w-full sm:w-auto"
            >
              <PhMonitorPlay weight="duotone" class="w-4 h-4" /> Proyektor
            </RouterLink>
            <div class="flex flex-wrap items-center rounded-xl bg-[#F4F2FA] p-1 gap-1 border border-[#DCDFF2]/80 w-full sm:w-auto">
              <RouterLink to="/wall" target="_blank" class="px-2.5 py-1.5 rounded-lg hover:bg-white text-[#661190] font-bold flex items-center gap-1.5 whitespace-nowrap">
                <PhAperture weight="duotone" class="w-3.5 h-3.5" /> Photo Wall
              </RouterLink>
              <RouterLink to="/stage-timer" target="_blank" class="px-2.5 py-1.5 rounded-lg hover:bg-white text-[#661190] font-bold flex items-center gap-1.5 whitespace-nowrap">
                <PhTimer weight="duotone" class="w-3.5 h-3.5" /> Timer
              </RouterLink>
              <RouterLink to="/stage-quiz" target="_blank" class="px-2.5 py-1.5 rounded-lg hover:bg-white text-[#661190] font-bold flex items-center gap-1.5 whitespace-nowrap">
                <PhTrophy weight="duotone" class="w-3.5 h-3.5" /> Quiz
              </RouterLink>
            </div>
          </div>

          <div class="flex items-center gap-2 px-3 py-1.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2] text-[11px] font-bold text-[#661190]">
            <PhKeyboard weight="duotone" class="w-4 h-4" />
            <span>←/→ Slide · Spasi Timer</span>
          </div>
        </div>
      </header>

      <!-- Main Studio Grid: Left Control Tower (5 Cols) + Right 4-Tab Studio (7 Cols) -->
      <div class="grid grid-cols-1 lg:grid-cols-12 gap-4 text-xs items-start">
        <!-- LEFT 5 COLS: Live Stage Mirror + Custom Timer & Rundown Controller -->
        <div class="elok-stagger lg:col-span-5 space-y-4">
          <!-- 1. WYSIWYG Live Stage Monitor -->
          <div class="bg-white rounded-2xl border border-[#DCDFF2] p-4 space-y-3 shadow-xs">
            <div class="flex flex-wrap items-center justify-between gap-2">
              <div class="font-extrabold text-sm flex items-center gap-2">
                <span class="w-7 h-7 rounded-lg bg-emerald-50 text-emerald-600 flex items-center justify-center">
                  <PhBroadcast weight="duotone" class="w-4 h-4" />
                </span>
                <span>Pratinjau</span>
              </div>
              <div class="flex items-center gap-1.5">
                <span class="px-2.5 py-1 rounded-lg bg-[#F3E8FF] text-[#661190] font-extrabold text-[11px]">
                  {{ stageModeLabel }}
                </span>
              </div>
            </div>

            <!-- 16:9 Live Mirror Screen -->
            <div
              class="stage-ppt-theme aspect-video rounded-2xl flex flex-col justify-between text-white relative overflow-hidden transition-all duration-950"
              :class="isFullBleedPreview ? 'p-0 border border-[#DCDFF2] bg-[#060818]' : 'p-3 sm:p-4 border-2 border-[#F5CB5C]/85'"
              :style="isFullBleedPreview ? undefined : { background: activeBgGradient }"
            >
              <template v-if="!isFullBleedPreview">
                <template v-if="activeBgPreset === 'CUSTOM_IMAGE' && activeBgImageURL">
                  <img :src="activeBgImageURL" class="absolute inset-0 w-full h-full object-cover pointer-events-none" alt="Preview Stage BG" />
                  <div
                    class="absolute inset-0 pointer-events-none"
                    :style="{ background: `rgba(7, 10, 36, ${Math.min(0.9, Math.max(0, activeBgOverlayAlpha / 100))})` }"
                  ></div>
                </template>
                <template v-else>
                  <img :src="stageBgPpt" class="absolute inset-0 w-full h-full object-cover pointer-events-none" alt="" />
                  <div
                    v-if="activeBgTint !== 'transparent'"
                    class="absolute inset-0 pointer-events-none"
                    :style="{ backgroundColor: activeBgTint, mixBlendMode: 'color' }"
                  ></div>
                </template>

                <!-- Preview Inner Frame & 4-Point Stars -->
                <div class="pointer-events-none absolute inset-1.5 border border-[#B6C0EA]/35 z-[2]"></div>
                <div class="pointer-events-none absolute inset-0 z-[2] overflow-hidden">
                  <svg class="star-twinkle absolute top-[14%] left-[6%] w-3 h-3 text-[#FFF6C6]" viewBox="0 0 24 24" fill="currentColor" style="animation-delay: 0s">
                    <path d="M12 1L14.3 9.7L23 12L14.3 14.3L12 23L9.7 14.3L1 12L9.7 9.7L12 1Z" />
                  </svg>
                  <svg class="star-twinkle absolute top-[18%] right-[7%] w-3.5 h-3.5 text-[#FFF6C6]" viewBox="0 0 24 24" fill="currentColor" style="animation-delay: 0.9s">
                    <path d="M12 1L14.3 9.7L23 12L14.3 14.3L12 23L9.7 14.3L1 12L9.7 9.7L12 1Z" />
                  </svg>
                  <svg class="star-twinkle absolute bottom-[20%] left-[9%] w-2.5 h-2.5 text-[#F5CB5C]" viewBox="0 0 24 24" fill="currentColor" style="animation-delay: 1.7s">
                    <path d="M12 1L14.3 9.7L23 12L14.3 14.3L12 23L9.7 14.3L1 12L9.7 9.7L12 1Z" />
                  </svg>
                  <svg class="star-twinkle absolute bottom-[22%] right-[10%] w-3 h-3 text-[#FFF6C6]" viewBox="0 0 24 24" fill="currentColor" style="animation-delay: 2.4s">
                    <path d="M12 1L14.3 9.7L23 12L14.3 14.3L12 23L9.7 14.3L1 12L9.7 9.7L12 1Z" />
                  </svg>
                </div>

                <!-- Preview Header Bar -->
                <div class="relative z-10 flex items-center justify-between gap-2 text-[10px] font-bold tracking-wider text-[#FDE68A] shrink-0">
                  <img :src="elokOfficialLogo" alt="ELOK" class="h-4 w-auto object-contain shrink-0" />
                  <div class="flex items-center gap-1.5 min-w-0">
                    <span
                      v-if="!hideStageTimer"
                      class="px-2 py-0.5 rounded bg-[#090D30]/80 border border-[#6D79B8]/60 text-[#E8EEFF] font-semibold truncate max-w-[170px]"
                    >
                      {{ activeSessionLabel }}
                    </span>
                    <span class="px-2 py-0.5 rounded bg-white/10 shrink-0">{{ stageModeLabel }}</span>
                  </div>
                </div>
              </template>

              <!-- Floating Full-Bleed Preview Badge only when Timer Running or Flash Cue active -->
              <div
                v-if="isFullBleedPreview && (eventStore.timer.flash_cue_text || (!hideStageTimer && eventStore.timer.status === 'RUNNING'))"
                class="absolute top-2 right-2 z-20 flex items-center gap-1 pointer-events-none"
              >
                <span
                  v-if="eventStore.timer.flash_cue_text"
                  class="px-2 py-0.5 rounded-full bg-[#FB4E6B] text-white font-extrabold text-[9px]"
                >
                  {{ eventStore.timer.flash_cue_text }}
                </span>
                <span
                  v-if="!hideStageTimer && eventStore.timer.status === 'RUNNING'"
                  class="px-2 py-0.5 rounded-full bg-[#090D30]/85 border border-[#F5CB5C]/60 text-[#FDE68A] font-bold text-[9px]"
                >
                  {{ formattedTime }}
                </span>
              </div>

              <!-- Preview Active Canvas -->
              <Transition name="mini-morph" mode="out-in">
                <div
                  :key="`${stageMode}-${activePPTDeckId}-${activePPTSlideNum}-${activeRundown?.id || 0}-${eventStore.stage?.launch_step || 0}-${eventStore.stage?.custom_title || ''}-${eventStore.stage?.launch_title || ''}`"
                  class="relative z-10 min-h-0 flex-1 flex flex-col justify-center overflow-hidden"
                  :class="isFullBleedPreview ? 'p-0' : 'my-auto py-1'"
                >
                  <template v-if="stageMode === 'PPT_SLIDE'">
                    <div v-if="!currentPPTSlide" class="text-center space-y-1 px-2">
                      <div class="text-sm font-black text-[#F5CB5C]">Belum ada slide</div>
                      <div class="text-[11px] text-[#E8EEFF]">Import slide di kanan untuk mulai.</div>
                    </div>
                    <div
                      v-else-if="currentPPTSlide.layout_hint === 'FULL_IMAGE' && currentPPTSlide.image_url"
                      class="h-full w-full flex items-center justify-center bg-[#060818]"
                    >
                      <img
                        :src="currentPPTSlide.image_url"
                        :alt="currentPPTSlide.title"
                        class="w-full h-full object-contain"
                      />
                    </div>
                    <div v-else class="h-full flex flex-col justify-center gap-1.5 px-1">
                      <div class="text-center space-y-0.5 shrink-0">
                        <div class="text-[9px] font-extrabold text-[#67E8F9] uppercase tracking-wider truncate">
                          {{ currentPPTSlide.badge || adminStore.activePPTDeck?.title || 'DECK PPT' }} · SLIDE {{ activePPTSlideNum }}/{{ adminStore.activePPTSlides.length || 1 }}
                        </div>
                        <div class="font-ppt-serif text-sm sm:text-base font-bold text-[#F5CB5C] leading-tight line-clamp-1">
                          {{ currentPPTSlide.title }}
                        </div>
                        <div v-if="currentPPTSlide.subtitle" class="text-[10px] text-[#E8EEFF] line-clamp-1">
                          {{ currentPPTSlide.subtitle }}
                        </div>
                      </div>

                      <div
                        v-if="(currentPPTSlide.bullets && currentPPTSlide.bullets.length) || currentPPTSlide.image_url"
                        class="grid gap-1.5 min-h-0 overflow-y-auto pr-0.5 items-start"
                        :class="currentPPTSlide.image_url ? 'grid-cols-12' : 'grid-cols-1'"
                      >
                        <div
                          v-if="currentPPTSlide.bullets && currentPPTSlide.bullets.length"
                          class="grid gap-1"
                          :class="[
                            currentPPTSlide.image_url ? 'col-span-8' : 'col-span-12',
                            !currentPPTSlide.image_url && currentPPTSlide.bullets.length >= 12
                              ? 'grid-cols-3'
                              : !currentPPTSlide.image_url && currentPPTSlide.bullets.length >= 4
                                ? 'grid-cols-2'
                                : 'grid-cols-1',
                          ]"
                        >
                          <div
                            v-for="(item, idx) in currentPPTSlide.bullets"
                            :key="idx"
                            class="px-1.5 py-1 rounded-lg bg-[#090D30]/80 border border-[#F5CB5C]/40 flex items-start gap-1 text-left"
                          >
                            <span class="w-3.5 h-3.5 rounded bg-[#F5CB5C] text-[#2B0942] text-[8px] font-black flex items-center justify-center shrink-0 mt-0.5">
                              {{ idx + 1 }}
                            </span>
                            <span class="text-[9px] leading-tight font-semibold text-white line-clamp-2">{{ item }}</span>
                          </div>
                        </div>
                        <div
                          v-if="currentPPTSlide.image_url"
                          :class="currentPPTSlide.bullets?.length ? 'col-span-4' : 'col-span-12'"
                          class="flex items-center justify-center"
                        >
                          <img
                            :src="currentPPTSlide.image_url"
                            class="max-h-24 w-auto rounded-lg border border-[#F5CB5C]/60 object-contain bg-[#090D30]/70 p-0.5"
                          />
                        </div>
                      </div>
                    </div>
                  </template>

                  <template v-else-if="stageMode === 'LIVE_AGENDA'">
                    <div class="grid grid-cols-12 gap-2 px-1 items-stretch">
                      <div class="col-span-8 p-2.5 rounded-xl bg-[#0E1442]/90 border border-[#F5CB5C]/75 space-y-1.5 text-left">
                        <div class="flex items-center justify-between text-[9px] font-extrabold text-[#FFF1B8]">
                          <span>SEKARANG</span>
                          <span class="text-[#FDE68A]">{{ activeRundown ? `${activeRundown.start_time} – ${activeRundown.end_time}` : 'LIVE' }}</span>
                        </div>
                        <div class="font-ppt-serif text-xs sm:text-sm font-bold text-[#F5CB5C] line-clamp-2">
                          {{ eventStore.timer.session_title || activeRundown?.public_title || activeRundown?.title }}
                        </div>
                        <div class="flex items-center justify-end text-[10px]">
                          <span class="font-ppt-num font-black text-sm text-white">{{ formattedTime }}</span>
                        </div>
                        <div class="h-1.5 rounded-full bg-white/10 overflow-hidden">
                          <div class="h-full bg-[#F5CB5C]" :style="{ width: `${timerProgressPct}%` }"></div>
                        </div>
                      </div>
                      <div class="col-span-4 p-2.5 rounded-xl bg-[#141B50]/85 border border-[#F5CB5C]/50 flex flex-col justify-between text-left">
                        <div class="text-[9px] font-extrabold text-[#67E8F9]">BERIKUTNYA</div>
                        <div class="text-[11px] font-bold text-white line-clamp-3">
                          {{ nextRundown?.public_title || nextRundown?.title || 'Sesi Selanjutnya' }}
                        </div>
                        <div class="text-[9px] font-extrabold text-[#F5CB5C] tabular-nums">
                          {{ nextRundown ? `${nextRundown.start_time} WIB` : '' }}
                        </div>
                      </div>
                    </div>
                  </template>

                  <template v-else-if="stageMode === 'LAUNCHING'">
                    <div class="text-center space-y-1 px-2">
                      <div class="text-[9px] font-extrabold tracking-[0.25em] text-[#FFF1B8]">
                        {{ eventStore.stage?.launch_kicker || launchForm.kicker }}
                      </div>
                      <div v-if="(eventStore.stage?.launch_step || 0) > 0" class="font-ppt-num text-5xl font-bold text-[#F5CB5C]">
                        {{ eventStore.stage?.launch_step }}
                      </div>
                      <img
                        v-else-if="eventStore.stage?.launch_logo_url"
                        :src="eventStore.stage?.launch_logo_url"
                        class="h-14 w-auto object-contain mx-auto"
                      />
                      <img
                        v-else-if="!(eventStore.stage?.launch_title) || eventStore.stage?.launch_title.toUpperCase().includes('XPANSION')"
                        :src="xpansionHeroImg"
                        class="h-14 w-auto object-contain mx-auto"
                      />
                      <div v-else class="font-ppt-serif text-xl font-black text-[#F5CB5C] line-clamp-1">
                        {{ eventStore.stage?.launch_title }}
                      </div>
                    </div>
                  </template>

                  <template v-else-if="stageMode === 'CUSTOM_SLIDE'">
                    <div class="text-center space-y-1 px-3">
                      <div class="inline-block px-2.5 py-0.5 rounded-full bg-[#090D30]/80 border border-[#F5CB5C]/70 text-[9px] font-extrabold text-[#F5CB5C]">
                        {{ eventStore.stage?.custom_badge || 'PENGUMUMAN' }}
                      </div>
                      <div class="font-ppt-serif text-lg font-bold text-[#F5CB5C] line-clamp-1">{{ eventStore.stage?.custom_title || 'PENGUMUMAN' }}</div>
                      <div class="text-[11px] text-[#E8EEFF] line-clamp-2">{{ eventStore.stage?.custom_subtitle }}</div>
                    </div>
                  </template>

                  <template v-else-if="stageMode === 'TIMER_FOCUS'">
                    <div class="text-center space-y-1 px-2">
                      <div class="font-ppt-serif text-xs font-bold text-[#FDE68A] truncate">{{ activeSessionLabel }}</div>
                      <div class="font-ppt-num text-4xl font-bold tabular-nums">{{ formattedTime }}</div>
                      <div class="max-w-xs mx-auto h-1.5 rounded-full bg-white/10 overflow-hidden">
                        <div class="h-full bg-[#F5CB5C]" :style="{ width: `${timerProgressPct}%` }"></div>
                      </div>
                    </div>
                  </template>

                  <template v-else-if="stageMode === 'PHOTO_WALL'">
                    <div class="text-center space-y-1">
                      <div class="font-ppt-serif text-lg font-bold text-[#F5CB5C]">Live Photo Wall</div>
                      <div class="text-xs text-[#E8EEFF]">{{ wallSummary.photos }} Foto · {{ wallSummary.resolutions }} Resolusi</div>
                    </div>
                  </template>

                  <template v-else-if="stageMode === 'QUIZ_LIVE'">
                    <div class="text-center space-y-1 px-2">
                      <div class="text-sm font-extrabold text-[#F5CB5C]">Quiz · {{ quizStatusLabel }}</div>
                      <div class="text-xs text-[#E8EEFF] line-clamp-2">
                        {{ quizLiveState?.active_question?.question_text || 'Siap memulai quiz' }}
                      </div>
                    </div>
                  </template>

                  <template v-else-if="stageMode === 'RUNDOWN_DAY1' || stageMode === 'RUNDOWN_DAY2'">
                    <div class="text-center space-y-1 px-2">
                      <div class="font-ppt-serif text-lg font-bold text-[#F5CB5C]">
                        {{ stageMode === 'RUNDOWN_DAY1' ? 'Rundown Hari Pertama' : 'Rundown Hari Kedua' }}
                      </div>
                      <div class="text-xs text-[#E8EEFF]">
                        Menampilkan jadwal {{ stageMode === 'RUNDOWN_DAY1' ? 'Sabtu, 2 Jan 2027' : 'Minggu, 3 Jan 2027' }} di layar panggung
                      </div>
                    </div>
                  </template>

                  <template v-else>
                    <div class="text-center space-y-1.5">
                      <img :src="xpansionHeroImg" alt="ELOK 2027 XPANSION" class="h-14 w-auto object-contain mx-auto" />
                      <div class="font-ppt-serif text-xs font-bold text-[#FDE68A] truncate px-3">
                        {{ stageMode === 'WELCOME' ? 'Selamat Datang · ELOK 2027' : activeSessionLabel }}
                      </div>
                    </div>
                  </template>
                </div>
              </Transition>

              <!-- Preview Footer Bar -->
              <div v-if="!isFullBleedPreview" class="relative z-10 flex items-center justify-between gap-2 text-[10px] text-[#B6C0EA] shrink-0 pt-1 border-t border-white/10">
                <span class="flex items-center gap-1.5 truncate">
                  <span
                    class="w-1.5 h-1.5 rounded-full shrink-0"
                    :class="eventStore.timer.status === 'RUNNING' ? 'bg-emerald-400 animate-pulse' : 'bg-[#F5CB5C]'"
                  ></span>
                  <span class="font-ppt-num font-bold text-[#FDE68A]">{{ formattedTime }} · {{ timerStatusLabel }}</span>
                  <span v-if="hideStageTimer" class="px-1.5 py-0.2 rounded bg-white/15 text-[9px] text-white/90">Tersembunyi</span>
                </span>
                <span
                  class="shrink-0 truncate max-w-[160px]"
                  :class="eventStore.timer.flash_cue_text ? 'px-1.5 py-0.5 rounded bg-[#FB4E6B] text-white font-extrabold' : ''"
                >
                  {{ eventStore.timer.flash_cue_text || 'Proyektor Siap' }}
                </span>
              </div>
            </div>

            <!-- Slide Step Controls (Compact 1-word bar: < | Slide X/Y | >) -->
            <div class="flex items-center gap-2">
              <button
                @click="stepPPTSlide(-1)"
                :disabled="!adminStore.activePPTSlides.length"
                title="Slide Sebelumnya"
                class="w-11 h-10 rounded-xl bg-[#F4F2FA] hover:bg-[#E9D5FF]/60 text-[#2B0942] font-bold flex items-center justify-center shrink-0 disabled:opacity-50"
              >
                <PhCaretLeft weight="bold" class="w-4 h-4" />
              </button>
              <div class="flex-1 text-center py-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2] font-extrabold text-xs text-[#661190] tabular-nums">
                Slide {{ adminStore.activePPTSlides.length ? `${activePPTSlideNum} / ${adminStore.activePPTSlides.length}` : '0 / 0' }}
              </div>
              <button
                @click="stepPPTSlide(1)"
                :disabled="!adminStore.activePPTSlides.length"
                title="Slide Berikutnya"
                class="w-11 h-10 rounded-xl elok-purple-grad text-white font-bold flex items-center justify-center shrink-0 disabled:opacity-50"
              >
                <PhCaretRight weight="bold" class="w-4 h-4" />
              </button>
            </div>

            <!-- Quick 8-Mode Stage Switcher -->
            <div class="pt-2 border-t border-[#DCDFF2] grid grid-cols-4 gap-1.5">
              <button
                @click="switchMode('WELCOME')"
                class="py-1.5 px-1.5 rounded-lg font-bold border text-center text-[11px]"
                :class="stageMode === 'WELCOME' ? 'bg-[#2B0942] text-[#FDE68A] border-transparent' : 'bg-[#F4F2FA] text-[#661190] border-[#DCDFF2]'"
              >
                Welcome
              </button>
              <button
                @click="switchMode('RUNDOWN_DAY1')"
                class="py-1.5 px-1.5 rounded-lg font-bold border text-center text-[11px]"
                :class="stageMode === 'RUNDOWN_DAY1' ? 'bg-[#2B0942] text-[#FDE68A] border-transparent' : 'bg-[#F4F2FA] text-[#661190] border-[#DCDFF2]'"
              >
                Rundown H1
              </button>
              <button
                @click="switchMode('RUNDOWN_DAY2')"
                class="py-1.5 px-1.5 rounded-lg font-bold border text-center text-[11px]"
                :class="stageMode === 'RUNDOWN_DAY2' ? 'bg-[#2B0942] text-[#FDE68A] border-transparent' : 'bg-[#F4F2FA] text-[#661190] border-[#DCDFF2]'"
              >
                Rundown H2
              </button>
              <button
                @click="activePPTDeckId ? showPPTSlide(activePPTDeckId, activePPTSlideNum) : switchMode('PPT_SLIDE')"
                class="py-1.5 px-1.5 rounded-lg font-bold border text-center text-[11px]"
                :class="stageMode === 'PPT_SLIDE' ? 'bg-[#2B0942] text-[#FDE68A] border-transparent' : 'bg-[#F4F2FA] text-[#661190] border-[#DCDFF2]'"
              >
                Slide
              </button>
              <button
                @click="switchMode('LIVE_AGENDA')"
                class="py-1.5 px-1.5 rounded-lg font-bold border text-center text-[11px]"
                :class="stageMode === 'LIVE_AGENDA' ? 'bg-[#2B0942] text-[#FDE68A] border-transparent' : 'bg-[#F4F2FA] text-[#661190] border-[#DCDFF2]'"
              >
                Sesi
              </button>
              <button
                @click="switchMode('TIMER_FOCUS')"
                class="py-1.5 px-1.5 rounded-lg font-bold border text-center text-[11px]"
                :class="stageMode === 'TIMER_FOCUS' ? 'bg-[#2B0942] text-[#FDE68A] border-transparent' : 'bg-[#F4F2FA] text-[#661190] border-[#DCDFF2]'"
              >
                Timer
              </button>
              <button
                @click="switchMode('PHOTO_WALL')"
                class="py-1.5 px-1.5 rounded-lg font-bold border text-center text-[11px]"
                :class="stageMode === 'PHOTO_WALL' ? 'bg-[#2B0942] text-[#FDE68A] border-transparent' : 'bg-[#F4F2FA] text-[#661190] border-[#DCDFF2]'"
              >
                Wall
              </button>
              <button
                @click="switchMode('QUIZ_LIVE')"
                class="py-1.5 px-1.5 rounded-lg font-bold border text-center text-[11px]"
                :class="stageMode === 'QUIZ_LIVE' ? 'bg-[#2B0942] text-[#FDE68A] border-transparent' : 'bg-[#F4F2FA] text-[#661190] border-[#DCDFF2]'"
              >
                Quiz
              </button>
            </div>

            <!-- Speaker Notes Box -->
            <div v-if="currentPPTSlide" class="p-3 rounded-xl bg-amber-50 border border-amber-200 space-y-1">
              <div class="text-[10px] font-extrabold uppercase text-amber-800 flex items-center gap-1.5">
                <PhNote weight="duotone" class="w-3.5 h-3.5" /> Catatan Pembicara (Slide {{ currentPPTSlide.slide_number }})
              </div>
              <p class="text-[11px] text-amber-950 whitespace-pre-line leading-relaxed">
                {{ currentPPTSlide.notes || 'Tidak ada catatan khusus pada slide ini.' }}
              </p>
            </div>
          </div>

          <!-- 2. Integrated Web Timer (Custom Duration + Rundown Session Sync) -->
          <div class="bg-white rounded-2xl border border-[#DCDFF2] p-4 space-y-3 shadow-xs">
            <div class="flex flex-wrap items-center justify-between gap-2">
              <h2 class="text-sm font-extrabold flex items-center gap-2">
                <span class="w-7 h-7 rounded-lg bg-[#F3E8FF] text-[#661190] flex items-center justify-center">
                  <PhClock weight="duotone" class="w-4 h-4" />
                </span>
                <span>Timer</span>
                <span class="font-ppt-num font-black text-sm text-[#661190] tabular-nums">{{ formattedTime }}</span>
              </h2>
              <div class="flex items-center gap-1.5">
                <button
                  type="button"
                  @click="showTimerAdvanced = !showTimerAdvanced"
                  class="px-2.5 py-1.5 rounded-lg border font-bold text-[11px]"
                  :class="showTimerAdvanced ? 'bg-[#F3E8FF] border-[#911CCB] text-[#661190]' : 'bg-[#F4F2FA] border-[#DCDFF2] text-[#6B5B7B]'"
                >
                  Atur
                </button>
                <button
                  @click="switchMode('LIVE_AGENDA')"
                  class="px-2.5 py-1.5 rounded-lg bg-[#F3E8FF] hover:bg-[#E9D5FF] text-[#661190] font-bold text-[11px] shrink-0"
                >
                  Tayangkan
                </button>
              </div>
            </div>

            <!-- Active Session Card -->
            <div class="p-3 rounded-xl bg-[#F3E8FF] border border-[#911CCB]/40 space-y-1">
              <div class="text-[10px] font-extrabold uppercase text-[#911CCB]">Sesi Aktif</div>
              <div class="font-extrabold text-[#2B0942]">
                {{ activeRundown ? `${activeRundown.start_time} · ${activeRundown.title}` : eventStore.timer.session_title }}
              </div>
              <div v-if="nextRundown" class="text-[11px] text-[#6B5B7B]">
                Berikutnya: <strong>{{ nextRundown.start_time }} · {{ nextRundown.title }}</strong> ({{ nextRundown.duration_mins }} mnt)
              </div>
            </div>

            <label class="flex items-center gap-2 text-[11px] font-semibold text-[#6B5B7B] cursor-pointer">
              <input v-model="syncStageWithRundown" type="checkbox" class="rounded border-[#DCDFF2] text-[#661190]" />
              <span>Otomatis tampilkan saat ganti sesi</span>
            </label>

            <!-- Compact 1-word Session Stepper: < | Sesi X/Y | > -->
            <div class="flex items-center gap-2">
              <button
                @click="stepRundown(-1)"
                title="Sesi Sebelumnya"
                class="w-11 h-9 rounded-xl border border-[#DCDFF2] hover:bg-[#F4F2FA] font-bold flex items-center justify-center shrink-0"
              >
                <PhCaretLeft weight="bold" class="w-4 h-4" />
              </button>
              <div class="flex-1 text-center py-1.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2] font-extrabold text-xs text-[#661190] tabular-nums">
                Sesi {{ adminStore.rundown.length ? `${activeRundownIndex >= 0 ? activeRundownIndex + 1 : 1} / ${adminStore.rundown.length}` : '0 / 0' }}
              </div>
              <button
                @click="stepRundown(1)"
                title="Sesi Berikutnya"
                class="w-11 h-9 rounded-xl elok-purple-grad text-white font-bold flex items-center justify-center shrink-0"
              >
                <PhCaretRight weight="bold" class="w-4 h-4" />
              </button>
            </div>

            <!-- Always-Ready Playback Controls -->
            <div class="grid grid-cols-5 gap-1.5">
              <button @click="runTimer({ action: 'start' }, 'Timer dimulai')" class="py-2 rounded-xl bg-emerald-600 text-white font-bold flex items-center justify-center" title="Mulai">
                <PhPlay weight="fill" class="w-4 h-4" />
              </button>
              <button @click="runTimer({ action: 'pause' }, 'Timer dijeda')" class="py-2 rounded-xl bg-amber-500 text-white font-bold flex items-center justify-center" title="Jeda">
                <PhPause weight="fill" class="w-4 h-4" />
              </button>
              <button @click="runTimer({ action: 'reset' }, 'Timer di-reset')" class="py-2 rounded-xl bg-[#F4F2FA] text-[#2B0942] font-bold flex items-center justify-center" title="Reset">
                <PhArrowCounterClockwise weight="bold" class="w-4 h-4" />
              </button>
              <button @click="runTimer({ action: 'adjust_sec', delta_sec: -60 }, '-1 menit')" class="py-2 rounded-xl border border-[#DCDFF2] font-bold">
                -1m
              </button>
              <button @click="runTimer({ action: 'adjust_sec', delta_sec: 60 }, '+1 menit')" class="py-2 rounded-xl border border-[#DCDFF2] font-bold">
                +1m
              </button>
            </div>

            <!-- Collapsible Custom Duration, Projector Visibility & Cue -->
            <div v-if="showTimerAdvanced" class="pt-3 border-t border-[#DCDFF2] space-y-2.5">
              <div class="flex flex-wrap gap-1.5">
                <button
                  v-for="m in [3, 5, 10, 15, 30]"
                  :key="m"
                  @click="applyCustomTimerDuration(m, 0)"
                  class="px-2.5 py-1 rounded-lg bg-[#F4F2FA] hover:bg-[#E9D5FF] text-[#661190] font-extrabold border border-[#DCDFF2]"
                >
                  {{ m }}m
                </button>
              </div>

              <div class="grid grid-cols-12 gap-1.5 items-center">
                <div class="col-span-3 flex items-center gap-1 bg-[#F4F2FA] border border-[#DCDFF2] rounded-xl px-2 py-1.5">
                  <input v-model.number="customMinutes" type="number" min="0" max="600" class="w-full bg-transparent font-extrabold text-center outline-none" />
                  <span class="text-[10px] font-bold text-[#6B5B7B]">m</span>
                </div>
                <div class="col-span-3 flex items-center gap-1 bg-[#F4F2FA] border border-[#DCDFF2] rounded-xl px-2 py-1.5">
                  <input v-model.number="customSeconds" type="number" min="0" max="59" class="w-full bg-transparent font-extrabold text-center outline-none" />
                  <span class="text-[10px] font-bold text-[#6B5B7B]">d</span>
                </div>
                <input
                  v-model="customTimerTitle"
                  placeholder="Label sesi..."
                  class="col-span-6 p-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]"
                />
              </div>

              <button
                @click="applyCustomTimerDuration()"
                class="w-full py-2 rounded-xl bg-[#2B0942] hover:opacity-95 text-[#FDE68A] font-extrabold"
              >
                Terapkan
              </button>

              <button
                @click="toggleStageHeaderTimer"
                class="w-full py-2 px-3 rounded-xl border font-bold flex items-center justify-center gap-2"
                :class="hideStageTimer ? 'bg-amber-50 border-amber-300 text-amber-800' : 'bg-[#F4F2FA] border-[#DCDFF2] text-[#661190]'"
              >
                <component :is="hideStageTimer ? PhEyeSlash : PhEye" weight="duotone" class="w-4 h-4 shrink-0" />
                <span class="truncate">{{ hideStageTimer ? 'Timer Proyektor: Sembunyi' : 'Timer Proyektor: Tampil' }}</span>
              </button>

              <div class="flex gap-1.5">
                <input v-model="customCue" placeholder="Pesan cue..." class="flex-1 min-w-0 p-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
                <button @click="runTimer({ action: 'flash_cue', flash_cue_text: customCue }, 'Cue terkirim')" class="px-3 py-2 rounded-xl bg-[#661190] text-white font-bold shrink-0">Kirim</button>
                <button v-if="eventStore.timer.flash_cue_text" @click="runTimer({ action: 'flash_cue', flash_cue_text: '' }, 'Cue dibersihkan')" class="px-2.5 py-2 rounded-xl bg-rose-100 text-rose-700 font-bold shrink-0">Hapus</button>
              </div>
            </div>
          </div>
        </div>

        <!-- RIGHT 7 COLS: Clean 4-Tab Studio Workspace (Zero Overflow, Spacious Cards) -->
        <div class="lg:col-span-7 space-y-4">
          <!-- Studio Navigation Tabs -->
          <div style="--d: 100ms" class="elok-card-in bg-white rounded-2xl border border-[#DCDFF2] p-1.5 grid grid-cols-3 sm:grid-cols-6 gap-1.5 shadow-xs">
            <button
              @click="studioTab = 'slides'"
              class="py-2.5 px-2 rounded-xl font-extrabold flex items-center justify-center gap-1.5 transition-all"
              :class="studioTab === 'slides' ? 'elok-purple-grad text-white shadow-xs' : 'text-[#6B5B7B] hover:bg-[#F4F2FA]'"
            >
              <PhPresentation weight="duotone" class="w-4 h-4 shrink-0" />
              <span>Slide</span>
            </button>
            <button
              @click="studioTab = 'theme'"
              class="py-2.5 px-2 rounded-xl font-extrabold flex items-center justify-center gap-1.5 transition-all"
              :class="studioTab === 'theme' ? 'elok-purple-grad text-white shadow-xs' : 'text-[#6B5B7B] hover:bg-[#F4F2FA]'"
            >
              <PhPalette weight="duotone" class="w-4 h-4 shrink-0" />
              <span>Layar</span>
            </button>
            <button
              @click="studioTab = 'rundown'"
              class="py-2.5 px-2 rounded-xl font-extrabold flex items-center justify-center gap-1.5 transition-all"
              :class="studioTab === 'rundown' ? 'elok-purple-grad text-white shadow-xs' : 'text-[#6B5B7B] hover:bg-[#F4F2FA]'"
            >
              <PhFileXls weight="duotone" class="w-4 h-4 shrink-0" />
              <span>Rundown</span>
            </button>
            <button
              @click="studioTab = 'quiz'"
              class="py-2.5 px-2 rounded-xl font-extrabold flex items-center justify-center gap-1.5 transition-all"
              :class="studioTab === 'quiz' ? 'elok-purple-grad text-white shadow-xs' : 'text-[#6B5B7B] hover:bg-[#F4F2FA]'"
            >
              <PhTrophy weight="duotone" class="w-4 h-4 shrink-0" />
              <span>Quiz</span>
            </button>
            <button
              @click="studioTab = 'venue3d'"
              class="py-2.5 px-2 rounded-xl font-extrabold flex items-center justify-center gap-1.5 transition-all"
              :class="studioTab === 'venue3d' ? 'elok-purple-grad text-white shadow-xs' : 'text-[#6B5B7B] hover:bg-[#F4F2FA]'"
            >
              <PhCube weight="duotone" class="w-4 h-4 shrink-0" />
              <span>Ruang 3D</span>
            </button>
            <button
              @click="studioTab = 'audio'"
              class="py-2.5 px-2 rounded-xl font-extrabold flex items-center justify-center gap-1.5 transition-all relative"
              :class="studioTab === 'audio' ? 'elok-purple-grad text-white shadow-xs' : 'text-[#6B5B7B] hover:bg-[#F4F2FA]'"
            >
              <PhSpeakerHigh weight="duotone" class="w-4 h-4 shrink-0" />
              <span>Audio</span>
              <span
                v-if="sound.bgmPlaying.value"
                class="w-2 h-2 rounded-full bg-emerald-400 animate-pulse shrink-0"
              ></span>
            </button>
          </div>

          <!-- Persistent Audio Mini-Bar when BGM active on another Studio Tab -->
          <div
            v-if="studioTab !== 'audio' && (sound.bgmPlaying.value || sound.isDucking.value)"
            class="bg-white rounded-2xl border border-[#DCDFF2] px-3.5 py-2 shadow-xs flex flex-wrap items-center justify-between gap-2 text-xs"
          >
            <div class="flex items-center gap-2 min-w-0">
              <span class="w-2 h-2 rounded-full bg-emerald-400 animate-pulse shrink-0"></span>
              <span class="font-extrabold text-[#2B0942] truncate">
                {{ sound.activeBgmTrack.value?.title || 'Audio Aktif' }}
              </span>
            </div>
            <div class="flex items-center gap-1.5 shrink-0">
              <button
                type="button"
                class="px-2.5 py-1 rounded-lg font-extrabold flex items-center gap-1 transition-colors"
                :class="sound.isDucking.value ? 'bg-amber-500 text-[#0A0D14]' : 'bg-[#F4F2FA] text-[#661190]'"
                @click="sound.setDucking(!sound.isDucking.value)"
              >
                <PhMicrophoneStage :size="13" weight="fill" />
                {{ sound.isDucking.value ? 'MC Aktif' : 'MC Bicara' }}
              </button>
              <button
                type="button"
                class="px-2.5 py-1 rounded-lg bg-rose-600 text-white font-extrabold flex items-center gap-1"
                @click="sound.fadeOutAll(2.0)"
              >
                <PhStop :size="12" weight="fill" /> Fade
              </button>
              <button
                type="button"
                class="px-2.5 py-1 rounded-lg border border-[#DCDFF2] font-bold text-[#661190]"
                @click="studioTab = 'audio'"
              >
                Buka
              </button>
            </div>
          </div>

          <!-- TAB 1: SLIDE -->
          <Transition name="elok-tab" mode="out-in">
          <div v-if="studioTab === 'slides'" key="tab-slides" class="elok-stagger space-y-4">
            <div v-if="showSlideImport || adminStore.pptDecks.length === 0" class="bg-white rounded-2xl border border-[#DCDFF2] p-5 space-y-3.5 shadow-xs">
              <div class="flex items-center justify-between gap-3">
                <div class="flex items-center gap-2.5">
                  <span class="w-8 h-8 rounded-xl bg-[#F3E8FF] text-[#661190] flex items-center justify-center shrink-0">
                    <PhCloudArrowUp weight="duotone" class="w-4 h-4" />
                  </span>
                  <h2 class="text-sm font-extrabold">Import Slide</h2>
                </div>
                <button v-if="adminStore.pptDecks.length > 0" type="button" @click="showSlideImport = false" class="p-1.5 rounded-lg bg-[#F4F2FA]">
                  <PhX weight="bold" class="w-4 h-4" />
                </button>
              </div>

              <label class="flex items-center gap-2 text-[11px] font-bold text-[#661190] cursor-pointer">
                <input v-model="applyPPTThemeOnImport" type="checkbox" class="rounded border-[#DCDFF2] text-[#661190]" />
                <span>Pakai background dari PPT</span>
              </label>

              <div
                @dragover.prevent="isDragging = true"
                @dragleave.prevent="isDragging = false"
                @drop.prevent="onDropFiles"
                class="p-5 rounded-2xl border-2 border-dashed transition-all text-center space-y-2.5"
                :class="isDragging ? 'border-[#911CCB] bg-[#F3E8FF]/60' : 'border-[#DCDFF2] bg-[#F4F2FA]/70'"
              >
                <div class="flex items-center justify-center gap-2.5 text-[#661190]">
                  <span class="w-10 h-10 rounded-2xl bg-white border border-[#DCDFF2] flex items-center justify-center shadow-2xs">
                    <PhPresentation weight="duotone" class="w-5 h-5" />
                  </span>
                  <span class="w-10 h-10 rounded-2xl bg-white border border-[#DCDFF2] flex items-center justify-center shadow-2xs">
                    <PhImages weight="duotone" class="w-5 h-5" />
                  </span>
                </div>
                <div class="font-bold text-[#2B0942]">
                  Seret file <span class="text-[#661190]">.pptx</span> atau kumpulan gambar slide <span class="text-[#661190]">.png/.jpg</span> ke sini
                </div>
                <input
                  ref="fileInputRef"
                  type="file"
                  accept=".pptx,.png,.jpg,.jpeg,.webp"
                  multiple
                  @change="onFileInputChange"
                  class="mx-auto block text-xs file:mr-3 file:py-2 file:px-4 file:rounded-xl file:border-0 file:font-bold file:bg-[#661190] file:text-white hover:file:opacity-90 cursor-pointer"
                />
              </div>

              <div v-if="pendingPPTFiles.length > 0 || pendingImageFiles.length > 0" class="space-y-2.5 pt-1">
                <div v-for="(item, idx) in pendingPPTFiles" :key="item.file.name + idx" class="p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2] flex flex-wrap items-center gap-2">
                  <span class="px-2 py-0.5 rounded bg-white text-[10px] font-black text-[#661190] border border-[#DCDFF2]">PPTX #{{ idx + 1 }}</span>
                  <span class="text-[11px] font-semibold text-[#6B5B7B] truncate max-w-[160px]" :title="item.file.name">{{ item.file.name }}</span>
                  <input v-model="item.title" placeholder="Nama deck PPT..." class="flex-1 min-w-[160px] p-1.5 px-2.5 rounded-lg bg-white border border-[#DCDFF2] font-bold" />
                  <button @click="removePendingPPT(idx)" class="p-1.5 rounded-lg text-rose-600 hover:bg-rose-50"><PhX weight="bold" class="w-4 h-4" /></button>
                </div>

                <div v-if="pendingImageFiles.length > 0" class="p-3 rounded-xl bg-[#F3E8FF]/60 border border-[#911CCB]/40 space-y-2">
                  <div class="flex items-center justify-between gap-2">
                    <span class="font-extrabold text-[#661190]">
                      Slide Gambar ({{ pendingImageFiles.length }} halaman)
                    </span>
                    <button @click="clearPendingImages" class="text-rose-600 font-bold hover:underline">Batal</button>
                  </div>
                  <input v-model="imageDeckTitle" placeholder="Nama Deck Slide Gambar..." class="w-full p-2 rounded-lg bg-white border border-[#DCDFF2] font-bold" />
                </div>

                <button
                  @click="handleImportAllPending"
                  :disabled="importingDeck"
                  class="w-full py-3 rounded-xl elok-purple-grad text-white font-extrabold flex items-center justify-center gap-2 shadow-sm disabled:opacity-60"
                >
                  <PhCloudArrowUp weight="duotone" class="w-4 h-4" />
                  {{ importingDeck ? importProgressText || 'Memproses...' : 'Import & Aktifkan Sekarang' }}
                </button>
              </div>
            </div>

            <!-- Deck List & Slide Grid -->
            <div class="bg-white rounded-2xl border border-[#DCDFF2] p-5 space-y-4 shadow-xs">
              <div class="flex flex-wrap items-center justify-between gap-2">
                <h2 class="text-sm font-extrabold flex items-center gap-2">
                  <span class="w-7 h-7 rounded-lg bg-[#F3E8FF] text-[#661190] flex items-center justify-center">
                    <PhPresentation weight="duotone" class="w-4 h-4" />
                  </span>
                  <span>Daftar Slide ({{ adminStore.pptDecks.length }})</span>
                </h2>
                <div class="flex items-center gap-1.5">
                  <button
                    type="button"
                    @click="showSlideImport = !showSlideImport"
                    class="px-3 py-1.5 rounded-xl elok-purple-grad text-white font-extrabold flex items-center gap-1"
                  >
                    <PhPlus weight="bold" class="w-3.5 h-3.5" /> Import
                  </button>
                </div>
              </div>

              <div v-if="adminStore.pptDecks.length === 0" class="p-8 rounded-2xl bg-[#F4F2FA] text-center text-[#6B5B7B] space-y-2">
                <div class="w-12 h-12 rounded-2xl bg-white border border-[#DCDFF2] flex items-center justify-center mx-auto text-[#911CCB]">
                  <PhPresentation weight="duotone" class="w-6 h-6" />
                </div>
                <div class="font-bold text-[#2B0942]">Belum ada deck slide yang diimpor</div>
                <div>Unggah file <span class="font-bold text-[#661190]">.pptx</span> atau slide gambar <span class="font-bold text-[#661190]">.png/.jpg</span> di atas.</div>
              </div>

              <template v-else>
                <div class="flex flex-wrap gap-2">
                  <div
                    v-for="d in adminStore.pptDecks"
                    :key="d.id"
                    class="inline-flex items-center rounded-xl border overflow-hidden"
                    :class="activePPTDeckId === d.id ? 'border-[#911CCB] bg-[#F3E8FF]' : 'border-[#DCDFF2] bg-[#F4F2FA]'"
                  >
                    <button @click="selectPPTDeck(d.id)" class="px-3 py-2 font-bold text-left flex items-center gap-1.5">
                      <component :is="d.original_name === 'IMAGE_DECK' ? PhImages : PhPresentation" weight="duotone" class="w-4 h-4 text-[#661190]" />
                      <span>{{ d.title }}</span>
                      <span class="px-1.5 py-0.5 rounded bg-white text-[10px] text-[#661190] border border-[#DCDFF2]">
                        {{ d.slide_count }} Slide
                      </span>
                    </button>
                    <button
                      v-if="d.theme_bg_url"
                      @click="handleApplyDeckTheme(d.id)"
                      class="px-2 py-2 text-[#661190] hover:bg-white/70 border-l border-[#DCDFF2]/70"
                      title="Terapkan Tema Latar dari File Ini"
                    >
                      <PhPalette weight="duotone" class="w-3.5 h-3.5" />
                    </button>
                    <button @click="removePPTDeck(d.id)" class="px-2 py-2 text-rose-600 hover:bg-rose-50 border-l border-[#DCDFF2]/70" title="Hapus Deck">
                      <PhTrash weight="duotone" class="w-3.5 h-3.5" />
                    </button>
                  </div>
                </div>

                <!-- Ordered Slide Cards Grid -->
                <div class="grid grid-cols-1 sm:grid-cols-2 gap-2.5 max-h-[480px] overflow-y-auto pr-1">
                  <div
                    v-for="s in adminStore.activePPTSlides"
                    :key="s.id"
                    class="p-3 rounded-2xl border transition-all flex flex-col justify-between gap-2 cursor-pointer"
                    :class="
                      stageMode === 'PPT_SLIDE' && activePPTSlideNum === s.slide_number
                        ? 'elok-purple-grad text-white border-transparent shadow-md'
                        : 'bg-[#F4F2FA] border-[#DCDFF2] hover:border-[#911CCB]'
                    "
                    @click="showPPTSlide(activePPTDeckId, s.slide_number)"
                  >
                    <div class="flex items-start justify-between gap-2">
                      <div class="min-w-0 flex-1">
                        <div class="flex items-center gap-1.5 mb-1">
                          <span
                            class="px-1.5 py-0.5 rounded text-[10px] font-black"
                            :class="stageMode === 'PPT_SLIDE' && activePPTSlideNum === s.slide_number ? 'bg-white/20 text-white' : 'bg-white text-[#661190] border border-[#DCDFF2]'"
                          >
                            Slide {{ s.slide_number }}
                          </span>
                          <span v-if="s.layout_hint === 'FULL_IMAGE'" class="text-[10px] font-bold opacity-85">· Full Desain</span>
                          <span v-else-if="s.image_url" class="text-[10px] font-bold opacity-80">· Ada Gambar</span>
                        </div>
                        <img
                          v-if="s.layout_hint === 'FULL_IMAGE' && s.image_url"
                          :src="s.image_url"
                          class="w-full h-24 object-cover rounded-xl border border-white/20 mb-1.5"
                        />
                        <div class="font-extrabold text-sm line-clamp-2">{{ s.title }}</div>
                        <div
                          v-if="s.subtitle"
                          class="text-[11px] line-clamp-1 mt-0.5"
                          :class="stageMode === 'PPT_SLIDE' && activePPTSlideNum === s.slide_number ? 'text-[#E9D5FF]' : 'text-[#6B5B7B]'"
                        >
                          {{ s.subtitle }}
                        </div>
                      </div>
                      <button
                        @click.stop="openSlideEditor(s)"
                        class="p-1.5 rounded-lg shrink-0"
                        :class="stageMode === 'PPT_SLIDE' && activePPTSlideNum === s.slide_number ? 'bg-white/20 text-white hover:bg-white/30' : 'bg-white text-[#661190] border border-[#DCDFF2] hover:bg-[#F3E8FF]'"
                        title="Edit Isi Slide"
                      >
                        <PhPencilSimple weight="duotone" class="w-3.5 h-3.5" />
                      </button>
                    </div>
                    <div
                      class="text-[10px] font-semibold"
                      :class="stageMode === 'PPT_SLIDE' && activePPTSlideNum === s.slide_number ? 'text-[#FDE68A]' : 'text-[#6B5B7B]'"
                    >
                      {{ s.bullets?.length ? `${s.bullets.length} poin isi` : s.layout_hint }}
                      <span v-if="s.notes"> · Ada catatan MC</span>
                    </div>
                  </div>
                </div>
              </template>
            </div>
          </div>

          <!-- TAB 2: LAYAR (3 Sub-Tabs: Launching | Banner | Background) -->
          <div v-else-if="studioTab === 'theme'" key="tab-theme" class="elok-stagger space-y-4">
            <div class="bg-white rounded-2xl border border-[#DCDFF2] p-1.5 grid grid-cols-3 gap-1.5 shadow-xs">
              <button
                type="button"
                @click="layerSubTab = 'launching'"
                class="py-2 px-3 rounded-xl font-extrabold flex items-center justify-center gap-1.5 transition-all"
                :class="layerSubTab === 'launching' ? 'elok-purple-grad text-white' : 'text-[#6B5B7B] hover:bg-[#F4F2FA]'"
              >
                <PhSparkle weight="duotone" class="w-4 h-4" /> Launching
              </button>
              <button
                type="button"
                @click="layerSubTab = 'banner'"
                class="py-2 px-3 rounded-xl font-extrabold flex items-center justify-center gap-1.5 transition-all"
                :class="layerSubTab === 'banner' ? 'elok-purple-grad text-white' : 'text-[#6B5B7B] hover:bg-[#F4F2FA]'"
              >
                <PhMegaphone weight="duotone" class="w-4 h-4" /> Banner
              </button>
              <button
                type="button"
                @click="layerSubTab = 'bg'"
                class="py-2 px-3 rounded-xl font-extrabold flex items-center justify-center gap-1.5 transition-all"
                :class="layerSubTab === 'bg' ? 'elok-purple-grad text-white' : 'text-[#6B5B7B] hover:bg-[#F4F2FA]'"
              >
                <PhPalette weight="duotone" class="w-4 h-4" /> Background
              </button>
            </div>

            <!-- Stage Atmosphere & Theme From File -->
            <div v-if="layerSubTab === 'bg'" class="bg-white rounded-2xl border border-[#DCDFF2] p-5 space-y-4 shadow-xs">
              <div class="flex flex-wrap items-center justify-between gap-3">
                <div class="flex items-start gap-2.5 min-w-0">
                  <span class="w-8 h-8 rounded-xl bg-[#F3E8FF] text-[#661190] flex items-center justify-center shrink-0">
                    <PhPalette weight="duotone" class="w-4 h-4" />
                  </span>
                  <div class="min-w-0">
                    <h2 class="text-sm font-extrabold">Background</h2>
                  </div>
                </div>
                <label class="px-3.5 py-2 rounded-xl elok-purple-grad text-white font-bold flex items-center gap-1.5 cursor-pointer hover:opacity-95 shadow-xs shrink-0">
                  <PhImage weight="duotone" class="w-4 h-4" />
                  <span>{{ uploadingBg ? 'Mengunggah...' : 'Upload Background' }}</span>
                  <input ref="bgInputRef" type="file" accept=".png,.jpg,.jpeg,.webp,.gif" @change="onBgFilePicked" class="hidden" />
                </label>
              </div>

              <div class="grid grid-cols-2 sm:grid-cols-4 gap-2.5">
                <button
                  v-for="preset in STAGE_BG_PRESETS"
                  :key="preset.id"
                  @click="applyBgPreset(preset.id)"
                  class="p-2.5 rounded-2xl border text-left transition-all space-y-2"
                  :class="activeBgPreset === preset.id ? 'border-[#911CCB] ring-2 ring-[#911CCB]/30 bg-[#F3E8FF]/60' : 'border-[#DCDFF2] bg-[#F4F2FA]/70 hover:border-[#911CCB]'"
                >
                  <div class="h-10 rounded-xl border border-[#F5CB5C]/70 bg-gradient-to-br shadow-inner" :class="preset.swatch"></div>
                  <div>
                    <div class="font-extrabold text-[11px] text-[#2B0942] leading-tight">{{ preset.label }}</div>
                    <div class="text-[10px] text-[#6B5B7B]">{{ preset.hint }}</div>
                  </div>
                </button>
              </div>

              <div v-if="activeBgImageURL" class="p-3 rounded-2xl bg-[#F4F2FA] border border-[#DCDFF2] flex flex-wrap items-center justify-between gap-3">
                <div class="flex items-center gap-2.5 min-w-0">
                  <img :src="activeBgImageURL" class="w-14 h-9 rounded-lg object-cover border border-[#911CCB]/40 shrink-0" />
                  <div class="min-w-0">
                    <div class="font-extrabold text-[#2B0942]">Gambar Tersimpan</div>
                    <div class="text-[10px] text-[#6B5B7B]">{{ activeBgPreset === 'CUSTOM_IMAGE' ? 'Aktif' : 'Siap dipakai' }}</div>
                  </div>
                </div>
                <div class="flex flex-wrap items-center gap-2.5">
                  <button v-if="activeBgPreset !== 'CUSTOM_IMAGE'" @click="applyBgPreset('CUSTOM_IMAGE')" class="px-3 py-1.5 rounded-lg bg-[#661190] text-white font-bold">
                    Pakai Gambar Ini
                  </button>
                  <div class="flex items-center gap-2 text-[11px] font-bold text-[#661190]">
                    <span>Gelap {{ activeBgOverlayAlpha }}%</span>
                    <input type="range" min="0" max="85" step="5" :value="activeBgOverlayAlpha" @change="(e) => updateBgOverlayAlpha(Number((e.target as HTMLInputElement).value))" class="w-24 accent-[#661190]" />
                  </div>
                </div>
              </div>

              <!-- Quick Theme From Imported Decks -->
              <div v-if="adminStore.pptDecks.some((d) => d.theme_bg_url)" class="pt-3 border-t border-[#DCDFF2] space-y-2">
                <div class="font-bold text-[#661190]">Tema dari Slide:</div>
                <div class="flex flex-wrap gap-2">
                  <button
                    v-for="d in adminStore.pptDecks.filter((x) => x.theme_bg_url)"
                    :key="d.id"
                    @click="handleApplyDeckTheme(d.id)"
                    class="px-3 py-1.5 rounded-xl bg-[#F4F2FA] hover:bg-[#E9D5FF] border border-[#DCDFF2] font-bold flex items-center gap-2"
                  >
                    <img :src="d.theme_bg_url" class="w-6 h-4 rounded object-cover border border-[#F5CB5C]/60" />
                    <span>Pakai Tema "{{ d.title }}"</span>
                  </button>
                </div>
              </div>
            </div>

            <!-- Reusable Custom Grand Launching Builder -->
            <div v-if="layerSubTab === 'launching'" class="bg-white rounded-2xl border border-[#DCDFF2] p-5 space-y-3.5 shadow-xs">
              <div class="flex flex-wrap items-center justify-between gap-2">
                <div class="flex items-start gap-2.5">
                  <span class="w-8 h-8 rounded-xl bg-[#2B0942] text-[#F5CB5C] flex items-center justify-center shrink-0">
                    <PhSparkle weight="duotone" class="w-4 h-4" />
                  </span>
                  <div>
                    <h2 class="text-sm font-extrabold">Grand Launching</h2>
                  </div>
                </div>
              </div>

              <div class="grid grid-cols-1 sm:grid-cols-2 gap-2.5">
                <div>
                  <label class="font-bold text-[#6B5B7B] block mb-1">Label Atas</label>
                  <input v-model="launchForm.kicker" placeholder="Mis. GRAND LAUNCHING 2027" class="w-full p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2] font-bold" />
                </div>
                <div>
                  <label class="font-bold text-[#6B5B7B] block mb-1">Pengantar</label>
                  <input v-model="launchForm.preTitle" placeholder="Mis. DENGAN BANGGA MELUNCURKAN" class="w-full p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2] font-bold" />
                </div>
                <div>
                  <label class="font-bold text-[#6B5B7B] block mb-1">Judul</label>
                  <input v-model="launchForm.title" placeholder="Mis. ELOK 2027 XPANSION" class="w-full p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2] font-bold" />
                </div>
                <div>
                  <label class="font-bold text-[#6B5B7B] block mb-1">Subjudul</label>
                  <input v-model="launchForm.subtitle" placeholder="Company Vision · Strategic Direction" class="w-full p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
                </div>
              </div>

              <div class="flex flex-wrap items-center justify-between gap-2 p-3 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]">
                <div class="flex items-center gap-2.5">
                  <span class="font-bold text-[#2B0942]">Hitungan Mulai Dari:</span>
                  <select v-model.number="launchForm.countdownFrom" class="p-1.5 px-2.5 rounded-lg bg-white border border-[#DCDFF2] font-extrabold text-[#661190]">
                    <option :value="3">3 Detik (3-2-1)</option>
                    <option :value="5">5 Detik (5-4-3-2-1)</option>
                    <option :value="10">10 Detik (10..1)</option>
                  </select>
                </div>

                <div class="flex flex-wrap items-center gap-2">
                  <label class="px-3 py-1.5 rounded-lg bg-white border border-[#DCDFF2] font-bold text-[#661190] cursor-pointer hover:bg-[#F3E8FF] flex items-center gap-1.5">
                    <PhImage weight="duotone" class="w-3.5 h-3.5" />
                    <span>{{ uploadingLaunchLogo ? 'Mengunggah...' : 'Upload Logo Reveal' }}</span>
                    <input ref="launchLogoInputRef" type="file" accept=".png,.jpg,.jpeg,.webp,.gif" @change="onLaunchLogoPicked" class="hidden" />
                  </label>
                  <button v-if="eventStore.stage?.launch_logo_url" @click="clearLaunchLogo" class="px-2.5 py-1.5 rounded-lg bg-rose-50 text-rose-700 font-bold">
                    Reset Logo
                  </button>
                  <button @click="saveLaunchSettings" :disabled="savingLaunchConfig" class="px-3.5 py-1.5 rounded-lg elok-purple-grad text-white font-bold">
                    Simpan Pengaturan
                  </button>
                </div>
              </div>

              <!-- Countdown Triggers -->
              <div class="p-3.5 rounded-2xl bg-gradient-to-br from-[#2B0942] to-[#192260] text-white space-y-2.5">
                <div class="flex items-center justify-between text-[11px] font-extrabold text-[#F5CB5C]">
                  <span>KENDALI LIVE: {{ launchForm.kicker || 'GRAND LAUNCHING' }}</span>
                  <span>{{ launchForm.title }}</span>
                </div>
                <div class="flex flex-wrap gap-2">
                  <button
                    v-for="num in launchCountdownSteps"
                    :key="num"
                    @click="triggerLaunching(num)"
                    class="flex-1 min-w-[44px] py-2 rounded-xl bg-white/15 hover:bg-white/25 font-black text-sm transition-colors"
                  >
                    {{ num }}
                  </button>
                  <button
                    @click="triggerLaunching(0)"
                    class="flex-[2] min-w-[110px] py-2 px-4 rounded-xl bg-[#F5CB5C] hover:brightness-105 text-[#2B0942] font-black text-sm"
                  >
                    REVEAL!
                  </button>
                </div>
              </div>
            </div>

            <!-- Quick Announcement Banner (Zero Overflow Grid) -->
            <div v-if="layerSubTab === 'banner'" class="bg-white rounded-2xl border border-[#DCDFF2] p-5 space-y-3 shadow-xs">
              <div class="flex flex-wrap items-center justify-between gap-2">
                <h2 class="text-sm font-extrabold flex items-center gap-2">
                  <span class="w-7 h-7 rounded-lg bg-[#F3E8FF] text-[#661190] flex items-center justify-center">
                    <PhMegaphone weight="duotone" class="w-4 h-4" />
                  </span>
                  <span>Banner</span>
                </h2>
                <div class="flex flex-wrap gap-1.5">
                  <button @click="applyCustomPreset('JEDA', 'COFFEE BREAK', 'Silakan nikmati hidangan coffee break di area depan ballroom.')" class="px-2.5 py-1 rounded-lg bg-[#F4F2FA] hover:bg-[#E9D5FF] border border-[#DCDFF2] font-bold">Break</button>
                  <button @click="applyCustomPreset('ACARA MALAM', 'WISUDA LDP BATCH 1', 'Prosesi Wisuda & Penyerahan Sertifikat')" class="px-2.5 py-1 rounded-lg bg-[#F4F2FA] hover:bg-[#E9D5FF] border border-[#DCDFF2] font-bold">Wisuda</button>
                  <button @click="applyCustomPreset('AWARDING', 'ELOK AWARDING NIGHT', 'Apresiasi Insan Terbaik 2026')" class="px-2.5 py-1 rounded-lg bg-[#F4F2FA] hover:bg-[#E9D5FF] border border-[#DCDFF2] font-bold">Awarding</button>
                  <button @click="applyCustomPreset('KAMAR', 'PEMBAGIAN KAMAR 17.00', 'Silakan cek pasangan kamar melalui Pas QR Anda.')" class="px-2.5 py-1 rounded-lg bg-[#F4F2FA] hover:bg-[#E9D5FF] border border-[#DCDFF2] font-bold">Kamar</button>
                </div>
              </div>

              <div class="grid grid-cols-1 sm:grid-cols-12 gap-2.5">
                <input v-model="customSlideBadge" placeholder="Badge (JEDA / INFO)" class="sm:col-span-3 p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2] font-bold" />
                <input v-model="customSlideTitle" placeholder="Judul Utama Banner..." class="sm:col-span-4 p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2] font-bold" />
                <input v-model="customSlideSubtitle" placeholder="Keterangan singkat..." class="sm:col-span-5 p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
              </div>
              <button @click="sendCustomSlide" class="w-full py-2.5 rounded-xl elok-purple-grad text-white font-extrabold flex items-center justify-center gap-2">
                <PhMegaphone weight="duotone" class="w-4 h-4" /> Tayangkan
              </button>
            </div>
          </div>

          <!-- TAB 3: RUNDOWN -->
          <div v-else-if="studioTab === 'rundown'" key="tab-rundown" class="elok-stagger space-y-4">
            <div v-if="showRundownManage" class="bg-white rounded-2xl border border-[#DCDFF2] p-5 space-y-4 shadow-xs">
              <div class="flex flex-wrap items-start justify-between gap-3">
                <div class="flex items-start gap-2.5">
                  <span class="w-8 h-8 rounded-xl bg-emerald-50 text-emerald-700 flex items-center justify-center shrink-0">
                    <PhFileXls weight="duotone" class="w-4 h-4" />
                  </span>
                  <div>
                    <h2 class="text-sm font-extrabold">Import Rundown</h2>
                  </div>
                </div>
                <button
                  @click="downloadTemplateXLSX('rundown')"
                  class="px-3 py-2 rounded-xl bg-[#F4F2FA] hover:bg-[#E9D5FF] text-[#661190] border border-[#DCDFF2] font-bold flex items-center gap-1.5 shrink-0"
                >
                  <PhDownloadSimple weight="bold" class="w-4 h-4" /> Template
                </button>
              </div>

              <div class="p-4 rounded-2xl bg-[#F4F2FA] border border-[#DCDFF2] flex flex-wrap items-center justify-between gap-3">
                <div class="flex items-center gap-3">
                  <label class="flex items-center gap-1.5 font-bold cursor-pointer">
                    <input v-model="rundownImportMode" type="radio" value="replace" class="text-[#661190]" />
                    <span>Ganti Semua Sesi</span>
                  </label>
                  <label class="flex items-center gap-1.5 font-bold cursor-pointer">
                    <input v-model="rundownImportMode" type="radio" value="append" class="text-[#661190]" />
                    <span>Tambah ke Daftar</span>
                  </label>
                </div>

                <label class="px-4 py-2 rounded-xl elok-purple-grad text-white font-extrabold flex items-center gap-1.5 cursor-pointer hover:opacity-95 shadow-xs">
                  <PhCloudArrowUp weight="duotone" class="w-4 h-4" />
                  <span>{{ importingRundown ? 'Mengimpor...' : 'Pilih File' }}</span>
                  <input ref="rundownFileRef" type="file" accept=".xlsx,.csv" @change="onRundownFilePicked" class="hidden" />
                </label>
              </div>

              <!-- Quick Inline Add Rundown -->
              <div class="pt-3 border-t border-[#DCDFF2] space-y-2">
                <div class="font-bold text-[#661190]">Tambah Sesi</div>
                <div class="grid grid-cols-1 sm:grid-cols-12 gap-2">
                  <input v-model="newRundown.start_time" placeholder="Mulai (08.00)" class="sm:col-span-2 p-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2] font-bold" />
                  <input v-model="newRundown.end_time" placeholder="Selesai (08.30)" class="sm:col-span-2 p-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2] font-bold" />
                  <input v-model.number="newRundown.duration_mins" type="number" min="1" placeholder="Menit" class="sm:col-span-2 p-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2] font-bold" />
                  <input v-model="newRundown.title" placeholder="Judul kegiatan..." class="sm:col-span-4 p-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2] font-bold" />
                  <button @click="addSingleRundown" class="sm:col-span-2 py-2 px-3 rounded-xl bg-[#2B0942] text-[#FDE68A] font-extrabold flex items-center justify-center gap-1">
                    <PhPlus weight="bold" class="w-4 h-4" /> Tambah
                  </button>
                </div>
              </div>
            </div>

            <!-- Rundown Rows List -->
            <div class="bg-white rounded-2xl border border-[#DCDFF2] p-5 space-y-3 shadow-xs">
              <div class="flex items-center justify-between">
                <h2 class="text-sm font-extrabold">Daftar Sesi ({{ adminStore.rundown.length }})</h2>
                <button
                  type="button"
                  @click="showRundownManage = !showRundownManage"
                  class="px-3 py-1.5 rounded-xl elok-purple-grad text-white font-extrabold flex items-center gap-1"
                >
                  <PhPlus weight="bold" class="w-3.5 h-3.5" /> {{ showRundownManage ? 'Tutup' : 'Kelola' }}
                </button>
              </div>
              <div class="space-y-2 max-h-[460px] overflow-y-auto pr-1">
                <div
                  v-for="item in adminStore.rundown"
                  :key="item.id"
                  class="p-3 rounded-2xl border flex flex-wrap items-center justify-between gap-2 transition-all"
                  :class="item.is_active ? 'bg-[#F3E8FF] border-[#911CCB] shadow-2xs' : 'bg-[#F4F2FA] border-[#DCDFF2]'"
                >
                  <div class="flex items-center gap-3 min-w-0 flex-1">
                    <span class="px-2.5 py-1 rounded-lg bg-white border border-[#DCDFF2] font-ppt-num font-extrabold text-[#661190] shrink-0">
                      {{ item.start_time }}
                    </span>
                    <div class="min-w-0">
                      <div class="font-extrabold text-[#2B0942] truncate">{{ item.title }}</div>
                      <div class="text-[11px] text-[#6B5B7B]">{{ item.day_label }} · {{ item.duration_mins }} menit</div>
                    </div>
                  </div>
                  <div class="flex items-center gap-1.5 shrink-0">
                    <button
                      @click="activateRundownSession(item)"
                      class="px-3 py-1.5 rounded-xl font-bold"
                      :class="item.is_active ? 'bg-[#661190] text-white' : 'bg-white border border-[#DCDFF2] text-[#661190] hover:bg-[#E9D5FF]'"
                    >
                      {{ item.is_active ? 'Sedang Aktif' : 'Set Aktif' }}
                    </button>
                    <button @click="removeRundownRow(item)" class="p-1.5 rounded-xl text-rose-600 hover:bg-rose-50" title="Hapus Sesi">
                      <PhTrash weight="duotone" class="w-4 h-4" />
                    </button>
                  </div>
                </div>
              </div>
            </div>
          </div>

          <!-- TAB 4: QUIZ STUDIO (IMPORT EXCEL + BUAT SOAL LANGSUNG + KENDALI STAGE) -->
          <div v-else-if="studioTab === 'quiz'" key="tab-quiz" class="elok-stagger space-y-4">
            <!-- Live Quiz Control Dock -->
            <div class="bg-white rounded-2xl border border-[#DCDFF2] p-5 space-y-3.5 shadow-xs">
              <div class="flex flex-wrap items-center justify-between gap-3">
                <div class="flex items-center gap-2.5">
                  <span class="w-8 h-8 rounded-xl bg-amber-50 text-amber-600 flex items-center justify-center shrink-0">
                    <PhTrophy weight="duotone" class="w-4 h-4" />
                  </span>
                  <div>
                    <h2 class="text-sm font-extrabold">Quiz</h2>
                    <div class="text-[11px] text-[#6B5B7B]">
                      Status: <strong class="text-[#661190]">{{ quizStatusLabel }}</strong> ·
                      {{ quizLiveState?.total_answers || 0 }} jawaban
                    </div>
                  </div>
                </div>
                <div class="flex flex-wrap gap-1.5">
                  <button @click="switchMode('QUIZ_LIVE')" class="px-3 py-1.5 rounded-xl bg-[#F3E8FF] text-[#661190] font-bold">
                    Tayangkan
                  </button>
                  <button @click="runQuiz('show_leaderboard', 0, 'Klasemen ditampilkan')" class="px-3 py-1.5 rounded-xl bg-[#F5CB5C] text-[#2B0942] font-extrabold">
                    Klasemen
                  </button>
                  <button @click="runQuiz('set_idle', 0, 'Layar quiz kembali siap')" class="px-3 py-1.5 rounded-xl border border-[#DCDFF2] font-bold">
                    Siap
                  </button>
                  <button @click="runQuiz('reset_quiz', 0, 'Semua skor & jawaban quiz di-reset')" class="px-3 py-1.5 rounded-xl bg-rose-50 text-rose-700 font-bold flex items-center gap-1">
                    <PhArrowsClockwise weight="bold" class="w-3.5 h-3.5" /> Reset
                  </button>
                  <button type="button" @click="showQuizManage = !showQuizManage" class="px-3 py-1.5 rounded-xl elok-purple-grad text-white font-extrabold flex items-center gap-1">
                    <PhPlus weight="bold" class="w-3.5 h-3.5" /> {{ showQuizManage ? 'Tutup' : 'Kelola' }}
                  </button>
                </div>
              </div>

              <!-- Excel Quiz Importer -->
              <div v-if="showQuizManage" class="p-3.5 rounded-2xl bg-[#F4F2FA] border border-[#DCDFF2] flex flex-wrap items-center justify-between gap-3">
                <div class="flex flex-wrap items-center gap-3">
                  <span class="font-extrabold text-[#2B0942] flex items-center gap-1.5">
                    <PhFileXls weight="duotone" class="w-4 h-4 text-[#661190]" /> Import Soal
                  </span>
                  <label class="flex items-center gap-1 text-[11px] font-bold cursor-pointer">
                    <input v-model="quizImportMode" type="radio" value="replace" class="text-[#661190]" /> Ganti Semua
                  </label>
                  <label class="flex items-center gap-1 text-[11px] font-bold cursor-pointer">
                    <input v-model="quizImportMode" type="radio" value="append" class="text-[#661190]" /> Tambah
                  </label>
                </div>
                <div class="flex flex-wrap items-center gap-2">
                  <button @click="downloadTemplateXLSX('quiz')" class="px-3 py-1.5 rounded-xl bg-white border border-[#DCDFF2] text-[#661190] font-bold flex items-center gap-1">
                    <PhDownloadSimple weight="bold" class="w-3.5 h-3.5" /> Template
                  </button>
                  <label class="px-3.5 py-1.5 rounded-xl elok-purple-grad text-white font-extrabold flex items-center gap-1.5 cursor-pointer hover:opacity-95">
                    <PhCloudArrowUp weight="duotone" class="w-3.5 h-3.5" />
                    <span>{{ importingQuiz ? 'Mengimpor...' : 'Upload File Soal' }}</span>
                    <input ref="quizFileRef" type="file" accept=".xlsx,.csv" @change="onQuizFilePicked" class="hidden" />
                  </label>
                </div>
              </div>
            </div>

            <!-- Direct Question Creator / Editor -->
            <div v-if="showQuizManage || quizForm.id" class="bg-white rounded-2xl border border-[#DCDFF2] p-5 space-y-3 shadow-xs">
              <div class="flex items-center justify-between">
                <h3 class="text-sm font-extrabold flex items-center gap-2">
                  <span class="w-7 h-7 rounded-lg bg-[#F3E8FF] text-[#661190] flex items-center justify-center">
                    <PhPlus weight="bold" class="w-4 h-4" />
                  </span>
                  <span>{{ quizForm.id ? `Edit Soal #${quizForm.sort_order}` : 'Tambah Soal' }}</span>
                </h3>
                <button v-if="quizForm.id" @click="resetQuizForm" class="text-rose-600 font-bold hover:underline">Batal Edit</button>
              </div>

              <input v-model="quizForm.question_text" placeholder="Tulis pertanyaan quiz di sini..." class="w-full p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2] font-bold" />

              <div class="grid grid-cols-1 sm:grid-cols-2 gap-2">
                <input v-model="quizForm.option_a" placeholder="Pilihan A" class="p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
                <input v-model="quizForm.option_b" placeholder="Pilihan B" class="p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
                <input v-model="quizForm.option_c" placeholder="Pilihan C" class="p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
                <input v-model="quizForm.option_d" placeholder="Pilihan D" class="p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
              </div>

              <div class="flex flex-wrap items-center justify-between gap-2.5">
                <div class="flex flex-wrap items-center gap-2">
                  <div class="flex items-center gap-1.5 bg-[#F4F2FA] px-2.5 py-1.5 rounded-xl border border-[#DCDFF2]">
                    <span class="font-bold text-[#6B5B7B]">Kunci:</span>
                    <select v-model="quizForm.correct_option" class="bg-transparent font-black text-[#661190] outline-none">
                      <option value="A">A</option>
                      <option value="B">B</option>
                      <option value="C">C</option>
                      <option value="D">D</option>
                    </select>
                  </div>
                  <div class="flex items-center gap-1.5 bg-[#F4F2FA] px-2.5 py-1.5 rounded-xl border border-[#DCDFF2]">
                    <span class="font-bold text-[#6B5B7B]">Detik:</span>
                    <input v-model.number="quizForm.time_limit_sec" type="number" min="5" max="120" class="w-12 bg-transparent font-extrabold text-center outline-none" />
                  </div>
                  <div class="flex items-center gap-1.5 bg-[#F4F2FA] px-2.5 py-1.5 rounded-xl border border-[#DCDFF2]">
                    <span class="font-bold text-[#6B5B7B]">Poin:</span>
                    <input v-model.number="quizForm.points_base" type="number" min="50" step="50" class="w-16 bg-transparent font-extrabold text-center outline-none" />
                  </div>
                </div>

                <button
                  @click="saveQuizQuestionDirect"
                  :disabled="savingQuiz"
                  class="px-5 py-2.5 rounded-xl elok-purple-grad text-white font-extrabold flex items-center gap-1.5 shadow-xs"
                >
                  <PhCheckCircle weight="duotone" class="w-4 h-4" />
                  {{ quizForm.id ? 'Simpan' : 'Tambah Soal' }}
                </button>
              </div>
            </div>

            <!-- Question Bank Cards -->
            <div class="bg-white rounded-2xl border border-[#DCDFF2] p-5 space-y-3 shadow-xs">
              <h3 class="text-sm font-extrabold">Bank Soal ({{ adminStore.quizQuestions.length }})</h3>
              <div class="space-y-2.5 max-h-[440px] overflow-y-auto pr-1">
                <div
                  v-for="(q, idx) in adminStore.quizQuestions"
                  :key="q.id"
                  class="p-3.5 rounded-2xl border transition-all space-y-2.5"
                  :class="
                    quizLiveState?.active_question?.id === q.id && quizLiveState?.state.status !== 'IDLE'
                      ? 'bg-[#F3E8FF] border-[#911CCB]'
                      : 'bg-[#F4F2FA] border-[#DCDFF2]'
                  "
                >
                  <div class="flex items-start justify-between gap-2">
                    <div class="min-w-0">
                      <div class="flex flex-wrap items-center gap-1.5 mb-1">
                        <span class="px-2 py-0.5 rounded bg-white text-[10px] font-black text-[#661190] border border-[#DCDFF2]">Soal #{{ idx + 1 }}</span>
                        <span class="px-2 py-0.5 rounded bg-emerald-50 text-[10px] font-extrabold text-emerald-700">Kunci: {{ q.correct_option }}</span>
                        <span class="text-[10px] text-[#6B5B7B] font-bold">{{ q.time_limit_sec }}d · {{ q.points_base }} pts</span>
                      </div>
                      <div class="font-extrabold text-sm text-[#2B0942]">{{ q.question_text }}</div>
                    </div>
                    <div class="flex items-center gap-1 shrink-0">
                      <button @click="editQuizQuestionRow(q)" class="p-1.5 rounded-lg bg-white border border-[#DCDFF2] text-[#661190] hover:bg-[#E9D5FF]" title="Edit Soal">
                        <PhPencilSimple weight="duotone" class="w-3.5 h-3.5" />
                      </button>
                      <button @click="deleteQuizRow(q.id)" class="p-1.5 rounded-lg bg-white border border-[#DCDFF2] text-rose-600 hover:bg-rose-50" title="Hapus Soal">
                        <PhTrash weight="duotone" class="w-3.5 h-3.5" />
                      </button>
                    </div>
                  </div>

                  <div class="grid grid-cols-2 sm:grid-cols-4 gap-1.5 text-[11px]">
                    <div
                      v-for="opt in (['A', 'B', 'C', 'D'] as const)"
                      :key="opt"
                      class="px-2 py-1 rounded-lg border truncate"
                      :class="q.correct_option === opt ? 'bg-emerald-50 border-emerald-300 text-emerald-800 font-extrabold' : 'bg-white border-[#DCDFF2] text-[#6B5B7B]'"
                    >
                      <strong>{{ opt }}.</strong> {{ q[`option_${opt.toLowerCase()}` as 'option_a' | 'option_b' | 'option_c' | 'option_d'] }}
                    </div>
                  </div>

                  <div class="flex flex-wrap gap-2 pt-1">
                    <button
                      @click="runQuiz('open_question', q.id, `Soal #${idx + 1} dibuka`)"
                      class="px-3.5 py-1.5 rounded-xl elok-purple-grad text-white font-extrabold flex items-center gap-1.5"
                    >
                      <PhPlay weight="fill" class="w-3.5 h-3.5" /> Buka Soal
                    </button>
                    <button
                      @click="runQuiz('reveal_answer', q.id, 'Jawaban dibuka')"
                      class="px-3.5 py-1.5 rounded-xl bg-emerald-600 text-white font-extrabold flex items-center gap-1.5"
                    >
                      <PhCheckCircle weight="duotone" class="w-3.5 h-3.5" /> Buka Jawaban
                    </button>
                  </div>
                </div>
              </div>
            </div>
          </div>

          <!-- TAB 5: RUANG 3D (TAMBAH/IMPORT .GLB & FOTO, EDIT PIN & STARTING KIT, AKTIFKAN, HAPUS) -->
          <div v-else-if="studioTab === 'venue3d'" key="tab-venue3d">
            <Venue3DOperatorTab @notify="notify" />
          </div>
          </Transition>

          <!-- TAB 6: AUDIO SOUND DESK (Always mounted via v-show so BGM keeps playing across tab switches!) -->
          <div v-show="studioTab === 'audio'">
            <SoundDeskOperatorTab :is-active-tab="studioTab === 'audio'" @notify="notify" />
          </div>
        </div>
      </div>
    </div>

    <!-- Modal Edit Slide -->
    <Transition name="elok-modal">
      <div v-if="editingSlide" class="fixed inset-0 z-50 bg-[#2B0942]/50 backdrop-blur-xs flex items-center justify-center p-4">
      <div class="w-full max-w-lg rounded-3xl bg-white p-5 space-y-3 text-xs border border-[#DCDFF2] shadow-xl">
        <div class="flex items-center justify-between">
          <h3 class="text-sm font-extrabold">Edit Slide #{{ editingSlide.slide_number }}</h3>
          <button @click="editingSlide = null" class="p-1.5 rounded-lg bg-[#F4F2FA]"><PhX weight="bold" class="w-4 h-4" /></button>
        </div>
        <div class="grid grid-cols-2 gap-2">
          <input v-model="editingSlide.badge" placeholder="Badge Atas (opsional)" class="p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
          <select v-model="editingSlide.layout_hint" class="p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]">
            <option value="CONTENT">Poin</option>
            <option value="HERO">Cover</option>
            <option value="SPLIT_IMAGE">Gambar + Teks</option>
            <option value="FULL_IMAGE">Gambar Penuh</option>
          </select>
        </div>
        <input v-model="editingSlide.title" placeholder="Judul Slide" class="w-full p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2] font-bold" />
        <input v-model="editingSlide.subtitle" placeholder="Subjudul (opsional)" class="w-full p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
        <div>
          <label class="font-bold text-[#6B5B7B] block mb-1">Poin Isi (1 baris = 1 poin)</label>
          <textarea v-model="editingSlide.bulletsText" rows="5" class="w-full p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]"></textarea>
        </div>
        <div>
          <label class="font-bold text-[#6B5B7B] block mb-1">Catatan Pembicara</label>
          <textarea v-model="editingSlide.notes" rows="2" class="w-full p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]"></textarea>
        </div>
        <button @click="saveSlideEdit" class="w-full py-3 rounded-xl elok-purple-grad text-white font-bold">
          Simpan Slide
        </button>
      </div>
      </div>
    </Transition>

    <!-- Non-shifting Floating Status Toast -->
    <Transition name="toast-slide">
      <div
        v-if="statusMsg"
        class="fixed bottom-5 right-5 z-50 pointer-events-none px-4 py-2.5 rounded-2xl border shadow-lg text-xs font-extrabold backdrop-blur-md flex items-center gap-2"
        :class="statusIsError ? 'bg-rose-600/95 border-rose-300 text-white' : 'bg-[#2B0942]/95 border-[#F5CB5C]/70 text-[#FDE68A]'"
      >
        <span class="w-2 h-2 rounded-full" :class="statusIsError ? 'bg-white' : 'bg-emerald-400'"></span>
        <span>{{ statusMsg }}</span>
      </div>
    </Transition>
  </div>
</template>

<style scoped>
.mini-morph-enter-active {
  transition: all calc(0.56s * var(--elok-tempo)) cubic-bezier(0.16, 1, 0.3, 1);
}
.mini-morph-leave-active {
  transition: all calc(0.32s * var(--elok-tempo)) cubic-bezier(0.45, 0, 0.55, 1);
}
.mini-morph-enter-from {
  opacity: 0;
  transform: scale(0.94) translateY(8px);
}
.mini-morph-leave-to {
  opacity: 0;
  transform: scale(1.03) translateY(-8px);
}
</style>
