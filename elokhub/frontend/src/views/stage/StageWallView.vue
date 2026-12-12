<script setup lang="ts">
import { ref, onMounted, onUnmounted } from 'vue'
import { apiRequest } from '../../api/client'
import { useEventStore } from '../../stores/event'
import StageBackdrop from '../../components/StageBackdrop.vue'
import { PhSparkle, PhAperture } from '@phosphor-icons/vue'

const eventStore = useEventStore()
const photos = ref<any[]>([])
const resolutions = ref<any[]>([])
const resIdx = ref(0)
const sweepKey = ref(0)
const xpansionLetters = ['X', 'P', 'A', 'N', 'S', 'I', 'O', 'N']
let rotTimer: number | null = null
let syncTimer: number | null = null
let prevPhotoCount = -1

async function loadWall() {
  try {
    const res = await apiRequest<{ photos: any[]; resolutions: any[] }>('/api/public/wall')
    const nextPhotos = res.data.photos || []
    if (prevPhotoCount >= 0 && nextPhotos.length !== prevPhotoCount) {
      sweepKey.value++
    }
    prevPhotoCount = nextPhotos.length
    photos.value = nextPhotos
    resolutions.value = res.data.resolutions || []
  } catch {
    // ignore transient error
  }
}

onMounted(async () => {
  await Promise.all([loadWall(), eventStore.fetchEventInfo()])
  sweepKey.value++
  eventStore.connectSSE({ onWallUpdated: loadWall, onSettingsUpdated: loadWall, onStageUpdated: () => eventStore.fetchEventInfo() })
  rotTimer = window.setInterval(() => {
    if (resolutions.value.length > 0) {
      resIdx.value = (resIdx.value + 1) % resolutions.value.length
    }
  }, 6000)
  syncTimer = window.setInterval(loadWall, 15000)
})

onUnmounted(() => {
  if (rotTimer) clearInterval(rotTimer)
  if (syncTimer) clearInterval(syncTimer)
})
</script>

<template>
  <StageBackdrop :sweep-key="sweepKey">
    <header class="relative z-10 flex flex-wrap items-center justify-between gap-4 px-4 pt-1 pr-12">
      <div class="flex items-center gap-3 lux-down" style="--d: 180ms">
        <div class="w-11 h-11 rounded-2xl bg-gradient-to-br from-[#F5CB5C]/30 to-white/10 border border-[#F5CB5C]/65 flex items-center justify-center text-[#FDE68A] shrink-0">
          <PhAperture :size="26" weight="duotone" />
        </div>
        <div>
          <div class="flex items-center gap-1.5 text-xs font-extrabold tracking-widest uppercase text-[#FDE68A]">
            <span>ELOK 2027 ·</span>
            <span class="inline-flex items-center gap-0.5" style="perspective: 600px">
              <span
                v-for="(ch, idx) in xpansionLetters"
                :key="'wl-' + ch + idx"
                class="xpansion-char gold-metallic-shimmer inline-block"
                :style="{ '--ld': `${380 + idx * 100}ms`, '--wd': `${1900 + idx * 150}ms` }"
              >
                {{ ch }}
              </span>
            </span>
          </div>
          <h1 class="gold-metallic-shimmer text-2xl md:text-3xl font-extrabold">
            Live Photo Wall &amp; Resolusi 2027
          </h1>
        </div>
      </div>

      <div class="lux-down px-4 py-2 rounded-2xl bg-[#090D30]/85 border border-[#F5CB5C]/65 text-sm font-bold text-[#FDE68A] tabular-nums" style="--d: 260ms">
        {{ photos.length }} Momen · {{ resolutions.length }} Resolusi
      </div>
    </header>

    <main class="relative z-10 flex-1 flex flex-col justify-center px-4 py-6" style="perspective: 1400px">
      <Transition name="stage-grand" mode="out-in">
        <div
          v-if="photos.length === 0"
          key="wall-empty"
          class="my-auto max-w-2xl mx-auto p-10 rounded-3xl bg-[#090D30]/75 border border-[#F5CB5C]/50 text-center space-y-4 card-sheen"
        >
          <div class="relative inline-flex items-center justify-center">
            <div
              class="xpansion-halo pointer-events-none absolute -inset-6 rounded-full blur-2xl"
              style="background: radial-gradient(circle, rgba(245, 203, 92, 0.3), transparent 72%)"
            ></div>
            <PhAperture :size="56" weight="duotone" class="lux-zoom relative text-[#F5CB5C]" style="--d: 320ms" />
          </div>
          <h2 class="lux-rise gold-metallic-shimmer text-2xl md:text-3xl font-extrabold" style="--d: 520ms">
            Belum Ada Foto di Photo Wall
          </h2>
          <div class="lux-line h-0.5 w-48 mx-auto bg-gradient-to-r from-transparent via-[#F5CB5C] to-transparent" style="--d: 720ms"></div>
          <p class="lux-rise text-sm md:text-base text-[#E8EEFF]" style="--d: 880ms">
            Ambil momen melalui menu <strong>Instan</strong> di HP peserta atau unggah dokumentasi melalui Mode Panitia peran <strong>Tim Dokumentasi</strong>.
          </p>
        </div>

        <div v-else key="wall-grid" class="grid grid-cols-2 md:grid-cols-4 gap-5 my-auto">
          <div
            v-for="(ph, idx) in photos.slice(0, 8)"
            :key="ph.id"
            class="lux-zoom card-sheen rounded-3xl bg-white/10 backdrop-blur-md p-2.5 border border-[#F5CB5C]/30 shadow-2xl"
            :style="{ '--d': `${320 + idx * 120}ms` }"
          >
            <img :src="ph.url" class="w-full aspect-square object-cover rounded-2xl" />
            <div class="pt-2.5 px-1">
              <div class="text-xs font-bold text-[#FDE68A] truncate">{{ ph.uploader_name }} · {{ ph.uploader_division }}</div>
              <div v-if="ph.caption" class="text-xs text-white/90 truncate mt-0.5">{{ ph.caption }}</div>
            </div>
          </div>
        </div>
      </Transition>
    </main>

    <footer class="relative z-10 px-4 space-y-3 pb-1">
      <Transition name="attr-luxury" mode="out-in">
        <div
          v-if="resolutions.length > 0"
          :key="resIdx"
          class="card-sheen p-4 rounded-2xl bg-[#090D30]/85 border border-[#F5CB5C]/65 flex items-center gap-3 shadow-lg"
        >
          <PhSparkle :size="26" weight="duotone" class="text-[#FDE68A] shrink-0" />
          <div class="min-w-0">
            <div class="text-xs font-bold text-[#FDE68A] uppercase">
              Resolusi 2027 — {{ resolutions[resIdx]?.full_name }} ({{ resolutions[resIdx]?.division }})
            </div>
            <p class="text-base md:text-lg font-bold truncate mt-0.5">"{{ resolutions[resIdx]?.content }}"</p>
          </div>
        </div>
      </Transition>
      <div class="text-center text-xs tracking-widest uppercase text-[#FFF1B8]/80">
        ELOK CREATIVE INDONESIA · ELOK PRINTING · ANNUAL MEETING 2027
      </div>
    </footer>
  </StageBackdrop>
</template>
