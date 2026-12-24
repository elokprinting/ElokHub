<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useEventStore } from '../../stores/event'
import { useParticipantStore } from '../../stores/participant'
import { useTheme } from '../../composables/useTheme'
import { apiRequest } from '../../api/client'
import {
  renderPhotoboothCanvas,
  DEFAULT_STRIP3_TEMPLATE,
  DEFAULT_STRIP4_TEMPLATE,
  DEFAULT_GRID_TEMPLATE,
  type PhotoboothLayout,
} from '../../composables/usePhotobooth'
import type { PhotoItem, PhotoboothTemplateItem, ReactionCode } from '../../types/elok'
import {
  PhArrowSquareOut,
  PhBookmarkSimple,
  PhCalendarBlank,
  PhCamera,
  PhCheckCircle,
  PhDownloadSimple,
  PhFilmStrip,
  PhFlame,
  PhHeart,
  PhImages,
  PhMagnifyingGlass,
  PhPlus,
  PhShareNetwork,
  PhSparkle,
  PhSquaresFour,
  PhStar,
  PhTelevisionSimple,
  PhThumbsUp,
  PhUser,
  PhX,
  PhSun,
  PhMoon,
  PhTrash,
} from '@phosphor-icons/vue'

const route = useRoute()
const router = useRouter()
const eventStore = useEventStore()
const participantStore = useParticipantStore()
const { isDark, toggleTheme } = useTheme()

type ViewTab = 'feed' | 'bank' | 'photobooth'
const initialTab = route.query.tab === 'bank' ? 'bank' : route.query.tab === 'photobooth' ? 'photobooth' : 'feed'
const viewMode = ref<ViewTab>(initialTab)

const activeCategory = ref('Semua')
const storyCategories = [
  'Semua',
  'Sorotan',
  'Instan Momen',
  'Pembukaan',
  'Evaluasi & Launching',
  'Wisuda LDP',
  'Awarding & Malam',
  'Free-Q-Me Time',
  'Dokumentasi Panitia',
]

// Feed Instagram Double-tap Heart Pop State
const burstPhotoId = ref<number | null>(null)
let lastTapTime = 0
let lastTapId = 0

// Bank Foto Filters & Lightbox
const bankSearch = ref('')
const bankSource = ref<'ALL' | 'OFFICIAL_FG' | 'INSTAN_CAMERA'>('ALL')
const bankSort = ref<'NEWEST' | 'POPULAR'>('NEWEST')
const activeLightboxPhoto = ref<PhotoItem | null>(null)
const wallToastMsg = ref('')
let wallToastTimer: number | null = null

// Photobooth State
const selectedUrls = ref<string[]>([])
const pbLayout = ref<PhotoboothLayout>('strip3')
const pbTemplateSlug = ref<string>(DEFAULT_STRIP3_TEMPLATE.slug)
const pbLabel = ref('')
const pbCanvas = ref<HTMLCanvasElement | null>(null)
const pbRendering = ref(false)
const pbError = ref('')

const neededCount = computed(() => (pbLayout.value === 'strip3' ? 3 : 4))

const availableBoothTemplates = computed<PhotoboothTemplateItem[]>(() => {
  const raw =
    eventStore.photoboothTemplates.length > 0
      ? eventStore.photoboothTemplates
      : [DEFAULT_STRIP3_TEMPLATE, DEFAULT_STRIP4_TEMPLATE, DEFAULT_GRID_TEMPLATE]
  const active = raw.filter((t) => t.is_active)
  const matching = active.filter((t) => t.layout_scope === 'ALL' || t.layout_scope === pbLayout.value)
  if (matching.length > 0) return matching
  if (pbLayout.value === 'grid2x2') return [DEFAULT_GRID_TEMPLATE]
  if (pbLayout.value === 'strip4') return [DEFAULT_STRIP4_TEMPLATE]
  return [DEFAULT_STRIP3_TEMPLATE]
})

const selectedBoothTemplate = computed<PhotoboothTemplateItem>(() => {
  const list = availableBoothTemplates.value
  return (
    list.find((t) => t.slug === pbTemplateSlug.value) ||
    list.find((t) => t.is_default) ||
    list[0] ||
    DEFAULT_STRIP3_TEMPLATE
  )
})

watch(
  availableBoothTemplates,
  (list) => {
    if (!list.some((t) => t.slug === pbTemplateSlug.value)) {
      const def = list.find((t) => t.is_default) || list[0]
      if (def) pbTemplateSlug.value = def.slug
    }
  },
  { immediate: true }
)

// Date & Avatar Helpers (handles both "YYYY-MM-DD HH:MM:SS" and ISO-8601 "YYYY-MM-DDTHH:MM:SSZ")
const MONTH_ID = ['Jan', 'Feb', 'Mar', 'Apr', 'Mei', 'Jun', 'Jul', 'Agu', 'Sep', 'Okt', 'Nov', 'Des']

function parsePhotoTimestamp(raw?: string): { yr: string; mo: string; day: number; hh: string; mm: string } | null {
  if (!raw) return null
  const m = raw.trim().match(/^(\d{4})-(\d{2})-(\d{2})(?:[T ](\d{2}):(\d{2}))?/)
  if (!m) return null
  const yr = m[1]
  const moIdx = Math.max(0, Math.min(11, Number(m[2]) - 1))
  const day = Number(m[3])
  if (Number.isNaN(day)) return null
  return { yr, mo: MONTH_ID[moIdx], day, hh: m[4] || '', mm: m[5] || '' }
}

function formatPhotoDate(raw?: string): string {
  const p = parsePhotoTimestamp(raw)
  if (!p) return raw?.trim() || 'Hari Acara'
  const timeStr = p.hh && p.mm ? ` · ${p.hh}.${p.mm} WIB` : ''
  return `${p.day} ${p.mo} ${p.yr}${timeStr}`
}

function formatShortDate(raw?: string): string {
  const p = parsePhotoTimestamp(raw)
  if (!p) return raw?.trim() || ''
  const timeStr = p.hh && p.mm ? ` ${p.hh}.${p.mm}` : ''
  return `${p.day} ${p.mo}${timeStr}`
}

function getInitials(name?: string): string {
  if (!name) return 'EL'
  const words = name.trim().split(/\s+/)
  if (words.length >= 2) {
    return `${words[0][0]}${words[1][0]}`.toUpperCase()
  }
  return name.slice(0, 2).toUpperCase()
}

function totalReactions(ph: PhotoItem): number {
  const r = ph.reactions || { FIRE: 0, HEART: 0, CLAP: 0, SPARKLE: 0 }
  return (r.FIRE || 0) + (r.HEART || 0) + (r.CLAP || 0) + (r.SPARKLE || 0)
}

function storyThumb(cat: string): string | null {
  if (cat === 'Semua') return eventStore.photos[0]?.url || null
  if (cat === 'Sorotan') return eventStore.photos.find((p) => p.is_featured)?.url || null
  return eventStore.photos.find((p) => p.category === cat)?.url || null
}

const feedPhotos = computed(() => {
  if (activeCategory.value === 'Semua') return eventStore.photos
  if (activeCategory.value === 'Sorotan') return eventStore.photos.filter((p) => p.is_featured)
  return eventStore.photos.filter((p) => p.category === activeCategory.value)
})

const bankPhotos = computed(() => {
  const q = bankSearch.value.trim().toLowerCase()
  const filtered = eventStore.photos.filter((ph) => {
    if (bankSource.value !== 'ALL' && ph.source_type !== bankSource.value) return false
    if (activeCategory.value === 'Sorotan' && !ph.is_featured) return false
    if (activeCategory.value !== 'Semua' && activeCategory.value !== 'Sorotan' && ph.category !== activeCategory.value) {
      return false
    }
    if (q) {
      const hay = `${ph.uploader_name} ${ph.uploader_division} ${ph.caption} ${ph.category} ${ph.created_at}`.toLowerCase()
      if (!hay.includes(q)) return false
    }
    return true
  })
  if (bankSort.value === 'POPULAR') {
    return [...filtered].sort((a, b) => totalReactions(b) - totalReactions(a) || b.id - a.id)
  }
  return [...filtered].sort((a, b) => b.id - a.id)
})

const bankStats = computed(() => {
  const total = eventStore.photos.length
  const official = eventStore.photos.filter((p) => p.source_type === 'OFFICIAL_FG').length
  const instan = total - official
  return { total, official, instan }
})

// Interactions
async function sendReaction(photoId: number, emoji: ReactionCode) {
  try {
    await participantStore.reactPhoto(photoId, emoji)
    await eventStore.fetchPhotos('Semua', participantStore.token)
    if (activeLightboxPhoto.value?.id === photoId) {
      activeLightboxPhoto.value = eventStore.photos.find((p) => p.id === photoId) || null
    }
  } catch {
    // ignore if guest
  }
}

function handlePhotoTap(ph: PhotoItem) {
  const now = Date.now()
  if (lastTapId === ph.id && now - lastTapTime < 320) {
    // Instagram-style double-tap Heart burst
    burstPhotoId.value = ph.id
    window.setTimeout(() => {
      if (burstPhotoId.value === ph.id) burstPhotoId.value = null
    }, 1180)
    sendReaction(ph.id, 'HEART')
    lastTapTime = 0
    return
  }
  lastTapId = ph.id
  lastTapTime = now
  window.setTimeout(() => {
    if (lastTapId === ph.id && lastTapTime === now) {
      activeLightboxPhoto.value = ph
    }
  }, 330)
}

function downloadSinglePhoto(ph: PhotoItem) {
  const a = document.createElement('a')
  a.href = ph.url
  a.download = `Elok2027_${ph.uploader_name.replace(/\s+/g, '_')}_${ph.id}.jpg`
  document.body.appendChild(a)
  a.click()
  a.remove()
}

async function spotlightToWall(ph: PhotoItem) {
  if (!participantStore.token) {
    wallToastMsg.value = 'Silakan presensi terlebih dahulu untuk menayangkan foto ke Wall'
    return
  }
  try {
    await apiRequest('/api/public/wall/spotlight', {
      method: 'POST',
      body: JSON.stringify({ photo_id: ph.id, qr_token: participantStore.token }),
    })
    wallToastMsg.value = `Foto "${ph.uploader_name}" ditayangkan ke Live Photo Wall!`
  } catch (e: any) {
    wallToastMsg.value = e.message || 'Gagal menayangkan foto ke Photo Wall'
  } finally {
    if (wallToastTimer) clearTimeout(wallToastTimer)
    wallToastTimer = window.setTimeout(() => {
      wallToastMsg.value = ''
    }, 5000)
  }
}

// Participants may delete their own Kamera Instan photos. The photo goes to the
// committee "Sampah" (restorable), and disappears from the gallery and /wall.
function isMyPhoto(ph: PhotoItem) {
  const myId = participantStore.pass?.id
  return Boolean(myId && ph.participant_id === myId && ph.source_type === 'INSTAN_CAMERA')
}

const trashingPhotoId = ref<number | null>(null)

async function deleteMyPhoto(ph: PhotoItem) {
  if (!isMyPhoto(ph) || trashingPhotoId.value) return
  if (!confirm('Hapus foto ini?\n\nFoto akan hilang dari Galeri dan layar Photo Wall.')) return
  trashingPhotoId.value = ph.id
  try {
    await participantStore.trashPhoto(ph.id)
    if (activeLightboxPhoto.value?.id === ph.id) activeLightboxPhoto.value = null
    selectedUrls.value = selectedUrls.value.filter((u) => u !== ph.url)
    eventStore.photos = eventStore.photos.filter((p) => p.id !== ph.id)
    wallToastMsg.value = 'Foto berhasil dihapus'
    eventStore.fetchPhotos('Semua', participantStore.token)
  } catch (e: any) {
    wallToastMsg.value = e.message || 'Gagal menghapus foto'
  } finally {
    trashingPhotoId.value = null
    if (wallToastTimer) clearTimeout(wallToastTimer)
    wallToastTimer = window.setTimeout(() => {
      wallToastMsg.value = ''
    }, 4000)
  }
}

function togglePhotoSelection(url: string) {
  const idx = selectedUrls.value.indexOf(url)
  if (idx >= 0) {
    selectedUrls.value.splice(idx, 1)
  } else {
    if (selectedUrls.value.length >= neededCount.value) {
      selectedUrls.value.shift()
    }
    selectedUrls.value.push(url)
  }
}

function addLocalPhonePhoto(e: Event) {
  const files = (e.target as HTMLInputElement).files
  if (!files) return
  Array.from(files).forEach((f) => {
    const u = URL.createObjectURL(f)
    if (selectedUrls.value.length >= neededCount.value) {
      selectedUrls.value.shift()
    }
    selectedUrls.value.push(u)
  })
}

async function generatePhotobooth() {
  if (!pbCanvas.value) return
  pbRendering.value = true
  pbError.value = ''
  try {
    await renderPhotoboothCanvas(pbCanvas.value, {
      imageUrls: selectedUrls.value,
      layout: pbLayout.value,
      template: selectedBoothTemplate.value,
      customLabel: pbLabel.value,
      // Never fall back to the real hotel name: it stays hidden until revealed.
      venueLabel: eventStore.info?.venue_name || 'Jambi',
    })
  } catch (e: any) {
    pbError.value = e.message || 'Gagal merender Photobooth Strip'
  } finally {
    pbRendering.value = false
  }
}

function downloadPhotoboothPNG() {
  if (!pbCanvas.value) return
  const link = document.createElement('a')
  link.download = `Elok2027_Photobooth_${selectedBoothTemplate.value.slug}_${Date.now()}.png`
  link.href = pbCanvas.value.toDataURL('image/png')
  link.click()
}

async function sharePhotoboothPNG() {
  if (!pbCanvas.value) return
  const blob = await new Promise<Blob | null>((resolve) => pbCanvas.value!.toBlob(resolve, 'image/png'))
  if (!blob) return downloadPhotoboothPNG()
  const file = new File([blob], 'Elok2027_Photobooth.png', { type: 'image/png' })
  if (navigator.share && navigator.canShare?.({ files: [file] })) {
    try {
      await navigator.share({
        title: 'Elok 2027 Xpansion Photobooth',
        files: [file],
      })
      return
    } catch {
      // fallback download
    }
  }
  downloadPhotoboothPNG()
}

watch([selectedUrls, pbLayout, selectedBoothTemplate, pbLabel], () => {
  if (viewMode.value === 'photobooth') {
    generatePhotobooth()
  }
}, { deep: true })

watch(viewMode, (m) => {
  if (m === 'photobooth') {
    setTimeout(generatePhotobooth, 80)
  }
})

onMounted(async () => {
  await Promise.all([
    eventStore.fetchEventInfo(),
    eventStore.fetchPhotos('Semua', participantStore.token),
    eventStore.fetchPhotoboothTemplates(),
    // Needed to know which photos are the participant's own (delete button).
    participantStore.token && !participantStore.pass ? participantStore.refreshPass().catch(() => null) : null,
  ])
  if (viewMode.value === 'photobooth') {
    setTimeout(generatePhotobooth, 80)
  }
  eventStore.connectSSE({
    onWallUpdated: () => eventStore.fetchPhotos('Semua', participantStore.token),
    onSettingsUpdated: () => eventStore.fetchPhotoboothTemplates(),
  })
})
</script>

<template>
  <div
    class="min-h-[100dvh] px-3.5 sm:px-6 lg:px-8 pt-[max(1rem,env(safe-area-inset-top))] sm:pt-7 pb-safe-dock transition-colors duration-300"
    :class="isDark ? 'elok-studio-dark' : 'elok-grid-bg text-[#2B0942]'"
  >
    <div class="max-w-6xl mx-auto space-y-4">
      <!-- Responsive Header + 3 Mode Tabs -->
      <div class="flex flex-col md:flex-row md:items-center md:justify-between gap-3">
        <!-- Instagram-Style Sticky Top App Header -->
        <header style="--d: 0ms" class="elok-card-in flex items-center justify-between gap-3 px-1">
          <div class="min-w-0">
            <h1 class="text-xl sm:text-2xl font-black tracking-tight text-[#2B0942] truncate">Galeri</h1>
          </div>
          <div class="flex items-center gap-1.5 shrink-0">
            <button
              type="button"
              :title="isDark ? 'Tema Terang' : 'Tema Gelap'"
              class="p-2 rounded-xl bg-white border border-[#DCDFF2] text-[#661190] flex items-center justify-center shadow-xs"
              @click="toggleTheme"
            >
              <PhSun v-if="isDark" :size="16" weight="duotone" class="text-[#FFCB80]" />
              <PhMoon v-else :size="16" weight="duotone" />
            </button>
            <button
              @click="router.push('/instan')"
              class="px-3 py-2 rounded-xl elok-purple-grad text-white text-xs font-bold flex items-center gap-1.5 shadow-xs"
              title="Posting Foto"
            >
              <PhCamera weight="duotone" class="w-4 h-4" /> Posting
            </button>
            <a
              v-if="eventStore.info?.gdrive_documentation_url"
              :href="eventStore.info.gdrive_documentation_url"
              target="_blank"
              class="px-2.5 py-2 rounded-xl bg-white border border-[#DCDFF2] text-xs font-bold text-[#661190] flex items-center gap-1 shadow-xs"
              title="Google Drive"
            >
              <PhArrowSquareOut weight="bold" class="w-3.5 h-3.5" /> Drive
            </a>
          </div>
        </header>

        <!-- 3 Mode Tabs -->
        <div style="--d: 80ms" class="elok-card-in grid grid-cols-3 md:w-[380px] gap-1.5 p-1 rounded-2xl bg-white border border-[#DCDFF2] shadow-xs shrink-0">
          <button
            @click="viewMode = 'feed'"
            class="py-2.5 px-2 rounded-xl text-xs font-extrabold flex items-center justify-center gap-1.5 transition-all"
            :class="viewMode === 'feed' ? 'elok-purple-grad text-white shadow-xs' : 'text-[#6B5B7B]'"
          >
            <PhImages weight="duotone" class="w-4 h-4 shrink-0" />
            <span>Feed</span>
          </button>
          <button
            @click="viewMode = 'bank'"
            class="py-2.5 px-2 rounded-xl text-xs font-extrabold flex items-center justify-center gap-1.5 transition-all"
            :class="viewMode === 'bank' ? 'elok-purple-grad text-white shadow-xs' : 'text-[#6B5B7B]'"
          >
            <PhSquaresFour weight="duotone" class="w-4 h-4 shrink-0" />
            <span>Arsip</span>
          </button>
          <button
            @click="viewMode = 'photobooth'"
            class="py-2.5 px-2 rounded-xl text-xs font-extrabold flex items-center justify-center gap-1.5 transition-all"
            :class="viewMode === 'photobooth' ? 'elok-purple-grad text-white shadow-xs' : 'text-[#6B5B7B]'"
          >
            <PhFilmStrip weight="duotone" class="w-4 h-4 shrink-0" />
            <span>Photobooth</span>
          </button>
        </div>
      </div>

      <!-- ==================== TAB 1: INSTAGRAM FEED ==================== -->
      <Transition name="elok-tab" mode="out-in">
      <div v-if="viewMode === 'feed'" key="ig-feed" class="space-y-3.5">
        <!-- Instagram Stories / Highlights Ring Bar -->
        <div style="--d: 60ms" class="elok-card-in bg-white rounded-3xl border border-[#DCDFF2] px-3 py-3 shadow-xs">
          <div class="flex items-start gap-3 overflow-x-auto no-scrollbar">
            <button
              v-for="cat in storyCategories"
              :key="cat"
              @click="activeCategory = cat"
              class="flex flex-col items-center gap-1.5 shrink-0 w-16 group"
            >
              <div
                class="w-14 h-14 rounded-full p-[2.5px] transition-all"
                :class="
                  activeCategory === cat
                    ? 'bg-gradient-to-tr from-[#661190] via-[#911CCB] to-[#F5CB5C] shadow-md scale-105'
                    : 'bg-[#DCDFF2]'
                "
              >
                <div class="w-full h-full rounded-full bg-white p-[2px] overflow-hidden flex items-center justify-center">
                  <img
                    v-if="storyThumb(cat)"
                    :src="storyThumb(cat)!"
                    class="w-full h-full object-cover rounded-full"
                    loading="lazy"
                  />
                  <div
                    v-else
                    class="w-full h-full rounded-full bg-[#F4F2FA] text-[#661190] flex items-center justify-center"
                  >
                    <PhStar weight="duotone" v-if="cat === 'Sorotan'" class="w-5 h-5" />
                    <PhSparkle weight="duotone" v-else class="w-5 h-5" />
                  </div>
                </div>
              </div>
              <span
                class="text-[10px] leading-tight text-center truncate w-full"
                :class="activeCategory === cat ? 'font-extrabold text-[#661190]' : 'font-semibold text-[#6B5B7B]'"
              >
                {{ cat }}
              </span>
            </button>
          </div>
        </div>

        <!-- Empty State -->
        <div
          v-if="feedPhotos.length === 0"
          class="p-8 rounded-3xl bg-white border border-[#DCDFF2] text-center space-y-3 text-xs text-[#6B5B7B] elok-card-in"
        >
          <div class="elok-float w-fit mx-auto">
            <PhCamera weight="duotone" class="w-8 h-8 text-[#911CCB]" />
          </div>
          <p>
            Belum ada foto pada momen <strong>{{ activeCategory }}</strong>. Jadilah yang pertama memotret momen!
          </p>
          <button
            @click="router.push('/instan')"
            class="px-4 py-2.5 rounded-xl elok-purple-grad text-white font-bold inline-flex items-center gap-1.5"
          >
            <PhCamera weight="duotone" class="w-4 h-4" /> Ambil Foto
          </button>
        </div>

        <!-- Instagram Post Feed Stream (1 col HP, 2 cols Tablet/Laptop, 3 cols PC) -->
        <div v-else class="grid grid-cols-1 md:grid-cols-2 xl:grid-cols-3 gap-4 items-start">
        <article
          v-for="(ph, idx) in feedPhotos"
          :key="ph.id"
          :style="{ '--d': `${Math.min(idx * 55, 360)}ms` }"
          class="elok-card-in rounded-3xl bg-white border border-[#DCDFF2] overflow-hidden shadow-xs"
        >
          <!-- IG Post Header -->
          <div class="px-3.5 py-2.5 flex items-center justify-between gap-2">
            <div class="flex items-center gap-2.5 min-w-0">
              <div
                class="w-9 h-9 rounded-full p-[2px] shrink-0"
                :class="
                  ph.source_type === 'OFFICIAL_FG'
                    ? 'bg-gradient-to-tr from-[#661190] to-[#F5CB5C]'
                    : 'bg-gradient-to-tr from-[#911CCB] to-[#AF6CDA]'
                "
              >
                <div class="w-full h-full rounded-full bg-[#2B0942] text-[#FDE68A] flex items-center justify-center text-[11px] font-black">
                  {{ getInitials(ph.uploader_name) }}
                </div>
              </div>
              <div class="min-w-0">
                <div class="flex items-center gap-1.5">
                  <span class="text-xs font-extrabold text-[#2B0942] truncate">{{ ph.uploader_name }}</span>
                  <span
                    v-if="ph.source_type === 'OFFICIAL_FG'"
                    class="px-1.5 py-0.5 rounded-md bg-amber-100 text-amber-900 text-[9px] font-black shrink-0"
                  >
                    FG RESMI
                  </span>
                </div>
                <div class="text-[10px] text-[#6B5B7B] truncate">
                  {{ ph.uploader_division }} · {{ formatPhotoDate(ph.created_at) }}
                </div>
              </div>
            </div>

            <span class="px-2.5 py-1 rounded-full bg-[#F4F2FA] text-[#661190] text-[10px] font-bold shrink-0">
              #{{ ph.category }}
            </span>
          </div>

          <!-- IG Media Container (Double-tap for Heart Burst, Tap for Detail Lightbox) -->
          <div
            @click="handlePhotoTap(ph)"
            class="relative w-full aspect-[4/5] bg-[#EDEAF5] overflow-hidden cursor-pointer select-none"
          >
            <img
              :src="ph.url"
              class="w-full h-full object-cover transition-transform duration-700 hover:scale-[1.015]"
              loading="lazy"
              :alt="ph.caption || 'Momen Elok 2027'"
            />

            <!-- Featured Star Pill -->
            <div
              v-if="ph.is_featured"
              class="absolute top-3 left-3 px-2.5 py-1 rounded-full bg-[#2B0942]/80 backdrop-blur-xs text-[#FDE68A] text-[10px] font-extrabold flex items-center gap-1"
            >
              <PhStar weight="fill" class="w-3 h-3" /> Sorotan Acara
            </div>

            <!-- Double-tap Floating Heart Burst -->
            <div
              v-if="burstPhotoId === ph.id"
              class="pointer-events-none absolute inset-0 flex items-center justify-center"
            >
              <PhHeart weight="fill" class="w-24 h-24 text-white fill-rose-500 drop-shadow-2xl elok-heart-pop" />
            </div>
          </div>

          <!-- IG Action Bar & Caption (Clean 2-row Mobile-First Instagram Rhythm) -->
          <div class="p-3.5 space-y-2.5">
            <!-- Row 1: Horizontal Reactions + Quick Download & Strip -->
            <div class="flex items-center justify-between gap-2">
              <div class="flex items-center gap-1.5 flex-nowrap overflow-x-auto no-scrollbar">
                <button
                  @click="sendReaction(ph.id, 'HEART')"
                  class="px-2.5 py-1.5 rounded-full border text-[11px] font-bold flex items-center gap-1 shrink-0"
                  :class="ph.my_reaction === 'HEART' ? 'bg-rose-500 text-white border-rose-500 shadow-xs' : 'bg-[#F4F2FA] text-[#661190] border-[#DCDFF2]'"
                >
                  <PhHeart :weight="ph.my_reaction === 'HEART' ? 'fill' : 'duotone'" class="w-3.5 h-3.5" />
                  {{ ph.reactions?.HEART || 0 }}
                </button>
                <button
                  @click="sendReaction(ph.id, 'FIRE')"
                  class="px-2.5 py-1.5 rounded-full border text-[11px] font-bold flex items-center gap-1 shrink-0"
                  :class="ph.my_reaction === 'FIRE' ? 'bg-[#661190] text-white border-[#661190]' : 'bg-[#F4F2FA] text-[#661190] border-[#DCDFF2]'"
                >
                  <PhFlame weight="duotone" class="w-3.5 h-3.5" /> {{ ph.reactions?.FIRE || 0 }}
                </button>
                <button
                  @click="sendReaction(ph.id, 'CLAP')"
                  class="px-2.5 py-1.5 rounded-full border text-[11px] font-bold flex items-center gap-1 shrink-0"
                  :class="ph.my_reaction === 'CLAP' ? 'bg-[#661190] text-white border-[#661190]' : 'bg-[#F4F2FA] text-[#661190] border-[#DCDFF2]'"
                >
                  <PhThumbsUp weight="duotone" class="w-3.5 h-3.5" /> {{ ph.reactions?.CLAP || 0 }}
                </button>
                <button
                  @click="sendReaction(ph.id, 'SPARKLE')"
                  class="px-2.5 py-1.5 rounded-full border text-[11px] font-bold flex items-center gap-1 shrink-0"
                  :class="ph.my_reaction === 'SPARKLE' ? 'bg-[#661190] text-white border-[#661190]' : 'bg-[#F4F2FA] text-[#661190] border-[#DCDFF2]'"
                >
                  <PhSparkle weight="duotone" class="w-3.5 h-3.5" /> {{ ph.reactions?.SPARKLE || 0 }}
                </button>
              </div>

              <div class="flex items-center gap-1.5 shrink-0">
                <button
                  @click="downloadSinglePhoto(ph)"
                  class="p-2 rounded-xl bg-[#F4F2FA] text-[#661190] hover:bg-[#E9D5FF]"
                  title="Unduh Foto Asli"
                >
                  <PhDownloadSimple weight="bold" class="w-4 h-4" />
                </button>
                <button
                  @click="togglePhotoSelection(ph.url); viewMode = 'photobooth'"
                  class="px-2.5 py-1.5 rounded-xl bg-[#F3E8FF] text-[#661190] text-[11px] font-extrabold flex items-center gap-1"
                  title="Masukkan ke Photobooth Strip"
                >
                  <PhBookmarkSimple weight="fill" v-if="selectedUrls.includes(ph.url)" class="w-3.5 h-3.5" />
                  <PhBookmarkSimple weight="duotone" v-else class="w-3.5 h-3.5" />
                  Strip
                </button>
              </div>
            </div>

            <!-- Row 2: Likes Counter + Wall / Hapus Secondary Controls -->
            <div class="flex items-center justify-between gap-2 pt-0.5">
              <div class="text-[11px] font-extrabold text-[#2B0942]">
                {{ totalReactions(ph) }} suka
              </div>
              <div class="flex items-center gap-1.5 shrink-0">
                <button
                  v-if="eventStore.info?.allow_audience_wall_spotlight !== false"
                  @click="spotlightToWall(ph)"
                  class="px-2.5 py-1 rounded-xl bg-amber-100 hover:bg-amber-200 text-amber-900 text-[11px] font-extrabold flex items-center gap-1"
                  title="Tayangkan Spotlight di Layar Photo Wall"
                >
                  <PhTelevisionSimple weight="duotone" class="w-3.5 h-3.5" /> Wall
                </button>
                <button
                  v-if="isMyPhoto(ph)"
                  :disabled="trashingPhotoId === ph.id"
                  @click="deleteMyPhoto(ph)"
                  class="px-2.5 py-1 rounded-xl bg-rose-50 hover:bg-rose-100 text-rose-700 border border-rose-200 text-[11px] font-extrabold flex items-center gap-1 disabled:opacity-60"
                  title="Hapus foto saya"
                >
                  <PhTrash weight="duotone" class="w-3.5 h-3.5" /> Hapus
                </button>
              </div>
            </div>

            <p v-if="ph.caption" class="text-xs text-[#2B0942] leading-snug">
              <span class="font-extrabold mr-1.5">{{ ph.uploader_name }}</span>{{ ph.caption }}
            </p>

            <div class="text-[10px] text-[#6B5B7B] font-medium">
              {{ formatPhotoDate(ph.created_at) }}
            </div>
          </div>
        </article>
        </div>
      </div>

      <!-- ==================== TAB 2: BANK FOTO TERHUBUNG (SEMUA PESERTA) ==================== -->
      <div v-else-if="viewMode === 'bank'" key="ig-bank" class="space-y-3.5">
        <!-- Bank Foto Header Summary -->
        <div class="elok-card-in elok-sheen p-4 rounded-3xl elok-deep-grad text-white space-y-3 shadow-md">
          <div class="flex items-start justify-between gap-2">
            <div>
              <h2 class="text-base font-extrabold">Arsip Foto</h2>
            </div>
          </div>

          <div class="elok-stagger grid grid-cols-3 gap-2 text-center">
            <div class="p-2 rounded-2xl bg-white/10">
              <Transition name="elok-swap" mode="out-in">
                <div :key="bankStats.total" class="text-lg font-black text-white tabular-nums">{{ bankStats.total }}</div>
              </Transition>
              <div class="text-[10px] text-[#E9D5FF]">Total Foto</div>
            </div>
            <div class="p-2 rounded-2xl bg-white/10">
              <Transition name="elok-swap" mode="out-in">
                <div :key="bankStats.official" class="text-lg font-black text-[#FDE68A] tabular-nums">{{ bankStats.official }}</div>
              </Transition>
              <div class="text-[10px] text-[#E9D5FF]">FG Resmi</div>
            </div>
            <div class="p-2 rounded-2xl bg-white/10">
              <Transition name="elok-swap" mode="out-in">
                <div :key="bankStats.instan" class="text-lg font-black text-emerald-300 tabular-nums">{{ bankStats.instan }}</div>
              </Transition>
              <div class="text-[10px] text-[#E9D5FF]">Instan Tim</div>
            </div>
          </div>

          <a
            v-if="eventStore.info?.gdrive_documentation_url"
            :href="eventStore.info.gdrive_documentation_url"
            target="_blank"
            class="w-full py-2.5 rounded-xl bg-[#F5CB5C] text-[#2B0942] text-xs font-extrabold flex items-center justify-center gap-1.5"
          >
            <PhArrowSquareOut weight="bold" class="w-4 h-4" /> Buka Google Drive
          </a>
        </div>

        <!-- Bank Foto Search & Filters -->
        <div class="bg-white rounded-3xl border border-[#DCDFF2] p-3.5 space-y-2.5 shadow-xs">
          <div class="relative">
            <PhMagnifyingGlass weight="bold" class="w-4 h-4 text-[#6B5B7B] absolute left-3 top-1/2 -translate-y-1/2" />
            <input
              v-model="bankSearch"
              type="text"
              placeholder="Cari nama atau momen..."
              class="w-full pl-9 pr-3 py-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2] text-xs focus:outline-none focus:border-[#911CCB]"
            />
          </div>

          <div class="flex items-center justify-between gap-2 text-[11px]">
            <div class="flex gap-1.5 overflow-x-auto no-scrollbar">
              <button
                v-for="src in [
                  { id: 'ALL', label: 'Semua' },
                  { id: 'OFFICIAL_FG', label: 'FG Resmi' },
                  { id: 'INSTAN_CAMERA', label: 'Instan' },
                ]"
                :key="src.id"
                @click="bankSource = src.id as any"
                class="px-3 py-1.5 rounded-full font-bold border whitespace-nowrap"
                :class="bankSource === src.id ? 'bg-[#661190] text-white border-[#661190]' : 'bg-[#F4F2FA] text-[#6B5B7B] border-[#DCDFF2]'"
              >
                {{ src.label }}
              </button>
            </div>

            <div class="flex items-center gap-1.5 shrink-0">
              <select
                v-model="activeCategory"
                aria-label="Filter kategori foto"
                class="px-2.5 py-1.5 rounded-full bg-[#F4F2FA] border border-[#DCDFF2] text-[#2B0942] font-bold"
              >
                <option v-for="cat in storyCategories" :key="cat" :value="cat">
                  {{ cat }}
                </option>
              </select>
              <button
                @click="bankSort = bankSort === 'NEWEST' ? 'POPULAR' : 'NEWEST'"
                class="px-3 py-1.5 rounded-full bg-[#F3E8FF] text-[#661190] font-extrabold shrink-0"
              >
                {{ bankSort === 'NEWEST' ? 'Terbaru' : 'Terfavorit' }}
              </button>
            </div>
          </div>
        </div>

        <!-- Empty State -->
        <div
          v-if="bankPhotos.length === 0"
          class="elok-card-in p-8 rounded-3xl bg-white border border-[#DCDFF2] text-center text-xs text-[#6B5B7B]"
        >
          Belum ada foto yang cocok dengan pencarian Anda.
        </div>

        <!-- Connected Photo Bank Responsive Grid (2 -> 3 -> 4 -> 5 cols) -->
        <div v-else class="grid grid-cols-2 sm:grid-cols-3 md:grid-cols-4 xl:grid-cols-5 gap-2.5 sm:gap-3">
          <button
            v-for="(ph, idx) in bankPhotos"
            :key="ph.id"
            :style="{ '--d': `${Math.min(idx * 30, 320)}ms` }"
            @click="activeLightboxPhoto = ph"
            class="elok-card-in group relative rounded-2xl overflow-hidden bg-white border border-[#DCDFF2] shadow-xs text-left"
          >
            <div class="relative aspect-square bg-[#EDEAF5] overflow-hidden">
              <img
                :src="ph.url"
                class="w-full h-full object-cover transition-transform duration-700 group-hover:scale-105"
                loading="lazy"
              />
              <span
                class="absolute top-1.5 left-1.5 px-1.5 py-0.5 rounded-md text-[9px] font-extrabold"
                :class="ph.source_type === 'OFFICIAL_FG' ? 'bg-[#2B0942]/85 text-[#FDE68A]' : 'bg-white/90 text-[#661190]'"
              >
                {{ ph.source_type === 'OFFICIAL_FG' ? 'FG' : ph.category }}
              </span>
              <span
                v-if="totalReactions(ph) > 0"
                class="absolute top-1.5 right-1.5 px-1.5 py-0.5 rounded-md bg-black/60 text-white text-[9px] font-bold flex items-center gap-0.5"
              >
                <PhHeart weight="fill" class="w-2.5 h-2.5 fill-rose-400 text-rose-400" /> {{ totalReactions(ph) }}
              </span>
            </div>

            <div class="p-2 bg-white space-y-0.5">
              <div class="text-[11px] font-extrabold text-[#2B0942] truncate flex items-center gap-1">
                <PhUser weight="duotone" class="w-3 h-3 text-[#911CCB] shrink-0" />
                <span class="truncate">{{ ph.uploader_name }}</span>
              </div>
              <div class="text-[9px] text-[#6B5B7B] truncate flex items-center gap-1">
                <PhCalendarBlank weight="duotone" class="w-2.5 h-2.5 shrink-0" />
                <span class="truncate">{{ formatShortDate(ph.created_at) }}</span>
              </div>
            </div>
          </button>
        </div>
      </div>

      <!-- ==================== TAB 3: PHOTOBOOTH STRIP BUILDER ==================== -->
      <div v-else-if="viewMode === 'photobooth'" key="gal-pb" class="grid grid-cols-1 md:grid-cols-12 gap-4 lg:gap-5 items-start">
        <div style="--d: 0ms" class="elok-card-in md:col-span-7 p-4 sm:p-5 rounded-3xl bg-white border border-[#DCDFF2] space-y-3 text-xs shadow-xs">
          <div class="flex items-center justify-between gap-2">
            <span class="font-bold text-sm">Pilih Foto ({{ selectedUrls.length }}/{{ neededCount }})</span>
            <label class="px-3 py-1.5 rounded-xl bg-[#F3E8FF] text-[#661190] font-bold cursor-pointer flex items-center gap-1 shrink-0">
              <PhPlus weight="bold" class="w-3.5 h-3.5" /> Dari HP
              <input type="file" accept="image/*" multiple class="hidden" @change="addLocalPhonePhoto" />
            </label>
          </div>

          <div class="grid grid-cols-4 gap-2 max-h-44 overflow-y-auto">
            <button
              v-for="ph in eventStore.photos"
              :key="ph.id"
              @click="togglePhotoSelection(ph.url)"
              class="relative aspect-square rounded-xl overflow-hidden border-2 transition-all"
              :class="selectedUrls.includes(ph.url) ? 'border-[#911CCB]' : 'border-transparent'"
            >
              <img :src="ph.url" class="w-full h-full object-cover" />
              <div
                v-if="selectedUrls.includes(ph.url)"
                class="absolute inset-0 bg-[#661190]/45 flex items-center justify-center text-white"
              >
                <span class="w-6 h-6 rounded-full bg-[#911CCB] border border-white/80 text-white text-xs font-black flex items-center justify-center shadow-md">
                  {{ selectedUrls.indexOf(ph.url) + 1 }}
                </span>
              </div>
            </button>
          </div>

          <div class="pt-2 border-t border-[#DCDFF2] space-y-1.5">
            <label class="font-bold text-[#2B0942] block">Layout</label>
            <div class="grid grid-cols-3 gap-2">
              <button
                v-for="ly in ([
                  { id: 'strip3', label: 'Strip 3 Foto' },
                  { id: 'strip4', label: 'Strip 4 Foto' },
                  { id: 'grid2x2', label: 'Grid 2×2' },
                ] as const)"
                :key="ly.id"
                @click="pbLayout = ly.id"
                class="py-2 px-2 rounded-xl font-bold border transition-all"
                :class="pbLayout === ly.id ? 'elok-purple-grad text-white border-transparent' : 'bg-[#F4F2FA] text-[#6B5B7B] border-[#DCDFF2]'"
              >
                {{ ly.label }}
              </button>
            </div>
          </div>

          <div class="pt-2 border-t border-[#DCDFF2] space-y-2">
            <label class="font-bold text-[#2B0942] block">Bingkai Booth</label>
            <div class="grid gap-2" :class="availableBoothTemplates.length > 1 ? 'grid-cols-2' : 'grid-cols-1'">
              <button
                v-for="tm in availableBoothTemplates"
                :key="tm.slug"
                @click="pbTemplateSlug = tm.slug"
                class="p-2.5 rounded-2xl border-2 text-left transition-all flex items-center gap-2.5"
                :class="selectedBoothTemplate.slug === tm.slug ? 'border-[#911CCB] bg-[#F3E8FF]/40' : 'border-[#DCDFF2] bg-white'"
              >
                <div
                  class="w-9 h-12 rounded-lg shrink-0 border overflow-hidden flex items-center justify-center text-[9px] font-extrabold"
                  :style="{
                    background: tm.image_url ? '#F7FAFF' : 'linear-gradient(145deg, #F0DEFF 0%, #F7FAFF 48%, #CBE5FF 100%)',
                    borderColor: tm.border_start || '#9D1FD6',
                    color: tm.border_start || '#9D1FD6',
                  }"
                >
                  <img v-if="tm.image_url" :src="tm.image_url" class="w-full h-full object-cover" />
                  <span v-else>27</span>
                </div>
                <div class="min-w-0">
                  <div class="font-extrabold text-[#2B0942] truncate">{{ tm.name }}</div>
                  <div class="text-[11px] text-[#6B5B7B] truncate">{{ tm.subtitle || (tm.kind === 'CUSTOM_OVERLAY' ? 'Bingkai PNG' : 'Latar Bingkai') }}</div>
                </div>
              </button>
            </div>
          </div>

          <div>
            <label class="font-semibold text-[#6B5B7B] block mb-1">Teks (Opsional)</label>
            <input
              v-model="pbLabel"
              maxlength="36"
              type="text"
              placeholder="Opsional: nama / ucapan..."
              class="w-full p-2.5 rounded-xl border border-[#DCDFF2] bg-[#F4F2FA] font-semibold"
            />
          </div>
        </div>

        <div style="--d: 110ms" class="elok-card-in md:col-span-5 md:sticky md:top-6 p-4 sm:p-5 rounded-3xl bg-white border border-[#DCDFF2] flex flex-col items-center space-y-3 shadow-xs">
          <div
            v-if="selectedUrls.length < neededCount"
            class="w-full px-3 py-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2] text-center text-[11px] text-[#6B5B7B] leading-snug"
          >
            Pilih <strong class="text-[#661190]">{{ neededCount - selectedUrls.length }} foto lagi</strong> untuk melengkapi seluruh slot ({{ selectedUrls.length }}/{{ neededCount }}).
          </div>
          <canvas
            ref="pbCanvas"
            class="w-full rounded-2xl shadow-lg border border-[#DCDFF2] bg-white"
            :class="pbLayout === 'grid2x2' ? 'max-w-[320px]' : 'max-w-[260px]'"
          ></canvas>

          <p v-if="pbError" class="text-xs text-rose-600 font-semibold">{{ pbError }}</p>

          <div v-if="selectedUrls.length >= 1" class="w-full grid grid-cols-2 gap-2">
            <button
              @click="downloadPhotoboothPNG"
              :disabled="pbRendering || selectedUrls.length < neededCount"
              class="py-3 px-3 rounded-xl elok-purple-grad text-white text-xs font-bold flex items-center justify-center gap-1.5 shadow-md disabled:opacity-50"
            >
              <PhDownloadSimple weight="bold" class="w-4 h-4" />
              Unduh
            </button>
            <button
              @click="sharePhotoboothPNG"
              :disabled="pbRendering || selectedUrls.length < neededCount"
              class="py-3 px-3 rounded-xl bg-[#F3E8FF] text-[#661190] text-xs font-bold flex items-center justify-center gap-1.5 disabled:opacity-50"
            >
              <PhShareNetwork weight="duotone" class="w-4 h-4" />
              Bagikan
            </button>
          </div>
        </div>
      </div>
      </Transition>
    </div>

    <!-- ==================== DETAIL LIGHTBOX MODAL (BANK FOTO & FEED) ==================== -->
    <Transition name="elok-modal">
      <div
        v-if="activeLightboxPhoto"
        @click.self="activeLightboxPhoto = null"
        class="fixed inset-0 z-50 bg-[#0B0910]/85 backdrop-blur-sm flex items-center justify-center p-4"
      >
        <div class="w-full max-w-md md:max-w-3xl rounded-3xl bg-white overflow-hidden shadow-2xl border border-[#DCDFF2] text-xs md:grid md:grid-cols-12">
          <!-- Full Image (Left on Tablet/PC) -->
          <div class="md:col-span-7 bg-[#0B0910] max-h-[55dvh] md:max-h-[80dvh] flex items-center justify-center overflow-hidden">
            <img :src="activeLightboxPhoto.url" class="w-full max-h-[55dvh] md:max-h-[80dvh] object-contain" />
          </div>

          <!-- Right Column: Header + Metadata + Actions -->
          <div class="md:col-span-5 flex flex-col justify-between">
          <!-- Lightbox Header -->
          <div class="px-4 py-3 flex items-center justify-between border-b border-[#DCDFF2]">
            <div class="flex items-center gap-2.5 min-w-0">
              <div class="w-8 h-8 rounded-full elok-purple-grad text-white flex items-center justify-center font-black text-[11px] shrink-0">
                {{ getInitials(activeLightboxPhoto.uploader_name) }}
              </div>
              <div class="min-w-0">
                <div class="font-extrabold text-[#2B0942] truncate">{{ activeLightboxPhoto.uploader_name }}</div>
                <div class="text-[10px] text-[#6B5B7B] truncate">
                  {{ activeLightboxPhoto.uploader_division }} · {{ formatPhotoDate(activeLightboxPhoto.created_at) }}
                </div>
              </div>
            </div>
            <button @click="activeLightboxPhoto = null" class="p-1.5 rounded-xl bg-[#F4F2FA] text-[#2B0942]">
              <PhX weight="bold" class="w-4 h-4" />
            </button>
          </div>

          <!-- Metadata, Tanggal, Pengunggah & Actions -->
          <div class="p-4 space-y-3 flex-1 flex flex-col justify-between">
            <div class="flex flex-wrap items-center gap-1.5 text-[10px]">
              <span class="px-2 py-0.5 rounded-full bg-[#F3E8FF] text-[#661190] font-extrabold">
                #{{ activeLightboxPhoto.category }}
              </span>
              <span class="px-2 py-0.5 rounded-full bg-[#F4F2FA] text-[#2B0942] font-bold flex items-center gap-1">
                <PhCalendarBlank weight="duotone" class="w-3 h-3 text-[#911CCB]" /> {{ formatPhotoDate(activeLightboxPhoto.created_at) }}
              </span>
              <span class="px-2 py-0.5 rounded-full bg-[#F4F2FA] text-[#2B0942] font-bold flex items-center gap-1">
                <PhUser weight="duotone" class="w-3 h-3 text-[#911CCB]" /> {{ activeLightboxPhoto.source_type === 'OFFICIAL_FG' ? 'Dokumentasi Resmi' : 'Kamera Instan' }}
              </span>
            </div>

            <p v-if="activeLightboxPhoto.caption" class="text-xs text-[#2B0942] leading-relaxed">
              <strong class="mr-1">{{ activeLightboxPhoto.uploader_name }}:</strong>{{ activeLightboxPhoto.caption }}
            </p>

            <div class="flex items-center gap-1.5">
              <button
                @click="sendReaction(activeLightboxPhoto.id, 'HEART')"
                class="px-2.5 py-1.5 rounded-full border font-bold flex items-center gap-1"
                :class="activeLightboxPhoto.my_reaction === 'HEART' ? 'bg-rose-500 text-white border-rose-500' : 'bg-[#F4F2FA] text-[#661190] border-[#DCDFF2]'"
              >
                <PhHeart weight="duotone" class="w-3.5 h-3.5" /> {{ activeLightboxPhoto.reactions?.HEART || 0 }}
              </button>
              <button
                @click="sendReaction(activeLightboxPhoto.id, 'FIRE')"
                class="px-2.5 py-1.5 rounded-full border font-bold flex items-center gap-1"
                :class="activeLightboxPhoto.my_reaction === 'FIRE' ? 'bg-[#661190] text-white border-[#661190]' : 'bg-[#F4F2FA] text-[#661190] border-[#DCDFF2]'"
              >
                <PhFlame weight="duotone" class="w-3.5 h-3.5" /> {{ activeLightboxPhoto.reactions?.FIRE || 0 }}
              </button>
              <button
                @click="sendReaction(activeLightboxPhoto.id, 'CLAP')"
                class="px-2.5 py-1.5 rounded-full border font-bold flex items-center gap-1"
                :class="activeLightboxPhoto.my_reaction === 'CLAP' ? 'bg-[#661190] text-white border-[#661190]' : 'bg-[#F4F2FA] text-[#661190] border-[#DCDFF2]'"
              >
                <PhThumbsUp weight="duotone" class="w-3.5 h-3.5" /> {{ activeLightboxPhoto.reactions?.CLAP || 0 }}
              </button>
              <button
                @click="sendReaction(activeLightboxPhoto.id, 'SPARKLE')"
                class="px-2.5 py-1.5 rounded-full border font-bold flex items-center gap-1"
                :class="activeLightboxPhoto.my_reaction === 'SPARKLE' ? 'bg-[#661190] text-white border-[#661190]' : 'bg-[#F4F2FA] text-[#661190] border-[#DCDFF2]'"
              >
                <PhSparkle weight="duotone" class="w-3.5 h-3.5" /> {{ activeLightboxPhoto.reactions?.SPARKLE || 0 }}
              </button>
            </div>

            <div class="flex flex-wrap gap-2 pt-1">
              <button
                v-if="eventStore.info?.allow_audience_wall_spotlight !== false"
                @click="spotlightToWall(activeLightboxPhoto)"
                class="w-full py-2.5 rounded-xl bg-[#F5CB5C] text-[#2B0942] font-extrabold flex items-center justify-center gap-1.5"
              >
                <PhTelevisionSimple weight="duotone" class="w-4 h-4" /> Kirim ke Wall
              </button>
              <button
                @click="downloadSinglePhoto(activeLightboxPhoto)"
                class="flex-1 py-2.5 rounded-xl bg-[#F4F2FA] text-[#661190] font-extrabold flex items-center justify-center gap-1.5"
              >
                <PhDownloadSimple weight="bold" class="w-4 h-4" /> Unduh
              </button>
              <button
                @click="togglePhotoSelection(activeLightboxPhoto.url); activeLightboxPhoto = null; viewMode = 'photobooth'"
                class="flex-1 py-2.5 rounded-xl elok-purple-grad text-white font-extrabold flex items-center justify-center gap-1.5"
              >
                <PhBookmarkSimple weight="duotone" class="w-4 h-4" /> Buat Strip
              </button>
              <button
                v-if="isMyPhoto(activeLightboxPhoto)"
                :disabled="trashingPhotoId === activeLightboxPhoto.id"
                @click="deleteMyPhoto(activeLightboxPhoto)"
                class="w-full py-2.5 rounded-xl bg-rose-50 hover:bg-rose-100 text-rose-700 border border-rose-200 font-extrabold flex items-center justify-center gap-1.5 disabled:opacity-60"
              >
                <PhTrash weight="duotone" class="w-4 h-4" />
                {{ trashingPhotoId === activeLightboxPhoto.id ? 'Menghapus...' : 'Hapus Foto Saya' }}
              </button>
            </div>
          </div>
          </div>
        </div>
      </div>
    </Transition>

    <!-- Spotlight Feedback Toast -->
    <Transition name="toast-slide">
      <div
        v-if="wallToastMsg"
        class="fixed top-4 left-1/2 -translate-x-1/2 z-50 px-4 py-2.5 rounded-full bg-[#2B0942]/95 border border-[#F5CB5C]/80 text-[#FDE68A] text-xs font-extrabold shadow-lg whitespace-nowrap"
      >
        {{ wallToastMsg }}
      </div>
    </Transition>
  </div>
</template>
