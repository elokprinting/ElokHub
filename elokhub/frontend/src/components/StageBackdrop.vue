<script setup lang="ts">
import { computed } from 'vue'
import { PhArrowsOut } from '@phosphor-icons/vue'
import { useEventStore } from '../stores/event'
import { getStageBackdropGradient, getStageBackdropTint } from '../utils/stageThemes'
import stageBgPpt from '../assets/brand/stage_bg_ppt.png'

defineProps<{
  sweepKey: number
}>()

const eventStore = useEventStore()

const isCustomBg = computed(
  () => eventStore.stage?.bg_preset === 'CUSTOM_IMAGE' && Boolean(eventStore.stage?.bg_image_url)
)

const backdropGradient = computed(() => getStageBackdropGradient(eventStore.stage?.bg_preset))
const backdropTint = computed(() => getStageBackdropTint(eventStore.stage?.bg_preset))

const overlayOpacity = computed(() => {
  const raw = eventStore.stage?.bg_overlay_alpha ?? 45
  return Math.min(0.9, Math.max(0, raw / 100))
})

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
    class="stage-ppt-theme min-h-screen w-full relative overflow-hidden text-white select-none flex flex-col justify-between p-6 md:p-10 transition-all duration-700"
    :style="{ background: backdropGradient }"
  >
    <!-- Authentic PPT Purple-to-Cobalt Starlight Background (all 4 preset themes blend seamlessly over this starry canvas) -->
    <div v-if="!isCustomBg" class="pointer-events-none fixed inset-0 z-0">
      <img
        :src="stageBgPpt"
        class="w-full h-full object-cover"
        alt=""
      />
      <div
        v-if="backdropTint !== 'transparent'"
        class="absolute inset-0 transition-colors duration-700"
        :style="{ backgroundColor: backdropTint, mixBlendMode: 'color' }"
      ></div>
    </div>

    <!-- Real-Time Uploaded Custom Background Image + Adaptive Scrim -->
    <Transition name="attr-luxury" mode="out-in">
      <div v-if="isCustomBg" :key="eventStore.stage?.bg_image_url" class="pointer-events-none fixed inset-0 z-0">
        <img
          :src="eventStore.stage?.bg_image_url"
          class="w-full h-full object-cover"
          alt="Stage Background"
        />
        <div
          class="absolute inset-0 transition-opacity duration-700"
          :style="{ background: `rgba(7, 10, 36, ${overlayOpacity})` }"
        ></div>
      </div>
    </Transition>

    <!-- PPT Concentric Orbit Rings + 4-Point Gold Starlight Sparkles -->
    <div class="pointer-events-none fixed inset-0 z-0 overflow-hidden">
      <svg
        class="absolute top-1/2 left-1/2 -translate-x-1/2 -translate-y-1/2 w-[92vmin] h-[92vmin] opacity-15"
        viewBox="0 0 600 600"
        fill="none"
      >
        <circle cx="300" cy="300" r="215" stroke="#B6C0EA" stroke-width="0.9" />
        <circle cx="300" cy="300" r="285" stroke="#F5CB5C" stroke-width="0.7" stroke-dasharray="4 6" />
      </svg>

      <!-- Asymmetrical 4-Pointed Sparkles matching PPT slide background -->
      <svg class="star-twinkle absolute top-[19%] left-[5.5%] w-5 h-5 text-[#FFF6C6]" viewBox="0 0 24 24" fill="currentColor" style="animation-delay: 0s">
        <path d="M12 1L14.3 9.7L23 12L14.3 14.3L12 23L9.7 14.3L1 12L9.7 9.7L12 1Z" />
      </svg>
      <svg class="star-twinkle absolute top-[21%] right-[5%] w-6 h-6 text-[#FFF6C6]" viewBox="0 0 24 24" fill="currentColor" style="animation-delay: 1.4s">
        <path d="M12 1L14.3 9.7L23 12L14.3 14.3L12 23L9.7 14.3L1 12L9.7 9.7L12 1Z" />
      </svg>
      <svg class="star-twinkle absolute top-[12%] right-[11%] w-3.5 h-3.5 text-[#B6C0EA]/80" viewBox="0 0 24 24" fill="currentColor" style="animation-delay: 2.3s">
        <path d="M12 1L14.3 9.7L23 12L14.3 14.3L12 23L9.7 14.3L1 12L9.7 9.7L12 1Z" />
      </svg>
      <svg class="star-twinkle absolute bottom-[19%] left-[5.2%] w-4 h-4 text-[#FFF6C6]" viewBox="0 0 24 24" fill="currentColor" style="animation-delay: 0.9s">
        <path d="M12 1L14.3 9.7L23 12L14.3 14.3L12 23L9.7 14.3L1 12L9.7 9.7L12 1Z" />
      </svg>
      <svg class="star-twinkle absolute bottom-[22%] right-[5.8%] w-5 h-5 text-[#FFF6C6]" viewBox="0 0 24 24" fill="currentColor" style="animation-delay: 2.1s">
        <path d="M12 1L14.3 9.7L23 12L14.3 14.3L12 23L9.7 14.3L1 12L9.7 9.7L12 1Z" />
      </svg>
    </div>

    <!-- Ceremonial Luma Veil + Masked Gold Light Sweep -->
    <div :key="sweepKey" class="pointer-events-none fixed inset-0 z-20 overflow-hidden">
      <div class="stage-veil-flash"></div>
      <div class="stage-curtain-sweep"></div>
      <div class="stage-curtain-sweep-secondary"></div>
    </div>

    <!-- Exact PPT Double Gold Frame & Metallic Diamond Corner Accents -->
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

    <!-- Hover-only Fullscreen Trigger (stays completely invisible in OBS Browser Source) -->
    <button
      @click="toggleFullscreen"
      class="fixed top-6 right-7 z-30 p-2 rounded-xl bg-white/10 hover:bg-white/20 text-[#FDE68A] opacity-0 hover:opacity-100 focus:opacity-100 transition-opacity"
      title="Layar Penuh (Fullscreen)"
    >
      <PhArrowsOut :size="18" weight="bold" />
    </button>

    <slot />
  </div>
</template>
