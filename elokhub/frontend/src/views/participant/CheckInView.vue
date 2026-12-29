<script setup lang="ts">
import { ref, computed, watch, defineAsyncComponent, onMounted, onUnmounted } from 'vue'
import { useRouter, useRoute, RouterLink } from 'vue-router'
import { useParticipantStore } from '../../stores/participant'
import { useEventStore } from '../../stores/event'
import { useTheme, useLiteMode } from '../../composables/useTheme'
import { apiRequest } from '../../api/client'
import type { KestrelMode } from '../../components/KestrelWorld3D.vue'
const KestrelWorld3D = defineAsyncComponent(() => import('../../components/KestrelWorld3D.vue'))
import type { ParticipantLookupItem, PublicVenue3DPayload } from '../../types/elok'
import {
  PhMagnifyingGlass,
  PhCheckCircle,
  PhShieldCheck,
  PhSparkle,
  PhArrowRight,
  PhArrowLeft,
  PhLockKey,
  PhX,
  PhUserList,
  PhHandSwipeLeft,
  PhSun,
  PhMoon,
  PhQrCode,
  PhIdentificationCard,
  PhCube,
  PhLightning,
  PhBuildings,
} from '@phosphor-icons/vue'

const router = useRouter()
const route = useRoute()
const participantStore = useParticipantStore()
const eventStore = useEventStore()
const { theme, isDark, toggleTheme } = useTheme()
const { isLiteMode, toggleLiteMode } = useLiteMode()

const search = ref('')
const list = ref<ParticipantLookupItem[]>([])
const loadingList = ref(true)
const showPicker = ref(false)
const showReturningCheckInModal = ref(false)
const autoOpenedForCode = ref('')
const passReady = ref(!participantStore.token || Boolean(participantStore.pass))
const selectedPerson = ref<ParticipantLookupItem | null>(null)
const submitting = ref(false)
const errMsg = ref('')

// Interactive 3D Building & Floorplan Explorer state (works right on /checkin!)
const worldMode = ref<KestrelMode>('gedung')
const worldFloor = ref<number>(2)
const selectedPinId = ref<string>('')
const venueData = ref<PublicVenue3DPayload | null>(null)

const FLOOR_BUTTONS: { floor: number; label: string; title: string }[] = [
  { floor: 5, label: 'Putri', title: 'Lantai Kamar Perempuan' },
  { floor: 4, label: 'Putra', title: 'Lantai Kamar Laki-Laki' },
  { floor: 2, label: 'L2', title: 'Ballroom Meeting' },
  { floor: 1, label: 'L1', title: 'Ruang Makan' },
  { floor: 0, label: 'B1', title: 'Parkiran Bawah Tanah' },
]

const activeDenahMeta = computed(() => {
  if (worldMode.value === 'parkir') {
    return {
      kicker: 'BASEMENT B1 · PARKIR',
      title: 'Parkiran Bawah Tanah',
      sub: 'Area Mobil, Motor, VIP & Akses Lift ke Lobi',
    }
  }
  if (worldMode.value === 'makan') {
    return {
      kicker: 'LANTAI 1 · RESTORAN',
      title: 'Ruang Makan & Buffet',
      sub: eventStore.info?.dining_location || 'Jade Restaurant · Meja Prasmanan & Coffee Break',
    }
  }
  if (worldMode.value === 'ballroom') {
    return {
      kicker: 'LANTAI 2 · MEETING',
      title: venueData.value?.active_space?.name || 'Ballroom Meeting',
      sub: 'Denah Lokasi Duduk 3D · Ketuk pin meja untuk detail',
    }
  }
  if (worldMode.value === 'kamar') {
    if (worldFloor.value === 5) {
      return {
        kicker: 'LANTAI 5 · KHUSUS PEREMPUAN',
        title: 'Lantai Kamar Putri',
        sub: venueData.value?.room_revealed ? 'Kamar 01–08 · Ketuk kamar untuk melihat detail' : 'Denah Kamar Putri · Pembagian dibuka 17.05 WIB',
      }
    }
    return {
      kicker: 'LANTAI 4 · KHUSUS LAKI-LAKI',
      title: 'Lantai Kamar Putra',
      sub: venueData.value?.room_revealed ? 'Kamar 09–16 · Ketuk kamar untuk melihat detail' : 'Denah Kamar Putra · Pembagian dibuka 17.05 WIB',
    }
  }
  return {
    kicker: eventStore.info?.venue_name || 'Aston Jambi · 12 Lantai',
    title: eventStore.info?.event_title || 'Annual Meeting Elok 2027',
    sub: checkinEnabled.value ? 'Ketuk gedung 3D untuk denah, atau Pilih Nama untuk absen' : 'Ketuk lantai gedung 3D untuk melihat denah ruangan',
  }
})

function openFloorDenah(f: number) {
  worldFloor.value = f
  selectedPinId.value = ''
  if (f === 0) {
    worldMode.value = 'parkir'
  } else if (f === 1) {
    worldMode.value = 'makan'
  } else if (f === 2) {
    worldMode.value = 'ballroom'
  } else if (f === 3 || f === 4 || f === 5) {
    worldMode.value = 'kamar'
  } else {
    worldMode.value = 'gedung'
  }
}

function backToBuilding() {
  worldMode.value = 'gedung'
  worldFloor.value = 2
  selectedPinId.value = ''
}

const checkinEnabled = computed(() => eventStore.info?.checkin_enabled !== false)
const activeSession = computed(() => eventStore.info?.active_checkin_session || 'MORNING')
const activeSessionLabel = computed(() =>
  activeSession.value === 'NIGHT' ? 'Sesi Malam (20.00 WIB)' : 'Sesi Pagi (07.30 WIB)'
)

// --- Dynamic attendance QR -------------------------------------------------
// The QR on the committee screen opens /checkin?k=<code>. Without a valid code
// the page still shows the 3D venue, but attendance cannot be recorded.
const checkinCode = ref(String(route.query.k || '').trim())
const codeState = ref<'none' | 'checking' | 'valid' | 'invalid'>(checkinCode.value ? 'checking' : 'none')
let codeExpiryTimer: ReturnType<typeof setTimeout> | null = null

async function verifyCheckinCode() {
  if (!checkinCode.value) {
    codeState.value = 'none'
    return
  }
  codeState.value = 'checking'
  try {
    const res = await apiRequest<{ valid: boolean; valid_until_ms?: number; server_now_ms?: number }>(
      `/api/public/checkin/code?k=${encodeURIComponent(checkinCode.value)}`
    )
    if (!res.data.valid) {
      codeState.value = 'invalid'
      return
    }
    codeState.value = 'valid'
    if (codeExpiryTimer) clearTimeout(codeExpiryTimer)
    const remainingMs = (res.data.valid_until_ms || 0) - (res.data.server_now_ms || 0)
    if (remainingMs > 0) {
      codeExpiryTimer = setTimeout(() => {
        codeState.value = 'invalid'
      }, remainingMs)
    }
  } catch {
    // Network hiccup: let the server decide on submit.
    codeState.value = 'valid'
  }
}

const canCheckIn = computed(() => checkinEnabled.value && codeState.value === 'valid')

const scanNotice = computed(() => {
  if (codeState.value === 'invalid') return 'QR sudah kedaluwarsa. Scan ulang QR Absen di lokasi.'
  if (codeState.value === 'checking') return 'Memeriksa QR Absen...'
  return 'Scan QR Absen di lokasi acara untuk absen.'
})

// --- Returning phone (already holds a pass) -----------------------------------
const myPass = computed(() => participantStore.pass)
const myActiveSessionDone = computed(() => {
  if (!myPass.value) return false
  return activeSession.value === 'NIGHT' ? myPass.value.night_checked_in : myPass.value.morning_checked_in
})
const successMsg = ref('')

async function checkInMyPass() {
  submitting.value = true
  errMsg.value = ''
  successMsg.value = ''
  try {
    const res = await participantStore.checkInWithToken(checkinCode.value)
    successMsg.value = res.message
    showReturningCheckInModal.value = false
    setTimeout(() => router.push('/'), 900)
  } catch (e: any) {
    errMsg.value = e.message || 'Gagal mencatat presensi'
  } finally {
    submitting.value = false
  }
}

// Auto-open the name picker (or returning-pass confirmation) right after
// scanning a valid attendance QR (/checkin?k=<code>). When visiting without a
// QR code, keep the 3D building unobstructed on mobile.
watch(
  [canCheckIn, passReady, myPass, myActiveSessionDone, checkinCode],
  ([valid, ready, pass, done, code]) => {
    if (!valid || !ready || !code || autoOpenedForCode.value === code) return
    autoOpenedForCode.value = code
    if (!pass) {
      showPicker.value = true
    } else if (!done) {
      showReturningCheckInModal.value = true
    }
  },
  { immediate: true }
)

watch(
  () => route.query.k,
  (nextK) => {
    const clean = String(nextK || '').trim()
    if (clean !== checkinCode.value) {
      checkinCode.value = clean
      autoOpenedForCode.value = ''
      verifyCheckinCode()
    }
  }
)

const BOUND_NAME_MSG = 'Nama ini sudah terdaftar di HP lain. Jika ini nama Anda, hubungi LO untuk pindah perangkat.'

function isNameLocked(p: ParticipantLookupItem) {
  return Boolean(p.device_bound)
}

const filteredList = computed(() => {
  const activeOnly = list.value.filter((p) => p.participant_type?.toUpperCase() !== 'PENDAMPING')
  const q = search.value.trim().toLowerCase()
  if (!q) return activeOnly
  return activeOnly.filter(
    (p) => p.full_name.toLowerCase().includes(q) || p.division.toLowerCase().includes(q)
  )
})

async function loadData() {
  loadingList.value = true
  try {
    await eventStore.fetchEventInfo()
    list.value = await participantStore.lookup('')
    apiRequest<PublicVenue3DPayload>('/api/public/venue-3d')
      .then((res) => {
        venueData.value = res.data
      })
      .catch(() => {})
  } catch (e: any) {
    errMsg.value = e.message || 'Gagal memuat daftar peserta'
  } finally {
    loadingList.value = false
  }
}

function selectParticipant(p: ParticipantLookupItem) {
  if (!canCheckIn.value) return
  errMsg.value = ''
  if (isNameLocked(p)) {
    errMsg.value = BOUND_NAME_MSG
    return
  }
  selectedPerson.value = p
}

async function confirmCheckIn() {
  if (!selectedPerson.value) return
  submitting.value = true
  errMsg.value = ''
  try {
    await participantStore.selfCheckIn(selectedPerson.value.id, checkinCode.value)
    selectedPerson.value = null
    showPicker.value = false
    router.push('/')
  } catch (e: any) {
    errMsg.value = e.message || 'Gagal mencatat presensi'
    selectedPerson.value = null
    if (e?.status === 403) verifyCheckinCode()
    loadData()
  } finally {
    submitting.value = false
  }
}

onMounted(() => {
  loadData()
  verifyCheckinCode()
  if (participantStore.token && !participantStore.pass) {
    participantStore
      .refreshPass()
      .catch(() => {})
      .finally(() => {
        passReady.value = true
      })
  } else {
    passReady.value = true
  }
  eventStore.connectSSE({
    onSettingsUpdated: loadData,
    onAttendanceUpdated: loadData,
  })
})

onUnmounted(() => {
  if (codeExpiryTimer) clearTimeout(codeExpiryTimer)
})
</script>

<template>
  <div
    class="relative min-h-[100dvh] w-full overflow-hidden transition-colors duration-300"
    :class="isDark ? 'text-slate-100 kestrel-sky-bg' : 'text-[#2B0942] kestrel-sky-light'"
  >
    <!-- FULL-SCREEN INTERACTIVE 12-FLOOR 3D ASTON JAMBI HOTEL + DENAH (Lazy-loaded, skipped in Mode Ringan!) -->
    <KestrelWorld3D
      v-if="!isLiteMode"
      :mode="worldMode"
      :floor="worldFloor"
      :venue-data="venueData"
      :room-revealed="Boolean(venueData?.room_revealed)"
      :room-door-open="true"
      :selected-pin-id="selectedPinId"
      :auto-rotate="worldMode === 'gedung' && !showPicker"
      :hide-pins="showPicker"
      :theme="theme"
      @select-floor="openFloorDenah"
      @select-pin="(id) => (selectedPinId = id)"
    />

    <!-- LIGHTWEIGHT 2D FALLBACK BACKDROP (Zero WebGL for older/budget phones) -->
    <div
      v-else
      class="fixed inset-0 flex flex-col items-center justify-center px-6 pb-40 pt-20 text-center select-none pointer-events-none"
    >
      <div
        class="pointer-events-auto max-w-sm w-full rounded-3xl p-5 border space-y-2.5 shadow-lg"
        :class="
          isDark
            ? 'bg-[#121622]/90 border-white/10 text-zinc-200'
            : 'bg-white/90 border-[#DCDFF2] text-[#2B0942]'
        "
      >
        <div
          class="w-11 h-11 mx-auto rounded-2xl flex items-center justify-center"
          :class="isDark ? 'bg-[#911CCB]/25 text-[#FFCB80]' : 'bg-[#F3E8FF] text-[#661190]'"
        >
          <PhBuildings :size="24" weight="duotone" />
        </div>
        <div class="text-[10px] font-extrabold uppercase tracking-[0.18em]" :class="isDark ? 'text-[#FFCB80]' : 'text-[#911CCB]'">
          Mode Ringan · Cepat di Semua HP
        </div>
        <div class="text-base font-extrabold">
          {{ eventStore.info?.event_title || 'Annual Meeting Elok 2027' }}
        </div>
        <p class="text-xs leading-relaxed" :class="isDark ? 'text-zinc-400' : 'text-[#6B5B7B]'">
          {{ eventStore.info?.venue_name || 'ASTON Hotel Jambi' }} · Grafis 3D dinonaktifkan sementara agar proses presensi lebih ringan.
        </p>
        <button
          type="button"
          class="mt-1 px-3.5 py-1.5 rounded-full text-[11px] font-extrabold inline-flex items-center gap-1.5 transition-colors"
          :class="
            isDark
              ? 'bg-white/10 hover:bg-white/20 text-[#FFCB80]'
              : 'bg-[#F3E8FF] hover:bg-[#E9D5FF] text-[#661190]'
          "
          @click="toggleLiteMode"
        >
          <PhCube :size="14" weight="duotone" /> Tampilkan Gedung 3D
        </button>
      </div>
    </div>

    <!-- RIGHT-EDGE VERTICAL DENAH / FLOOR SWITCHER -->
    <aside
      v-if="!showPicker && !isLiteMode"
      class="fixed right-3 sm:right-4 top-1/2 -translate-y-1/2 z-20 rounded-2xl p-1 flex flex-col gap-1 shadow-2xl"
      :class="isDark ? 'kestrel-glass' : 'kestrel-glass-light'"
    >
      <button
        type="button"
        title="Tampilan Gedung 3D"
        class="px-2 py-1.5 rounded-xl text-[10px] font-extrabold tracking-wide transition-all"
        :class="
          worldMode === 'gedung'
            ? isDark
              ? 'bg-white text-[#0A0D14] shadow-md'
              : 'elok-purple-grad text-white shadow-sm'
            : isDark
              ? 'text-zinc-300 hover:text-white hover:bg-white/10'
              : 'text-[#6B5B7B] hover:text-[#2B0942] hover:bg-[#F4F2FA]'
        "
        @click="backToBuilding"
      >
        Gedung
      </button>
      <button
        v-for="fb in FLOOR_BUTTONS"
        :key="fb.floor"
        type="button"
        :title="fb.title"
        class="px-2 py-1.5 rounded-xl text-[10px] font-extrabold tracking-wide transition-all"
        :class="
          worldMode !== 'gedung' && worldFloor === fb.floor
            ? isDark
              ? 'bg-white text-[#0A0D14] shadow-md'
              : 'elok-purple-grad text-white shadow-sm'
            : isDark
              ? 'text-zinc-300 hover:text-white hover:bg-white/10'
              : 'text-[#6B5B7B] hover:text-[#2B0942] hover:bg-[#F4F2FA]'
        "
        @click="openFloorDenah(fb.floor)"
      >
        {{ fb.label }}
      </button>
    </aside>

    <!-- TOP KESTREL HUD BAR -->
    <header class="fixed top-0 inset-x-0 z-20 p-3.5 sm:p-5 flex items-center justify-between gap-2 pointer-events-none">
      <div class="flex items-center gap-2.5 sm:gap-3 pointer-events-auto min-w-0">
        <div class="shrink-0">
          <div
            class="text-xs font-black tracking-[0.22em] leading-tight"
            :class="isDark ? 'text-white' : 'text-[#2B0942]'"
          >
            ELOK
          </div>
          <div
            class="text-[11px] font-semibold tracking-[0.22em] leading-tight"
            :class="isDark ? 'text-zinc-400' : 'text-[#6B5B7B]'"
          >
            2027
          </div>
        </div>
        <span
          class="inline-flex items-center gap-1.5 px-2.5 sm:px-3 py-1 rounded-full text-[10px] font-extrabold tracking-wider uppercase truncate"
          :class="isDark ? 'kestrel-glass text-[#FFCB80]' : 'kestrel-glass-light text-[#661190] shadow-xs'"
        >
          <PhSparkle :size="12" weight="duotone" class="shrink-0" />
          <span class="truncate">{{ activeSessionLabel }}</span>
        </span>
      </div>

      <div class="flex items-center gap-1.5 sm:gap-2 pointer-events-auto shrink-0">
        <button
          type="button"
          :title="isLiteMode ? 'Aktifkan Denah 3D' : 'Aktifkan Mode Ringan (hemat RAM/baterai)'"
          class="px-2.5 py-1.5 rounded-full text-[11px] font-extrabold flex items-center gap-1 transition-all"
          :class="
            isLiteMode
              ? isDark
                ? 'bg-emerald-500/20 border border-emerald-400/50 text-emerald-200'
                : 'bg-emerald-100 border border-emerald-300 text-emerald-800'
              : isDark
                ? 'kestrel-glass text-zinc-100 hover:border-[#FFCB80]/60'
                : 'kestrel-glass-light text-[#661190] hover:border-[#661190]/40 shadow-xs'
          "
          @click="toggleLiteMode"
        >
          <PhLightning v-if="isLiteMode" :size="14" weight="duotone" />
          <PhCube v-else :size="14" weight="duotone" />
          <span>{{ isLiteMode ? 'Ringan' : '3D' }}</span>
        </button>

        <button
          type="button"
          :title="isDark ? 'Ganti ke Tema Terang' : 'Ganti ke Tema Gelap'"
          class="p-2 sm:px-3 sm:py-1.5 rounded-full text-xs font-bold flex items-center gap-1.5 transition-all"
          :class="
            isDark
              ? 'kestrel-glass text-zinc-100 hover:border-[#FFCB80]/60'
              : 'kestrel-glass-light text-[#2B0942] hover:border-[#661190]/40 shadow-xs'
          "
          @click="toggleTheme"
        >
          <PhSun v-if="isDark" :size="15" weight="duotone" class="text-[#FFCB80]" />
          <PhMoon v-else :size="15" weight="duotone" class="text-[#661190]" />
          <span class="hidden sm:inline">{{ isDark ? 'Terang' : 'Gelap' }}</span>
        </button>

        <RouterLink
          to="/admin/login"
          class="px-3 sm:px-3.5 py-1.5 rounded-full text-xs font-bold flex items-center gap-1.5 transition-all"
          :class="
            isDark
              ? 'kestrel-glass text-white hover:border-[#FFCB80]/60'
              : 'kestrel-glass-light text-[#2B0942] hover:border-[#661190]/40 shadow-xs'
          "
        >
          <PhShieldCheck
            :size="15"
            weight="duotone"
            :class="isDark ? 'text-[#FFCB80]' : 'text-[#661190]'"
          />
          Panitia
        </RouterLink>
      </div>
    </header>

    <!-- COMPACT BOTTOM LAUNCHER / DENAH INFO BAR -->
    <Transition name="elok-reveal">
      <section
        v-if="!showPicker"
        class="fixed inset-x-3 bottom-4 sm:inset-x-auto sm:left-6 sm:bottom-7 sm:w-[440px] z-20 space-y-2 pointer-events-none"
      >
        <div class="flex flex-wrap items-center gap-1.5 pointer-events-auto">
          <button
            v-if="worldMode !== 'gedung'"
            type="button"
            class="inline-flex items-center gap-1 px-3 py-1 rounded-full text-[10px] font-extrabold tracking-wider uppercase shadow-lg transition-all"
            :class="isDark ? 'bg-white text-[#0A0D14] hover:bg-[#FFCB80]' : 'elok-purple-grad text-white'"
            @click="backToBuilding"
          >
            <PhArrowLeft :size="12" weight="bold" /> Gedung
          </button>

          <template v-if="worldMode === 'kamar'">
            <button
              type="button"
              class="px-3 py-1 rounded-full text-[10px] font-extrabold tracking-wider uppercase transition-all"
              :class="
                worldFloor === 5
                  ? 'bg-pink-500 text-white shadow-md'
                  : isDark
                    ? 'kestrel-glass text-zinc-200'
                    : 'kestrel-glass-light text-[#2B0942]'
              "
              @click="openFloorDenah(5)"
            >
              Putri (Perempuan)
            </button>
            <button
              type="button"
              class="px-3 py-1 rounded-full text-[10px] font-extrabold tracking-wider uppercase transition-all"
              :class="
                worldFloor === 4
                  ? 'bg-sky-500 text-white shadow-md'
                  : isDark
                    ? 'kestrel-glass text-zinc-200'
                    : 'kestrel-glass-light text-[#2B0942]'
              "
              @click="openFloorDenah(4)"
            >
              Putra (Laki-Laki)
            </button>
          </template>

          <div
            v-else
            class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-full text-[10px] font-bold tracking-[0.12em] uppercase"
            :class="isDark ? 'kestrel-glass-soft text-zinc-300' : 'kestrel-glass-soft-light text-[#2B0942]'"
          >
            <PhHandSwipeLeft
              :size="13"
              weight="duotone"
              :class="isDark ? 'text-[#FFCB80]' : 'text-[#661190]'"
            />
            {{ worldMode === 'gedung' ? 'Ketuk gedung atau pin untuk buka denah' : 'Geser layar untuk putar denah 3D' }}
          </div>
        </div>

        <div
          class="pointer-events-auto rounded-3xl p-3.5 sm:p-4 shadow-2xl flex items-center justify-between gap-3"
          :class="isDark ? 'kestrel-glass' : 'kestrel-glass-light'"
        >
          <div class="min-w-0">
            <div
              class="text-[10px] font-extrabold tracking-[0.14em] uppercase truncate"
              :class="isDark ? 'text-[#FFCB80]' : 'text-[#911CCB]'"
            >
              {{ activeDenahMeta.kicker }}
            </div>
            <h1
              class="text-sm sm:text-base font-extrabold truncate mt-0.5"
              :class="isDark ? 'text-white' : 'text-[#2B0942]'"
            >
              {{ activeDenahMeta.title }}
            </h1>
            <p
              class="text-[11px] truncate mt-0.5"
              :class="isDark ? 'text-zinc-400' : 'text-[#6B5B7B]'"
            >
              {{ activeDenahMeta.sub }}
            </p>
          </div>

          <span
            v-if="!checkinEnabled"
            class="px-3 py-2 rounded-full text-[11px] font-bold flex items-center gap-1 shrink-0"
            :class="isDark ? 'bg-white/10 text-zinc-300' : 'bg-[#EDEAF5] text-[#6B5B7B]'"
          >
            <PhLockKey :size="14" weight="duotone" />
            Ditutup
          </span>
          <button
            v-else-if="myPass && myActiveSessionDone"
            type="button"
            class="px-4 py-2.5 rounded-full text-xs font-extrabold tracking-wide shadow-lg flex items-center gap-1.5 shrink-0 active:scale-95 transition-all"
            :class="isDark ? 'bg-emerald-400 text-[#0A0D14]' : 'bg-emerald-600 text-white'"
            @click="router.push('/')"
          >
            <PhCheckCircle :size="16" weight="bold" />
            Sudah Hadir
          </button>
          <button
            v-else-if="myPass && canCheckIn"
            type="button"
            :disabled="submitting"
            class="px-4 py-2.5 rounded-full text-xs font-extrabold tracking-wide shadow-lg flex items-center gap-1.5 shrink-0 active:scale-95 transition-all disabled:opacity-60"
            :class="
              isDark
                ? 'bg-white text-[#0A0D14] hover:bg-[#FFCB80]'
                : 'elok-purple-grad text-white hover:brightness-105'
            "
            @click="checkInMyPass"
          >
            <PhCheckCircle :size="16" weight="bold" />
            {{ submitting ? 'Menyimpan...' : 'Absen Sekarang' }}
          </button>
          <button
            v-else-if="myPass"
            type="button"
            class="px-4 py-2.5 rounded-full text-xs font-extrabold tracking-wide shadow-lg flex items-center gap-1.5 shrink-0 active:scale-95 transition-all"
            :class="isDark ? 'kestrel-glass text-white' : 'kestrel-glass-light text-[#2B0942]'"
            @click="router.push('/')"
          >
            <PhIdentificationCard :size="16" weight="bold" />
            Kartu Saya
          </button>
          <button
            v-else-if="canCheckIn"
            type="button"
            class="px-4 py-2.5 rounded-full text-xs font-extrabold tracking-wide shadow-lg flex items-center gap-1.5 shrink-0 active:scale-95 transition-all"
            :class="
              isDark
                ? 'bg-white text-[#0A0D14] hover:bg-[#FFCB80]'
                : 'elok-purple-grad text-white hover:brightness-105'
            "
            @click="showPicker = true"
          >
            <PhUserList :size="16" weight="bold" />
            Pilih Nama
          </button>
          <span
            v-else
            class="px-3 py-2 rounded-full text-[11px] font-bold flex items-center gap-1 shrink-0"
            :class="isDark ? 'bg-white/10 text-zinc-300' : 'bg-[#EDEAF5] text-[#6B5B7B]'"
          >
            <PhQrCode :size="14" weight="duotone" />
            Scan QR
          </span>
        </div>

        <!-- Attendance status: who this phone is / whether the scanned QR is valid -->
        <div
          v-if="checkinEnabled && (myPass || !canCheckIn || errMsg || successMsg)"
          class="pointer-events-auto rounded-2xl px-3.5 py-2.5 text-[11px] font-semibold leading-relaxed shadow-xl"
          :class="
            errMsg
              ? isDark
                ? 'bg-rose-500/25 border border-rose-400/40 text-rose-100'
                : 'bg-rose-50 border border-rose-200 text-rose-700'
              : successMsg
                ? isDark
                  ? 'bg-emerald-500/25 border border-emerald-400/40 text-emerald-100'
                  : 'bg-emerald-50 border border-emerald-200 text-emerald-700'
                : isDark
                  ? 'kestrel-glass text-zinc-200'
                  : 'kestrel-glass-light text-[#2B0942]'
          "
        >
          <template v-if="errMsg">{{ errMsg }}</template>
          <template v-else-if="successMsg">{{ successMsg }}</template>
          <template v-else-if="myPass">
            HP ini terdaftar atas nama <strong>{{ myPass.full_name }}</strong>.
            <span v-if="myActiveSessionDone">Kehadiran {{ activeSessionLabel }} sudah tercatat.</span>
            <span v-else-if="canCheckIn">Ketuk <strong>Absen Sekarang</strong> untuk {{ activeSessionLabel }}.</span>
            <span v-else>{{ scanNotice }}</span>
          </template>
          <template v-else>
            <PhQrCode :size="13" weight="duotone" class="inline -mt-0.5 mr-1" />{{ scanNotice }}
          </template>
        </div>
      </section>
    </Transition>

    <!-- CLICK-TO-OPEN GLASS PARTICIPANT SELECTOR -->
    <Transition name="elok-modal">
      <div
        v-if="showPicker"
        class="fixed inset-0 z-30 bg-black/40 backdrop-blur-[2px] flex items-end md:items-stretch md:justify-end p-3 sm:p-5"
        @click.self="showPicker = false"
      >
        <aside
          class="w-full h-[76dvh] md:h-auto md:w-[420px] md:mt-14 rounded-3xl p-4 flex flex-col gap-3 shadow-2xl"
          :class="isDark ? 'kestrel-glass' : 'kestrel-glass-light'"
        >
          <div class="flex items-start justify-between gap-2 shrink-0">
            <div>
              <div
                class="text-[10px] font-extrabold tracking-[0.15em] uppercase"
                :class="isDark ? 'text-[#FFCB80]' : 'text-[#911CCB]'"
              >
                Presensi Peserta
              </div>
              <h2 class="text-sm sm:text-base font-extrabold">
                {{ canCheckIn ? 'Pilih Nama Anda' : checkinEnabled ? 'Scan QR Absen' : 'Presensi Ditutup' }}
              </h2>
            </div>
            <div class="flex items-center gap-2">
              <span class="text-[11px] font-semibold" :class="isDark ? 'text-zinc-400' : 'text-[#6B5B7B]'">
                {{ filteredList.length }} nama
              </span>
              <button
                type="button"
                title="Tutup daftar & lihat gedung 3D"
                class="w-7 h-7 rounded-full flex items-center justify-center transition-colors"
                :class="
                  isDark
                    ? 'bg-white/10 hover:bg-white hover:text-[#0A0D14] text-zinc-200'
                    : 'bg-[#F4F2FA] hover:bg-[#661190] hover:text-white text-[#6B5B7B]'
                "
                @click="showPicker = false"
              >
                <PhX :size="14" weight="bold" />
              </button>
            </div>
          </div>

          <!-- Search Input -->
          <div v-if="canCheckIn" class="relative shrink-0">
            <PhMagnifyingGlass
              :size="17"
              weight="duotone"
              class="absolute left-3.5 top-1/2 -translate-y-1/2"
              :class="isDark ? 'text-[#FFCB80]' : 'text-[#911CCB]'"
            />
            <input
              v-model="search"
              type="text"
              placeholder="Cari nama atau divisi..."
              class="w-full pl-10 pr-4 py-2.5 rounded-2xl border text-sm focus:outline-none"
              :class="
                isDark
                  ? 'bg-white/7 border-white/15 text-white placeholder-zinc-400 focus:border-[#FFCB80]'
                  : 'bg-white border-[#DCDFF2] text-[#2B0942] placeholder-[#6B5B7B] focus:border-[#911CCB]'
              "
            />
          </div>

          <div
            v-if="errMsg"
            class="p-2.5 rounded-xl text-xs font-semibold shrink-0"
            :class="isDark ? 'bg-rose-500/20 border border-rose-400/40 text-rose-200' : 'bg-rose-50 border border-rose-200 text-rose-700'"
          >
            {{ errMsg }}
          </div>

          <!-- Closed Check-in / QR Expired Notice -->
          <div
            v-if="!canCheckIn"
            class="flex-1 flex flex-col items-center justify-center text-center p-5 space-y-2"
          >
            <div
              class="w-12 h-12 rounded-2xl flex items-center justify-center"
              :class="isDark ? 'bg-white/8 text-[#FFCB80]' : 'bg-[#F3E8FF] text-[#661190]'"
            >
              <PhLockKey :size="24" weight="duotone" />
            </div>
            <div class="text-sm font-extrabold">{{ checkinEnabled ? 'QR Absen Diperlukan' : 'Presensi Sedang Ditutup' }}</div>
            <p class="text-xs" :class="isDark ? 'text-zinc-400' : 'text-[#6B5B7B]'">
              {{ checkinEnabled ? scanNotice : 'Silakan hubungi LO di meja registrasi.' }}
            </p>
          </div>

          <!-- Scrollable Participant List -->
          <div v-else class="flex-1 overflow-y-auto no-scrollbar space-y-2 pr-0.5">
            <template v-if="loadingList">
              <div
                v-for="n in 6"
                :key="n"
                class="p-3 rounded-2xl border space-y-2 animate-pulse"
                :class="isDark ? 'bg-white/5 border-white/10' : 'bg-white/70 border-[#DCDFF2]'"
              >
                <div class="h-3.5 w-2/3 rounded-full" :class="isDark ? 'bg-white/15' : 'bg-[#ECE8F6]'"></div>
                <div class="h-2.5 w-1/2 rounded-full" :class="isDark ? 'bg-white/10' : 'bg-[#F4F2FA]'"></div>
              </div>
            </template>

            <template v-else>
              <button
                v-for="p in filteredList"
                :key="p.id"
                type="button"
                :aria-disabled="isNameLocked(p)"
                class="w-full text-left px-3.5 py-2.5 rounded-2xl border transition-all flex items-center justify-between gap-2.5"
                :class="
                  isNameLocked(p)
                    ? isDark
                      ? 'bg-white/4 border-white/8 opacity-55 cursor-not-allowed'
                      : 'bg-white/50 border-[#DCDFF2] opacity-60 cursor-not-allowed'
                    : isDark
                      ? 'bg-white/7 border-white/12 hover:bg-white/14 hover:border-[#FFCB80]/60 active:scale-[0.99]'
                      : 'bg-white/90 border-[#DCDFF2] hover:border-[#911CCB] active:scale-[0.99]'
                "
                @click="selectParticipant(p)"
              >
                <div class="min-w-0">
                  <div class="font-bold text-xs sm:text-sm truncate">{{ p.full_name }}</div>
                  <div class="text-[11px] truncate mt-0.5" :class="isDark ? 'text-zinc-400' : 'text-[#6B5B7B]'">
                    {{ p.division }} <span v-if="p.role_title">· {{ p.role_title }}</span>
                  </div>
                </div>
                <div class="flex items-center gap-1.5 shrink-0">
                  <span
                    v-if="p.morning_checked_in"
                    class="px-2 py-0.5 rounded-full text-[10px] font-bold flex items-center gap-1"
                    :class="isDark ? 'bg-emerald-500/20 text-emerald-300' : 'bg-emerald-50 text-emerald-700'"
                  >
                    <PhCheckCircle :size="12" weight="duotone" /> Pagi
                  </span>
                  <span
                    v-if="p.night_checked_in"
                    class="px-2 py-0.5 rounded-full text-[10px] font-bold flex items-center gap-1"
                    :class="isDark ? 'bg-[#911CCB]/35 text-purple-200' : 'bg-[#F3E8FF] text-[#661190]'"
                  >
                    <PhCheckCircle :size="12" weight="duotone" /> Malam
                  </span>
                  <span
                    v-if="isNameLocked(p)"
                    class="px-2 py-0.5 rounded-full text-[10px] font-bold flex items-center gap-1"
                    :class="isDark ? 'bg-white/10 text-zinc-400' : 'bg-[#EDEAF5] text-[#6B5B7B]'"
                  >
                    <PhLockKey :size="11" weight="duotone" /> Terdaftar
                  </span>
                  <PhArrowRight
                    v-else
                    :size="15"
                    weight="bold"
                    :class="isDark ? 'text-[#FFCB80]' : 'text-[#911CCB]'"
                  />
                </div>
              </button>
            </template>
          </div>
        </aside>
      </div>
    </Transition>

    <!-- CONFIRMATION MODAL -->
    <Transition name="elok-modal">
      <div
        v-if="selectedPerson"
        class="fixed inset-0 z-50 bg-black/55 backdrop-blur-xs flex items-end sm:items-center justify-center p-4"
      >
        <div
          class="w-full max-w-sm rounded-3xl p-5 space-y-4 shadow-2xl"
          :class="isDark ? 'kestrel-glass text-white' : 'kestrel-glass-light text-[#2B0942]'"
        >
          <div class="flex items-start justify-between gap-2">
            <div>
              <div
                class="text-[10px] font-extrabold uppercase tracking-[0.15em]"
                :class="isDark ? 'text-[#FFCB80]' : 'text-[#911CCB]'"
              >
                Konfirmasi
              </div>
              <h2 class="text-lg font-extrabold mt-0.5">{{ selectedPerson.full_name }}</h2>
              <p class="text-xs" :class="isDark ? 'text-zinc-400' : 'text-[#6B5B7B]'">
                {{ selectedPerson.division }} · {{ selectedPerson.role_title || selectedPerson.participant_type }}
              </p>
            </div>
            <button
              type="button"
              class="p-1.5 rounded-full transition-colors"
              :class="
                isDark
                  ? 'bg-white/10 hover:bg-white hover:text-[#0A0D14] text-zinc-300'
                  : 'bg-[#F4F2FA] hover:bg-[#661190] hover:text-white text-[#6B5B7B]'
              "
              @click="selectedPerson = null"
            >
              <PhX :size="16" weight="bold" />
            </button>
          </div>

          <p
            class="text-xs p-3 rounded-2xl leading-relaxed"
            :class="isDark ? 'text-zinc-300 bg-white/6 border border-white/10' : 'text-[#2B0942] bg-[#F4F2FA]'"
          >
            Catat kehadiran
            <strong :class="isDark ? 'text-[#FFCB80]' : 'text-[#661190]'">{{ activeSessionLabel }}</strong>
            dan buka dunia 3D Elok 2027?
          </p>

          <div class="flex gap-2.5">
            <button
              type="button"
              class="flex-1 py-2.5 rounded-full border text-xs font-bold"
              :class="isDark ? 'border-white/15 text-zinc-300 hover:text-white' : 'border-[#DCDFF2] text-[#6B5B7B]'"
              @click="selectedPerson = null"
            >
              Batal
            </button>
            <button
              type="button"
              :disabled="submitting"
              class="flex-2 py-2.5 px-4 rounded-full text-xs font-extrabold shadow-lg disabled:opacity-60 transition-colors"
              :class="
                isDark
                  ? 'bg-white text-[#0A0D14] hover:bg-[#FFCB80]'
                  : 'elok-purple-grad text-white hover:brightness-105'
              "
              @click="confirmCheckIn"
            >
              {{ submitting ? 'Menyimpan...' : 'Masuk 3D & Absen' }}
            </button>
          </div>
        </div>
      </div>
    </Transition>

    <!-- RETURNING PHONE QR CHECK-IN MODAL (Sesi Berikutnya) -->
    <Transition name="elok-modal">
      <div
        v-if="showReturningCheckInModal && myPass && canCheckIn && !myActiveSessionDone"
        class="fixed inset-0 z-50 bg-black/55 backdrop-blur-xs flex items-end sm:items-center justify-center p-4"
        @click.self="showReturningCheckInModal = false"
      >
        <div
          class="w-full max-w-sm rounded-3xl p-5 space-y-4 shadow-2xl"
          :class="isDark ? 'kestrel-glass text-white' : 'kestrel-glass-light text-[#2B0942]'"
        >
          <div class="flex items-start justify-between gap-2">
            <div>
              <div
                class="text-[10px] font-extrabold uppercase tracking-[0.15em]"
                :class="isDark ? 'text-[#FFCB80]' : 'text-[#911CCB]'"
              >
                Presensi QR Terdeteksi
              </div>
              <h2 class="text-lg font-extrabold mt-0.5">{{ myPass.full_name }}</h2>
              <p class="text-xs" :class="isDark ? 'text-zinc-400' : 'text-[#6B5B7B]'">
                {{ myPass.division }} · HP ini sudah terkunci atas nama Anda
              </p>
            </div>
            <button
              type="button"
              class="p-1.5 rounded-full transition-colors"
              :class="
                isDark
                  ? 'bg-white/10 hover:bg-white hover:text-[#0A0D14] text-zinc-300'
                  : 'bg-[#F4F2FA] hover:bg-[#661190] hover:text-white text-[#6B5B7B]'
              "
              @click="showReturningCheckInModal = false"
            >
              <PhX :size="16" weight="bold" />
            </button>
          </div>

          <p
            class="text-xs p-3 rounded-2xl leading-relaxed"
            :class="isDark ? 'text-zinc-300 bg-white/6 border border-white/10' : 'text-[#2B0942] bg-[#F4F2FA]'"
          >
            Catat kehadiran untuk
            <strong :class="isDark ? 'text-[#FFCB80]' : 'text-[#661190]'">{{ activeSessionLabel }}</strong>
            sekarang?
          </p>

          <div class="flex gap-2.5">
            <button
              type="button"
              class="flex-1 py-2.5 rounded-full border text-xs font-bold"
              :class="isDark ? 'border-white/15 text-zinc-300 hover:text-white' : 'border-[#DCDFF2] text-[#6B5B7B]'"
              @click="showReturningCheckInModal = false"
            >
              Nanti
            </button>
            <button
              type="button"
              :disabled="submitting"
              class="flex-2 py-2.5 px-4 rounded-full text-xs font-extrabold shadow-lg disabled:opacity-60 transition-colors"
              :class="
                isDark
                  ? 'bg-white text-[#0A0D14] hover:bg-[#FFCB80]'
                  : 'elok-purple-grad text-white hover:brightness-105'
              "
              @click="checkInMyPass"
            >
              {{ submitting ? 'Menyimpan...' : 'Absen Sekarang' }}
            </button>
          </div>
        </div>
      </div>
    </Transition>
  </div>
</template>
