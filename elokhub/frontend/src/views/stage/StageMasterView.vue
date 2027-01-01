<script setup lang="ts">
import { ref, computed, watch, nextTick, onMounted, onUnmounted } from 'vue'
import { useRoute } from 'vue-router'
import { useEventStore } from '../../stores/event'
import { useSoundEngine } from '../../composables/useSoundEngine'
import { apiRequest } from '../../api/client'
import { isLocalVideoUrl, getLocalStageVideoBlob } from '../../utils/localStageVideo'
import StageBackdrop from '../../components/StageBackdrop.vue'
import StageQuizBoard from '../../components/StageQuizBoard.vue'
import StageWallBoard from '../../components/StageWallBoard.vue'
import elokOfficialLogo from '../../assets/brand/elok_official_logo.png'
import xpansionHeroImg from '../../assets/brand/xpansion_hero.png'
import type { AudioCuePayload, PPTDeck, PPTSlide, QuizPayload, WallConfig, WallSpotlightPayload } from '../../types/elok'
import {
  PhClockCountdown,
  PhSpeakerHigh,
  PhTimer,
  PhUsers,
  PhWarning,
} from '@phosphor-icons/vue'

const route = useRoute()
const eventStore = useEventStore()
const sound = useSoundEngine()
const screenId = computed(() => {
  const raw = Number(route.query.screen || 1)
  if (!Number.isFinite(raw) || raw < 1 || raw > 4) return 1
  return Math.floor(raw)
})
const receivedRemoteAudioCue = ref(false)
const stageVideoRef = ref<HTMLVideoElement | null>(null)
const resolvedStageVideoSrc = ref('')
const videoEndedReturnWelcome = ref(false)
const videoAutoplayMutedFallback = ref(false)
const stageHasUserGesture = ref(false)
const videoBlobCache = new Map<string, string>()
let lastAppliedVideoSeq = -1
let lastAppliedVideoUrl = ''
let pendingInitialSeekPos: number | null = null
const nowMs = ref(Date.now())
const stageStats = ref({ total_pax: 36, tim_elok_count: 28, morning_count: 0, night_count: 0 })
const wallData = ref<{ photos: any[]; resolutions: any[]; config?: WallConfig }>({ photos: [], resolutions: [] })
const wallSpotlight = ref<WallSpotlightPayload | null>(null)
let wallSpotlightTimer: number | null = null
const quizData = ref<QuizPayload | null>(null)
const activePPTDeck = ref<PPTDeck | null>(null)
const activePPTSlide = ref<PPTSlide | null>(null)
const resIdx = ref(0)
const day1Page = ref(0)
const sweepKey = ref(0)

let tickTimer: number | null = null
let rotTimer: number | null = null
let syncTimer: number | null = null

const stage = computed(() => eventStore.stageScreens[String(screenId.value)] || eventStore.stage)
const timer = computed(() => eventStore.timer)

const remSec = computed(() => {
  if (timer.value.status === 'RUNNING' && timer.value.ends_at_unix_ms > 0) {
    return Math.max(0, Math.ceil((timer.value.ends_at_unix_ms - nowMs.value) / 1000))
  }
  return Math.max(0, timer.value.remaining_sec || 0)
})

const formattedTime = computed(() => {
  const m = Math.floor(remSec.value / 60)
  const s = remSec.value % 60
  return `${String(m).padStart(2, '0')}:${String(s).padStart(2, '0')}`
})

const timerProgressPct = computed(() => {
  const total = timer.value.duration_sec || 1
  return Math.min(100, Math.max(0, (remSec.value / total) * 100))
})

const day1AllItems = computed(() =>
  (eventStore.info?.rundown || []).filter((r) => r.day_label.includes('Sabtu'))
)
const day1TotalPages = computed(() => Math.max(1, Math.ceil(day1AllItems.value.length / 10)))
const day1Items = computed(() => {
  const safePage = day1Page.value % day1TotalPages.value
  const start = safePage * 10
  return day1AllItems.value.slice(start, start + 10)
})
const day1Left = computed(() => day1Items.value.slice(0, 5))
const day1Right = computed(() => day1Items.value.slice(5, 10))

const day2Items = computed(() =>
  (eventStore.info?.rundown || []).filter((r) => r.day_label.includes('Minggu'))
)

const activeRundown = computed(() => eventStore.activeRundownItem)
const nextRundown = computed(() => {
  const list = eventStore.info?.rundown || []
  if (!list.length) return null
  const idx = list.findIndex((r) => r.is_active)
  if (idx >= 0 && idx + 1 < list.length) return list[idx + 1]
  return list[0]
})

const stageTransitionKey = computed(() => {
  if (stage.value.mode === 'LAUNCHING') return `LAUNCHING-${stage.value.launch_step}`
  if (stage.value.mode === 'CUSTOM_SLIDE') return `CUSTOM-${stage.value.custom_title}`
  if (stage.value.mode === 'PPT_SLIDE') return `PPT-${stage.value.ppt_deck_id || 0}-${stage.value.ppt_slide_number || 1}`
  if (stage.value.mode === 'VIDEO') return `VIDEO-${stage.value.video_id || 0}-${videoEndedReturnWelcome.value ? 'END' : 'PLAY'}`
  return stage.value.mode
})

const isStageVideoActive = computed(
  () => !stage.value.blackout && stage.value.mode === 'VIDEO' && !videoEndedReturnWelcome.value
)

// Opsi 1: Full-Bleed Borderless Cinema Mode when showing pre-designed FULL_IMAGE slide exports
const isFullBleedSlide = computed(
  () =>
    stage.value.mode === 'PPT_SLIDE' &&
    activePPTSlide.value?.layout_hint === 'FULL_IMAGE' &&
    Boolean(activePPTSlide.value?.image_url)
)

async function resolveStageVideoSource(rawUrl: string): Promise<string> {
  if (!rawUrl) {
    resolvedStageVideoSrc.value = ''
    return ''
  }
  const cached = videoBlobCache.get(rawUrl)
  if (cached) {
    resolvedStageVideoSrc.value = cached
    return cached
  }
  if (isLocalVideoUrl(rawUrl)) {
    const blob = await getLocalStageVideoBlob(rawUrl)
    if (!blob) {
      resolvedStageVideoSrc.value = ''
      return ''
    }
    const objUrl = URL.createObjectURL(blob)
    videoBlobCache.set(rawUrl, objUrl)
    resolvedStageVideoSrc.value = objUrl
    return objUrl
  }
  // Server video: stream directly with a SINGLE Range connection (never start a second parallel fetch)
  resolvedStageVideoSrc.value = rawUrl
  return rawUrl
}

async function syncStageVideoPlayback(fromLoadedMetadata = false) {
  const st = stage.value
  const el = stageVideoRef.value
  if (st.mode !== 'VIDEO' || st.blackout) {
    if (el && !el.paused) {
      el.pause()
    }
    videoEndedReturnWelcome.value = false
    videoAutoplayMutedFallback.value = false
    // Pre-resolve local SSD video into Blob URL when armed (zero network cost)
    if (st.video_url && isLocalVideoUrl(st.video_url) && !videoBlobCache.has(st.video_url)) {
      resolveStageVideoSource(st.video_url).catch(() => {})
    }
    return
  }

  const seq = Number(st.video_command_seq || 0)
  const url = st.video_url || ''
  const urlChanged = url !== lastAppliedVideoUrl
  const seqChanged = seq !== lastAppliedVideoSeq || urlChanged

  if (seqChanged) {
    videoEndedReturnWelcome.value = false
  }
  if (!url) return

  if (urlChanged || !resolvedStageVideoSrc.value) {
    await resolveStageVideoSource(url)
  }

  await nextTick()
  const vid = stageVideoRef.value
  if (!vid || !resolvedStageVideoSrc.value) return

  const basePos = Math.max(0, Number(st.video_position_sec || 0))
  if (seqChanged) {
    lastAppliedVideoSeq = seq
    lastAppliedVideoUrl = url
    pendingInitialSeekPos = basePos
  }

  const shouldLoop = Boolean(st.video_loop || st.video_end_action === 'LOOP')
  vid.loop = shouldLoop
  const desiredMuted = Boolean(st.video_muted)
  if (desiredMuted) {
    vid.muted = true
    videoAutoplayMutedFallback.value = false
  } else if (stageHasUserGesture.value) {
    vid.muted = false
    videoAutoplayMutedFallback.value = false
  } else if (!videoAutoplayMutedFallback.value) {
    // Only attempt unmuted play when not already paused/blocked; if blocked, fallback muted stays intact
    vid.muted = !vid.paused ? vid.muted : false
  }

  // NEVER force-seek a video that is already playing smoothly — only seek on explicit operator commands
  if (pendingInitialSeekPos !== null && vid.readyState >= 1) {
    const target = Number.isFinite(vid.duration) && vid.duration > 0
      ? Math.min(pendingInitialSeekPos, Math.max(0, vid.duration - 0.1))
      : pendingInitialSeekPos
    pendingInitialSeekPos = null
    if (Math.abs(vid.currentTime - target) > 0.25) {
      try {
        vid.currentTime = target
      } catch {
        // ignore seek before ready
      }
    }
  }

  if (st.video_status === 'PLAYING') {
    if (!vid.paused && !seqChanged && !fromLoadedMetadata) {
      return
    }
    try {
      await vid.play()
      videoAutoplayMutedFallback.value = false
    } catch {
      // Browser blocked autoplay with sound before user clicked projector once:
      // immediately play muted so visuals never stall, and show subtle unlock pill
      vid.muted = true
      videoAutoplayMutedFallback.value = !st.video_muted
      try {
        await vid.play()
      } catch {
        // wait for user gesture
      }
    }
  } else {
    if (!vid.paused) vid.pause()
  }
}

function onStageVideoLoaded() {
  syncStageVideoPlayback(true)
}

function onStageVideoEnded() {
  if (stage.value.video_end_action === 'WELCOME') {
    videoEndedReturnWelcome.value = true
  }
}

function unlockStageVideoAudio() {
  stageHasUserGesture.value = true
  videoAutoplayMutedFallback.value = false
  sound.unlockAudio()
  const vid = stageVideoRef.value
  if (vid) {
    vid.muted = Boolean(stage.value.video_muted)
    if (stage.value.video_status === 'PLAYING' && vid.paused) {
      vid.play().catch(() => {})
    }
  }
}

function handleFirstStageGesture() {
  if (stageHasUserGesture.value) return
  stageHasUserGesture.value = true
  sound.unlockAudio()
  if (videoAutoplayMutedFallback.value) {
    unlockStageVideoAudio()
  }
}

watch(
  () => [
    stage.value.mode,
    stage.value.blackout,
    stage.value.video_url,
    stage.value.video_status,
    stage.value.video_command_seq,
    stage.value.video_loop,
    stage.value.video_muted,
    stage.value.video_end_action,
  ],
  () => {
    syncStageVideoPlayback(false)
  },
  { immediate: true }
)

watch([stageTransitionKey, screenId], () => {
  sweepKey.value++
})

watch(screenId, () => {
  refreshStageExtra(false)
})

async function refreshStageExtra(includeInfo = false) {
  try {
    const reqs: Promise<any>[] = [
      apiRequest<any>(`/api/public/stage?screen=${screenId.value}`),
      apiRequest<{ photos: any[]; resolutions: any[] }>('/api/public/wall'),
      apiRequest<QuizPayload>('/api/public/quiz/state'),
    ]
    if (includeInfo) {
      reqs.push(eventStore.fetchEventInfo())
    }
    const [stRes, wRes, qRes] = await Promise.all(reqs)
    stageStats.value = {
      total_pax: stRes.data.total_pax,
      tim_elok_count: stRes.data.tim_elok_count || stRes.data.total_pax,
      morning_count: stRes.data.morning_count,
      night_count: stRes.data.night_count,
    }
    if (stRes.data.screens) {
      eventStore.stageScreens = stRes.data.screens
      if (stRes.data.screens['1']) eventStore.stage = stRes.data.screens['1']
    } else if (stRes.data.stage) {
      const sid = String(screenId.value)
      eventStore.stageScreens = { ...eventStore.stageScreens, [sid]: stRes.data.stage }
      if (sid === '1') eventStore.stage = stRes.data.stage
    }
    if (stRes.data.timer) eventStore.timer = stRes.data.timer
    activePPTDeck.value = stRes.data.active_ppt_deck || null
    activePPTSlide.value = stRes.data.active_ppt_slide || null
    wallData.value = wRes.data
    quizData.value = qRes.data
  } catch {
    // keep current frame on transient network hiccup
  }
}

onMounted(async () => {
  window.addEventListener('pointerdown', handleFirstStageGesture, { passive: true })
  window.addEventListener('keydown', handleFirstStageGesture, { passive: true })
  await eventStore.fetchEventInfo()
  await refreshStageExtra()
  eventStore.connectSSE({
    onStageUpdated: () => refreshStageExtra(true),
    onSettingsUpdated: () => refreshStageExtra(true),
    onAttendanceUpdated: () => refreshStageExtra(),
    onWallUpdated: () => refreshStageExtra(),
    onWallSpotlight: (payload: WallSpotlightPayload) => {
      if (!payload?.photo) return
      wallSpotlight.value = payload
      if (wallSpotlightTimer) clearTimeout(wallSpotlightTimer)
      wallSpotlightTimer = window.setTimeout(() => {
        wallSpotlight.value = null
      }, 7500)
    },
    onQuizUpdated: () => refreshStageExtra(),
    onTimerUpdated: () => refreshStageExtra(true),
    onPPTUpdated: () => refreshStageExtra(),
    onAudioCue: (payload: AudioCuePayload) => {
      receivedRemoteAudioCue.value = true
      sound.applyRemoteCue(payload).catch(() => {})
    },
  })
  tickTimer = window.setInterval(() => {
    if (timer.value.status === 'RUNNING') {
      nowMs.value = Date.now()
    }
  }, 250)
  rotTimer = window.setInterval(() => {
    if (stage.value.mode === 'PHOTO_WALL' && wallData.value.resolutions.length > 0) {
      resIdx.value = (resIdx.value + 1) % wallData.value.resolutions.length
    }
    if (stage.value.mode === 'RUNDOWN_DAY1' && day1TotalPages.value > 1) {
      day1Page.value = (day1Page.value + 1) % day1TotalPages.value
    }
  }, 7000)
  // Safety-net sync every 15s (primary updates arrive instantly via SSE)
  syncTimer = window.setInterval(() => {
    refreshStageExtra(false)
  }, 15000)
})

onUnmounted(() => {
  window.removeEventListener('pointerdown', handleFirstStageGesture)
  window.removeEventListener('keydown', handleFirstStageGesture)
  if (tickTimer) clearInterval(tickTimer)
  if (rotTimer) clearInterval(rotTimer)
  if (syncTimer) clearInterval(syncTimer)
  if (wallSpotlightTimer) clearTimeout(wallSpotlightTimer)
  for (const objUrl of videoBlobCache.values()) {
    URL.revokeObjectURL(objUrl)
  }
  videoBlobCache.clear()
})
</script>

<template>
  <!-- Blackout Mode: Clean matte dark screen while keeping projector connected -->
  <div
    v-if="stage.blackout"
    class="fixed inset-0 z-50 bg-[#020308] flex items-end justify-end p-4 select-none"
  >
    <span class="text-[10px] font-bold tracking-[0.2em] uppercase text-white/10">
      P{{ screenId }} · {{ stage.screen_label || 'BLACKOUT' }}
    </span>
  </div>

  <!-- Clean Full-Bleed Stage Video Player: ZERO controls, ZERO progress bar, ZERO forward/backward, ZERO title, ZERO cursor -->
  <div
    v-else-if="isStageVideoActive"
    class="fixed inset-0 z-40 bg-black flex items-center justify-center overflow-hidden select-none"
    :class="videoAutoplayMutedFallback ? 'cursor-pointer' : 'cursor-none'"
    @click="videoAutoplayMutedFallback && unlockStageVideoAudio()"
    @contextmenu.prevent
  >
    <video
      v-if="resolvedStageVideoSrc"
      ref="stageVideoRef"
      :src="resolvedStageVideoSrc"
      preload="auto"
      playsinline
      disablepictureinpicture
      controlslist="nodownload noplaybackrate noremoteplayback"
      class="w-full h-full object-contain bg-black pointer-events-none select-none"
      @loadedmetadata="onStageVideoLoaded"
      @ended="onStageVideoEnded"
    ></video>

    <button
      v-if="videoAutoplayMutedFallback"
      type="button"
      class="fixed bottom-4 left-4 z-50 cursor-pointer px-3.5 py-2 rounded-full bg-black/80 border border-white/25 text-white/90 text-xs font-extrabold flex items-center gap-1.5 shadow-xl hover:bg-black transition-colors"
      @click="unlockStageVideoAudio"
    >
      <PhSpeakerHigh :size="15" weight="duotone" />
      Aktifkan Suara Video
    </button>
  </div>

  <StageBackdrop v-else :sweep-key="sweepKey" :hide-chrome="isFullBleedSlide" :stage-state="stage">
    <!-- Floating Non-Intrusive Timer / Cue Badge ONLY for Full-Bleed PPT Slides when active -->
    <div
      v-if="isFullBleedSlide && (timer.flash_cue_text || (!stage.hide_stage_timer && timer.status === 'RUNNING'))"
      class="fixed top-4 right-14 z-30 flex items-center gap-2 pointer-events-none"
    >
      <div
        v-if="timer.flash_cue_text"
        class="px-3.5 py-1.5 rounded-full bg-[#FB4E6B]/95 text-white font-extrabold text-xs tracking-wider uppercase animate-pulse shadow-lg"
      >
        {{ timer.flash_cue_text }}
      </div>
      <div
        v-if="!stage.hide_stage_timer && timer.status === 'RUNNING'"
        class="flex items-center gap-2 px-3.5 py-1.5 rounded-full bg-[#090D30]/80 backdrop-blur-md border border-[#F5CB5C]/55 text-xs shadow-lg"
      >
        <span class="w-2 h-2 rounded-full bg-emerald-400 animate-pulse"></span>
        <span class="font-bold text-[#E8EEFF] max-w-[200px] truncate">
          {{ activeRundown ? `${activeRundown.start_time} · ${activeRundown.public_title || activeRundown.title}` : timer.session_title }}
        </span>
        <span class="text-[#F5CB5C]/50">|</span>
        <span class="font-black tabular-nums text-[#FDE68A]">{{ formattedTime }}</span>
      </div>
    </div>

    <!-- Header Chrome with Official PPT Combined Brand Logo (Hidden in Full-Bleed Mode to prevent double branding) -->
    <header v-if="!isFullBleedSlide" class="relative z-10 flex items-center justify-between px-4 pt-1">
      <div class="flex items-center gap-3.5 min-w-0">
        <img
          :src="elokOfficialLogo"
          alt="Elok Creative Indonesia · Elok Printing"
          class="h-8 md:h-10 w-auto object-contain shrink-0 drop-shadow-sm"
        />
        <div class="hidden sm:block pl-3 border-l border-[#F5CB5C]/45 text-xs text-[#F6D268] tracking-wider uppercase font-semibold truncate">
          {{ eventStore.info?.event_dates }} · {{ eventStore.info?.venue_name }}
        </div>
      </div>

      <div class="flex items-center gap-2.5 mr-10">
        <!-- Synchronized Active Rundown & Live Timer Pill (toggleable by Operator) -->
        <div
          v-if="!stage.hide_stage_timer && stage.mode !== 'TIMER_FOCUS' && stage.mode !== 'LIVE_AGENDA'"
          class="hidden md:flex items-center gap-2.5 px-3.5 py-1.5 rounded-xl bg-[#090D30]/85 border border-[#6D79B8]/60 text-xs shadow-sm"
        >
          <span
            class="w-2 h-2 rounded-full"
            :class="timer.status === 'RUNNING' ? 'bg-emerald-400 animate-pulse' : 'bg-[#F5CB5C]'"
          ></span>
          <span class="font-bold text-[#E8EEFF] max-w-[240px] truncate">
            {{ activeRundown ? `${activeRundown.start_time} · ${activeRundown.public_title || activeRundown.title}` : timer.session_title }}
          </span>
          <span class="text-[#F5CB5C]/50">|</span>
          <span class="font-black tabular-nums text-[#FDE68A]">{{ formattedTime }}</span>
        </div>

        <div
          v-if="timer.flash_cue_text && stage.mode !== 'TIMER_FOCUS' && stage.mode !== 'LIVE_AGENDA'"
          class="px-3 py-1.5 rounded-xl bg-[#FB4E6B] text-white font-extrabold text-xs tracking-wider uppercase animate-pulse shadow-md"
        >
          {{ timer.flash_cue_text }}
        </div>

        <Transition name="attr-luxury" mode="out-in">
          <div
            :key="stage.mode"
            class="px-4 py-1.5 rounded-xl bg-[#090D30]/85 border border-[#F5CB5C]/75 text-xs font-extrabold tracking-widest uppercase text-[#F5CB5C] shadow-[0_0_24px_rgba(245,203,92,0.22)]"
          >
            {{ stage.mode.replace('_', ' ') }}
          </div>
        </Transition>
      </div>
    </header>

    <!-- Dynamic Slide Body with Formal Luma Fade, Cross Dissolve & Gold Masking Reveal -->
    <main
      class="relative z-10 flex-1 flex items-center justify-center"
      :class="isFullBleedSlide ? 'p-0 overflow-hidden' : 'px-4 py-6'"
      style="perspective: 1600px"
    >
      <Transition name="stage-grand" mode="out-in">
        <!-- 1. WELCOME COVER (100% Matching Official PPT Cover Typography & Ornaments) -->
        <section v-if="stage.mode === 'WELCOME' || (stage.mode === 'VIDEO' && videoEndedReturnWelcome)" key="welcome" class="text-center max-w-4xl space-y-5">
          <div class="lux-down-tracking text-xs md:text-sm font-bold uppercase text-[#FFF1B8]" style="--d: 260ms">
            SELAMAT DATANG · ANNUAL MEETING 2027
          </div>
          <div class="relative inline-flex items-center justify-center py-1">
            <!-- Soft Pre-Feathered Gold Spotlight Aura (zero heavy blur) -->
            <div
              class="xpansion-halo pointer-events-none absolute -inset-x-12 -inset-y-6 rounded-full"
              style="background: radial-gradient(circle, rgba(245, 203, 92, 0.28) 0%, rgba(145, 28, 203, 0.14) 48%, transparent 74%)"
            ></div>
            <div class="xpansion-flare pointer-events-none absolute inset-x-0 top-1/2 -translate-y-1/2 h-[2px] bg-gradient-to-r from-transparent via-[#FFF6C6] to-transparent"></div>
            <img
              :src="xpansionHeroImg"
              alt="ELOK 2027 XPANSION"
              class="xpansion-hero-float relative w-[320px] sm:w-[440px] md:w-[540px] h-auto object-contain mx-auto drop-shadow-[0_14px_30px_rgba(4,6,24,0.65)]"
              style="--d: 420ms"
            />
          </div>
          <div class="flex items-center justify-center gap-4 max-w-md mx-auto">
            <div class="lux-line h-[1.5px] flex-1 bg-gradient-to-r from-transparent to-[#F5CB5C]" style="--d: 720ms"></div>
            <div
              class="lux-zoom w-3.5 h-3.5 rotate-45 border border-[#FFF6C6]"
              style="--d: 680ms; background: linear-gradient(135deg, #FFF6C6 0%, #F5CB5C 55%, #C48E2A 100%)"
            ></div>
            <div class="lux-line h-[1.5px] flex-1 bg-gradient-to-l from-transparent to-[#F5CB5C]" style="--d: 720ms"></div>
          </div>
          <div class="space-y-1.5">
            <p class="lux-rise font-ppt-serif text-xl md:text-[26px] text-white font-medium tracking-wide" style="--d: 880ms">
              Grand Launching · Company Vision · Strategic Direction
            </p>
            <p class="lux-rise text-xs md:text-sm font-bold tracking-[0.2em] uppercase text-[#F6D268]" style="--d: 980ms">
              {{ eventStore.info?.event_dates }} · {{ eventStore.info?.venue_name }}
            </p>
          </div>
          <div
            class="lux-rise card-sheen time-pill-ppt inline-flex flex-wrap items-center justify-center gap-5 px-7 py-3.5 rounded-2xl border border-[#F5CB5C]/85"
            style="--d: 1120ms"
          >
            <div class="text-left pr-5 border-r border-[#F5CB5C]/30">
              <div class="text-[11px] uppercase tracking-[0.2em] text-[#B6C0EA]">Presensi 07.30 · Pembukaan</div>
              <div class="font-ppt-num gold-metallic-shimmer text-2xl md:text-3xl font-extrabold">08.05 WIB</div>
            </div>
            <div class="text-left flex items-center gap-2.5">
              <PhUsers weight="duotone" class="w-6 h-6 text-[#F5CB5C]" />
              <div>
                <div class="text-[11px] uppercase tracking-widest text-[#B6C0EA] flex items-center gap-1.5">
                  <span class="w-2 h-2 rounded-full bg-emerald-400 animate-ping"></span>
                  Kehadiran Live
                </div>
                <div class="font-ppt-num text-lg font-extrabold text-white">
                  {{ eventStore.info?.active_checkin_session === 'NIGHT' ? stageStats.night_count : stageStats.morning_count }} / {{ stageStats.tim_elok_count || stageStats.total_pax }} Hadir
                </div>
              </div>
            </div>
          </div>
        </section>

        <!-- 2. RUNDOWN HARI PERTAMA -->
        <section v-else-if="stage.mode === 'RUNDOWN_DAY1'" key="rd1" class="w-full max-w-6xl space-y-6">
          <div class="text-center space-y-2">
            <h1 class="lux-down font-ppt-serif gold-metallic-shimmer text-4xl md:text-5xl font-bold" style="--d: 260ms">
              Rundown Hari Pertama
            </h1>
            <div class="lux-line h-0.5 w-52 mx-auto bg-gradient-to-r from-transparent via-[#F5CB5C] to-transparent" style="--d: 440ms"></div>
            <p class="lux-rise text-sm text-[#F6D268] tracking-widest uppercase font-semibold" style="--d: 560ms">
              Sabtu, 2 Januari 2027 · {{ eventStore.info?.venue_name }}
              <span v-if="day1TotalPages > 1" class="ml-2 text-[#B6C0EA]">
                · Hal. {{ (day1Page % day1TotalPages) + 1 }}/{{ day1TotalPages }}
              </span>
            </p>
          </div>
          <div class="grid grid-cols-1 md:grid-cols-2 gap-5">
            <div v-for="(col, ci) in [day1Left, day1Right]" :key="ci" class="space-y-3">
              <div
                v-for="(it, idx) in col"
                :key="it.id"
                :class="[
                  ci === 0 ? 'lux-slide-left' : 'lux-slide-right',
                  it.is_active
                    ? 'bg-[#1D276A]/95 border-[#F5CB5C] shadow-[0_0_32px_rgba(245,203,92,0.28)] card-sheen'
                    : 'bg-[#090D30]/60 border-white/10',
                ]"
                :style="{ '--d': `${680 + (ci * 5 + idx) * 115}ms` }"
                class="p-4 rounded-2xl border transition-colors flex items-center gap-4"
              >
                <span class="text-base font-extrabold text-[#F5CB5C] w-16 shrink-0 tabular-nums">{{ it.start_time }}</span>
                <div class="min-w-0 flex-1">
                  <div class="text-base font-bold text-white truncate">{{ it.public_title || it.title }}</div>
                </div>
                <span v-if="it.is_active" class="w-2.5 h-2.5 rounded-full bg-[#F5CB5C] animate-pulse shrink-0"></span>
              </div>
            </div>
          </div>
        </section>

        <!-- 3. RUNDOWN HARI KEDUA -->
        <section v-else-if="stage.mode === 'RUNDOWN_DAY2'" key="rd2" class="w-full max-w-4xl space-y-6">
          <div class="text-center space-y-2">
            <h1 class="lux-down font-ppt-serif gold-metallic-shimmer text-4xl md:text-5xl font-bold" style="--d: 260ms">
              Rundown Hari Kedua
            </h1>
            <div class="lux-line h-0.5 w-52 mx-auto bg-gradient-to-r from-transparent via-[#F5CB5C] to-transparent" style="--d: 440ms"></div>
            <p class="lux-rise text-sm text-[#B6C0EA]" style="--d: 560ms">
              Minggu, 3 Januari 2027 · {{ eventStore.info?.venue_name }}
            </p>
          </div>
          <div class="space-y-4">
            <div
              v-for="(it, idx) in day2Items"
              :key="it.id"
              class="lux-rise card-sheen p-6 rounded-2xl bg-[#192260]/90 border border-[#F5CB5C]/80 flex items-center gap-6 shadow-xl"
              :style="{ '--d': `${700 + idx * 170}ms` }"
            >
              <span class="font-ppt-num text-lg font-extrabold text-[#F5CB5C] w-32 shrink-0">{{ it.start_time }}</span>
              <div>
                <div class="text-xl font-bold text-white">{{ it.public_title || it.title }}</div>
                <div v-if="it.dress_code" class="text-sm text-[#B6C0EA] mt-0.5">{{ it.dress_code }}</div>
              </div>
            </div>
          </div>
        </section>

        <!-- 4. LIVE AGENDA + INTEGRATED TIMER -->
        <section v-else-if="stage.mode === 'LIVE_AGENDA'" key="live_agenda" class="w-full max-w-6xl grid grid-cols-1 lg:grid-cols-12 gap-6 items-stretch">
          <!-- Left Hero Card: SEKARANG + LIVE TIMER -->
          <div class="lux-slide-left card-sheen lg:col-span-8 p-8 rounded-3xl bg-[#0E1442]/90 border-2 border-[#F5CB5C]/85 shadow-2xl flex flex-col justify-between space-y-6" style="--d: 280ms">
            <div class="flex items-center justify-between">
              <div class="flex items-center gap-2.5 text-sm font-extrabold tracking-widest text-[#FFF1B8]">
                <span class="w-3.5 h-3.5 rounded-full bg-[#FB4E6B] animate-ping"></span>
                SEKARANG
              </div>
              <Transition name="attr-luxury" mode="out-in">
                <div
                  :key="activeRundown?.id || 'live'"
                  class="px-4 py-1.5 rounded-xl bg-[#192260] border border-[#F5CB5C]/60 text-sm font-bold text-[#FDE68A]"
                >
                  {{ activeRundown ? `${activeRundown.start_time} – ${activeRundown.end_time} WIB` : 'LIVE SESSION' }}
                </div>
              </Transition>
            </div>

            <Transition name="attr-luxury" mode="out-in">
              <div :key="timer.session_title || activeRundown?.id" class="space-y-3">
                <h1 class="lux-rise font-ppt-serif gold-metallic-shimmer text-3xl md:text-5xl font-bold leading-tight" style="--d: 160ms">
                  {{ timer.session_title || activeRundown?.public_title || activeRundown?.title }}
                </h1>
                <div class="lux-line h-0.5 w-52 bg-gradient-to-r from-[#F5CB5C] to-transparent" style="--d: 320ms"></div>
              </div>
            </Transition>

            <!-- Integrated Live Countdown Bar -->
            <div class="lux-rise p-5 rounded-2xl bg-[#070A24]/90 border border-[#6D79B8]/40 space-y-3" style="--d: 640ms">
              <div class="flex items-center justify-between">
                <span class="text-xs font-bold tracking-widest uppercase text-[#B6C0EA] flex items-center gap-1.5">
                  <PhTimer weight="duotone" class="w-4 h-4 text-[#F5CB5C]" />
                  Sisa Waktu Sesi · <span class="text-[#FDE68A]">{{ timer.status }}</span>
                </span>
                <span
                  class="text-4xl font-black tabular-nums transition-colors duration-650"
                  :class="remSec === 0 ? 'text-rose-400 animate-pulse' : remSec <= 300 ? 'text-[#F5CB5C]' : 'text-white'"
                >
                  {{ formattedTime }}
                </span>
              </div>
              <div class="h-3.5 rounded-full bg-white/10 overflow-hidden p-0.5">
                <div
                  class="h-full rounded-full transition-all duration-700"
                  :class="remSec <= 300 ? 'bg-[#F5CB5C]' : 'bg-gradient-to-r from-[#38BDF8] via-[#F5CB5C] to-[#FB4E6B]'"
                  :style="{ width: `${timerProgressPct}%` }"
                ></div>
              </div>
              <Transition name="attr-luxury" mode="out-in">
                <div
                  v-if="timer.flash_cue_text"
                  :key="timer.flash_cue_text"
                  class="p-3 rounded-xl bg-[#FB4E6B] text-white text-sm font-extrabold flex items-center gap-2 shadow-lg"
                >
                  <PhWarning weight="duotone" class="w-4 h-4 shrink-0" />
                  {{ timer.flash_cue_text }}
                </div>
              </Transition>
            </div>
          </div>

          <!-- Right Card: BERIKUTNYA -->
          <div class="lux-slide-right lg:col-span-4 p-7 rounded-3xl bg-[#141B50]/85 border border-[#F5CB5C]/65 flex flex-col justify-between space-y-6" style="--d: 520ms">
            <Transition name="attr-luxury" mode="out-in">
              <div :key="nextRundown?.id || 'next'" class="space-y-4">
                <div class="text-xs font-extrabold tracking-widest uppercase text-[#67E8F9] flex items-center gap-1.5">
                  <PhClockCountdown weight="duotone" class="w-4 h-4" /> BERIKUTNYA
                </div>
                <h2 class="text-2xl font-extrabold text-white leading-snug">
                  {{ nextRundown?.public_title || nextRundown?.title || 'Sesi Selanjutnya' }}
                </h2>
                <div class="h-0.5 w-24 bg-[#F5CB5C]"></div>
              </div>
            </Transition>
            <div class="text-lg font-extrabold text-[#F5CB5C] tabular-nums">
              {{ nextRundown ? `${nextRundown.start_time} – ${nextRundown.end_time} WIB` : '' }}
            </div>
          </div>
        </section>

        <!-- 5. REUSABLE CUSTOM GRAND LAUNCHING N .. 1 .. REVEAL -->
        <section v-else-if="stage.mode === 'LAUNCHING'" :key="`launch-${stage.launch_step}-${stage.launch_title || ''}`" class="text-center space-y-6 max-w-4xl relative">
          <div class="lux-down text-sm font-bold tracking-[0.28em] uppercase text-[#FFF1B8]" style="--d: 180ms">
            {{ stage.launch_kicker || 'GRAND LAUNCHING' }}
          </div>
          <div v-if="stage.launch_step > 0" class="flex flex-col items-center space-y-6">
            <div class="relative flex items-center justify-center">
              <div class="ring-orbit-slow absolute w-76 h-76 rounded-full border border-dashed border-[#F5CB5C]/45"></div>
              <div class="ring-orbit-reverse absolute w-64 h-64 rounded-full border border-[#67E8F9]/35"></div>
              <div class="shockwave-pulse w-56 h-56 rounded-full border-4 border-[#F5CB5C] bg-[#0E1442]/90 flex items-center justify-center shadow-[0_0_95px_rgba(245,203,92,0.48)]">
                <span class="lux-hero-zoom font-ppt-num text-8xl font-black text-[#F5CB5C]" style="--d: 180ms">{{ stage.launch_step }}</span>
              </div>
            </div>
            <div class="lux-rise text-xl font-bold tracking-widest text-[#E8EEFF]" style="--d: 420ms">
              SEBENTAR LAGI · {{ stage.launch_pre_title || 'DENGAN BANGGA MELUNCURKAN' }}
            </div>
          </div>
          <div v-else class="space-y-4 relative py-2">
            <div
              class="xpansion-halo pointer-events-none absolute inset-0 -z-10 mx-auto w-[460px] h-[360px] rounded-full"
              style="background: radial-gradient(circle, rgba(245, 203, 92, 0.28) 0%, rgba(145, 28, 203, 0.14) 50%, transparent 74%)"
            ></div>
            <div class="lux-rise text-xl md:text-2xl font-bold tracking-[0.28em] text-[#FFF1B8]" style="--d: 220ms">
              {{ stage.launch_pre_title || 'DENGAN BANGGA MELUNCURKAN' }}
            </div>
            <div class="relative inline-flex items-center justify-center py-1">
              <div class="xpansion-flare pointer-events-none absolute inset-x-0 top-1/2 -translate-y-1/2 h-[2px] bg-gradient-to-r from-transparent via-[#FFF6C6] to-transparent"></div>
              <img
                v-if="stage.launch_logo_url"
                :src="stage.launch_logo_url"
                :alt="stage.launch_title || 'Launch Reveal'"
                class="xpansion-hero-float relative w-[320px] sm:w-[440px] md:w-[540px] max-h-[260px] object-contain mx-auto drop-shadow-[0_16px_38px_rgba(4,6,24,0.72)]"
                style="--d: 420ms"
              />
              <img
                v-else-if="!stage.launch_title || stage.launch_title.toUpperCase().includes('XPANSION')"
                :src="xpansionHeroImg"
                alt="ELOK 2027 XPANSION"
                class="xpansion-hero-float relative w-[340px] sm:w-[460px] md:w-[580px] h-auto object-contain mx-auto drop-shadow-[0_16px_38px_rgba(4,6,24,0.72)]"
                style="--d: 420ms"
              />
              <h1
                v-else
                class="lux-hero-zoom font-ppt-serif gold-metallic-shimmer relative text-5xl md:text-7xl font-black tracking-wide leading-tight drop-shadow-[0_14px_30px_rgba(4,6,24,0.65)]"
                style="--d: 420ms"
              >
                {{ stage.launch_title }}
              </h1>
            </div>
            <div class="lux-line h-0.5 w-80 mx-auto bg-gradient-to-r from-transparent via-[#F5CB5C] to-transparent" style="--d: 960ms"></div>
            <p class="lux-rise font-ppt-serif text-2xl text-white font-medium tracking-wide" style="--d: 1120ms">
              {{ stage.launch_subtitle || 'Company Vision · Strategic Direction' }}
            </p>
          </div>
        </section>

        <!-- 6. TIMER FOCUS -->
        <section v-else-if="stage.mode === 'TIMER_FOCUS'" key="timer" class="text-center w-full max-w-4xl space-y-6">
          <Transition name="attr-luxury" mode="out-in">
            <div :key="`${timer.session_title}-${timer.status}`" class="space-y-2.5">
              <div class="lux-down inline-flex items-center gap-2 px-4 py-1 rounded-full bg-white/10 border border-[#F5CB5C]/55 text-xs font-extrabold tracking-widest uppercase text-[#FDE68A]" style="--d: 220ms">
                <span class="w-2 h-2 rounded-full" :class="timer.status === 'RUNNING' ? 'bg-emerald-400 animate-ping' : 'bg-[#F5CB5C]'"></span>
                TIMEKEEPER · {{ timer.status }}
              </div>
              <h1 class="lux-rise font-ppt-serif gold-metallic-shimmer text-3xl md:text-5xl font-bold" style="--d: 400ms">{{ timer.session_title }}</h1>
              <div class="lux-line h-0.5 w-44 mx-auto bg-gradient-to-r from-transparent via-[#F5CB5C] to-transparent" style="--d: 560ms"></div>
            </div>
          </Transition>
          <div class="relative inline-block">
            <div
              class="xpansion-halo pointer-events-none absolute -inset-x-10 -inset-y-4 rounded-full"
              :style="{
                background:
                  remSec === 0
                    ? 'radial-gradient(circle, rgba(244,63,94,0.28) 0%, transparent 72%)'
                    : remSec <= 300
                      ? 'radial-gradient(circle, rgba(245,203,92,0.24) 0%, transparent 72%)'
                      : 'radial-gradient(circle, rgba(145,28,203,0.24) 0%, transparent 72%)',
              }"
            ></div>
            <div
              class="lux-hero-zoom relative font-ppt-num text-[120px] md:text-[180px] font-bold leading-none"
              style="--d: 780ms"
              :class="remSec === 0 ? 'text-rose-400 animate-pulse' : remSec <= 300 ? 'text-[#F5CB5C]' : 'text-white'"
            >
              {{ formattedTime }}
            </div>
          </div>
          <div class="lux-rise max-w-3xl mx-auto h-5 rounded-full bg-white/15 overflow-hidden p-1" style="--d: 960ms">
            <div
              class="h-full rounded-full transition-all duration-700"
              :class="remSec <= 300 ? 'bg-[#F5CB5C]' : 'bg-gradient-to-r from-[#AF6CDA] via-[#F5CB5C] to-[#FB4E6B]'"
              :style="{ width: `${timerProgressPct}%` }"
            ></div>
          </div>
          <Transition name="attr-luxury" mode="out-in">
            <div
              v-if="timer.flash_cue_text"
              :key="timer.flash_cue_text"
              class="max-w-2xl mx-auto p-4 rounded-2xl bg-[#FB4E6B] text-white text-2xl font-extrabold flex items-center justify-center gap-3 shadow-2xl"
            >
              <PhWarning weight="duotone" class="w-7 h-7 shrink-0" />
              {{ timer.flash_cue_text }}
            </div>
          </Transition>
        </section>

        <!-- 7. PHOTO WALL (SYNCHRONIZED WITH /wall) -->
        <section v-else-if="stage.mode === 'PHOTO_WALL'" key="wall" class="w-full max-w-6xl space-y-4">
          <div class="lux-down flex items-center justify-between" style="--d: 260ms">
            <h1 class="font-ppt-serif gold-metallic-shimmer text-2xl md:text-3xl font-bold">
              Photo Wall
            </h1>
          </div>
          <StageWallBoard
            :photos="wallData.photos"
            :resolutions="wallData.resolutions"
            :config="wallData.config"
            :spotlight="wallSpotlight"
            :res-idx="resIdx"
            @clear-spotlight="wallSpotlight = null"
          />
        </section>

        <!-- 8. QUIZ LIVE (Shared Modern Quiz Board Component) -->
        <section v-else-if="stage.mode === 'QUIZ_LIVE'" key="quiz" class="w-full max-w-5xl">
          <StageQuizBoard :quiz-data="quizData" />
        </section>

        <!-- 9. CUSTOM SLIDE (WISUDA / AWARDING / QUOTE / BREAK) -->
        <section v-else-if="stage.mode === 'CUSTOM_SLIDE'" :key="`custom-${stage.custom_title}`" class="text-center max-w-4xl space-y-6">
          <div
            class="lux-down card-sheen inline-block px-5 py-2 rounded-full bg-[#090D30]/85 border border-[#F5CB5C]/80 text-sm font-extrabold tracking-widest uppercase text-[#F5CB5C]"
            style="--d: 260ms"
          >
            {{ stage.custom_badge || 'ELOK 2027 XPANSION' }}
          </div>
          <h1 class="lux-hero-zoom font-ppt-serif gold-metallic-shimmer text-4xl md:text-6xl font-bold leading-tight" style="--d: 520ms">
            {{ stage.custom_title }}
          </h1>
          <div class="lux-line h-0.5 w-64 mx-auto bg-gradient-to-r from-transparent via-[#F5CB5C] to-transparent" style="--d: 780ms"></div>
          <p class="lux-rise text-xl md:text-2xl text-[#E8EEFF] leading-relaxed" style="--d: 960ms">
            {{ stage.custom_subtitle }}
          </p>
        </section>

        <!-- 10. IMPORTED PPTX SLIDE RENDERER (SESUAI ISI & JUMLAH PPT) -->
        <section
          v-else-if="stage.mode === 'PPT_SLIDE'"
          :key="`ppt-${stage.ppt_deck_id || 0}-${stage.ppt_slide_number || 1}`"
          :class="isFullBleedSlide ? 'w-full h-screen' : 'w-full max-w-6xl'"
        >
          <div v-if="!activePPTSlide" class="text-center space-y-4">
            <h1 class="lux-rise gold-metallic-shimmer text-4xl font-extrabold" style="--d: 240ms">
              Menunggu Slide
            </h1>
          </div>

          <!-- FULL_IMAGE LAYOUT (Opsi 1: Full-Bleed Borderless Cinema Mode, zero double-frame/double-logo) -->
          <div
            v-else-if="activePPTSlide.layout_hint === 'FULL_IMAGE' && activePPTSlide.image_url"
            class="w-full h-screen flex items-center justify-center bg-[#060818] overflow-hidden"
          >
            <img
              :src="activePPTSlide.image_url"
              :alt="activePPTSlide.title"
              class="w-full h-full object-contain select-none"
            />
          </div>

          <!-- HERO LAYOUT (Pure Cover Slide without bullets or foreground image) -->
          <div
            v-else-if="activePPTSlide.layout_hint === 'HERO' && !(activePPTSlide.bullets?.length) && !activePPTSlide.image_url"
            class="text-center max-w-4xl mx-auto space-y-6"
          >
            <div
              class="lux-down card-sheen inline-block px-5 py-2 rounded-full bg-[#090D30]/85 border border-[#F5CB5C]/80 text-xs font-extrabold tracking-widest uppercase text-[#F5CB5C]"
              style="--d: 220ms"
            >
              {{ activePPTSlide.badge || `${activePPTDeck?.title || 'PRESENTASI'} · SLIDE ${activePPTSlide.slide_number}/${activePPTDeck?.slide_count || 1}` }}
            </div>
            <div class="relative inline-flex items-center justify-center py-2">
              <div
                class="xpansion-halo pointer-events-none absolute -inset-x-10 -inset-y-4 rounded-full"
                style="background: radial-gradient(circle, rgba(245, 203, 92, 0.28), rgba(145, 28, 203, 0.14), transparent 72%)"
              ></div>
              <div class="xpansion-flare pointer-events-none absolute inset-x-0 top-1/2 -translate-y-1/2 h-[2px] bg-gradient-to-r from-transparent via-[#FFF6C6] to-transparent"></div>
              <img
                v-if="activePPTSlide.title?.toUpperCase().includes('XPANSION')"
                :src="xpansionHeroImg"
                :alt="activePPTSlide.title"
                class="xpansion-hero-float relative w-[300px] sm:w-[420px] md:w-[500px] h-auto object-contain mx-auto drop-shadow-[0_14px_30px_rgba(4,6,24,0.65)]"
                style="--d: 420ms"
              />
              <h1 v-else class="relative lux-hero-zoom font-ppt-serif gold-metallic-shimmer text-4xl md:text-6xl font-bold leading-tight" style="--d: 480ms">
                {{ activePPTSlide.title }}
              </h1>
            </div>
            <div class="lux-line h-0.5 w-64 mx-auto bg-gradient-to-r from-transparent via-[#F5CB5C] to-transparent" style="--d: 760ms"></div>
            <p v-if="activePPTSlide.subtitle" class="lux-rise text-xl md:text-2xl text-[#E8EEFF] leading-relaxed" style="--d: 940ms">
              {{ activePPTSlide.subtitle }}
            </p>
          </div>

          <!-- SPLIT IMAGE / CONTENT LAYOUT -->
          <div
            v-else
            class="grid grid-cols-1 gap-6 items-center"
            :class="activePPTSlide.image_url ? 'lg:grid-cols-12' : 'max-w-5xl mx-auto'"
          >
            <div :class="activePPTSlide.image_url ? 'lg:col-span-7 space-y-4' : 'space-y-4'">
              <div class="space-y-2.5">
                <div
                  class="lux-down inline-flex items-center gap-2 px-4 py-1.5 rounded-full bg-[#090D30]/85 border border-[#F5CB5C]/70 text-xs font-extrabold tracking-widest uppercase text-[#FDE68A]"
                  style="--d: 220ms"
                >
                  <span>{{ activePPTSlide.badge || activePPTDeck?.title || 'PRESENTASI' }}</span>
                  <span class="text-[#F5CB5C]">·</span>
                  <span>Slide {{ activePPTSlide.slide_number }} / {{ activePPTDeck?.slide_count || activePPTSlide.slide_number }}</span>
                </div>
                <h1 class="lux-rise font-ppt-serif gold-metallic-shimmer text-3xl md:text-5xl font-bold leading-tight" style="--d: 400ms">
                  {{ activePPTSlide.title }}
                </h1>
                <div class="lux-line h-0.5 w-52 bg-gradient-to-r from-[#F5CB5C] to-transparent" style="--d: 580ms"></div>
                <p v-if="activePPTSlide.subtitle" class="lux-rise text-lg md:text-xl text-[#E8EEFF] font-medium" style="--d: 720ms">
                  {{ activePPTSlide.subtitle }}
                </p>
              </div>

              <div
                v-if="activePPTSlide.bullets?.length"
                class="grid grid-cols-1 gap-2.5"
                :class="
                  !activePPTSlide.image_url && activePPTSlide.bullets.length >= 16
                    ? 'md:grid-cols-3'
                    : !activePPTSlide.image_url && activePPTSlide.bullets.length >= 6
                      ? 'md:grid-cols-2'
                      : ''
                "
              >
                <div
                  v-for="(item, idx) in activePPTSlide.bullets"
                  :key="idx"
                  class="card-sheen rounded-2xl bg-[#090D30]/75 border border-[#F5CB5C]/45 flex items-start gap-2.5 shadow-lg"
                  :class="[
                    !activePPTSlide.image_url && activePPTSlide.bullets.length >= 6 && idx % 2 === 1 ? 'lux-slide-right' : 'lux-slide-left',
                    activePPTSlide.bullets.length >= 16 ? 'p-2.5' : 'p-4',
                  ]"
                  :style="{ '--d': `${760 + Math.min(idx, 12) * 85}ms` }"
                >
                  <span class="w-6 h-6 rounded-lg bg-[#F5CB5C] text-[#2B0942] text-xs font-black flex items-center justify-center shrink-0 mt-0.5">
                    {{ idx + 1 }}
                  </span>
                  <span
                    class="font-semibold text-white leading-snug"
                    :class="activePPTSlide.bullets.length >= 16 ? 'text-xs md:text-sm' : 'text-base md:text-lg'"
                  >
                    {{ item }}
                  </span>
                </div>
              </div>
            </div>

            <div v-if="activePPTSlide.image_url" class="lg:col-span-5 lux-zoom" style="--d: 640ms">
              <div class="p-3 rounded-3xl bg-[#090D30]/80 border-2 border-[#F5CB5C]/75 shadow-2xl card-sheen">
                <img :src="activePPTSlide.image_url" class="w-full max-h-[440px] object-contain rounded-2xl mx-auto" />
              </div>
            </div>
          </div>
        </section>
      </Transition>
    </main>

    <footer v-if="!isFullBleedSlide" class="relative z-10 text-center text-xs tracking-widest uppercase text-[#FFF1B8]/80 pb-1">
      www.elokprinting.com · @elokprinting · 0811 744 4342
    </footer>

    <!-- Subtle 1-Click Audio Unlock Pill on /stage ONLY when Operator sends remote audio cue and browser blocked autoplay -->
    <button
      v-if="receivedRemoteAudioCue && !sound.audioUnlocked.value"
      type="button"
      class="fixed bottom-4 left-4 z-40 px-3.5 py-2 rounded-full bg-[#090D30]/90 border border-[#F5CB5C]/70 text-[#FDE68A] text-xs font-extrabold flex items-center gap-1.5 shadow-xl hover:bg-[#661190] transition-colors"
      @click="sound.unlockAudio()"
    >
      <PhSpeakerHigh :size="15" weight="duotone" />
      Aktifkan Audio Panggung
    </button>
  </StageBackdrop>
</template>
