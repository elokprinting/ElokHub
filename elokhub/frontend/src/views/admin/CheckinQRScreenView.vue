<script setup lang="ts">
import { computed, onMounted } from 'vue'
import { RouterLink } from 'vue-router'
import { useEventStore } from '../../stores/event'
import { useCheckinQR } from '../../composables/useCheckinQR'
import { PhArrowClockwise, PhArrowLeft, PhCornersOut, PhLockKey, PhQrCode } from '@phosphor-icons/vue'

// Committee-only screen for a tablet or the projector: shows the attendance QR
// that rotates every N minutes (default 15).
const eventStore = useEventStore()
const qr = useCheckinQR(720)

const ROTATE_CHOICES = [10, 15, 20]

const checkinOpen = computed(() => eventStore.info?.checkin_enabled !== false)
const sessionLabel = computed(() =>
  eventStore.info?.active_checkin_session === 'NIGHT' ? 'Sesi Malam' : 'Sesi Pagi'
)
const almostExpired = computed(() => qr.remainingSec.value > 0 && qr.remainingSec.value <= 60)

async function rotate() {
  if (!confirm('Ganti QR sekarang?\n\nQR lama (termasuk foto/screenshot yang beredar) langsung tidak berlaku.')) return
  try {
    await qr.rotateNow()
  } catch {
    // error shown on screen
  }
}

async function changeMinutes(e: Event) {
  const m = Number((e.target as HTMLSelectElement).value)
  try {
    await qr.setRotateMinutes(m)
  } catch (err: any) {
    qr.error.value = err?.message || 'Gagal mengubah durasi QR'
  }
}

function goFullscreen() {
  document.documentElement.requestFullscreen?.().catch(() => {})
}

onMounted(() => {
  eventStore.fetchEventInfo().catch(() => {})
  eventStore.connectSSE({
    onSettingsUpdated: () => {
      eventStore.fetchEventInfo().catch(() => {})
      qr.fetchCode().catch(() => {})
    },
  })
})
</script>

<template>
  <div class="min-h-[100dvh] elok-deep-grad text-white flex flex-col items-center justify-between p-5 sm:p-8 select-none">
    <header class="w-full max-w-5xl flex items-center justify-between gap-3">
      <div>
        <div class="text-xs font-black tracking-[0.25em] text-[#FFCB80]">ELOK 2027</div>
        <div class="text-sm sm:text-base font-bold text-white/90">{{ eventStore.info?.event_title || 'Annual Meeting Elok 2027' }}</div>
      </div>
      <span class="px-4 py-1.5 rounded-full bg-white/10 border border-white/15 text-sm font-extrabold text-[#FFCB80]">
        {{ sessionLabel }}
      </span>
    </header>

    <main class="flex flex-col items-center text-center gap-4 sm:gap-6 py-6">
      <h1 class="text-3xl sm:text-5xl font-black tracking-tight flex items-center gap-3">
        <PhQrCode :size="44" weight="duotone" class="text-[#FFCB80]" />
        Scan untuk Absen
      </h1>
      <p class="text-sm sm:text-lg text-white/80 max-w-xl">
        Buka kamera HP, arahkan ke QR, lalu pilih nama Anda.
      </p>

      <div class="relative">
        <div
          class="rounded-[2rem] bg-white p-4 sm:p-6 shadow-2xl transition-opacity"
          :class="{ 'opacity-25': !checkinOpen }"
        >
          <img
            v-if="qr.qrDataUrl.value"
            :src="qr.qrDataUrl.value"
            alt="QR Absen"
            class="w-[min(72vw,60vh)] h-[min(72vw,60vh)] max-w-[560px] max-h-[560px]"
          />
          <div
            v-else
            class="w-[min(72vw,60vh)] h-[min(72vw,60vh)] max-w-[560px] max-h-[560px] flex items-center justify-center text-[#2B0942] font-bold"
          >
            {{ qr.loading.value ? 'Memuat QR...' : 'QR belum tersedia' }}
          </div>
        </div>
        <div
          v-if="!checkinOpen"
          class="absolute inset-0 flex flex-col items-center justify-center gap-2 text-center"
        >
          <PhLockKey :size="56" weight="duotone" class="text-[#FFCB80]" />
          <div class="text-2xl font-black">Presensi Ditutup</div>
          <div class="text-sm text-white/80">Buka presensi dari dashboard admin.</div>
        </div>
      </div>

      <div
        v-if="qr.state.value"
        class="text-base sm:text-xl font-bold tabular-nums"
        :class="almostExpired ? 'text-[#FFCB80] animate-pulse' : 'text-white/85'"
      >
        QR berganti dalam {{ qr.remainingLabel.value }}
      </div>
      <div v-if="qr.error.value" class="px-4 py-2 rounded-xl bg-rose-500/25 border border-rose-300/40 text-rose-100 text-sm font-semibold">
        {{ qr.error.value }}
      </div>
    </main>

    <footer class="w-full max-w-5xl flex flex-wrap items-center justify-center sm:justify-between gap-2 text-xs">
      <RouterLink
        to="/admin"
        class="px-3 py-2 rounded-xl bg-white/10 hover:bg-white/20 font-bold flex items-center gap-1.5"
      >
        <PhArrowLeft :size="15" weight="bold" /> Dashboard
      </RouterLink>
      <div class="flex flex-wrap items-center justify-center gap-2">
        <label class="flex items-center gap-1.5 px-3 py-2 rounded-xl bg-white/10 font-bold">
          Ganti otomatis tiap
          <select
            class="bg-transparent font-extrabold text-[#FFCB80] focus:outline-none"
            :value="qr.state.value?.rotate_minutes || 15"
            @change="changeMinutes"
          >
            <option v-for="m in ROTATE_CHOICES" :key="m" :value="m" class="text-[#2B0942]">{{ m }} menit</option>
          </select>
        </label>
        <button
          type="button"
          :disabled="qr.rotating.value"
          class="px-3 py-2 rounded-xl bg-[#FFCB80] text-[#2B0942] font-extrabold flex items-center gap-1.5 disabled:opacity-60"
          @click="rotate"
        >
          <PhArrowClockwise :size="15" weight="bold" />
          {{ qr.rotating.value ? 'Mengganti...' : 'Ganti QR Sekarang' }}
        </button>
        <button
          type="button"
          class="px-3 py-2 rounded-xl bg-white/10 hover:bg-white/20 font-bold flex items-center gap-1.5"
          @click="goFullscreen"
        >
          <PhCornersOut :size="15" weight="bold" /> Layar Penuh
        </button>
      </div>
    </footer>
  </div>
</template>
