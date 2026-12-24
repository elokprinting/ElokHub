<script setup lang="ts">
import { computed } from 'vue'
import { PhArrowsOut } from '@phosphor-icons/vue'
import { useEventStore } from '../stores/event'
import { getStageBackdropGradient, getStageBackdropTint } from '../utils/stageThemes'
import stageBgPpt from '../assets/brand/stage_bg_ppt.png'
import type { StageState } from '../types/elok'

const props = defineProps<{
  sweepKey: number
  hideChrome?: boolean
  stageState?: StageState | null
}>()

const eventStore = useEventStore()
const effectiveStage = computed(() => props.stageState || eventStore.stage)

const isCustomBg = computed(
  () => effectiveStage.value?.bg_preset === 'CUSTOM_IMAGE' && Boolean(effectiveStage.value?.bg_image_url)
)

const backdropGradient = computed(() => getStageBackdropGradient(effectiveStage.value?.bg_preset))
const backdropTint = computed(() => getStageBackdropTint(effectiveStage.value?.bg_preset))

const overlayOpacity = computed(() => {
  const raw = effectiveStage.value?.bg_overlay_alpha ?? 45
  return Math.min(0.9, Math.max(0, raw / 100))
})

// Rich PPT 4-pointed star sparkles scattered evenly across viewport perimeter & mid-canvas
const starIcons = [
  { top: '12%', left: '10%', size: 'w-5 h-5', color: 'text-[#FFF6C6]', delay: '0s' },
  { top: '20%', left: '5%', size: 'w-6 h-6', color: 'text-[#FFF6C6]', delay: '0.8s' },
  { top: '34%', left: '12%', size: 'w-3.5 h-3.5', color: 'text-[#F5CB5C]', delay: '1.7s' },
  { top: '52%', left: '4.5%', size: 'w-5 h-5', color: 'text-[#E8EEFF]', delay: '2.5s' },
  { top: '70%', left: '11%', size: 'w-3.5 h-3.5', color: 'text-[#FFF6C6]', delay: '1.2s' },
  { top: '81%', left: '5.5%', size: 'w-6 h-6', color: 'text-[#FFF6C6]', delay: '0.4s' },
  { top: '11%', right: '11%', size: 'w-4 h-4', color: 'text-[#E8EEFF]', delay: '2.1s' },
  { top: '21%', right: '5%', size: 'w-7 h-7', color: 'text-[#FFF6C6]', delay: '1.4s' },
  { top: '36%', right: '13%', size: 'w-3.5 h-3.5', color: 'text-[#F5CB5C]', delay: '0.6s' },
  { top: '54%', right: '5.5%', size: 'w-5 h-5', color: 'text-[#FFF6C6]', delay: '2.8s' },
  { top: '71%', right: '11%', size: 'w-4 h-4', color: 'text-[#F5CB5C]', delay: '1.9s' },
  { top: '80%', right: '5.8%', size: 'w-6 h-6', color: 'text-[#FFF6C6]', delay: '0.9s' },
  { top: '16%', left: '28%', size: 'w-3.5 h-3.5', color: 'text-[#FFF6C6]/90', delay: '1.5s' },
  { top: '15%', right: '28%', size: 'w-3.5 h-3.5', color: 'text-[#F5CB5C]/90', delay: '2.4s' },
  { bottom: '12%', left: '26%', size: 'w-4 h-4', color: 'text-[#E8EEFF]/90', delay: '0.7s' },
  { bottom: '13%', right: '26%', size: 'w-4 h-4', color: 'text-[#FFF6C6]/90', delay: '2.0s' },
]

const stardustDots = [
  { top: '14%', left: '20%', size: 'w-1.5 h-1.5', color: 'bg-[#FFF6C6]/75' },
  { top: '28%', left: '18%', size: 'w-1 h-1', color: 'bg-white/70' },
  { top: '44%', left: '9%', size: 'w-1.5 h-1.5', color: 'bg-[#F5CB5C]/75' },
  { top: '63%', left: '17%', size: 'w-1 h-1', color: 'bg-[#FFF6C6]/80' },
  { top: '86%', left: '18%', size: 'w-1.5 h-1.5', color: 'bg-white/65' },
  { top: '18%', right: '20%', size: 'w-1.5 h-1.5', color: 'bg-[#F5CB5C]/80' },
  { top: '31%', right: '19%', size: 'w-1 h-1', color: 'bg-white/70' },
  { top: '46%', right: '9%', size: 'w-1.5 h-1.5', color: 'bg-[#FFF6C6]/75' },
  { top: '64%', right: '18%', size: 'w-1 h-1', color: 'bg-white/75' },
  { top: '86%', right: '19%', size: 'w-1.5 h-1.5', color: 'bg-[#F5CB5C]/75' },
  { top: '26%', left: '42%', size: 'w-1 h-1', color: 'bg-white/55' },
  { top: '76%', left: '45%', size: 'w-1 h-1', color: 'bg-[#FFF6C6]/65' },
]

function toggleFullscreen() {
  if (!document.fullscreenElement) {
    document.documentElement.requestFullscreen?.()
  } else {
    document.exitFullscreen?.()
  }
}
</script>

<template>
  <div
    class="stage-ppt-theme min-h-screen w-full relative overflow-hidden text-white select-none flex flex-col justify-between transition-all duration-900"
    :class="hideChrome ? 'p-0 bg-[#060818]' : 'p-6 md:p-10'"
    :style="hideChrome ? undefined : { background: backdropGradient }"
  >
    <!-- Authentic PPT Purple-to-Cobalt Starlight Background -->
    <div v-if="!hideChrome && !isCustomBg" class="pointer-events-none fixed inset-0 z-0">
      <img
        :src="stageBgPpt"
        class="w-full h-full object-cover"
        alt=""
      />
      <div
        v-if="backdropTint !== 'transparent'"
        class="absolute inset-0 transition-colors duration-900"
        :style="{ backgroundColor: backdropTint, mixBlendMode: 'color' }"
      ></div>
    </div>

    <!-- Real-Time Uploaded Custom Background Image + Adaptive Scrim -->
    <Transition name="attr-luxury" mode="out-in">
      <div v-if="!hideChrome && isCustomBg" :key="effectiveStage?.bg_image_url" class="pointer-events-none fixed inset-0 z-0">
        <img
          :src="effectiveStage?.bg_image_url"
          class="w-full h-full object-cover"
          alt="Stage Background"
        />
        <div
          class="absolute inset-0 transition-opacity duration-900"
          :style="{ background: `rgba(7, 10, 36, ${overlayOpacity})` }"
        ></div>
      </div>
    </Transition>

    <!-- Abundant PPT Concentric Orbit Rings, 4-Point Gold Stars & Stardust Dots (above background layers) -->
    <div v-if="!hideChrome" class="pointer-events-none fixed inset-0 z-[2] overflow-hidden">
      <svg
        class="absolute top-1/2 left-1/2 -translate-x-1/2 -translate-y-1/2 w-[92vmin] h-[92vmin] opacity-20"
        viewBox="0 0 600 600"
        fill="none"
      >
        <circle cx="300" cy="300" r="215" stroke="#B6C0EA" stroke-width="1" />
        <circle cx="300" cy="300" r="285" stroke="#F5CB5C" stroke-width="0.8" stroke-dasharray="4 6" />
      </svg>

      <svg
        v-for="(st, idx) in starIcons"
        :key="'star-' + idx"
        class="star-twinkle absolute drop-shadow-[0_0_8px_rgba(255,246,198,0.55)]"
        :class="[st.size, st.color]"
        :style="{ top: st.top, left: st.left, right: st.right, bottom: st.bottom, animationDelay: st.delay }"
        viewBox="0 0 24 24"
        fill="currentColor"
      >
        <path d="M12 0.5L14.5 9.5L23.5 12L14.5 14.5L12 23.5L9.5 14.5L0.5 12L9.5 9.5L12 0.5Z" />
      </svg>

      <span
        v-for="(dot, dIdx) in stardustDots"
        :key="'dot-' + dIdx"
        class="absolute rounded-full"
        :class="[dot.size, dot.color]"
        :style="{ top: dot.top, left: dot.left, right: dot.right }"
      ></span>
    </div>

    <!-- Ceremonial Luma Veil + Masked Gold Light Sweep -->
    <div :key="sweepKey" class="pointer-events-none fixed inset-0 z-20 overflow-hidden">
      <div class="stage-veil-flash"></div>
      <div class="stage-curtain-sweep"></div>
      <div class="stage-curtain-sweep-secondary"></div>
    </div>

    <!-- Exact PPT Double Gold Frame & Metallic Diamond Corner Accents -->
    <template v-if="!hideChrome">
      <div
        :key="`frame-${sweepKey}`"
        class="frame-breathe pointer-events-none fixed inset-3 rounded-sm border-[1.5px] border-[#F5CB5C]/90 z-10"
      ></div>
      <div class="pointer-events-none fixed inset-[18px] rounded-xs border border-[#B6C0EA]/35 z-10"></div>
      <div
        class="diamond-pulse pointer-events-none fixed top-[6px] left-[6px] w-3.5 h-3.5 rotate-45 z-10 border border-[#FFF6C6]"
        style="background: linear-gradient(135deg, #FFF6C6 0%, #F5CB5C 55%, #C48E2A 100%)"
      ></div>
      <div
        class="diamond-pulse pointer-events-none fixed top-[6px] right-[6px] w-3.5 h-3.5 rotate-45 z-10 border border-[#FFF6C6]"
        style="background: linear-gradient(135deg, #FFF6C6 0%, #F5CB5C 55%, #C48E2A 100%)"
      ></div>
      <div
        class="diamond-pulse pointer-events-none fixed bottom-[6px] left-[6px] w-3.5 h-3.5 rotate-45 z-10 border border-[#FFF6C6]"
        style="background: linear-gradient(135deg, #FFF6C6 0%, #F5CB5C 55%, #C48E2A 100%)"
      ></div>
      <div
        class="diamond-pulse pointer-events-none fixed bottom-[6px] right-[6px] w-3.5 h-3.5 rotate-45 z-10 border border-[#FFF6C6]"
        style="background: linear-gradient(135deg, #FFF6C6 0%, #F5CB5C 55%, #C48E2A 100%)"
      ></div>
    </template>

    <!-- Hover-only Fullscreen Trigger (stays completely invisible in OBS Browser Source) -->
    <button
      @click="toggleFullscreen"
      class="fixed z-30 p-2 rounded-xl bg-white/10 hover:bg-white/20 text-[#FDE68A] opacity-0 hover:opacity-100 focus:opacity-100 transition-opacity"
      :class="hideChrome ? 'top-4 right-4' : 'top-6 right-7'"
      title="Layar Penuh (Fullscreen)"
    >
      <PhArrowsOut :size="18" weight="bold" />
    </button>

    <slot />
  </div>
</template>
