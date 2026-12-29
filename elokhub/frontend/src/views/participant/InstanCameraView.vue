<script setup lang="ts">
import { ref, nextTick, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useParticipantStore } from '../../stores/participant'
import { useEventStore } from '../../stores/event'
import { useInstanCamera } from '../../composables/useInstanCamera'
import { apiRequest } from '../../api/client'
import {
  PhArrowsClockwise,
  PhCamera,
  PhImages,
  PhPaperPlaneRight,
  PhSparkle,
  PhSquaresFour,
  PhTimer,
  PhTrash,
  PhX,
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
const shutterFlash = ref(false)
const fileInputEl = ref<HTMLInputElement | null>(null)
const cameraInputEl = ref<HTMLInputElement | null>(null)

const categories = [
  'Instan Momen',
  'Pembukaan',
  'Evaluasi & Launching',
  'Wisuda LDP',
  'Awarding & Malam',
  'Free-Q-Me Time',
]

async function handleShutter() {
  errMsg.value = ''
  if (!cam.streamActive.value || !cam.videoEl.value || cam.videoEl.value.videoWidth === 0) {
    // On HTTPS, try activating the live in-page camera first
    if (!cam.needsHttps.value) {
      await cam.startCamera()
      if (!cam.streamActive.value) {
        errMsg.value = 'Izinkan akses kamera pada browser untuk langsung memotret di sini.'
      }
      return
    }
    // Only on insecure HTTP LAN (browser blocks live WebRTC), fall back to native camera
    cameraInputEl.value?.click()
    return
  }
  try {
    const res = await cam.captureSquircleBlob(() => {
      shutterFlash.value = true
      window.setTimeout(() => {
        shutterFlash.value = false
      }, 260)
    })
    capturedBlob.value = res.blob
    capturedUrl.value = res.previewUrl
  } catch (e: any) {
    errMsg.value = e?.message || 'Gagal mengambil foto'
  }
}

async function handlePickFile(e: Event) {
  const input = e.target as HTMLInputElement
  const files = input.files
  if (!files || !files[0]) return
  errMsg.value = ''
  try {
    const res = await cam.compressImageFile(files[0])
    capturedBlob.value = res.blob
    capturedUrl.value = res.previewUrl
  } catch (err: any) {
    errMsg.value = err.message || 'Gagal memproses file foto'
  } finally {
    input.value = ''
  }
}

function discardCapture() {
  if (capturedUrl.value) URL.revokeObjectURL(capturedUrl.value)
  capturedBlob.value = null
  capturedUrl.value = ''
  caption.value = ''
  if (cam.streamActive.value && cam.videoEl.value) {
    cam.videoEl.value.play().catch(() => {})
  }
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
    // Pass the token so the gallery keeps showing this participant's reactions.
    await eventStore.fetchPhotos('Semua', participantStore.token).catch(() => {})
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
  eventStore.connectSSE()
  await nextTick()
  await Promise.all([
    eventStore.fetchPhotos('Semua', participantStore.token).catch(() => {}),
    cam.startCamera(),
  ])
})
</script>

<template>
  <div
    class="min-h-[100dvh] bg-[#0B0910] text-white flex flex-col justify-between px-4 select-none"
    style="padding-top: max(1rem, env(safe-area-inset-top, 1rem)); padding-bottom: max(1.75rem, env(safe-area-inset-bottom, 1.75rem))"
  >
    <!-- Top Bar -->
    <div style="--d: 0ms" class="elok-card-in max-w-md md:max-w-2xl w-full mx-auto flex items-center justify-between">
      <button
        @click="router.push('/')"
        class="w-10 h-10 rounded-full bg-white/10 flex items-center justify-center hover:bg-white/20"
        title="Kembali ke Pass"
      >
        <PhX weight="bold" class="w-5 h-5" />
      </button>

      <div class="text-center">
        <h1 class="text-sm font-extrabold tracking-wide">Instan</h1>
      </div>

      <div class="flex items-center gap-2">
        <button
          @click="router.push('/galeri?tab=bank')"
          class="w-10 h-10 rounded-xl bg-white/10 flex items-center justify-center hover:bg-white/20"
          title="Arsip Foto"
        >
          <PhSquaresFour weight="duotone" class="w-5 h-5" />
        </button>
        <button
          @click="router.push('/galeri')"
          class="relative w-10 h-10 rounded-full elok-purple-grad flex items-center justify-center shadow-md"
          title="Galeri"
        >
          <PhImages weight="duotone" class="w-4 h-4" />
          <span
            :key="eventStore.photos.length"
            class="elok-pop-in absolute -top-1.5 -right-1.5 px-1.5 py-0.5 rounded-full bg-[#FB4E6B] text-[10px] font-extrabold leading-none"
          >
            {{ eventStore.photos.length }}
          </span>
        </button>
      </div>
    </div>

    <!-- Center Precision 1:1 Viewfinder / Preview -->
    <div class="max-w-md md:max-w-2xl w-full mx-auto flex flex-col items-center justify-center my-3 space-y-3 px-2">
      <div
        style="--d: 100ms"
        class="elok-card-in relative w-full max-w-[340px] sm:max-w-[384px] aspect-square rounded-[36px] overflow-hidden border-2 border-[#AF6CDA]/60 bg-[#171222] shadow-[0_0_55px_rgba(145,28,203,0.3)] flex items-center justify-center"
      >
        <video
          v-show="!capturedUrl"
          :ref="(el) => (cam.videoEl.value = el as HTMLVideoElement | null)"
          autoplay
          playsinline
          muted
          class="absolute inset-0 w-full h-full object-cover object-center"
          :class="cam.facingMode.value === 'user' ? '-scale-x-100' : ''"
        ></video>
        <Transition name="elok-tab">
          <img
            v-if="capturedUrl"
            key="captured-img"
            :src="capturedUrl"
            class="absolute inset-0 w-full h-full object-cover object-center z-10"
            alt="Preview Instan"
          />
        </Transition>

        <!-- Subtle Precision Framing Guides (3x3 rule-of-thirds + corners while live) -->
        <div
          v-if="!capturedUrl && !cam.cameraError.value"
          aria-hidden="true"
          class="pointer-events-none absolute inset-0 z-10"
        >
          <div class="absolute inset-x-0 top-1/3 h-px bg-white/12"></div>
          <div class="absolute inset-x-0 top-2/3 h-px bg-white/12"></div>
          <div class="absolute inset-y-0 left-1/3 w-px bg-white/12"></div>
          <div class="absolute inset-y-0 left-2/3 w-px bg-white/12"></div>
          <div class="absolute top-4 left-4 w-5 h-5 border-t-2 border-l-2 border-white/55 rounded-tl-lg"></div>
          <div class="absolute top-4 right-4 w-5 h-5 border-t-2 border-r-2 border-white/55 rounded-tr-lg"></div>
          <div class="absolute bottom-4 left-4 w-5 h-5 border-b-2 border-l-2 border-white/55 rounded-bl-lg"></div>
          <div class="absolute bottom-4 right-4 w-5 h-5 border-b-2 border-r-2 border-white/55 rounded-br-lg"></div>
        </div>

        <!-- Shutter Flash -->
        <div
          v-if="shutterFlash"
          class="pointer-events-none absolute inset-0 z-20 bg-white/80 transition-opacity duration-200"
        ></div>

        <!-- Countdown Overlay -->
        <div
          v-if="cam.countdownSec.value > 0"
          class="absolute inset-0 z-20 bg-black/50 backdrop-blur-xs flex items-center justify-center text-6xl font-black text-[#FDE68A]"
        >
          <span :key="cam.countdownSec.value" class="elok-pop-in">{{ cam.countdownSec.value }}</span>
        </div>

        <!-- Live camera retry / HTTPS notice if stream not yet active -->
        <div
          v-if="!capturedUrl && cam.cameraError.value"
          class="absolute inset-0 z-20 p-6 flex flex-col items-center justify-center text-center bg-[#171222]/95 space-y-3"
        >
          <div class="w-12 h-12 rounded-2xl bg-[#911CCB]/25 border border-[#AF6CDA]/40 flex items-center justify-center">
            <PhCamera weight="duotone" class="w-7 h-7 text-[#E9D5FF]" />
          </div>
          <p class="text-xs text-[#E9D5FF] leading-relaxed max-w-[235px]">{{ cam.cameraError.value }}</p>
          <div class="flex flex-wrap items-center justify-center gap-2 pt-1">
            <button
              v-if="!cam.needsHttps.value"
              type="button"
              :disabled="cam.starting.value"
              @click="cam.startCamera()"
              class="px-4 py-2.5 rounded-xl elok-purple-grad text-xs font-extrabold text-white flex items-center gap-1.5 shadow-md disabled:opacity-60"
            >
              <PhCamera weight="duotone" class="w-4 h-4" />
              {{ cam.starting.value ? 'Membuka...' : 'Aktifkan Kamera' }}
            </button>
            <button
              v-else
              type="button"
              @click="cameraInputEl?.click()"
              class="px-4 py-2.5 rounded-xl elok-purple-grad text-xs font-extrabold text-white flex items-center gap-1.5 shadow-md"
            >
              <PhCamera weight="duotone" class="w-4 h-4" /> Kamera HP
            </button>
            <button
              type="button"
              @click="fileInputEl?.click()"
              class="px-3.5 py-2.5 rounded-xl bg-white/10 hover:bg-white/20 text-xs font-bold text-[#E9D5FF] flex items-center gap-1.5"
            >
              <PhImages weight="duotone" class="w-4 h-4" /> Galeri
            </button>
          </div>
        </div>
      </div>

      <Transition name="elok-reveal">
        <div v-if="errMsg" class="text-xs text-rose-400 font-semibold text-center px-4">
          {{ errMsg }}
        </div>
      </Transition>

      <!-- Caption Input after capture -->
      <Transition name="elok-tab">
        <div v-if="capturedUrl" class="w-full max-w-[340px] sm:max-w-[384px] space-y-2.5 elok-card-in">
          <input
            v-model="caption"
            maxlength="80"
            type="text"
            placeholder="Tulis caption..."
            class="w-full px-3.5 py-2.5 rounded-2xl bg-white/10 border border-white/15 text-xs text-white placeholder-white/50 focus:outline-none focus:border-[#AF6CDA]"
          />
          <div class="flex gap-2">
            <button
              @click="discardCapture"
              class="px-4 py-2.5 rounded-2xl bg-white/10 hover:bg-white/20 text-xs font-bold flex items-center gap-1.5"
            >
              <PhTrash weight="duotone" class="w-4 h-4" /> Ulangi
            </button>
            <button
              @click="uploadInstan"
              :disabled="uploading"
              class="flex-1 py-2.5 px-4 rounded-2xl elok-purple-grad text-xs font-bold flex items-center justify-center gap-1.5 shadow-lg disabled:opacity-60"
            >
              <PhPaperPlaneRight weight="duotone" class="w-4 h-4" />
              {{ uploading ? 'Mengirim...' : 'Posting' }}
            </button>
          </div>
        </div>
      </Transition>
    </div>

    <!-- Bottom Controls + Horizontal Instagram-Style Tag Strip (No Native Dropdown) -->
    <div style="--d: 180ms" class="elok-card-in max-w-md md:max-w-xl w-full mx-auto flex flex-col items-center space-y-4">
      <Transition name="elok-reveal">
      <div v-if="!capturedUrl" class="grid grid-cols-3 items-center justify-items-center w-60">
        <button
          @click="cam.timerEnabled.value = !cam.timerEnabled.value"
          class="w-11 h-11 rounded-full flex items-center justify-center transition-colors"
          :class="cam.timerEnabled.value ? 'bg-[#911CCB] text-white shadow-md' : 'bg-white/10 text-white/80 hover:bg-white/20'"
          title="Timer 3 Detik"
        >
          <PhTimer weight="duotone" class="w-5 h-5" />
        </button>

        <button
          @click="handleShutter"
          class="w-[72px] h-[72px] rounded-full p-1.5 border-4 border-[#AF6CDA] active:scale-90 transition-transform shadow-[0_0_25px_rgba(175,108,218,0.45)] flex items-center justify-center"
          title="Ambil Foto Instan"
        >
          <div class="w-full h-full rounded-full bg-white"></div>
        </button>

        <button
          @click="cam.flipCamera"
          class="w-11 h-11 rounded-full bg-white/10 flex items-center justify-center text-white/90 hover:bg-white/20"
          title="Putar Kamera"
        >
          <PhArrowsClockwise weight="bold" class="w-5 h-5" />
        </button>
      </div>
      </Transition>

      <input
        ref="cameraInputEl"
        type="file"
        accept="image/*"
        :capture="cam.facingMode.value"
        class="hidden"
        @change="handlePickFile"
      />
      <input
        ref="fileInputEl"
        type="file"
        accept="image/jpeg,image/png,image/webp"
        class="hidden"
        @change="handlePickFile"
      />

      <!-- Instagram-Style Scrollable Tag Pills & Galeri HP Shortcut -->
      <div class="w-full space-y-2">
        <div class="flex items-center justify-between px-1 text-[11px] text-white/65">
          <span class="flex items-center gap-1 font-semibold">
            <PhSparkle weight="duotone" class="w-3.5 h-3.5 text-[#FDE68A]" /> Momen
          </span>
          <button
            v-if="!capturedUrl"
            @click="fileInputEl?.click()"
            class="text-[#E9D5FF] font-bold flex items-center gap-1 hover:text-white"
          >
            <PhImages weight="duotone" class="w-3.5 h-3.5" /> Dari Galeri
          </button>
        </div>

        <div class="flex items-center gap-1.5 overflow-x-auto no-scrollbar pb-1">
          <button
            v-for="cat in categories"
            :key="cat"
            @click="category = cat"
            class="px-3.5 py-2 rounded-full text-xs font-bold whitespace-nowrap transition-all border shrink-0"
            :class="
              category === cat
                ? 'elok-purple-grad text-white border-transparent shadow-md'
                : 'bg-white/10 text-white/80 border-white/10 hover:bg-white/15'
            "
          >
            #{{ cat }}
          </button>
        </div>
      </div>
    </div>
  </div>
</template>
