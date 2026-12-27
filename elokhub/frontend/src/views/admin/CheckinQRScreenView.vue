<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { RouterLink } from 'vue-router'
import { useEventStore } from '../../stores/event'
import { usePanitiaTheme } from '../../composables/useTheme'
import { useCheckinQR } from '../../composables/useCheckinQR'
import {
  PhArrowClockwise,
  PhArrowLeft,
  PhCornersOut,
  PhLockKey,
  PhMoon,
  PhQrCode,
  PhSun,
  PhX,
} from '@phosphor-icons/vue'

// Committee-only screen for a tablet or the projector: shows the attendance QR
// that rotates every N minutes (default 15).
const eventStore = useEventStore()
const { isDark, toggleTheme } = usePanitiaTheme()
const qr = useCheckinQR(720)
const showRotateConfirm = ref(false)

const ROTATE_CHOICES = [10, 15, 20]

const checkinOpen = computed(() => eventStore.info?.checkin_enabled !== false)
const sessionLabel = computed(() =>
  eventStore.info?.active_checkin_session === 'NIGHT' ? 'Sesi Malam' : 'Sesi Pagi'
)
const almostExpired = computed(() => qr.remainingSec.value > 0 && qr.remainingSec.value <= 60)

async function confirmRotate() {
  showRotateConfirm.value = false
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
  <div
    class="panitia-studio min-h-[100dvh] flex flex-col items-center justify-between p-5 sm:p-8 select-none transition-colors duration-200"
    :class="isDark ? 'panitia-dark' : 'panitia-light'"
  >
    <header class="w-full max-w-5xl flex items-center justify-between gap-3">
      <div>
        <div
          class="text-xs font-bold tracking-[0.2em] uppercase"
          :class="isDark ? 'text-[#9CA3AF]' : 'text-[#5A6270]'"
        >
          ELOK STUDIO · PRESENSI
        </div>
        <div class="text-sm sm:text-base font-bold mt-0.5">
          {{ eventStore.info?.event_title || 'Annual Meeting Elok 2027' }}
        </div>
      </div>
      <div class="flex items-center gap-2">
        <span
          class="px-3.5 py-1.5 rounded-full border text-xs font-bold"
          :class="
            isDark
              ? 'bg-[#14171F] border-white/10 text-white'
              : 'bg-white border-[#E2E5EB] text-[#111318]'
          "
        >
          {{ sessionLabel }}
        </span>
        <button
          type="button"
          class="px-3 py-1.5 rounded-full border text-xs font-semibold flex items-center gap-1.5"
          :class="
            isDark
              ? 'bg-[#14171F] border-white/10 text-[#E5E7EB] hover:bg-[#1B1F2A]'
              : 'bg-white border-[#E2E5EB] text-[#111318] hover:bg-[#F1F3F6]'
          "
          @click="toggleTheme"
        >
          <PhSun v-if="isDark" :size="14" weight="duotone" />
          <PhMoon v-else :size="14" weight="duotone" />
        </button>
      </div>
    </header>

    <main class="flex flex-col items-center text-center gap-4 sm:gap-6 py-6">
      <h1 class="text-3xl sm:text-5xl font-extrabold tracking-tight flex items-center gap-3">
        <PhQrCode :size="42" weight="duotone" />
        Scan untuk Absen
      </h1>
      <p
        class="text-sm sm:text-lg max-w-xl"
        :class="isDark ? 'text-[#9CA3AF]' : 'text-[#5A6270]'"
      >
        Buka kamera HP, arahkan ke QR, lalu pilih nama Anda.
      </p>

      <div class="relative">
        <div
          class="rounded-[2rem] border p-4 sm:p-6 shadow-2xl transition-opacity"
          style="background-color: #FFFFFF !important;"
          :class="[
            isDark ? 'border-white/15' : 'border-[#E2E5EB]',
            { 'opacity-25': !checkinOpen },
          ]"
        >
          <img
            v-if="qr.qrDataUrl.value"
            :src="qr.qrDataUrl.value"
            alt="QR Absen"
            class="w-[min(72vw,60vh)] h-[min(72vw,60vh)] max-w-[560px] max-h-[560px]"
          />
          <div
            v-else
            class="w-[min(72vw,60vh)] h-[min(72vw,60vh)] max-w-[560px] max-h-[560px] flex items-center justify-center text-[#111318] font-bold"
          >
            {{ qr.loading.value ? 'Memuat QR...' : 'QR belum tersedia' }}
          </div>
        </div>
        <div
          v-if="!checkinOpen"
          class="absolute inset-0 flex flex-col items-center justify-center gap-2 text-center"
        >
          <PhLockKey :size="52" weight="duotone" />
          <div class="text-2xl font-extrabold">Presensi Ditutup</div>
          <div class="text-sm opacity-80">Buka presensi dari panel panitia.</div>
        </div>
      </div>

      <div
        v-if="qr.state.value"
        class="text-base sm:text-xl font-bold tabular-nums"
        :class="almostExpired ? 'text-amber-400 animate-pulse' : isDark ? 'text-[#D1D5DB]' : 'text-[#374151]'"
      >
        QR berganti dalam {{ qr.remainingLabel.value }}
      </div>
      <div
        v-if="qr.error.value"
        class="px-4 py-2 rounded-xl border text-sm font-semibold"
        :class="
          isDark
            ? 'bg-rose-500/20 border-rose-400/35 text-rose-200'
            : 'bg-rose-50 border-rose-200 text-rose-700'
        "
      >
        {{ qr.error.value }}
      </div>
    </main>

    <footer class="w-full max-w-5xl flex flex-wrap items-center justify-center sm:justify-between gap-2 text-xs">
      <RouterLink
        to="/admin"
        class="px-3.5 py-2 rounded-xl border font-semibold flex items-center gap-1.5"
        :class="
          isDark
            ? 'bg-[#14171F] border-white/10 text-[#E5E7EB] hover:bg-[#1B1F2A]'
            : 'bg-white border-[#E2E5EB] text-[#111318] hover:bg-[#F1F3F6]'
        "
      >
        <PhArrowLeft :size="15" weight="bold" /> Panel
      </RouterLink>
      <div class="flex flex-wrap items-center justify-center gap-2">
        <label
          class="flex items-center gap-1.5 px-3 py-2 rounded-xl border font-semibold"
          :class="
            isDark
              ? 'bg-[#14171F] border-white/10 text-[#E5E7EB]'
              : 'bg-white border-[#E2E5EB] text-[#111318]'
          "
        >
          Ganti tiap
          <select
            class="bg-transparent font-bold focus:outline-none border-0! p-0!"
            :value="qr.state.value?.rotate_minutes || 15"
            @change="changeMinutes"
          >
            <option v-for="m in ROTATE_CHOICES" :key="m" :value="m">{{ m }} menit</option>
          </select>
        </label>
        <button
          type="button"
          :disabled="qr.rotating.value"
          class="px-3.5 py-2 rounded-xl font-bold flex items-center gap-1.5 disabled:opacity-60"
          :class="
            isDark
              ? 'bg-[#F4F5F7] text-[#0C0E12] hover:bg-white'
              : 'bg-[#18181B] text-white hover:bg-[#27272A]'
          "
          @click="showRotateConfirm = true"
        >
          <PhArrowClockwise :size="15" weight="bold" />
          {{ qr.rotating.value ? 'Mengganti...' : 'Ganti QR Sekarang' }}
        </button>
        <button
          type="button"
          class="px-3.5 py-2 rounded-xl border font-semibold flex items-center gap-1.5"
          :class="
            isDark
              ? 'bg-[#14171F] border-white/10 text-[#E5E7EB] hover:bg-[#1B1F2A]'
              : 'bg-white border-[#E2E5EB] text-[#111318] hover:bg-[#F1F3F6]'
          "
          @click="goFullscreen"
        >
          <PhCornersOut :size="15" weight="bold" /> Layar Penuh
        </button>
      </div>
    </footer>

    <!-- In-App Confirmation Modal -->
    <div
      v-if="showRotateConfirm"
      class="fixed inset-0 z-50 bg-black/60 backdrop-blur-xs flex items-center justify-center p-4"
      @click.self="showRotateConfirm = false"
    >
      <div
        class="w-full max-w-sm rounded-2xl border p-5 space-y-3 shadow-2xl"
        :class="
          isDark
            ? 'bg-[#14171F] border-white/10 text-[#F4F5F7]'
            : 'bg-white border-[#E2E5EB] text-[#111318]'
        "
      >
        <div class="flex items-center justify-between">
          <h3 class="text-sm font-bold">Ganti QR Absen Sekarang?</h3>
          <button type="button" class="p-1 rounded-lg hover:bg-white/10" @click="showRotateConfirm = false">
            <PhX weight="bold" class="w-4 h-4" />
          </button>
        </div>
        <p class="text-xs leading-relaxed" :class="isDark ? 'text-[#9CA3AF]' : 'text-[#5A6270]'">
          QR lama (termasuk foto/screenshot yang beredar) akan langsung tidak berlaku.
        </p>
        <div class="flex items-center justify-end gap-2 pt-1">
          <button
            type="button"
            class="px-3.5 py-2 rounded-lg border text-xs font-semibold"
            :class="isDark ? 'border-white/10 text-[#9CA3AF]' : 'border-[#E2E5EB] text-[#5A6270]'"
            @click="showRotateConfirm = false"
          >
            Batal
          </button>
          <button
            type="button"
            class="px-4 py-2 rounded-lg text-xs font-bold"
            :class="isDark ? 'bg-[#F4F5F7] text-[#0C0E12]' : 'bg-[#18181B] text-white'"
            @click="confirmRotate"
          >
            Ya, Ganti QR
          </button>
        </div>
      </div>
    </div>
  </div>
</template>
