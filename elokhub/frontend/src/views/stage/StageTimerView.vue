<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useEventStore } from '../../stores/event'
import { PhTimer, PhWarningCircle } from '@phosphor-icons/vue'

const eventStore = useEventStore()
const nowMs = ref(Date.now())
let ticker: number | null = null
let syncTimer: number | null = null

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

const progressPct = computed(() => {
  const total = eventStore.timer.duration_sec || 1
  return Math.min(100, Math.max(0, (remSec.value / total) * 100))
})

const urgencyClass = computed(() => {
  if (remSec.value === 0) return 'text-rose-400 animate-pulse'
  if (remSec.value <= 300) return 'text-[#F5CB5C]'
  return 'text-white'
})

const cleanPicLabel = computed(() => {
  const raw = eventStore.timer.pic_label || ''
  return raw
    .split('·')
    .map((part) => part.trim())
    .filter((part) => part && !/\b(adinda|zidhan|operator|timekeeper)\b/i.test(part))
    .join(' · ')
})

async function syncTimerState() {
  try {
    await eventStore.fetchEventInfo()
  } catch {
    // ignore transient errors
  }
}

onMounted(async () => {
  await syncTimerState()
  eventStore.connectSSE({ onTimerUpdated: syncTimerState, onSettingsUpdated: syncTimerState })
  ticker = window.setInterval(() => {
    nowMs.value = Date.now()
  }, 250)
  syncTimer = window.setInterval(syncTimerState, 2500)
})

onUnmounted(() => {
  if (ticker) clearInterval(ticker)
  if (syncTimer) clearInterval(syncTimer)
})
</script>

<template>
  <div class="min-h-screen elok-deep-grad text-white p-8 md:p-10 flex flex-col justify-between select-none relative overflow-hidden">
    <!-- Subtle Luxury Ambient Orbs & Gold Frame -->
    <div class="pointer-events-none fixed inset-0 overflow-hidden">
      <div class="orb-drift absolute -top-24 -left-24 w-[420px] h-[420px] rounded-full bg-[#AF6CDA]/25 blur-[110px]"></div>
      <div class="orb-drift-rev absolute -bottom-24 -right-24 w-[460px] h-[460px] rounded-full bg-[#F5CB5C]/15 blur-[120px]"></div>
    </div>
    <div class="pointer-events-none fixed inset-3 rounded-2xl border border-[#F5CB5C]/55"></div>
    <div class="pointer-events-none fixed top-2 left-2 w-3.5 h-3.5 rotate-45 bg-[#F5CB5C]"></div>
    <div class="pointer-events-none fixed top-2 right-2 w-3.5 h-3.5 rotate-45 bg-[#F5CB5C]"></div>
    <div class="pointer-events-none fixed bottom-2 left-2 w-3.5 h-3.5 rotate-45 bg-[#F5CB5C]"></div>
    <div class="pointer-events-none fixed bottom-2 right-2 w-3.5 h-3.5 rotate-45 bg-[#F5CB5C]"></div>

    <div class="relative z-10 flex items-center justify-between px-2">
      <div class="flex items-center gap-3 lux-down" style="--d: 60ms">
        <PhTimer :size="30" weight="duotone" class="text-[#FDE68A]" />
        <span class="text-sm font-extrabold tracking-widest uppercase text-[#FDE68A]">
          ELOK 2027 XPANSION · STAGE TIMEKEEPER
        </span>
      </div>
      <Transition name="attr-swap" mode="out-in">
        <span
          :key="eventStore.timer.status"
          class="px-4 py-1.5 rounded-full border text-xs font-extrabold uppercase tracking-wider flex items-center gap-2"
          :class="
            eventStore.timer.status === 'RUNNING'
              ? 'bg-emerald-500/20 border-emerald-300 text-emerald-200'
              : eventStore.timer.status === 'PAUSED'
                ? 'bg-amber-500/20 border-amber-300 text-amber-200'
                : 'bg-white/15 border-white/25 text-white'
          "
        >
          <span
            class="w-2 h-2 rounded-full"
            :class="eventStore.timer.status === 'RUNNING' ? 'bg-emerald-400 animate-ping' : 'bg-current'"
          ></span>
          {{ eventStore.timer.status }}
        </span>
      </Transition>
    </div>

    <div class="relative z-10 text-center space-y-6 my-auto">
      <!-- Animated Session Title + Gold Underline + PIC -->
      <Transition name="attr-swap" mode="out-in">
        <div :key="`${eventStore.timer.session_title}-${eventStore.timer.pic_label}`" class="space-y-3">
          <h1 class="gold-shimmer text-3xl md:text-5xl font-extrabold leading-tight">
            {{ eventStore.timer.session_title }}
          </h1>
          <div class="line-draw h-0.5 w-44 mx-auto bg-gradient-to-r from-transparent via-[#F5CB5C] to-transparent"></div>
          <p v-if="cleanPicLabel" class="text-lg text-[#E9D5FF] font-semibold">{{ cleanPicLabel }}</p>
        </div>
      </Transition>

      <!-- Big Tabular Countdown with Ambient Glow -->
      <div class="relative inline-block lux-zoom" style="--d: 180ms">
        <div
          class="pointer-events-none absolute inset-0 blur-3xl rounded-full transition-colors duration-700"
          :class="remSec === 0 ? 'bg-rose-500/35' : remSec <= 300 ? 'bg-[#F5CB5C]/25' : 'bg-[#AF6CDA]/30'"
        ></div>
        <div
          class="relative text-[120px] md:text-[180px] font-black leading-none tracking-tight tabular-nums transition-colors duration-300"
          :class="urgencyClass"
        >
          {{ formattedTime }}
        </div>
      </div>

      <!-- Progress Bar with Shimmer -->
      <div class="lux-rise max-w-3xl mx-auto h-5 rounded-full bg-white/15 overflow-hidden p-1 shadow-inner" style="--d: 280ms">
        <div
          class="h-full rounded-full transition-all duration-500 bar-sheen"
          :class="remSec <= 300 ? 'bg-[#F5CB5C]' : 'bg-gradient-to-r from-[#AF6CDA] via-[#F5CB5C] to-[#FFF1B8]'"
          :style="{ width: `${progressPct}%` }"
        ></div>
      </div>

      <Transition name="attr-swap" mode="out-in">
        <div
          v-if="eventStore.timer.flash_cue_text"
          :key="eventStore.timer.flash_cue_text"
          class="max-w-2xl mx-auto p-4 rounded-2xl bg-[#FB4E6B] text-white text-2xl font-extrabold flex items-center justify-center gap-3 shadow-2xl"
        >
          <PhWarningCircle :size="32" weight="duotone" />
          {{ eventStore.timer.flash_cue_text }}
        </div>
      </Transition>
    </div>

    <div class="relative z-10 text-center text-xs text-[#E9D5FF] tracking-widest uppercase">
      ELOK CREATIVE INDONESIA · ELOK PRINTING · ANNUAL MEETING 2027
    </div>
  </div>
</template>

<style scoped>
.attr-swap-enter-active {
  transition:
    opacity 1.15s cubic-bezier(0.16, 1, 0.3, 1),
    transform 1.2s cubic-bezier(0.16, 1, 0.3, 1),
    clip-path 1.15s cubic-bezier(0.16, 1, 0.3, 1),
    filter 1.15s ease;
}
.attr-swap-leave-active {
  transition:
    opacity 0.72s cubic-bezier(0.45, 0, 0.55, 1),
    transform 0.75s cubic-bezier(0.45, 0, 0.55, 1),
    filter 0.72s ease;
}
.attr-swap-enter-from {
  opacity: 0;
  transform: translateY(28px) scale(0.96);
  clip-path: inset(0 6% 0 6%);
  filter: blur(10px) brightness(1.3);
}
.attr-swap-enter-to {
  opacity: 1;
  transform: translateY(0) scale(1);
  clip-path: inset(0 0% 0 0%);
  filter: blur(0) brightness(1);
}
.attr-swap-leave-to {
  opacity: 0;
  transform: translateY(-20px) scale(0.95);
  filter: blur(8px) brightness(0.5);
}

.lux-down {
  animation: luxDown 1.15s cubic-bezier(0.16, 1, 0.3, 1) var(--d, 0ms) both;
}
.lux-rise {
  animation: luxRise 1.2s cubic-bezier(0.16, 1, 0.3, 1) var(--d, 0ms) both;
}
.lux-zoom {
  animation: luxZoom 1.35s cubic-bezier(0.16, 1, 0.3, 1) var(--d, 0ms) both;
}
.line-draw {
  animation: lineDraw 1.2s cubic-bezier(0.22, 1, 0.36, 1) 0.32s both;
}

@keyframes luxDown {
  from { opacity: 0; transform: translateY(-24px); filter: blur(6px); }
  to { opacity: 1; transform: translateY(0); filter: blur(0); }
}
@keyframes luxRise {
  from { opacity: 0; transform: translateY(28px); filter: blur(6px); }
  to { opacity: 1; transform: translateY(0); filter: blur(0); }
}
@keyframes luxZoom {
  0% { opacity: 0; transform: scale(0.84); filter: blur(10px); }
  65% { opacity: 1; transform: scale(1.02); filter: blur(0); }
  100% { opacity: 1; transform: scale(1); filter: blur(0); }
}
@keyframes lineDraw {
  from { opacity: 0; transform: scaleX(0); }
  to { opacity: 1; transform: scaleX(1); }
}

.gold-shimmer {
  background-image: linear-gradient(110deg, #fff6c6 0%, #f5cb5c 35%, #ffffff 50%, #f5cb5c 70%, #fDE68A 100%);
  background-size: 220% 100%;
  -webkit-background-clip: text;
  background-clip: text;
  color: transparent;
  animation: shimmerText 6s ease-in-out infinite;
}
@keyframes shimmerText {
  0%, 100% { background-position: 0% 50%; }
  50% { background-position: 100% 50%; }
}

.orb-drift {
  animation: orbDrift 15s ease-in-out infinite alternate;
}
.orb-drift-rev {
  animation: orbDriftRev 18s ease-in-out infinite alternate;
}
@keyframes orbDrift {
  from { transform: translate(0, 0) scale(1); }
  to { transform: translate(40px, 30px) scale(1.1); }
}
@keyframes orbDriftRev {
  from { transform: translate(0, 0) scale(1); }
  to { transform: translate(-40px, -30px) scale(1.12); }
}
</style>
