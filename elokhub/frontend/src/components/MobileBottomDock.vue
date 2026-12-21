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

const useDarkDock = computed(() => is3DHome.value && isDark.value)

const isActive = (path: string) => {
  if (path === '/') return is3DHome.value
  return route.path === path
}
</script>

<template>
  <div class="fixed bottom-dock-safe inset-x-0 z-40 px-2.5 sm:px-6 flex justify-center pointer-events-none">
    <nav
      class="pointer-events-auto w-full max-w-md sm:max-w-lg md:max-w-xl rounded-full px-3 sm:px-5 py-1.5 flex items-center justify-around transition-colors duration-300"
      :class="
        useDarkDock
          ? 'kestrel-glass shadow-[0_14px_36px_rgba(0,0,0,0.55)]'
          : 'bg-white/95 backdrop-blur-md border border-[#DCDFF2] shadow-[0_12px_34px_rgba(43,9,66,0.14)]'
      "
    >
      <RouterLink
        to="/"
        class="flex flex-col items-center gap-0.5 px-2.5 py-1 rounded-2xl transition-all duration-300 min-w-[54px]"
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
          class="w-8 h-7 rounded-xl flex items-center justify-center transition-all duration-300"
          :class="
            isActive('/')
              ? useDarkDock
                ? 'bg-white/14 text-[#FFCB80]'
                : 'bg-[#F3E8FF] text-[#661190]'
              : ''
          "
        >
          <PhCube :size="20" :weight="isActive('/') ? 'fill' : 'duotone'" />
        </div>
        <span class="text-[11px] leading-none">Ruang 3D</span>
      </RouterLink>

      <RouterLink
        to="/rundown"
        class="flex flex-col items-center gap-0.5 px-2.5 py-1 rounded-2xl transition-all duration-300 min-w-[54px]"
        :class="
          isActive('/rundown')
            ? 'text-[#661190] font-extrabold scale-105'
            : useDarkDock
              ? 'text-zinc-400 hover:text-white'
              : 'text-[#6B5B7B]'
        "
      >
        <div
          class="w-8 h-7 rounded-xl flex items-center justify-center transition-all duration-300"
          :class="isActive('/rundown') ? 'bg-[#F3E8FF] text-[#661190]' : ''"
        >
          <PhCalendarStar :size="20" :weight="isActive('/rundown') ? 'fill' : 'duotone'" />
        </div>
        <span class="text-[11px] leading-none">Rundown</span>
      </RouterLink>

      <div class="relative -mt-4">
        <span aria-hidden="true" class="elok-halo absolute -inset-1 rounded-full elok-purple-grad blur-md"></span>
        <RouterLink
          to="/instan"
          class="relative px-4 py-2.5 rounded-full elok-purple-grad text-white shadow-[0_10px_24px_rgba(145,28,203,0.42)] active:scale-95 transition-all duration-300 flex items-center gap-1.5"
        >
          <PhAperture :size="20" weight="duotone" class="elok-float" />
          <span class="text-xs font-extrabold tracking-wide">Instan</span>
        </RouterLink>
      </div>

      <RouterLink
        to="/galeri"
        class="flex flex-col items-center gap-0.5 px-2.5 py-1 rounded-2xl transition-all duration-300 min-w-[54px]"
        :class="
          isActive('/galeri')
            ? 'text-[#661190] font-extrabold scale-105'
            : useDarkDock
              ? 'text-zinc-400 hover:text-white'
              : 'text-[#6B5B7B]'
        "
      >
        <div
          class="w-8 h-7 rounded-xl flex items-center justify-center transition-all duration-300"
          :class="isActive('/galeri') ? 'bg-[#F3E8FF] text-[#661190]' : ''"
        >
          <PhImages :size="20" :weight="isActive('/galeri') ? 'fill' : 'duotone'" />
        </div>
        <span class="text-[11px] leading-none">Galeri</span>
      </RouterLink>

      <RouterLink
        to="/quiz"
        class="flex flex-col items-center gap-0.5 px-2.5 py-1 rounded-2xl transition-all duration-300 min-w-[54px]"
        :class="
          isActive('/quiz')
            ? 'text-[#661190] font-extrabold scale-105'
            : useDarkDock
              ? 'text-zinc-400 hover:text-white'
              : 'text-[#6B5B7B]'
        "
      >
        <div
          class="w-8 h-7 rounded-xl flex items-center justify-center transition-all duration-300"
          :class="isActive('/quiz') ? 'bg-[#F3E8FF] text-[#661190]' : ''"
        >
          <PhTrophy :size="20" :weight="isActive('/quiz') ? 'fill' : 'duotone'" />
        </div>
        <span class="text-[11px] leading-none">Quiz</span>
      </RouterLink>
    </nav>
  </div>
</template>
