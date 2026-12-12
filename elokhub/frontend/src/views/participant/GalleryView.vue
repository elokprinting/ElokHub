<script setup lang="ts">
import { ref, computed, onMounted, watch } from 'vue'
import { useEventStore } from '../../stores/event'
import { useParticipantStore } from '../../stores/participant'
import { renderPhotoboothCanvas, type PhotoboothLayout, type PhotoboothTheme } from '../../composables/usePhotobooth'
import MobileBottomDock from '../../components/MobileBottomDock.vue'
import type { ReactionCode } from '../../types/elok'
import {
  PhFlame,
  PhHeart,
  PhHandsClapping,
  PhSparkle,
  PhImages,
  PhFilmStrip,
  PhDownloadSimple,
  PhCheckCircle,
  PhPlus,
  PhArrowSquareOut,
} from '@phosphor-icons/vue'

const eventStore = useEventStore()
const participantStore = useParticipantStore()

const viewMode = ref<'feed' | 'photobooth'>('feed')
const activeCategory = ref('Semua')
const categories = ['Semua', 'Instan Momen', 'Pembukaan', 'Evaluasi & Launching', 'Acara Malam', 'Dokumentasi Panitia']

// Photobooth State
const selectedUrls = ref<string[]>([])
const pbLayout = ref<PhotoboothLayout>('strip3')
const pbTheme = ref<PhotoboothTheme>('elok_purple')
const pbLabel = ref('ELOK 2027 XPANSION')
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
  link.download = `Elok2027_Photobooth_${Date.now()}.png`
  link.href = pbCanvas.value.toDataURL('image/png')
  link.click()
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

onMounted(async () => {
  await Promise.all([
    eventStore.fetchEventInfo(),
    eventStore.fetchPhotos('Semua', participantStore.token),
  ])
  eventStore.connectSSE()
})
</script>

<template>
  <div class="min-h-screen elok-grid-bg text-[#2B0942] px-4 pt-4 pb-28">
    <div class="max-w-md mx-auto space-y-4">
      <!-- Header & Mode Switch -->
      <div class="flex items-center justify-between">
        <div>
          <div class="text-[11px] font-extrabold tracking-wider uppercase text-[#911CCB]">GALERI &amp; PHOTOBOOTH</div>
          <h1 class="text-lg font-extrabold text-[#2B0942]">Momen Annual Meeting</h1>
        </div>
        <a
          v-if="eventStore.info?.gdrive_documentation_url"
          :href="eventStore.info.gdrive_documentation_url"
          target="_blank"
          class="px-2.5 py-1.5 rounded-xl bg-white border border-[#DCDFF2] text-xs font-bold text-[#661190] flex items-center gap-1"
        >
          <PhArrowSquareOut :size="14" weight="duotone" /> Drive
        </a>
      </div>

      <div class="grid grid-cols-2 gap-1.5 p-1 rounded-2xl bg-white border border-[#DCDFF2]">
        <button
          @click="viewMode = 'feed'"
          class="py-2 rounded-xl text-xs font-bold flex items-center justify-center gap-1.5 transition-all"
          :class="viewMode === 'feed' ? 'elok-purple-grad text-white shadow-xs' : 'text-[#6B5B7B]'"
        >
          <PhImages :size="16" weight="duotone" /> Feed Instan ({{ eventStore.photos.length }})
        </button>
        <button
          @click="viewMode = 'photobooth'"
          class="py-2 rounded-xl text-xs font-bold flex items-center justify-center gap-1.5 transition-all"
          :class="viewMode === 'photobooth' ? 'elok-purple-grad text-white shadow-xs' : 'text-[#6B5B7B]'"
        >
          <PhFilmStrip :size="16" weight="duotone" /> Photobooth Strip
        </button>
      </div>

      <!-- FEED INSTAN -->
      <div v-if="viewMode === 'feed'" class="space-y-3">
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
          v-for="ph in eventStore.photos"
          :key="ph.id"
          class="rounded-3xl bg-white border border-[#DCDFF2] overflow-hidden shadow-xs"
        >
          <div class="px-4 py-2.5 flex items-center justify-between text-xs">
            <div>
              <span class="font-bold text-[#2B0942]">{{ ph.uploader_name }}</span>
              <span class="text-[#6B5B7B]"> · {{ ph.uploader_division }}</span>
            </div>
            <span class="px-2 py-0.5 rounded-full bg-[#F4F2FA] text-[#661190] text-[10px] font-bold">
              {{ ph.category }}
            </span>
          </div>

          <img :src="ph.url" class="w-full aspect-square object-cover bg-[#EDEAF5]" loading="lazy" alt="Momen Elok" />

          <div class="p-3.5 space-y-2.5">
            <p v-if="ph.caption" class="text-xs text-[#2B0942] font-medium">{{ ph.caption }}</p>

            <div class="flex items-center justify-between gap-2">
              <!-- Phosphor Duotone Vector Reactions (Zero Unicode Emoji) -->
              <div class="flex items-center gap-1.5">
                <button
                  @click="sendReaction(ph.id, 'FIRE')"
                  class="px-2.5 py-1 rounded-full border text-xs font-bold flex items-center gap-1 transition-all"
                  :class="ph.my_reaction === 'FIRE' ? 'bg-[#661190] text-white border-[#661190]' : 'bg-[#F4F2FA] text-[#661190] border-[#DCDFF2]'"
                >
                  <PhFlame :size="15" weight="duotone" /> {{ ph.reactions?.FIRE || 0 }}
                </button>
                <button
                  @click="sendReaction(ph.id, 'HEART')"
                  class="px-2.5 py-1 rounded-full border text-xs font-bold flex items-center gap-1 transition-all"
                  :class="ph.my_reaction === 'HEART' ? 'bg-[#661190] text-white border-[#661190]' : 'bg-[#F4F2FA] text-[#661190] border-[#DCDFF2]'"
                >
                  <PhHeart :size="15" weight="duotone" /> {{ ph.reactions?.HEART || 0 }}
                </button>
                <button
                  @click="sendReaction(ph.id, 'CLAP')"
                  class="px-2.5 py-1 rounded-full border text-xs font-bold flex items-center gap-1 transition-all"
                  :class="ph.my_reaction === 'CLAP' ? 'bg-[#661190] text-white border-[#661190]' : 'bg-[#F4F2FA] text-[#661190] border-[#DCDFF2]'"
                >
                  <PhHandsClapping :size="15" weight="duotone" /> {{ ph.reactions?.CLAP || 0 }}
                </button>
                <button
                  @click="sendReaction(ph.id, 'SPARKLE')"
                  class="px-2.5 py-1 rounded-full border text-xs font-bold flex items-center gap-1 transition-all"
                  :class="ph.my_reaction === 'SPARKLE' ? 'bg-[#661190] text-white border-[#661190]' : 'bg-[#F4F2FA] text-[#661190] border-[#DCDFF2]'"
                >
                  <PhSparkle :size="15" weight="duotone" /> {{ ph.reactions?.SPARKLE || 0 }}
                </button>
              </div>

              <button
                @click="togglePhotoSelection(ph.url); viewMode = 'photobooth'"
                class="px-2.5 py-1 rounded-xl bg-[#F3E8FF] text-[#661190] text-[11px] font-bold"
              >
                + Photobooth
              </button>
            </div>
          </div>
        </div>
      </div>

      <!-- PHOTOBOOTH STRIP BUILDER -->
      <div v-if="viewMode === 'photobooth'" class="space-y-4">
        <div class="p-4 rounded-2xl bg-white border border-[#DCDFF2] space-y-3 text-xs">
          <div class="flex items-center justify-between">
            <span class="font-bold text-sm">1. Pilih {{ neededCount }} Foto Terbaik ({{ selectedUrls.length }}/{{ neededCount }})</span>
            <label class="px-2.5 py-1.5 rounded-xl bg-[#F3E8FF] text-[#661190] font-bold cursor-pointer flex items-center gap-1">
              <PhPlus :size="14" weight="bold" /> Dari HP
              <input type="file" accept="image/*" multiple class="hidden" @change="addLocalPhonePhoto" />
            </label>
          </div>

          <div class="grid grid-cols-4 gap-2 max-h-48 overflow-y-auto">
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
                class="absolute inset-0 bg-[#661190]/40 flex items-center justify-center text-white"
              >
                <PhCheckCircle :size="22" weight="fill" />
              </div>
            </button>
          </div>

          <div class="grid grid-cols-2 gap-2 pt-2 border-t border-[#DCDFF2]">
            <div>
              <label class="font-semibold text-[#6B5B7B] block mb-1">Tata Letak</label>
              <select v-model="pbLayout" class="w-full p-2 rounded-xl border border-[#DCDFF2] bg-[#F4F2FA] font-semibold">
                <option value="strip3">Strip 3 Foto</option>
                <option value="strip4">Strip 4 Foto</option>
                <option value="grid2x2">Grid 2x2 (4 Foto)</option>
              </select>
            </div>
            <div>
              <label class="font-semibold text-[#6B5B7B] block mb-1">Tema Bingkai</label>
              <select v-model="pbTheme" class="w-full p-2 rounded-xl border border-[#DCDFF2] bg-[#F4F2FA] font-semibold">
                <option value="elok_purple">Elok Royal Purple</option>
                <option value="lavender_gold">Lavender &amp; Gold</option>
                <option value="midnight_xpansion">Midnight Xpansion</option>
              </select>
            </div>
          </div>

          <div>
            <label class="font-semibold text-[#6B5B7B] block mb-1">Teks Footer Kartu</label>
            <input
              v-model="pbLabel"
              maxlength="36"
              type="text"
              class="w-full p-2 rounded-xl border border-[#DCDFF2] bg-[#F4F2FA] font-semibold"
            />
          </div>
        </div>

        <!-- Canvas Result -->
        <div class="p-4 rounded-2xl bg-white border border-[#DCDFF2] flex flex-col items-center space-y-3">
          <div v-if="selectedUrls.length < neededCount" class="py-8 text-center text-xs text-[#6B5B7B]">
            Pilih {{ neededCount - selectedUrls.length }} foto lagi untuk merender bingkai Photobooth.
          </div>
          <canvas
            v-show="selectedUrls.length >= neededCount"
            ref="pbCanvas"
            class="w-full max-w-[260px] rounded-2xl shadow-lg border border-[#DCDFF2]"
          ></canvas>

          <p v-if="pbError" class="text-xs text-rose-600 font-semibold">{{ pbError }}</p>

          <button
            v-if="selectedUrls.length >= neededCount"
            @click="downloadPhotoboothPNG"
            :disabled="pbRendering"
            class="w-full py-3 rounded-xl elok-purple-grad text-white text-xs font-bold flex items-center justify-center gap-2 shadow-md"
          >
            <PhDownloadSimple :size="18" weight="duotone" />
            Unduh Photobooth Strip (PNG HD)
          </button>
        </div>
      </div>
    </div>

    <MobileBottomDock />
  </div>
</template>
