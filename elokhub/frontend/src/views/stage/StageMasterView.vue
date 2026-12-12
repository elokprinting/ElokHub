<script setup lang="ts">
import { ref, computed, watch, onMounted, onUnmounted } from 'vue'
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
const sweepKey = ref(0)

let tickTimer: number | null = null
let rotTimer: number | null = null
let syncTimer: number | null = null

const stage = computed(() => eventStore.stage)
const timer = computed(() => eventStore.timer)
const xpansionLetters = ['X', 'P', 'A', 'N', 'S', 'I', 'O', 'N']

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

const stageTransitionKey = computed(() => {
  if (stage.value.mode === 'LAUNCHING') return `LAUNCHING-${stage.value.launch_step}`
  if (stage.value.mode === 'CUSTOM_SLIDE') return `CUSTOM-${stage.value.custom_title}`
  return stage.value.mode
})

watch(stageTransitionKey, () => {
  sweepKey.value++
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
    <!-- Ambient Living Spotlight & Starlight Orbs -->
    <div class="pointer-events-none fixed inset-0 overflow-hidden">
      <div class="ambient-orb-1 absolute -top-28 -left-24 w-[520px] h-[520px] rounded-full bg-[#911CCB]/30 blur-[120px]"></div>
      <div class="ambient-orb-2 absolute -bottom-32 -right-24 w-[560px] h-[560px] rounded-full bg-[#F5CB5C]/15 blur-[135px]"></div>
      <div class="ambient-orb-3 absolute top-1/2 left-1/2 -translate-x-1/2 -translate-y-1/2 w-[660px] h-[380px] rounded-full bg-[#2563EB]/16 blur-[125px]"></div>

      <!-- Twinkling Starlight Diamonds -->
      <span class="star-twinkle absolute top-16 left-[14%] w-2 h-2 rotate-45 bg-[#FFF1B8]/75" style="animation-delay: 0s"></span>
      <span class="star-twinkle absolute top-28 right-[18%] w-2.5 h-2.5 rotate-45 bg-[#F5CB5C]/85" style="animation-delay: 1.4s"></span>
      <span class="star-twinkle absolute bottom-24 left-[22%] w-1.5 h-1.5 rotate-45 bg-white/65" style="animation-delay: 2.6s"></span>
      <span class="star-twinkle absolute bottom-28 right-[26%] w-2 h-2 rotate-45 bg-[#FFF1B8]/75" style="animation-delay: 0.9s"></span>
      <span class="star-twinkle absolute top-1/2 left-[8%] w-2 h-2 rotate-45 bg-[#F5CB5C]/70" style="animation-delay: 1.9s"></span>
      <span class="star-twinkle absolute top-1/3 right-[9%] w-1.5 h-1.5 rotate-45 bg-white/60" style="animation-delay: 3.1s"></span>
    </div>

    <!-- Ceremonial Formal Luma Veil + Masked Gold Light Sweep -->
    <div :key="sweepKey" class="pointer-events-none fixed inset-0 z-20 overflow-hidden">
      <div class="stage-veil-flash"></div>
      <div class="stage-curtain-sweep"></div>
      <div class="stage-curtain-sweep-secondary"></div>
    </div>

    <!-- Official Gold Frame & Shimmering Diamond Corners -->
    <div
      :key="`frame-${sweepKey}`"
      class="frame-breathe pointer-events-none fixed inset-3 rounded-2xl border-2 border-[#F5CB5C]/85"
    ></div>
    <div class="pointer-events-none fixed inset-5 rounded-xl border border-[#B6C0EA]/35"></div>
    <div class="diamond-pulse pointer-events-none fixed top-2 left-2 w-4 h-4 rotate-45 bg-[#F5CB5C] border border-[#FFF1B8]"></div>
    <div class="diamond-pulse pointer-events-none fixed top-2 right-2 w-4 h-4 rotate-45 bg-[#F5CB5C] border border-[#FFF1B8]"></div>
    <div class="diamond-pulse pointer-events-none fixed bottom-2 left-2 w-4 h-4 rotate-45 bg-[#F5CB5C] border border-[#FFF1B8]"></div>
    <div class="diamond-pulse pointer-events-none fixed bottom-2 right-2 w-4 h-4 rotate-45 bg-[#F5CB5C] border border-[#FFF1B8]"></div>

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
        <div class="w-9 h-9 rounded-xl bg-gradient-to-br from-[#F5CB5C]/30 to-white/10 border border-[#F5CB5C]/60 flex items-center justify-center text-[#FDE68A] font-extrabold text-sm shadow-sm">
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

      <Transition name="attr-luxury" mode="out-in">
        <div
          :key="stage.mode"
          class="px-4 py-1.5 rounded-xl bg-[#090D30]/85 border border-[#F5CB5C]/75 text-xs font-extrabold tracking-widest uppercase text-[#F5CB5C] mr-10 shadow-[0_0_24px_rgba(245,203,92,0.22)]"
        >
          {{ stage.mode.replace('_', ' ') }}
        </div>
      </Transition>
    </header>

    <!-- Dynamic Slide Body with Formal Luma Fade, Cross Dissolve & Gold Masking Reveal -->
    <main class="relative z-10 flex-1 flex items-center justify-center px-4 py-6" style="perspective: 1600px">
      <Transition name="stage-grand" mode="out-in">
        <!-- 1. WELCOME COVER -->
        <section v-if="stage.mode === 'WELCOME'" key="welcome" class="text-center max-w-4xl space-y-6">
          <div class="lux-down-tracking text-sm font-bold uppercase text-[#FFF1B8]" style="--d: 420ms">
            SELAMAT DATANG · ANNUAL MEETING 2027
          </div>
          <div class="space-y-2 relative">
            <div class="lux-rise text-xl font-extrabold tracking-[0.35em] text-[#B6C0EA]" style="--d: 620ms">ELOK 2027</div>
            <div class="relative inline-flex items-center justify-center py-2">
              <!-- Expanding Golden Halo & Flare Behind XPANSION -->
              <div
                class="xpansion-halo pointer-events-none absolute -inset-x-10 -inset-y-4 rounded-full blur-2xl"
                style="background: radial-gradient(circle, rgba(245, 203, 92, 0.34), rgba(145, 28, 203, 0.2), transparent 72%)"
              ></div>
              <div class="xpansion-flare pointer-events-none absolute inset-x-0 top-1/2 -translate-y-1/2 h-[2px] bg-gradient-to-r from-transparent via-[#FFF6C6] to-transparent"></div>
              <h1
                aria-label="XPANSION"
                class="relative inline-flex items-center justify-center gap-0.5 sm:gap-1.5 text-6xl md:text-8xl font-black tracking-tight"
                style="perspective: 900px"
              >
                <span
                  v-for="(ch, idx) in xpansionLetters"
                  :key="ch + idx"
                  class="xpansion-char gold-metallic-shimmer inline-block drop-shadow-[0_14px_38px_rgba(245,203,92,0.42)]"
                  :style="{
                    '--ld': `${880 + idx * 130}ms`,
                    '--wd': `${2450 + idx * 170}ms`,
                  }"
                >
                  {{ ch }}
                </span>
              </h1>
            </div>
          </div>
          <div class="flex items-center justify-center gap-4 max-w-md mx-auto">
            <div class="lux-line h-px flex-1 bg-gradient-to-r from-transparent to-[#F5CB5C]" style="--d: 1260ms"></div>
            <div class="lux-zoom w-3.5 h-3.5 rotate-45 bg-[#F5CB5C] shadow-[0_0_18px_rgba(245,203,92,0.95)]" style="--d: 1180ms"></div>
            <div class="lux-line h-px flex-1 bg-gradient-to-l from-transparent to-[#F5CB5C]" style="--d: 1260ms"></div>
          </div>
          <p class="lux-rise text-xl text-[#E8EEFF] font-medium" style="--d: 1480ms">
            Grand Launching · Company Vision · Strategic Direction
          </p>
          <div
            class="lux-rise card-sheen inline-flex flex-wrap items-center justify-center gap-4 px-6 py-4 rounded-2xl bg-[#090D30]/85 border border-[#F5CB5C]/75 shadow-2xl"
            style="--d: 1720ms"
          >
            <div class="text-left pr-4 border-r border-white/15">
              <div class="text-[11px] uppercase tracking-widest text-[#B6C0EA]">Presensi 07.30 · Pembukaan</div>
              <div class="text-2xl font-extrabold text-[#F5CB5C]">08.10 WIB</div>
            </div>
            <div class="text-left flex items-center gap-2.5">
              <PhUsersThree :size="26" weight="duotone" class="text-[#FDE68A]" />
              <div>
                <div class="text-[11px] uppercase tracking-widest text-[#B6C0EA] flex items-center gap-1.5">
                  <span class="w-2 h-2 rounded-full bg-emerald-400 animate-ping"></span>
                  Kehadiran Live
                </div>
                <div class="text-lg font-extrabold text-white tabular-nums">
                  {{ eventStore.info?.active_checkin_session === 'NIGHT' ? stageStats.night_count : stageStats.morning_count }} / {{ stageStats.total_pax }} Hadir
                </div>
              </div>
            </div>
          </div>
        </section>

        <!-- 2. RUNDOWN HARI PERTAMA -->
        <section v-else-if="stage.mode === 'RUNDOWN_DAY1'" key="rd1" class="w-full max-w-6xl space-y-6">
          <div class="text-center space-y-2">
            <h1 class="lux-down gold-metallic-shimmer text-4xl md:text-5xl font-extrabold" style="--d: 260ms">
              Rundown Hari Pertama
            </h1>
            <div class="lux-line h-0.5 w-52 mx-auto bg-gradient-to-r from-transparent via-[#F5CB5C] to-transparent" style="--d: 440ms"></div>
            <p class="lux-rise text-sm text-[#B6C0EA]" style="--d: 560ms">
              Sabtu, 2 Januari 2027 · {{ eventStore.info?.venue_name }}
            </p>
          </div>
          <div class="grid grid-cols-1 md:grid-cols-2 gap-5">
            <div v-for="(col, ci) in [day1Left, day1Right]" :key="ci" class="space-y-3">
              <div
                v-for="(it, idx) in col"
                :key="it.id"
                :class="[
                  ci === 0 ? 'lux-slide-left' : 'lux-slide-right',
                  it.is_active
                    ? 'bg-[#1D276A]/95 border-[#F5CB5C] shadow-[0_0_32px_rgba(245,203,92,0.28)] card-sheen'
                    : 'bg-[#090D30]/60 border-white/10',
                ]"
                :style="{ '--d': `${680 + (ci * 5 + idx) * 115}ms` }"
                class="p-4 rounded-2xl border transition-colors flex items-center gap-4"
              >
                <span class="text-base font-extrabold text-[#F5CB5C] w-16 shrink-0 tabular-nums">{{ it.start_time }}</span>
                <div class="min-w-0 flex-1">
                  <div class="text-base font-bold text-white truncate">{{ it.public_title || it.title }}</div>
                  <div class="text-xs text-[#B6C0EA] truncate">{{ it.pic_label }}</div>
                </div>
                <span v-if="it.is_active" class="w-2.5 h-2.5 rounded-full bg-[#F5CB5C] animate-pulse shrink-0"></span>
              </div>
            </div>
          </div>
        </section>

        <!-- 3. RUNDOWN HARI KEDUA -->
        <section v-else-if="stage.mode === 'RUNDOWN_DAY2'" key="rd2" class="w-full max-w-4xl space-y-6">
          <div class="text-center space-y-2">
            <h1 class="lux-down gold-metallic-shimmer text-4xl md:text-5xl font-extrabold" style="--d: 260ms">
              Rundown Hari Kedua
            </h1>
            <div class="lux-line h-0.5 w-52 mx-auto bg-gradient-to-r from-transparent via-[#F5CB5C] to-transparent" style="--d: 440ms"></div>
            <p class="lux-rise text-sm text-[#B6C0EA]" style="--d: 560ms">
              Minggu, 3 Januari 2027 · {{ eventStore.info?.venue_name }}
            </p>
          </div>
          <div class="space-y-4">
            <div
              v-for="(it, idx) in day2Items"
              :key="it.id"
              class="lux-rise card-sheen p-6 rounded-2xl bg-[#192260]/90 border border-[#F5CB5C]/80 flex items-center gap-6 shadow-xl"
              :style="{ '--d': `${700 + idx * 170}ms` }"
            >
              <span class="text-lg font-extrabold text-[#F5CB5C] w-32 shrink-0 tabular-nums">{{ it.start_time }}</span>
              <div>
                <div class="text-xl font-bold text-white">{{ it.public_title || it.title }}</div>
                <div class="text-sm text-[#B6C0EA] mt-0.5">{{ it.pic_label }} · {{ it.dress_code }}</div>
              </div>
            </div>
          </div>
        </section>

        <!-- 4. LIVE AGENDA + INTEGRATED TIMER -->
        <section v-else-if="stage.mode === 'LIVE_AGENDA'" key="live_agenda" class="w-full max-w-6xl grid grid-cols-1 lg:grid-cols-12 gap-6 items-stretch">
          <!-- Left Hero Card: SEKARANG + LIVE TIMER -->
          <div class="lux-slide-left card-sheen lg:col-span-8 p-8 rounded-3xl bg-[#0E1442]/90 border-2 border-[#F5CB5C]/85 shadow-2xl flex flex-col justify-between space-y-6" style="--d: 280ms">
            <div class="flex items-center justify-between">
              <div class="flex items-center gap-2.5 text-sm font-extrabold tracking-widest text-[#FFF1B8]">
                <span class="w-3.5 h-3.5 rounded-full bg-[#FB4E6B] animate-ping"></span>
                SEKARANG
              </div>
              <Transition name="attr-luxury" mode="out-in">
                <div
                  :key="activeRundown?.id || 'live'"
                  class="px-4 py-1.5 rounded-xl bg-[#192260] border border-[#F5CB5C]/60 text-sm font-bold text-[#FDE68A]"
                >
                  {{ activeRundown ? `${activeRundown.start_time} – ${activeRundown.end_time} WIB` : 'LIVE SESSION' }}
                </div>
              </Transition>
            </div>

            <Transition name="attr-luxury" mode="out-in">
              <div :key="timer.session_title || activeRundown?.id" class="space-y-3">
                <h1 class="lux-rise gold-metallic-shimmer text-3xl md:text-5xl font-extrabold leading-tight" style="--d: 160ms">
                  {{ timer.session_title || activeRundown?.public_title || activeRundown?.title }}
                </h1>
                <div class="lux-line h-0.5 w-52 bg-gradient-to-r from-[#F5CB5C] to-transparent" style="--d: 320ms"></div>
                <p class="lux-rise text-lg text-[#E8EEFF] font-semibold" style="--d: 440ms">
                  {{ timer.pic_label || activeRundown?.pic_label }}
                </p>
              </div>
            </Transition>

            <!-- Integrated Live Countdown Bar -->
            <div class="lux-rise p-5 rounded-2xl bg-[#070A24]/90 border border-[#6D79B8]/40 space-y-3" style="--d: 640ms">
              <div class="flex items-center justify-between">
                <span class="text-xs font-bold tracking-widest uppercase text-[#B6C0EA] flex items-center gap-1.5">
                  <PhTimer :size="16" weight="duotone" class="text-[#F5CB5C]" />
                  Sisa Waktu Sesi · <span class="text-[#FDE68A]">{{ timer.status }}</span>
                </span>
                <span
                  class="text-4xl font-black tabular-nums transition-colors duration-500"
                  :class="remSec === 0 ? 'text-rose-400 animate-pulse' : remSec <= 300 ? 'text-[#F5CB5C]' : 'text-white'"
                >
                  {{ formattedTime }}
                </span>
              </div>
              <div class="h-3.5 rounded-full bg-white/10 overflow-hidden p-0.5">
                <div
                  class="h-full rounded-full transition-all duration-700"
                  :class="remSec <= 300 ? 'bg-[#F5CB5C]' : 'bg-gradient-to-r from-[#38BDF8] via-[#F5CB5C] to-[#FB4E6B]'"
                  :style="{ width: `${timerProgressPct}%` }"
                ></div>
              </div>
              <Transition name="attr-luxury" mode="out-in">
                <div
                  v-if="timer.flash_cue_text"
                  :key="timer.flash_cue_text"
                  class="p-3 rounded-xl bg-[#FB4E6B] text-white text-sm font-extrabold flex items-center gap-2 shadow-lg"
                >
                  <PhWarningCircle :size="18" weight="duotone" />
                  {{ timer.flash_cue_text }}
                </div>
              </Transition>
            </div>
          </div>

          <!-- Right Card: BERIKUTNYA -->
          <div class="lux-slide-right lg:col-span-4 p-7 rounded-3xl bg-[#141B50]/85 border border-[#F5CB5C]/65 flex flex-col justify-between space-y-6" style="--d: 520ms">
            <Transition name="attr-luxury" mode="out-in">
              <div :key="nextRundown?.id || 'next'" class="space-y-4">
                <div class="text-xs font-extrabold tracking-widest uppercase text-[#67E8F9] flex items-center gap-1.5">
                  <PhCalendarStar :size="16" weight="duotone" /> BERIKUTNYA
                </div>
                <h2 class="text-2xl font-extrabold text-white leading-snug">
                  {{ nextRundown?.public_title || nextRundown?.title || 'Sesi Selanjutnya' }}
                </h2>
                <div class="h-0.5 w-24 bg-[#F5CB5C]"></div>
                <p class="text-sm text-[#B6C0EA]">{{ nextRundown?.pic_label }}</p>
              </div>
            </Transition>
            <div class="text-lg font-extrabold text-[#F5CB5C] tabular-nums">
              {{ nextRundown ? `${nextRundown.start_time} – ${nextRundown.end_time} WIB` : '' }}
            </div>
          </div>
        </section>

        <!-- 5. GRAND LAUNCHING 3 - 2 - 1 - REVEAL -->
        <section v-else-if="stage.mode === 'LAUNCHING'" :key="`launch-${stage.launch_step}`" class="text-center space-y-6 max-w-4xl relative">
          <div class="lux-down text-sm font-bold tracking-[0.28em] uppercase text-[#FFF1B8]" style="--d: 180ms">
            GRAND LAUNCHING · ELOK 2027 XPANSION
          </div>
          <div v-if="stage.launch_step > 0" class="flex flex-col items-center space-y-6">
            <div class="relative flex items-center justify-center">
              <div class="ring-orbit-slow absolute w-76 h-76 rounded-full border border-dashed border-[#F5CB5C]/45"></div>
              <div class="ring-orbit-reverse absolute w-64 h-64 rounded-full border border-[#67E8F9]/35"></div>
              <div class="shockwave-pulse w-56 h-56 rounded-full border-4 border-[#F5CB5C] bg-[#0E1442]/90 flex items-center justify-center shadow-[0_0_95px_rgba(245,203,92,0.48)]">
                <span class="lux-hero-zoom text-8xl font-black text-[#F5CB5C]" style="--d: 180ms">{{ stage.launch_step }}</span>
              </div>
            </div>
            <div class="lux-rise text-xl font-bold tracking-widest text-[#E8EEFF]" style="--d: 420ms">
              SEBENTAR LAGI · DENGAN BANGGA MELUNCURKAN
            </div>
          </div>
          <div v-else class="space-y-5 relative py-4">
            <div class="pointer-events-none absolute inset-0 -z-10 mx-auto w-[460px] h-[460px] rounded-full bg-[#F5CB5C]/25 blur-[100px] animate-pulse"></div>
            <div class="lux-rise text-2xl font-extrabold tracking-[0.25em] text-[#67E8F9]" style="--d: 260ms">
              DENGAN BANGGA MELUNCURKAN
            </div>
            <div class="lux-rise text-2xl md:text-3xl font-extrabold tracking-[0.42em] text-[#B6C0EA]" style="--d: 440ms">
              ELOK 2027
            </div>
            <div class="relative inline-flex items-center justify-center py-2">
              <div class="xpansion-halo pointer-events-none absolute -inset-x-12 -inset-y-5 rounded-full bg-[#F5CB5C]/25 blur-2xl"></div>
              <div class="xpansion-flare pointer-events-none absolute inset-x-0 top-1/2 -translate-y-1/2 h-[2px] bg-gradient-to-r from-transparent via-[#FFF6C6] to-transparent"></div>
              <h1
                aria-label="XPANSION"
                class="relative inline-flex items-center justify-center gap-0.5 sm:gap-1.5 text-6xl md:text-8xl font-black"
                style="perspective: 900px"
              >
                <span
                  v-for="(ch, idx) in xpansionLetters"
                  :key="'rv-' + ch + idx"
                  class="xpansion-char gold-metallic-shimmer inline-block drop-shadow-[0_16px_46px_rgba(245,203,92,0.52)]"
                  :style="{
                    '--ld': `${620 + idx * 125}ms`,
                    '--wd': `${2100 + idx * 165}ms`,
                  }"
                >
                  {{ ch }}
                </span>
              </h1>
            </div>
            <div class="lux-line h-0.5 w-80 mx-auto bg-gradient-to-r from-transparent via-[#F5CB5C] to-transparent" style="--d: 1450ms"></div>
            <p class="lux-rise text-2xl text-[#E8EEFF] font-semibold" style="--d: 1650ms">
              Grand Launching · Company Vision · Strategic Direction
            </p>
          </div>
        </section>

        <!-- 6. TIMER FOCUS -->
        <section v-else-if="stage.mode === 'TIMER_FOCUS'" key="timer" class="text-center w-full max-w-4xl space-y-6">
          <Transition name="attr-luxury" mode="out-in">
            <div :key="`${timer.session_title}-${timer.status}`" class="space-y-2.5">
              <div class="lux-down inline-flex items-center gap-2 px-4 py-1 rounded-full bg-white/10 border border-[#F5CB5C]/55 text-xs font-extrabold tracking-widest uppercase text-[#FDE68A]" style="--d: 220ms">
                <span class="w-2 h-2 rounded-full" :class="timer.status === 'RUNNING' ? 'bg-emerald-400 animate-ping' : 'bg-[#F5CB5C]'"></span>
                TIMEKEEPER · {{ timer.status }}
              </div>
              <h1 class="lux-rise gold-metallic-shimmer text-3xl md:text-5xl font-extrabold" style="--d: 400ms">{{ timer.session_title }}</h1>
              <div class="lux-line h-0.5 w-44 mx-auto bg-gradient-to-r from-transparent via-[#F5CB5C] to-transparent" style="--d: 560ms"></div>
              <p class="lux-rise text-lg text-[#B6C0EA]" style="--d: 680ms">{{ timer.pic_label }}</p>
            </div>
          </Transition>
          <div class="relative inline-block">
            <div
              class="pointer-events-none absolute inset-0 blur-3xl rounded-full transition-colors duration-700"
              :class="remSec === 0 ? 'bg-rose-500/35' : remSec <= 300 ? 'bg-[#F5CB5C]/25' : 'bg-[#911CCB]/25'"
            ></div>
            <div
              class="lux-hero-zoom relative text-[120px] md:text-[180px] font-black leading-none tabular-nums"
              style="--d: 780ms"
              :class="remSec === 0 ? 'text-rose-400 animate-pulse' : remSec <= 300 ? 'text-[#F5CB5C]' : 'text-white'"
            >
              {{ formattedTime }}
            </div>
          </div>
          <div class="lux-rise max-w-3xl mx-auto h-5 rounded-full bg-white/15 overflow-hidden p-1" style="--d: 960ms">
            <div
              class="h-full rounded-full transition-all duration-700"
              :class="remSec <= 300 ? 'bg-[#F5CB5C]' : 'bg-gradient-to-r from-[#AF6CDA] via-[#F5CB5C] to-[#FB4E6B]'"
              :style="{ width: `${timerProgressPct}%` }"
            ></div>
          </div>
          <Transition name="attr-luxury" mode="out-in">
            <div
              v-if="timer.flash_cue_text"
              :key="timer.flash_cue_text"
              class="max-w-2xl mx-auto p-4 rounded-2xl bg-[#FB4E6B] text-white text-2xl font-extrabold flex items-center justify-center gap-3 shadow-2xl"
            >
              <PhWarningCircle :size="30" weight="duotone" />
              {{ timer.flash_cue_text }}
            </div>
          </Transition>
        </section>

        <!-- 7. PHOTO WALL -->
        <section v-else-if="stage.mode === 'PHOTO_WALL'" key="wall" class="w-full max-w-6xl space-y-5">
          <div class="lux-down flex items-center justify-between" style="--d: 260ms">
            <h1 class="gold-metallic-shimmer text-3xl font-extrabold flex items-center gap-2.5">
              <PhAperture :size="30" weight="duotone" class="text-[#F5CB5C]" /> Dinding Momen Instan &amp; Resolusi 2027
            </h1>
            <span class="px-3.5 py-1 rounded-xl bg-white/10 border border-[#F5CB5C]/50 text-sm font-bold text-[#FDE68A]">
              {{ wallData.photos.length }} Foto · {{ wallData.resolutions.length }} Resolusi
            </span>
          </div>
          <div v-if="wallData.photos.length === 0" class="lux-zoom p-10 rounded-3xl bg-[#090D30]/75 border border-[#F5CB5C]/45 text-center space-y-2 card-sheen" style="--d: 520ms">
            <PhAperture :size="52" weight="duotone" class="mx-auto text-[#F5CB5C]" />
            <div class="text-xl font-extrabold text-[#FDE68A]">Belum Ada Foto di Dinding Momen</div>
            <p class="text-sm text-[#E8EEFF]">Peserta dapat mengirim foto langsung lewat tab Instan, atau Tim Dokumentasi dapat mengunggah lewat Panel Panitia.</p>
          </div>
          <div v-else class="grid grid-cols-2 md:grid-cols-4 gap-4">
            <div
              v-for="(ph, idx) in wallData.photos.slice(0, 8)"
              :key="ph.id"
              class="lux-zoom p-2 rounded-2xl bg-white/10 border border-white/20 shadow-lg"
              :style="{ '--d': `${480 + idx * 120}ms` }"
            >
              <img :src="ph.url" class="w-full aspect-square object-cover rounded-xl" />
              <div class="pt-2 text-xs font-bold text-[#FDE68A] truncate">{{ ph.uploader_name }}</div>
              <div v-if="ph.caption" class="text-xs text-white/85 truncate">{{ ph.caption }}</div>
            </div>
          </div>
          <Transition name="attr-luxury" mode="out-in">
            <div
              v-if="wallData.resolutions.length"
              :key="resIdx"
              class="card-sheen p-4 rounded-2xl bg-[#090D30]/85 border border-[#F5CB5C]/65 flex items-center gap-3"
            >
              <PhSparkle :size="24" weight="duotone" class="text-[#FDE68A] shrink-0" />
              <div class="min-w-0">
                <div class="text-xs font-bold text-[#FDE68A]">
                  Resolusi 2027 — {{ wallData.resolutions[resIdx]?.full_name }} ({{ wallData.resolutions[resIdx]?.division }})
                </div>
                <p class="text-base font-bold truncate">"{{ wallData.resolutions[resIdx]?.content }}"</p>
              </div>
            </div>
          </Transition>
        </section>

        <!-- 8. QUIZ LIVE -->
        <section v-else-if="stage.mode === 'QUIZ_LIVE'" key="quiz" class="w-full max-w-4xl space-y-6">
          <Transition name="attr-luxury" mode="out-in">
            <div v-if="quizData?.state.status === 'IDLE'" key="q-idle" class="text-center space-y-3">
              <PhTrophy :size="60" weight="duotone" class="lux-hero-zoom mx-auto text-[#F5CB5C]" style="--d: 260ms" />
              <h1 class="lux-rise gold-metallic-shimmer text-4xl font-extrabold" style="--d: 480ms">Games &amp; Quiz Recall Elok 2027</h1>
              <p class="lux-rise text-xl text-[#E8EEFF]" style="--d: 700ms">Silakan buka tab Quiz di HP Anda untuk bersiap menjawab!</p>
            </div>

            <div
              v-else-if="(quizData?.state.status === 'QUESTION_OPEN' || quizData?.state.status === 'ANSWER_REVEALED') && quizData?.active_question"
              :key="`q-active-${quizData.active_question.id}-${quizData.state.status}`"
              class="space-y-6"
            >
              <div class="lux-down text-center text-sm font-bold text-[#FDE68A]" style="--d: 120ms">
                {{ quizData.total_answers }} Jawaban Masuk
              </div>
              <h1 class="lux-rise text-3xl md:text-4xl font-extrabold text-center leading-snug" style="--d: 260ms">
                {{ quizData.active_question.question_text }}
              </h1>
              <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
                <div
                  v-for="(opt, idx) in (['A', 'B', 'C', 'D'] as const)"
                  :key="opt"
                  class="lux-rise p-5 rounded-2xl border-2 text-lg font-bold flex items-center justify-between transition-all"
                  :style="{ '--d': `${420 + idx * 130}ms` }"
                  :class="
                    quizData.state.status === 'ANSWER_REVEALED' && quizData.active_question.correct_option === opt
                      ? 'bg-emerald-500/35 border-emerald-300 text-white shadow-[0_0_32px_rgba(16,185,129,0.4)] scale-[1.02]'
                      : 'bg-white/10 border-white/25'
                  "
                >
                  <span>
                    <strong class="text-[#FDE68A] mr-2">{{ opt }}.</strong>
                    {{ quizData.active_question[`option_${opt.toLowerCase()}` as 'option_a' | 'option_b' | 'option_c' | 'option_d'] }}
                  </span>
                  <span v-if="quizData.state.status === 'ANSWER_REVEALED'" class="text-sm text-[#FDE68A] tabular-nums">
                    {{ quizData.option_counts[opt] || 0 }}
                  </span>
                </div>
              </div>
            </div>

            <div v-else-if="quizData?.state.status === 'LEADERBOARD'" key="q-board" class="space-y-4">
              <h1 class="lux-down gold-metallic-shimmer text-3xl font-extrabold text-center" style="--d: 180ms">KLASEMEN QUIZ RECALL</h1>
              <div
                v-for="(row, idx) in quizData.leaderboard"
                :key="row.participant_id"
                class="lux-rise p-4 rounded-2xl bg-white/10 border flex items-center justify-between text-lg font-bold"
                :class="idx === 0 ? 'border-[#F5CB5C] shadow-[0_0_28px_rgba(245,203,92,0.3)] card-sheen' : 'border-white/20'"
                :style="{ '--d': `${380 + idx * 140}ms` }"
              >
                <div class="flex items-center gap-4">
                  <span class="w-9 h-9 rounded-xl bg-[#F5CB5C] text-[#2B0942] flex items-center justify-center font-extrabold">
                    {{ row.rank }}
                  </span>
                  <span>{{ row.full_name }} <span class="text-sm font-normal text-[#B6C0EA]">({{ row.division }})</span></span>
                </div>
                <span class="text-[#FDE68A] tabular-nums">{{ row.total_score }} pts</span>
              </div>
            </div>
          </Transition>
        </section>

        <!-- 9. CUSTOM SLIDE (WISUDA / AWARDING / QUOTE / BREAK) -->
        <section v-else :key="`custom-${stage.custom_title}`" class="text-center max-w-4xl space-y-6">
          <div
            class="lux-down card-sheen inline-block px-5 py-2 rounded-full bg-[#090D30]/85 border border-[#F5CB5C]/80 text-sm font-extrabold tracking-widest uppercase text-[#F5CB5C]"
            style="--d: 260ms"
          >
            {{ stage.custom_badge || 'ELOK 2027 XPANSION' }}
          </div>
          <h1 class="lux-hero-zoom gold-metallic-shimmer text-4xl md:text-6xl font-black leading-tight" style="--d: 520ms">
            {{ stage.custom_title }}
          </h1>
          <div class="lux-line h-0.5 w-64 mx-auto bg-gradient-to-r from-transparent via-[#F5CB5C] to-transparent" style="--d: 780ms"></div>
          <p class="lux-rise text-xl md:text-2xl text-[#E8EEFF] leading-relaxed" style="--d: 960ms">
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
/* Formal Executive Luma Fade + Cross Dissolve + Masked Curtain Reveal (Slow & Deliberate) */
.stage-grand-enter-active {
  transition:
    opacity 1.5s cubic-bezier(0.16, 1, 0.3, 1),
    transform 1.6s cubic-bezier(0.16, 1, 0.3, 1),
    clip-path 1.55s cubic-bezier(0.16, 1, 0.3, 1),
    filter 1.5s cubic-bezier(0.16, 1, 0.3, 1);
}
.stage-grand-leave-active {
  transition:
    opacity 0.95s cubic-bezier(0.45, 0, 0.55, 1),
    transform 1s cubic-bezier(0.45, 0, 0.55, 1),
    clip-path 0.95s cubic-bezier(0.45, 0, 0.55, 1),
    filter 0.95s ease;
}
.stage-grand-enter-from {
  opacity: 0;
  transform: scale(1.035) translateY(22px);
  clip-path: inset(0 7% 0 7% round 24px);
  filter: blur(12px) brightness(1.32) contrast(1.12);
}
.stage-grand-enter-to {
  opacity: 1;
  transform: scale(1) translateY(0);
  clip-path: inset(0 0% 0 0% round 0px);
  filter: blur(0) brightness(1) contrast(1);
}
.stage-grand-leave-from {
  opacity: 1;
  transform: scale(1) translateY(0);
  clip-path: inset(0 0% 0 0% round 0px);
  filter: blur(0) brightness(1) contrast(1);
}
.stage-grand-leave-to {
  opacity: 0;
  transform: scale(0.95) translateY(-16px);
  clip-path: inset(0 4% 0 4% round 20px);
  filter: blur(10px) brightness(0.48) contrast(1.3);
}

/* Nested Attribute Formal Luma Dissolve (Session swap, Quiz question, Quote swap) */
.attr-luxury-enter-active {
  transition:
    opacity 0.98s cubic-bezier(0.16, 1, 0.3, 1),
    transform 1.05s cubic-bezier(0.16, 1, 0.3, 1),
    filter 0.95s ease;
}
.attr-luxury-leave-active {
  transition:
    opacity 0.65s cubic-bezier(0.45, 0, 0.55, 1),
    transform 0.68s cubic-bezier(0.45, 0, 0.55, 1),
    filter 0.65s ease;
}
.attr-luxury-enter-from {
  opacity: 0;
  transform: translateY(20px) scale(0.96);
  filter: blur(8px) brightness(1.25);
}
.attr-luxury-leave-to {
  opacity: 0;
  transform: translateY(-16px) scale(0.96);
  filter: blur(8px) brightness(0.55);
}

/* Staggered Post-Transition Attribute Entrance Choreography (1.15s - 1.48s Deliberate Reveal) */
.lux-rise {
  animation: luxRise 1.2s cubic-bezier(0.16, 1, 0.3, 1) var(--d, 0ms) both;
}
.lux-down {
  animation: luxDown 1.2s cubic-bezier(0.16, 1, 0.3, 1) var(--d, 0ms) both;
}
.lux-down-tracking {
  animation: luxDownTracking 1.38s cubic-bezier(0.16, 1, 0.3, 1) var(--d, 0ms) both;
}
.lux-slide-left {
  animation: luxLeft 1.18s cubic-bezier(0.16, 1, 0.3, 1) var(--d, 0ms) both;
}
.lux-slide-right {
  animation: luxRight 1.18s cubic-bezier(0.16, 1, 0.3, 1) var(--d, 0ms) both;
}
.lux-zoom {
  animation: luxZoom 1.25s cubic-bezier(0.16, 1, 0.3, 1) var(--d, 0ms) both;
}
.lux-hero-zoom {
  animation: luxHeroZoom 1.5s cubic-bezier(0.16, 1, 0.3, 1) var(--d, 0ms) both;
}
.lux-line {
  transform-origin: center;
  animation: luxLine 1.25s cubic-bezier(0.22, 1, 0.36, 1) var(--d, 0ms) both;
}

@keyframes luxRise {
  from {
    opacity: 0;
    transform: translateY(30px);
    filter: blur(6px);
  }
  to {
    opacity: 1;
    transform: translateY(0);
    filter: blur(0);
  }
}
@keyframes luxDown {
  from {
    opacity: 0;
    transform: translateY(-28px);
    filter: blur(6px);
  }
  to {
    opacity: 1;
    transform: translateY(0);
    filter: blur(0);
  }
}
@keyframes luxDownTracking {
  from {
    opacity: 0;
    letter-spacing: 0.55em;
    transform: translateY(-22px);
    filter: blur(6px);
  }
  to {
    opacity: 1;
    letter-spacing: 0.28em;
    transform: translateY(0);
    filter: blur(0);
  }
}
@keyframes luxLeft {
  from {
    opacity: 0;
    transform: translateX(-40px);
    filter: blur(6px);
  }
  to {
    opacity: 1;
    transform: translateX(0);
    filter: blur(0);
  }
}
@keyframes luxRight {
  from {
    opacity: 0;
    transform: translateX(40px);
    filter: blur(6px);
  }
  to {
    opacity: 1;
    transform: translateX(0);
    filter: blur(0);
  }
}
@keyframes luxZoom {
  from {
    opacity: 0;
    transform: scale(0.84);
    filter: blur(8px);
  }
  to {
    opacity: 1;
    transform: scale(1);
    filter: blur(0);
  }
}
@keyframes luxHeroZoom {
  0% {
    opacity: 0;
    transform: scale(0.78);
    filter: blur(12px) brightness(1.3);
  }
  65% {
    opacity: 1;
    transform: scale(1.03);
    filter: blur(0) brightness(1.08);
  }
  100% {
    opacity: 1;
    transform: scale(1);
    filter: blur(0) brightness(1);
  }
}
@keyframes luxLine {
  from {
    opacity: 0;
    transform: scaleX(0);
  }
  to {
    opacity: 1;
    transform: scaleX(1);
  }
}

/* Champagne Gold Typography Shimmer */
.gold-metallic-shimmer {
  background-image: linear-gradient(
    115deg,
    #fff6c6 0%,
    #f5cb5c 28%,
    #ffffff 48%,
    #f5cb5c 66%,
    #c48e2a 100%
  );
  background-size: 220% 100%;
  -webkit-background-clip: text;
  background-clip: text;
  color: transparent;
  animation: shimmerFlow 6.5s ease-in-out infinite;
}

/* Cinematic 3D Letter-by-Letter XPANSION Choreography + Endless Living Wave */
.xpansion-char {
  transform-style: preserve-3d;
  animation:
    xpansionReveal 1.3s cubic-bezier(0.16, 1, 0.3, 1) var(--ld, 0ms) both,
    xpansionWave 5.2s ease-in-out var(--wd, 2400ms) infinite,
    shimmerFlow 6.5s ease-in-out infinite;
}
@keyframes xpansionReveal {
  0% {
    opacity: 0;
    transform: translateY(36px) scale(1.48) rotateY(42deg) rotateX(16deg);
    filter: blur(14px) brightness(1.85);
  }
  65% {
    opacity: 1;
    transform: translateY(-4px) scale(1.04) rotateY(-4deg) rotateX(0deg);
    filter: blur(0) brightness(1.18);
  }
  100% {
    opacity: 1;
    transform: translateY(0) scale(1) rotateY(0deg) rotateX(0deg);
    filter: blur(0) brightness(1);
  }
}
@keyframes xpansionWave {
  0%,
  72%,
  100% {
    transform: translateY(0) scale(1);
    filter: brightness(1) drop-shadow(0 14px 36px rgba(245, 203, 92, 0.35));
  }
  84% {
    transform: translateY(-10px) scale(1.08);
    filter: brightness(1.38) drop-shadow(0 18px 46px rgba(255, 246, 198, 0.72));
  }
}

.xpansion-halo {
  animation: xpansionHalo 4.8s ease-in-out infinite alternate;
}
@keyframes xpansionHalo {
  from {
    opacity: 0.45;
    transform: scale(0.92);
  }
  to {
    opacity: 0.9;
    transform: scale(1.12);
  }
}

.xpansion-flare {
  transform-origin: center;
  animation: xpansionFlare 1.8s cubic-bezier(0.16, 1, 0.3, 1) 1.3s both;
}
@keyframes xpansionFlare {
  0% {
    opacity: 0;
    transform: scaleX(0);
  }
  45% {
    opacity: 0.9;
    transform: scaleX(1.25);
  }
  100% {
    opacity: 0.18;
    transform: scaleX(0.92);
  }
}
@keyframes shimmerFlow {
  0%,
  100% {
    background-position: 0% 50%;
  }
  50% {
    background-position: 100% 50%;
  }
}

/* Dual Ceremonial Light Sweep Curtain & Radial Luma Bloom */
.stage-veil-flash {
  position: absolute;
  inset: 0;
  background: radial-gradient(circle at center, rgba(245, 203, 92, 0.18) 0%, rgba(74, 25, 133, 0.32) 55%, transparent 82%);
  animation: veilPulse 2.1s cubic-bezier(0.22, 1, 0.36, 1) forwards;
}
.stage-curtain-sweep {
  position: absolute;
  inset: 0;
  width: 58%;
  background: linear-gradient(
    105deg,
    transparent 0%,
    rgba(245, 203, 92, 0.1) 35%,
    rgba(255, 246, 198, 0.28) 50%,
    rgba(145, 28, 203, 0.12) 65%,
    transparent 100%
  );
  transform: translateX(-150%) skewX(-20deg);
  animation: curtainSweep 2.15s cubic-bezier(0.22, 1, 0.36, 1) forwards;
}
.stage-curtain-sweep-secondary {
  position: absolute;
  inset: 0;
  width: 30%;
  background: linear-gradient(
    105deg,
    transparent 0%,
    rgba(255, 246, 198, 0.22) 50%,
    transparent 100%
  );
  transform: translateX(-180%) skewX(-20deg);
  animation: curtainSweep 2.35s cubic-bezier(0.22, 1, 0.36, 1) 0.22s forwards;
}
@keyframes veilPulse {
  0% {
    opacity: 0;
  }
  35% {
    opacity: 1;
  }
  100% {
    opacity: 0;
  }
}
@keyframes curtainSweep {
  0% {
    transform: translateX(-160%) skewX(-20deg);
    opacity: 0.95;
  }
  100% {
    transform: translateX(360%) skewX(-20deg);
    opacity: 0;
  }
}

/* Frame Glow Breath on Transition */
.frame-breathe {
  animation: frameBreath 1.8s cubic-bezier(0.22, 1, 0.36, 1) both;
}
@keyframes frameBreath {
  0% {
    box-shadow: inset 0 0 18px rgba(245, 203, 92, 0.12), 0 0 0 rgba(245, 203, 92, 0);
  }
  40% {
    box-shadow: inset 0 0 46px rgba(245, 203, 92, 0.35), 0 0 36px rgba(245, 203, 92, 0.45);
  }
  100% {
    box-shadow: inset 0 0 24px rgba(245, 203, 92, 0.14), 0 0 0 rgba(245, 203, 92, 0);
  }
}

/* Subtle Card Sheen Sweep */
.card-sheen {
  position: relative;
  overflow: hidden;
}
.card-sheen::after {
  content: '';
  position: absolute;
  top: 0;
  left: -100%;
  width: 60%;
  height: 100%;
  background: linear-gradient(90deg, transparent, rgba(255, 246, 198, 0.1), transparent);
  transform: skewX(-20deg);
  animation: cardSheen 7.5s ease-in-out infinite;
  pointer-events: none;
}
@keyframes cardSheen {
  0%,
  75% {
    left: -100%;
  }
  100% {
    left: 160%;
  }
}

/* Ambient Orbs, Diamonds & Rings */
.ambient-orb-1 {
  animation: orbFloat1 18s ease-in-out infinite alternate;
}
.ambient-orb-2 {
  animation: orbFloat2 21s ease-in-out infinite alternate;
}
.ambient-orb-3 {
  animation: orbFloat3 24s ease-in-out infinite alternate;
}
@keyframes orbFloat1 {
  from {
    transform: translate(0, 0) scale(1);
  }
  to {
    transform: translate(45px, 35px) scale(1.12);
  }
}
@keyframes orbFloat2 {
  from {
    transform: translate(0, 0) scale(1);
  }
  to {
    transform: translate(-45px, -30px) scale(1.15);
  }
}
@keyframes orbFloat3 {
  from {
    transform: translate(-50%, -50%) scale(0.95);
  }
  to {
    transform: translate(-48%, -52%) scale(1.08);
  }
}

.star-twinkle {
  animation: starTwinkle 4.5s ease-in-out infinite;
}
@keyframes starTwinkle {
  0%,
  100% {
    opacity: 0.2;
    transform: rotate(45deg) scale(0.8);
  }
  50% {
    opacity: 0.95;
    transform: rotate(45deg) scale(1.35);
  }
}

.diamond-pulse {
  animation: diamondGlow 3.6s ease-in-out infinite;
}
@keyframes diamondGlow {
  0%,
  100% {
    box-shadow: 0 0 8px rgba(245, 203, 92, 0.4);
  }
  50% {
    box-shadow: 0 0 24px rgba(255, 241, 184, 0.95);
  }
}

.ring-orbit-slow {
  animation: orbitSpin 16s linear infinite;
}
.ring-orbit-reverse {
  animation: orbitSpinReverse 12s linear infinite;
}
@keyframes orbitSpin {
  from {
    transform: rotate(0deg);
  }
  to {
    transform: rotate(360deg);
  }
}
@keyframes orbitSpinReverse {
  from {
    transform: rotate(360deg);
  }
  to {
    transform: rotate(0deg);
  }
}

.shockwave-pulse {
  animation: shockwave 1.8s cubic-bezier(0.22, 1, 0.36, 1) infinite;
}
@keyframes shockwave {
  0% {
    box-shadow: 0 0 0 0 rgba(245, 203, 92, 0.55);
  }
  70% {
    box-shadow: 0 0 0 32px rgba(245, 203, 92, 0);
  }
  100% {
    box-shadow: 0 0 0 0 rgba(245, 203, 92, 0);
  }
}
</style>
