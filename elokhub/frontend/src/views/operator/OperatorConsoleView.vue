<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useRouter } from 'vue-router'
import { useAdminStore } from '../../stores/admin'
import { useEventStore } from '../../stores/event'
import { apiRequest } from '../../api/client'
import type { QuizPayload } from '../../types/elok'
import {
  PhMonitorPlay,
  PhSlidersHorizontal,
  PhSignOut,
  PhCaretLeft,
  PhCaretRight,
  PhPlay,
  PhPause,
  PhArrowCounterClockwise,
  PhSparkle,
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
} from '@phosphor-icons/vue'

const router = useRouter()
const adminStore = useAdminStore()
const eventStore = useEventStore()

const DECK_MODES = [
  { id: 'WELCOME', num: 1, title: 'Cover Pembuka', desc: 'Logo & Kehadiran Live' },
  { id: 'RUNDOWN_DAY1', num: 2, title: 'Rundown Hari 1', desc: 'Jadwal Sabtu, 2 Jan' },
  { id: 'RUNDOWN_DAY2', num: 3, title: 'Rundown Hari 2', desc: 'Free-Q-Me & Check-Out' },
  { id: 'LIVE_AGENDA', num: 4, title: 'Agenda + Timer', desc: 'Sekarang & Berikutnya' },
  { id: 'LAUNCHING', num: 5, title: 'Grand Launching', desc: 'Hitung Mundur 3-2-1' },
  { id: 'TIMER_FOCUS', num: 6, title: 'Timer Penuh', desc: 'Fokus Sisa Waktu' },
  { id: 'PHOTO_WALL', num: 7, title: 'Dinding Foto', desc: 'Momen & Resolusi 2027' },
  { id: 'QUIZ_LIVE', num: 8, title: 'Live Quiz Recall', desc: 'Soal & Klasemen' },
  { id: 'CUSTOM_SLIDE', num: 9, title: 'Slide Kustom', desc: 'Wisuda / Awarding / Info' },
] as const

const stageMode = ref('WELCOME')
const launchStep = ref(3)
const operatorSection = ref<'stage' | 'ppt'>('stage')
const customBadge = ref('WISUDA LDP BATCH 1')
const customTitle = ref('Prosesi Wisuda & Penyerahan Sertifikat')
const customSubtitle = ref('Leadership Development Program · Annual Meeting Elok 2027')
const customCue = ref('')

// PPTX Importer & Deck State
const pptFile = ref<File | null>(null)
const pptTitle = ref('')
const importingPPT = ref(false)
const activePPTDeckId = ref<number>(0)
const activePPTSlideNum = ref<number>(1)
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

const currentPPTSlide = computed(() => {
  return adminStore.activePPTSlides.find((s) => s.slide_number === activePPTSlideNum.value) || adminStore.activePPTSlides[0] || null
})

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

function notify(msg: string, isError = false) {
  statusMsg.value = msg
  statusIsError.value = isError
  setTimeout(() => {
    if (statusMsg.value === msg) statusMsg.value = ''
  }, 3200)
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
    // ignore transient error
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
    launchStep.value = eventStore.stage.launch_step
    if (eventStore.stage.custom_badge) customBadge.value = eventStore.stage.custom_badge
    if (eventStore.stage.custom_title) customTitle.value = eventStore.stage.custom_title
    if (eventStore.stage.custom_subtitle) customSubtitle.value = eventStore.stage.custom_subtitle
    if (eventStore.stage.ppt_deck_id) activePPTDeckId.value = eventStore.stage.ppt_deck_id
    if (eventStore.stage.ppt_slide_number) activePPTSlideNum.value = eventStore.stage.ppt_slide_number
    if (eventStore.stage.mode === 'PPT_SLIDE') operatorSection.value = 'ppt'
  }
  const targetDeckId = activePPTDeckId.value || adminStore.pptDecks[0]?.id
  if (targetDeckId) {
    activePPTDeckId.value = targetDeckId
    await adminStore.fetchPPTDeck(targetDeckId)
  }
}

async function selectPPTDeck(deckId: number) {
  try {
    activePPTDeckId.value = deckId
    activePPTSlideNum.value = 1
    await adminStore.fetchPPTDeck(deckId)
    notify(`Deck PPT dipilih: ${adminStore.activePPTDeck?.title} (${adminStore.activePPTSlides.length} slide)`)
  } catch (e: any) {
    notify(e.message || 'Gagal memuat deck PPT', true)
  }
}

async function handleImportPPT() {
  if (!pptFile.value) {
    notify('Pilih file .pptx terlebih dahulu!', true)
    return
  }
  importingPPT.value = true
  try {
    const res = await adminStore.importPPT(pptFile.value, pptTitle.value)
    activePPTDeckId.value = res.deck.id
    activePPTSlideNum.value = 1
    pptFile.value = null
    pptTitle.value = ''
    operatorSection.value = 'ppt'
    await showPPTSlide(res.deck.id, 1)
    notify(`Berhasil impor ${res.slides.length} slide dari PPT!`)
  } catch (e: any) {
    notify(e.message || 'Gagal mengimpor file PPTX', true)
  } finally {
    importingPPT.value = false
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
    notify(`PPT Slide ${slideNum}/${adminStore.activePPTSlides.length}${s?.title ? `: ${s.title}` : ''}`)
  } catch (e: any) {
    notify(e.message || 'Gagal menayangkan slide PPT', true)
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
    notify('Isi slide PPT diperbarui!')
  } catch (e: any) {
    notify(e.message || 'Gagal menyimpan slide', true)
  }
}

async function removePPTDeck(deckId: number) {
  if (!confirm('Hapus deck PPT ini beserta seluruh slidenya?')) return
  try {
    await adminStore.deletePPTDeck(deckId)
    if (adminStore.pptDecks.length > 0) {
      await selectPPTDeck(adminStore.pptDecks[0].id)
    } else {
      activePPTDeckId.value = 0
      activePPTSlideNum.value = 1
    }
    notify('Deck PPT dihapus')
  } catch (e: any) {
    notify(e.message || 'Gagal menghapus deck PPT', true)
  }
}

async function switchMode(mode: string, step?: number) {
  try {
    const payload: Record<string, any> = { mode }
    if (typeof step === 'number') payload.launch_step = step
    const res = await adminStore.controlStage(payload)
    stageMode.value = res?.mode || mode
    if (typeof res?.launch_step === 'number') {
      launchStep.value = res.launch_step
    } else if (typeof step === 'number') {
      launchStep.value = step
    }
    const label = DECK_MODES.find((d) => d.id === stageMode.value)?.title || stageMode.value
    notify(`Proyektor → ${label}`)
  } catch (e: any) {
    notify(e.message || 'Gagal mengganti layar proyektor', true)
  }
}

async function stepDeck(delta: number) {
  const idx = DECK_MODES.findIndex((d) => d.id === stageMode.value)
  const curr = idx >= 0 ? idx : 0
  const next = (curr + delta + DECK_MODES.length) % DECK_MODES.length
  const target = DECK_MODES[next]
  if (target) {
    await switchMode(target.id)
  }
}

async function sendCustomSlide(badge?: string, title?: string, subtitle?: string) {
  try {
    if (badge !== undefined) customBadge.value = badge
    if (title !== undefined) customTitle.value = title
    if (subtitle !== undefined) customSubtitle.value = subtitle
    const res = await adminStore.controlStage({
      mode: 'CUSTOM_SLIDE',
      custom_badge: customBadge.value,
      custom_title: customTitle.value,
      custom_subtitle: customSubtitle.value,
    })
    stageMode.value = res?.mode || 'CUSTOM_SLIDE'
    notify(`Slide Kustom → ${customTitle.value}`)
  } catch (e: any) {
    notify(e.message || 'Gagal menayangkan slide kustom', true)
  }
}

async function activateRundownSession(item: any, switchToStage = true) {
  if (!item) return
  try {
    await apiRequest(`/api/admin/rundown/${item.id}/activate`, { method: 'POST' }, adminStore.token)
    await adminStore.controlTimekeeper({
      action: 'set_session',
      session_title: item.public_title || item.title,
      pic_label: item.pic_label,
      duration_sec: (item.duration_mins || 15) * 60,
    })
    await adminStore.fetchRundown()
    if (switchToStage) {
      await switchMode('LIVE_AGENDA')
    }
    notify(`Sesi aktif: ${item.start_time} · ${item.title}`)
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
  await activateRundownSession(list[targetIdx], true)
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
  if (stageMode.value === 'PPT_SLIDE' && adminStore.activePPTSlides.length > 0) {
    if (e.key === 'ArrowRight' || e.key === 'PageDown') {
      e.preventDefault()
      stepPPTSlide(1)
      return
    }
    if (e.key === 'ArrowLeft' || e.key === 'PageUp') {
      e.preventDefault()
      stepPPTSlide(-1)
      return
    }
  }
  if (e.key === 'ArrowRight') {
    e.preventDefault()
    stepDeck(1)
  } else if (e.key === 'ArrowLeft') {
    e.preventDefault()
    stepDeck(-1)
  } else if (e.key >= '1' && e.key <= '9') {
    const idx = Number(e.key) - 1
    const target = DECK_MODES[idx]
    if (target) switchMode(target.id)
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
          launchStep.value = eventStore.stage.launch_step
          if (eventStore.stage.ppt_deck_id) activePPTDeckId.value = eventStore.stage.ppt_deck_id
          if (eventStore.stage.ppt_slide_number) activePPTSlideNum.value = eventStore.stage.ppt_slide_number
        }
      },
      onQuizUpdated: refreshExtras,
      onWallUpdated: refreshExtras,
      onPPTUpdated: async () => {
        await adminStore.fetchPPTDecks()
        if (activePPTDeckId.value) await adminStore.fetchPPTDeck(activePPTDeckId.value)
      },
    })
    opTicker = window.setInterval(() => {
      nowMs.value = Date.now()
    }, 500)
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
  <div class="min-h-[100dvh] elok-grid-bg text-[#2B0942] p-3 sm:p-6 pb-16">
    <div class="max-w-7xl mx-auto space-y-4">
      <!-- Top Bar Operator -->
      <header class="bg-white rounded-2xl border border-[#DCDFF2] p-4 shadow-xs space-y-3">
        <div class="flex items-center justify-between gap-3">
          <div class="flex items-center gap-3 min-w-0">
            <div class="w-10 h-10 rounded-xl elok-purple-grad text-white flex items-center justify-center shrink-0">
              <PhMonitorPlay :size="22" weight="duotone" />
            </div>
            <div class="min-w-0">
              <div class="text-[11px] font-extrabold tracking-wider uppercase text-[#911CCB]">
                PERAN OPERATOR · KENDALI PROYEKTOR
              </div>
              <h1 class="text-base sm:text-lg font-extrabold truncate">Konsol Operator Panggung</h1>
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
            <span>Pintasan: Panah Kiri/Kanan atau Angka 1–9</span>
          </div>
        </div>
      </header>

      <!-- Main Presenter Console Split -->
      <div class="grid grid-cols-1 lg:grid-cols-12 gap-4 text-xs">
        <!-- LEFT: Live Stage Preview + Sequential Rundown Stepper + Quick Timer -->
        <div class="lg:col-span-5 space-y-4">
          <!-- Live Mirror Preview (16:9) -->
          <div class="bg-white rounded-2xl border border-[#DCDFF2] p-4 space-y-3">
            <div class="flex items-center justify-between">
              <div class="font-extrabold text-sm flex items-center gap-1.5">
                <PhBroadcast :size="18" weight="duotone" class="text-emerald-600" />
                Pratinjau Layar Proyektor
              </div>
              <span class="px-2.5 py-1 rounded-lg bg-[#F3E8FF] text-[#661190] font-extrabold text-[11px]">
                {{ stageMode }}
              </span>
            </div>

            <div
              class="aspect-video rounded-2xl p-5 flex flex-col justify-between text-white border-2 border-[#F5CB5C]/80 relative overflow-hidden"
              style="background: radial-gradient(circle at 20% 25%, #4A1985 0%, #192260 48%, #070A24 100%)"
            >
              <div class="flex items-center justify-between text-[10px] font-bold tracking-widest text-[#FDE68A]">
                <span>ELOK 2027 XPANSION</span>
                <span class="px-2 py-0.5 rounded bg-white/10">{{ stageMode }}</span>
              </div>

              <Transition name="mini-morph" mode="out-in">
                <div :key="`${stageMode}-${launchStep}-${activePPTDeckId}-${activePPTSlideNum}`" class="my-auto text-center space-y-1.5 px-2">
                  <template v-if="stageMode === 'WELCOME'">
                    <div class="text-[10px] tracking-[0.25em] text-[#FFF1B8]">SELAMAT DATANG</div>
                    <div class="text-2xl font-black text-[#F5CB5C]">ELOK 2027 XPANSION</div>
                    <div class="text-xs text-[#E8EEFF]">
                      Hadir Live: {{ eventStore.info?.active_checkin_session === 'NIGHT' ? adminStore.dashboard?.night_count : adminStore.dashboard?.morning_count }} / {{ adminStore.dashboard?.total_participants || 36 }}
                    </div>
                  </template>
                  <template v-else-if="stageMode === 'RUNDOWN_DAY1'">
                    <div class="text-lg font-extrabold text-[#F5CB5C]">Rundown Hari Pertama</div>
                    <div class="text-[11px] text-[#E8EEFF]">Sabtu, 2 Januari 2027 · 10 Sesi Utama</div>
                  </template>
                  <template v-else-if="stageMode === 'RUNDOWN_DAY2'">
                    <div class="text-lg font-extrabold text-[#F5CB5C]">Rundown Hari Kedua</div>
                    <div class="text-[11px] text-[#E8EEFF]">Minggu, 3 Januari 2027 · Free-Q-Me &amp; Check-Out</div>
                  </template>
                  <template v-else-if="stageMode === 'LIVE_AGENDA'">
                    <div class="text-[10px] font-extrabold text-[#67E8F9] uppercase">Sedang Berlangsung</div>
                    <div class="text-base font-extrabold text-[#F5CB5C] line-clamp-2">{{ eventStore.timer.session_title }}</div>
                    <div class="text-3xl font-black tabular-nums">{{ formattedTime }}</div>
                  </template>
                  <template v-else-if="stageMode === 'LAUNCHING'">
                    <div class="text-[10px] font-bold tracking-widest text-[#67E8F9]">GRAND LAUNCHING</div>
                    <div v-if="launchStep > 0" class="text-5xl font-black text-[#F5CB5C]">{{ launchStep }}</div>
                    <div v-else class="text-2xl font-black text-[#F5CB5C]">XPANSION REVEALED!</div>
                  </template>
                  <template v-else-if="stageMode === 'TIMER_FOCUS'">
                    <div class="text-xs font-bold text-[#FDE68A] truncate">{{ eventStore.timer.session_title }}</div>
                    <div class="text-4xl font-black tabular-nums">{{ formattedTime }}</div>
                  </template>
                  <template v-else-if="stageMode === 'PHOTO_WALL'">
                    <div class="text-lg font-extrabold text-[#F5CB5C]">Live Photo Wall</div>
                    <div class="text-xs text-[#E8EEFF]">{{ wallSummary.photos }} Foto · {{ wallSummary.resolutions }} Resolusi</div>
                  </template>
                  <template v-else-if="stageMode === 'QUIZ_LIVE'">
                    <div class="text-base font-extrabold text-[#F5CB5C]">Quiz Recall ({{ quizLiveState?.state.status || 'IDLE' }})</div>
                    <div class="text-xs text-[#E8EEFF] line-clamp-2">
                      {{ quizLiveState?.active_question?.question_text || 'Siap Bermain Quiz Recall!' }}
                    </div>
                  </template>
                  <template v-else-if="stageMode === 'PPT_SLIDE'">
                    <div class="text-[10px] font-extrabold text-[#67E8F9] uppercase">
                      {{ adminStore.activePPTDeck?.title || 'DECK PPT' }} · SLIDE {{ activePPTSlideNum }} / {{ adminStore.activePPTSlides.length || 1 }}
                    </div>
                    <div class="text-base font-black text-[#F5CB5C] line-clamp-2">
                      {{ currentPPTSlide?.title || 'Slide PPT Aktif' }}
                    </div>
                    <div class="text-[11px] text-[#E8EEFF] line-clamp-1">
                      {{ currentPPTSlide?.subtitle || (currentPPTSlide?.bullets?.length ? `${currentPPTSlide.bullets.length} Poin Utama` : '') }}
                    </div>
                  </template>
                  <template v-else>
                    <div class="text-[10px] font-extrabold text-[#F5CB5C] uppercase">{{ customBadge }}</div>
                    <div class="text-base font-black text-white line-clamp-2">{{ customTitle }}</div>
                    <div class="text-[11px] text-[#E8EEFF] line-clamp-1">{{ customSubtitle }}</div>
                  </template>
                </div>
              </Transition>

              <div class="flex items-center justify-between text-[10px] text-[#B6C0EA]">
                <span>Timer: {{ formattedTime }} ({{ eventStore.timer.status }})</span>
                <span>{{ eventStore.timer.flash_cue_text || 'Proyektor Siap' }}</span>
              </div>
            </div>

            <!-- Deck Navigation Prev / Next -->
            <div class="grid grid-cols-2 gap-2">
              <button
                @click="stageMode === 'PPT_SLIDE' ? stepPPTSlide(-1) : stepDeck(-1)"
                class="py-2.5 px-3 rounded-xl bg-[#F4F2FA] hover:bg-[#E9D5FF]/60 text-[#2B0942] font-bold flex items-center justify-center gap-1"
              >
                <PhCaretLeft :size="15" weight="bold" />
                {{ stageMode === 'PPT_SLIDE' ? 'Slide Sebelumnya' : 'Layar Sebelumnya' }}
              </button>
              <button
                @click="stageMode === 'PPT_SLIDE' ? stepPPTSlide(1) : stepDeck(1)"
                class="py-2.5 px-3 rounded-xl elok-purple-grad text-white font-bold flex items-center justify-center gap-1"
              >
                {{ stageMode === 'PPT_SLIDE' ? 'Slide Berikutnya' : 'Layar Berikutnya' }}
                <PhCaretRight :size="15" weight="bold" />
              </button>
            </div>

            <!-- Private Speaker Notes Box (when viewing PPT Slide) -->
            <div v-if="stageMode === 'PPT_SLIDE' && currentPPTSlide" class="p-3 rounded-xl bg-amber-50 border border-amber-200 space-y-1">
              <div class="text-[10px] font-extrabold uppercase text-amber-800 flex items-center gap-1">
                <PhNote :size="14" weight="duotone" /> Catatan Pembicara (Slide {{ currentPPTSlide.slide_number }})
              </div>
              <p class="text-[11px] text-amber-950 whitespace-pre-line leading-relaxed">
                {{ currentPPTSlide.notes || 'Tidak ada catatan khusus pada slide ini.' }}
              </p>
            </div>
          </div>

          <!-- Sequential Rundown Session Stepper -->
          <div class="bg-white rounded-2xl border border-[#DCDFF2] p-4 space-y-3">
            <h2 class="text-sm font-extrabold">Perpindahan Sesi Rundown Berurutan</h2>
            <div class="p-3 rounded-xl bg-[#F3E8FF] border border-[#911CCB]/40 space-y-1">
              <div class="text-[10px] font-extrabold uppercase text-[#911CCB]">Sesi Aktif Sekarang</div>
              <div class="font-extrabold text-[#2B0942]">
                {{ activeRundown ? `${activeRundown.start_time} · ${activeRundown.title}` : 'Belum dipilih' }}
              </div>
              <div v-if="nextRundown" class="text-[11px] text-[#6B5B7B]">
                Berikutnya: <strong>{{ nextRundown.start_time }} · {{ nextRundown.title }}</strong> ({{ nextRundown.duration_mins }} mnt)
              </div>
            </div>
            <div class="grid grid-cols-2 gap-2">
              <button
                @click="stepRundown(-1)"
                class="py-2.5 px-3 rounded-xl border border-[#DCDFF2] hover:bg-[#F4F2FA] font-bold flex items-center justify-center gap-1"
              >
                <PhCaretLeft :size="14" weight="bold" /> Sesi Sebelumnya
              </button>
              <button
                @click="stepRundown(1)"
                class="py-2.5 px-3 rounded-xl elok-purple-grad text-white font-bold flex items-center justify-center gap-1"
              >
                Lanjut Sesi Berikutnya <PhCaretRight :size="14" weight="bold" />
              </button>
            </div>

            <!-- Quick Timer Controls -->
            <div class="pt-3 border-t border-[#DCDFF2] space-y-2">
              <div class="flex items-center justify-between">
                <span class="font-bold text-[#2B0942]">Kontrol Cepat Timer</span>
                <span class="font-black text-sm text-[#661190] tabular-nums">{{ formattedTime }}</span>
              </div>
              <div class="grid grid-cols-5 gap-1.5">
                <button @click="runTimer({ action: 'start' }, 'Timer dimulai')" class="py-2 rounded-xl bg-emerald-600 text-white font-bold flex items-center justify-center">
                  <PhPlay :size="14" weight="fill" />
                </button>
                <button @click="runTimer({ action: 'pause' }, 'Timer dijeda')" class="py-2 rounded-xl bg-amber-500 text-white font-bold flex items-center justify-center">
                  <PhPause :size="14" weight="fill" />
                </button>
                <button @click="runTimer({ action: 'reset' }, 'Timer di-reset')" class="py-2 rounded-xl bg-[#F4F2FA] text-[#2B0942] font-bold flex items-center justify-center">
                  <PhArrowCounterClockwise :size="14" weight="bold" />
                </button>
                <button @click="runTimer({ action: 'adjust_sec', delta_sec: -60 }, '-1 menit')" class="py-2 rounded-xl border border-[#DCDFF2] font-bold">
                  -1m
                </button>
                <button @click="runTimer({ action: 'adjust_sec', delta_sec: 60 }, '+1 menit')" class="py-2 rounded-xl border border-[#DCDFF2] font-bold">
                  +1m
                </button>
              </div>
              <div class="flex gap-1.5">
                <input v-model="customCue" placeholder="Pesan cue singkat ke pemateri..." class="flex-1 p-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
                <button @click="runTimer({ action: 'flash_cue', flash_cue_text: customCue }, 'Cue terkirim')" class="px-3 py-2 rounded-xl bg-[#661190] text-white font-bold">Kirim Cue</button>
                <button v-if="eventStore.timer.flash_cue_text" @click="runTimer({ action: 'flash_cue', flash_cue_text: '' }, 'Cue dibersihkan')" class="px-2.5 py-2 rounded-xl bg-rose-100 text-rose-700 font-bold">Hapus</button>
              </div>
            </div>
          </div>
        </div>

        <!-- RIGHT: Mode Switcher (Layar Acara 1-9 vs Deck PPT Impor) -->
        <div class="lg:col-span-7 space-y-4">
          <div class="bg-white rounded-2xl border border-[#DCDFF2] p-2 grid grid-cols-2 gap-2">
            <button
              @click="operatorSection = 'stage'"
              class="py-2.5 px-4 rounded-xl font-extrabold flex items-center justify-center gap-2 transition-all"
              :class="operatorSection === 'stage' ? 'elok-purple-grad text-white shadow-sm' : 'bg-[#F4F2FA] text-[#6B5B7B]'"
            >
              <PhMonitorPlay :size="16" weight="duotone" /> Layar Acara Utama (1–9)
            </button>
            <button
              @click="operatorSection = 'ppt'"
              class="py-2.5 px-4 rounded-xl font-extrabold flex items-center justify-center gap-2 transition-all"
              :class="operatorSection === 'ppt' ? 'elok-purple-grad text-white shadow-sm' : 'bg-[#F4F2FA] text-[#6B5B7B]'"
            >
              <PhFilePpt :size="16" weight="duotone" /> Deck Presentasi PPT ({{ adminStore.pptDecks.length }})
            </button>
          </div>

          <!-- SECTION A: BUILT-IN STAGE DECK (1-9) -->
          <template v-if="operatorSection === 'stage'">
          <!-- Deck Grid -->
          <div class="bg-white rounded-2xl border border-[#DCDFF2] p-5 space-y-3">
            <h2 class="text-sm font-extrabold">Pilih Layar Utama (Klik atau Tekan Angka 1–9)</h2>
            <div class="grid grid-cols-2 sm:grid-cols-3 gap-2.5">
              <button
                v-for="m in DECK_MODES"
                :key="m.id"
                @click="switchMode(m.id)"
                class="p-3 rounded-2xl border text-left transition-all relative"
                :class="stageMode === m.id ? 'elok-purple-grad text-white border-transparent shadow-md' : 'bg-[#F4F2FA] border-[#DCDFF2] hover:border-[#911CCB]'"
              >
                <span
                  class="inline-block px-1.5 py-0.5 rounded text-[10px] font-black mb-1"
                  :class="stageMode === m.id ? 'bg-white/20 text-white' : 'bg-white text-[#661190] border border-[#DCDFF2]'"
                >
                  {{ m.num }}
                </span>
                <div class="font-extrabold text-sm">{{ m.title }}</div>
                <div class="text-[11px] mt-0.5" :class="stageMode === m.id ? 'text-[#E9D5FF]' : 'text-[#6B5B7B]'">{{ m.desc }}</div>
              </button>
            </div>

            <!-- Launching Cue -->
            <div class="p-4 rounded-2xl elok-deep-grad text-white space-y-2.5">
              <div class="font-extrabold text-[#FDE68A] flex items-center gap-1.5">
                <PhSparkle :size="16" weight="duotone" /> Grand Launching Countdown (13.00 WIB)
              </div>
              <div class="grid grid-cols-4 gap-2">
                <button
                  @click="switchMode('LAUNCHING', 3)"
                  class="py-2.5 rounded-xl font-extrabold"
                  :class="stageMode === 'LAUNCHING' && launchStep === 3 ? 'bg-white text-[#2B0942] ring-2 ring-[#F5CB5C]' : 'bg-white/15 hover:bg-white/25'"
                >
                  Hitungan 3
                </button>
                <button
                  @click="switchMode('LAUNCHING', 2)"
                  class="py-2.5 rounded-xl font-extrabold"
                  :class="stageMode === 'LAUNCHING' && launchStep === 2 ? 'bg-white text-[#2B0942] ring-2 ring-[#F5CB5C]' : 'bg-white/15 hover:bg-white/25'"
                >
                  Hitungan 2
                </button>
                <button
                  @click="switchMode('LAUNCHING', 1)"
                  class="py-2.5 rounded-xl font-extrabold"
                  :class="stageMode === 'LAUNCHING' && launchStep === 1 ? 'bg-white text-[#2B0942] ring-2 ring-[#F5CB5C]' : 'bg-white/15 hover:bg-white/25'"
                >
                  Hitungan 1
                </button>
                <button
                  @click="switchMode('LAUNCHING', 0)"
                  class="py-2.5 rounded-xl bg-[#F5CB5C] text-[#2B0942] font-extrabold"
                  :class="stageMode === 'LAUNCHING' && launchStep === 0 ? 'ring-2 ring-white' : ''"
                >
                  REVEAL!
                </button>
              </div>
            </div>
          </div>

          <!-- Quick Quiz + Custom Slide in 2 Columns -->
          <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
            <!-- Quick Quiz Trigger -->
            <div class="bg-white rounded-2xl border border-[#DCDFF2] p-4 space-y-2.5">
              <div class="flex items-center justify-between">
                <h2 class="text-sm font-extrabold">Kendali Cepat Quiz</h2>
                <button @click="switchMode('QUIZ_LIVE')" class="px-2.5 py-1 rounded-lg bg-[#F3E8FF] text-[#661190] font-bold">
                  Tampil Quiz
                </button>
              </div>
              <div class="p-2.5 rounded-xl bg-[#F4F2FA] flex items-center justify-between">
                <span class="font-bold text-[#661190]">{{ quizLiveState?.state.status || 'IDLE' }}</span>
                <span class="text-[#6B5B7B]">{{ quizLiveState?.total_answers || 0 }} Jawaban</span>
              </div>
              <div class="space-y-1.5 max-h-44 overflow-y-auto">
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
              <button @click="runQuiz('show_leaderboard', 0, 'Klasemen ditampilkan')" class="w-full py-2 rounded-xl bg-[#F5CB5C] text-[#2B0942] font-extrabold">
                Tampil Klasemen Quiz
              </button>
            </div>

            <!-- Custom Night Slides & Presets -->
            <div class="bg-white rounded-2xl border border-[#DCDFF2] p-4 space-y-2.5">
              <h2 class="text-sm font-extrabold">Slide Kustom &amp; Acara Malam</h2>
              <div class="flex flex-wrap gap-1">
                <button @click="sendCustomSlide('COFFEE BREAK', 'Coffee Break & Ramah Tamah', 'Silakan nikmati hidangan di area coffee break')" class="px-2 py-1 rounded-lg bg-[#F4F2FA] text-[#661190] font-bold">Coffee Break</button>
                <button @click="sendCustomSlide('WISUDA LDP BATCH 1', 'Prosesi Wisuda & Penyerahan Sertifikat', 'Leadership Development Program · Annual Meeting Elok 2027')" class="px-2 py-1 rounded-lg bg-[#F4F2FA] text-[#661190] font-bold">Wisuda LDP</button>
                <button @click="sendCustomSlide('AWARDING NIGHT', 'Penghargaan Insan Terbaik Elok', 'Apresiasi Kontribusi & Karya Berdampak 2026')" class="px-2 py-1 rounded-lg bg-[#F4F2FA] text-[#661190] font-bold">Awarding</button>
                <button @click="sendCustomSlide('PEMBAGIAN KAMAR 17.00', 'Pengumuman Pasangan & Kunci Kamar', 'Cek nomor kamar Anda di ElokHub sekarang!')" class="px-2 py-1 rounded-lg bg-[#F4F2FA] text-[#661190] font-bold">Info Kamar</button>
                <button @click="sendCustomSlide('FREE-Q-ME TIME', 'Minggu Pagi · Free-Q-Me Time', 'Waktu santai hingga check-out pukul 12.00 WIB')" class="px-2 py-1 rounded-lg bg-[#F4F2FA] text-[#661190] font-bold">Free-Q-Me</button>
              </div>
              <input v-model="customBadge" placeholder="Label Atas" class="w-full p-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2] font-bold" />
              <input v-model="customTitle" placeholder="Judul Slide" class="w-full p-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2] font-bold" />
              <input v-model="customSubtitle" placeholder="Subjudul" class="w-full p-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]" />
              <button @click="sendCustomSlide()" class="w-full py-2.5 rounded-xl elok-purple-grad text-white font-bold">
                Tayangkan Slide Kustom
              </button>
            </div>
          </div>

          <!-- Quick List Rundown Click-to-Jump -->
          <div class="bg-white rounded-2xl border border-[#DCDFF2] p-4 space-y-2.5">
            <h2 class="text-sm font-extrabold">Loncat Langsung ke Sesi Rundown (Klik untuk Muat ke /stage)</h2>
            <div class="grid grid-cols-1 sm:grid-cols-2 gap-2 max-h-60 overflow-y-auto pr-1">
              <button
                v-for="r in adminStore.rundown"
                :key="r.id"
                @click="activateRundownSession(r, true)"
                class="p-2.5 rounded-xl border text-left transition-all flex items-center justify-between gap-2"
                :class="r.is_active ? 'bg-[#F3E8FF] border-[#911CCB]' : 'border-[#DCDFF2] hover:border-[#911CCB]'"
              >
                <div class="min-w-0">
                  <div class="font-bold truncate">{{ r.start_time }} · {{ r.title }}</div>
                  <div class="text-[10px] text-[#6B5B7B]">{{ r.duration_mins }} mnt · {{ r.pic_label }}</div>
                </div>
                <span class="px-2 py-0.5 rounded bg-white border border-[#DCDFF2] text-[10px] font-bold text-[#661190] shrink-0">
                  {{ r.is_active ? 'AKTIF' : 'Muat' }}
                </span>
              </button>
            </div>
          </div>
          </template>

          <!-- SECTION B: IMPORT PPT (.pptx) & LIVE SLIDE DECK CONTROLLER -->
          <template v-else>
            <!-- Import Form -->
            <div class="bg-white rounded-2xl border border-[#DCDFF2] p-5 space-y-3">
              <div class="flex flex-wrap items-center justify-between gap-2">
                <div>
                  <h2 class="text-sm font-extrabold flex items-center gap-1.5">
                    <PhUploadSimple :size="17" weight="duotone" class="text-[#911CCB]" />
                    Import File PowerPoint (.pptx) ke Layar Live
                  </h2>
                  <p class="text-[#6B5B7B] mt-0.5">
                    Jumlah &amp; isi slide otomatis mengikuti file PPT Anda (judul, poin, gambar, dan catatan pembicara) dan langsung siap dikendalikan di website ini.
                  </p>
                </div>
              </div>

              <div class="grid grid-cols-1 sm:grid-cols-12 gap-2.5 items-center">
                <input
                  type="file"
                  accept=".pptx"
                  @change="(e: any) => (pptFile = e.target.files?.[0] || null)"
                  class="sm:col-span-5 p-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2] font-semibold"
                />
                <input
                  v-model="pptTitle"
                  placeholder="Nama deck (opsional, mis. Annual Meeting 2027)"
                  class="sm:col-span-4 p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]"
                />
                <button
                  @click="handleImportPPT"
                  :disabled="importingPPT"
                  class="sm:col-span-3 py-2.5 px-3 rounded-xl elok-purple-grad text-white font-bold flex items-center justify-center gap-1.5 disabled:opacity-60"
                >
                  <PhUploadSimple :size="15" weight="bold" />
                  {{ importingPPT ? 'Mengimpor...' : 'Import PPT' }}
                </button>
              </div>
            </div>

            <!-- Imported Decks List -->
            <div class="bg-white rounded-2xl border border-[#DCDFF2] p-5 space-y-4">
              <div class="flex flex-wrap items-center justify-between gap-2">
                <h2 class="text-sm font-extrabold">Deck PPT Tersimpan ({{ adminStore.pptDecks.length }})</h2>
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
                <div class="font-bold text-[#2B0942]">Belum ada file PPT yang diimpor</div>
                <div>Pilih file <code class="font-bold text-[#661190]">.pptx</code> di atas untuk mengubah seluruh slidenya menjadi kendali live.</div>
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
                      <PhFilePpt :size="16" weight="duotone" class="text-[#661190]" />
                      <span>{{ d.title }}</span>
                      <span class="px-1.5 py-0.5 rounded bg-white text-[10px] text-[#661190] border border-[#DCDFF2]">
                        {{ d.slide_count }} Slide
                      </span>
                    </button>
                    <button @click="removePPTDeck(d.id)" class="px-2 py-2 text-rose-600 hover:bg-rose-50" title="Hapus Deck PPT">
                      <PhTrash :size="14" weight="duotone" />
                    </button>
                  </div>
                </div>

                <!-- Ordered Slide Cards Grid (1 .. N) -->
                <div class="grid grid-cols-1 sm:grid-cols-2 gap-2.5 max-h-[540px] overflow-y-auto pr-1">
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
                      <div class="min-w-0">
                        <div class="flex items-center gap-1.5 mb-1">
                          <span
                            class="px-1.5 py-0.5 rounded text-[10px] font-black"
                            :class="stageMode === 'PPT_SLIDE' && activePPTSlideNum === s.slide_number ? 'bg-white/20 text-white' : 'bg-white text-[#661190] border border-[#DCDFF2]'"
                          >
                            Slide {{ s.slide_number }}
                          </span>
                          <span v-if="s.image_url" class="text-[10px] font-bold opacity-80">· Ada Gambar</span>
                        </div>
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
          </template>
        </div>
      </div>
    </div>

    <!-- Modal Edit Slide PPT -->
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
