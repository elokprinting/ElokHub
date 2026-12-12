<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useEventStore } from '../../stores/event'
import { apiRequest } from '../../api/client'
import type { QuizPayload } from '../../types/elok'
import {
  PhArrowsOut,
  PhSparkle,
  PhTimer,
  PhWarningCircle,
  PhTrophy,
  PhAperture,
  PhUsersThree,
  PhCalendarStar,
} from '@phosphor-icons/vue'

const eventStore = useEventStore()
const nowMs = ref(Date.now())
const stageStats = ref({ total_pax: 36, morning_count: 0, night_count: 0 })
const wallData = ref<{ photos: any[]; resolutions: any[] }>({ photos: [], resolutions: [] })
const quizData = ref<QuizPayload | null>(null)
const resIdx = ref(0)

let tickTimer: number | null = null
let rotTimer: number | null = null
let syncTimer: number | null = null

const stage = computed(() => eventStore.stage)
const timer = computed(() => eventStore.timer)

const remSec = computed(() => {
  if (timer.value.status === 'RUNNING' && timer.value.ends_at_unix_ms > 0) {
    return Math.max(0, Math.ceil((timer.value.ends_at_unix_ms - nowMs.value) / 1000))
  }
  return Math.max(0, timer.value.remaining_sec || 0)
})

const formattedTime = computed(() => {
  const m = Math.floor(remSec.value / 60)
  const s = remSec.value % 60
  return `${String(m).padStart(2, '0')}:${String(s).padStart(2, '0')}`
})

const timerProgressPct = computed(() => {
  const total = timer.value.duration_sec || 1
  return Math.min(100, Math.max(0, (remSec.value / total) * 100))
})

const day1Items = computed(() =>
  (eventStore.info?.rundown || []).filter((r) => r.day_label.includes('Sabtu')).slice(0, 10)
)
const day1Left = computed(() => day1Items.value.slice(0, 5))
const day1Right = computed(() => day1Items.value.slice(5, 10))

const day2Items = computed(() =>
  (eventStore.info?.rundown || []).filter((r) => r.day_label.includes('Minggu'))
)

const activeRundown = computed(() => eventStore.activeRundownItem)
const nextRundown = computed(() => {
  const list = eventStore.info?.rundown || []
  if (!list.length) return null
  const idx = list.findIndex((r) => r.is_active)
  if (idx >= 0 && idx + 1 < list.length) return list[idx + 1]
  return list[0]
})

async function refreshStageExtra(includeInfo = false) {
  try {
    const reqs: Promise<any>[] = [
      apiRequest<any>('/api/public/stage'),
      apiRequest<{ photos: any[]; resolutions: any[] }>('/api/public/wall'),
      apiRequest<QuizPayload>('/api/public/quiz/state'),
    ]
    if (includeInfo) {
      reqs.push(eventStore.fetchEventInfo())
    }
    const [stRes, wRes, qRes] = await Promise.all(reqs)
    stageStats.value = {
      total_pax: stRes.data.total_pax,
      morning_count: stRes.data.morning_count,
      night_count: stRes.data.night_count,
    }
    if (stRes.data.stage) eventStore.stage = stRes.data.stage
    if (stRes.data.timer) eventStore.timer = stRes.data.timer
    wallData.value = wRes.data
    quizData.value = qRes.data
  } catch {
    // keep current frame on transient network hiccup
  }
}

function toggleFullscreen() {
  if (!document.fullscreenElement) {
    document.documentElement.requestFullscreen?.()
  } else {
    document.exitFullscreen?.()
  }
}

onMounted(async () => {
  await eventStore.fetchEventInfo()
  await refreshStageExtra()
  eventStore.connectSSE({
    onStageUpdated: () => refreshStageExtra(true),
    onSettingsUpdated: () => refreshStageExtra(true),
    onAttendanceUpdated: () => refreshStageExtra(),
    onWallUpdated: () => refreshStageExtra(),
    onQuizUpdated: () => refreshStageExtra(),
    onTimerUpdated: () => refreshStageExtra(true),
  })
  tickTimer = window.setInterval(() => {
    nowMs.value = Date.now()
  }, 250)
  rotTimer = window.setInterval(() => {
    if (wallData.value.resolutions.length > 0) {
      resIdx.value = (resIdx.value + 1) % wallData.value.resolutions.length
    }
  }, 6000)
  syncTimer = window.setInterval(() => {
    refreshStageExtra(true)
  }, 2500)
})

onUnmounted(() => {
  if (tickTimer) clearInterval(tickTimer)
  if (rotTimer) clearInterval(rotTimer)
  if (syncTimer) clearInterval(syncTimer)
})
</script>

<template>
  <div
    class="min-h-screen w-full relative overflow-hidden text-white select-none flex flex-col justify-between p-6 md:p-10"
    style="background: radial-gradient(circle at 18% 22%, #4A1985 0%, #192260 45%, #070A24 100%)"
  >
    <!-- Official Gold Frame & Diamond Corners -->
    <div class="pointer-events-none fixed inset-3 rounded-2xl border-2 border-[#F5CB5C]/80"></div>
    <div class="pointer-events-none fixed inset-5 rounded-xl border border-[#B6C0EA]/35"></div>
    <div class="pointer-events-none fixed top-2 left-2 w-4 h-4 rotate-45 bg-[#F5CB5C] border border-[#FFF1B8]"></div>
    <div class="pointer-events-none fixed top-2 right-2 w-4 h-4 rotate-45 bg-[#F5CB5C] border border-[#FFF1B8]"></div>
    <div class="pointer-events-none fixed bottom-2 left-2 w-4 h-4 rotate-45 bg-[#F5CB5C] border border-[#FFF1B8]"></div>
    <div class="pointer-events-none fixed bottom-2 right-2 w-4 h-4 rotate-45 bg-[#F5CB5C] border border-[#FFF1B8]"></div>

    <!-- Hover Fullscreen Trigger -->
    <button
      @click="toggleFullscreen"
      class="fixed top-6 right-7 z-30 p-2 rounded-xl bg-white/10 hover:bg-white/20 text-[#FDE68A] opacity-40 hover:opacity-100 transition-opacity"
      title="Layar Penuh (Fullscreen)"
    >
      <PhArrowsOut :size="18" weight="bold" />
    </button>

    <!-- Header Chrome -->
    <header class="relative z-10 flex items-center justify-between px-4 pt-1">
      <div class="flex items-center gap-3">
        <div class="w-9 h-9 rounded-xl bg-white/15 border border-[#F5CB5C]/40 flex items-center justify-center text-[#FDE68A] font-extrabold text-sm">
          E
        </div>
        <div>
          <div class="text-xs font-extrabold tracking-widest uppercase text-[#FDE68A]">
            ELOK CREATIVE INDONESIA  ·  ELOK PRINTING
          </div>
          <div class="text-xs text-[#B6C0EA]">
            {{ eventStore.info?.event_dates }} · {{ eventStore.info?.venue_name }}
          </div>
        </div>
      </div>

      <div class="px-4 py-1.5 rounded-xl bg-[#090D30]/80 border border-[#F5CB5C]/70 text-xs font-extrabold tracking-widest uppercase text-[#F5CB5C] mr-10">
        {{ stage.mode.replace('_', ' ') }}
      </div>
    </header>

    <!-- Dynamic Slide Body with Smooth Morph Transition -->
    <main class="relative z-10 flex-1 flex items-center justify-center px-4 py-6">
      <Transition name="stage-morph" mode="out-in">
        <!-- 1. WELCOME COVER -->
        <section v-if="stage.mode === 'WELCOME'" key="welcome" class="text-center max-w-4xl space-y-6">
          <div class="text-sm font-bold tracking-[0.28em] uppercase text-[#FFF1B8]">
            SELAMAT DATANG · ANNUAL MEETING 2027
          </div>
          <div class="space-y-1">
            <div class="text-xl font-extrabold tracking-[0.35em] text-[#B6C0EA]">ELOK 2027</div>
            <h1 class="text-6xl md:text-8xl font-black tracking-tight bg-gradient-to-b from-[#FFF6C6] via-[#F5CB5C] to-[#C48E2A] bg-clip-text text-transparent drop-shadow">
              XPANSION
            </h1>
          </div>
          <div class="flex items-center justify-center gap-4 max-w-md mx-auto">
            <div class="h-px flex-1 bg-gradient-to-r from-transparent to-[#F5CB5C]"></div>
            <div class="w-3 h-3 rotate-45 bg-[#F5CB5C]"></div>
            <div class="h-px flex-1 bg-gradient-to-l from-transparent to-[#F5CB5C]"></div>
          </div>
          <p class="text-xl text-[#E8EEFF] font-medium">
            Grand Launching · Company Vision · Strategic Direction
          </p>
          <div class="inline-flex flex-wrap items-center justify-center gap-4 px-6 py-4 rounded-2xl bg-[#090D30]/80 border border-[#F5CB5C]/70 shadow-xl">
            <div class="text-left pr-4 border-r border-white/15">
              <div class="text-[11px] uppercase tracking-widest text-[#B6C0EA]">Presensi 07.30 · Pembukaan</div>
              <div class="text-2xl font-extrabold text-[#F5CB5C]">08.10 WIB</div>
            </div>
            <div class="text-left flex items-center gap-2.5">
              <PhUsersThree :size="26" weight="duotone" class="text-[#FDE68A]" />
              <div>
                <div class="text-[11px] uppercase tracking-widest text-[#B6C0EA]">Kehadiran Live</div>
                <div class="text-lg font-extrabold text-white">
                  {{ eventStore.info?.active_checkin_session === 'NIGHT' ? stageStats.night_count : stageStats.morning_count }} / {{ stageStats.total_pax }} Hadir
                </div>
              </div>
            </div>
          </div>
        </section>

        <!-- 2. RUNDOWN HARI PERTAMA -->
        <section v-else-if="stage.mode === 'RUNDOWN_DAY1'" key="rd1" class="w-full max-w-6xl space-y-6">
          <div class="text-center">
            <h1 class="text-4xl md:text-5xl font-extrabold bg-gradient-to-b from-[#FFF6C6] via-[#F5CB5C] to-[#C48E2A] bg-clip-text text-transparent">
              Rundown Hari Pertama
            </h1>
            <p class="text-sm text-[#B6C0EA] mt-1">Sabtu, 2 Januari 2027 · {{ eventStore.info?.venue_name }}</p>
          </div>
          <div class="grid grid-cols-1 md:grid-cols-2 gap-5">
            <div v-for="(col, ci) in [day1Left, day1Right]" :key="ci" class="space-y-3">
              <div
                v-for="it in col"
                :key="it.id"
                class="p-4 rounded-2xl border transition-all flex items-center gap-4"
                :class="it.is_active ? 'bg-[#1D276A]/90 border-[#F5CB5C] shadow-lg' : 'bg-[#090D30]/55 border-white/10'"
              >
                <span class="text-base font-extrabold text-[#F5CB5C] w-16 shrink-0">{{ it.start_time }}</span>
                <div class="min-w-0">
                  <div class="text-base font-bold text-white truncate">{{ it.public_title || it.title }}</div>
                  <div class="text-xs text-[#B6C0EA] truncate">{{ it.pic_label }}</div>
                </div>
              </div>
            </div>
          </div>
        </section>

        <!-- 3. RUNDOWN HARI KEDUA -->
        <section v-else-if="stage.mode === 'RUNDOWN_DAY2'" key="rd2" class="w-full max-w-4xl space-y-6">
          <div class="text-center">
            <h1 class="text-4xl md:text-5xl font-extrabold bg-gradient-to-b from-[#FFF6C6] via-[#F5CB5C] to-[#C48E2A] bg-clip-text text-transparent">
              Rundown Hari Kedua
            </h1>
            <p class="text-sm text-[#B6C0EA] mt-1">Minggu, 3 Januari 2027 · {{ eventStore.info?.venue_name }}</p>
          </div>
          <div class="space-y-4">
            <div
              v-for="it in day2Items"
              :key="it.id"
              class="p-6 rounded-2xl bg-[#192260]/85 border border-[#F5CB5C]/80 flex items-center gap-6 shadow-xl"
            >
              <span class="text-lg font-extrabold text-[#F5CB5C] w-32 shrink-0">{{ it.start_time }}</span>
              <div>
                <div class="text-xl font-bold text-white">{{ it.public_title || it.title }}</div>
                <div class="text-sm text-[#B6C0EA] mt-0.5">{{ it.pic_label }} · {{ it.dress_code }}</div>
              </div>
            </div>
          </div>
        </section>

        <!-- 4. LIVE AGENDA + INTEGRATED TIMER (REPLACES SLIDE 9-10 PPT) -->
        <section v-else-if="stage.mode === 'LIVE_AGENDA'" key="live_agenda" class="w-full max-w-6xl grid grid-cols-1 lg:grid-cols-12 gap-6 items-stretch">
          <!-- Left Hero Card: SEKARANG + LIVE TIMER -->
          <div class="lg:col-span-8 p-8 rounded-3xl bg-[#0E1442]/90 border-2 border-[#F5CB5C]/85 shadow-2xl flex flex-col justify-between space-y-6">
            <div class="flex items-center justify-between">
              <div class="flex items-center gap-2.5 text-sm font-extrabold tracking-widest text-[#FFF1B8]">
                <span class="w-3.5 h-3.5 rounded-full bg-[#FB4E6B] animate-pulse"></span>
                SEKARANG
              </div>
              <div class="px-4 py-1.5 rounded-xl bg-[#192260] border border-[#F5CB5C]/60 text-sm font-bold text-[#FDE68A]">
                {{ activeRundown ? `${activeRundown.start_time} – ${activeRundown.end_time} WIB` : 'LIVE SESSION' }}
              </div>
            </div>

            <div class="space-y-3">
              <h1 class="text-3xl md:text-5xl font-extrabold leading-tight bg-gradient-to-b from-[#FFF6C6] via-[#F5CB5C] to-[#C48E2A] bg-clip-text text-transparent">
                {{ timer.session_title || activeRundown?.public_title || activeRundown?.title }}
              </h1>
              <div class="h-0.5 w-44 bg-gradient-to-r from-[#F5CB5C] to-transparent"></div>
              <p class="text-lg text-[#E8EEFF] font-semibold">
                {{ timer.pic_label || activeRundown?.pic_label }}
              </p>
            </div>

            <!-- Integrated Live Countdown Bar -->
            <div class="p-5 rounded-2xl bg-[#070A24]/90 border border-[#6D79B8]/40 space-y-3">
              <div class="flex items-center justify-between">
                <span class="text-xs font-bold tracking-widest uppercase text-[#B6C0EA] flex items-center gap-1.5">
                  <PhTimer :size="16" weight="duotone" class="text-[#F5CB5C]" /> Sisa Waktu Sesi
                </span>
                <span
                  class="text-4xl font-black tabular-nums"
                  :class="remSec === 0 ? 'text-rose-400 animate-pulse' : remSec <= 300 ? 'text-[#F5CB5C]' : 'text-white'"
                >
                  {{ formattedTime }}
                </span>
              </div>
              <div class="h-3 rounded-full bg-white/10 overflow-hidden">
                <div
                  class="h-full rounded-full transition-all duration-300"
                  :class="remSec <= 300 ? 'bg-[#F5CB5C]' : 'bg-gradient-to-r from-[#38BDF8] via-[#F5CB5C] to-[#FB4E6B]'"
                  :style="{ width: `${timerProgressPct}%` }"
                ></div>
              </div>
              <div
                v-if="timer.flash_cue_text"
                class="p-2.5 rounded-xl bg-[#FB4E6B] text-white text-sm font-extrabold flex items-center gap-2"
              >
                <PhWarningCircle :size="18" weight="duotone" />
                {{ timer.flash_cue_text }}
              </div>
            </div>
          </div>

          <!-- Right Card: BERIKUTNYA -->
          <div class="lg:col-span-4 p-7 rounded-3xl bg-[#141B50]/85 border border-[#F5CB5C]/65 flex flex-col justify-between space-y-6">
            <div class="space-y-4">
              <div class="text-xs font-extrabold tracking-widest uppercase text-[#67E8F9] flex items-center gap-1.5">
                <PhCalendarStar :size="16" weight="duotone" /> BERIKUTNYA
              </div>
              <h2 class="text-2xl font-extrabold text-white leading-snug">
                {{ nextRundown?.public_title || nextRundown?.title || 'Sesi Selanjutnya' }}
              </h2>
              <div class="h-0.5 w-24 bg-[#F5CB5C]"></div>
              <p class="text-sm text-[#B6C0EA]">{{ nextRundown?.pic_label }}</p>
            </div>
            <div class="text-lg font-extrabold text-[#F5CB5C]">
              {{ nextRundown ? `${nextRundown.start_time} – ${nextRundown.end_time} WIB` : '' }}
            </div>
          </div>
        </section>

        <!-- 5. GRAND LAUNCHING 3 - 2 - 1 - REVEAL -->
        <section v-else-if="stage.mode === 'LAUNCHING'" :key="`launch-${stage.launch_step}`" class="text-center space-y-6 max-w-4xl">
          <div class="text-sm font-bold tracking-[0.28em] uppercase text-[#FFF1B8]">
            GRAND LAUNCHING · ELOK 2027 XPANSION
          </div>
          <div v-if="stage.launch_step > 0" class="flex flex-col items-center space-y-5">
            <div class="w-56 h-56 rounded-full border-4 border-[#F5CB5C] bg-[#0E1442]/85 flex items-center justify-center shadow-[0_0_80px_rgba(245,203,92,0.35)]">
              <span class="text-8xl font-black text-[#F5CB5C]">{{ stage.launch_step }}</span>
            </div>
            <div class="text-xl font-bold tracking-widest text-[#E8EEFF]">SEBENTAR LAGI · DENGAN BANGGA MELUNCURKAN</div>
          </div>
          <div v-else class="space-y-5">
            <div class="text-2xl font-extrabold tracking-[0.25em] text-[#67E8F9]">DENGAN BANGGA MELUNCURKAN</div>
            <h1 class="text-6xl md:text-8xl font-black bg-gradient-to-b from-[#FFF6C6] via-[#F5CB5C] to-[#C48E2A] bg-clip-text text-transparent">
              ELOK 2027 XPANSION
            </h1>
            <p class="text-2xl text-[#E8EEFF] font-semibold">
              Grand Launching · Company Vision · Strategic Direction
            </p>
          </div>
        </section>

        <!-- 6. TIMER FOCUS -->
        <section v-else-if="stage.mode === 'TIMER_FOCUS'" key="timer" class="text-center w-full max-w-4xl space-y-6">
          <div class="space-y-2">
            <h1 class="text-3xl md:text-4xl font-extrabold text-[#FDE68A]">{{ timer.session_title }}</h1>
            <p class="text-lg text-[#B6C0EA]">{{ timer.pic_label }}</p>
          </div>
          <div
            class="text-[120px] md:text-[180px] font-black leading-none tabular-nums"
            :class="remSec === 0 ? 'text-rose-400 animate-pulse' : remSec <= 300 ? 'text-[#F5CB5C]' : 'text-white'"
          >
            {{ formattedTime }}
          </div>
          <div class="max-w-3xl mx-auto h-5 rounded-full bg-white/15 overflow-hidden p-1">
            <div
              class="h-full rounded-full transition-all duration-300"
              :class="remSec <= 300 ? 'bg-[#F5CB5C]' : 'bg-[#AF6CDA]'"
              :style="{ width: `${timerProgressPct}%` }"
            ></div>
          </div>
          <div
            v-if="timer.flash_cue_text"
            class="max-w-2xl mx-auto p-4 rounded-2xl bg-[#FB4E6B] text-white text-2xl font-extrabold flex items-center justify-center gap-3 shadow-xl animate-bounce"
          >
            <PhWarningCircle :size="30" weight="duotone" />
            {{ timer.flash_cue_text }}
          </div>
        </section>

        <!-- 7. PHOTO WALL -->
        <section v-else-if="stage.mode === 'PHOTO_WALL'" key="wall" class="w-full max-w-6xl space-y-5">
          <div class="flex items-center justify-between">
            <h1 class="text-3xl font-extrabold text-[#FDE68A] flex items-center gap-2.5">
              <PhAperture :size="30" weight="duotone" /> Dinding Momen Instan &amp; Resolusi 2027
            </h1>
            <span class="text-sm font-bold text-[#B6C0EA]">{{ wallData.photos.length }} Foto</span>
          </div>
          <div v-if="wallData.photos.length === 0" class="p-10 rounded-3xl bg-[#090D30]/70 border border-[#F5CB5C]/40 text-center space-y-2">
            <PhAperture :size="48" weight="duotone" class="mx-auto text-[#F5CB5C]" />
            <div class="text-xl font-extrabold text-[#FDE68A]">Belum Ada Foto di Dinding Momen</div>
            <p class="text-sm text-[#E8EEFF]">Peserta dapat mengirim foto langsung lewat tab Instan, atau Panitia dapat mengunggah lewat menu Materi &amp; Galeri.</p>
          </div>
          <div v-else class="grid grid-cols-2 md:grid-cols-4 gap-4">
            <div v-for="ph in wallData.photos.slice(0, 8)" :key="ph.id" class="p-2 rounded-2xl bg-white/10 border border-white/15">
              <img :src="ph.url" class="w-full aspect-square object-cover rounded-xl" />
              <div class="pt-2 text-xs font-bold text-[#FDE68A] truncate">{{ ph.uploader_name }}</div>
              <div v-if="ph.caption" class="text-xs text-white/85 truncate">{{ ph.caption }}</div>
            </div>
          </div>
          <div v-if="wallData.resolutions.length" class="p-4 rounded-2xl bg-[#090D30]/80 border border-[#F5CB5C]/60 flex items-center gap-3">
            <PhSparkle :size="24" weight="duotone" class="text-[#FDE68A] shrink-0" />
            <div class="min-w-0">
              <div class="text-xs font-bold text-[#FDE68A]">
                Resolusi 2027 — {{ wallData.resolutions[resIdx]?.full_name }} ({{ wallData.resolutions[resIdx]?.division }})
              </div>
              <p class="text-base font-bold truncate">"{{ wallData.resolutions[resIdx]?.content }}"</p>
            </div>
          </div>
        </section>

        <!-- 8. QUIZ LIVE -->
        <section v-else-if="stage.mode === 'QUIZ_LIVE'" key="quiz" class="w-full max-w-4xl space-y-6">
          <div v-if="quizData?.state.status === 'IDLE'" class="text-center space-y-3">
            <PhTrophy :size="56" weight="duotone" class="mx-auto text-[#F5CB5C]" />
            <h1 class="text-4xl font-extrabold text-[#FDE68A]">Games &amp; Quiz Recall Elok 2027</h1>
            <p class="text-xl text-[#E8EEFF]">Silakan buka tab Quiz di HP Anda untuk bersiap menjawab!</p>
          </div>
          <div
            v-else-if="(quizData?.state.status === 'QUESTION_OPEN' || quizData?.state.status === 'ANSWER_REVEALED') && quizData?.active_question"
            class="space-y-6"
          >
            <div class="text-center text-sm font-bold text-[#FDE68A]">
              {{ quizData.total_answers }} Jawaban Masuk
            </div>
            <h1 class="text-3xl md:text-4xl font-extrabold text-center leading-snug">
              {{ quizData.active_question.question_text }}
            </h1>
            <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
              <div
                v-for="opt in (['A', 'B', 'C', 'D'] as const)"
                :key="opt"
                class="p-5 rounded-2xl border-2 text-lg font-bold flex items-center justify-between"
                :class="
                  quizData.state.status === 'ANSWER_REVEALED' && quizData.active_question.correct_option === opt
                    ? 'bg-emerald-500/30 border-emerald-300 text-white'
                    : 'bg-white/10 border-white/25'
                "
              >
                <span>
                  <strong class="text-[#FDE68A] mr-2">{{ opt }}.</strong>
                  {{ quizData.active_question[`option_${opt.toLowerCase()}` as 'option_a' | 'option_b' | 'option_c' | 'option_d'] }}
                </span>
                <span v-if="quizData.state.status === 'ANSWER_REVEALED'" class="text-sm text-[#FDE68A]">
                  {{ quizData.option_counts[opt] || 0 }}
                </span>
              </div>
            </div>
          </div>
          <div v-else-if="quizData?.state.status === 'LEADERBOARD'" class="space-y-4">
            <h1 class="text-3xl font-extrabold text-center text-[#FDE68A]">KLASEMEN QUIZ RECALL</h1>
            <div
              v-for="row in quizData.leaderboard"
              :key="row.participant_id"
              class="p-4 rounded-2xl bg-white/10 border border-white/20 flex items-center justify-between text-lg font-bold"
            >
              <div class="flex items-center gap-4">
                <span class="w-9 h-9 rounded-xl bg-[#F5CB5C] text-[#2B0942] flex items-center justify-center font-extrabold">
                  {{ row.rank }}
                </span>
                <span>{{ row.full_name }} <span class="text-sm font-normal text-[#B6C0EA]">({{ row.division }})</span></span>
              </div>
              <span class="text-[#FDE68A]">{{ row.total_score }} pts</span>
            </div>
          </div>
        </section>

        <!-- 9. CUSTOM SLIDE (WISUDA / AWARDING / QUOTE / BREAK) -->
        <section v-else key="custom" class="text-center max-w-4xl space-y-6">
          <div class="inline-block px-5 py-2 rounded-full bg-[#090D30]/80 border border-[#F5CB5C]/70 text-sm font-extrabold tracking-widest uppercase text-[#F5CB5C]">
            {{ stage.custom_badge || 'ELOK 2027 XPANSION' }}
          </div>
          <h1 class="text-4xl md:text-6xl font-black leading-tight bg-gradient-to-b from-[#FFF6C6] via-[#F5CB5C] to-[#C48E2A] bg-clip-text text-transparent">
            {{ stage.custom_title }}
          </h1>
          <p class="text-xl md:text-2xl text-[#E8EEFF] leading-relaxed">
            {{ stage.custom_subtitle }}
          </p>
        </section>
      </Transition>
    </main>

    <footer class="relative z-10 text-center text-xs tracking-widest uppercase text-[#FFF1B8]/80 pb-1">
      www.elokprinting.com · @elokprinting · 0811 744 4342
    </footer>
  </div>
</template>

<style scoped>
.stage-morph-enter-active,
.stage-morph-leave-active {
  transition: all 0.45s cubic-bezier(0.22, 1, 0.36, 1);
}
.stage-morph-enter-from {
  opacity: 0;
  transform: translateY(14px) scale(0.98);
}
.stage-morph-leave-to {
  opacity: 0;
  transform: translateY(-14px) scale(0.98);
}
</style>
