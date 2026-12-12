<script setup lang="ts">
import { PhArrowsOut } from '@phosphor-icons/vue'

defineProps<{
  sweepKey: number
}>()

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
    class="min-h-screen w-full relative overflow-hidden text-white select-none flex flex-col justify-between p-6 md:p-10"
    style="background: radial-gradient(circle at 18% 22%, #4A1985 0%, #192260 45%, #070A24 100%)"
  >
    <!-- Ambient Living Spotlight & Starlight Orbs -->
    <div class="pointer-events-none fixed inset-0 overflow-hidden">
      <div class="ambient-orb-1 absolute -top-28 -left-24 w-[520px] h-[520px] rounded-full bg-[#911CCB]/30 blur-[120px]"></div>
      <div class="ambient-orb-2 absolute -bottom-32 -right-24 w-[560px] h-[560px] rounded-full bg-[#F5CB5C]/15 blur-[135px]"></div>
      <div class="ambient-orb-3 absolute top-1/2 left-1/2 -translate-x-1/2 -translate-y-1/2 w-[660px] h-[380px] rounded-full bg-[#2563EB]/16 blur-[125px]"></div>

      <span class="star-twinkle absolute top-16 left-[14%] w-2 h-2 rotate-45 bg-[#FFF1B8]/75" style="animation-delay: 0s"></span>
      <span class="star-twinkle absolute top-28 right-[18%] w-2.5 h-2.5 rotate-45 bg-[#F5CB5C]/85" style="animation-delay: 1.4s"></span>
      <span class="star-twinkle absolute bottom-24 left-[22%] w-1.5 h-1.5 rotate-45 bg-white/65" style="animation-delay: 2.6s"></span>
      <span class="star-twinkle absolute bottom-28 right-[26%] w-2 h-2 rotate-45 bg-[#FFF1B8]/75" style="animation-delay: 0.9s"></span>
      <span class="star-twinkle absolute top-1/2 left-[8%] w-2 h-2 rotate-45 bg-[#F5CB5C]/70" style="animation-delay: 1.9s"></span>
      <span class="star-twinkle absolute top-1/3 right-[9%] w-1.5 h-1.5 rotate-45 bg-white/60" style="animation-delay: 3.1s"></span>
    </div>

    <!-- Ceremonial Luma Veil + Masked Gold Light Sweep -->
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

    <slot />
  </div>
</template>
