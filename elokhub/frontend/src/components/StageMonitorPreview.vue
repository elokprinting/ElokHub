<script setup lang="ts">
import { computed, ref, watch, onUnmounted } from 'vue'
import { isLocalVideoUrl, getLocalStageVideoBlob } from '../utils/localStageVideo'
import stageBgPpt from '../assets/brand/stage_bg_ppt.png'
import elokOfficialLogo from '../assets/brand/elok_official_logo.png'
import xpansionHeroImg from '../assets/brand/xpansion_hero.png'

const props = defineProps<{
  mode: string
  modeLabel: string
  isProgram?: boolean
  blackout?: boolean
  projectorBadge?: string
  slide?: any | null
  slideNum?: number
  totalSlides?: number
  deckTitle?: string
  activeSessionLabel: string
  activeRundown?: any | null
  nextRundown?: any | null
  timerTitle?: string
  timerRunning?: boolean
  formattedTime: string
  timerProgressPct: number
  timerStatusLabel: string
  hideStageTimer?: boolean
  flashCueText?: string
  bgPreset: string
  bgImageURL: string
  bgOverlayAlpha: number
  bgGradient: string
  bgTint: string
  launchKicker: string
  launchStep: number
  launchTitle: string
  launchLogoURL?: string
  customBadge: string
  customTitle: string
  customSubtitle: string
  wallPhotos: number
  wallResolutions: number
  quizStatusLabel: string
  quizQuestionText?: string
  videoUrl?: string
  videoTitle?: string
  videoStatus?: string
}>()

const isFullBleed = computed(
  () =>
    (props.mode === 'PPT_SLIDE' && props.slide?.layout_hint === 'FULL_IMAGE' && Boolean(props.slide?.image_url)) ||
    props.mode === 'VIDEO'
)

const previewVideoRef = ref<HTMLVideoElement | null>(null)
const resolvedPreviewVideoSrc = ref('')
let activeBlobUrl = ''

function clearPreviewBlob() {
  if (activeBlobUrl) {
    URL.revokeObjectURL(activeBlobUrl)
    activeBlobUrl = ''
  }
}

watch(
  () => [props.mode, props.videoUrl] as const,
  async ([mode, rawUrl]) => {
    if (mode !== 'VIDEO' || !rawUrl) {
      clearPreviewBlob()
      resolvedPreviewVideoSrc.value = ''
      return
    }
    if (isLocalVideoUrl(rawUrl)) {
      const blob = await getLocalStageVideoBlob(rawUrl)
      clearPreviewBlob()
      if (blob) {
        activeBlobUrl = URL.createObjectURL(blob)
        resolvedPreviewVideoSrc.value = activeBlobUrl
      } else {
        resolvedPreviewVideoSrc.value = ''
      }
    } else {
      clearPreviewBlob()
      resolvedPreviewVideoSrc.value = rawUrl
    }
  },
  { immediate: true }
)

function onPreviewVideoLoaded() {
  const el = previewVideoRef.value
  if (!el) return
  if (props.isProgram && props.videoStatus === 'PLAYING' && isLocalVideoUrl(props.videoUrl)) {
    el.play().catch(() => {})
    return
  }
  // Seek slightly past frame 0 (which is often pure black fade-in) to show a real visual thumbnail
  if (Number.isFinite(el.duration) && el.duration > 1 && el.currentTime < 0.2) {
    try {
      el.currentTime = Math.min(2.0, el.duration * 0.15)
    } catch {
      // ignore
    }
  }
}

watch(
  () => [props.isProgram, props.videoStatus, resolvedPreviewVideoSrc.value] as const,
  ([isProg, status, src]) => {
    const el = previewVideoRef.value
    if (!el || !src) return
    if (isProg && status === 'PLAYING' && isLocalVideoUrl(props.videoUrl)) {
      el.play().catch(() => {})
    } else if (!el.paused) {
      el.pause()
    }
  }
)

onUnmounted(() => {
  clearPreviewBlob()
})
</script>

<template>
  <div
    class="stage-ppt-theme w-full aspect-video max-h-full rounded-xl flex flex-col justify-between text-white relative overflow-hidden transition-all"
    :class="[
      isFullBleed ? 'p-0 bg-[#060818]' : 'p-2.5 sm:p-3',
      isProgram ? 'ring-2 ring-rose-500/80' : 'ring-1 ring-white/25',
    ]"
    :style="isFullBleed ? undefined : { background: bgGradient }"
  >
    <div
      v-if="blackout"
      class="absolute inset-0 z-30 bg-[#03050C]/95 flex flex-col items-center justify-center gap-1.5 text-center px-3"
    >
      <span class="px-2.5 py-0.5 rounded-full bg-rose-600/90 text-white text-[9px] font-black tracking-widest uppercase">
        BLACKOUT AKTIF
      </span>
      <span class="text-[10px] text-zinc-400 font-semibold">
        Layar {{ projectorBadge || 'Proyektor' }} sedang digelapkan
      </span>
    </div>

    <template v-if="!isFullBleed">
      <template v-if="bgPreset === 'CUSTOM_IMAGE' && bgImageURL">
        <img :src="bgImageURL" class="absolute inset-0 w-full h-full object-cover pointer-events-none" alt="" />
        <div
          class="absolute inset-0 pointer-events-none"
          :style="{ background: `rgba(7, 10, 36, ${Math.min(0.9, Math.max(0, bgOverlayAlpha / 100))})` }"
        ></div>
      </template>
      <template v-else>
        <img :src="stageBgPpt" class="absolute inset-0 w-full h-full object-cover pointer-events-none" alt="" />
        <div
          v-if="bgTint !== 'transparent'"
          class="absolute inset-0 pointer-events-none"
          :style="{ backgroundColor: bgTint, mixBlendMode: 'color' }"
        ></div>
      </template>

      <div class="pointer-events-none absolute inset-1.5 border border-[#B6C0EA]/30 z-[2]"></div>

      <!-- Mini Header -->
      <div class="relative z-10 flex items-center justify-between gap-2 text-[9px] font-bold tracking-wider text-[#FDE68A] shrink-0">
        <img :src="elokOfficialLogo" alt="ELOK" class="h-3.5 w-auto object-contain shrink-0" />
        <div class="flex items-center gap-1 min-w-0">
          <span
            v-if="!hideStageTimer"
            class="px-1.5 py-0.5 rounded bg-[#090D30]/80 border border-[#6D79B8]/60 text-[#E8EEFF] font-semibold truncate max-w-[140px]"
          >
            {{ activeSessionLabel }}
          </span>
          <span class="px-1.5 py-0.5 rounded bg-white/10 shrink-0">{{ modeLabel }}</span>
        </div>
      </div>
    </template>

    <!-- Floating Badge for Full-Bleed -->
    <div
      v-if="isFullBleed && (flashCueText || (!hideStageTimer && timerRunning))"
      class="absolute top-1.5 right-1.5 z-20 flex items-center gap-1 pointer-events-none"
    >
      <span v-if="flashCueText" class="px-1.5 py-0.5 rounded-full bg-[#FB4E6B] text-white font-extrabold text-[8px]">
        {{ flashCueText }}
      </span>
      <span v-if="!hideStageTimer && timerRunning" class="px-1.5 py-0.5 rounded-full bg-[#090D30]/85 border border-[#F5CB5C]/60 text-[#FDE68A] font-bold text-[8px]">
        {{ formattedTime }}
      </span>
    </div>

    <!-- Active Monitor Canvas -->
    <div
      class="relative z-10 min-h-0 flex-1 flex flex-col justify-center overflow-hidden"
      :class="isFullBleed ? 'p-0' : 'my-auto py-1'"
    >
      <template v-if="mode === 'PPT_SLIDE'">
        <div v-if="!slide" class="text-center space-y-0.5 px-2">
          <div class="text-xs font-black text-[#F5CB5C]">Belum ada slide</div>
          <div class="text-[10px] text-[#E8EEFF]">Import di dock Sources</div>
        </div>
        <div v-else-if="slide.layout_hint === 'FULL_IMAGE' && slide.image_url" class="h-full w-full flex items-center justify-center bg-[#060818]">
          <img :src="slide.image_url" :alt="slide.title" class="w-full h-full object-contain" />
        </div>
        <div v-else class="h-full flex flex-col justify-center gap-1 px-1">
          <div class="text-center shrink-0">
            <div class="text-[8px] font-extrabold text-[#67E8F9] uppercase tracking-wider truncate">
              {{ slide.badge || deckTitle || 'SLIDE' }} · {{ slideNum || 1 }}/{{ totalSlides || 1 }}
            </div>
            <div class="font-ppt-serif text-xs sm:text-sm font-bold text-[#F5CB5C] leading-tight line-clamp-1">
              {{ slide.title }}
            </div>
            <div v-if="slide.subtitle" class="text-[9px] text-[#E8EEFF] line-clamp-1">{{ slide.subtitle }}</div>
          </div>
          <div
            v-if="(slide.bullets && slide.bullets.length) || slide.image_url"
            class="grid gap-1 min-h-0 overflow-hidden items-start"
            :class="slide.image_url ? 'grid-cols-12' : 'grid-cols-1'"
          >
            <div
              v-if="slide.bullets && slide.bullets.length"
              class="grid gap-1"
              :class="[slide.image_url ? 'col-span-8' : 'col-span-12', slide.bullets.length >= 4 ? 'grid-cols-2' : 'grid-cols-1']"
            >
              <div
                v-for="(item, idx) in slide.bullets.slice(0, 6)"
                :key="idx"
                class="px-1.5 py-0.5 rounded bg-[#090D30]/80 border border-[#F5CB5C]/40 flex items-start gap-1 text-left"
              >
                <span class="w-3 h-3 rounded bg-[#F5CB5C] text-[#2B0942] text-[7px] font-black flex items-center justify-center shrink-0 mt-0.5">
                  {{ idx + 1 }}
                </span>
                <span class="text-[8px] leading-tight font-semibold text-white line-clamp-1">{{ item }}</span>
              </div>
            </div>
            <div v-if="slide.image_url" :class="slide.bullets?.length ? 'col-span-4' : 'col-span-12'" class="flex items-center justify-center">
              <img :src="slide.image_url" class="max-h-16 w-auto rounded border border-[#F5CB5C]/60 object-contain" />
            </div>
          </div>
        </div>
      </template>

      <template v-else-if="mode === 'LIVE_AGENDA'">
        <div class="grid grid-cols-12 gap-1.5 px-1 items-stretch">
          <div class="col-span-8 p-2 rounded-lg bg-[#0E1442]/90 border border-[#F5CB5C]/75 space-y-1 text-left">
            <div class="flex items-center justify-between text-[8px] font-extrabold text-[#FFF1B8]">
              <span>SEKARANG</span>
              <span>{{ activeRundown ? `${activeRundown.start_time}–${activeRundown.end_time}` : 'LIVE' }}</span>
            </div>
            <div class="font-ppt-serif text-xs font-bold text-[#F5CB5C] line-clamp-2">
              {{ timerTitle || activeRundown?.public_title || activeRundown?.title }}
            </div>
            <div class="text-right font-ppt-num font-black text-xs text-white">{{ formattedTime }}</div>
            <div class="h-1 rounded-full bg-white/10 overflow-hidden">
              <div class="h-full bg-[#F5CB5C]" :style="{ width: `${timerProgressPct}%` }"></div>
            </div>
          </div>
          <div class="col-span-4 p-2 rounded-lg bg-[#141B50]/85 border border-[#F5CB5C]/50 flex flex-col justify-between text-left">
            <div class="text-[8px] font-extrabold text-[#67E8F9]">NEXT</div>
            <div class="text-[9px] font-bold text-white line-clamp-2">{{ nextRundown?.public_title || nextRundown?.title || '-' }}</div>
            <div class="text-[8px] font-extrabold text-[#F5CB5C] tabular-nums">{{ nextRundown?.start_time || '' }}</div>
          </div>
        </div>
      </template>

      <template v-else-if="mode === 'LAUNCHING'">
        <div class="text-center space-y-1 px-2">
          <div class="text-[8px] font-extrabold tracking-[0.22em] text-[#FFF1B8]">{{ launchKicker }}</div>
          <div v-if="launchStep > 0" class="font-ppt-num text-4xl font-bold text-[#F5CB5C]">{{ launchStep }}</div>
          <img v-else-if="launchLogoURL" :src="launchLogoURL" class="h-12 w-auto object-contain mx-auto" />
          <img v-else-if="!launchTitle || launchTitle.toUpperCase().includes('XPANSION')" :src="xpansionHeroImg" class="h-12 w-auto object-contain mx-auto" />
          <div v-else class="font-ppt-serif text-base font-black text-[#F5CB5C] line-clamp-1">{{ launchTitle }}</div>
        </div>
      </template>

      <template v-else-if="mode === 'CUSTOM_SLIDE'">
        <div class="text-center space-y-1 px-2">
          <div class="inline-block px-2 py-0.5 rounded-full bg-[#090D30]/80 border border-[#F5CB5C]/70 text-[8px] font-extrabold text-[#F5CB5C]">
            {{ customBadge || 'INFO' }}
          </div>
          <div class="font-ppt-serif text-sm font-bold text-[#F5CB5C] line-clamp-1">{{ customTitle || 'PENGUMUMAN' }}</div>
          <div class="text-[9px] text-[#E8EEFF] line-clamp-2">{{ customSubtitle }}</div>
        </div>
      </template>

      <template v-else-if="mode === 'VIDEO'">
        <div class="w-full h-full bg-[#05070E] flex items-center justify-center relative overflow-hidden">
          <video
            v-if="resolvedPreviewVideoSrc"
            ref="previewVideoRef"
            :src="resolvedPreviewVideoSrc"
            muted
            playsinline
            preload="metadata"
            class="w-full h-full object-contain pointer-events-none"
            @loadedmetadata="onPreviewVideoLoaded"
          ></video>
          <div v-else class="text-center px-3 space-y-0.5">
            <div class="text-xs font-black text-[#F5CB5C]">Belum ada video</div>
            <div class="text-[9px] text-zinc-400">Pilih Video Lokal / Upload di Sources</div>
          </div>
          <div
            v-if="videoUrl"
            class="absolute bottom-1.5 left-1.5 right-1.5 flex items-center justify-between gap-1 pointer-events-none"
          >
            <span class="px-1.5 py-0.5 rounded bg-black/75 border border-white/15 text-[8px] font-bold text-white truncate max-w-[68%] flex items-center gap-1">
              <span
                class="w-1.5 h-1.5 rounded-full shrink-0"
                :class="videoUrl.startsWith('local-video://') ? 'bg-emerald-400' : 'bg-indigo-400'"
              ></span>
              <span class="truncate">{{ videoTitle || 'Video Panggung' }}</span>
            </span>
            <span
              class="px-1.5 py-0.5 rounded text-[8px] font-black uppercase tracking-wider shrink-0"
              :class="videoStatus === 'PLAYING' ? 'bg-emerald-500 text-[#051B11]' : 'bg-zinc-900/90 text-zinc-200 border border-white/15'"
            >
              {{ videoStatus === 'PLAYING' ? 'PLAYING' : 'STANDBY' }}
            </span>
          </div>
        </div>
      </template>

      <template v-else-if="mode === 'TIMER_FOCUS'">
        <div class="text-center space-y-1 px-2">
          <div class="font-ppt-serif text-[10px] font-bold text-[#FDE68A] truncate">{{ activeSessionLabel }}</div>
          <div class="font-ppt-num text-3xl font-bold tabular-nums">{{ formattedTime }}</div>
          <div class="max-w-[180px] mx-auto h-1 rounded-full bg-white/10 overflow-hidden">
            <div class="h-full bg-[#F5CB5C]" :style="{ width: `${timerProgressPct}%` }"></div>
          </div>
        </div>
      </template>

      <template v-else-if="mode === 'PHOTO_WALL'">
        <div class="text-center space-y-0.5">
          <div class="font-ppt-serif text-sm font-bold text-[#F5CB5C]">Photo Wall</div>
          <div class="text-[10px] text-[#E8EEFF]">{{ wallPhotos }} Foto · {{ wallResolutions }} Resolusi</div>
        </div>
      </template>

      <template v-else-if="mode === 'QUIZ_LIVE'">
        <div class="text-center space-y-0.5 px-2">
          <div class="text-xs font-extrabold text-[#F5CB5C]">Quiz · {{ quizStatusLabel }}</div>
          <div class="text-[10px] text-[#E8EEFF] line-clamp-2">{{ quizQuestionText || 'Siap memulai quiz' }}</div>
        </div>
      </template>

      <template v-else-if="mode === 'RUNDOWN_DAY1' || mode === 'RUNDOWN_DAY2'">
        <div class="text-center space-y-0.5 px-2">
          <div class="font-ppt-serif text-sm font-bold text-[#F5CB5C]">
            {{ mode === 'RUNDOWN_DAY1' ? 'Rundown Hari 1' : 'Rundown Hari 2' }}
          </div>
          <div class="text-[10px] text-[#E8EEFF]">{{ mode === 'RUNDOWN_DAY1' ? 'Sabtu, 2 Jan 2027' : 'Minggu, 3 Jan 2027' }}</div>
        </div>
      </template>

      <template v-else>
        <div class="text-center space-y-1">
          <img :src="xpansionHeroImg" alt="ELOK 2027" class="h-11 w-auto object-contain mx-auto" />
          <div class="font-ppt-serif text-[10px] font-bold text-[#FDE68A] truncate px-2">ELOK 2027 XPANSION</div>
        </div>
      </template>
    </div>

    <!-- Mini Footer -->
    <div v-if="!isFullBleed" class="relative z-10 flex items-center justify-between gap-2 text-[9px] text-[#B6C0EA] shrink-0 pt-0.5 border-t border-white/10">
      <span class="flex items-center gap-1 truncate">
        <span class="w-1.5 h-1.5 rounded-full shrink-0" :class="timerRunning ? 'bg-emerald-400 animate-pulse' : 'bg-[#F5CB5C]'"></span>
        <span class="font-ppt-num font-bold text-[#FDE68A]">{{ formattedTime }}</span>
      </span>
      <span class="truncate">{{ flashCueText || (isProgram ? 'LIVE' : 'PREVIEW') }}</span>
    </div>
  </div>
</template>
