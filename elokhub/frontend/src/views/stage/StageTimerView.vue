<script setup lang="ts">
import { ref, computed, watch, onMounted, onUnmounted } from 'vue'
import { useEventStore } from '../../stores/event'
import StageBackdrop from '../../components/StageBackdrop.vue'
import { PhTimer, PhWarningCircle } from '@phosphor-icons/vue'

const eventStore = useEventStore()
const nowMs = ref(Date.now())
const sweepKey = ref(0)
const xpansionLetters = ['X', 'P', 'A', 'N', 'S', 'I', 'O', 'N']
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

watch(
  () => `${eventStore.timer.session_title}::${eventStore.timer.status}`,
  () => {
    sweepKey.value++
  }
)

async function syncTimerState() {
  try {
    await eventStore.fetchEventInfo()
  } catch {
    // ignore transient errors
  }
}

onMounted(async () => {
  await syncTimerState()
  sweepKey.value++
  eventStore.connectSSE({ onTimerUpdated: syncTimerState, onSettingsUpdated: syncTimerState, onStageUpdated: syncTimerState })
  ticker = window.setInterval(() => {
    if (eventStore.timer.status === 'RUNNING') {
      nowMs.value = Date.now()
    }
  }, 250)
  syncTimer = window.setInterval(syncTimerState, 15000)
})

onUnmounted(() => {
  if (ticker) clearInterval(ticker)
  if (syncTimer) clearInterval(syncTimer)
})
</script>

<template>
  <StageBackdrop :sweep-key="sweepKey">
    <header class="relative z-10 flex items-center justify-between px-4 pt-1 pr-12">
      <div class="flex items-center gap-3 lux-down" style="--d: 180ms">
        <div class="w-10 h-10 rounded-xl bg-gradient-to-br from-[#F5CB5C]/30 to-white/10 border border-[#F5CB5C]/65 flex items-center justify-center text-[#FDE68A]">
          <PhTimer :size="24" weight="duotone" />
        </div>
        <div class="flex flex-wrap items-center gap-2 text-xs md:text-sm font-extrabold tracking-widest uppercase text-[#FDE68A]">
          <span>ELOK 2027 ·</span>
          <span class="inline-flex items-center gap-0.5" style="perspective: 600px">
            <span
              v-for="(ch, idx) in xpansionLetters"
              :key="'tm-' + ch + idx"
              class="xpansion-char gold-metallic-shimmer inline-block"
              :style="{ '--ld': `${380 + idx * 100}ms`, '--wd': `${1900 + idx * 150}ms` }"
            >
              {{ ch }}
            </span>
          </span>
          <span class="text-[#B6C0EA]">· STAGE TIMEKEEPER</span>
        </div>
      </div>

      <Transition name="attr-luxury" mode="out-in">
        <span
          :key="eventStore.timer.status"
          class="px-4 py-1.5 rounded-full border text-xs font-extrabold uppercase tracking-wider flex items-center gap-2"
          :class="
            eventStore.timer.status === 'RUNNING'
              ? 'bg-emerald-500/20 border-emerald-300 text-emerald-200'
              : eventStore.timer.status === 'PAUSED'
                ? 'bg-amber-500/20 border-amber-300 text-amber-200'
                : 'bg-[#090D30]/85 border-[#F5CB5C]/65 text-[#F5CB5C]'
          "
        >
          <span
            class="w-2 h-2 rounded-full"
            :class="eventStore.timer.status === 'RUNNING' ? 'bg-emerald-400 animate-ping' : 'bg-current'"
          ></span>
          {{ eventStore.timer.status }}
        </span>
      </Transition>
    </header>

    <main class="relative z-10 text-center space-y-6 my-auto px-4" style="perspective: 1400px">
      <!-- Animated Session Title + Gold Flare Line -->
      <Transition name="attr-luxury" mode="out-in">
        <div :key="`${eventStore.timer.session_title}-${cleanPicLabel}`" class="space-y-3">
          <h1 class="lux-rise gold-metallic-shimmer text-3xl md:text-5xl font-extrabold leading-tight" style="--d: 220ms">
            {{ eventStore.timer.session_title }}
          </h1>
          <div class="lux-line h-0.5 w-52 mx-auto bg-gradient-to-r from-transparent via-[#F5CB5C] to-transparent" style="--d: 420ms"></div>
          <p v-if="cleanPicLabel" class="lux-rise text-lg text-[#E9D5FF] font-semibold" style="--d: 580ms">
            {{ cleanPicLabel }}
          </p>
        </div>
      </Transition>

      <!-- Big Tabular Countdown with Expanding Golden Halo & Streak -->
      <div class="relative inline-flex items-center justify-center py-2">
        <div
          class="xpansion-halo pointer-events-none absolute -inset-x-12 -inset-y-4 rounded-full blur-3xl transition-colors duration-700"
          :style="{
            background:
              remSec === 0
                ? 'radial-gradient(circle, rgba(244,63,94,0.36), transparent 72%)'
                : remSec <= 300
                  ? 'radial-gradient(circle, rgba(245,203,92,0.34), transparent 72%)'
                  : 'radial-gradient(circle, rgba(175,108,218,0.32), rgba(245,203,92,0.16), transparent 74%)',
          }"
        ></div>
        <div class="xpansion-flare pointer-events-none absolute inset-x-0 top-1/2 -translate-y-1/2 h-[2px] bg-gradient-to-r from-transparent via-[#FFF6C6]/65 to-transparent"></div>
        <div
          class="lux-hero-zoom relative text-[120px] md:text-[184px] font-black leading-none tracking-tight tabular-nums transition-colors duration-500"
          style="--d: 420ms"
          :class="urgencyClass"
        >
          {{ formattedTime }}
        </div>
      </div>

      <!-- Progress Bar -->
      <div class="lux-rise max-w-3xl mx-auto h-5 rounded-full bg-white/15 overflow-hidden p-1 shadow-inner" style="--d: 680ms">
        <div
          class="h-full rounded-full transition-all duration-700"
          :class="remSec <= 300 ? 'bg-[#F5CB5C]' : 'bg-gradient-to-r from-[#AF6CDA] via-[#F5CB5C] to-[#FFF1B8]'"
          :style="{ width: `${progressPct}%` }"
        ></div>
      </div>

      <Transition name="attr-luxury" mode="out-in">
        <div
          v-if="eventStore.timer.flash_cue_text"
          :key="eventStore.timer.flash_cue_text"
          class="card-sheen max-w-2xl mx-auto p-4 rounded-2xl bg-[#FB4E6B] text-white text-2xl font-extrabold flex items-center justify-center gap-3 shadow-2xl"
        >
          <PhWarningCircle :size="32" weight="duotone" />
          {{ eventStore.timer.flash_cue_text }}
        </div>
      </Transition>
    </main>

    <footer class="relative z-10 text-center text-xs text-[#FFF1B8]/80 tracking-widest uppercase pb-1">
      ELOK CREATIVE INDONESIA · ELOK PRINTING · ANNUAL MEETING 2027
    </footer>
  </StageBackdrop>
</template>
