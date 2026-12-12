<script setup lang="ts">
import { useRoute, RouterLink } from 'vue-router'
import {
  PhIdentificationBadge,
  PhCalendarStar,
  PhAperture,
  PhImages,
  PhTrophy,
} from '@phosphor-icons/vue'

const route = useRoute()
const isActive = (path: string) => route.path === path
</script>

<template>
  <nav
    class="fixed bottom-3 left-1/2 -translate-x-1/2 w-[calc(100%-1.5rem)] max-w-md z-40 rounded-2xl bg-white/95 backdrop-blur-md border border-[#DCDFF2] shadow-[0_10px_30px_rgba(43,9,66,0.12)] px-2 py-2 flex items-center justify-around"
  >
    <RouterLink
      to="/"
      class="flex flex-col items-center gap-0.5 px-2.5 py-1 rounded-xl transition-colors"
      :class="isActive('/') ? 'text-[#661190] bg-[#F3E8FF]/70 font-bold' : 'text-[#6B5B7B]'"
    >
      <PhIdentificationBadge :size="22" weight="duotone" />
      <span class="text-[11px]">Pass</span>
    </RouterLink>

    <RouterLink
      to="/rundown"
      class="flex flex-col items-center gap-0.5 px-2.5 py-1 rounded-xl transition-colors"
      :class="isActive('/rundown') ? 'text-[#661190] bg-[#F3E8FF]/70 font-bold' : 'text-[#6B5B7B]'"
    >
      <PhCalendarStar :size="22" weight="duotone" />
      <span class="text-[11px]">Rundown</span>
    </RouterLink>

    <RouterLink
      to="/instan"
      class="-mt-6 flex flex-col items-center justify-center px-3.5 py-2.5 rounded-2xl elok-purple-grad text-white shadow-[0_8px_20px_rgba(145,28,203,0.38)] active:scale-95 transition-transform"
    >
      <PhAperture :size="24" weight="duotone" />
      <span class="text-[10px] font-bold tracking-wide mt-0.5">Instan</span>
    </RouterLink>

    <RouterLink
      to="/galeri"
      class="flex flex-col items-center gap-0.5 px-2.5 py-1 rounded-xl transition-colors"
      :class="isActive('/galeri') ? 'text-[#661190] bg-[#F3E8FF]/70 font-bold' : 'text-[#6B5B7B]'"
    >
      <PhImages :size="22" weight="duotone" />
      <span class="text-[11px]">Galeri</span>
    </RouterLink>

    <RouterLink
      to="/quiz"
      class="flex flex-col items-center gap-0.5 px-2.5 py-1 rounded-xl transition-colors"
      :class="isActive('/quiz') ? 'text-[#661190] bg-[#F3E8FF]/70 font-bold' : 'text-[#6B5B7B]'"
    >
      <PhTrophy :size="22" weight="duotone" />
      <span class="text-[11px]">Quiz</span>
    </RouterLink>
  </nav>
</template>
