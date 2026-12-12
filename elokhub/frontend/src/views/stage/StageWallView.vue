<script setup lang="ts">
import { ref, onMounted, onUnmounted } from 'vue'
import { apiRequest } from '../../api/client'
import { useEventStore } from '../../stores/event'
import { PhSparkle, PhAperture } from '@phosphor-icons/vue'

const eventStore = useEventStore()
const photos = ref<any[]>([])
const resolutions = ref<any[]>([])
const resIdx = ref(0)
let rotTimer: number | null = null
let syncTimer: number | null = null

async function loadWall() {
  try {
    const res = await apiRequest<{ photos: any[]; resolutions: any[] }>('/api/public/wall')
    photos.value = res.data.photos
    resolutions.value = res.data.resolutions
  } catch {
    // ignore transient error
  }
}

onMounted(async () => {
  await loadWall()
  eventStore.connectSSE({ onWallUpdated: loadWall, onSettingsUpdated: loadWall })
  rotTimer = window.setInterval(() => {
    if (resolutions.value.length > 0) {
      resIdx.value = (resIdx.value + 1) % resolutions.value.length
    }
  }, 6000)
  syncTimer = window.setInterval(loadWall, 3000)
})

onUnmounted(() => {
  if (rotTimer) clearInterval(rotTimer)
  if (syncTimer) clearInterval(syncTimer)
})
</script>

<template>
  <div class="min-h-screen elok-deep-grad text-white p-8 flex flex-col justify-between">
    <div class="flex items-center justify-between">
      <div class="flex items-center gap-3">
        <div class="w-11 h-11 rounded-2xl bg-white/15 flex items-center justify-center text-[#FDE68A]">
          <PhAperture :size="26" weight="duotone" />
        </div>
        <div>
          <div class="text-xs font-bold tracking-widest uppercase text-[#FDE68A]">ELOK 2027 · XPANSION</div>
          <h1 class="text-2xl font-extrabold">Live Photo Wall &amp; Resolusi 2027</h1>
        </div>
      </div>
      <div class="px-4 py-2 rounded-2xl bg-white/10 text-sm font-bold">
        {{ photos.length }} Momen · {{ resolutions.length }} Resolusi
      </div>
    </div>

    <!-- Photo Grid -->
    <div v-if="photos.length === 0" class="my-auto max-w-2xl mx-auto p-10 rounded-3xl bg-white/10 border border-[#FDE68A]/40 text-center space-y-3">
      <PhAperture :size="52" weight="duotone" class="mx-auto text-[#FDE68A]" />
      <h2 class="text-2xl font-extrabold text-[#FDE68A]">Belum Ada Foto di Photo Wall</h2>
      <p class="text-sm text-[#E9D5FF]">
        Ambil momen melalui menu <strong>Instan</strong> di HP peserta atau unggah dokumentasi melalui Mode Panitia tab <strong>Materi, Video &amp; Galeri</strong>.
      </p>
    </div>
    <div v-else class="grid grid-cols-2 md:grid-cols-4 gap-5 my-6">
      <div
        v-for="ph in photos.slice(0, 8)"
        :key="ph.id"
        class="rounded-3xl bg-white/10 backdrop-blur-md p-2.5 border border-white/15 shadow-lg"
      >
        <img :src="ph.url" class="w-full aspect-square object-cover rounded-2xl" />
        <div class="pt-2 px-1">
          <div class="text-xs font-bold text-[#FDE68A] truncate">{{ ph.uploader_name }} · {{ ph.uploader_division }}</div>
          <div v-if="ph.caption" class="text-xs text-white/90 truncate mt-0.5">{{ ph.caption }}</div>
        </div>
      </div>
    </div>

    <!-- Resolution Ticker -->
    <div
      v-if="resolutions.length > 0"
      class="p-5 rounded-3xl bg-white/10 border border-[#FDE68A]/40 flex items-center justify-between gap-4"
    >
      <div class="flex items-center gap-3 min-w-0">
        <PhSparkle :size="28" weight="duotone" class="text-[#FDE68A] shrink-0" />
        <div class="min-w-0">
          <div class="text-xs font-bold text-[#FDE68A] uppercase">
            Resolusi 2027 — {{ resolutions[resIdx]?.full_name }} ({{ resolutions[resIdx]?.division }})
          </div>
          <p class="text-lg font-bold truncate mt-0.5">"{{ resolutions[resIdx]?.content }}"</p>
        </div>
      </div>
    </div>
  </div>
</template>
