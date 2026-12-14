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
  <div class="fixed bottom-dock-safe inset-x-0 z-40 px-2.5 sm:px-6 flex justify-center pointer-events-none">
    <nav
      class="pointer-events-auto w-full max-w-md sm:max-w-lg md:max-w-xl rounded-full bg-white/95 backdrop-blur-md border border-[#DCDFF2] shadow-[0_12px_34px_rgba(43,9,66,0.14)] px-3 sm:px-5 py-2 flex items-center justify-around"
    >
    <RouterLink
      to="/"
      class="flex flex-col items-center gap-0.5 px-2.5 py-1 rounded-2xl transition-all duration-400 min-w-[54px]"
      :class="isActive('/') ? 'text-[#661190] font-extrabold scale-105' : 'text-[#6B5B7B]'"
    >
      <div
        class="w-8 h-7 rounded-xl flex items-center justify-center transition-all duration-400"
        :class="isActive('/') ? 'bg-[#F3E8FF] text-[#661190]' : ''"
      >
        <PhIdentificationBadge :size="20" :weight="isActive('/') ? 'fill' : 'duotone'" />
      </div>
      <span class="text-[11px] leading-none">Pass</span>
    </RouterLink>

    <RouterLink
      to="/rundown"
      class="flex flex-col items-center gap-0.5 px-2.5 py-1 rounded-2xl transition-all duration-400 min-w-[54px]"
      :class="isActive('/rundown') ? 'text-[#661190] font-extrabold scale-105' : 'text-[#6B5B7B]'"
    >
      <div
        class="w-8 h-7 rounded-xl flex items-center justify-center transition-all duration-400"
        :class="isActive('/rundown') ? 'bg-[#F3E8FF] text-[#661190]' : ''"
      >
        <PhCalendarStar :size="20" :weight="isActive('/rundown') ? 'fill' : 'duotone'" />
      </div>
      <span class="text-[11px] leading-none">Rundown</span>
    </RouterLink>

    <RouterLink
      to="/instan"
      class="-mt-5 px-4 py-2.5 rounded-full elok-purple-grad text-white shadow-[0_10px_24px_rgba(145,28,203,0.42)] active:scale-95 transition-all duration-400 flex items-center gap-1.5"
    >
      <PhAperture :size="20" weight="duotone" />
      <span class="text-xs font-extrabold tracking-wide">Instan</span>
    </RouterLink>

    <RouterLink
      to="/galeri"
      class="flex flex-col items-center gap-0.5 px-2.5 py-1 rounded-2xl transition-all duration-400 min-w-[54px]"
      :class="isActive('/galeri') ? 'text-[#661190] font-extrabold scale-105' : 'text-[#6B5B7B]'"
    >
      <div
        class="w-8 h-7 rounded-xl flex items-center justify-center transition-all duration-400"
        :class="isActive('/galeri') ? 'bg-[#F3E8FF] text-[#661190]' : ''"
      >
        <PhImages :size="20" :weight="isActive('/galeri') ? 'fill' : 'duotone'" />
      </div>
      <span class="text-[11px] leading-none">Galeri</span>
    </RouterLink>

    <RouterLink
      to="/quiz"
      class="flex flex-col items-center gap-0.5 px-2.5 py-1 rounded-2xl transition-all duration-400 min-w-[54px]"
      :class="isActive('/quiz') ? 'text-[#661190] font-extrabold scale-105' : 'text-[#6B5B7B]'"
    >
      <div
        class="w-8 h-7 rounded-xl flex items-center justify-center transition-all duration-400"
        :class="isActive('/quiz') ? 'bg-[#F3E8FF] text-[#661190]' : ''"
      >
        <PhTrophy :size="20" :weight="isActive('/quiz') ? 'fill' : 'duotone'" />
      </div>
      <span class="text-[11px] leading-none">Quiz</span>
    </RouterLink>
  </nav>
  </div>
</template>
