<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useRouter } from 'vue-router'
import { useAdminStore } from '../../stores/admin'
import { useEventStore } from '../../stores/event'
import { apiRequest } from '../../api/client'
import type { QuizPayload } from '../../types/elok'
import { STAGE_BG_PRESETS, getStageBackdropGradient, getStageBackdropTint, type StageBgPresetId } from '../../utils/stageThemes'
import stageBgPpt from '../../assets/brand/stage_bg_ppt.png'
import elokOfficialLogo from '../../assets/brand/elok_official_logo.png'
import xpansionHeroImg from '../../assets/brand/xpansion_hero.png'
import {
  PhMonitorPlay,
  PhSlidersHorizontal,
  PhSignOut,
  PhCaretLeft,
  PhCaretRight,
  PhPlay,
  PhPause,
  PhArrowCounterClockwise,
  PhTrophy,
  PhAperture,
  PhTimer,
  PhBroadcast,
  PhKeyboard,
  PhFilePpt,
  PhUploadSimple,
  PhTrash,
  PhPencilSimple,
  PhX,
  PhNote,
  PhPalette,
  PhImages,
  PhImage,
  PhSparkle,
  PhEye,
  PhEyeSlash,
  PhMegaphone,
  PhClockCountdown,
} from '@phosphor-icons/vue'

const router = useRouter()
const adminStore = useAdminStore()
const eventStore = useEventStore()

const stageMode = ref('PPT_SLIDE')
const customCue = ref('')
const syncStageWithRundown = ref(false)

// Custom Timer Controls
const customMinutes = ref(15)
const customSeconds = ref(0)
const customTimerTitle = ref('')

// Real-Time Stage Background & Show Specials
const uploadingBg = ref(false)
const bgInputRef = ref<HTMLInputElement | null>(null)
const customSlideBadge = ref('PENGUMUMAN')
const customSlideTitle = ref('COFFEE BREAK')
const customSlideSubtitle = ref('Silakan nikmati hidangan yang telah disiapkan panitia.')

// Multi-Format Deck Importer (.pptx + Exported Slide Images)
interface PendingPPTFile {
  file: File
  title: string
}
const pendingPPTFiles = ref<PendingPPTFile[]>([])
const pendingImageFiles = ref<File[]>([])
const imageDeckTitle = ref('Deck Slide Full HD')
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

const activeRundownIndex = computed(() => {
  return adminStore.rundown.findIndex((r) => r.is_active)
})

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

function notify(msg: string, isError = false) {
  statusMsg.value = msg
  statusIsError.value = isError
  setTimeout(() => {
    if (statusMsg.value === msg) statusMsg.value = ''
  }, 3200)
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
    if (eventStore.stage.ppt_deck_id) activePPTDeckId.value = eventStore.stage.ppt_deck_id
    if (eventStore.stage.ppt_slide_number) activePPTSlideNum.value = eventStore.stage.ppt_slide_number
  }
  if (eventStore.timer?.duration_sec) {
    customMinutes.value = Math.floor(eventStore.timer.duration_sec / 60)
    customSeconds.value = eventStore.timer.duration_sec % 60
  }
  const targetDeckId = activePPTDeckId.value || adminStore.pptDecks[0]?.id
  if (targetDeckId) {
    activePPTDeckId.value = targetDeckId
    await adminStore.fetchPPTDeck(targetDeckId)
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

async function triggerLaunching(step: number) {
  try {
    const res = await adminStore.controlStage({ mode: 'LAUNCHING', launch_step: step })
    stageMode.value = res?.mode || 'LAUNCHING'
    notify(step === 0 ? 'GRAND LAUNCHING REVEAL!' : `Hitungan Mundur ${step}...`)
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

async function handleImportAllPending() {
  if (pendingPPTFiles.value.length === 0 && pendingImageFiles.value.length === 0) {
    notify('Pilih minimal 1 file .pptx atau kumpulan gambar slide!', true)
    return
  }
  importingDeck.value = true
  let lastDeckId = 0
  let summaryParts: string[] = []
  try {
    if (pendingPPTFiles.value.length > 0) {
      const total = pendingPPTFiles.value.length
      let slidesSum = 0
      for (let i = 0; i < total; i++) {
        const item = pendingPPTFiles.value[i]
        if (!item) continue
        importProgressText.value = `Mengimpor PPTX ${i + 1}/${total}: ${item.file.name}`
        const res = await adminStore.importPPT(item.file, item.title)
        if (res?.deck?.id) lastDeckId = res.deck.id
        slidesSum += res.slides?.length || 0
      }
      pendingPPTFiles.value = []
      summaryParts.push(`${total} PPTX (${slidesSum} slide)`)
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

async function runQuiz(action: string, qId = 0, msg = 'Quiz diperbarui') {
  try {
    await adminStore.controlQuiz(action, qId)
    await refreshExtras()
    notify(msg)
  } catch (e: any) {
    notify(e.message || 'Gagal mengontrol quiz', true)
  }
}

function handleKeydown(e: KeyboardEvent) {
  const tag = (e.target as HTMLElement)?.tagName
  if (tag === 'INPUT' || tag === 'TEXTAREA' || tag === 'SELECT') return
  if (adminStore.activePPTSlides.length > 0) {
    if (e.key === 'ArrowRight' || e.key === 'PageDown') {
      e.preventDefault()
      stepPPTSlide(1)
    } else if (e.key === 'ArrowLeft' || e.key === 'PageUp') {
      e.preventDefault()
      stepPPTSlide(-1)
    }
  }
  if (e.code === 'Space') {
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
        }
      },
      onQuizUpdated: refreshExtras,
      onWallUpdated: refreshExtras,
      onTimerUpdated: () => adminStore.fetchRundown(),
      onSettingsUpdated: () => adminStore.fetchRundown(),
      onPPTUpdated: async () => {
        await adminStore.fetchPPTDecks()
        if (activePPTDeckId.value) await adminStore.fetchPPTDeck(activePPTDeckId.value)
      },
    })
    opTicker = window.setInterval(() => {
      if (eventStore.timer.status === 'RUNNING') {
        nowMs.value = Date.now()
      }
    }, 350)
  } catch {
    await adminStore.logout()
    router.replace('/admin/login?redirect=/operator')
  }
})

onUnmounted(() => {
  window.removeEventListener('elokhub:unauthorized', handleUnauthorized)
  window.removeEventListener('keydown', handleKeydown)
  if (opTicker) clearInterval(opTicker)
})
</script>

<template>
  <div class="min-h-[100dvh] elok-grid-bg text-[#2B0942] p-3 sm:p-6 pb-20">
    <div class="max-w-7xl mx-auto space-y-4">
      <!-- Top Studio Director Header -->
      <header class="bg-white rounded-2xl border border-[#DCDFF2] p-4 shadow-xs space-y-3">
        <div class="flex items-center justify-between gap-3">
          <div class="flex items-center gap-3 min-w-0">
            <div class="w-10 h-10 rounded-xl elok-purple-grad text-white flex items-center justify-center shrink-0">
              <PhMonitorPlay :size="22" weight="duotone" />
            </div>
            <div class="min-w-0">
              <div class="text-[11px] font-extrabold tracking-wider uppercase text-[#911CCB]">
                KONSOL OPERATOR PANGGUNG · PUSAT KENDALI WEB &amp; PROYEKTOR
              </div>
              <h1 class="text-base sm:text-lg font-extrabold truncate">Operator Stage Studio</h1>
            </div>
          </div>

          <div class="flex items-center gap-2 shrink-0">
            <RouterLink
              to="/admin"
              class="px-3 py-2 rounded-xl bg-[#F4F2FA] hover:bg-[#E9D5FF]/50 text-[#661190] text-xs font-bold flex items-center gap-1.5 whitespace-nowrap"
            >
              <PhSlidersHorizontal :size="15" weight="duotone" /> Panel Panitia
            </RouterLink>
            <button
              @click="handleLogout"
              class="px-3 py-2 rounded-xl border border-[#DCDFF2] hover:bg-rose-50 hover:text-rose-700 text-[#6B5B7B] text-xs font-bold flex items-center gap-1 whitespace-nowrap"
            >
              <PhSignOut :size="15" weight="bold" /> Keluar
            </button>
          </div>
        </div>

        <div class="pt-3 border-t border-[#DCDFF2]/70 flex flex-wrap items-center justify-between gap-2 text-xs">
          <div class="flex flex-wrap items-center gap-2">
            <RouterLink
              to="/stage"
              target="_blank"
              class="px-3.5 py-2 rounded-xl elok-purple-grad text-white font-bold flex items-center gap-1.5 shadow-xs whitespace-nowrap"
            >
              <PhMonitorPlay :size="16" weight="duotone" /> Buka Layar Proyektor
            </RouterLink>
            <div class="inline-flex items-center rounded-xl bg-[#F4F2FA] p-1 gap-1 border border-[#DCDFF2]/80">
              <RouterLink to="/wall" target="_blank" class="px-2.5 py-1.5 rounded-lg hover:bg-white text-[#661190] font-bold flex items-center gap-1 whitespace-nowrap">
                <PhAperture :size="14" weight="duotone" /> Photo Wall
              </RouterLink>
              <RouterLink to="/stage-timer" target="_blank" class="px-2.5 py-1.5 rounded-lg hover:bg-white text-[#661190] font-bold flex items-center gap-1 whitespace-nowrap">
                <PhTimer :size="14" weight="duotone" /> Layar Timer
              </RouterLink>
              <RouterLink to="/stage-quiz" target="_blank" class="px-2.5 py-1.5 rounded-lg hover:bg-white text-[#661190] font-bold flex items-center gap-1 whitespace-nowrap">
                <PhTrophy :size="14" weight="duotone" /> Layar Quiz
              </RouterLink>
            </div>
          </div>

          <div class="flex items-center gap-2 px-3 py-1.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2] text-[11px] font-bold text-[#661190]">
            <PhKeyboard :size="15" weight="duotone" />
            <span>Pintasan: Panah ← / → Ganti Slide · Spasi Play/Pause Timer</span>
          </div>
        </div>
      </header>

      <!-- Main Studio Grid -->
      <div class="grid grid-cols-1 lg:grid-cols-12 gap-4 text-xs">
        <!-- LEFT 5 COLS: Live Stage Mirror + Speaker Notes + Custom Timer & Rundown -->
        <div class="lg:col-span-5 space-y-4">
          <!-- 1. WYSIWYG Live Stage Monitor -->
          <div class="bg-white rounded-2xl border border-[#DCDFF2] p-4 space-y-3 shadow-xs">
            <div class="flex items-center justify-between gap-2">
              <div class="font-extrabold text-sm flex items-center gap-1.5">
                <PhBroadcast :size="18" weight="duotone" class="text-emerald-600" />
                Pratinjau Layar Proyektor
              </div>
              <div class="flex items-center gap-1.5">
                <span class="px-2 py-0.5 rounded-lg bg-[#F4F2FA] text-[#6B5B7B] font-bold text-[10px] border border-[#DCDFF2]">
                  {{ activeBgPreset === 'CUSTOM_IMAGE' ? 'BG Kustom' : STAGE_BG_PRESETS.find((p) => p.id === activeBgPreset)?.hint || activeBgPreset }}
                </span>
                <span class="px-2.5 py-1 rounded-lg bg-[#F3E8FF] text-[#661190] font-extrabold text-[11px]">
                  {{ stageMode }}
                </span>
              </div>
            </div>

            <!-- 16:9 Live Mirror Screen with Official PPT Starlight Background & Frame -->
            <div
              class="stage-ppt-theme aspect-video rounded-2xl p-3 sm:p-4 flex flex-col justify-between text-white border-2 border-[#F5CB5C]/85 relative overflow-hidden transition-all duration-700"
              :style="{ background: activeBgGradient }"
            >
              <template v-if="activeBgPreset === 'CUSTOM_IMAGE' && activeBgImageURL">
                <img
                  :src="activeBgImageURL"
                  class="absolute inset-0 w-full h-full object-cover pointer-events-none"
                  alt="Preview Stage BG"
                />
                <div
                  class="absolute inset-0 pointer-events-none"
                  :style="{ background: `rgba(7, 10, 36, ${Math.min(0.9, Math.max(0, activeBgOverlayAlpha / 100))})` }"
                ></div>
              </template>
              <template v-else>
                <img
                  :src="stageBgPpt"
                  class="absolute inset-0 w-full h-full object-cover pointer-events-none"
                  alt=""
                />
                <div
                  v-if="activeBgTint !== 'transparent'"
                  class="absolute inset-0 pointer-events-none"
                  :style="{ backgroundColor: activeBgTint, mixBlendMode: 'color' }"
                ></div>
              </template>

              <!-- Preview Inner Frame & Rich Starlight Sparkles -->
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
                <svg class="star-twinkle absolute top-[48%] left-[4%] w-2 h-2 text-[#B6C0EA]" viewBox="0 0 24 24" fill="currentColor" style="animation-delay: 1.2s">
                  <path d="M12 1L14.3 9.7L23 12L14.3 14.3L12 23L9.7 14.3L1 12L9.7 9.7L12 1Z" />
                </svg>
                <svg class="star-twinkle absolute top-[54%] right-[5%] w-2.5 h-2.5 text-[#F5CB5C]" viewBox="0 0 24 24" fill="currentColor" style="animation-delay: 2.9s">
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
                  <span class="px-2 py-0.5 rounded bg-white/10 shrink-0">{{ stageMode.replace('_', ' ') }}</span>
                </div>
              </div>

              <!-- Preview Active Canvas -->
              <Transition name="mini-morph" mode="out-in">
                <div
                  :key="`${stageMode}-${activePPTDeckId}-${activePPTSlideNum}-${activeRundown?.id || 0}-${eventStore.stage?.launch_step || 0}-${eventStore.stage?.custom_title || ''}`"
                  class="relative z-10 my-auto py-1 min-h-0 flex-1 flex flex-col justify-center overflow-hidden"
                >
                  <!-- Mode: PPT_SLIDE -->
                  <template v-if="stageMode === 'PPT_SLIDE'">
                    <div v-if="!currentPPTSlide" class="text-center space-y-1 px-2">
                      <div class="text-sm font-black text-[#F5CB5C]">Belum ada slide dipilih</div>
                      <div class="text-[11px] text-[#E8EEFF]">Import PPTX atau Slide Gambar di kanan untuk mulai menayangkan.</div>
                    </div>

                    <!-- FULL_IMAGE Exported Design Slide -->
                    <div
                      v-else-if="currentPPTSlide.layout_hint === 'FULL_IMAGE' && currentPPTSlide.image_url"
                      class="h-full w-full flex items-center justify-center p-0.5"
                    >
                      <img
                        :src="currentPPTSlide.image_url"
                        :alt="currentPPTSlide.title"
                        class="max-h-full max-w-full object-contain rounded-lg border border-[#F5CB5C]/70 shadow-lg"
                      />
                    </div>

                    <!-- Structured Text / Split Image PPTX Slide -->
                    <div v-else class="h-full flex flex-col justify-center gap-1.5 px-1">
                      <div class="text-center space-y-0.5 shrink-0">
                        <div class="text-[9px] font-extrabold text-[#67E8F9] uppercase tracking-wider truncate">
                          {{ currentPPTSlide.badge || adminStore.activePPTDeck?.title || 'DECK PPT' }} · SLIDE {{ activePPTSlideNum }}/{{ adminStore.activePPTSlides.length || 1 }}
                        </div>
                        <div class="text-sm sm:text-base font-black text-[#F5CB5C] leading-tight line-clamp-1">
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

                  <!-- Mode: LIVE_AGENDA -->
                  <template v-else-if="stageMode === 'LIVE_AGENDA'">
                    <div class="grid grid-cols-12 gap-2 px-1 items-stretch">
                      <div class="col-span-8 p-2.5 rounded-xl bg-[#0E1442]/90 border border-[#F5CB5C]/75 space-y-1.5 text-left">
                        <div class="flex items-center justify-between text-[9px] font-extrabold text-[#FFF1B8]">
                          <span>SEKARANG</span>
                          <span class="text-[#FDE68A]">{{ activeRundown ? `${activeRundown.start_time} – ${activeRundown.end_time}` : 'LIVE' }}</span>
                        </div>
                        <div class="text-xs sm:text-sm font-black text-[#F5CB5C] line-clamp-2">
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

                  <!-- Mode: LAUNCHING -->
                  <template v-else-if="stageMode === 'LAUNCHING'">
                    <div class="text-center space-y-1 px-2">
                      <div class="text-[9px] font-extrabold tracking-[0.25em] text-[#FFF1B8]">GRAND LAUNCHING 2027</div>
                      <div v-if="(eventStore.stage?.launch_step || 0) > 0" class="font-ppt-num text-5xl font-bold text-[#F5CB5C]">
                        {{ eventStore.stage?.launch_step }}
                      </div>
                      <img v-else :src="xpansionHeroImg" alt="ELOK 2027 XPANSION" class="h-14 w-auto object-contain mx-auto" />
                    </div>
                  </template>

                  <!-- Mode: CUSTOM_SLIDE -->
                  <template v-else-if="stageMode === 'CUSTOM_SLIDE'">
                    <div class="text-center space-y-1 px-3">
                      <div class="inline-block px-2.5 py-0.5 rounded-full bg-[#090D30]/80 border border-[#F5CB5C]/70 text-[9px] font-extrabold text-[#F5CB5C]">
                        {{ eventStore.stage?.custom_badge || 'PENGUMUMAN' }}
                      </div>
                      <div class="text-lg font-black text-[#F5CB5C] line-clamp-1">{{ eventStore.stage?.custom_title || 'PENGUMUMAN' }}</div>
                      <div class="text-[11px] text-[#E8EEFF] line-clamp-2">{{ eventStore.stage?.custom_subtitle }}</div>
                    </div>
                  </template>

                  <!-- Mode: TIMER_FOCUS -->
                  <template v-else-if="stageMode === 'TIMER_FOCUS'">
                    <div class="text-center space-y-1 px-2">
                      <div class="text-xs font-bold text-[#FDE68A] truncate">{{ activeSessionLabel }}</div>
                      <div class="text-4xl font-black tabular-nums">{{ formattedTime }}</div>
                      <div class="max-w-xs mx-auto h-1.5 rounded-full bg-white/10 overflow-hidden">
                        <div class="h-full bg-[#F5CB5C]" :style="{ width: `${timerProgressPct}%` }"></div>
                      </div>
                    </div>
                  </template>

                  <!-- Mode: PHOTO_WALL -->
                  <template v-else-if="stageMode === 'PHOTO_WALL'">
                    <div class="text-center space-y-1">
                      <div class="text-lg font-extrabold text-[#F5CB5C]">Live Photo Wall</div>
                      <div class="text-xs text-[#E8EEFF]">{{ wallSummary.photos }} Foto · {{ wallSummary.resolutions }} Resolusi</div>
                    </div>
                  </template>

                  <!-- Mode: QUIZ_LIVE -->
                  <template v-else-if="stageMode === 'QUIZ_LIVE'">
                    <div class="text-center space-y-1 px-2">
                      <div class="text-base font-extrabold text-[#F5CB5C]">Quiz Recall ({{ quizLiveState?.state.status || 'IDLE' }})</div>
                      <div class="text-xs text-[#E8EEFF] line-clamp-2">
                        {{ quizLiveState?.active_question?.question_text || 'Siap Bermain Quiz Recall!' }}
                      </div>
                    </div>
                  </template>

                  <!-- Mode: WELCOME / Fallback -->
                  <template v-else>
                    <div class="text-center space-y-1.5">
                      <img :src="xpansionHeroImg" alt="ELOK 2027 XPANSION" class="h-14 w-auto object-contain mx-auto" />
                      <div class="font-ppt-serif text-xs font-bold text-[#FDE68A] truncate px-3">{{ activeSessionLabel }}</div>
                    </div>
                  </template>
                </div>
              </Transition>

              <!-- Preview Footer Bar -->
              <div class="relative z-10 flex items-center justify-between gap-2 text-[10px] text-[#B6C0EA] shrink-0 pt-1 border-t border-white/10">
                <span class="flex items-center gap-1.5 truncate">
                  <span
                    class="w-1.5 h-1.5 rounded-full shrink-0"
                    :class="eventStore.timer.status === 'RUNNING' ? 'bg-emerald-400 animate-pulse' : 'bg-[#F5CB5C]'"
                  ></span>
                  <span class="font-ppt-num font-bold text-[#FDE68A]">Timer: {{ formattedTime }} ({{ eventStore.timer.status }})</span>
                  <span v-if="hideStageTimer" class="px-1.5 py-0.2 rounded bg-white/15 text-[9px] text-white/90">Header Tersembunyi</span>
                </span>
                <span
                  class="shrink-0 truncate max-w-[160px]"
                  :class="eventStore.timer.flash_cue_text ? 'px-1.5 py-0.5 rounded bg-[#FB4E6B] text-white font-extrabold' : ''"
                >
                  {{ eventStore.timer.flash_cue_text || 'Proyektor Siap' }}
                </span>
              </div>
            </div>

            <!-- Slide Step Controls -->
            <div class="grid grid-cols-2 gap-2">
              <button
                @click="stepPPTSlide(-1)"
                :disabled="!adminStore.activePPTSlides.length"
                class="py-2.5 px-3 rounded-xl bg-[#F4F2FA] hover:bg-[#E9D5FF]/60 text-[#2B0942] font-bold flex items-center justify-center gap-1 disabled:opacity-50"
              >
                <PhCaretLeft :size="15" weight="bold" /> Slide Sebelumnya
              </button>
              <button
                @click="stepPPTSlide(1)"
                :disabled="!adminStore.activePPTSlides.length"
                class="py-2.5 px-3 rounded-xl elok-purple-grad text-white font-bold flex items-center justify-center gap-1 disabled:opacity-50"
              >
                Slide Berikutnya <PhCaretRight :size="15" weight="bold" />
              </button>
            </div>

            <!-- Quick 5-Mode Stage Switcher -->
            <div class="pt-2 border-t border-[#DCDFF2] grid grid-cols-5 gap-1.5">
              <button
                @click="activePPTDeckId ? showPPTSlide(activePPTDeckId, activePPTSlideNum) : switchMode('PPT_SLIDE')"
                class="py-1.5 px-1.5 rounded-lg font-bold border text-center text-[11px]"
                :class="stageMode === 'PPT_SLIDE' ? 'bg-[#2B0942] text-[#FDE68A] border-transparent' : 'bg-[#F4F2FA] text-[#661190] border-[#DCDFF2]'"
              >
                Slide PPT
              </button>
              <button
                @click="switchMode('LIVE_AGENDA')"
                class="py-1.5 px-1.5 rounded-lg font-bold border text-center text-[11px]"
                :class="stageMode === 'LIVE_AGENDA' ? 'bg-[#2B0942] text-[#FDE68A] border-transparent' : 'bg-[#F4F2FA] text-[#661190] border-[#DCDFF2]'"
              >
                Sesi &amp; Timer
              </button>
              <button
                @click="switchMode('TIMER_FOCUS')"
                class="py-1.5 px-1.5 rounded-lg font-bold border text-center text-[11px]"
                :class="stageMode === 'TIMER_FOCUS' ? 'bg-[#2B0942] text-[#FDE68A] border-transparent' : 'bg-[#F4F2FA] text-[#661190] border-[#DCDFF2]'"
              >
                Timer Fokus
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
              <div class="text-[10px] font-extrabold uppercase text-amber-800 flex items-center gap-1">
                <PhNote :size="14" weight="duotone" /> Catatan Pembicara (Slide {{ currentPPTSlide.slide_number }})
              </div>
              <p class="text-[11px] text-amber-950 whitespace-pre-line leading-relaxed">
                {{ currentPPTSlide.notes || 'Tidak ada catatan khusus pada slide ini.' }}
              </p>
            </div>
          </div>

          <!-- 2. Integrated Web Timer (Custom Duration + Rundown Session Sync) -->
          <div class="bg-white rounded-2xl border border-[#DCDFF2] p-4 space-y-3 shadow-xs">
            <div class="flex items-center justify-between gap-2">
              <h2 class="text-sm font-extrabold flex items-center gap-1.5">
                <PhClockCountdown :size="17" weight="duotone" class="text-[#911CCB]" />
                Kendali Timer &amp; Sesi Rundown
              </h2>
              <button
                @click="switchMode('LIVE_AGENDA')"
                class="px-2.5 py-1 rounded-lg bg-[#F3E8FF] hover:bg-[#E9D5FF] text-[#661190] font-bold text-[11px]"
              >
                Tayangkan Sesi
              </button>
            </div>

            <!-- Rundown Active Card -->
            <div class="p-3 rounded-xl bg-[#F3E8FF] border border-[#911CCB]/40 space-y-1">
              <div class="text-[10px] font-extrabold uppercase text-[#911CCB]">Sesi Timer Aktif</div>
              <div class="font-extrabold text-[#2B0942]">
                {{ activeRundown ? `${activeRundown.start_time} · ${activeRundown.title}` : eventStore.timer.session_title }}
              </div>
              <div v-if="nextRundown" class="text-[11px] text-[#6B5B7B]">
                Berikutnya: <strong>{{ nextRundown.start_time }} · {{ nextRundown.title }}</strong> ({{ nextRundown.duration_mins }} mnt)
              </div>
            </div>

            <label class="flex items-center gap-2 text-[11px] font-semibold text-[#6B5B7B] cursor-pointer">
              <input v-model="syncStageWithRundown" type="checkbox" class="rounded border-[#DCDFF2] text-[#661190]" />
              <span>Otomatis tampilkan layar Sesi &amp; Timer saat ganti sesi rundown</span>
            </label>

            <div class="grid grid-cols-2 gap-2">
              <button
                @click="stepRundown(-1)"
                class="py-2 px-3 rounded-xl border border-[#DCDFF2] hover:bg-[#F4F2FA] font-bold flex items-center justify-center gap-1"
              >
                <PhCaretLeft :size="14" weight="bold" /> Sesi Sebelumnya
              </button>
              <button
                @click="stepRundown(1)"
                class="py-2 px-3 rounded-xl elok-purple-grad text-white font-bold flex items-center justify-center gap-1"
              >
                Lanjut Sesi Berikutnya <PhCaretRight :size="14" weight="bold" />
              </button>
            </div>

            <!-- Custom Timer Duration Setter -->
            <div class="pt-3 border-t border-[#DCDFF2] space-y-2">
              <div class="flex items-center justify-between">
                <span class="font-bold text-[#2B0942]">Atur Durasi Timer Bebas (Web)</span>
                <span class="font-black text-base text-[#661190] tabular-nums">{{ formattedTime }}</span>
              </div>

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
                  placeholder="Label sesi (opsional)..."
                  class="col-span-6 p-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]"
                />
              </div>

              <button
                @click="applyCustomTimerDuration()"
                class="w-full py-2 rounded-xl bg-[#2B0942] hover:opacity-95 text-[#FDE68A] font-extrabold"
              >
                Terapkan Durasi Custom
              </button>

              <!-- Play / Pause / Reset / +-1m -->
              <div class="grid grid-cols-5 gap-1.5 pt-1">
                <button @click="runTimer({ action: 'start' }, 'Timer dimulai')" class="py-2 rounded-xl bg-emerald-600 text-white font-bold flex items-center justify-center" title="Start">
                  <PhPlay :size="14" weight="fill" />
                </button>
                <button @click="runTimer({ action: 'pause' }, 'Timer dijeda')" class="py-2 rounded-xl bg-amber-500 text-white font-bold flex items-center justify-center" title="Pause">
                  <PhPause :size="14" weight="fill" />
                </button>
                <button @click="runTimer({ action: 'reset' }, 'Timer di-reset')" class="py-2 rounded-xl bg-[#F4F2FA] text-[#2B0942] font-bold flex items-center justify-center" title="Reset">
                  <PhArrowCounterClockwise :size="14" weight="bold" />
                </button>
                <button @click="runTimer({ action: 'adjust_sec', delta_sec: -60 }, '-1 menit')" class="py-2 rounded-xl border border-[#DCDFF2] font-bold">
                  -1m
                </button>
                <button @click="runTimer({ action: 'adjust_sec', delta_sec: 60 }, '+1 menit')" class="py-2 rounded-xl border border-[#DCDFF2] font-bold">
                  +1m
                </button>
              </div>

              <!-- Toggle Header Timer on /stage -->
              <button
                @click="toggleStageHeaderTimer"
                class="w-full py-2 px-3 rounded-xl border font-bold flex items-center justify-center gap-1.5"
                :class="hideStageTimer ? 'bg-amber-50 border-amber-300 text-amber-800' : 'bg-[#F4F2FA] border-[#DCDFF2] text-[#661190]'"
              >
                <component :is="hideStageTimer ? PhEyeSlash : PhEye" :size="15" weight="duotone" />
                <span>{{ hideStageTimer ? 'Header Timer di /stage Tersembunyi (Klik untuk Tampilkan)' : 'Header Timer Tampil di /stage (Klik untuk Sembunyikan)' }}</span>
              </button>

              <!-- Flash Cue -->
              <div class="flex gap-1.5 pt-1">
                <input v-model="customCue" placeholder="Pesan cue singkat ke pemateri..." class="flex-1 p-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
                <button @click="runTimer({ action: 'flash_cue', flash_cue_text: customCue }, 'Cue terkirim')" class="px-3 py-2 rounded-xl bg-[#661190] text-white font-bold">Kirim Cue</button>
                <button v-if="eventStore.timer.flash_cue_text" @click="runTimer({ action: 'flash_cue', flash_cue_text: '' }, 'Cue dibersihkan')" class="px-2.5 py-2 rounded-xl bg-rose-100 text-rose-700 font-bold">Hapus</button>
              </div>
            </div>
          </div>
        </div>

        <!-- RIGHT 7 COLS: Real-Time Stage Atmosphere + Unified Deck Studio + Show Specials + Quiz -->
        <div class="lg:col-span-7 space-y-4">
          <!-- 3. Real-Time Stage Background & Show Atmosphere Studio -->
          <div class="bg-white rounded-2xl border border-[#DCDFF2] p-5 space-y-4 shadow-xs">
            <div class="flex flex-wrap items-center justify-between gap-2">
              <div>
                <h2 class="text-sm font-extrabold flex items-center gap-1.5">
                  <PhPalette :size="18" weight="duotone" class="text-[#911CCB]" />
                  Suasana &amp; Background Panggung Real-Time
                </h2>
                <p class="text-[#6B5B7B] mt-0.5">
                  Ganti warna panggung atau pasang foto/poster latar secara instan di <code>/stage</code>, <code>/wall</code>, <code>/stage-timer</code>, dan <code>/stage-quiz</code>.
                </p>
              </div>
              <label
                class="px-3.5 py-2 rounded-xl elok-purple-grad text-white font-bold flex items-center gap-1.5 cursor-pointer hover:opacity-95 shadow-xs"
              >
                <PhImage :size="15" weight="duotone" />
                <span>{{ uploadingBg ? 'Mengunggah...' : 'Upload Background Custom' }}</span>
                <input
                  ref="bgInputRef"
                  type="file"
                  accept=".png,.jpg,.jpeg,.webp,.gif"
                  @change="onBgFilePicked"
                  class="hidden"
                />
              </label>
            </div>

            <!-- 4 Preset Theme Cards -->
            <div class="grid grid-cols-2 sm:grid-cols-4 gap-2.5">
              <button
                v-for="preset in STAGE_BG_PRESETS"
                :key="preset.id"
                @click="applyBgPreset(preset.id)"
                class="p-2.5 rounded-2xl border text-left transition-all space-y-2"
                :class="
                  activeBgPreset === preset.id
                    ? 'border-[#911CCB] ring-2 ring-[#911CCB]/30 bg-[#F3E8FF]/60'
                    : 'border-[#DCDFF2] bg-[#F4F2FA]/70 hover:border-[#911CCB]'
                "
              >
                <div class="h-10 rounded-xl border border-[#F5CB5C]/70 bg-gradient-to-br shadow-inner" :class="preset.swatch"></div>
                <div>
                  <div class="font-extrabold text-[11px] text-[#2B0942] leading-tight">{{ preset.label }}</div>
                  <div class="text-[10px] text-[#6B5B7B]">{{ preset.hint }}</div>
                </div>
              </button>
            </div>

            <!-- Custom Image Active Dimming Slider -->
            <div
              v-if="activeBgImageURL"
              class="p-3 rounded-2xl bg-[#F4F2FA] border border-[#DCDFF2] flex flex-wrap items-center justify-between gap-3"
            >
              <div class="flex items-center gap-2.5 min-w-0">
                <img :src="activeBgImageURL" class="w-14 h-9 rounded-lg object-cover border border-[#911CCB]/40 shrink-0" />
                <div class="min-w-0">
                  <div class="font-extrabold text-[#2B0942]">Gambar Background Custom</div>
                  <div class="text-[10px] text-[#6B5B7B]">
                    {{ activeBgPreset === 'CUSTOM_IMAGE' ? 'Sedang aktif tayang di seluruh proyektor' : 'Tersimpan — klik Pakai untuk mengaktifkan kembali' }}
                  </div>
                </div>
              </div>
              <div class="flex items-center gap-2.5">
                <button
                  v-if="activeBgPreset !== 'CUSTOM_IMAGE'"
                  @click="applyBgPreset('CUSTOM_IMAGE')"
                  class="px-3 py-1.5 rounded-lg bg-[#661190] text-white font-bold"
                >
                  Pakai Lagi
                </button>
                <div class="flex items-center gap-2 text-[11px] font-bold text-[#661190]">
                  <span>Gelap Latar {{ activeBgOverlayAlpha }}%</span>
                  <input
                    type="range"
                    min="0"
                    max="85"
                    step="5"
                    :value="activeBgOverlayAlpha"
                    @change="(e) => updateBgOverlayAlpha(Number((e.target as HTMLInputElement).value))"
                    class="w-24 accent-[#661190]"
                  />
                </div>
              </div>
            </div>

            <!-- Compact Special Stage Triggers (Launching + Announcement Banner) -->
            <div class="pt-3 border-t border-[#DCDFF2] grid grid-cols-1 md:grid-cols-12 gap-3">
              <div class="md:col-span-5 p-3 rounded-2xl bg-gradient-to-br from-[#2B0942] to-[#192260] text-white space-y-2">
                <div class="text-[10px] font-extrabold text-[#F5CB5C] flex items-center gap-1">
                  <PhSparkle :size="14" weight="duotone" /> GRAND LAUNCHING 2027
                </div>
                <div class="grid grid-cols-4 gap-1">
                  <button @click="triggerLaunching(3)" class="py-1.5 rounded-lg bg-white/15 hover:bg-white/25 font-black">3</button>
                  <button @click="triggerLaunching(2)" class="py-1.5 rounded-lg bg-white/15 hover:bg-white/25 font-black">2</button>
                  <button @click="triggerLaunching(1)" class="py-1.5 rounded-lg bg-white/15 hover:bg-white/25 font-black">1</button>
                  <button @click="triggerLaunching(0)" class="py-1.5 rounded-lg bg-[#F5CB5C] text-[#2B0942] font-black">REVEAL</button>
                </div>
              </div>

              <div class="md:col-span-7 p-3 rounded-2xl bg-[#F4F2FA] border border-[#DCDFF2] space-y-2">
                <div class="flex items-center justify-between gap-2">
                  <span class="text-[10px] font-extrabold text-[#661190] flex items-center gap-1">
                    <PhMegaphone :size="14" weight="duotone" /> BANNER PENGUMUMAN CEPAT (/stage)
                  </span>
                  <div class="flex flex-wrap gap-1">
                    <button @click="applyCustomPreset('JEDA', 'COFFEE BREAK', 'Silakan nikmati hidangan coffee break di area depan ballroom.')" class="px-2 py-0.5 rounded bg-white border border-[#DCDFF2] font-bold text-[10px]">Break</button>
                    <button @click="applyCustomPreset('ACARA MALAM', 'WISUDA LDP BATCH 1', 'Prosesi Wisuda & Penyerahan Sertifikat')" class="px-2 py-0.5 rounded bg-white border border-[#DCDFF2] font-bold text-[10px]">Wisuda</button>
                    <button @click="applyCustomPreset('AWARDING', 'ELOK AWARDING NIGHT', 'Apresiasi Insan Terbaik 2026')" class="px-2 py-0.5 rounded bg-white border border-[#DCDFF2] font-bold text-[10px]">Awarding</button>
                    <button @click="applyCustomPreset('KAMAR', 'PEMBAGIAN KAMAR 17.00', 'Silakan cek pasangan kamar melalui Pas QR Anda.')" class="px-2 py-0.5 rounded bg-white border border-[#DCDFF2] font-bold text-[10px]">Kamar</button>
                  </div>
                </div>
                <div class="flex gap-1.5">
                  <input v-model="customSlideTitle" placeholder="Judul banner..." class="flex-1 p-1.5 px-2.5 rounded-lg bg-white border border-[#DCDFF2] font-bold" />
                  <input v-model="customSlideSubtitle" placeholder="Keterangan singkat..." class="flex-1 p-1.5 px-2.5 rounded-lg bg-white border border-[#DCDFF2]" />
                  <button @click="sendCustomSlide" class="px-3 py-1.5 rounded-lg elok-purple-grad text-white font-bold shrink-0">Tayangkan</button>
                </div>
              </div>
            </div>
          </div>

          <!-- 4. Unified Slide Studio (PPTX + 100% Exact Full-HD PNG/JPG Slide Exports) -->
          <div class="bg-white rounded-2xl border border-[#DCDFF2] p-5 space-y-3 shadow-xs">
            <div>
              <h2 class="text-sm font-extrabold flex items-center gap-1.5">
                <PhUploadSimple :size="17" weight="duotone" class="text-[#911CCB]" />
                Import Materi Slide (`.pptx` atau Slide Gambar `.png`/`.jpg`)
              </h2>
              <p class="text-[#6B5B7B] mt-0.5">
                Impor file <code class="font-bold text-[#661190]">.pptx</code> (untuk teks, poin &amp; catatan MC) <strong>atau</strong> sekumpulan gambar hasil <em>Export PNG/JPG</em> dari PowerPoint/Canva agar desain asli tampil <strong>100% persis</strong> di proyektor web!
              </p>
            </div>

            <!-- Mixed Drag & Drop Zone -->
            <div
              @dragover.prevent="isDragging = true"
              @dragleave.prevent="isDragging = false"
              @drop.prevent="onDropFiles"
              class="p-4 rounded-2xl border-2 border-dashed transition-all text-center space-y-2"
              :class="isDragging ? 'border-[#911CCB] bg-[#F3E8FF]/60' : 'border-[#DCDFF2] bg-[#F4F2FA]/70'"
            >
              <div class="flex items-center justify-center gap-2 text-[#661190]">
                <PhFilePpt :size="26" weight="duotone" />
                <PhImages :size="26" weight="duotone" />
              </div>
              <div class="font-bold text-[#2B0942]">
                Seret file <code class="text-[#661190]">.pptx</code> atau kumpulan gambar slide <code class="text-[#661190]">.png/.jpg</code> ke sini
              </div>
              <input
                ref="fileInputRef"
                type="file"
                accept=".pptx,.png,.jpg,.jpeg,.webp"
                multiple
                @change="onFileInputChange"
                class="mx-auto block text-xs file:mr-3 file:py-2 file:px-3.5 file:rounded-xl file:border-0 file:font-bold file:bg-[#661190] file:text-white hover:file:opacity-90 cursor-pointer"
              />
            </div>

            <!-- Selected File Queues -->
            <div v-if="pendingPPTFiles.length > 0 || pendingImageFiles.length > 0" class="space-y-2.5 pt-1">
              <div v-for="(item, idx) in pendingPPTFiles" :key="item.file.name + idx" class="p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2] flex flex-wrap items-center gap-2">
                <span class="px-2 py-0.5 rounded bg-white text-[10px] font-black text-[#661190] border border-[#DCDFF2]">PPTX #{{ idx + 1 }}</span>
                <span class="text-[11px] font-semibold text-[#6B5B7B] truncate max-w-[160px]" :title="item.file.name">{{ item.file.name }}</span>
                <input v-model="item.title" placeholder="Nama deck PPT..." class="flex-1 min-w-[160px] p-1.5 px-2.5 rounded-lg bg-white border border-[#DCDFF2] font-bold" />
                <button @click="removePendingPPT(idx)" class="p-1.5 rounded-lg text-rose-600 hover:bg-rose-50"><PhX :size="14" weight="bold" /></button>
              </div>

              <div v-if="pendingImageFiles.length > 0" class="p-3 rounded-xl bg-[#F3E8FF]/60 border border-[#911CCB]/40 space-y-2">
                <div class="flex items-center justify-between gap-2">
                  <span class="font-extrabold text-[#661190]">
                    Deck Slide Gambar Full HD ({{ pendingImageFiles.length }} Halaman berurutan sesuai nama file)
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
                <PhUploadSimple :size="16" weight="bold" />
                {{ importingDeck ? importProgressText || 'Mengimpor...' : 'Import & Aktifkan Sekarang' }}
              </button>
            </div>
          </div>

          <!-- 5. Decks & Slide Grid Navigator -->
          <div class="bg-white rounded-2xl border border-[#DCDFF2] p-5 space-y-4 shadow-xs">
            <div class="flex flex-wrap items-center justify-between gap-2">
              <h2 class="text-sm font-extrabold">Deck Slide Tersimpan ({{ adminStore.pptDecks.length }})</h2>
              <div v-if="adminStore.activePPTSlides.length > 0" class="flex items-center gap-1.5">
                <button @click="stepPPTSlide(-1)" class="px-2.5 py-1.5 rounded-lg bg-[#F4F2FA] text-[#2B0942] font-bold flex items-center gap-1">
                  <PhCaretLeft :size="14" weight="bold" /> Prev
                </button>
                <span class="px-2.5 py-1.5 rounded-lg bg-[#F3E8FF] text-[#661190] font-extrabold tabular-nums">
                  Slide {{ activePPTSlideNum }} / {{ adminStore.activePPTSlides.length }}
                </span>
                <button @click="stepPPTSlide(1)" class="px-2.5 py-1.5 rounded-lg elok-purple-grad text-white font-bold flex items-center gap-1">
                  Next <PhCaretRight :size="14" weight="bold" />
                </button>
              </div>
            </div>

            <div v-if="adminStore.pptDecks.length === 0" class="p-8 rounded-2xl bg-[#F4F2FA] text-center text-[#6B5B7B] space-y-1">
              <PhFilePpt :size="36" weight="duotone" class="mx-auto text-[#911CCB]" />
              <div class="font-bold text-[#2B0942]">Belum ada deck slide yang diimpor</div>
              <div>Unggah file <code class="font-bold text-[#661190]">.pptx</code> atau slide gambar <code class="font-bold text-[#661190]">.png/.jpg</code> di atas.</div>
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
                    <component :is="d.original_name === 'IMAGE_DECK' ? PhImages : PhFilePpt" :size="16" weight="duotone" class="text-[#661190]" />
                    <span>{{ d.title }}</span>
                    <span class="px-1.5 py-0.5 rounded bg-white text-[10px] text-[#661190] border border-[#DCDFF2]">
                      {{ d.slide_count }} Slide
                    </span>
                  </button>
                  <button @click="removePPTDeck(d.id)" class="px-2 py-2 text-rose-600 hover:bg-rose-50" title="Hapus Deck">
                    <PhTrash :size="14" weight="duotone" />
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
                      <PhPencilSimple :size="14" weight="duotone" />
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

          <!-- 6. Compact Live Quiz Dock -->
          <div class="bg-white rounded-2xl border border-[#DCDFF2] p-4 space-y-2.5 shadow-xs">
            <div class="flex flex-wrap items-center justify-between gap-2">
              <h2 class="text-sm font-extrabold">Kendali Cepat Quiz Recall</h2>
              <div class="flex gap-1.5">
                <button @click="switchMode('QUIZ_LIVE')" class="px-2.5 py-1 rounded-lg bg-[#F3E8FF] text-[#661190] font-bold">Tampil Quiz</button>
                <button @click="runQuiz('show_leaderboard', 0, 'Klasemen ditampilkan')" class="px-2.5 py-1 rounded-lg bg-[#F5CB5C] text-[#2B0942] font-extrabold">Klasemen</button>
              </div>
            </div>
            <div class="grid grid-cols-1 sm:grid-cols-2 gap-1.5 max-h-40 overflow-y-auto">
              <div
                v-for="q in adminStore.quizQuestions"
                :key="q.id"
                class="p-2 rounded-xl border border-[#DCDFF2] flex items-center justify-between gap-2"
              >
                <span class="truncate font-semibold">{{ q.sort_order }}. {{ q.question_text }}</span>
                <div class="flex gap-1 shrink-0">
                  <button @click="runQuiz('open_question', q.id, `Soal #${q.sort_order} dibuka`)" class="px-2 py-1 rounded-lg elok-purple-grad text-white font-bold">Buka</button>
                  <button @click="runQuiz('reveal_answer', q.id, 'Jawaban dibuka')" class="px-2 py-1 rounded-lg bg-emerald-600 text-white font-bold">Kunci</button>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Modal Edit Slide -->
    <div v-if="editingSlide" class="fixed inset-0 z-50 bg-[#2B0942]/50 backdrop-blur-xs flex items-center justify-center p-4">
      <div class="w-full max-w-lg rounded-3xl bg-white p-5 space-y-3 text-xs border border-[#DCDFF2] shadow-xl">
        <div class="flex items-center justify-between">
          <h3 class="text-sm font-extrabold">Edit Slide #{{ editingSlide.slide_number }}</h3>
          <button @click="editingSlide = null" class="p-1 rounded-lg bg-[#F4F2FA]"><PhX :size="16" /></button>
        </div>
        <div class="grid grid-cols-2 gap-2">
          <input v-model="editingSlide.badge" placeholder="Badge Atas (opsional)" class="p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
          <select v-model="editingSlide.layout_hint" class="p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]">
            <option value="CONTENT">Layout Konten &amp; Poin</option>
            <option value="HERO">Layout Hero Cover</option>
            <option value="SPLIT_IMAGE">Layout Gambar + Teks</option>
            <option value="FULL_IMAGE">Layout Gambar Penuh Full HD</option>
          </select>
        </div>
        <input v-model="editingSlide.title" placeholder="Judul Utama Slide" class="w-full p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2] font-bold" />
        <input v-model="editingSlide.subtitle" placeholder="Subjudul (opsional)" class="w-full p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
        <div>
          <label class="font-bold text-[#6B5B7B] block mb-1">Poin-poin Isi (1 baris = 1 poin)</label>
          <textarea v-model="editingSlide.bulletsText" rows="5" class="w-full p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]"></textarea>
        </div>
        <div>
          <label class="font-bold text-[#6B5B7B] block mb-1">Catatan Pembicara (Hanya tampil di Konsol Operator)</label>
          <textarea v-model="editingSlide.notes" rows="2" class="w-full p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]"></textarea>
        </div>
        <button @click="saveSlideEdit" class="w-full py-3 rounded-xl elok-purple-grad text-white font-bold">
          Simpan Perubahan Slide
        </button>
      </div>
    </div>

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
.toast-slide-enter-active,
.toast-slide-leave-active {
  transition: all 0.25s cubic-bezier(0.22, 1, 0.36, 1);
}
.toast-slide-enter-from,
.toast-slide-leave-to {
  opacity: 0;
  transform: translateY(12px) scale(0.96);
}
.mini-morph-enter-active,
.mini-morph-leave-active {
  transition: all 0.3s cubic-bezier(0.22, 1, 0.36, 1);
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
