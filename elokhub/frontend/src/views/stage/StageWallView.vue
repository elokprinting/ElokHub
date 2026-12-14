<script setup lang="ts">
import { ref, onMounted, onUnmounted } from 'vue'
import { apiRequest } from '../../api/client'
import { useEventStore } from '../../stores/event'
import StageBackdrop from '../../components/StageBackdrop.vue'
import StageWallBoard from '../../components/StageWallBoard.vue'
import elokOfficialLogo from '../../assets/brand/elok_official_logo.png'
import type { WallConfig, WallSpotlightPayload } from '../../types/elok'

const eventStore = useEventStore()
const photos = ref<any[]>([])
const resolutions = ref<any[]>([])
const wallConfig = ref<WallConfig>({
  source_mode: 'ALL',
  animation_style: 'MORPH_ZOOM',
  interval_sec: 6,
  grid_limit: 8,
  allow_audience_spotlight: true,
})
const spotlight = ref<WallSpotlightPayload | null>(null)
const sweepKey = ref(0)
let syncTimer: number | null = null
let spotlightTimer: number | null = null
let prevPhotoCount = -1

async function loadWall() {
  try {
    const res = await apiRequest<{ photos: any[]; resolutions: any[]; config?: WallConfig }>('/api/public/wall')
    const nextPhotos = res.data.photos || []
    if (prevPhotoCount >= 0 && nextPhotos.length !== prevPhotoCount) {
      sweepKey.value++
    }
    prevPhotoCount = nextPhotos.length
    photos.value = nextPhotos
    resolutions.value = res.data.resolutions || []
    if (res.data.config) {
      wallConfig.value = res.data.config
    }
  } catch {
    // ignore transient error
  }
}

function triggerSpotlight(payload: WallSpotlightPayload) {
  if (!payload?.photo) return
  spotlight.value = payload
  sweepKey.value++
  if (spotlightTimer) clearTimeout(spotlightTimer)
  spotlightTimer = window.setTimeout(() => {
    spotlight.value = null
  }, 7500)
}

onMounted(async () => {
  await Promise.all([loadWall(), eventStore.fetchEventInfo()])
  sweepKey.value++
  eventStore.connectSSE({
    onWallUpdated: loadWall,
    onSettingsUpdated: () => {
      eventStore.fetchEventInfo()
      loadWall()
    },
    onStageUpdated: () => eventStore.fetchEventInfo(),
    onWallSpotlight: triggerSpotlight,
  })
  syncTimer = window.setInterval(loadWall, 15000)
})

onUnmounted(() => {
  if (syncTimer) clearInterval(syncTimer)
  if (spotlightTimer) clearTimeout(spotlightTimer)
})
</script>

<template>
  <StageBackdrop :sweep-key="sweepKey">
    <header class="relative z-10 flex flex-wrap items-center justify-between gap-4 px-4 pt-1 pr-12">
      <div class="flex items-center gap-3.5 lux-down" style="--d: 180ms">
        <img
          :src="elokOfficialLogo"
          alt="Elok Creative Indonesia · Elok Printing"
          class="h-8 md:h-9 w-auto object-contain shrink-0"
        />
        <div class="pl-3 border-l border-[#F5CB5C]/45">
          <div class="text-[11px] font-bold tracking-[0.2em] uppercase text-[#F6D268]">ANNUAL MEETING 2027</div>
          <h1 class="font-ppt-serif gold-metallic-shimmer text-xl md:text-2xl font-bold leading-tight">
            Live Photo Wall &amp; Resolusi 2027
          </h1>
        </div>
      </div>

      <div class="lux-down px-4 py-2 rounded-2xl bg-[#090D30]/85 border border-[#F5CB5C]/65 text-sm font-bold text-[#FDE68A] tabular-nums" style="--d: 260ms">
        {{ photos.length }} Momen · {{ resolutions.length }} Resolusi
      </div>
    </header>

    <main class="relative z-10 flex-1 flex flex-col justify-center px-4 py-4">
      <StageWallBoard
        :photos="photos"
        :resolutions="resolutions"
        :config="wallConfig"
        :spotlight="spotlight"
        @clear-spotlight="spotlight = null"
      />
    </main>
  </StageBackdrop>
</template>
