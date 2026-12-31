<script setup lang="ts">
import { ref, computed, watch, defineAsyncComponent, onMounted, onUnmounted } from 'vue'
import { useRouter } from 'vue-router'
import { useAdminStore } from '../../stores/admin'
import { useEventStore } from '../../stores/event'
import { usePanitiaTheme } from '../../composables/useTheme'
import { useSoundEngine, OFFICIAL_ELOK_TRACKS, formatAudioTime } from '../../composables/useSoundEngine'
import { apiRequest } from '../../api/client'
import {
  listLocalStageVideos,
  saveLocalStageVideo,
  deleteLocalStageVideo,
  type LocalStageVideoMeta,
} from '../../utils/localStageVideo'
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
import StageMonitorPreview from '../../components/StageMonitorPreview.vue'
const Venue3DOperatorTab = defineAsyncComponent(() => import('../../components/Venue3DOperatorTab.vue'))
const SoundDeskOperatorTab = defineAsyncComponent(() => import('../../components/SoundDeskOperatorTab.vue'))
const PushNotifyModal = defineAsyncComponent(() => import('../../components/PushNotifyModal.vue'))
const HubThemeEditorModal = defineAsyncComponent(() => import('../../components/HubThemeEditorModal.vue'))
import {
  PhAperture,
  PhArrowCounterClockwise,
  PhArrowsClockwise,
  PhBellRinging,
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
  PhFilmStrip,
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
  PhRepeat,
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
  PhSpeakerSlash,
  PhMicrophoneStage,
  PhStop,
  PhGear,
  PhArrowsLeftRight,
} from '@phosphor-icons/vue'

const router = useRouter()
const adminStore = useAdminStore()
const eventStore = useEventStore()
const { isDark, toggleTheme } = usePanitiaTheme()
const sound = useSoundEngine()
const showThemeModal = ref(false)

const OBS_SCENES: { mode: string; label: string }[] = [
  { mode: 'WELCOME', label: 'Welcome' },
  { mode: 'PPT_SLIDE', label: 'Slide' },
  { mode: 'VIDEO', label: 'Video' },
  { mode: 'TIMER_FOCUS', label: 'Timer' },
  { mode: 'PHOTO_WALL', label: 'Wall' },
  { mode: 'QUIZ_LIVE', label: 'Quiz' },
]

const SCENE_LABEL_MAP: Record<string, string> = {
  ...Object.fromEntries(OBS_SCENES.map((s) => [s.mode, s.label])),
  LIVE_AGENDA: 'Sesi',
  RUNDOWN_DAY1: 'Rundown H1',
  RUNDOWN_DAY2: 'Rundown H2',
  LAUNCHING: 'Launching',
  CUSTOM_SLIDE: 'Banner',
}

const PROJECTOR_SLOTS = [
  { id: 1, code: 'P1', defaultLabel: 'Utama · Slide', badgeClass: 'bg-indigo-600 text-white', ringClass: 'border-indigo-500 bg-indigo-50/70', dotClass: 'bg-indigo-500' },
  { id: 2, code: 'P2', defaultLabel: 'Timer', badgeClass: 'bg-sky-600 text-white', ringClass: 'border-sky-500 bg-sky-50/70', dotClass: 'bg-sky-500' },
  { id: 3, code: 'P3', defaultLabel: 'Photo Wall', badgeClass: 'bg-amber-500 text-[#0A0D14]', ringClass: 'border-amber-500 bg-amber-50/70', dotClass: 'bg-amber-500' },
  { id: 4, code: 'P4', defaultLabel: 'Proyektor 4', badgeClass: 'bg-emerald-600 text-white', ringClass: 'border-emerald-500 bg-emerald-50/70', dotClass: 'bg-emerald-500' },
] as const

const ACTIVE_PROJECTORS_KEY = 'elokhub_operator_projectors'

function readStoredProjectorIds(): number[] {
  try {
    const raw = localStorage.getItem(ACTIVE_PROJECTORS_KEY)
    if (raw) {
      const parsed = JSON.parse(raw)
      if (Array.isArray(parsed)) {
        const clean = parsed
          .map((n) => Number(n))
          .filter((n) => Number.isInteger(n) && n >= 1 && n <= 4)
        const uniq = Array.from(new Set(clean)).sort((a, b) => a - b)
        if (uniq.length > 0) return uniq
      }
    }
  } catch {
    // ignore storage errors
  }
  return [1]
}

const activeProjectorIds = ref<number[]>(readStoredProjectorIds())

function persistProjectorIds() {
  try {
    localStorage.setItem(ACTIVE_PROJECTORS_KEY, JSON.stringify(activeProjectorIds.value))
  } catch {
    // ignore storage errors
  }
}

const visibleProjectorSlots = computed(() =>
  PROJECTOR_SLOTS.filter((p) => activeProjectorIds.value.includes(p.id))
)

const canAddProjector = computed(() => activeProjectorIds.value.length < PROJECTOR_SLOTS.length)

function addProjectorSlot() {
  const next = PROJECTOR_SLOTS.find((p) => !activeProjectorIds.value.includes(p.id))
  if (!next) return
  activeProjectorIds.value = [...activeProjectorIds.value, next.id].sort((a, b) => a - b)
  persistProjectorIds()
  selectProjector(next.id)
  notify(`Proyektor ${next.code} ditambahkan`)
}

function removeProjectorSlot(id: number) {
  if (activeProjectorIds.value.length <= 1) return
  activeProjectorIds.value = activeProjectorIds.value.filter((n) => n !== id)
  persistProjectorIds()
  if (activeScreenId.value === id) {
    selectProjector(activeProjectorIds.value[0] || 1)
  }
  notify(`Proyektor P${id} dihapus dari panel`)
}

const activeScreenId = ref<number>(activeProjectorIds.value[0] || 1)
const activeScreenMeta = computed(
  () => PROJECTOR_SLOTS.find((p) => p.id === activeScreenId.value) || PROJECTOR_SLOTS[0]
)
const activeScreenState = computed(
  () => eventStore.stageScreens[String(activeScreenId.value)] || eventStore.stage
)

function getScreenState(id: number) {
  return eventStore.stageScreens[String(id)] || eventStore.stage
}

function getScreenLabel(id: number) {
  const st = getScreenState(id)
  const meta = PROJECTOR_SLOTS.find((p) => p.id === id)
  return st?.screen_label || meta?.defaultLabel || `Proyektor ${id}`
}

function getScreenModeLabel(id: number) {
  const st = getScreenState(id)
  if (st?.blackout) return 'Blackout'
  return SCENE_LABEL_MAP[st?.mode || ''] || st?.mode || 'Welcome'
}

function getProjectorsOnMode(mode: string) {
  return visibleProjectorSlots.value.filter((p) => {
    const st = getScreenState(p.id)
    return !st?.blackout && st?.mode === mode
  })
}

const previewMode = ref('PPT_SLIDE')
const previewSlideNum = ref(1)
const previewLaunchStep = ref(3)
const directLiveMode = ref(false)
const showPushModal = ref(false)
const activeModal = ref<
  'none' | 'import_slide' | 'manage_rundown' | 'manage_quiz' | 'bg' | 'venue3d' | 'audio' | 'timer_setup' | 'notes'
>('none')
const selectedBgmId = ref<number>(0)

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

// Stage Video Player (clean full-bleed on /stage, controlled 100% from /operator)
interface UnifiedStageVideo {
  key: string
  source: 'LOCAL' | 'SERVER'
  serverId: number
  localId?: string
  title: string
  file_url: string
  file_size: number
  duration_sec: number
}
const localStageVideos = ref<LocalStageVideoMeta[]>([])
const selectedVideoKey = ref<string>('')
const uploadingStageVideo = ref(false)
const savingLocalVideo = ref(false)
const stageVideoInputRef = ref<HTMLInputElement | null>(null)
const localVideoInputRef = ref<HTMLInputElement | null>(null)
const videoLoop = ref(false)
const videoMuted = ref(false)
const videoEndAction = ref<'HOLD' | 'LOOP' | 'WELCOME'>('HOLD')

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

const allStageVideos = computed<UnifiedStageVideo[]>(() => {
  const locals: UnifiedStageVideo[] = localStageVideos.value.map((v) => ({
    key: `local:${v.localId}`,
    source: 'LOCAL',
    serverId: 0,
    localId: v.localId,
    title: v.title,
    file_url: v.url,
    file_size: v.fileSize,
    duration_sec: v.durationSec,
  }))
  const servers: UnifiedStageVideo[] = adminStore.stageVideos.map((v) => ({
    key: `server:${v.id}`,
    source: 'SERVER',
    serverId: v.id,
    title: v.title,
    file_url: v.file_url,
    file_size: v.file_size,
    duration_sec: v.duration_sec,
  }))
  return [...locals, ...servers]
})

const selectedStageVideo = computed<UnifiedStageVideo | null>(() => {
  if (!allStageVideos.value.length) return null
  return allStageVideos.value.find((v) => v.key === selectedVideoKey.value) || allStageVideos.value[0] || null
})

const liveStageVideoDurationSec = computed(() => {
  const st = activeScreenState.value
  const match = allStageVideos.value.find(
    (v) => (st?.video_url && v.file_url === st.video_url) || (st?.video_id && v.serverId === st.video_id)
  )
  return match?.duration_sec || selectedStageVideo.value?.duration_sec || 0
})

const liveStageVideoPositionSec = computed(() => {
  const st = activeScreenState.value
  if (!st || st.mode !== 'VIDEO') return 0
  const base = Math.max(0, Number(st.video_position_sec || 0))
  const dur = liveStageVideoDurationSec.value
  if (st.video_status === 'PLAYING' && st.video_started_at_ms && st.video_started_at_ms > 0) {
    const elapsed = Math.max(0, (nowMs.value - st.video_started_at_ms) / 1000)
    const raw = base + elapsed
    if (dur > 0) {
      if (st.video_loop || st.video_end_action === 'LOOP') return raw % dur
      return Math.min(dur, raw)
    }
    return raw
  }
  return dur > 0 ? Math.min(dur, base) : base
})

const liveStageVideoProgressPct = computed(() => {
  const dur = liveStageVideoDurationSec.value
  if (dur <= 0) return 0
  return Math.min(100, Math.max(0, (liveStageVideoPositionSec.value / dur) * 100))
})

const isLiveStageVideoPlaying = computed(
  () => activeScreenState.value?.mode === 'VIDEO' && activeScreenState.value?.video_status === 'PLAYING'
)

function formatFileSizeMB(bytes: number): string {
  if (!bytes || bytes <= 0) return '0 MB'
  const mb = bytes / (1024 * 1024)
  return mb >= 10 ? `${mb.toFixed(1)} MB` : `${mb.toFixed(2)} MB`
}

function probeVideoDuration(file: File): Promise<number> {
  return new Promise((resolve) => {
    const url = URL.createObjectURL(file)
    const v = document.createElement('video')
    v.preload = 'metadata'
    v.muted = true
    const cleanup = () => URL.revokeObjectURL(url)
    v.onloadedmetadata = () => {
      const d = Number.isFinite(v.duration) && v.duration > 0 ? v.duration : 0
      cleanup()
      resolve(d)
    }
    v.onerror = () => {
      cleanup()
      resolve(0)
    }
    v.src = url
  })
}

async function refreshLocalStageVideos() {
  localStageVideos.value = await listLocalStageVideos()
}

async function onLocalVideoPicked(e: Event) {
  const input = e.target as HTMLInputElement
  const file = input.files?.[0]
  if (localVideoInputRef.value) localVideoInputRef.value.value = ''
  if (!file) return
  savingLocalVideo.value = true
  try {
    const dur = await probeVideoDuration(file)
    const cleanTitle = file.name.replace(/\.(mp4|webm|mov|m4v|ogv)$/i, '').replace(/[_-]+/g, ' ').trim()
    const saved = await saveLocalStageVideo(file, cleanTitle, dur)
    await refreshLocalStageVideos()
    selectedVideoKey.value = `local:${saved.localId}`
    previewMode.value = 'VIDEO'
    notify(`Video lokal "${saved.title}" siap diputar langsung dari laptop (anti-lag)`)
  } catch (err: any) {
    notify(err?.message || 'Gagal menyimpan video lokal di browser', true)
  } finally {
    savingLocalVideo.value = false
  }
}

async function onStageVideoPicked(e: Event) {
  const input = e.target as HTMLInputElement
  const file = input.files?.[0]
  if (stageVideoInputRef.value) stageVideoInputRef.value.value = ''
  if (!file) return
  if (file.size > 200 * 1024 * 1024) {
    notify('Ukuran file video maksimal 200 MB', true)
    return
  }
  uploadingStageVideo.value = true
  try {
    const dur = await probeVideoDuration(file)
    const cleanTitle = file.name.replace(/\.(mp4|webm|mov|m4v|ogv)$/i, '').replace(/[_-]+/g, ' ').trim()
    const uploaded = await adminStore.uploadStageVideo(file, cleanTitle, dur)
    selectedVideoKey.value = `server:${uploaded.id}`
    previewMode.value = 'VIDEO'
    notify(`Video "${uploaded.title}" berhasil diunggah ke server`)
  } catch (err: any) {
    notify(err?.message || 'Gagal mengunggah video', true)
  } finally {
    uploadingStageVideo.value = false
  }
}

async function sendStageVideoControl(action: 'STANDBY' | 'PLAY' | 'PAUSE' | 'RESTART', applyAll = false) {
  const chosen = selectedStageVideo.value
  const currentLiveUrl = activeScreenState.value?.video_url || ''
  const targetUrl = chosen?.file_url || currentLiveUrl
  const targetId = chosen ? chosen.serverId : activeScreenState.value?.video_id || 0
  const targetTitle = chosen?.title || activeScreenState.value?.video_title || 'Video Panggung'
  if (!targetUrl) {
    notify('Pilih Video Lokal atau Upload Server terlebih dahulu', true)
    return
  }

  const sameLiveVideo =
    activeScreenState.value?.mode === 'VIDEO' && activeScreenState.value?.video_url === targetUrl
  let nextStatus: 'PLAYING' | 'PAUSED' = 'PAUSED'
  let nextPos = 0

  if (action === 'PLAY') {
    nextStatus = 'PLAYING'
    const curPos = sameLiveVideo ? liveStageVideoPositionSec.value : 0
    const dur = chosen?.duration_sec || liveStageVideoDurationSec.value || 0
    nextPos = dur > 0 && curPos >= dur - 0.5 ? 0 : curPos
  } else if (action === 'PAUSE') {
    nextStatus = 'PAUSED'
    nextPos = sameLiveVideo ? liveStageVideoPositionSec.value : 0
  } else if (action === 'RESTART') {
    nextStatus = 'PLAYING'
    nextPos = 0
  } else {
    nextStatus = 'PAUSED'
    nextPos = 0
  }

  try {
    await adminStore.controlStage({
      screen_id: activeScreenId.value,
      apply_all: applyAll,
      mode: 'VIDEO',
      video_id: targetId,
      video_url: targetUrl,
      video_title: targetTitle,
      video_status: nextStatus,
      video_position_sec: Number(nextPos.toFixed(2)),
      video_loop: videoLoop.value,
      video_muted: videoMuted.value,
      video_end_action: videoEndAction.value,
      video_bump_seq: true,
    })
    stageMode.value = 'VIDEO'
    previewMode.value = 'VIDEO'
    const targetLabel = applyAll ? 'semua proyektor (P1–P4)' : activeScreenMeta.value.code
    if (action === 'PLAY') notify(`Memutar video "${targetTitle}" di ${targetLabel}`)
    else if (action === 'PAUSE') notify(`Video dijeda di ${targetLabel}`)
    else if (action === 'RESTART') notify(`Mengulang video "${targetTitle}" dari 00:00 di ${targetLabel}`)
    else notify(`Video "${targetTitle}" standby di ${targetLabel}`)
  } catch (err: any) {
    notify(err?.message || 'Gagal mengontrol video panggung', true)
  }
}

async function syncStageVideoOptions() {
  if (activeScreenState.value?.mode !== 'VIDEO') return
  try {
    await adminStore.controlStage({
      screen_id: activeScreenId.value,
      video_loop: videoLoop.value,
      video_muted: videoMuted.value,
      video_end_action: videoEndAction.value,
      video_bump_seq: false,
    })
  } catch (err: any) {
    notify(err?.message || 'Gagal memperbarui opsi video', true)
  }
}

function removeStageVideo(v: UnifiedStageVideo) {
  openConfirmDialog(
    'Hapus Video Panggung',
    v.source === 'LOCAL'
      ? `Hapus video lokal "${v.title}" dari browser laptop ini?`
      : `Hapus video "${v.title}" dari server?`,
    async () => {
      try {
        if (v.source === 'LOCAL' && v.localId) {
          await deleteLocalStageVideo(v.localId)
          await refreshLocalStageVideos()
        } else {
          await adminStore.deleteStageVideo(v.serverId)
        }
        if (selectedVideoKey.value === v.key) {
          selectedVideoKey.value = allStageVideos.value[0]?.key || ''
        }
        notify(`Video "${v.title}" dihapus`)
      } catch (err: any) {
        notify(err?.message || 'Gagal menghapus video', true)
      }
    },
    'Hapus'
  )
}

// Timer Voice Reminder Cues (5m, 3m, 1m) — manual 1-click & optional auto-play on countdown
const autoTimerReminderVoice = ref(true)
const firedReminderThresholds = new Set<number>()
let prevWatchedRemSec: number | null = null

const TIMER_REMINDER_CUES = [
  { minutes: 5, sec: 300, fileUrl: '/audio/pengingat-5-menit.mp3', label: '5m', title: 'Pengingat 5 Menit' },
  { minutes: 3, sec: 180, fileUrl: '/audio/pengingat-3-menit.mp3', label: '3m', title: 'Pengingat 3 Menit' },
  { minutes: 1, sec: 60, fileUrl: '/audio/pengingat-1-menit.mp3', label: '1m', title: 'Pengingat 1 Menit' },
] as const

async function playTimerReminderVoice(minutes: 5 | 3 | 1, silent = false) {
  const cue = TIMER_REMINDER_CUES.find((c) => c.minutes === minutes)
  if (!cue) return
  const fromDb = adminStore.audioTracks.find((t) => t.file_url === cue.fileUrl)
  const fallback = OFFICIAL_ELOK_TRACKS.find((t) => t.file_url === cue.fileUrl)
  const track = fromDb || fallback
  if (!track) return
  try {
    await sound.playSfxTrack(track)
    if (!silent) notify(`Memutar ${cue.title}`)
  } catch (e: any) {
    if (!silent) notify(e?.message || `Gagal memutar ${cue.title}`, true)
  }
}

watch(
  () => [eventStore.timer.status, eventStore.timer.duration_sec, eventStore.timer.session_title],
  ([st]) => {
    if (st !== 'RUNNING') {
      firedReminderThresholds.clear()
      prevWatchedRemSec = null
    }
  }
)

watch(remSec, (cur) => {
  if (!autoTimerReminderVoice.value || eventStore.timer.status !== 'RUNNING') {
    prevWatchedRemSec = cur
    return
  }
  const prev = prevWatchedRemSec
  prevWatchedRemSec = cur
  if (prev === null || cur > prev) {
    // Timer was reset or adjusted upward — allow reminders above new value to fire again
    for (const c of TIMER_REMINDER_CUES) {
      if (cur > c.sec) firedReminderThresholds.delete(c.sec)
    }
    return
  }
  const totalDur = eventStore.timer.duration_sec || 0
  for (const c of TIMER_REMINDER_CUES) {
    if (totalDur > c.sec + 5 && prev > c.sec && cur <= c.sec && !firedReminderThresholds.has(c.sec)) {
      firedReminderThresholds.add(c.sec)
      playTimerReminderVoice(c.minutes, true)
      notify(`Suara otomatis: ${c.title}`)
    }
  }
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

const displayPreviewSlideNum = computed(() => {
  const total = adminStore.activePPTSlides.length
  if (!total) return 0
  return Math.min(total, Math.max(1, previewSlideNum.value))
})

const displayActiveSlideNum = computed(() => {
  const total = adminStore.activePPTSlides.length
  if (!total) return 0
  return Math.min(total, Math.max(1, activePPTSlideNum.value))
})

const currentPPTSlide = computed(() => {
  return adminStore.activePPTSlides.find((s) => s.slide_number === displayActiveSlideNum.value) || adminStore.activePPTSlides[0] || null
})

const activeBgPreset = computed(() => activeScreenState.value?.bg_preset || 'ROYAL_PURPLE')
const activeBgGradient = computed(() => getStageBackdropGradient(activeBgPreset.value))
const activeBgTint = computed(() => getStageBackdropTint(activeBgPreset.value))
const activeBgImageURL = computed(() => activeScreenState.value?.bg_image_url || '')
const activeBgOverlayAlpha = computed(() => activeScreenState.value?.bg_overlay_alpha ?? 45)
const hideStageTimer = computed(() => Boolean(activeScreenState.value?.hide_stage_timer))
const isActiveScreenBlackout = computed(() => Boolean(activeScreenState.value?.blackout))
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
  const st = activeScreenState.value
  if (!st) return
  if (st.launch_kicker) launchForm.value.kicker = st.launch_kicker
  if (st.launch_pre_title) launchForm.value.preTitle = st.launch_pre_title
  if (st.launch_title) launchForm.value.title = st.launch_title
  if (st.launch_subtitle) launchForm.value.subtitle = st.launch_subtitle
  if (st.launch_countdown_from) launchForm.value.countdownFrom = st.launch_countdown_from
}

async function selectProjector(screenId: number) {
  activeScreenId.value = screenId
  const st = getScreenState(screenId)
  if (st) {
    stageMode.value = st.mode
    previewMode.value = st.mode
    previewLaunchStep.value = st.launch_step ?? 3
    if (st.custom_badge) customSlideBadge.value = st.custom_badge
    if (st.custom_title) customSlideTitle.value = st.custom_title
    if (st.custom_subtitle) customSlideSubtitle.value = st.custom_subtitle
    syncLaunchFormFromStage()
    if (st.ppt_deck_id && st.ppt_deck_id !== activePPTDeckId.value) {
      const exists = adminStore.pptDecks.find((d) => d.id === st.ppt_deck_id)
      if (exists) {
        activePPTDeckId.value = exists.id
        await adminStore.fetchPPTDeck(exists.id).catch(() => {})
      }
    }
    if (st.ppt_slide_number) {
      activePPTSlideNum.value = st.ppt_slide_number
      previewSlideNum.value = st.ppt_slide_number
    }
    if (st.video_url) {
      const found = allStageVideos.value.find((v) => v.file_url === st.video_url)
      if (found) selectedVideoKey.value = found.key
    } else if (st.video_id) {
      selectedVideoKey.value = `server:${st.video_id}`
    }
    videoLoop.value = Boolean(st.video_loop)
    videoMuted.value = Boolean(st.video_muted)
    videoEndAction.value = st.video_end_action || 'HOLD'
  }
}

const PROJECTOR_NAME_PRESETS = ['Utama · Slide', 'Timer & Sesi', 'Photo Wall', 'Rundown', 'Samping Kiri', 'Samping Kanan']

const editingProjector = ref<{ id: number; label: string; blackout: boolean } | null>(null)
const savingProjector = ref(false)

const confirmDialog = ref<{
  title: string
  message: string
  confirmLabel?: string
  onConfirm: () => Promise<void> | void
} | null>(null)
const runningConfirm = ref(false)

function openConfirmDialog(title: string, message: string, onConfirm: () => Promise<void> | void, confirmLabel = 'Hapus') {
  confirmDialog.value = { title, message, confirmLabel, onConfirm }
}

async function executeConfirmDialog() {
  if (!confirmDialog.value || runningConfirm.value) return
  runningConfirm.value = true
  try {
    await confirmDialog.value.onConfirm()
    confirmDialog.value = null
  } finally {
    runningConfirm.value = false
  }
}

function getProjectorFullUrl(screenId: number) {
  if (typeof window === 'undefined') return `/stage?screen=${screenId}`
  return `${window.location.origin}/stage?screen=${screenId}`
}

async function copyProjectorUrl(screenId: number) {
  const url = getProjectorFullUrl(screenId)
  try {
    await navigator.clipboard.writeText(url)
    notify(`Link P${screenId} disalin: ${url}`)
  } catch {
    notify(url)
  }
}

function renameProjector(screenId: number) {
  const st = getScreenState(screenId)
  editingProjector.value = {
    id: screenId,
    label: getScreenLabel(screenId),
    blackout: Boolean(st?.blackout),
  }
}

async function saveProjectorSettings() {
  if (!editingProjector.value) return
  const clean = editingProjector.value.label.trim()
  if (!clean) {
    notify('Nama proyektor wajib diisi', true)
    return
  }
  savingProjector.value = true
  try {
    const targetId = editingProjector.value.id
    await adminStore.controlStage({
      screen_id: targetId,
      screen_label: clean,
      blackout: editingProjector.value.blackout,
    })
    editingProjector.value = null
    notify(`Pengaturan Proyektor P${targetId} (${clean}) disimpan`)
  } catch (e: any) {
    notify(e.message || 'Gagal menyimpan pengaturan proyektor', true)
  } finally {
    savingProjector.value = false
  }
}

async function toggleProjectorBlackout(screenId = activeScreenId.value) {
  const cur = Boolean(getScreenState(screenId)?.blackout)
  try {
    await adminStore.controlStage({ screen_id: screenId, blackout: !cur })
    notify(!cur ? `Proyektor P${screenId} digelapkan (Blackout)` : `Proyektor P${screenId} dinyalakan kembali`)
  } catch (e: any) {
    notify(e.message || 'Gagal mengatur blackout proyektor', true)
  }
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
    adminStore.fetchAudioTracks(),
    adminStore.fetchStageVideos(),
    refreshLocalStageVideos(),
    eventStore.fetchEventInfo(),
    refreshExtras(),
  ])
  if (activeScreenState.value) {
    stageMode.value = activeScreenState.value.mode
    previewMode.value = activeScreenState.value.mode
    if (activeScreenState.value.video_url) {
      const found = allStageVideos.value.find((v) => v.file_url === activeScreenState.value?.video_url)
      if (found) selectedVideoKey.value = found.key
    } else if (activeScreenState.value.video_id) {
      selectedVideoKey.value = `server:${activeScreenState.value.video_id}`
    }
    if (!selectedVideoKey.value && allStageVideos.value[0]) {
      selectedVideoKey.value = allStageVideos.value[0].key
    }
    videoLoop.value = Boolean(activeScreenState.value.video_loop)
    videoMuted.value = Boolean(activeScreenState.value.video_muted)
    if (activeScreenState.value.video_end_action) {
      videoEndAction.value = activeScreenState.value.video_end_action
    }
    if (activeScreenState.value.ppt_slide_number) {
      activePPTSlideNum.value = activeScreenState.value.ppt_slide_number
      previewSlideNum.value = activeScreenState.value.ppt_slide_number
    }
    previewLaunchStep.value = activeScreenState.value.launch_step ?? 3
    syncLaunchFormFromStage()
  }
  const firstBgm = adminStore.audioTracks.find((t) => t.channel === 'BGM')
  if (firstBgm && !selectedBgmId.value) selectedBgmId.value = firstBgm.id
  if (eventStore.timer?.duration_sec) {
    customMinutes.value = Math.floor(eventStore.timer.duration_sec / 60)
    customSeconds.value = eventStore.timer.duration_sec % 60
  }
  const stageDeckId = activeScreenState.value?.ppt_deck_id || 0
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

async function switchMode(mode: string, applyAll = false) {
  try {
    const res = await adminStore.controlStage({
      screen_id: activeScreenId.value,
      apply_all: applyAll,
      blackout: false,
      mode,
    })
    stageMode.value = res?.mode || mode
    notify(
      applyAll
        ? `Semua Proyektor (P1–P4) → ${SCENE_LABEL_MAP[stageMode.value] || stageMode.value}`
        : `Proyektor P${activeScreenId.value} (${getScreenLabel(activeScreenId.value)}) → ${SCENE_LABEL_MAP[stageMode.value] || stageMode.value}`
    )
  } catch (e: any) {
    notify(e.message || 'Gagal mengganti layar proyektor', true)
  }
}

async function applyBgPreset(presetId: StageBgPresetId, applyAll = false) {
  try {
    await adminStore.controlStage({
      screen_id: activeScreenId.value,
      apply_all: applyAll,
      bg_preset: presetId,
    })
    const meta = STAGE_BG_PRESETS.find((p) => p.id === presetId)
    notify(
      applyAll
        ? `Background semua proyektor → ${meta?.label || presetId}`
        : `Background P${activeScreenId.value} → ${meta?.label || presetId}`
    )
  } catch (e: any) {
    notify(e.message || 'Gagal mengganti background panggung', true)
  }
}

async function onBgFilePicked(e: Event) {
  const file = (e.target as HTMLInputElement).files?.[0]
  if (!file) return
  uploadingBg.value = true
  try {
    await adminStore.uploadStageBackground(file, activeScreenId.value, false)
    notify(`Background gambar custom aktif di Proyektor P${activeScreenId.value}!`)
  } catch (err: any) {
    notify(err.message || 'Gagal mengunggah gambar background', true)
  } finally {
    uploadingBg.value = false
    if (bgInputRef.value) bgInputRef.value.value = ''
  }
}

async function updateBgOverlayAlpha(alpha: number) {
  try {
    await adminStore.controlStage({ screen_id: activeScreenId.value, bg_overlay_alpha: alpha })
  } catch (e: any) {
    notify(e.message || 'Gagal mengatur kontras latar', true)
  }
}

async function toggleStageHeaderTimer() {
  try {
    const nextHide = !hideStageTimer.value
    await adminStore.controlStage({ screen_id: activeScreenId.value, hide_stage_timer: nextHide })
    notify(nextHide ? `Timer header P${activeScreenId.value} disembunyikan` : `Timer header P${activeScreenId.value} ditampilkan`)
  } catch (e: any) {
    notify(e.message || 'Gagal mengatur visibilitas timer', true)
  }
}

async function saveLaunchSettings() {
  savingLaunchConfig.value = true
  try {
    await adminStore.controlStage({
      screen_id: activeScreenId.value,
      apply_all: true,
      launch_kicker: launchForm.value.kicker,
      launch_pre_title: launchForm.value.preTitle,
      launch_title: launchForm.value.title,
      launch_subtitle: launchForm.value.subtitle,
      launch_countdown_from: launchForm.value.countdownFrom,
    })
    notify('Pengaturan Grand Launching disimpan untuk semua proyektor!')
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
    await adminStore.controlStage({ screen_id: activeScreenId.value, apply_all: true, launch_logo_url: '' })
    notify('Logo gambar dihapus (memakai judul teks animasi)')
  } catch (e: any) {
    notify(e.message || 'Gagal menghapus logo', true)
  }
}

async function triggerLaunching(step: number, applyAll = false) {
  try {
    const res = await adminStore.controlStage({
      screen_id: activeScreenId.value,
      apply_all: applyAll,
      blackout: false,
      mode: 'LAUNCHING',
      launch_step: step,
      launch_kicker: launchForm.value.kicker,
      launch_pre_title: launchForm.value.preTitle,
      launch_title: launchForm.value.title,
      launch_subtitle: launchForm.value.subtitle,
      launch_countdown_from: launchForm.value.countdownFrom,
    })
    stageMode.value = res?.mode || 'LAUNCHING'
    const prefix = applyAll ? 'P1–P4' : `P${activeScreenId.value}`
    notify(step === 0 ? `[${prefix}] LAUNCHING REVEAL: ${launchForm.value.title}!` : `[${prefix}] Hitungan Mundur ${step}...`)
  } catch (e: any) {
    notify(e.message || 'Gagal menjalankan animasi launching', true)
  }
}

async function sendCustomSlide(applyAll = false) {
  try {
    const res = await adminStore.controlStage({
      screen_id: activeScreenId.value,
      apply_all: applyAll,
      blackout: false,
      mode: 'CUSTOM_SLIDE',
      custom_badge: customSlideBadge.value,
      custom_title: customSlideTitle.value,
      custom_subtitle: customSlideSubtitle.value,
    })
    stageMode.value = res?.mode || 'CUSTOM_SLIDE'
    notify(
      applyAll
        ? `Banner "${customSlideTitle.value}" ditayangkan di semua proyektor (P1–P4)`
        : `Banner "${customSlideTitle.value}" ditayangkan di P${activeScreenId.value}`
    )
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

async function showPPTSlide(deckId: number, slideNum: number, applyAll = false) {
  try {
    activePPTDeckId.value = deckId
    activePPTSlideNum.value = slideNum
    const res = await adminStore.controlStage({
      screen_id: activeScreenId.value,
      apply_all: applyAll,
      blackout: false,
      mode: 'PPT_SLIDE',
      ppt_deck_id: deckId,
      ppt_slide_number: slideNum,
    })
    stageMode.value = res?.mode || 'PPT_SLIDE'
    const s = adminStore.activePPTSlides.find((x) => x.slide_number === slideNum)
    const targetTag = applyAll ? 'P1–P4' : `P${activeScreenId.value}`
    notify(`[${targetTag}] Slide ${slideNum}/${adminStore.activePPTSlides.length}${s?.title ? `: ${s.title}` : ''}`)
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

function removePPTDeck(deckId: number) {
  openConfirmDialog(
    'Hapus Deck Slide',
    'Hapus deck slide ini beserta seluruh slide di dalamnya?',
    async () => {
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
  )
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

function removeRundownRow(item: { id: number; title: string }) {
  openConfirmDialog(
    'Hapus Sesi Rundown',
    `Hapus sesi "${item.title}" dari jadwal rundown?`,
    async () => {
      try {
        await adminStore.deleteRundownItem(item.id)
        notify('Sesi rundown dihapus')
      } catch (e: any) {
        notify(e.message || 'Gagal menghapus sesi rundown', true)
      }
    }
  )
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

function deleteQuizRow(id: number) {
  openConfirmDialog(
    'Hapus Soal Quiz',
    'Hapus soal quiz ini dari Bank Soal?',
    async () => {
      try {
        await adminStore.deleteQuizQuestion(id)
        await refreshExtras()
        notify('Soal quiz dihapus')
      } catch (e: any) {
        notify(e.message || 'Gagal menghapus soal quiz', true)
      }
    }
  )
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
        const st = activeScreenState.value
        if (st) {
          stageMode.value = st.mode
          if (st.ppt_deck_id) activePPTDeckId.value = st.ppt_deck_id
          if (st.ppt_slide_number) activePPTSlideNum.value = st.ppt_slide_number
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
      if (eventStore.timer.status === 'RUNNING' || isLiveStageVideoPlaying.value) {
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
    VIDEO: 'Video',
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

const previewModeLabel = computed(() => {
  const hit = OBS_SCENES.find((s) => s.mode === previewMode.value)
  return hit ? hit.label : previewMode.value
})

const previewPPTSlide = computed(() => {
  if (!adminStore.activePPTSlides.length) return null
  return (
    adminStore.activePPTSlides.find((s) => s.slide_number === previewSlideNum.value) ||
    adminStore.activePPTSlides[0] ||
    null
  )
})

const allAudioTracks = computed(() => {
  const src = adminStore.audioTracks.length ? adminStore.audioTracks : OFFICIAL_ELOK_TRACKS
  return [...src].sort((a, b) => {
    const ha = a.hotkey || '99'
    const hb = b.hotkey || '99'
    if (ha !== hb) return ha.localeCompare(hb)
    return a.id - b.id
  })
})
const bgmTracksList = computed(() => allAudioTracks.value.filter((t) => t.channel === 'BGM'))

function shortTrackLabel(title: string): string {
  return title
    .replace(/^ELOK ANTHEM\s*-\s*/i, '')
    .replace(/,\s*ENJOY,\s*/i, ' / ')
    .trim()
}

async function triggerDockPad(track: (typeof allAudioTracks.value)[number]) {
  try {
    if (track.channel === 'SFX') {
      await sound.playSfxTrack(track)
      return
    }
    if (sound.activeBgmTrack.value?.file_url === track.file_url && sound.bgmPlaying.value) {
      sound.pauseBgm()
      return
    }
    selectedBgmId.value = track.id
    await sound.playBgm(track)
  } catch (e: any) {
    notify(e?.message || 'Gagal memutar audio', true)
  }
}

const bgmProgressPct = computed(() => {
  const dur = sound.bgmDurationSec.value || 1
  return Math.min(100, Math.max(0, (sound.bgmCurrentSec.value / dur) * 100))
})

async function selectScene(mode: string, forceLive = false) {
  previewMode.value = mode
  if (forceLive || directLiveMode.value) {
    await transitionToProgram()
  }
}

async function selectPreviewSlide(slideNum: number, forceLive = false) {
  previewMode.value = 'PPT_SLIDE'
  previewSlideNum.value = slideNum
  if (forceLive || directLiveMode.value) {
    await showPPTSlide(activePPTDeckId.value, slideNum)
  }
}

async function stepPreviewSlide(delta: number) {
  const total = adminStore.activePPTSlides.length
  if (!total) return
  const next = Math.min(total, Math.max(1, previewSlideNum.value + delta))
  await selectPreviewSlide(next, directLiveMode.value)
}

async function transitionToProgram(applyAll = false) {
  if (previewMode.value === 'PPT_SLIDE' && activePPTDeckId.value) {
    await showPPTSlide(activePPTDeckId.value, previewSlideNum.value, applyAll)
    return
  }
  if (previewMode.value === 'VIDEO') {
    await sendStageVideoControl('STANDBY', applyAll)
    return
  }
  if (previewMode.value === 'CUSTOM_SLIDE') {
    await sendCustomSlide(applyAll)
    return
  }
  if (previewMode.value === 'LAUNCHING') {
    await triggerLaunching(previewLaunchStep.value, applyAll)
    return
  }
  await switchMode(previewMode.value, applyAll)
}

async function toggleDockBgmPlay() {
  if (sound.bgmPlaying.value) {
    sound.pauseBgm()
    return
  }
  if (sound.activeBgmTrack.value && sound.bgmPaused.value) {
    await sound.resumeBgm()
    return
  }
  const track =
    bgmTracksList.value.find((t) => t.id === selectedBgmId.value) ||
    sound.activeBgmTrack.value ||
    bgmTracksList.value[0]
  if (track) {
    selectedBgmId.value = track.id
    await sound.playBgm(track)
  } else {
    activeModal.value = 'audio'
  }
}

async function playSelectedBgmFromDropdown() {
  const track = bgmTracksList.value.find((t) => t.id === selectedBgmId.value)
  if (track) {
    await sound.playBgm(track)
  }
}

onUnmounted(() => {
  window.removeEventListener('elokhub:unauthorized', handleUnauthorized)
  window.removeEventListener('keydown', handleKeydown)
  if (opTicker) clearInterval(opTicker)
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
          <PhMonitorPlay weight="duotone" class="w-4 h-4" />
        </div>
        <h1 class="text-sm font-extrabold">Operator</h1>
        <div class="hidden sm:flex items-center gap-1 ml-1 pl-2 border-l border-[#DCDFF2]">
          <RouterLink to="/acara" class="px-2.5 py-1 rounded-lg hover:bg-[#F4F2FA] text-[#661190] font-bold flex items-center gap-1">
            <PhCalendarCheck weight="duotone" class="w-3.5 h-3.5" /> Acara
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
        <button
          type="button"
          class="px-2.5 py-1 rounded-lg bg-amber-400 hover:bg-amber-300 text-[#0A0D14] font-extrabold flex items-center gap-1"
          @click="showPushModal = true"
        >
          <PhBellRinging weight="fill" class="w-3.5 h-3.5" /> Notif
        </button>
        <RouterLink
          :to="`/stage?screen=${activeScreenId}`"
          target="_blank"
          class="px-2.5 py-1 rounded-lg elok-purple-grad text-white font-extrabold flex items-center gap-1"
          :title="`Buka output Proyektor P${activeScreenId}`"
        >
          <PhMonitorPlay weight="duotone" class="w-3.5 h-3.5" /> Buka P{{ activeScreenId }}
        </RouterLink>
        <RouterLink to="/wall" target="_blank" class="hidden md:inline-flex px-2 py-1 rounded-lg bg-[#F4F2FA] border border-[#DCDFF2] text-[#661190] font-bold items-center gap-1">
          <PhAperture weight="duotone" class="w-3.5 h-3.5" /> Wall
        </RouterLink>
        <RouterLink to="/stage-timer" target="_blank" class="hidden md:inline-flex px-2 py-1 rounded-lg bg-[#F4F2FA] border border-[#DCDFF2] text-[#661190] font-bold items-center gap-1">
          <PhTimer weight="duotone" class="w-3.5 h-3.5" /> Timer
        </RouterLink>
        <RouterLink to="/stage-quiz" target="_blank" class="hidden md:inline-flex px-2 py-1 rounded-lg bg-[#F4F2FA] border border-[#DCDFF2] text-[#661190] font-bold items-center gap-1">
          <PhTrophy weight="duotone" class="w-3.5 h-3.5" /> Quiz
        </RouterLink>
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
         DYNAMIC MULTI-PROJECTOR SWITCHER STRIP (Add/Remove P1..P4, starts at P1)
         ======================================================================= -->
    <div class="shrink-0 bg-white/95 border-b border-[#DCDFF2] px-2 py-1 flex flex-wrap items-center gap-1.5">
      <div
        v-for="proj in visibleProjectorSlots"
        :key="proj.id"
        role="button"
        tabindex="0"
        class="flex-1 min-w-[200px] rounded-xl border-2 px-2 py-1 flex items-center justify-between gap-2 cursor-pointer transition-all"
        :class="
          activeScreenId === proj.id
            ? proj.ringClass + ' shadow-xs'
            : 'border-[#DCDFF2] bg-[#F4F2FA]/70 hover:border-[#911CCB]/50'
        "
        @click="selectProjector(proj.id)"
        @keydown.enter="selectProjector(proj.id)"
      >
        <div class="flex items-center gap-2 min-w-0">
          <span
            class="px-1.5 py-0.5 rounded-md font-black text-[10px] tracking-wider shrink-0"
            :class="proj.badgeClass"
          >
            {{ proj.code }}
          </span>
          <div class="min-w-0">
            <div class="font-extrabold text-[11px] text-[#2B0942] truncate leading-tight flex items-center gap-1">
              <span class="truncate">{{ getScreenLabel(proj.id) }}</span>
              <span
                v-if="activeScreenId === proj.id"
                class="px-1 py-0.2 rounded bg-[#2B0942] text-[#FDE68A] text-[8px] font-black uppercase shrink-0"
              >
                AKTIF
              </span>
            </div>
            <div class="text-[10px] font-bold truncate flex items-center gap-1" :class="getScreenState(proj.id)?.blackout ? 'text-rose-600' : 'text-[#6B5B7B]'">
              <span
                class="w-1.5 h-1.5 rounded-full shrink-0"
                :class="getScreenState(proj.id)?.blackout ? 'bg-rose-500' : 'bg-emerald-500'"
              ></span>
              <span class="truncate">{{ getScreenModeLabel(proj.id) }}</span>
            </div>
          </div>
        </div>

        <div class="flex items-center gap-1 shrink-0" @click.stop>
          <button
            type="button"
            class="p-1 rounded-lg border transition-colors"
            :class="
              getScreenState(proj.id)?.blackout
                ? 'bg-rose-600 text-white border-rose-600'
                : 'bg-white border-[#DCDFF2] text-[#6B5B7B] hover:text-rose-600'
            "
            :title="getScreenState(proj.id)?.blackout ? `Nyalakan P${proj.id}` : `Blackout (Gelapkan) P${proj.id}`"
            @click="toggleProjectorBlackout(proj.id)"
          >
            <PhEyeSlash v-if="getScreenState(proj.id)?.blackout" weight="fill" class="w-3 h-3" />
            <PhEye v-else weight="duotone" class="w-3 h-3" />
          </button>
          <button
            type="button"
            class="p-1 rounded-lg bg-white border border-[#DCDFF2] text-[#6B5B7B] hover:text-[#661190]"
            :title="`Ganti nama P${proj.id}`"
            @click="renameProjector(proj.id)"
          >
            <PhPencilSimple weight="bold" class="w-3 h-3" />
          </button>
          <RouterLink
            :to="`/stage?screen=${proj.id}`"
            target="_blank"
            class="p-1 rounded-lg bg-white border border-[#DCDFF2] text-[#661190] hover:bg-[#F3E8FF]"
            :title="`Buka jendela Proyektor P${proj.id} (/stage?screen=${proj.id})`"
          >
            <PhMonitorPlay weight="duotone" class="w-3 h-3" />
          </RouterLink>
          <button
            v-if="visibleProjectorSlots.length > 1"
            type="button"
            class="p-1 rounded-lg bg-white border border-[#DCDFF2] text-[#6B5B7B] hover:text-rose-600"
            :title="`Kurangi proyektor ${proj.code}`"
            @click="removeProjectorSlot(proj.id)"
          >
            <PhX weight="bold" class="w-3 h-3" />
          </button>
        </div>
      </div>

      <button
        v-if="canAddProjector"
        type="button"
        class="px-3 py-2 rounded-xl border border-dashed border-[#911CCB]/50 bg-[#F4F2FA]/70 hover:bg-[#F3E8FF] text-[#661190] font-extrabold text-[11px] flex items-center gap-1 shrink-0 transition-all"
        title="Tambah slot proyektor (maks. 4)"
        @click="addProjectorSlot"
      >
        <PhPlus weight="bold" class="w-3.5 h-3.5" />
        <span>Proyektor</span>
      </button>
    </div>

    <!-- =======================================================================
         TOP HALF: OBS STUDIO DUAL MONITORS (Preview | Transition | Program LIVE)
         ======================================================================= -->
    <section class="flex-1 min-h-0 overflow-hidden p-2 grid grid-cols-1 lg:grid-cols-12 gap-2 items-stretch">
      <!-- LEFT MONITOR: PREVIEW -->
      <div class="lg:col-span-5 h-full min-h-0 overflow-hidden flex flex-col gap-1.5 bg-white rounded-xl border border-[#DCDFF2] p-2">
        <div class="flex items-center justify-between px-1 shrink-0 gap-1">
          <span class="font-extrabold text-[11px] uppercase tracking-wider text-[#661190] flex items-center gap-1.5 truncate">
            <span class="px-1.5 py-0.5 rounded font-black text-[9px]" :class="activeScreenMeta.badgeClass">{{ activeScreenMeta.code }}</span>
            <span class="truncate">Preview · {{ previewModeLabel }}</span>
          </span>
          <div class="flex items-center gap-1 shrink-0">
            <button
              type="button"
              :disabled="!adminStore.activePPTSlides.length"
              class="w-6 h-6 rounded bg-[#F4F2FA] border border-[#DCDFF2] flex items-center justify-center disabled:opacity-40"
              @click="stepPreviewSlide(-1)"
            >
              <PhCaretLeft weight="bold" class="w-3.5 h-3.5" />
            </button>
            <span class="px-2 py-0.5 rounded bg-[#F4F2FA] border border-[#DCDFF2] font-extrabold text-[10px] tabular-nums text-[#661190]">
              Slide {{ adminStore.activePPTSlides.length ? `${displayPreviewSlideNum}/${adminStore.activePPTSlides.length}` : '0/0' }}
            </span>
            <button
              type="button"
              :disabled="!adminStore.activePPTSlides.length"
              class="w-6 h-6 rounded elok-purple-grad text-white flex items-center justify-center disabled:opacity-40"
              @click="stepPreviewSlide(1)"
            >
              <PhCaretRight weight="bold" class="w-3.5 h-3.5" />
            </button>
          </div>
        </div>
        <div
          class="flex-1 min-h-[180px] lg:min-h-0 w-full flex items-center justify-center overflow-hidden"
          style="container-type: size"
        >
          <div style="width: min(100cqw, calc(100cqh * 16 / 9)); height: min(100cqh, calc(100cqw * 9 / 16))">
            <StageMonitorPreview
              class="w-full h-full"
              :mode="previewMode"
              :mode-label="previewModeLabel"
              :slide="previewPPTSlide"
              :slide-num="displayPreviewSlideNum"
              :total-slides="adminStore.activePPTSlides.length"
              :deck-title="adminStore.activePPTDeck?.title"
              :active-session-label="activeSessionLabel"
              :active-rundown="activeRundown"
              :next-rundown="nextRundown"
              :timer-title="eventStore.timer.session_title"
              :timer-running="eventStore.timer.status === 'RUNNING'"
              :formatted-time="formattedTime"
              :timer-progress-pct="timerProgressPct"
              :timer-status-label="timerStatusLabel"
              :hide-stage-timer="hideStageTimer"
              :flash-cue-text="eventStore.timer.flash_cue_text"
              :bg-preset="activeBgPreset"
              :bg-image-u-r-l="activeBgImageURL"
              :bg-overlay-alpha="activeBgOverlayAlpha"
              :bg-gradient="activeBgGradient"
              :bg-tint="activeBgTint"
              :launch-kicker="launchForm.kicker"
              :launch-step="previewLaunchStep"
              :launch-title="launchForm.title"
              :launch-logo-u-r-l="activeScreenState?.launch_logo_url"
              :custom-badge="customSlideBadge"
              :custom-title="customSlideTitle"
              :custom-subtitle="customSlideSubtitle"
              :wall-photos="wallSummary.photos"
              :wall-resolutions="wallSummary.resolutions"
              :quiz-status-label="quizStatusLabel"
              :quiz-question-text="quizLiveState?.active_question?.question_text"
              :video-url="selectedStageVideo?.file_url || activeScreenState?.video_url"
              :video-title="selectedStageVideo?.title || activeScreenState?.video_title"
              :video-status="isLiveStageVideoPlaying && activeScreenState?.video_url === selectedStageVideo?.file_url ? 'PLAYING' : 'PAUSED'"
            />
          </div>
        </div>
      </div>

      <!-- CENTER TRANSITION BRIDGE (Authentic OBS Center Controls) -->
      <div class="lg:col-span-2 h-full min-h-0 overflow-y-auto flex lg:flex-col items-center justify-center gap-1.5 px-1">
        <button
          type="button"
          class="w-full py-2 px-2.5 rounded-xl elok-purple-grad text-white font-extrabold text-xs flex items-center justify-center gap-1.5 shadow-md active:scale-95 transition-all"
          @click="transitionToProgram(false)"
        >
          <PhArrowsLeftRight weight="bold" class="w-4 h-4 shrink-0" />
          <span class="truncate">Tayang {{ activeScreenMeta.code }}</span>
        </button>

        <button
          type="button"
          class="w-full py-1.5 px-2.5 rounded-xl bg-amber-400 hover:bg-amber-300 text-[#0A0D14] font-extrabold text-[11px] flex items-center justify-center gap-1 shadow-xs active:scale-95 transition-all"
          title="Kirim tampilan Preview serentak ke semua 4 proyektor (P1–P4)"
          @click="transitionToProgram(true)"
        >
          <PhBroadcast weight="fill" class="w-3.5 h-3.5 shrink-0" />
          <span class="truncate">Semua (P1–P4)</span>
        </button>

        <button
          type="button"
          class="w-full py-1.5 px-2.5 rounded-xl border font-extrabold text-[11px] flex items-center justify-center gap-1 transition-all"
          :class="
            isActiveScreenBlackout
              ? 'bg-rose-600 text-white border-rose-600 shadow-xs'
              : 'bg-white border-[#DCDFF2] text-[#2B0942] hover:border-rose-400'
          "
          @click="toggleProjectorBlackout(activeScreenId)"
        >
          <PhEyeSlash v-if="isActiveScreenBlackout" weight="fill" class="w-3.5 h-3.5 shrink-0" />
          <PhEye v-else weight="duotone" class="w-3.5 h-3.5 shrink-0" />
          <span>{{ isActiveScreenBlackout ? `Nyalakan ${activeScreenMeta.code}` : `Blackout ${activeScreenMeta.code}` }}</span>
        </button>

        <label class="w-full px-2.5 py-1.5 rounded-xl bg-white border border-[#DCDFF2] flex items-center justify-center gap-1.5 font-bold cursor-pointer select-none">
          <input v-model="directLiveMode" type="checkbox" class="accent-[#661190]" />
          <span>Langsung</span>
        </label>

        <button
          v-if="previewPPTSlide"
          type="button"
          class="w-full py-1.5 px-2.5 rounded-xl bg-amber-50 border border-amber-200 text-amber-800 font-bold flex items-center justify-center gap-1"
          @click="activeModal = 'notes'"
        >
          <PhNote weight="duotone" class="w-3.5 h-3.5" /> Catatan
        </button>
      </div>

      <!-- RIGHT MONITOR: PROGRAM (LIVE ON ACTIVE PROJECTOR) -->
      <div class="lg:col-span-5 h-full min-h-0 overflow-hidden flex flex-col gap-1.5 bg-white rounded-xl border border-[#DCDFF2] p-2">
        <div class="flex items-center justify-between px-1 shrink-0 gap-1">
          <span class="font-extrabold text-[11px] uppercase tracking-wider flex items-center gap-1.5 truncate">
            <span class="px-1.5 py-0.5 rounded font-black text-[9px]" :class="activeScreenMeta.badgeClass">{{ activeScreenMeta.code }}</span>
            <span class="w-2 h-2 rounded-full shrink-0" :class="isActiveScreenBlackout ? 'bg-zinc-500' : 'bg-rose-500 animate-pulse'"></span>
            <span class="truncate">{{ isActiveScreenBlackout ? 'BLACKOUT' : `Program · ${stageModeLabel}` }}</span>
          </span>
          <div class="flex items-center gap-1 shrink-0">
            <button
              type="button"
              :disabled="!adminStore.activePPTSlides.length"
              class="w-6 h-6 rounded bg-[#F4F2FA] border border-[#DCDFF2] flex items-center justify-center disabled:opacity-40"
              @click="stepPPTSlide(-1)"
            >
              <PhCaretLeft weight="bold" class="w-3.5 h-3.5" />
            </button>
            <span class="px-2 py-0.5 rounded bg-rose-50 border border-rose-200 font-extrabold text-[10px] tabular-nums text-rose-700">
              LIVE {{ adminStore.activePPTSlides.length ? `${displayActiveSlideNum}/${adminStore.activePPTSlides.length}` : '' }}
            </span>
            <button
              type="button"
              :disabled="!adminStore.activePPTSlides.length"
              class="w-6 h-6 rounded bg-rose-600 text-white flex items-center justify-center disabled:opacity-40"
              @click="stepPPTSlide(1)"
            >
              <PhCaretRight weight="bold" class="w-3.5 h-3.5" />
            </button>
          </div>
        </div>
        <div
          class="flex-1 min-h-[180px] lg:min-h-0 w-full flex items-center justify-center overflow-hidden"
          style="container-type: size"
        >
          <div style="width: min(100cqw, calc(100cqh * 16 / 9)); height: min(100cqh, calc(100cqw * 9 / 16))">
            <StageMonitorPreview
              class="w-full h-full"
              :is-program="true"
              :blackout="isActiveScreenBlackout"
              :projector-badge="`${activeScreenMeta.code} · ${getScreenLabel(activeScreenId)}`"
              :mode="stageMode"
              :mode-label="stageModeLabel"
              :slide="currentPPTSlide"
              :slide-num="displayActiveSlideNum"
              :total-slides="adminStore.activePPTSlides.length"
              :deck-title="adminStore.activePPTDeck?.title"
              :active-session-label="activeSessionLabel"
              :active-rundown="activeRundown"
              :next-rundown="nextRundown"
              :timer-title="eventStore.timer.session_title"
              :timer-running="eventStore.timer.status === 'RUNNING'"
              :formatted-time="formattedTime"
              :timer-progress-pct="timerProgressPct"
              :timer-status-label="timerStatusLabel"
              :hide-stage-timer="hideStageTimer"
              :flash-cue-text="eventStore.timer.flash_cue_text"
              :bg-preset="activeBgPreset"
              :bg-image-u-r-l="activeBgImageURL"
              :bg-overlay-alpha="activeBgOverlayAlpha"
              :bg-gradient="activeBgGradient"
              :bg-tint="activeBgTint"
              :launch-kicker="activeScreenState?.launch_kicker || launchForm.kicker"
              :launch-step="activeScreenState?.launch_step ?? 3"
              :launch-title="activeScreenState?.launch_title || launchForm.title"
              :launch-logo-u-r-l="activeScreenState?.launch_logo_url"
              :custom-badge="activeScreenState?.custom_badge || customSlideBadge"
              :custom-title="activeScreenState?.custom_title || customSlideTitle"
              :custom-subtitle="activeScreenState?.custom_subtitle || customSlideSubtitle"
              :wall-photos="wallSummary.photos"
              :wall-resolutions="wallSummary.resolutions"
              :quiz-status-label="quizStatusLabel"
              :quiz-question-text="quizLiveState?.active_question?.question_text"
              :video-url="activeScreenState?.video_url"
              :video-title="activeScreenState?.video_title"
              :video-status="activeScreenState?.video_status"
            />
          </div>
        </div>
      </div>
    </section>

    <!-- =======================================================================
         BOTTOM HALF: 4 OBS STUDIO DOCKS (Scenes | Sources | Audio Mixer | Controls)
         ======================================================================= -->
    <section class="lg:h-[43%] lg:min-h-[250px] shrink-0 px-2 pb-2 grid grid-cols-1 md:grid-cols-2 lg:grid-cols-12 gap-2">
      <!-- DOCK 1: SCENES (With Per-Projector Live Assignment Badges P1..P4) -->
      <div class="lg:col-span-2 bg-white rounded-xl border border-[#DCDFF2] flex flex-col min-h-0 overflow-hidden">
        <div class="px-2.5 py-1.5 border-b border-[#DCDFF2] flex items-center justify-between gap-1 shrink-0">
          <span class="font-extrabold text-[11px] uppercase tracking-wider text-[#6B5B7B]">Scenes</span>
          <span class="px-1.5 py-0.5 rounded font-black text-[9px]" :class="activeScreenMeta.badgeClass">{{ activeScreenMeta.code }}</span>
        </div>
        <div class="flex-1 overflow-y-auto p-1.5 space-y-0.5">
          <button
            v-for="sc in OBS_SCENES"
            :key="sc.mode"
            type="button"
            class="w-full px-2 py-1.5 rounded-lg text-left font-bold flex items-center justify-between gap-1 transition-colors"
            :class="
              previewMode === sc.mode
                ? 'elok-purple-grad text-white'
                : 'hover:bg-[#F4F2FA] text-[#2B0942]'
            "
            @click="selectScene(sc.mode, false)"
            @dblclick="selectScene(sc.mode, true)"
          >
            <span class="truncate">{{ sc.label }}</span>
            <span v-if="getProjectorsOnMode(sc.mode).length" class="flex items-center gap-0.5 shrink-0">
              <span
                v-for="p in getProjectorsOnMode(sc.mode)"
                :key="p.id"
                class="px-1 py-0.5 rounded text-[8px] font-black leading-none"
                :class="p.badgeClass"
                :title="`Sedang tampil di ${p.code} (${getScreenLabel(p.id)})`"
              >
                {{ p.code }}
              </span>
            </span>
          </button>
        </div>
      </div>

      <!-- DOCK 2: SOURCES (Contextual to Selected Scene) -->
      <div class="lg:col-span-4 bg-white rounded-xl border border-[#DCDFF2] flex flex-col min-h-0 overflow-hidden">
        <div class="px-2.5 py-1.5 border-b border-[#DCDFF2] flex items-center justify-between gap-2 shrink-0">
          <span class="font-extrabold text-[11px] uppercase tracking-wider text-[#6B5B7B]">
            Sources · {{ previewModeLabel }}
          </span>
          <div class="flex items-center gap-1">
            <button
              v-if="previewMode === 'PPT_SLIDE'"
              type="button"
              class="px-2 py-0.5 rounded bg-[#F3E8FF] text-[#661190] font-extrabold flex items-center gap-1"
              @click="activeModal = 'import_slide'"
            >
              <PhPlus weight="bold" class="w-3 h-3" /> Import
            </button>
            <div v-else-if="previewMode === 'VIDEO'" class="flex items-center gap-1">
              <label
                class="px-2 py-0.5 rounded bg-emerald-600 text-white font-extrabold flex items-center gap-1 cursor-pointer"
                :class="savingLocalVideo ? 'opacity-60 pointer-events-none' : ''"
                title="Putar langsung dari SSD laptop tanpa upload ke server (0% lag)"
              >
                <PhFilmStrip weight="bold" class="w-3 h-3" />
                <span>{{ savingLocalVideo ? 'Menyimpan...' : 'Video Lokal' }}</span>
                <input
                  ref="localVideoInputRef"
                  type="file"
                  accept="video/mp4,video/webm,video/quicktime,.mp4,.webm,.mov,.ogv"
                  class="hidden"
                  @change="onLocalVideoPicked"
                />
              </label>
              <label
                class="px-2 py-0.5 rounded bg-[#F3E8FF] text-[#661190] font-extrabold flex items-center gap-1 cursor-pointer"
                :class="uploadingStageVideo ? 'opacity-60 pointer-events-none' : ''"
                title="Upload ke server (untuk multi-laptop, maks. 200 MB)"
              >
                <PhCloudArrowUp weight="bold" class="w-3 h-3" />
                <span>{{ uploadingStageVideo ? 'Mengunggah...' : 'Server' }}</span>
                <input
                  ref="stageVideoInputRef"
                  type="file"
                  accept="video/mp4,video/webm,video/quicktime,.mp4,.webm,.mov,.ogv"
                  class="hidden"
                  @change="onStageVideoPicked"
                />
              </label>
            </div>
            <button
              v-else-if="previewMode === 'LIVE_AGENDA' || previewMode === 'RUNDOWN_DAY1' || previewMode === 'RUNDOWN_DAY2'"
              type="button"
              class="px-2 py-0.5 rounded bg-[#F3E8FF] text-[#661190] font-extrabold flex items-center gap-1"
              @click="activeModal = 'manage_rundown'"
            >
              <PhPlus weight="bold" class="w-3 h-3" /> Kelola
            </button>
            <button
              v-else-if="previewMode === 'QUIZ_LIVE'"
              type="button"
              class="px-2 py-0.5 rounded bg-[#F3E8FF] text-[#661190] font-extrabold flex items-center gap-1"
              @click="activeModal = 'manage_quiz'"
            >
              <PhPlus weight="bold" class="w-3 h-3" /> Kelola
            </button>
          </div>
        </div>

        <div class="flex-1 overflow-y-auto p-2 space-y-1.5">
          <!-- SOURCE: SLIDES -->
          <template v-if="previewMode === 'PPT_SLIDE'">
            <div v-if="adminStore.pptDecks.length > 0" class="flex flex-wrap gap-1 pb-1 border-b border-[#DCDFF2]">
              <div
                v-for="d in adminStore.pptDecks"
                :key="d.id"
                class="inline-flex items-center rounded-lg border overflow-hidden text-[11px]"
                :class="activePPTDeckId === d.id ? 'border-[#911CCB] bg-[#F3E8FF]' : 'border-[#DCDFF2] bg-[#F4F2FA]'"
              >
                <button type="button" class="px-2 py-1 font-bold" @click="selectPPTDeck(d.id)">
                  {{ d.title }} ({{ d.slide_count }})
                </button>
                <button type="button" class="px-1.5 py-1 text-rose-600 hover:bg-rose-50" @click="removePPTDeck(d.id)">
                  <PhTrash weight="bold" class="w-3 h-3" />
                </button>
              </div>
            </div>
            <div v-if="!adminStore.activePPTSlides.length" class="p-4 text-center text-[#6B5B7B]">
              Belum ada slide. Klik <strong>+ Import</strong> di atas.
            </div>
            <div v-else class="space-y-1">
              <div
                v-for="s in adminStore.activePPTSlides"
                :key="s.id"
                class="px-2.5 py-1.5 rounded-lg border flex items-center justify-between gap-2 cursor-pointer transition-colors"
                :class="
                  previewSlideNum === s.slide_number
                    ? 'bg-[#F3E8FF] border-[#911CCB]'
                    : 'bg-[#F4F2FA] border-[#DCDFF2] hover:border-[#911CCB]'
                "
                @click="selectPreviewSlide(s.slide_number, false)"
                @dblclick="selectPreviewSlide(s.slide_number, true)"
              >
                <div class="flex items-center gap-2 min-w-0">
                  <span class="px-1.5 py-0.5 rounded bg-white border border-[#DCDFF2] text-[10px] font-black text-[#661190] shrink-0">
                    {{ s.slide_number }}
                  </span>
                  <span class="font-bold truncate">{{ s.title }}</span>
                </div>
                <div class="flex items-center gap-1 shrink-0">
                  <span v-if="stageMode === 'PPT_SLIDE' && activePPTSlideNum === s.slide_number" class="px-1.5 py-0.5 rounded bg-rose-600 text-white text-[9px] font-black">LIVE</span>
                  <button type="button" class="p-1 rounded hover:bg-white text-[#661190]" @click.stop="openSlideEditor(s)">
                    <PhPencilSimple weight="bold" class="w-3.5 h-3.5" />
                  </button>
                </div>
              </div>
            </div>
          </template>

          <!-- SOURCE: VIDEO PANGGUNG (100% Clean Projector Playback, Operator-Only Controls) -->
          <template v-else-if="previewMode === 'VIDEO'">
            <div class="p-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2] space-y-2">
              <div class="flex items-center justify-between gap-2">
                <div class="min-w-0 flex items-center gap-1.5">
                  <PhFilmStrip weight="duotone" class="w-4 h-4 text-[#661190] shrink-0" />
                  <span class="font-extrabold truncate">
                    {{ selectedStageVideo?.title || 'Belum ada video dipilih' }}
                  </span>
                </div>
                <span
                  v-if="activeScreenState?.mode === 'VIDEO'"
                  class="px-1.5 py-0.5 rounded text-[9px] font-black uppercase shrink-0"
                  :class="isLiveStageVideoPlaying ? 'bg-emerald-600 text-white' : 'bg-amber-400 text-[#0A0D14]'"
                >
                  {{ isLiveStageVideoPlaying ? 'PLAYING' : 'STANDBY' }}
                </span>
              </div>

              <!-- Operator-Only Live Progress (NEVER shown on projector) -->
              <div v-if="selectedStageVideo" class="space-y-1">
                <div class="flex items-center justify-between text-[10px] font-bold text-[#6B5B7B] tabular-nums">
                  <span>Progres {{ activeScreenMeta.code }} (khusus operator)</span>
                  <span>
                    {{ formatAudioTime(liveStageVideoPositionSec) }}
                    <template v-if="liveStageVideoDurationSec > 0"> / {{ formatAudioTime(liveStageVideoDurationSec) }}</template>
                  </span>
                </div>
                <div class="h-1.5 rounded-full bg-black/15 overflow-hidden">
                  <div class="h-full elok-purple-grad transition-all duration-300" :style="{ width: `${liveStageVideoProgressPct}%` }"></div>
                </div>
              </div>

              <!-- Primary Playback Controls -->
              <div
                v-if="selectedStageVideo && selectedStageVideo.source === 'SERVER' && selectedStageVideo.file_size > 40 * 1024 * 1024"
                class="px-2 py-1.5 rounded-lg bg-amber-500/15 border border-amber-500/40 text-amber-300 text-[10px] font-bold leading-snug"
              >
                Video server berukuran besar ({{ formatFileSizeMB(selectedStageVideo.file_size) }}) rawan buffering lewat internet. Klik tombol hijau <strong>Video Lokal</strong> di atas untuk memutar langsung dari SSD laptop (0% lag).
              </div>
              <div class="flex flex-wrap items-center gap-1.5">
                <button
                  type="button"
                  :disabled="!selectedStageVideo"
                  class="flex-1 min-w-[100px] py-1.5 px-2.5 rounded-lg font-extrabold text-[11px] flex items-center justify-center gap-1 disabled:opacity-40 transition-all"
                  :class="isLiveStageVideoPlaying ? 'bg-amber-400 text-[#0A0D14]' : 'elok-purple-grad text-white'"
                  @click="sendStageVideoControl(isLiveStageVideoPlaying ? 'PAUSE' : 'PLAY', false)"
                >
                  <PhPause v-if="isLiveStageVideoPlaying" weight="fill" class="w-3.5 h-3.5" />
                  <PhPlay v-else weight="fill" class="w-3.5 h-3.5" />
                  <span>{{ isLiveStageVideoPlaying ? `Pause ${activeScreenMeta.code}` : `Play di ${activeScreenMeta.code}` }}</span>
                </button>
                <button
                  type="button"
                  :disabled="!selectedStageVideo"
                  title="Putar ulang dari 00:00"
                  class="py-1.5 px-2.5 rounded-lg bg-white border border-[#DCDFF2] font-bold text-[11px] flex items-center gap-1 disabled:opacity-40"
                  @click="sendStageVideoControl('RESTART', false)"
                >
                  <PhArrowCounterClockwise weight="bold" class="w-3.5 h-3.5" />
                  <span>00:00</span>
                </button>
                <button
                  type="button"
                  :disabled="!selectedStageVideo"
                  title="Putar serentak di semua proyektor (P1–P4)"
                  class="py-1.5 px-2 rounded-lg bg-amber-400 text-[#0A0D14] font-extrabold text-[10px] flex items-center gap-1 disabled:opacity-40"
                  @click="sendStageVideoControl('PLAY', true)"
                >
                  <PhBroadcast weight="fill" class="w-3.5 h-3.5" />
                  <span>Semua</span>
                </button>
              </div>

              <!-- Compact Audio / Loop / End Action Settings -->
              <div class="flex flex-wrap items-center justify-between gap-1.5 pt-1 border-t border-[#DCDFF2]/70 text-[10px]">
                <div class="flex items-center gap-1">
                  <button
                    type="button"
                    class="px-2 py-1 rounded-md border font-bold flex items-center gap-1"
                    :class="videoMuted ? 'bg-rose-600 text-white border-rose-600' : 'bg-white border-[#DCDFF2] text-[#2B0942]'"
                    @click="videoMuted = !videoMuted; syncStageVideoOptions()"
                  >
                    <PhSpeakerSlash v-if="videoMuted" weight="bold" class="w-3 h-3" />
                    <PhSpeakerHigh v-else weight="bold" class="w-3 h-3" />
                    <span>{{ videoMuted ? 'Mute' : 'Suara ON' }}</span>
                  </button>
                  <button
                    type="button"
                    class="px-2 py-1 rounded-md border font-bold flex items-center gap-1"
                    :class="videoLoop ? 'bg-[#661190] text-white border-[#661190]' : 'bg-white border-[#DCDFF2] text-[#2B0942]'"
                    @click="videoLoop = !videoLoop; if (videoLoop) videoEndAction = 'LOOP'; else if (videoEndAction === 'LOOP') videoEndAction = 'HOLD'; syncStageVideoOptions()"
                  >
                    <PhRepeat weight="bold" class="w-3 h-3" />
                    <span>Loop</span>
                  </button>
                </div>
                <select
                  v-model="videoEndAction"
                  class="px-2 py-1 rounded-md bg-white border border-[#DCDFF2] font-bold text-[10px]"
                  @change="videoLoop = videoEndAction === 'LOOP'; syncStageVideoOptions()"
                >
                  <option value="HOLD">Selesai: Diam di frame akhir</option>
                  <option value="WELCOME">Selesai: Kembali ke Welcome</option>
                  <option value="LOOP">Selesai: Ulang terus (Loop)</option>
                </select>
              </div>
            </div>

            <!-- Uploaded & Local Video Library -->
            <div v-if="!allStageVideos.length" class="p-3 rounded-xl border border-dashed border-[#DCDFF2] text-center space-y-1.5 text-[#6B5B7B]">
              <div class="font-bold">Belum ada video panggung</div>
              <div class="text-[10px]">
                Gunakan <strong>Video Lokal</strong> (diputar langsung dari SSD laptop, 0% lag &amp; tanpa batas Wi-Fi) atau <strong>Server</strong> (maks. 200 MB).
              </div>
            </div>
            <div v-else class="space-y-1">
              <div
                v-for="v in allStageVideos"
                :key="v.key"
                class="px-2.5 py-1.5 rounded-lg border flex items-center justify-between gap-2 cursor-pointer transition-colors"
                :class="
                  selectedStageVideo?.key === v.key
                    ? 'bg-[#F3E8FF] border-[#911CCB]'
                    : 'bg-[#F4F2FA] border-[#DCDFF2] hover:border-[#911CCB]'
                "
                @click="selectedVideoKey = v.key"
                @dblclick="selectedVideoKey = v.key; sendStageVideoControl('PLAY', false)"
              >
                <div class="min-w-0 flex-1">
                  <div class="flex items-center gap-1.5 min-w-0">
                    <span
                      class="px-1.5 py-0.5 rounded text-[8px] font-black uppercase shrink-0"
                      :class="v.source === 'LOCAL' ? 'bg-emerald-600 text-white' : 'bg-indigo-500/20 text-indigo-300'"
                    >
                      {{ v.source === 'LOCAL' ? 'LOKAL · SSD' : 'SERVER' }}
                    </span>
                    <span class="font-bold truncate">{{ v.title }}</span>
                  </div>
                  <div class="text-[10px] text-[#6B5B7B] tabular-nums">
                    {{ v.duration_sec > 0 ? formatAudioTime(v.duration_sec) : 'Video' }} · {{ formatFileSizeMB(v.file_size) }}
                  </div>
                </div>
                <div class="flex items-center gap-1 shrink-0">
                  <span
                    v-if="activeScreenState?.mode === 'VIDEO' && activeScreenState?.video_url === v.file_url"
                    class="px-1.5 py-0.5 rounded bg-rose-600 text-white text-[9px] font-black"
                  >
                    LIVE
                  </span>
                  <button
                    type="button"
                    class="p-1 rounded bg-[#661190] text-white"
                    title="Putar langsung"
                    @click.stop="selectedVideoKey = v.key; sendStageVideoControl('PLAY', false)"
                  >
                    <PhPlay weight="fill" class="w-3 h-3" />
                  </button>
                  <button
                    type="button"
                    class="p-1 rounded text-rose-600 hover:bg-rose-50"
                    title="Hapus video"
                    @click.stop="removeStageVideo(v)"
                  >
                    <PhTrash weight="bold" class="w-3.5 h-3.5" />
                  </button>
                </div>
              </div>
            </div>
          </template>

          <!-- SOURCE: RUNDOWN / SESI -->
          <template v-else-if="previewMode === 'LIVE_AGENDA' || previewMode === 'RUNDOWN_DAY1' || previewMode === 'RUNDOWN_DAY2'">
            <div
              v-for="item in adminStore.rundown"
              :key="item.id"
              class="px-2.5 py-1.5 rounded-lg border flex items-center justify-between gap-2"
              :class="item.is_active ? 'bg-[#F3E8FF] border-[#911CCB]' : 'bg-[#F4F2FA] border-[#DCDFF2]'"
            >
              <div class="flex items-center gap-2 min-w-0">
                <span class="font-ppt-num font-black text-[#661190] shrink-0">{{ item.start_time }}</span>
                <span class="font-bold truncate">{{ item.title }}</span>
              </div>
              <button
                type="button"
                class="px-2 py-0.5 rounded-lg font-extrabold text-[10px] shrink-0"
                :class="item.is_active ? 'bg-[#661190] text-white' : 'bg-white border border-[#DCDFF2] text-[#661190]'"
                @click="activateRundownSession(item)"
              >
                {{ item.is_active ? 'Aktif' : 'Pilih' }}
              </button>
            </div>
          </template>

          <!-- SOURCE: QUIZ -->
          <template v-else-if="previewMode === 'QUIZ_LIVE'">
            <div class="flex flex-wrap gap-1 pb-1.5 border-b border-[#DCDFF2]">
              <button type="button" class="px-2.5 py-1 rounded-lg bg-[#F5CB5C] text-[#2B0942] font-extrabold" @click="runQuiz('show_leaderboard', 0, 'Klasemen')">Klasemen</button>
              <button type="button" class="px-2.5 py-1 rounded-lg bg-[#F4F2FA] border border-[#DCDFF2] font-bold" @click="runQuiz('set_idle', 0, 'Siap')">Siap</button>
              <button type="button" class="px-2.5 py-1 rounded-lg bg-rose-50 text-rose-700 font-bold" @click="runQuiz('reset_quiz', 0, 'Reset')">Reset</button>
            </div>
            <div
              v-for="(q, idx) in adminStore.quizQuestions"
              :key="q.id"
              class="p-2.5 rounded-xl border flex items-start justify-between gap-2.5 overflow-hidden transition-colors"
              :class="
                quizLiveState?.active_question?.id === q.id
                  ? 'bg-[#F3E8FF] border-indigo-500 ring-1 ring-indigo-500/35'
                  : 'bg-[#F4F2FA] border-[#DCDFF2]'
              "
            >
              <div class="min-w-0 flex-1 overflow-hidden flex items-start gap-2">
                <span class="px-1.5 py-0.5 rounded-md bg-indigo-500/15 text-indigo-400 font-black text-[10px] leading-none shrink-0 mt-0.5 tabular-nums">
                  #{{ idx + 1 }}
                </span>
                <p
                  class="min-w-0 flex-1 font-bold leading-snug line-clamp-2 break-words"
                  :title="q.question_text"
                >
                  {{ q.question_text }}
                </p>
              </div>
              <div class="flex items-center gap-1.5 shrink-0 pt-0.5">
                <button
                  type="button"
                  class="px-2.5 py-1 rounded-md elok-purple-grad text-white font-extrabold text-[10px] whitespace-nowrap"
                  @click="runQuiz('open_question', q.id, `Soal #${idx + 1}`)"
                >
                  Buka
                </button>
                <button
                  type="button"
                  class="px-2.5 py-1 rounded-md bg-emerald-600 text-white font-extrabold text-[10px] whitespace-nowrap"
                  @click="runQuiz('reveal_answer', q.id, 'Jawaban')"
                >
                  Jawab
                </button>
              </div>
            </div>
          </template>

          <!-- SOURCE: LAUNCHING -->
          <template v-else-if="previewMode === 'LAUNCHING'">
            <div class="p-2.5 rounded-xl bg-gradient-to-br from-[#2B0942] to-[#192260] text-white space-y-2">
              <div class="text-[10px] font-extrabold text-[#F5CB5C]">COUNTDOWN LIVE</div>
              <div class="flex flex-wrap gap-1.5">
                <button
                  v-for="num in launchCountdownSteps"
                  :key="num"
                  type="button"
                  class="flex-1 min-w-[36px] py-2 rounded-lg bg-white/15 hover:bg-white/25 font-black text-sm"
                  @click="previewLaunchStep = num; triggerLaunching(num)"
                >
                  {{ num }}
                </button>
                <button
                  type="button"
                  class="flex-[2] min-w-[90px] py-2 px-3 rounded-lg bg-[#F5CB5C] text-[#2B0942] font-black text-sm"
                  @click="previewLaunchStep = 0; triggerLaunching(0)"
                >
                  REVEAL!
                </button>
              </div>
            </div>
            <div class="grid grid-cols-2 gap-1.5">
              <input v-model="launchForm.kicker" placeholder="Label Atas" class="p-1.5 rounded-lg bg-[#F4F2FA] border border-[#DCDFF2] font-bold" />
              <input v-model="launchForm.title" placeholder="Judul" class="p-1.5 rounded-lg bg-[#F4F2FA] border border-[#DCDFF2] font-bold" />
            </div>
            <div class="flex items-center justify-between gap-1.5">
              <label class="px-2.5 py-1.5 rounded-lg bg-[#F4F2FA] border border-[#DCDFF2] font-bold text-[#661190] cursor-pointer flex items-center gap-1">
                <PhImage weight="duotone" class="w-3.5 h-3.5" /> Logo
                <input ref="launchLogoInputRef" type="file" accept=".png,.jpg,.jpeg,.webp,.gif" class="hidden" @change="onLaunchLogoPicked" />
              </label>
              <button type="button" :disabled="savingLaunchConfig" class="px-3 py-1.5 rounded-lg elok-purple-grad text-white font-bold" @click="saveLaunchSettings">
                Simpan
              </button>
            </div>
          </template>

          <!-- SOURCE: BANNER -->
          <template v-else-if="previewMode === 'CUSTOM_SLIDE'">
            <div class="flex flex-wrap gap-1">
              <button type="button" class="px-2 py-1 rounded-lg bg-[#F4F2FA] border border-[#DCDFF2] font-bold" @click="applyCustomPreset('JEDA', 'COFFEE BREAK', 'Silakan nikmati hidangan di depan ballroom.')">Break</button>
              <button type="button" class="px-2 py-1 rounded-lg bg-[#F4F2FA] border border-[#DCDFF2] font-bold" @click="applyCustomPreset('MALAM', 'WISUDA LDP', 'Prosesi Wisuda & Sertifikat')">Wisuda</button>
              <button type="button" class="px-2 py-1 rounded-lg bg-[#F4F2FA] border border-[#DCDFF2] font-bold" @click="applyCustomPreset('AWARDING', 'AWARDING NIGHT', 'Apresiasi Insan Terbaik')">Awarding</button>
              <button type="button" class="px-2 py-1 rounded-lg bg-[#F4F2FA] border border-[#DCDFF2] font-bold" @click="applyCustomPreset('KAMAR', 'PEMBAGIAN KAMAR', 'Cek pasangan kamar di Pas QR')">Kamar</button>
            </div>
            <div class="grid grid-cols-12 gap-1.5">
              <input v-model="customSlideBadge" placeholder="Badge" class="col-span-4 p-1.5 rounded-lg bg-[#F4F2FA] border border-[#DCDFF2] font-bold" />
              <input v-model="customSlideTitle" placeholder="Judul" class="col-span-8 p-1.5 rounded-lg bg-[#F4F2FA] border border-[#DCDFF2] font-bold" />
              <input v-model="customSlideSubtitle" placeholder="Keterangan..." class="col-span-12 p-1.5 rounded-lg bg-[#F4F2FA] border border-[#DCDFF2]" />
            </div>
            <div class="flex gap-1.5">
              <button type="button" class="flex-1 py-1.5 rounded-lg elok-purple-grad text-white font-extrabold" @click="sendCustomSlide(false)">
                Tayang di {{ activeScreenMeta.code }}
              </button>
              <button type="button" class="px-2.5 py-1.5 rounded-lg bg-amber-400 text-[#0A0D14] font-extrabold" @click="sendCustomSlide(true)">
                P1–P4
              </button>
            </div>
          </template>

          <!-- SOURCE: WELCOME / TIMER / WALL -->
          <template v-else>
            <div class="p-3 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2] space-y-2">
              <div class="font-extrabold">{{ previewModeLabel }}</div>
              <div class="flex flex-wrap gap-1.5">
                <button type="button" class="px-3 py-1.5 rounded-lg elok-purple-grad text-white font-bold" @click="transitionToProgram(false)">
                  Tayang {{ activeScreenMeta.code }}
                </button>
                <button type="button" class="px-3 py-1.5 rounded-lg bg-amber-400 text-[#0A0D14] font-extrabold" @click="transitionToProgram(true)">
                  Semua (P1–P4)
                </button>
                <button type="button" class="px-3 py-1.5 rounded-lg bg-white border border-[#DCDFF2] text-[#661190] font-bold" @click="activeModal = 'bg'">
                  Background
                </button>
              </div>
            </div>
          </template>
        </div>
      </div>

      <!-- DOCK 3: OBS AUDIO MIXER (Green-Yellow-Red Meter + BGM + MC Bicara + SFX) -->
      <div class="lg:col-span-3 bg-white rounded-xl border border-[#DCDFF2] flex flex-col min-h-0 overflow-hidden">
        <div class="px-2.5 py-1.5 border-b border-[#DCDFF2] flex items-center justify-between shrink-0">
          <span class="font-extrabold text-[11px] uppercase tracking-wider text-[#6B5B7B]">Audio Mixer</span>
          <div class="flex items-center gap-1">
            <button type="button" title="Atur Audio" class="p-1 rounded hover:bg-[#F4F2FA] text-[#661190]" @click="activeModal = 'audio'">
              <PhGear weight="bold" class="w-3.5 h-3.5" />
            </button>
            <button type="button" class="px-2 py-0.5 rounded bg-rose-600 text-white font-extrabold text-[10px]" @click="sound.fadeOutAll(2.0)">
              Fade
            </button>
          </div>
        </div>

        <div class="flex-1 overflow-y-auto p-2 space-y-2">
          <!-- Master Strip with OBS Green-Yellow-Red Meter -->
          <div class="p-2 rounded-lg bg-[#F4F2FA] border border-[#DCDFF2] space-y-1.5">
            <div class="flex items-center justify-between text-[10px] font-extrabold">
              <span>Master</span>
              <span class="tabular-nums text-[#661190]">{{ sound.isMuted.value ? 'MUTE' : `${Math.round(sound.masterVolume.value * 100)}%` }}</span>
            </div>
            <div class="h-2 rounded-sm bg-black/30 overflow-hidden p-0.5 flex gap-0.5">
              <div
                v-for="seg in 18"
                :key="seg"
                class="flex-1 transition-opacity duration-75"
                :class="seg <= 12 ? 'bg-emerald-400' : seg <= 15 ? 'bg-amber-400' : 'bg-rose-500'"
                :style="{ opacity: sound.vuLevel.value >= seg * 5.5 ? 1 : 0.14 }"
              ></div>
            </div>
            <div class="flex items-center gap-1.5">
              <button type="button" class="p-1 rounded bg-white border border-[#DCDFF2]" @click="sound.setMuted(!sound.isMuted.value)">
                <PhSpeakerSlash v-if="sound.isMuted.value" class="w-3.5 h-3.5 text-rose-500" weight="bold" />
                <PhSpeakerHigh v-else class="w-3.5 h-3.5 text-[#661190]" weight="bold" />
              </button>
              <input
                type="range"
                min="0"
                max="1.2"
                step="0.02"
                :value="sound.masterVolume.value"
                class="flex-1 accent-[#661190]"
                @input="sound.setMasterVolume(Number(($event.target as HTMLInputElement).value))"
              />
            </div>
          </div>

          <!-- BGM Strip + MC Bicara -->
          <div class="p-2 rounded-lg bg-[#F4F2FA] border border-[#DCDFF2] space-y-1.5">
            <div class="flex items-center gap-1">
              <select
                v-model.number="selectedBgmId"
                class="flex-1 min-w-0 px-2 py-1 rounded bg-white border border-[#DCDFF2] font-bold text-[11px]"
                @change="playSelectedBgmFromDropdown"
              >
                <option :value="0">{{ bgmTracksList.length ? 'Pilih BGM...' : 'Belum ada BGM' }}</option>
                <option v-for="t in bgmTracksList" :key="t.id" :value="t.id">{{ t.title }}</option>
              </select>
              <button type="button" class="p-1.5 rounded elok-purple-grad text-white shrink-0" @click="toggleDockBgmPlay">
                <PhPause v-if="sound.bgmPlaying.value" weight="fill" class="w-3.5 h-3.5" />
                <PhPlay v-else weight="fill" class="w-3.5 h-3.5" />
              </button>
            </div>
            <div v-if="sound.bgmDurationSec.value > 0" class="h-1.5 rounded bg-black/20 overflow-hidden">
              <div class="h-full elok-purple-grad" :style="{ width: `${bgmProgressPct}%` }"></div>
            </div>
            <button
              type="button"
              class="w-full py-1.5 rounded-lg font-extrabold text-[11px] flex items-center justify-center gap-1 transition-all"
              :class="sound.isDucking.value ? 'bg-amber-500 text-[#0A0D14]' : 'bg-white border border-[#DCDFF2] text-[#2B0942]'"
              @click="sound.setDucking(!sound.isDucking.value)"
            >
              <PhMicrophoneStage weight="fill" class="w-3.5 h-3.5" />
              {{ sound.isDucking.value ? 'MC Bicara · Aktif' : 'MC Bicara' }}
            </button>
          </div>

          <!-- Soundboard Pads (Audio Resmi & Upload Operator) -->
          <div class="grid grid-cols-2 gap-1.5">
            <button
              v-for="tr in allAudioTracks"
              :key="tr.id"
              type="button"
              class="py-1.5 px-2 rounded-lg border text-left transition-all active:scale-95 flex items-center justify-between gap-1"
              :class="
                sound.activeBgmTrack.value?.file_url === tr.file_url && sound.bgmPlaying.value
                  ? 'elok-purple-grad text-white border-transparent shadow-xs'
                  : 'bg-[#F4F2FA] hover:bg-[#F3E8FF] border-[#DCDFF2] text-[#2B0942]'
              "
              :title="tr.title"
              @click="triggerDockPad(tr)"
            >
              <span class="text-[10px] font-extrabold truncate">{{ shortTrackLabel(tr.title) }}</span>
              <span
                v-if="tr.hotkey"
                class="text-[9px] font-black shrink-0"
                :class="sound.activeBgmTrack.value?.file_url === tr.file_url && sound.bgmPlaying.value ? 'text-[#FDE68A]' : 'text-[#661190]'"
              >
                {{ tr.hotkey }}
              </span>
            </button>
          </div>
        </div>
      </div>

      <!-- DOCK 4: TIMER & OBS CONTROLS -->
      <div class="lg:col-span-3 bg-white rounded-xl border border-[#DCDFF2] flex flex-col min-h-0 overflow-hidden">
        <div class="px-2.5 py-1.5 border-b border-[#DCDFF2] flex items-center justify-between gap-1.5 shrink-0">
          <div class="flex items-center gap-1.5 min-w-0">
            <span class="font-extrabold text-[11px] uppercase tracking-wider text-[#6B5B7B]">Controls</span>
            <span class="px-1.5 py-0.5 rounded font-black text-[9px] shrink-0" :class="activeScreenMeta.badgeClass">
              {{ activeScreenMeta.code }}
            </span>
            <span class="text-[10px] font-bold text-[#6B5B7B] truncate">{{ getScreenLabel(activeScreenId) }}</span>
          </div>
          <span class="font-ppt-num font-black text-sm text-[#661190] tabular-nums shrink-0">{{ formattedTime }}</span>
        </div>

        <div class="flex-1 overflow-y-auto p-2 space-y-2">
          <!-- Active Target Projector Mini Switcher -->
          <div class="p-1.5 rounded-lg bg-[#F4F2FA] border border-[#DCDFF2] flex items-center justify-between gap-1">
            <span class="text-[10px] font-extrabold text-[#6B5B7B] pl-1 shrink-0">Target:</span>
            <div class="flex items-center gap-1 flex-1">
              <button
                v-for="p in visibleProjectorSlots"
                :key="p.id"
                type="button"
                class="flex-1 py-1 rounded font-black text-[10px] transition-all"
                :class="activeScreenId === p.id ? p.badgeClass + ' shadow-xs' : 'bg-white border border-[#DCDFF2] text-[#6B5B7B]'"
                :title="`Kontrol ${p.code} (${getScreenLabel(p.id)})`"
                @click="selectProjector(p.id)"
              >
                {{ p.code }}
              </button>
              <button
                v-if="canAddProjector"
                type="button"
                class="px-2 py-1 rounded bg-white border border-dashed border-[#DCDFF2] text-[#661190] font-black text-[10px]"
                title="Tambah Proyektor"
                @click="addProjectorSlot"
              >
                +
              </button>
            </div>
          </div>
          <!-- Timer Playback & Session Stepper -->
          <div class="p-2 rounded-lg bg-[#F4F2FA] border border-[#DCDFF2] space-y-1.5">
            <div class="font-extrabold truncate text-[11px]">
              {{ activeRundown ? `${activeRundown.start_time} · ${activeRundown.title}` : eventStore.timer.session_title }}
            </div>
            <div class="grid grid-cols-5 gap-1">
              <button type="button" class="py-1.5 rounded bg-emerald-600 text-white flex items-center justify-center" @click="runTimer({ action: 'start' }, 'Timer mulai')">
                <PhPlay weight="fill" class="w-3.5 h-3.5" />
              </button>
              <button type="button" class="py-1.5 rounded bg-amber-500 text-white flex items-center justify-center" @click="runTimer({ action: 'pause' }, 'Timer jeda')">
                <PhPause weight="fill" class="w-3.5 h-3.5" />
              </button>
              <button type="button" class="py-1.5 rounded bg-white border border-[#DCDFF2] flex items-center justify-center" @click="runTimer({ action: 'reset' }, 'Reset')">
                <PhArrowCounterClockwise weight="bold" class="w-3.5 h-3.5" />
              </button>
              <button type="button" class="py-1.5 rounded bg-white border border-[#DCDFF2] font-bold text-[10px]" @click="runTimer({ action: 'adjust_sec', delta_sec: -60 }, '-1m')">-1m</button>
              <button type="button" class="py-1.5 rounded bg-white border border-[#DCDFF2] font-bold text-[10px]" @click="runTimer({ action: 'adjust_sec', delta_sec: 60 }, '+1m')">+1m</button>
            </div>
            <div class="flex items-center gap-1">
              <button type="button" class="w-8 h-7 rounded bg-white border border-[#DCDFF2] flex items-center justify-center" @click="stepRundown(-1)">
                <PhCaretLeft weight="bold" class="w-3.5 h-3.5" />
              </button>
              <div class="flex-1 text-center font-extrabold text-[10px] text-[#661190] tabular-nums">
                Sesi {{ adminStore.rundown.length ? `${activeRundownIndex >= 0 ? activeRundownIndex + 1 : 1}/${adminStore.rundown.length}` : '0/0' }}
              </div>
              <button type="button" class="w-8 h-7 rounded elok-purple-grad text-white flex items-center justify-center" @click="stepRundown(1)">
                <PhCaretRight weight="bold" class="w-3.5 h-3.5" />
              </button>
            </div>
            <div class="flex items-center gap-1 pt-0.5">
              <span class="text-[10px] font-bold text-[#6B5B7B] shrink-0">Suara:</span>
              <button
                v-for="cue in TIMER_REMINDER_CUES"
                :key="cue.minutes"
                type="button"
                class="flex-1 py-1 rounded bg-white border border-[#DCDFF2] font-extrabold text-[10px] text-[#661190]"
                :title="`Putar ${cue.title}`"
                @click="playTimerReminderVoice(cue.minutes)"
              >
                {{ cue.label }}
              </button>
            </div>
            <label class="flex items-center gap-1.5 text-[10px] font-semibold text-[#6B5B7B] cursor-pointer">
              <input v-model="autoTimerReminderVoice" type="checkbox" class="accent-[#661190]" />
              <span class="truncate">Auto suara pengingat (5m / 3m / 1m)</span>
            </label>
            <label class="flex items-center gap-1.5 text-[10px] font-semibold text-[#6B5B7B] cursor-pointer">
              <input v-model="syncStageWithRundown" type="checkbox" class="accent-[#661190]" />
              <span class="truncate">Otomatis tampilkan saat ganti sesi</span>
            </label>
          </div>

          <!-- OBS Stacked Action Buttons -->
          <div class="grid grid-cols-2 gap-1.5">
            <button type="button" class="py-2 px-2.5 rounded-lg bg-[#F4F2FA] hover:bg-[#F3E8FF] border border-[#DCDFF2] font-extrabold flex items-center justify-center gap-1.5" @click="activeModal = 'venue3d'">
              <PhCube weight="duotone" class="w-4 h-4 text-[#661190]" /> Ruang 3D
            </button>
            <button type="button" class="py-2 px-2.5 rounded-lg bg-[#F4F2FA] hover:bg-[#F3E8FF] border border-[#DCDFF2] font-extrabold flex items-center justify-center gap-1.5" @click="activeModal = 'audio'">
              <PhSpeakerHigh weight="duotone" class="w-4 h-4 text-[#661190]" /> Audio
            </button>
            <button type="button" class="py-2 px-2.5 rounded-lg bg-[#F4F2FA] hover:bg-[#F3E8FF] border border-[#DCDFF2] font-extrabold flex items-center justify-center gap-1.5" @click="activeModal = 'bg'">
              <PhPalette weight="duotone" class="w-4 h-4 text-[#661190]" /> Background
            </button>
            <button type="button" class="py-2 px-2.5 rounded-lg bg-[#F4F2FA] hover:bg-[#F3E8FF] border border-[#DCDFF2] font-extrabold flex items-center justify-center gap-1.5" @click="activeModal = 'timer_setup'">
              <PhClock weight="duotone" class="w-4 h-4 text-[#661190]" /> Atur Timer
            </button>
          </div>
        </div>
      </div>
    </section>

    <!-- =======================================================================
         BOTTOM OBS STATUS BAR
         ======================================================================= -->
    <footer class="shrink-0 bg-white border-t border-[#DCDFF2] px-3 py-1 flex flex-wrap items-center justify-between gap-2 text-[11px] font-bold text-[#6B5B7B]">
      <div class="flex flex-wrap items-center gap-2.5">
        <span class="flex items-center gap-1.5 text-emerald-700">
          <span class="w-2 h-2 rounded-full bg-emerald-500"></span> LIVE
        </span>
        <span v-for="p in visibleProjectorSlots" :key="p.id" class="inline-flex items-center gap-1">
          <span class="px-1 rounded text-[9px] font-black" :class="p.badgeClass">{{ p.code }}</span>
          <strong class="text-[#2B0942]">{{ getScreenModeLabel(p.id) }}</strong>
        </span>
        <span>Timer: <strong class="text-[#2B0942] tabular-nums">{{ formattedTime }}</strong></span>
        <span v-if="sound.activeBgmTrack.value" class="hidden xl:inline">
          Audio: <strong class="text-[#661190]">{{ sound.activeBgmTrack.value.title }} ({{ formatAudioTime(sound.bgmCurrentSec.value) }})</strong>
        </span>
      </div>
      <div class="hidden md:flex items-center gap-1.5">
        <PhKeyboard weight="duotone" class="w-3.5 h-3.5 text-[#661190]" />
        <span>←/→ Slide · Spasi Timer</span>
      </div>
    </footer>

    <!-- =======================================================================
         STUDIO MODALS (Heavy Setup/Import Tools Stay Out of the Live Console!)
         ======================================================================= -->
    <!-- Persistent Audio Desk Modal (v-show keeps BGM alive!) -->
    <div
      v-show="activeModal === 'audio'"
      class="fixed inset-0 z-50 bg-black/55 backdrop-blur-xs flex items-center justify-center p-3 sm:p-5"
      @click.self="activeModal = 'none'"
    >
      <div class="w-full max-w-4xl max-h-[90dvh] rounded-2xl bg-white border border-[#DCDFF2] shadow-2xl flex flex-col overflow-hidden">
        <div class="px-4 py-3 border-b border-[#DCDFF2] flex items-center justify-between shrink-0">
          <h3 class="text-sm font-extrabold">Sound Desk</h3>
          <button type="button" class="p-1.5 rounded-lg bg-[#F4F2FA]" @click="activeModal = 'none'">
            <PhX weight="bold" class="w-4 h-4" />
          </button>
        </div>
        <div class="p-4 overflow-y-auto flex-1">
          <SoundDeskOperatorTab :is-active-tab="activeModal === 'audio'" @notify="notify" />
        </div>
      </div>
    </div>

    <!-- Ruang 3D Modal -->
    <div
      v-if="activeModal === 'venue3d'"
      class="fixed inset-0 z-50 bg-black/55 backdrop-blur-xs flex items-center justify-center p-3 sm:p-5"
      @click.self="activeModal = 'none'"
    >
      <div class="w-full max-w-4xl max-h-[90dvh] rounded-2xl bg-white border border-[#DCDFF2] shadow-2xl flex flex-col overflow-hidden">
        <div class="px-4 py-3 border-b border-[#DCDFF2] flex items-center justify-between shrink-0">
          <h3 class="text-sm font-extrabold">Ruang 3D</h3>
          <button type="button" class="p-1.5 rounded-lg bg-[#F4F2FA]" @click="activeModal = 'none'">
            <PhX weight="bold" class="w-4 h-4" />
          </button>
        </div>
        <div class="p-4 overflow-y-auto flex-1">
          <Venue3DOperatorTab @notify="notify" />
        </div>
      </div>
    </div>

    <!-- Import Slide Modal -->
    <div
      v-if="activeModal === 'import_slide'"
      class="fixed inset-0 z-50 bg-black/55 backdrop-blur-xs flex items-center justify-center p-4"
      @click.self="activeModal = 'none'"
    >
      <div class="w-full max-w-lg rounded-2xl bg-white border border-[#DCDFF2] p-5 space-y-3 shadow-2xl">
        <div class="flex items-center justify-between">
          <h3 class="text-sm font-extrabold">Import Slide</h3>
          <button type="button" class="p-1.5 rounded-lg bg-[#F4F2FA]" @click="activeModal = 'none'"><PhX weight="bold" class="w-4 h-4" /></button>
        </div>
        <label class="flex items-center gap-2 font-bold text-[#661190] cursor-pointer">
          <input v-model="applyPPTThemeOnImport" type="checkbox" class="accent-[#661190]" />
          <span>Pakai background dari PPT</span>
        </label>
        <div
          class="p-5 rounded-xl border-2 border-dashed text-center space-y-2"
          :class="isDragging ? 'border-[#911CCB] bg-[#F3E8FF]' : 'border-[#DCDFF2] bg-[#F4F2FA]'"
          @dragover.prevent="isDragging = true"
          @dragleave.prevent="isDragging = false"
          @drop.prevent="onDropFiles"
        >
          <div class="font-bold">Pilih atau seret file .pptx / .png / .jpg</div>
          <input
            ref="fileInputRef"
            type="file"
            accept=".pptx,.png,.jpg,.jpeg,.webp"
            multiple
            class="mx-auto block text-xs file:mr-3 file:py-1.5 file:px-3 file:rounded-lg file:border-0 file:font-bold file:bg-[#661190] file:text-white cursor-pointer"
            @change="onFileInputChange"
          />
        </div>
        <div v-if="pendingPPTFiles.length > 0 || pendingImageFiles.length > 0" class="space-y-2">
          <div v-for="(item, idx) in pendingPPTFiles" :key="item.file.name + idx" class="p-2 rounded-lg bg-[#F4F2FA] border border-[#DCDFF2] flex items-center gap-2">
            <input v-model="item.title" class="flex-1 p-1.5 rounded bg-white border border-[#DCDFF2] font-bold" />
            <button type="button" class="p-1 text-rose-600" @click="removePendingPPT(idx)"><PhX weight="bold" class="w-4 h-4" /></button>
          </div>
          <input v-if="pendingImageFiles.length > 0" v-model="imageDeckTitle" placeholder="Nama Deck Gambar..." class="w-full p-2 rounded-lg bg-[#F4F2FA] border border-[#DCDFF2] font-bold" />
          <button
            type="button"
            :disabled="importingDeck"
            class="w-full py-2.5 rounded-xl elok-purple-grad text-white font-extrabold disabled:opacity-60"
            @click="handleImportAllPending().then(() => (activeModal = 'none'))"
          >
            {{ importingDeck ? importProgressText || 'Memproses...' : 'Import Sekarang' }}
          </button>
        </div>
      </div>
    </div>

    <!-- Background Modal -->
    <div
      v-if="activeModal === 'bg'"
      class="fixed inset-0 z-50 bg-black/55 backdrop-blur-xs flex items-center justify-center p-4"
      @click.self="activeModal = 'none'"
    >
      <div class="w-full max-w-xl rounded-2xl bg-white border border-[#DCDFF2] p-5 space-y-3.5 shadow-2xl">
        <div class="flex items-center justify-between gap-2">
          <h3 class="text-sm font-extrabold flex items-center gap-1.5">
            <span>Background</span>
            <span class="px-1.5 py-0.5 rounded text-[10px] font-black" :class="activeScreenMeta.badgeClass">{{ activeScreenMeta.code }}</span>
            <span class="text-xs font-bold text-[#6B5B7B]">{{ getScreenLabel(activeScreenId) }}</span>
          </h3>
          <div class="flex items-center gap-1.5">
            <button
              type="button"
              class="px-2.5 py-1.5 rounded-lg bg-amber-400 hover:bg-amber-300 text-[#0A0D14] font-extrabold text-[11px]"
              @click="applyBgPreset(activeBgPreset as StageBgPresetId, true)"
            >
              Samakan P1–P4
            </button>
            <label class="px-3 py-1.5 rounded-lg elok-purple-grad text-white font-bold cursor-pointer flex items-center gap-1">
              <PhImage weight="duotone" class="w-3.5 h-3.5" /> {{ uploadingBg ? 'Unggah...' : 'Upload' }}
              <input ref="bgInputRef" type="file" accept=".png,.jpg,.jpeg,.webp,.gif" class="hidden" @change="onBgFilePicked" />
            </label>
            <button type="button" class="p-1.5 rounded-lg bg-[#F4F2FA]" @click="activeModal = 'none'"><PhX weight="bold" class="w-4 h-4" /></button>
          </div>
        </div>
        <div class="grid grid-cols-2 sm:grid-cols-4 gap-2">
          <button
            v-for="preset in STAGE_BG_PRESETS"
            :key="preset.id"
            type="button"
            class="p-2 rounded-xl border text-left space-y-1.5"
            :class="activeBgPreset === preset.id ? 'border-[#911CCB] bg-[#F3E8FF]' : 'border-[#DCDFF2] bg-[#F4F2FA]'"
            @click="applyBgPreset(preset.id)"
          >
            <div class="h-8 rounded-lg bg-gradient-to-br" :class="preset.swatch"></div>
            <div class="font-extrabold text-[11px] truncate">{{ preset.label }}</div>
          </button>
        </div>
        <div v-if="activeBgImageURL" class="p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2] flex items-center justify-between gap-2">
          <button v-if="activeBgPreset !== 'CUSTOM_IMAGE'" type="button" class="px-3 py-1 rounded-lg bg-[#661190] text-white font-bold" @click="applyBgPreset('CUSTOM_IMAGE')">
            Pakai Gambar
          </button>
          <div class="flex items-center gap-2 font-bold text-[#661190]">
            <span>Gelap {{ activeBgOverlayAlpha }}%</span>
            <input type="range" min="0" max="85" step="5" :value="activeBgOverlayAlpha" class="w-28 accent-[#661190]" @change="(e) => updateBgOverlayAlpha(Number((e.target as HTMLInputElement).value))" />
          </div>
        </div>
      </div>
    </div>

    <!-- Timer Setup & Cue Modal -->
    <div
      v-if="activeModal === 'timer_setup'"
      class="fixed inset-0 z-50 bg-black/55 backdrop-blur-xs flex items-center justify-center p-4"
      @click.self="activeModal = 'none'"
    >
      <div class="w-full max-w-md rounded-2xl bg-white border border-[#DCDFF2] p-5 space-y-3 shadow-2xl">
        <div class="flex items-center justify-between">
          <h3 class="text-sm font-extrabold">Atur Timer & Cue</h3>
          <button type="button" class="p-1.5 rounded-lg bg-[#F4F2FA]" @click="activeModal = 'none'"><PhX weight="bold" class="w-4 h-4" /></button>
        </div>
        <div class="flex flex-wrap gap-1.5">
          <button v-for="m in [3, 5, 10, 15, 30]" :key="m" type="button" class="px-3 py-1 rounded-lg bg-[#F4F2FA] border border-[#DCDFF2] font-extrabold text-[#661190]" @click="applyCustomTimerDuration(m, 0)">
            {{ m }}m
          </button>
        </div>
        <div class="grid grid-cols-12 gap-1.5">
          <input v-model.number="customMinutes" type="number" min="0" max="600" placeholder="Mnt" class="col-span-3 p-2 rounded-lg bg-[#F4F2FA] border border-[#DCDFF2] font-bold text-center" />
          <input v-model.number="customSeconds" type="number" min="0" max="59" placeholder="Dtk" class="col-span-3 p-2 rounded-lg bg-[#F4F2FA] border border-[#DCDFF2] font-bold text-center" />
          <input v-model="customTimerTitle" placeholder="Label sesi..." class="col-span-6 p-2 rounded-lg bg-[#F4F2FA] border border-[#DCDFF2]" />
        </div>
        <button type="button" class="w-full py-2 rounded-xl elok-purple-grad text-white font-extrabold" @click="applyCustomTimerDuration()">
          Terapkan Durasi
        </button>
        <button
          type="button"
          class="w-full py-2 px-3 rounded-xl border font-bold flex items-center justify-center gap-2"
          :class="hideStageTimer ? 'bg-amber-50 border-amber-300 text-amber-800' : 'bg-[#F4F2FA] border-[#DCDFF2] text-[#661190]'"
          @click="toggleStageHeaderTimer"
        >
          <component :is="hideStageTimer ? PhEyeSlash : PhEye" weight="duotone" class="w-4 h-4" />
          <span>{{ hideStageTimer ? 'Timer Proyektor: Sembunyi' : 'Timer Proyektor: Tampil' }}</span>
        </button>
        <div class="flex gap-1.5 pt-2 border-t border-[#DCDFF2]">
          <input v-model="customCue" placeholder="Pesan cue..." class="flex-1 p-2 rounded-lg bg-[#F4F2FA] border border-[#DCDFF2]" />
          <button type="button" class="px-3 py-2 rounded-lg bg-[#661190] text-white font-bold" @click="runTimer({ action: 'flash_cue', flash_cue_text: customCue }, 'Cue terkirim')">Kirim</button>
          <button v-if="eventStore.timer.flash_cue_text" type="button" class="px-2.5 py-2 rounded-lg bg-rose-100 text-rose-700 font-bold" @click="runTimer({ action: 'flash_cue', flash_cue_text: '' }, 'Cue dihapus')">Hapus</button>
        </div>
      </div>
    </div>

    <!-- Manage Rundown Modal -->
    <div
      v-if="activeModal === 'manage_rundown'"
      class="fixed inset-0 z-50 bg-black/55 backdrop-blur-xs flex items-center justify-center p-4"
      @click.self="activeModal = 'none'"
    >
      <div class="w-full max-w-2xl max-h-[88dvh] rounded-2xl bg-white border border-[#DCDFF2] p-5 flex flex-col gap-3 shadow-2xl overflow-hidden">
        <div class="flex items-center justify-between shrink-0">
          <h3 class="text-sm font-extrabold">Kelola Rundown</h3>
          <div class="flex items-center gap-2">
            <button type="button" class="px-2.5 py-1 rounded-lg bg-[#F4F2FA] border border-[#DCDFF2] font-bold text-[#661190]" @click="downloadTemplateXLSX('rundown')">Template</button>
            <label class="px-3 py-1 rounded-lg elok-purple-grad text-white font-bold cursor-pointer">
              {{ importingRundown ? 'Impor...' : 'Import Excel' }}
              <input ref="rundownFileRef" type="file" accept=".xlsx,.csv" class="hidden" @change="onRundownFilePicked" />
            </label>
            <button type="button" class="p-1.5 rounded-lg bg-[#F4F2FA]" @click="activeModal = 'none'"><PhX weight="bold" class="w-4 h-4" /></button>
          </div>
        </div>
        <div class="grid grid-cols-12 gap-1.5 shrink-0">
          <input v-model="newRundown.start_time" placeholder="08.00" class="col-span-2 p-2 rounded-lg bg-[#F4F2FA] border border-[#DCDFF2] font-bold" />
          <input v-model="newRundown.end_time" placeholder="08.30" class="col-span-2 p-2 rounded-lg bg-[#F4F2FA] border border-[#DCDFF2] font-bold" />
          <input v-model.number="newRundown.duration_mins" type="number" min="1" placeholder="Mnt" class="col-span-2 p-2 rounded-lg bg-[#F4F2FA] border border-[#DCDFF2] font-bold" />
          <input v-model="newRundown.title" placeholder="Judul kegiatan..." class="col-span-4 p-2 rounded-lg bg-[#F4F2FA] border border-[#DCDFF2] font-bold" />
          <button type="button" class="col-span-2 py-2 rounded-lg elok-purple-grad text-white font-bold" @click="addSingleRundown">Tambah</button>
        </div>
        <div class="flex-1 overflow-y-auto space-y-1.5">
          <div v-for="item in adminStore.rundown" :key="item.id" class="p-2 rounded-lg bg-[#F4F2FA] border border-[#DCDFF2] flex items-center justify-between gap-2">
            <span class="font-bold truncate">{{ item.start_time }} · {{ item.title }} ({{ item.duration_mins }}m)</span>
            <button type="button" class="p-1 text-rose-600" @click="removeRundownRow(item)"><PhTrash weight="bold" class="w-4 h-4" /></button>
          </div>
        </div>
      </div>
    </div>

    <!-- Manage Quiz Modal -->
    <div
      v-if="activeModal === 'manage_quiz'"
      class="fixed inset-0 z-50 bg-black/55 backdrop-blur-xs flex items-center justify-center p-4"
      @click.self="activeModal = 'none'"
    >
      <div class="w-full max-w-2xl max-h-[88dvh] rounded-2xl bg-white border border-[#DCDFF2] p-5 flex flex-col gap-3 shadow-2xl overflow-hidden">
        <div class="flex items-center justify-between shrink-0">
          <h3 class="text-sm font-extrabold">Kelola Quiz</h3>
          <div class="flex items-center gap-2">
            <button type="button" class="px-2.5 py-1 rounded-lg bg-[#F4F2FA] border border-[#DCDFF2] font-bold text-[#661190]" @click="downloadTemplateXLSX('quiz')">Template</button>
            <label class="px-3 py-1 rounded-lg elok-purple-grad text-white font-bold cursor-pointer">
              {{ importingQuiz ? 'Impor...' : 'Import Excel' }}
              <input ref="quizFileRef" type="file" accept=".xlsx,.csv" class="hidden" @change="onQuizFilePicked" />
            </label>
            <button type="button" class="p-1.5 rounded-lg bg-[#F4F2FA]" @click="activeModal = 'none'"><PhX weight="bold" class="w-4 h-4" /></button>
          </div>
        </div>
        <div class="space-y-2 shrink-0">
          <input v-model="quizForm.question_text" placeholder="Pertanyaan..." class="w-full p-2 rounded-lg bg-[#F4F2FA] border border-[#DCDFF2] font-bold" />
          <div class="grid grid-cols-2 gap-1.5">
            <input v-model="quizForm.option_a" placeholder="Pilihan A" class="p-2 rounded-lg bg-[#F4F2FA] border border-[#DCDFF2]" />
            <input v-model="quizForm.option_b" placeholder="Pilihan B" class="p-2 rounded-lg bg-[#F4F2FA] border border-[#DCDFF2]" />
            <input v-model="quizForm.option_c" placeholder="Pilihan C" class="p-2 rounded-lg bg-[#F4F2FA] border border-[#DCDFF2]" />
            <input v-model="quizForm.option_d" placeholder="Pilihan D" class="p-2 rounded-lg bg-[#F4F2FA] border border-[#DCDFF2]" />
          </div>
          <div class="flex items-center justify-between gap-2">
            <div class="flex items-center gap-2">
              <select v-model="quizForm.correct_option" class="p-1.5 rounded-lg bg-[#F4F2FA] border border-[#DCDFF2] font-bold">
                <option value="A">Kunci A</option>
                <option value="B">Kunci B</option>
                <option value="C">Kunci C</option>
                <option value="D">Kunci D</option>
              </select>
              <input v-model.number="quizForm.time_limit_sec" type="number" class="w-16 p-1.5 rounded-lg bg-[#F4F2FA] border border-[#DCDFF2] font-bold text-center" />
            </div>
            <button type="button" :disabled="savingQuiz" class="px-4 py-1.5 rounded-lg elok-purple-grad text-white font-bold" @click="saveQuizQuestionDirect">
              {{ quizForm.id ? 'Simpan' : 'Tambah' }}
            </button>
          </div>
        </div>
        <div class="flex-1 overflow-y-auto space-y-1.5">
          <div
            v-for="(q, i) in adminStore.quizQuestions"
            :key="q.id"
            class="p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2] flex items-start justify-between gap-2.5 overflow-hidden"
          >
            <div class="min-w-0 flex-1 overflow-hidden flex items-start gap-2">
              <span class="px-1.5 py-0.5 rounded-md bg-indigo-500/15 text-indigo-400 font-black text-[10px] leading-none shrink-0 mt-0.5 tabular-nums">
                #{{ i + 1 }}
              </span>
              <p class="min-w-0 flex-1 font-bold leading-snug line-clamp-2 break-words" :title="q.question_text">
                {{ q.question_text }}
              </p>
            </div>
            <div class="flex items-center gap-1 shrink-0 pt-0.5">
              <button type="button" class="p-1 text-[#661190]" @click="editQuizQuestionRow(q)"><PhPencilSimple weight="bold" class="w-3.5 h-3.5" /></button>
              <button type="button" class="p-1 text-rose-600" @click="deleteQuizRow(q.id)"><PhTrash weight="bold" class="w-3.5 h-3.5" /></button>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Speaker Notes Modal -->
    <div
      v-if="activeModal === 'notes' && previewPPTSlide"
      class="fixed inset-0 z-50 bg-black/55 backdrop-blur-xs flex items-center justify-center p-4"
      @click.self="activeModal = 'none'"
    >
      <div class="w-full max-w-md rounded-2xl bg-white border border-[#DCDFF2] p-5 space-y-3 shadow-2xl">
        <div class="flex items-center justify-between">
          <h3 class="text-sm font-extrabold">Catatan · Slide {{ previewPPTSlide.slide_number }}</h3>
          <button type="button" class="p-1.5 rounded-lg bg-[#F4F2FA]" @click="activeModal = 'none'"><PhX weight="bold" class="w-4 h-4" /></button>
        </div>
        <p class="p-3 rounded-xl bg-amber-50 border border-amber-200 text-amber-950 whitespace-pre-line leading-relaxed">
          {{ previewPPTSlide.notes || 'Tidak ada catatan pada slide ini.' }}
        </p>
      </div>
    </div>

    <!-- Modal Edit Slide -->
    <div v-if="editingSlide" class="fixed inset-0 z-50 bg-black/55 backdrop-blur-xs flex items-center justify-center p-4" @click.self="editingSlide = null">
      <div class="w-full max-w-lg rounded-2xl bg-white p-5 space-y-3 border border-[#DCDFF2] shadow-2xl">
        <div class="flex items-center justify-between">
          <h3 class="text-sm font-extrabold">Edit Slide #{{ editingSlide.slide_number }}</h3>
          <button type="button" class="p-1.5 rounded-lg bg-[#F4F2FA]" @click="editingSlide = null"><PhX weight="bold" class="w-4 h-4" /></button>
        </div>
        <div class="grid grid-cols-2 gap-2">
          <input v-model="editingSlide.badge" placeholder="Badge" class="p-2 rounded-lg bg-[#F4F2FA] border border-[#DCDFF2]" />
          <select v-model="editingSlide.layout_hint" class="p-2 rounded-lg bg-[#F4F2FA] border border-[#DCDFF2]">
            <option value="CONTENT">Poin</option>
            <option value="HERO">Cover</option>
            <option value="SPLIT_IMAGE">Gambar + Teks</option>
            <option value="FULL_IMAGE">Gambar Penuh</option>
          </select>
        </div>
        <input v-model="editingSlide.title" placeholder="Judul" class="w-full p-2 rounded-lg bg-[#F4F2FA] border border-[#DCDFF2] font-bold" />
        <input v-model="editingSlide.subtitle" placeholder="Subjudul" class="w-full p-2 rounded-lg bg-[#F4F2FA] border border-[#DCDFF2]" />
        <textarea v-model="editingSlide.bulletsText" rows="4" placeholder="1 baris = 1 poin" class="w-full p-2 rounded-lg bg-[#F4F2FA] border border-[#DCDFF2]"></textarea>
        <textarea v-model="editingSlide.notes" rows="2" placeholder="Catatan pembicara" class="w-full p-2 rounded-lg bg-[#F4F2FA] border border-[#DCDFF2]"></textarea>
        <button type="button" class="w-full py-2.5 rounded-xl elok-purple-grad text-white font-bold" @click="saveSlideEdit">
          Simpan
        </button>
      </div>
    </div>

    <!-- Modal Pengaturan Proyektor (P1..P4) -->
    <div
      v-if="editingProjector"
      class="fixed inset-0 z-50 bg-black/55 backdrop-blur-xs flex items-center justify-center p-4"
      @click.self="editingProjector = null"
    >
      <div class="w-full max-w-md rounded-2xl bg-white p-5 space-y-3.5 border border-[#DCDFF2] shadow-2xl">
        <div class="flex items-center justify-between gap-2">
          <div class="flex items-center gap-2">
            <span
              class="px-2 py-0.5 rounded-md font-black text-[10px]"
              :class="PROJECTOR_SLOTS.find((p) => p.id === editingProjector?.id)?.badgeClass"
            >
              P{{ editingProjector.id }}
            </span>
            <h3 class="text-sm font-extrabold">Atur Proyektor P{{ editingProjector.id }}</h3>
          </div>
          <button type="button" class="p-1.5 rounded-lg bg-[#F4F2FA]" @click="editingProjector = null">
            <PhX weight="bold" class="w-4 h-4" />
          </button>
        </div>

        <div class="space-y-1.5">
          <label class="block text-[11px] font-bold text-[#6B5B7B]">Nama Tampilan Proyektor</label>
          <input
            v-model="editingProjector.label"
            type="text"
            maxlength="32"
            placeholder="Mis. Utama · Slide"
            class="w-full px-3 py-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2] font-bold text-xs"
            @keydown.enter.prevent="saveProjectorSettings"
            @keydown.esc="editingProjector = null"
          />
          <div class="flex flex-wrap gap-1 pt-0.5">
            <button
              v-for="preset in PROJECTOR_NAME_PRESETS"
              :key="preset"
              type="button"
              class="px-2 py-1 rounded-lg bg-[#F4F2FA] hover:bg-[#F3E8FF] border border-[#DCDFF2] text-[10px] font-bold text-[#661190]"
              @click="editingProjector.label = preset"
            >
              {{ preset }}
            </button>
          </div>
        </div>

        <div class="p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2] space-y-1.5">
          <div class="text-[10px] font-extrabold uppercase tracking-wider text-[#6B5B7B]">Link Layar Proyektor P{{ editingProjector.id }}</div>
          <div class="flex items-center gap-1.5">
            <code class="flex-1 min-w-0 px-2 py-1.5 rounded-lg bg-white border border-[#DCDFF2] text-[10px] font-mono truncate text-[#2B0942]">
              {{ getProjectorFullUrl(editingProjector.id) }}
            </code>
            <button
              type="button"
              class="px-2.5 py-1.5 rounded-lg bg-white border border-[#DCDFF2] hover:bg-[#F3E8FF] text-[#661190] font-bold text-[10px] shrink-0"
              @click="copyProjectorUrl(editingProjector.id)"
            >
              Salin
            </button>
            <RouterLink
              :to="`/stage?screen=${editingProjector.id}`"
              target="_blank"
              class="px-2.5 py-1.5 rounded-lg elok-purple-grad text-white font-bold text-[10px] shrink-0"
            >
              Buka
            </RouterLink>
          </div>
        </div>

        <label class="flex items-center justify-between p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2] cursor-pointer">
          <span class="font-bold text-xs flex items-center gap-1.5">
            <PhEyeSlash weight="duotone" class="w-4 h-4 text-rose-500" />
            Mode Blackout (Gelapkan Layar)
          </span>
          <input v-model="editingProjector.blackout" type="checkbox" class="accent-rose-600 w-4 h-4" />
        </label>

        <div class="flex items-center justify-end gap-2 pt-1">
          <button
            type="button"
            class="px-4 py-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2] font-bold text-xs"
            @click="editingProjector = null"
          >
            Batal
          </button>
          <button
            type="button"
            :disabled="savingProjector"
            class="px-4 py-2 rounded-xl elok-purple-grad text-white font-extrabold text-xs disabled:opacity-60"
            @click="saveProjectorSettings"
          >
            {{ savingProjector ? 'Menyimpan...' : 'Simpan' }}
          </button>
        </div>
      </div>
    </div>

    <!-- Modal Konfirmasi Hapus (In-App, Tanpa Popup Browser) -->
    <div
      v-if="confirmDialog"
      class="fixed inset-0 z-50 bg-black/55 backdrop-blur-xs flex items-center justify-center p-4"
      @click.self="confirmDialog = null"
    >
      <div class="w-full max-w-sm rounded-2xl bg-white p-5 space-y-3 border border-[#DCDFF2] shadow-2xl">
        <div class="flex items-center justify-between">
          <h3 class="text-sm font-extrabold">{{ confirmDialog.title }}</h3>
          <button type="button" class="p-1 rounded-lg bg-[#F4F2FA]" @click="confirmDialog = null">
            <PhX weight="bold" class="w-4 h-4" />
          </button>
        </div>
        <p class="text-xs text-[#6B5B7B] leading-relaxed">{{ confirmDialog.message }}</p>
        <div class="flex items-center justify-end gap-2 pt-1">
          <button
            type="button"
            class="px-3.5 py-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2] font-bold text-xs"
            @click="confirmDialog = null"
          >
            Batal
          </button>
          <button
            type="button"
            :disabled="runningConfirm"
            class="px-4 py-2 rounded-xl bg-rose-600 hover:bg-rose-700 text-white font-extrabold text-xs disabled:opacity-60"
            @click="executeConfirmDialog"
          >
            {{ runningConfirm ? 'Memproses...' : (confirmDialog.confirmLabel || 'Hapus') }}
          </button>
        </div>
      </div>
    </div>

    <!-- Push Notification Modal -->
    <PushNotifyModal
      :open="showPushModal"
      sent-by="Operator"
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
        <span class="w-2 h-2 rounded-full" :class="statusIsError ? 'bg-white' : 'bg-emerald-400'"></span>
        <span>{{ statusMsg }}</span>
      </div>
    </Transition>
  </div>
</template>
