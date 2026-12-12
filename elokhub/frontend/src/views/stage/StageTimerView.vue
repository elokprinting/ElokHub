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
  <div class="min-h-screen elok-deep-grad text-white p-10 flex flex-col justify-between select-none">
    <div class="flex items-center justify-between">
      <div class="flex items-center gap-3">
        <PhTimer :size="30" weight="duotone" class="text-[#FDE68A]" />
        <span class="text-sm font-extrabold tracking-widest uppercase text-[#FDE68A]">
          ELOK 2027 XPANSION · STAGE TIMEKEEPER
        </span>
      </div>
      <span class="px-4 py-1.5 rounded-full bg-white/15 text-xs font-bold uppercase tracking-wider">
        {{ eventStore.timer.status }}
      </span>
    </div>

    <div class="text-center space-y-6 my-auto">
      <div class="space-y-2">
        <h1 class="text-3xl md:text-4xl font-extrabold text-[#FDE68A]">
          {{ eventStore.timer.session_title }}
        </h1>
        <p class="text-lg text-[#E9D5FF]">{{ eventStore.timer.pic_label }}</p>
      </div>

      <div class="text-[120px] md:text-[180px] font-black leading-none tracking-tight tabular-nums" :class="urgencyClass">
        {{ formattedTime }}
      </div>

      <div class="max-w-3xl mx-auto h-5 rounded-full bg-white/15 overflow-hidden p-1">
        <div
          class="h-full rounded-full transition-all duration-300"
          :class="remSec <= 300 ? 'bg-[#F5CB5C]' : 'bg-[#AF6CDA]'"
          :style="{ width: `${progressPct}%` }"
        ></div>
      </div>

      <div
        v-if="eventStore.timer.flash_cue_text"
        class="max-w-2xl mx-auto p-4 rounded-2xl bg-[#FB4E6B] text-white text-2xl font-extrabold flex items-center justify-center gap-3 shadow-xl animate-bounce"
      >
        <PhWarningCircle :size="32" weight="duotone" />
        {{ eventStore.timer.flash_cue_text }}
      </div>
    </div>

    <div class="text-center text-xs text-[#E9D5FF] tracking-widest uppercase">
      Timekeeper Control: Adinda · Operator: Zidhan
    </div>
  </div>
</template>
