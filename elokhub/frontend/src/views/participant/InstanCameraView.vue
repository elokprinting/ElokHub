<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useParticipantStore } from '../../stores/participant'
import { useEventStore } from '../../stores/event'
import { useInstanCamera } from '../../composables/useInstanCamera'
import { apiRequest } from '../../api/client'
import {
  PhX,
  PhSquaresFour,
  PhTimer,
  PhArrowsClockwise,
  PhUsersThree,
  PhImage,
  PhPaperPlaneTilt,
  PhTrash,
} from '@phosphor-icons/vue'

const router = useRouter()
const participantStore = useParticipantStore()
const eventStore = useEventStore()
const cam = useInstanCamera()

const capturedBlob = ref<Blob | null>(null)
const capturedUrl = ref('')
const caption = ref('')
const category = ref('Instan Momen')
const uploading = ref(false)
const errMsg = ref('')
const fileInputEl = ref<HTMLInputElement | null>(null)

const categories = ['Instan Momen', 'Pembukaan', 'Evaluasi & Launching', 'Acara Malam']

async function handleShutter() {
  errMsg.value = ''
  try {
    const res = await cam.captureSquircleBlob()
    capturedBlob.value = res.blob
    capturedUrl.value = res.previewUrl
  } catch (e: any) {
    errMsg.value = e.message || 'Gagal mengambil foto'
  }
}

async function handlePickFile(e: Event) {
  const files = (e.target as HTMLInputElement).files
  if (!files || !files[0]) return
  errMsg.value = ''
  try {
    const res = await cam.compressImageFile(files[0])
    capturedBlob.value = res.blob
    capturedUrl.value = res.previewUrl
  } catch (err: any) {
    errMsg.value = err.message || 'Gagal memproses file foto'
  }
}

function discardCapture() {
  if (capturedUrl.value) URL.revokeObjectURL(capturedUrl.value)
  capturedBlob.value = null
  capturedUrl.value = ''
  caption.value = ''
}

async function uploadInstan() {
  if (!capturedBlob.value) return
  if (!participantStore.token) {
    errMsg.value = 'Silakan pilih nama peserta dulu di menu Presensi'
    return
  }
  uploading.value = true
  errMsg.value = ''
  try {
    const fd = new FormData()
    fd.append('qr_token', participantStore.token)
    fd.append('caption', caption.value.trim())
    fd.append('category', category.value)
    fd.append('photo', capturedBlob.value, 'instan.jpg')

    await apiRequest('/api/public/photos/instan', {
      method: 'POST',
      body: fd,
    })
    discardCapture()
    await eventStore.fetchPhotos()
    router.push('/galeri')
  } catch (e: any) {
    errMsg.value = e.message || 'Gagal mengunggah foto'
  } finally {
    uploading.value = false
  }
}

onMounted(async () => {
  if (!participantStore.token) {
    router.replace('/checkin')
    return
  }
  await Promise.all([eventStore.fetchPhotos(), cam.startCamera()])
})
</script>

<template>
  <div class="min-h-[100dvh] bg-[#0B0910] text-white flex flex-col justify-between px-4 pt-4 pb-6 select-none" style="padding-bottom: max(1.5rem, env(safe-area-inset-bottom, 1.5rem))">
    <!-- Top Bar -->
    <div class="max-w-md w-full mx-auto flex items-center justify-between">
      <button
        @click="router.push('/')"
        class="w-10 h-10 rounded-full bg-white/10 flex items-center justify-center hover:bg-white/20"
      >
        <PhX :size="20" weight="bold" />
      </button>

      <h1 class="text-base font-bold tracking-wide">Instan baru</h1>

      <div class="flex items-center gap-2.5">
        <button
          @click="router.push('/galeri')"
          class="w-10 h-10 rounded-xl bg-white/10 flex items-center justify-center hover:bg-white/20"
          title="Galeri & Photobooth"
        >
          <PhSquaresFour :size="20" weight="duotone" />
        </button>
        <button
          @click="router.push('/galeri')"
          class="relative w-10 h-10 rounded-full elok-purple-grad flex items-center justify-center shadow-md"
        >
          <PhImage :size="18" weight="duotone" />
          <span
            class="absolute -top-1.5 -right-1.5 px-1.5 py-0.5 rounded-full bg-[#FB4E6B] text-[10px] font-extrabold leading-none"
          >
            {{ eventStore.photos.length }}
          </span>
        </button>
      </div>
    </div>

    <!-- Center Squircle Viewfinder / Preview -->
    <div class="max-w-md w-full mx-auto flex flex-col items-center justify-center my-4 space-y-3">
      <div
        class="relative w-72 h-72 sm:w-80 sm:h-80 rounded-[56px] overflow-hidden border-2 border-[#AF6CDA]/50 bg-[#171222] shadow-[0_0_50px_rgba(145,28,203,0.25)] flex items-center justify-center"
      >
        <img
          v-if="capturedUrl"
          :src="capturedUrl"
          class="w-full h-full object-cover"
          alt="Preview Instan"
        />
        <video
          v-else
          :ref="(el) => (cam.videoEl.value = el as HTMLVideoElement | null)"
          autoplay
          playsinline
          muted
          class="w-full h-full object-cover"
          :class="cam.facingMode.value === 'user' ? '-scale-x-100' : ''"
        ></video>

        <!-- Countdown Overlay -->
        <div
          v-if="cam.countdownSec.value > 0"
          class="absolute inset-0 bg-black/45 flex items-center justify-center text-6xl font-extrabold text-[#FDE68A]"
        >
          {{ cam.countdownSec.value }}
        </div>

        <!-- Fallback notice if camera blocked -->
        <div
          v-if="!capturedUrl && cam.cameraError.value"
          class="absolute inset-0 p-6 flex flex-col items-center justify-center text-center bg-[#171222]/90 space-y-3"
        >
          <p class="text-xs text-[#E9D5FF] leading-relaxed">{{ cam.cameraError.value }}</p>
          <button
            @click="fileInputEl?.click()"
            class="px-4 py-2 rounded-xl elok-purple-grad text-xs font-bold"
          >
            Pilih Foto dari Galeri HP
          </button>
        </div>
      </div>

      <div v-if="errMsg" class="text-xs text-rose-400 font-semibold text-center px-4">
        {{ errMsg }}
      </div>

      <!-- Caption Input after capture -->
      <div v-if="capturedUrl" class="w-full max-w-xs space-y-2.5">
        <input
          v-model="caption"
          maxlength="80"
          type="text"
          placeholder="Tulis caption singkat (maks. 80 karakter)..."
          class="w-full px-3.5 py-2.5 rounded-2xl bg-white/10 border border-white/15 text-xs text-white placeholder-white/50 focus:outline-none focus:border-[#AF6CDA]"
        />
        <div class="flex gap-2">
          <button
            @click="discardCapture"
            class="px-4 py-2.5 rounded-2xl bg-white/10 text-xs font-bold flex items-center gap-1.5"
          >
            <PhTrash :size="16" weight="duotone" /> Ulangi
          </button>
          <button
            @click="uploadInstan"
            :disabled="uploading"
            class="flex-1 py-2.5 px-4 rounded-2xl elok-purple-grad text-xs font-bold flex items-center justify-center gap-1.5 shadow-lg disabled:opacity-60"
          >
            <PhPaperPlaneTilt :size="16" weight="duotone" />
            {{ uploading ? 'Mengirim...' : 'Bagikan ke Dinding Acara' }}
          </button>
        </div>
      </div>
    </div>

    <!-- Bottom Controls -->
    <div class="max-w-md w-full mx-auto flex flex-col items-center space-y-4">
      <div v-if="!capturedUrl" class="flex items-center justify-center gap-7">
        <button
          @click="cam.timerEnabled.value = !cam.timerEnabled.value"
          class="w-11 h-11 rounded-full flex items-center justify-center transition-colors"
          :class="cam.timerEnabled.value ? 'bg-[#911CCB] text-white' : 'bg-white/10 text-white/80'"
          title="Timer 3 Detik"
        >
          <PhTimer :size="20" weight="duotone" />
        </button>

        <button
          @click="handleShutter"
          class="w-18 h-18 rounded-full p-1 border-4 border-[#AF6CDA] active:scale-95 transition-transform"
          title="Ambil Foto Instan"
        >
          <div class="w-full h-full rounded-full bg-white"></div>
        </button>

        <button
          @click="cam.flipCamera"
          class="w-11 h-11 rounded-full bg-white/10 flex items-center justify-center text-white/90 hover:bg-white/20"
          title="Putar Kamera"
        >
          <PhArrowsClockwise :size="20" weight="duotone" />
        </button>
      </div>

      <!-- Hidden File Input & Category Pill -->
      <input
        ref="fileInputEl"
        type="file"
        accept="image/jpeg,image/png,image/webp"
        class="hidden"
        @change="handlePickFile"
      />

      <div class="flex items-center gap-2">
        <button
          v-if="!capturedUrl"
          @click="fileInputEl?.click()"
          class="px-3 py-1.5 rounded-full bg-white/10 text-[11px] font-semibold text-[#E9D5FF] flex items-center gap-1"
        >
          <PhImage :size="14" weight="duotone" /> Dari Galeri HP
        </button>
        <div class="px-3.5 py-1.5 rounded-full bg-white/10 text-[11px] font-semibold text-[#E9D5FF] flex items-center gap-1.5">
          <PhUsersThree :size="14" weight="duotone" />
          <select v-model="category" class="bg-transparent focus:outline-none text-[#E9D5FF]">
            <option v-for="cat in categories" :key="cat" :value="cat" class="text-[#2B0942]">
              {{ cat }}
            </option>
          </select>
        </div>
      </div>
    </div>
  </div>
</template>
