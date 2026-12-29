<script setup lang="ts">
import { computed } from 'vue'
import { useRoute, RouterLink } from 'vue-router'
import { useTheme } from '../composables/useTheme'
import {
  PhCube,
  PhCalendarStar,
  PhAperture,
  PhImages,
  PhTrophy,
} from '@phosphor-icons/vue'

const route = useRoute()
const { isDark } = useTheme()

const is3DHome = computed(
  () => route.path === '/' || route.path === '/ruang-3d' || route.path.startsWith('/p/')
)

const useDarkDock = computed(() => isDark.value)

const isActive = (path: string) => {
  if (path === '/') return is3DHome.value
  return route.path === path
}
</script>

<template>
  <div class="fixed bottom-dock-safe inset-x-0 z-40 px-2.5 sm:px-6 flex justify-center pointer-events-none">
    <nav
      class="pointer-events-auto w-full max-w-md sm:max-w-lg md:max-w-xl rounded-full px-2 sm:px-4 py-1.5 grid grid-cols-5 items-center transition-colors duration-300"
      :class="
        useDarkDock
          ? 'kestrel-glass shadow-[0_14px_36px_rgba(0,0,0,0.55)]'
          : 'bg-white/95 backdrop-blur-md border border-[#DCDFF2] shadow-[0_12px_34px_rgba(43,9,66,0.14)]'
      "
    >
      <RouterLink
        to="/"
        class="flex flex-col items-center gap-0.5 py-1 rounded-2xl transition-all duration-300"
        :class="
          isActive('/')
            ? useDarkDock
              ? 'text-[#FFCB80] font-extrabold scale-105'
              : 'text-[#661190] font-extrabold scale-105'
            : useDarkDock
              ? 'text-zinc-400 hover:text-white'
              : 'text-[#6B5B7B]'
        "
      >
        <div
          class="w-8 h-6 sm:h-7 rounded-xl flex items-center justify-center transition-all duration-300"
          :class="
            isActive('/')
              ? useDarkDock
                ? 'bg-white/14 text-[#FFCB80]'
                : 'bg-[#F3E8FF] text-[#661190]'
              : ''
          "
        >
          <PhCube :size="19" :weight="isActive('/') ? 'fill' : 'duotone'" />
        </div>
        <span class="text-[10px] sm:text-[11px] leading-none">Denah</span>
      </RouterLink>

      <RouterLink
        to="/rundown"
        class="flex flex-col items-center gap-0.5 py-1 rounded-2xl transition-all duration-300"
        :class="
          isActive('/rundown')
            ? useDarkDock
              ? 'text-[#FFCB80] font-extrabold scale-105'
              : 'text-[#661190] font-extrabold scale-105'
            : useDarkDock
              ? 'text-zinc-400 hover:text-white'
              : 'text-[#6B5B7B]'
        "
      >
        <div
          class="w-8 h-6 sm:h-7 rounded-xl flex items-center justify-center transition-all duration-300"
          :class="
            isActive('/rundown')
              ? useDarkDock
                ? 'bg-white/14 text-[#FFCB80]'
                : 'bg-[#F3E8FF] text-[#661190]'
              : ''
          "
        >
          <PhCalendarStar :size="19" :weight="isActive('/rundown') ? 'fill' : 'duotone'" />
        </div>
        <span class="text-[10px] sm:text-[11px] leading-none">Rundown</span>
      </RouterLink>

      <div class="flex items-center justify-center">
        <div class="relative -mt-3 sm:-mt-4 flex items-center justify-center">
          <span aria-hidden="true" class="elok-halo absolute -inset-1 rounded-full elok-purple-grad blur-md"></span>
          <RouterLink
            to="/instan"
            title="Kamera Instan"
            aria-label="Kamera Instan"
            class="relative w-12 h-12 sm:w-auto sm:h-auto sm:px-4 sm:py-2.5 rounded-full elok-purple-grad text-white shadow-[0_10px_24px_rgba(145,28,203,0.42)] active:scale-95 transition-transform duration-200 flex items-center justify-center sm:gap-1.5 leading-none"
          >
            <PhAperture :size="22" weight="duotone" class="block shrink-0" />
            <span class="hidden sm:inline text-xs font-extrabold tracking-wide">Instan</span>
          </RouterLink>
        </div>
      </div>

      <RouterLink
        to="/galeri"
        class="flex flex-col items-center gap-0.5 py-1 rounded-2xl transition-all duration-300"
        :class="
          isActive('/galeri')
            ? useDarkDock
              ? 'text-[#FFCB80] font-extrabold scale-105'
              : 'text-[#661190] font-extrabold scale-105'
            : useDarkDock
              ? 'text-zinc-400 hover:text-white'
              : 'text-[#6B5B7B]'
        "
      >
        <div
          class="w-8 h-6 sm:h-7 rounded-xl flex items-center justify-center transition-all duration-300"
          :class="
            isActive('/galeri')
              ? useDarkDock
                ? 'bg-white/14 text-[#FFCB80]'
                : 'bg-[#F3E8FF] text-[#661190]'
              : ''
          "
        >
          <PhImages :size="19" :weight="isActive('/galeri') ? 'fill' : 'duotone'" />
        </div>
        <span class="text-[10px] sm:text-[11px] leading-none">Galeri</span>
      </RouterLink>

      <RouterLink
        to="/quiz"
        class="flex flex-col items-center gap-0.5 py-1 rounded-2xl transition-all duration-300"
        :class="
          isActive('/quiz')
            ? useDarkDock
              ? 'text-[#FFCB80] font-extrabold scale-105'
              : 'text-[#661190] font-extrabold scale-105'
            : useDarkDock
              ? 'text-zinc-400 hover:text-white'
              : 'text-[#6B5B7B]'
        "
      >
        <div
          class="w-8 h-6 sm:h-7 rounded-xl flex items-center justify-center transition-all duration-300"
          :class="
            isActive('/quiz')
              ? useDarkDock
                ? 'bg-white/14 text-[#FFCB80]'
                : 'bg-[#F3E8FF] text-[#661190]'
              : ''
          "
        >
          <PhTrophy :size="19" :weight="isActive('/quiz') ? 'fill' : 'duotone'" />
        </div>
        <span class="text-[10px] sm:text-[11px] leading-none">Quiz</span>
      </RouterLink>
    </nav>
  </div>
</template>
