<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { useEventStore } from '../../stores/event'
import { useParticipantStore } from '../../stores/participant'
import {
  renderPhotoboothCanvas,
  PHOTOBOOTH_THEMES,
  type PhotoboothLayout,
  type PhotoboothTheme,
} from '../../composables/usePhotobooth'
import MobileBottomDock from '../../components/MobileBottomDock.vue'
import type { ReactionCode } from '../../types/elok'
import {
  Flame,
  Heart,
  ThumbsUp,
  Sparkles,
  Images,
  Film,
  Download,
  Share2,
  CheckCircle2,
  Plus,
  ExternalLink,
} from 'lucide-vue-next'

const eventStore = useEventStore()
const participantStore = useParticipantStore()

const viewMode = ref<'feed' | 'photobooth'>('feed')
const activeCategory = ref('Semua')
const categories = [
  'Semua',
  'Instan Momen',
  'Pembukaan',
  'Evaluasi & Launching',
  'Wisuda LDP',
  'Awarding & Malam',
  'Free-Q-Me Time',
  'Dokumentasi Panitia',
]

// Photobooth State
const selectedUrls = ref<string[]>([])
const pbLayout = ref<PhotoboothLayout>('strip3')
const pbTheme = ref<PhotoboothTheme>('elok_purple')
const pbLabel = ref('ELOK 2027 · XPANSION')
const pbCanvas = ref<HTMLCanvasElement | null>(null)
const pbRendering = ref(false)
const pbError = ref('')

const neededCount = computed(() => (pbLayout.value === 'strip3' ? 3 : 4))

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
  if (!pbCanvas.value || selectedUrls.value.length < neededCount.value) return
  pbRendering.value = true
  pbError.value = ''
  try {
    await renderPhotoboothCanvas(pbCanvas.value, {
      imageUrls: selectedUrls.value,
      layout: pbLayout.value,
      theme: pbTheme.value,
      customLabel: pbLabel.value,
      venueLabel: eventStore.info?.venue_name || 'ASTON Jambi',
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
  link.download = `Elok2027_Photobooth_${pbTheme.value}_${Date.now()}.png`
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
      // user cancelled or unsupported -> fallback download
    }
  }
  downloadPhotoboothPNG()
}

async function sendReaction(photoId: number, emoji: ReactionCode) {
  try {
    await participantStore.reactPhoto(photoId, emoji)
    await eventStore.fetchPhotos(activeCategory.value, participantStore.token)
  } catch {
    // ignore if guest
  }
}

watch(activeCategory, (cat) => {
  eventStore.fetchPhotos(cat, participantStore.token)
})

watch([selectedUrls, pbLayout, pbTheme, pbLabel], () => {
  if (viewMode.value === 'photobooth' && selectedUrls.value.length >= neededCount.value) {
    generatePhotobooth()
  }
}, { deep: true })

watch(viewMode, (m) => {
  if (m === 'photobooth' && selectedUrls.value.length >= neededCount.value) {
    setTimeout(generatePhotobooth, 50)
  }
})

onMounted(async () => {
  await Promise.all([
    eventStore.fetchEventInfo(),
    eventStore.fetchPhotos('Semua', participantStore.token),
  ])
  eventStore.connectSSE()
})
</script>

<template>
  <div class="min-h-[100dvh] elok-grid-bg text-[#2B0942] px-4 pt-4 pb-safe-dock">
    <div class="max-w-md mx-auto space-y-4">
      <!-- Header & Mode Switch -->
      <div class="flex items-center justify-between gap-2">
        <div class="min-w-0">
          <div class="text-[11px] font-extrabold tracking-wider uppercase text-[#911CCB]">GALERI &amp; PHOTOBOOTH</div>
          <h1 class="text-lg font-extrabold text-[#2B0942] truncate">Momen Annual Meeting</h1>
        </div>
        <a
          v-if="eventStore.info?.gdrive_documentation_url"
          :href="eventStore.info.gdrive_documentation_url"
          target="_blank"
          class="px-2.5 py-1.5 rounded-xl bg-white border border-[#DCDFF2] text-xs font-bold text-[#661190] flex items-center gap-1 shrink-0"
        >
          <ExternalLink class="w-3.5 h-3.5" /> Drive
        </a>
      </div>

      <div class="grid grid-cols-2 gap-1.5 p-1 rounded-2xl bg-white border border-[#DCDFF2]">
        <button
          @click="viewMode = 'feed'"
          class="py-2.5 rounded-xl text-xs font-bold flex items-center justify-center gap-1.5 transition-all"
          :class="viewMode === 'feed' ? 'elok-purple-grad text-white shadow-xs' : 'text-[#6B5B7B]'"
        >
          <Images class="w-4 h-4" /> Feed Instan ({{ eventStore.photos.length }})
        </button>
        <button
          @click="viewMode = 'photobooth'"
          class="py-2.5 rounded-xl text-xs font-bold flex items-center justify-center gap-1.5 transition-all"
          :class="viewMode === 'photobooth' ? 'elok-purple-grad text-white shadow-xs' : 'text-[#6B5B7B]'"
        >
          <Film class="w-4 h-4" /> Photobooth Strip
        </button>
      </div>

      <!-- FEED INSTAN -->
      <Transition name="elok-tab" mode="out-in">
      <div v-if="viewMode === 'feed'" key="gal-feed" class="space-y-3">
        <div class="flex gap-1.5 overflow-x-auto whitespace-nowrap pb-1">
          <button
            v-for="cat in categories"
            :key="cat"
            @click="activeCategory = cat"
            class="px-3 py-1.5 rounded-full text-xs font-semibold border transition-all"
            :class="activeCategory === cat ? 'bg-[#661190] text-white border-[#661190]' : 'bg-white text-[#6B5B7B] border-[#DCDFF2]'"
          >
            {{ cat }}
          </button>
        </div>

        <div v-if="eventStore.photos.length === 0" class="p-8 rounded-2xl bg-white border border-[#DCDFF2] text-center text-xs text-[#6B5B7B]">
          Belum ada foto di kategori ini. Tekan tombol <strong>Instan</strong> di tengah bawah untuk memotret momen pertama!
        </div>

        <div
          v-for="(ph, idx) in eventStore.photos"
          :key="ph.id"
          :style="{ '--d': `${Math.min(idx * 45, 360)}ms` }"
          class="elok-card-in rounded-3xl bg-white border border-[#DCDFF2] overflow-hidden shadow-xs"
        >
          <div class="px-4 py-2.5 flex items-center justify-between text-xs">
            <div class="min-w-0 truncate">
              <span class="font-bold text-[#2B0942]">{{ ph.uploader_name }}</span>
              <span class="text-[#6B5B7B]"> · {{ ph.uploader_division }}</span>
            </div>
            <span class="px-2 py-0.5 rounded-full bg-[#F4F2FA] text-[#661190] text-[10px] font-bold shrink-0">
              {{ ph.category }}
            </span>
          </div>

          <img :src="ph.url" class="w-full aspect-square object-cover bg-[#EDEAF5]" loading="lazy" alt="Momen Elok" />

          <div class="p-3.5 space-y-2.5">
            <p v-if="ph.caption" class="text-xs text-[#2B0942] font-medium">{{ ph.caption }}</p>

            <div class="flex flex-wrap items-center justify-between gap-2">
              <!-- Phosphor Duotone Vector Reactions (Zero Unicode Emoji) -->
              <div class="flex items-center gap-1.5">
                <button
                  @click="sendReaction(ph.id, 'FIRE')"
                  class="px-2.5 py-1.5 rounded-full border text-xs font-bold flex items-center gap-1 transition-all"
                  :class="ph.my_reaction === 'FIRE' ? 'bg-[#661190] text-white border-[#661190]' : 'bg-[#F4F2FA] text-[#661190] border-[#DCDFF2]'"
                >
                  <Flame class="w-3.5 h-3.5" /> {{ ph.reactions?.FIRE || 0 }}
                </button>
                <button
                  @click="sendReaction(ph.id, 'HEART')"
                  class="px-2.5 py-1.5 rounded-full border text-xs font-bold flex items-center gap-1 transition-all"
                  :class="ph.my_reaction === 'HEART' ? 'bg-[#661190] text-white border-[#661190]' : 'bg-[#F4F2FA] text-[#661190] border-[#DCDFF2]'"
                >
                  <Heart class="w-3.5 h-3.5" /> {{ ph.reactions?.HEART || 0 }}
                </button>
                <button
                  @click="sendReaction(ph.id, 'CLAP')"
                  class="px-2.5 py-1.5 rounded-full border text-xs font-bold flex items-center gap-1 transition-all"
                  :class="ph.my_reaction === 'CLAP' ? 'bg-[#661190] text-white border-[#661190]' : 'bg-[#F4F2FA] text-[#661190] border-[#DCDFF2]'"
                >
                  <ThumbsUp class="w-3.5 h-3.5" /> {{ ph.reactions?.CLAP || 0 }}
                </button>
                <button
                  @click="sendReaction(ph.id, 'SPARKLE')"
                  class="px-2.5 py-1.5 rounded-full border text-xs font-bold flex items-center gap-1 transition-all"
                  :class="ph.my_reaction === 'SPARKLE' ? 'bg-[#661190] text-white border-[#661190]' : 'bg-[#F4F2FA] text-[#661190] border-[#DCDFF2]'"
                >
                  <Sparkles class="w-3.5 h-3.5" /> {{ ph.reactions?.SPARKLE || 0 }}
                </button>
              </div>

              <button
                @click="togglePhotoSelection(ph.url); viewMode = 'photobooth'"
                class="px-2.5 py-1.5 rounded-xl bg-[#F3E8FF] text-[#661190] text-[11px] font-bold"
              >
                + Photobooth
              </button>
            </div>
          </div>
        </div>
      </div>

      <!-- PHOTOBOOTH STRIP BUILDER -->
      <div v-else-if="viewMode === 'photobooth'" key="gal-pb" class="space-y-4">
        <!-- Step 1: Select Photos -->
        <div class="p-4 rounded-2xl bg-white border border-[#DCDFF2] space-y-3 text-xs">
          <div class="flex items-center justify-between gap-2">
            <span class="font-bold text-sm">1. Pilih {{ neededCount }} Foto Terbaik ({{ selectedUrls.length }}/{{ neededCount }})</span>
            <label class="px-3 py-1.5 rounded-xl bg-[#F3E8FF] text-[#661190] font-bold cursor-pointer flex items-center gap-1 shrink-0">
              <Plus class="w-3.5 h-3.5" /> Dari HP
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
                <CheckCircle2 class="w-6 h-6" />
              </div>
            </button>
          </div>

          <!-- Step 2: Layout Selector -->
          <div class="pt-2 border-t border-[#DCDFF2] space-y-1.5">
            <label class="font-bold text-[#2B0942] block">2. Tata Letak Strip</label>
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

          <!-- Step 3: 4 Visual ELOK 2027 XPANSION Themes -->
          <div class="pt-2 border-t border-[#DCDFF2] space-y-2">
            <label class="font-bold text-[#2B0942] block">3. Pilih Tema Frame ELOK 2027 XPANSION (4 Tema)</label>
            <div class="grid grid-cols-2 gap-2">
              <button
                v-for="tm in PHOTOBOOTH_THEMES"
                :key="tm.id"
                @click="pbTheme = tm.id"
                class="p-2.5 rounded-2xl border-2 text-left transition-all flex items-center gap-2.5"
                :class="pbTheme === tm.id ? 'border-[#911CCB] bg-[#F3E8FF]/40' : 'border-[#DCDFF2] bg-white'"
              >
                <div
                  class="w-9 h-12 rounded-lg shrink-0 border flex items-center justify-center text-[9px] font-extrabold"
                  :style="{ background: tm.previewBg, borderColor: tm.previewAccent, color: tm.previewAccent }"
                >
                  27
                </div>
                <div class="min-w-0">
                  <div class="font-extrabold text-[#2B0942] truncate">{{ tm.name }}</div>
                  <div class="text-[11px] text-[#6B5B7B] truncate">{{ tm.subtitle }}</div>
                </div>
              </button>
            </div>
          </div>

          <div>
            <label class="font-semibold text-[#6B5B7B] block mb-1">Teks Keterangan Kartu (Opsional)</label>
            <input
              v-model="pbLabel"
              maxlength="36"
              type="text"
              class="w-full p-2.5 rounded-xl border border-[#DCDFF2] bg-[#F4F2FA] font-semibold"
            />
          </div>
        </div>

        <!-- Canvas Preview & Export -->
        <div class="p-4 rounded-2xl bg-white border border-[#DCDFF2] flex flex-col items-center space-y-3">
          <div v-if="selectedUrls.length < neededCount" class="py-8 text-center text-xs text-[#6B5B7B] leading-relaxed">
            Pilih <strong>{{ neededCount - selectedUrls.length }} foto lagi</strong> dari galeri di atas atau tekan <strong>+ Dari HP</strong> untuk merender Photobooth Strip.
          </div>
          <canvas
            v-show="selectedUrls.length >= neededCount"
            ref="pbCanvas"
            class="w-full max-w-[260px] rounded-2xl shadow-lg border border-[#DCDFF2]"
          ></canvas>

          <p v-if="pbError" class="text-xs text-rose-600 font-semibold">{{ pbError }}</p>

          <div v-if="selectedUrls.length >= neededCount" class="w-full grid grid-cols-2 gap-2">
            <button
              @click="downloadPhotoboothPNG"
              :disabled="pbRendering"
              class="py-3 px-3 rounded-xl elok-purple-grad text-white text-xs font-bold flex items-center justify-center gap-1.5 shadow-md"
            >
              <Download class="w-4 h-4" />
              Unduh PNG HD
            </button>
            <button
              @click="sharePhotoboothPNG"
              :disabled="pbRendering"
              class="py-3 px-3 rounded-xl bg-[#F3E8FF] text-[#661190] text-xs font-bold flex items-center justify-center gap-1.5"
            >
              <Share2 class="w-4 h-4" />
              Bagikan
            </button>
          </div>
        </div>
      </div>
      </Transition>
    </div>

    <MobileBottomDock />
  </div>
</template>
