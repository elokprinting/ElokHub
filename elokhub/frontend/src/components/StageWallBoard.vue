<script setup lang="ts">
import { ref, computed, watch, onMounted, onUnmounted } from 'vue'
import type { WallConfig, WallSpotlightPayload } from '../types/elok'
import {
  PhAperture,
  PhHeart,
  PhSparkle,
  PhStar,
} from '@phosphor-icons/vue'

const props = defineProps<{
  photos: any[]
  resolutions: any[]
  config?: WallConfig
  spotlight?: WallSpotlightPayload | null
  resIdx?: number
}>()

const emit = defineEmits<{
  (e: 'clearSpotlight'): void
}>()

const pageIdx = ref(0)
let pageTimer: number | null = null

const effectiveLimit = computed(() => {
  const n = Number(props.config?.grid_limit || 8)
  return n === 4 || n === 6 ? n : 8
})

const effectiveIntervalMs = computed(() => {
  const sec = Number(props.config?.interval_sec || 6)
  return Math.max(3, sec) * 1000
})

const animStyle = computed(() => props.config?.animation_style || 'MORPH_ZOOM')

const totalPages = computed(() => {
  if (!props.photos.length) return 1
  return Math.max(1, Math.ceil(props.photos.length / effectiveLimit.value))
})

const visiblePhotos = computed(() => {
  const start = (pageIdx.value % totalPages.value) * effectiveLimit.value
  return props.photos.slice(start, start + effectiveLimit.value)
})

const gridColsClass = computed(() => {
  if (effectiveLimit.value === 4) return 'grid-cols-2 md:grid-cols-4'
  if (effectiveLimit.value === 6) return 'grid-cols-2 md:grid-cols-3'
  return 'grid-cols-2 md:grid-cols-4'
})

function cardAnimClass(idx: number): string {
  switch (animStyle.value) {
    case 'PARALLAX_GLIDE':
      return idx % 2 === 0 ? 'wall-anim-parallax-l' : 'wall-anim-parallax-r'
    case 'POLAROID_DROP':
      return idx % 2 === 0 ? 'wall-anim-polaroid-even' : 'wall-anim-polaroid-odd'
    case 'CASCADE_RISE':
      return 'wall-anim-cascade'
    default:
      return 'wall-anim-morph'
  }
}

function restartPageRotation() {
  if (pageTimer) {
    clearInterval(pageTimer)
    pageTimer = null
  }
  pageTimer = window.setInterval(() => {
    if (totalPages.value > 1 && !props.spotlight) {
      pageIdx.value = (pageIdx.value + 1) % totalPages.value
    }
  }, effectiveIntervalMs.value)
}

watch([effectiveIntervalMs, totalPages], () => {
  if (pageIdx.value >= totalPages.value) pageIdx.value = 0
  restartPageRotation()
})

const localResIdx = ref(0)
let resTimer: number | null = null

const activeResIdx = computed(() => {
  const idx = props.resIdx !== undefined ? props.resIdx : localResIdx.value
  if (!props.resolutions.length) return 0
  return idx % props.resolutions.length
})

const MONTH_ID = ['Jan', 'Feb', 'Mar', 'Apr', 'Mei', 'Jun', 'Jul', 'Agu', 'Sep', 'Okt', 'Nov', 'Des']
function formatTimeBadge(raw?: string): string {
  if (!raw) return ''
  const parts = raw.trim().split(' ')
  const dParts = (parts[0] || '').split('-')
  const tParts = (parts[1] || '').split(':')
  if (dParts.length === 3) {
    const mo = MONTH_ID[Math.max(0, Math.min(11, Number(dParts[1]) - 1))]
    const tm = tParts.length >= 2 ? ` · ${tParts[0]}.${tParts[1]}` : ''
    return `${Number(dParts[2])} ${mo}${tm}`
  }
  return ''
}

onMounted(() => {
  restartPageRotation()
  if (props.resIdx === undefined) {
    resTimer = window.setInterval(() => {
      if (props.resolutions.length > 0) {
        localResIdx.value = (localResIdx.value + 1) % props.resolutions.length
      }
    }, 6500)
  }
})

onUnmounted(() => {
  if (pageTimer) clearInterval(pageTimer)
  if (resTimer) clearInterval(resTimer)
})
</script>

<template>
  <div class="w-full space-y-4">
    <!-- Status & Rotation Metadata Bar -->
    <div class="flex flex-wrap items-center justify-between gap-2 text-xs">
      <div class="flex items-center gap-2">
        <span class="px-3 py-1 rounded-full bg-[#090D30]/85 border border-[#F5CB5C]/55 text-[#FDE68A] font-bold">
          {{
            config?.source_mode === 'FEATURED'
              ? 'Kurasi Sorotan Panitia'
              : config?.source_mode === 'OFFICIAL_FG'
              ? 'Dokumentasi Resmi FG Andra'
              : 'Semua Momen Resmi & Instan'
          }}
        </span>
        <span class="hidden sm:inline-block px-2.5 py-1 rounded-full bg-white/10 border border-white/15 text-[#E8EEFF] font-semibold">
          Animasi: {{ animStyle.replace('_', ' ') }}
        </span>
      </div>
      <div class="px-3 py-1 rounded-full bg-[#090D30]/85 border border-[#F5CB5C]/45 text-[#FDE68A] font-bold tabular-nums">
        {{ photos.length }} Foto <span v-if="totalPages > 1">· Halaman {{ (pageIdx % totalPages) + 1 }}/{{ totalPages }}</span>
      </div>
    </div>

    <!-- Main Stage Wall Area (Spotlight Hero vs Animated Grid Collage) -->
    <div style="perspective: 1400px">
      <Transition name="stage-grand" mode="out-in">
        <!-- LIVE SPOTLIGHT HERO POPUP -->
        <div
          v-if="spotlight"
          :key="`spot-${spotlight.triggered_at_ms}-${spotlight.photo.id}`"
          class="max-w-3xl mx-auto rounded-3xl bg-[#090D30]/90 border-2 border-[#F5CB5C] p-5 md:p-6 shadow-2xl card-sheen space-y-4"
        >
          <div class="flex flex-wrap items-center justify-between gap-2">
            <span class="px-3.5 py-1 rounded-full bg-[#F5CB5C] text-[#2B0942] text-xs font-black tracking-widest uppercase flex items-center gap-1.5">
              <PhSparkle weight="duotone" class="w-3.5 h-3.5" /> LIVE SPOTLIGHT MOMENT
            </span>
            <span class="text-xs font-bold text-[#E8EEFF]">
              Dipilih oleh <strong class="text-[#FDE68A]">{{ spotlight.triggered_by }}</strong>
            </span>
          </div>

          <div class="grid grid-cols-1 md:grid-cols-12 gap-5 items-center">
            <div class="md:col-span-7 rounded-2xl overflow-hidden border border-[#F5CB5C]/50 bg-[#0B0910] aspect-[4/3]">
              <img :src="spotlight.photo.url" class="w-full h-full object-cover lux-hero-zoom" />
            </div>
            <div class="md:col-span-5 space-y-3 text-left">
              <span class="inline-block px-3 py-1 rounded-full bg-[#911CCB]/40 border border-[#AF6CDA]/50 text-[#FDE68A] text-xs font-bold">
                #{{ spotlight.photo.category }}
              </span>
              <h2 class="font-ppt-serif gold-metallic-shimmer text-2xl md:text-3xl font-bold leading-snug">
                {{ spotlight.photo.uploader_name }}
              </h2>
              <div class="text-xs text-[#B6C0EA] font-semibold">
                {{ spotlight.photo.uploader_division }} {{ formatTimeBadge(spotlight.photo.created_at) }}
              </div>
              <p v-if="spotlight.photo.caption" class="text-sm md:text-base text-white/95 leading-relaxed">
                "{{ spotlight.photo.caption }}"
              </p>
              <button
                @click="emit('clearSpotlight')"
                class="text-[11px] text-[#FDE68A]/70 hover:text-[#FDE68A] underline"
              >
                Kembali ke Kolase Wall
              </button>
            </div>
          </div>
        </div>

        <!-- EMPTY WALL -->
        <div
          v-else-if="photos.length === 0"
          key="wall-empty"
          class="max-w-2xl mx-auto p-10 rounded-3xl bg-[#090D30]/75 border border-[#F5CB5C]/50 text-center space-y-4 card-sheen"
        >
          <div class="relative inline-flex items-center justify-center">
            <div
              class="xpansion-halo pointer-events-none absolute -inset-6 rounded-full"
              style="background: radial-gradient(circle, rgba(245, 203, 92, 0.28), transparent 72%)"
            ></div>
            <PhAperture weight="duotone" class="lux-zoom relative w-14 h-14 text-[#F5CB5C]" style="--d: 320ms" />
          </div>
          <h2 class="lux-rise gold-metallic-shimmer text-2xl md:text-3xl font-extrabold" style="--d: 520ms">
            Belum Ada Foto di Photo Wall
          </h2>
          <div class="lux-line h-0.5 w-48 mx-auto bg-gradient-to-r from-transparent via-[#F5CB5C] to-transparent" style="--d: 720ms"></div>
          <p class="lux-rise text-sm md:text-base text-[#E8EEFF]" style="--d: 880ms">
            Ambil momen lewat tab <strong>Instan</strong> atau kirim foto dari <strong>Feed IG</strong> peserta, maupun unggah lewat <strong>Dokumentasi Studio</strong>.
          </p>
        </div>

        <!-- ROTATING ANIMATED PHOTO GRID -->
        <div
          v-else
          :key="`wall-page-${pageIdx % totalPages}-${animStyle}-${effectiveLimit}`"
          class="grid gap-4 md:gap-5"
          :class="gridColsClass"
        >
          <div
            v-for="(ph, idx) in visiblePhotos"
            :key="ph.id"
            :style="{ '--d': `${180 + idx * 120}ms` }"
            class="transition-all"
            :class="[
              cardAnimClass(idx),
              animStyle === 'POLAROID_DROP'
                ? 'rounded-2xl bg-white p-2.5 pb-3.5 text-[#2B0942] shadow-2xl border-2 border-[#F5CB5C]/70'
                : 'card-sheen rounded-3xl bg-white/10 backdrop-blur-md p-2.5 border border-[#F5CB5C]/35 shadow-2xl text-white',
            ]"
          >
            <div class="relative overflow-hidden rounded-xl aspect-square bg-[#0B0910]">
              <img :src="ph.url" class="w-full h-full object-cover" loading="lazy" />
              <span
                v-if="ph.is_featured"
                class="absolute top-2 left-2 px-2 py-0.5 rounded-full bg-[#2B0942]/80 text-[#FDE68A] text-[10px] font-extrabold flex items-center gap-1"
              >
                <PhStar weight="fill" class="w-3 h-3" /> Sorotan
              </span>
              <span
                v-if="ph.reaction_count > 0"
                class="absolute bottom-2 right-2 px-2 py-0.5 rounded-full bg-black/65 text-white text-[10px] font-bold flex items-center gap-1"
              >
                <PhHeart weight="fill" class="w-3 h-3 fill-rose-400 text-rose-400" /> {{ ph.reaction_count }}
              </span>
            </div>

            <div class="pt-2.5 px-1 space-y-0.5">
              <div class="flex items-center justify-between gap-1">
                <span
                  class="text-xs font-extrabold truncate"
                  :class="animStyle === 'POLAROID_DROP' ? 'text-[#661190]' : 'text-[#FDE68A]'"
                >
                  {{ ph.uploader_name }}
                </span>
                <span
                  class="text-[10px] font-semibold shrink-0"
                  :class="animStyle === 'POLAROID_DROP' ? 'text-[#6B5B7B]' : 'text-[#B6C0EA]'"
                >
                  {{ formatTimeBadge(ph.created_at) }}
                </span>
              </div>
              <div
                v-if="ph.caption"
                class="text-xs truncate"
                :class="animStyle === 'POLAROID_DROP' ? 'text-[#2B0942]/90 font-semibold' : 'text-white/90'"
              >
                {{ ph.caption }}
              </div>
              <div
                v-else
                class="text-[11px] truncate"
                :class="animStyle === 'POLAROID_DROP' ? 'text-[#6B5B7B]' : 'text-[#E8EEFF]/75'"
              >
                #{{ ph.category }}
              </div>
            </div>
          </div>
        </div>
      </Transition>
    </div>

    <!-- Rotating Resolusi 2027 Footer Card -->
    <Transition name="attr-luxury" mode="out-in">
      <div
        v-if="resolutions.length > 0"
        :key="activeResIdx"
        class="card-sheen p-4 rounded-2xl bg-[#090D30]/85 border border-[#F5CB5C]/65 flex items-center gap-3 shadow-lg"
      >
        <PhSparkle weight="duotone" class="w-6 h-6 text-[#FDE68A] shrink-0" />
        <div class="min-w-0">
          <div class="text-xs font-bold text-[#FDE68A]">
            Resolusi 2027 — {{ resolutions[activeResIdx]?.full_name }} ({{ resolutions[activeResIdx]?.division }})
          </div>
          <p class="text-sm md:text-base font-bold text-white truncate">"{{ resolutions[activeResIdx]?.content }}"</p>
        </div>
      </div>
    </Transition>
  </div>
</template>
