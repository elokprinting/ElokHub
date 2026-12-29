<script setup lang="ts">
import { ref, computed, watch, defineAsyncComponent, onMounted } from 'vue'
import { useRouter, useRoute, RouterLink } from 'vue-router'
import { apiRequest } from '../../api/client'
import { useParticipantStore } from '../../stores/participant'
import { useEventStore } from '../../stores/event'
import { useTheme, useLiteMode } from '../../composables/useTheme'
import { confirmAction } from '../../composables/useConfirmDialog'
import type { KestrelMode, KitOutfitKey } from '../../components/KestrelWorld3D.vue'
const KestrelWorld3D = defineAsyncComponent(() => import('../../components/KestrelWorld3D.vue'))
const AVATAR_PIN_ID = 'BLD_ME'
import type { PublicVenue3DPayload, VenueKitItem, VenueKitPart } from '../../types/elok'
import {
  PhCheckCircle,
  PhMegaphone,
  PhArmchair,
  PhLockKey,
  PhKey,
  PhBed,
  PhUsersThree,
  PhClock,
  PhBagSimple,
  PhMusicNotes,
  PhSwap,
  PhShieldCheck,
  PhSparkle,
  PhWifiSlash,
  PhArrowClockwise,
  PhArrowLeft,
  PhX,
  PhHandWaving,
  PhDoorOpen,
  PhStar,
  PhCaretDown,
  PhCaretUp,
  PhSun,
  PhMoon,
  PhQrCode,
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

const worldRef = ref<any>(null)
const mode = ref<KestrelMode>('gedung')
const floor = ref<number>(2)
const compassYaw = ref(0)

const venueData = ref<PublicVenue3DPayload | null>(null)
const selectedPinId = ref<string>('')
const drawerOpen = ref(false)
const passCardOpen = ref(typeof window !== 'undefined' ? window.innerWidth >= 768 : true)
const roomDoorOpen = ref(true)

const kitOutfit = ref<KitOutfitKey>('pagi')
const kitHighlight = ref<VenueKitPart | ''>('')
const waveTrigger = ref(0)
const checkedMap = ref<Record<string, boolean>>({})

const showYelYel = ref(false)
const hideAnnouncement = ref(false)
const lastAnnouncementText = ref('')
const actionErr = ref('')
const loadErr = ref('')
const loadingPass = ref(false)
const drawerImgBroken = ref(false)

const pass = computed(() => participantStore.pass)
const activeRundown = computed(() => eventStore.activeRundownItem)
const activeSpace = computed(() => venueData.value?.active_space || null)

const roomRevealed = computed(() =>
  Boolean(pass.value?.room_revealed || venueData.value?.room_revealed)
)

const compassDeg = computed(() => Math.round((compassYaw.value * 180) / Math.PI))

const MODE_TABS: { key: KestrelMode; label: string }[] = [
  { key: 'gedung', label: 'Gedung' },
  { key: 'ballroom', label: 'Ballroom' },
  { key: 'makan', label: 'Makan' },
  { key: 'kamar', label: 'Kamar' },
  { key: 'parkir', label: 'Parkir' },
  { key: 'kit', label: 'Kit' },
]

const PASS_FLOOR_BUTTONS: { floor: number; label: string; title: string }[] = [
  { floor: 12, label: 'L12', title: 'Sky Lounge' },
  { floor: 5, label: 'Putri', title: 'Lantai Kamar Perempuan' },
  { floor: 4, label: 'Putra', title: 'Lantai Kamar Laki-Laki' },
  { floor: 2, label: 'L2', title: 'Ballroom Meeting' },
  { floor: 1, label: 'L1', title: 'Ruang Makan' },
  { floor: 0, label: 'B1', title: 'Parkiran Bawah Tanah' },
]

const OUTFIT_KEYS: KitOutfitKey[] = ['pagi', 'malam', 'minggu']

const OUTFIT_LABELS: Record<KitOutfitKey, string> = {
  pagi: 'Elok Corp · Pagi–Sore',
  malam: 'Jersey Baseball · Malam',
  minggu: 'Kasual Santai · Minggu',
}

const avatarGender = computed<'L' | 'P'>(() => (pass.value?.gender === 'P' ? 'P' : 'L'))

const activeOutfitBullets = computed<string[]>(() => {
  const isP = avatarGender.value === 'P'
  if (kitOutfit.value === 'pagi') {
    return isP
      ? ['Kemeja Elok Corp navy', 'Jilbab menutup dada (krem)', 'Rok/rokcel panjang krem']
      : ['Kemeja Elok Corp navy', 'Lengan panjang', 'Celana panjang krem']
  }
  if (kitOutfit.value === 'malam') {
    return isP
      ? ['Jersey baseball Elok', 'Manset lengan putih', 'Jilbab menutup dada', 'Rok/rokcel panjang krem']
      : ['Jersey baseball Elok', 'Celana panjang krem']
  }
  return eventStore.info?.dresscode_sunday
    ? [eventStore.info.dresscode_sunday]
    : ['Pakaian kasual santai', 'Sepatu nyaman']
})

const activeOutfitNote = computed(() => {
  if (kitOutfit.value === 'pagi') return eventStore.info?.dresscode_day || ''
  if (kitOutfit.value === 'malam') return eventStore.info?.dresscode_night || ''
  return eventStore.info?.dresscode_sunday || ''
})

watch(
  () => eventStore.info?.dresscode_default_outfit,
  (def) => {
    if (def === 'pagi' || def === 'malam' || def === 'minggu') {
      kitOutfit.value = def
    }
  },
  { immediate: true }
)

const DEFAULT_KIT_ITEMS: VenueKitItem[] = [
  { id: 'corp_shirt', label: 'Kemeja Elok Corp & Jersey Malam', part: 'shirt' },
  { id: 'cream_pants', label: 'Bawahan Krem (Non-Jeans)', part: 'pants' },
  { id: 'id_lanyard', label: 'ID Card & Lanyard Peserta', part: 'lanyard' },
  { id: 'comfy_shoes', label: 'Sepatu Nyaman Minggu Pagi', part: 'shoes' },
  { id: 'personal', label: 'Alat Ibadah, Obat & Charger', part: 'bag' },
]

const kitItems = computed<VenueKitItem[]>(() => {
  const fromSpace = activeSpace.value?.kit_items
  return fromSpace && fromSpace.length > 0 ? fromSpace : DEFAULT_KIT_ITEMS
})

const kitCheckedCount = computed(
  () => kitItems.value.filter((it) => Boolean(checkedMap.value[it.id])).length
)

function normalizeLabel(s?: string | null) {
  return (s || '').trim().toLowerCase()
}

function floorForRoomNumber(roomNum?: string | null): number {
  const n = parseInt((roomNum || '').trim(), 10)
  if (!Number.isFinite(n) || n <= 8) return 5
  if (n <= 16) return 4
  return 3
}

const myBallroomPin = computed(() => {
  const pins = activeSpace.value?.pins || []
  const myTbl = normalizeLabel(pass.value?.table_label)
  if (!myTbl) return null
  return pins.find((p) => normalizeLabel(p.table_label) === myTbl) || null
})

const selectedBallroomPin = computed(() => {
  const pins = activeSpace.value?.pins || []
  if (!pins.length) return null
  if (selectedPinId.value) {
    const hit = pins.find((p) => p.id === selectedPinId.value)
    if (hit) return hit
  }
  return myBallroomPin.value || pins[0]
})

const selectedTableInfo = computed(() => {
  const pin = selectedBallroomPin.value
  const tables = venueData.value?.seating_tables || []
  if (pin?.table_label) {
    const hit = tables.find((t) => normalizeLabel(t.table_label) === normalizeLabel(pin.table_label))
    if (hit) return hit
  }
  if (pass.value?.table_label) {
    return (
      tables.find((t) => normalizeLabel(t.table_label) === normalizeLabel(pass.value?.table_label)) ||
      null
    )
  }
  return null
})

const selectedHotelRoom = computed(() => {
  const rooms = venueData.value?.hotel_rooms || []
  if (selectedPinId.value.startsWith('R')) {
    const rNum = selectedPinId.value.slice(1)
    const hit = rooms.find((r) => r.room_number === rNum)
    if (hit) return hit
  }
  if (pass.value?.room_number) {
    const mine = rooms.find((r) => r.room_number === pass.value?.room_number)
    if (mine) return mine
  }
  return rooms.find((r) => r.floor_num === floor.value) || rooms[0] || null
})

function loadChecklist() {
  try {
    const saved = localStorage.getItem('elokhub_starter_pack')
    if (saved) {
      checkedMap.value = JSON.parse(saved) as Record<string, boolean>
    }
  } catch {
    checkedMap.value = {}
  }
}

function toggleChecklist(item: VenueKitItem) {
  const next = !checkedMap.value[item.id]
  checkedMap.value = { ...checkedMap.value, [item.id]: next }
  kitHighlight.value = item.part
  try {
    localStorage.setItem('elokhub_starter_pack', JSON.stringify(checkedMap.value))
  } catch {
    // ignore storage quota errors
  }
}

async function fetchVenue3D() {
  try {
    const t = participantStore.token
    const q = t ? `?qr_token=${encodeURIComponent(t)}` : ''
    const res = await apiRequest<PublicVenue3DPayload>(`/api/public/venue-3d${q}`)
    venueData.value = res.data
    drawerImgBroken.value = false
  } catch {
    // non-fatal; procedural 3D scene still renders smoothly
  }
}

function setMode(nextMode: KestrelMode) {
  mode.value = nextMode
  drawerOpen.value = false
  if (nextMode === 'gedung') {
    floor.value = 2
    selectedPinId.value = ''
  } else if (nextMode === 'parkir') {
    floor.value = 0
    selectedPinId.value = ''
  } else if (nextMode === 'makan') {
    floor.value = 1
    selectedPinId.value = ''
  } else if (nextMode === 'ballroom') {
    floor.value = 2
    selectedPinId.value = myBallroomPin.value?.id || activeSpace.value?.pins?.[0]?.id || ''
  } else if (nextMode === 'kamar') {
    const myRm = pass.value?.room_number
    floor.value = roomRevealed.value && myRm ? floorForRoomNumber(myRm) : 5
    selectedPinId.value = roomRevealed.value && myRm ? `R${myRm}` : ''
    roomDoorOpen.value = true
  } else if (nextMode === 'kit') {
    waveTrigger.value++
  }
}

function selectFloor(f: number) {
  floor.value = f
  if (f === 12) {
    mode.value = 'gedung'
    drawerOpen.value = false
    selectedPinId.value = ''
    floor.value = f
  } else if (f === 0) {
    setMode('parkir')
  } else if (f === 1) {
    setMode('makan')
  } else if (f === 2) {
    setMode('ballroom')
  } else {
    mode.value = 'kamar'
    drawerOpen.value = false
    const roomsOnFloor = (venueData.value?.hotel_rooms || []).filter((r) => r.floor_num === f)
    const mineOnFloor = roomsOnFloor.find(
      (r) => r.is_mine || (pass.value?.room_number && r.room_number === pass.value.room_number)
    )
    selectedPinId.value =
      roomRevealed.value && mineOnFloor
        ? `R${mineOnFloor.room_number}`
        : roomsOnFloor[0]
          ? `R${roomsOnFloor[0].room_number}`
          : ''
    roomDoorOpen.value = true
  }
}

function handleSelectPin(pinId: string) {
  if (pinId === AVATAR_PIN_ID) {
    setMode('kit')
    return
  }
  selectedPinId.value = pinId
  if (mode.value === 'kamar') {
    roomDoorOpen.value = true
  }
  drawerOpen.value = true
}

function jumpToMySeat() {
  setMode('ballroom')
  if (myBallroomPin.value) {
    selectedPinId.value = myBallroomPin.value.id
  }
  drawerOpen.value = true
}

function jumpToMyRoom() {
  setMode('kamar')
  if (roomRevealed.value && pass.value?.room_number) {
    floor.value = floorForRoomNumber(pass.value.room_number)
    selectedPinId.value = `R${pass.value.room_number}`
    roomDoorOpen.value = true
  }
  drawerOpen.value = true
}

async function switchParticipant() {
  const name = pass.value?.full_name || 'peserta ini'
  const ok = await confirmAction({
    title: `Keluar dari Kartu ${name}?`,
    message:
      'Nama ini sudah terkunci ke HP ini dan tidak bisa dipilih lagi dari daftar.\n\n' +
      'Untuk membuka kartu akses ini lagi, Anda perlu bantuan LO (Pindah Perangkat).',
    confirmLabel: 'Keluar Kartu',
    variant: 'warning',
  })
  if (!ok) return
  participantStore.clearSession()
  router.push('/checkin')
}

function refreshInBackground() {
  participantStore.refreshPass().catch(() => {})
  fetchVenue3D()
}

async function loadPass() {
  loadErr.value = ''
  loadingPass.value = true
  try {
    const urlToken = route.params.qr_token as string | undefined
    if (urlToken) {
      await participantStore.refreshPass(urlToken)
    }
    if (!participantStore.pass && participantStore.token) {
      await participantStore.refreshPass()
    }
    if (!participantStore.pass) {
      router.replace('/checkin')
      return
    }
    await fetchVenue3D()

    const qMode = String(route.query.mode || '').toLowerCase()
    if (qMode === 'ballroom' || qMode === 'kamar' || qMode === 'kit') {
      setMode(qMode as KestrelMode)
    }
  } catch (e: any) {
    loadErr.value = e?.message || 'Gagal memuat kartu akses.'
  } finally {
    loadingPass.value = false
  }
}

watch(
  () => eventStore.info?.live_announcement,
  (txt) => {
    if (txt && txt !== lastAnnouncementText.value) {
      lastAnnouncementText.value = txt
      hideAnnouncement.value = false
    }
  }
)

onMounted(async () => {
  loadChecklist()
  eventStore.fetchEventInfo().catch(() => {})
  eventStore.connectSSE({
    onSettingsUpdated: refreshInBackground,
    onAttendanceUpdated: refreshInBackground,
    onVenueUpdated: fetchVenue3D,
  })
  await loadPass()
})
</script>

<template>
  <div
    class="relative min-h-[100dvh] w-full overflow-hidden transition-colors duration-300"
    :class="isDark ? 'text-slate-100 kestrel-sky-bg' : 'text-[#2B0942] kestrel-sky-light'"
  >
    <!-- FULL-SCREEN KESTREL WHARF 3D WORLD (Lazy-loaded, skipped completely in Mode Ringan) -->
    <KestrelWorld3D
      v-if="!isLiteMode"
      ref="worldRef"
      :mode="mode"
      :floor="floor"
      :venue-data="venueData"
      :my-table-label="pass?.table_label || ''"
      :my-room-number="pass?.room_number || ''"
      :room-revealed="roomRevealed"
      :room-door-open="roomDoorOpen"
      :selected-pin-id="selectedPinId"
      :kit-outfit="kitOutfit"
      :kit-highlight="kitHighlight"
      :wave-trigger="waveTrigger"
      :avatar-name="pass?.full_name || ''"
      :avatar-gender="avatarGender"
      :auto-rotate="mode === 'gedung'"
      :theme="theme"
      @select-pin="handleSelectPin"
      @select-floor="selectFloor"
      @compass-yaw="(y) => (compassYaw = y)"
    />

    <!-- LIGHTWEIGHT 2D FALLBACK BACKDROP (Zero WebGL, instant load for older smartphones) -->
    <div
      v-else
      class="fixed inset-0 flex flex-col items-center justify-center px-6 pb-40 pt-24 text-center select-none pointer-events-none"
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
          Mode Ringan Aktif · Hemat Baterai &amp; RAM
        </div>
        <div class="text-base font-extrabold">
          {{ eventStore.info?.venue_name || 'ASTON Hotel Jambi' }}
        </div>
        <p class="text-xs leading-relaxed" :class="isDark ? 'text-zinc-400' : 'text-[#6B5B7B]'">
          Grafis 3D dinonaktifkan agar HP tetap ringan dan cepat. Seluruh fitur kartu akses, kursi, kamar, rundown, dan galeri tetap aktif penuh.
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
          <PhCube :size="14" weight="duotone" /> Aktifkan Denah 3D
        </button>
      </div>
    </div>

    <!-- TOP KESTREL WHARF HUD BAR (Zero-overlap 2-row on mobile, 1-row on desktop!) -->
    <header class="fixed top-0 inset-x-0 z-30 px-3 pt-2.5 sm:p-4 flex flex-wrap sm:flex-nowrap items-center justify-between gap-2 pointer-events-none">
      <!-- Top-Left: Brand + Inline Compass -->
      <div class="flex items-center gap-2 pointer-events-auto order-1">
        <button
          type="button"
          class="text-left group"
          @click="setMode('gedung')"
        >
          <div
            class="text-xs font-black tracking-[0.22em] leading-tight transition-colors"
            :class="isDark ? 'text-white group-hover:text-[#FFCB80]' : 'text-[#2B0942] group-hover:text-[#661190]'"
          >
            ELOK
          </div>
          <div
            class="text-[10px] font-semibold tracking-[0.22em] leading-tight"
            :class="isDark ? 'text-zinc-400' : 'text-[#6B5B7B]'"
          >
            2027
          </div>
        </button>
        <button
          type="button"
          title="Reset arah kamera ke depan"
          class="w-7 h-7 sm:w-8 sm:h-8 rounded-full flex items-center justify-center transition-colors"
          :class="
            isDark
              ? 'kestrel-glass-soft hover:border-white/35'
              : 'kestrel-glass-light hover:border-[#661190]/40 shadow-xs'
          "
          @click="worldRef?.resetCameraToFront()"
        >
          <svg
            class="w-3.5 h-3.5 sm:w-4 sm:h-4 transition-transform duration-75"
            :style="{ transform: `rotate(${-compassDeg}deg)` }"
            viewBox="0 0 24 24"
            fill="none"
          >
            <polygon points="12,3 15,12 12,10 9,12" :fill="isDark ? '#FFCB80' : '#661190'" />
            <polygon
              points="12,21 9,12 12,14 15,12"
              :fill="isDark ? 'rgba(255,255,255,0.4)' : 'rgba(43,9,66,0.28)'"
            />
          </svg>
        </button>
      </div>

      <!-- Segmented Pill Navigation (Full-width clean row 2 on mobile, centered row 1 on desktop!) -->
      <nav
        class="pointer-events-auto order-3 sm:order-2 w-full sm:w-auto rounded-full p-1 flex items-center justify-between sm:justify-center gap-0.5 sm:gap-1 shadow-xl overflow-x-auto no-scrollbar"
        :class="isDark ? 'kestrel-glass' : 'kestrel-glass-light'"
      >
        <button
          v-for="tab in MODE_TABS"
          :key="tab.key"
          type="button"
          class="flex-1 sm:flex-none px-2.5 sm:px-3.5 py-1.5 rounded-full text-[10px] sm:text-[11px] font-extrabold tracking-[0.06em] uppercase whitespace-nowrap transition-all text-center"
          :class="
            mode === tab.key
              ? isDark
                ? 'bg-white text-[#0A0D14] shadow-md'
                : 'elok-purple-grad text-white shadow-sm'
              : isDark
                ? 'text-zinc-300 hover:text-white'
                : 'text-[#6B5B7B] hover:text-[#2B0942]'
          "
          @click="setMode(tab.key)"
        >
          {{ tab.label }}
        </button>
      </nav>

      <!-- Top-Right: Lite/3D Mode, Theme Toggle, Switch Participant & Committee Login -->
      <div class="flex items-center gap-1.5 pointer-events-auto order-2 sm:order-3">
        <button
          type="button"
          :title="isLiteMode ? 'Aktifkan Denah 3D' : 'Aktifkan Mode Ringan (untuk HP lama)'"
          class="px-2.5 h-8 rounded-full text-[11px] font-extrabold flex items-center gap-1 transition-colors"
          :class="
            isLiteMode
              ? isDark
                ? 'bg-emerald-500/20 border border-emerald-400/50 text-emerald-200'
                : 'bg-emerald-100 border border-emerald-300 text-emerald-800'
              : isDark
                ? 'kestrel-glass text-zinc-200 hover:border-white/40'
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
          :title="isDark ? 'Tema Terang' : 'Tema Gelap'"
          class="w-8 h-8 rounded-full flex items-center justify-center transition-colors"
          :class="
            isDark
              ? 'kestrel-glass text-[#FFCB80] hover:border-white/40'
              : 'kestrel-glass-light text-[#661190] hover:border-[#661190]/40 shadow-xs'
          "
          @click="toggleTheme"
        >
          <PhSun v-if="isDark" :size="15" weight="duotone" />
          <PhMoon v-else :size="15" weight="duotone" />
        </button>
        <button
          v-if="pass"
          type="button"
          class="px-2.5 sm:px-3 py-1.5 rounded-full text-[11px] font-bold flex items-center gap-1 transition-colors"
          :class="
            isDark
              ? 'kestrel-glass text-zinc-200 hover:text-white hover:border-white/35'
              : 'kestrel-glass-light text-[#2B0942] hover:border-[#661190]/40 shadow-xs'
          "
          @click="switchParticipant"
        >
          <PhSwap :size="13" weight="bold" />
          <span class="hidden sm:inline">Ganti</span>
        </button>
        <RouterLink
          to="/admin"
          title="Panitia"
          class="w-8 h-8 rounded-full flex items-center justify-center transition-colors"
          :class="
            isDark
              ? 'kestrel-glass text-[#FFCB80] hover:bg-white hover:text-[#0A0D14]'
              : 'kestrel-glass-light text-[#661190] hover:bg-[#661190] hover:text-white shadow-xs'
          "
        >
          <PhShieldCheck :size="16" weight="duotone" />
        </RouterLink>
      </div>
    </header>

    <!-- LIVE ANNOUNCEMENT PILL (Positioned cleanly below mobile 2-row header!) -->
    <Transition name="elok-reveal">
      <div
        v-if="pass && eventStore.info?.live_announcement && !hideAnnouncement"
        class="fixed top-[88px] sm:top-16 left-1/2 -translate-x-1/2 z-25 w-[calc(100vw-24px)] max-w-md rounded-2xl px-3 py-2 flex items-start gap-2.5 shadow-2xl"
        :class="isDark ? 'kestrel-glass text-white' : 'kestrel-glass-light text-[#2B0942]'"
      >
        <div
          class="w-7 h-7 rounded-xl flex items-center justify-center shrink-0 mt-0.5"
          :class="isDark ? 'bg-[#911CCB]/30 text-[#FFCB80]' : 'bg-[#F3E8FF] text-[#661190]'"
        >
          <PhMegaphone :size="15" weight="duotone" />
        </div>
        <div class="min-w-0 flex-1 text-[11px] leading-snug">
          <div
            v-if="activeRundown"
            class="font-bold flex items-center gap-1 truncate"
            :class="isDark ? 'text-[#FFCB80]' : 'text-[#661190]'"
          >
            <PhClock :size="12" weight="duotone" />
            <span>{{ activeRundown.start_time }} · {{ activeRundown.public_title || activeRundown.title }}</span>
          </div>
          <p class="line-clamp-2 mt-0.5" :class="isDark ? 'text-zinc-200' : 'text-[#2B0942]'">
            {{ eventStore.info.live_announcement }}
          </p>
        </div>
        <button
          type="button"
          class="p-1 rounded-full shrink-0"
          :class="isDark ? 'text-zinc-400 hover:text-white' : 'text-[#6B5B7B] hover:text-[#2B0942]'"
          @click="hideAnnouncement = true"
        >
          <PhX :size="13" weight="bold" />
        </button>
      </div>
    </Transition>

    <!-- RIGHT-EDGE VERTICAL FLOOR SWITCHER (Auto-hides on mobile when detail drawer is open!) -->
    <aside
      v-if="pass && mode !== 'kit'"
      class="fixed right-2.5 sm:right-4 top-[46%] sm:top-1/2 -translate-y-1/2 z-20 rounded-2xl p-1 flex-col gap-1 shadow-2xl"
      :class="[
        drawerOpen ? 'hidden md:flex' : 'flex',
        isDark ? 'kestrel-glass' : 'kestrel-glass-light',
      ]"
    >
      <button
        v-for="fb in PASS_FLOOR_BUTTONS"
        :key="fb.floor"
        type="button"
        :title="fb.title"
        class="px-2 py-1.5 rounded-xl text-[10px] font-extrabold tracking-wide transition-all"
        :class="
          floor === fb.floor && (mode !== 'gedung' || fb.floor === 12)
            ? isDark
              ? 'bg-white text-[#0A0D14] shadow-md'
              : 'elok-purple-grad text-white shadow-sm'
            : isDark
              ? 'text-zinc-400 hover:text-white hover:bg-white/10'
              : 'text-[#6B5B7B] hover:text-[#2B0942] hover:bg-[#F4F2FA]'
        "
        @click="selectFloor(fb.floor)"
      >
        {{ fb.label }}
      </button>
    </aside>

    <!-- =======================================================================
         MODE 1: GEDUNG — DIGITAL E-PASS FLOATING KESTREL CARD (Collapsible on mobile!)
         ======================================================================= -->
    <section
      v-if="pass && mode === 'gedung'"
      class="fixed left-3 right-3 sm:right-auto sm:left-5 bottom-[84px] sm:bottom-[90px] sm:w-[355px] z-20 kestrel-glass rounded-3xl p-3.5 sm:p-4 shadow-2xl space-y-3"
    >
      <!-- E-Pass Header (Always visible; tap toggle to expand/collapse so 12-floor tower stays visible!) -->
      <div class="flex items-center justify-between gap-2">
        <button
          type="button"
          class="min-w-0 flex-1 text-left"
          @click="passCardOpen = !passCardOpen"
        >
          <div class="text-[10px] font-extrabold tracking-[0.16em] uppercase text-[#FFCB80] truncate">
            E-Pass · {{ eventStore.info?.venue_name || venueData?.venue_name || 'Aston Jambi' }}
          </div>
          <h1 class="text-sm sm:text-base font-extrabold text-white truncate mt-0.5">
            {{ pass.full_name }}
          </h1>
          <p v-if="passCardOpen" class="text-[11px] text-zinc-400 truncate">
            {{ pass.division }} <span v-if="pass.role_title">· {{ pass.role_title }}</span>
          </p>
        </button>
        <div class="flex items-center gap-1.5 shrink-0">
          <span class="px-2 py-0.5 rounded-full bg-white/10 border border-white/15 text-[#FFCB80] text-[10px] font-extrabold tracking-wider">
            {{ pass.participant_type === 'TIM_ELOK' ? 'TIM ELOK' : 'PENDAMPING' }}
          </span>
          <button
            type="button"
            :title="passCardOpen ? 'Perkecil kartu' : 'Buka kartu E-Pass'"
            class="w-7 h-7 rounded-full bg-white/10 hover:bg-white/20 text-zinc-200 flex items-center justify-center transition-colors"
            @click="passCardOpen = !passCardOpen"
          >
            <PhCaretDown v-if="passCardOpen" :size="14" weight="bold" />
            <PhCaretUp v-else :size="14" weight="bold" />
          </button>
        </div>
      </div>

      <!-- Expandable E-Pass Details -->
      <template v-if="passCardOpen">

      <!-- 2 Interactive 3D Jump Cards: Ballroom Seat & Hotel Room -->
      <div class="grid grid-cols-2 gap-2">
        <button
          type="button"
          class="text-left p-2.5 rounded-2xl bg-white/6 hover:bg-white/12 border border-white/12 hover:border-[#FFCB80]/60 transition-all group"
          @click="jumpToMySeat"
        >
          <div class="text-[10px] text-zinc-400 flex items-center justify-between">
            <span class="flex items-center gap-1">
              <PhArmchair :size="13" weight="duotone" class="text-[#FFCB80]" /> Meja 3D
            </span>
            <span class="text-[#FFCB80] font-bold group-hover:translate-x-0.5 transition-transform">Buka</span>
          </div>
          <div class="text-xs font-extrabold text-white truncate mt-1">
            {{ pass.table_label || 'Ballroom' }}
          </div>
          <div class="text-[10px] text-zinc-400 truncate">
            {{ activeSpace?.name || pass.hall_floor }}
          </div>
        </button>

        <button
          type="button"
          class="text-left p-2.5 rounded-2xl bg-white/6 hover:bg-white/12 border border-white/12 hover:border-[#FFCB80]/60 transition-all group"
          @click="jumpToMyRoom"
        >
          <div class="text-[10px] text-zinc-400 flex items-center justify-between">
            <span class="flex items-center gap-1">
              <PhKey v-if="roomRevealed" :size="13" weight="duotone" class="text-emerald-400" />
              <PhLockKey v-else :size="13" weight="duotone" class="text-zinc-400" />
              Kamar 3D
            </span>
            <span class="text-[#FFCB80] font-bold group-hover:translate-x-0.5 transition-transform">Buka</span>
          </div>
          <div v-if="roomRevealed" class="text-xs font-extrabold text-white truncate mt-1">
            Kamar {{ pass.room_number || '-' }}
            <span v-if="pass.physical_room_number">· {{ pass.physical_room_number }}</span>
          </div>
          <div v-else class="text-xs font-bold text-zinc-300 truncate mt-1">
            Terkunci
          </div>
          <div class="text-[10px] text-zinc-400 truncate">
            {{
              roomRevealed
                ? pass.roommates?.length
                  ? pass.roommates.join(', ')
                  : pass.bed_type || 'Terbuka'
                : 'Dibuka 17.05 WIB'
            }}
          </div>
        </button>
      </div>

      <!-- Session Attendance Row (Morning & Night) -->
      <div
        v-if="pass.participant_type === 'PENDAMPING'"
        class="rounded-2xl bg-white/6 border border-white/10 px-3 py-2 text-[11px] flex items-center justify-between"
      >
        <span class="text-zinc-300 font-semibold">Status Akses</span>
        <span class="px-2 py-0.5 rounded-full bg-emerald-500/20 text-emerald-300 font-bold">
          Pendamping
        </span>
      </div>
      <div v-else class="grid grid-cols-2 gap-2">
        <div class="rounded-2xl bg-white/6 border border-white/10 px-3 py-2 flex items-center justify-between gap-1">
          <span class="text-[11px] font-semibold text-zinc-300">Pagi</span>
          <span
            v-if="pass.morning_checked_in"
            class="text-[11px] font-extrabold text-emerald-400 flex items-center gap-1"
          >
            <PhCheckCircle :size="14" weight="duotone" /> Hadir
          </span>
          <span v-else class="text-[11px] font-bold text-zinc-400">Belum</span>
        </div>

        <div class="rounded-2xl bg-white/6 border border-white/10 px-3 py-2 flex items-center justify-between gap-1">
          <span class="text-[11px] font-semibold text-zinc-300">Malam</span>
          <span
            v-if="pass.night_checked_in"
            class="text-[11px] font-extrabold text-emerald-400 flex items-center gap-1"
          >
            <PhCheckCircle :size="14" weight="duotone" /> Hadir
          </span>
          <span v-else class="text-[11px] font-bold text-zinc-400">Belum</span>
        </div>
      </div>
      <p
        v-if="pass.participant_type !== 'PENDAMPING' && (!pass.morning_checked_in || !pass.night_checked_in)"
        class="text-[10px] text-zinc-400 flex items-center gap-1 -mt-0.5"
      >
        <PhQrCode :size="12" weight="duotone" class="shrink-0" />
        Untuk absen, scan QR Absen yang ditampilkan panitia di lokasi acara.
      </p>

      <!-- Committee Note or GajiHub Reminder -->
      <div
        v-if="pass.committee_notes"
        class="rounded-xl bg-[#911CCB]/25 border border-[#FFCB80]/25 px-2.5 py-1.5 text-[11px] text-[#FFCB80] flex items-center gap-1.5"
      >
        <PhSparkle :size="13" weight="duotone" class="shrink-0" />
        <span class="truncate">{{ pass.committee_notes }}</span>
      </div>
      <div
        v-if="pass.show_gajihub_reminder"
        class="rounded-xl bg-amber-500/15 border border-amber-400/30 px-2.5 py-1.5 text-[11px] text-amber-200 flex items-center gap-1.5"
      >
        <PhCheckCircle :size="14" weight="duotone" class="text-[#FFCB80] shrink-0" />
        <span class="font-semibold">Jangan lupa presensi pagi di GajiHub.</span>
      </div>
      <div
        v-if="actionErr"
        class="rounded-xl bg-rose-500/20 border border-rose-400/40 px-2.5 py-1.5 text-[11px] text-rose-200 font-semibold"
      >
        {{ actionErr }}
      </div>
      </template>
    </section>

    <!-- =======================================================================
         MODE 2: BALLROOM — COMPACT DOCK & DETAIL DRAWER
         ======================================================================= -->
    <template v-if="pass && mode === 'ballroom'">
      <!-- Bottom Floating Summary Pill when drawer closed -->
      <div
        v-if="!drawerOpen"
        class="fixed bottom-[84px] sm:bottom-[90px] left-1/2 -translate-x-1/2 z-20 w-[calc(100vw-24px)] sm:w-auto sm:min-w-[400px] max-w-lg kestrel-glass rounded-2xl px-3.5 py-2.5 flex items-center justify-between gap-3 shadow-2xl"
      >
        <div class="min-w-0">
          <button
            type="button"
            class="text-[10px] font-bold tracking-[0.14em] uppercase text-zinc-400 hover:text-white flex items-center gap-1 transition-colors"
            @click="setMode('gedung')"
          >
            <PhArrowLeft :size="11" weight="bold" /> Gedung
          </button>
          <div class="flex items-baseline gap-2 mt-0.5">
            <span class="text-lg font-black tabular-nums text-[#FFCB80] leading-none">
              {{ selectedBallroomPin?.code || 'M1' }}
            </span>
            <div class="min-w-0">
              <div class="text-xs font-extrabold text-white truncate">
                {{ selectedBallroomPin?.title || pass.table_label || activeSpace?.name || 'Ballroom' }}
              </div>
              <div class="text-[11px] text-zinc-400 truncate">
                {{ activeSpace?.name || 'Ballroom ASTON' }} · {{ activeSpace?.floor_label || pass.hall_floor }}
              </div>
            </div>
          </div>
        </div>
        <button
          type="button"
          class="px-3.5 py-2 rounded-full bg-white text-[#0A0D14] text-[10px] font-extrabold tracking-[0.1em] uppercase hover:bg-[#FFCB80] transition-colors shrink-0"
          @click="drawerOpen = true"
        >
          Detail Meja
        </button>
      </div>

      <!-- Compact Left / Bottom Detail Card -->
      <aside
        v-else
        class="fixed z-25 left-3 right-3 bottom-[84px] md:right-auto md:left-5 md:top-20 md:bottom-auto md:w-[295px] max-h-[44vh] md:max-h-[calc(100vh-180px)] kestrel-glass rounded-3xl overflow-hidden flex flex-col shadow-2xl"
      >
        <div class="relative h-24 md:h-28 shrink-0 bg-[#111625] overflow-hidden">
          <img
            v-if="(activeSpace?.photo_url || '/ballroom_aston.jpg') && !drawerImgBroken"
            :src="activeSpace?.photo_url || '/ballroom_aston.jpg'"
            alt=""
            class="w-full h-full object-cover"
            @error="drawerImgBroken = true"
          />
          <div
            v-else
            class="absolute inset-0 bg-gradient-to-br from-[#2B1745] via-[#171C30] to-[#3B2618] flex items-center justify-center text-sm font-black text-[#FFCB80]"
          >
            {{ activeSpace?.name || 'BALLROOM' }}
          </div>
          <div class="absolute inset-0 bg-gradient-to-t from-[#0C0F16] via-transparent to-black/35"></div>
          <button
            type="button"
            class="absolute top-2.5 right-2.5 w-7 h-7 rounded-full bg-black/65 hover:bg-white hover:text-[#0A0D14] text-white flex items-center justify-center transition-colors"
            @click="drawerOpen = false"
          >
            <PhX :size="14" weight="bold" />
          </button>
          <span class="absolute bottom-2 left-3 px-2 py-0.5 rounded-full bg-black/70 border border-white/15 text-[9px] font-bold tracking-[0.13em] uppercase text-[#FFCB80]">
            {{ activeSpace?.name || 'Ballroom ASTON' }} · {{ activeSpace?.floor_label || 'Lt. 2' }}
          </span>
        </div>

        <div class="p-3.5 overflow-y-auto no-scrollbar flex-1 space-y-2.5 text-xs">
          <div class="flex items-start justify-between gap-2">
            <div>
              <div class="text-sm font-extrabold text-white">
                {{ selectedBallroomPin?.title || pass.table_label || 'Area Ballroom' }}
              </div>
              <div class="text-[11px] text-zinc-400">
                {{ selectedBallroomPin?.zone || selectedBallroomPin?.sub || 'Denah Lokasi Duduk' }}
              </div>
            </div>
            <button
              v-if="myBallroomPin && selectedBallroomPin?.id !== myBallroomPin.id"
              type="button"
              class="px-2.5 py-1 rounded-full bg-[#661190] text-[#FFCB80] text-[10px] font-extrabold shrink-0"
              @click="selectedPinId = myBallroomPin.id"
            >
              Meja Saya
            </button>
          </div>

          <div v-if="selectedTableInfo?.members?.length" class="space-y-1.5 pt-1 border-t border-white/10">
            <div class="text-[10px] font-bold uppercase tracking-wider text-zinc-400">
              Rekan Satu Meja ({{ selectedTableInfo.members.length }})
            </div>
            <div class="flex flex-wrap gap-1.5">
              <span
                v-for="mName in selectedTableInfo.members"
                :key="mName"
                class="px-2.5 py-1 rounded-full text-[11px] font-semibold flex items-center gap-1"
                :class="
                  mName === pass.full_name
                    ? 'bg-[#661190] text-[#FFCB80] border border-[#FFCB80]/60 font-extrabold'
                    : 'bg-white/8 text-zinc-200 border border-white/10'
                "
              >
                <PhStar v-if="mName === pass.full_name" :size="11" weight="fill" />
                {{ mName === pass.full_name ? `${mName} (Anda)` : mName }}
              </span>
            </div>
          </div>
          <div v-else class="text-[11px] text-zinc-400 pt-1 border-t border-white/10">
            {{ selectedBallroomPin?.sub || `Meja Anda: ${pass.table_label || 'Sesuai Divisi'}` }}
          </div>
        </div>
      </aside>
    </template>

    <!-- =======================================================================
         MODE 2B: PARKIR BASEMENT & RUANG MAKAN — COMPACT FLOATING SUMMARY BAR
         ======================================================================= -->
    <div
      v-if="pass && (mode === 'parkir' || mode === 'makan')"
      class="fixed bottom-[84px] sm:bottom-[90px] left-1/2 -translate-x-1/2 z-20 w-[calc(100vw-24px)] sm:w-auto sm:min-w-[400px] max-w-lg kestrel-glass rounded-2xl px-3.5 py-2.5 flex items-center justify-between gap-3 shadow-2xl"
    >
      <div class="min-w-0">
        <button
          type="button"
          class="text-[10px] font-bold tracking-[0.14em] uppercase text-zinc-400 hover:text-white flex items-center gap-1 transition-colors"
          @click="setMode('gedung')"
        >
          <PhArrowLeft :size="11" weight="bold" /> Gedung
        </button>
        <div class="flex items-baseline gap-2 mt-0.5">
          <span class="text-lg font-black tabular-nums text-[#FFCB80] leading-none">
            {{ mode === 'parkir' ? 'B1' : 'L1' }}
          </span>
          <div class="min-w-0">
            <div class="text-xs font-extrabold text-white truncate">
              {{ mode === 'parkir' ? 'Parkiran Bawah Tanah' : 'Ruang Makan & Buffet' }}
            </div>
            <div class="text-[11px] text-zinc-400 truncate">
              {{
                mode === 'parkir'
                  ? 'Mobil, Motor, VIP & Lift langsung ke Lobi / Ballroom'
                  : eventStore.info?.dining_location || 'Jade Restaurant · Lantai 1 Lobi'
              }}
            </div>
          </div>
        </div>
      </div>
      <button
        type="button"
        class="px-3.5 py-2 rounded-full bg-white text-[#0A0D14] text-[10px] font-extrabold tracking-[0.1em] uppercase hover:bg-[#FFCB80] transition-colors shrink-0"
        @click="setMode(mode === 'parkir' ? 'makan' : 'ballroom')"
      >
        {{ mode === 'parkir' ? 'Ke L1' : 'Ballroom' }}
      </button>
    </div>

    <!-- =======================================================================
         MODE 3: KAMAR — 3D ROOM REVEAL & SWINGING DOOR (PUTRI & PUTRA)
         ======================================================================= -->
    <template v-if="pass && mode === 'kamar'">
      <!-- Bottom Floating Summary Pill when drawer closed -->
      <div
        v-if="!drawerOpen"
        class="fixed bottom-[84px] sm:bottom-[90px] left-1/2 -translate-x-1/2 z-20 w-[calc(100vw-24px)] sm:w-auto sm:min-w-[400px] max-w-lg kestrel-glass rounded-2xl px-3.5 py-2.5 flex items-center justify-between gap-3 shadow-2xl"
      >
        <div class="min-w-0">
          <div class="flex items-center gap-2">
            <button
              type="button"
              class="text-[10px] font-bold tracking-[0.14em] uppercase text-zinc-400 hover:text-white flex items-center gap-1 transition-colors"
              @click="setMode('gedung')"
            >
              <PhArrowLeft :size="11" weight="bold" /> Gedung
            </button>
            <button
              type="button"
              class="px-2 py-0.5 rounded-full text-[9px] font-extrabold uppercase tracking-wider"
              :class="floor === 5 ? 'bg-pink-500 text-white' : 'bg-white/10 text-zinc-300'"
              @click="selectFloor(5)"
            >
              Putri
            </button>
            <button
              type="button"
              class="px-2 py-0.5 rounded-full text-[9px] font-extrabold uppercase tracking-wider"
              :class="floor === 4 ? 'bg-sky-500 text-white' : 'bg-white/10 text-zinc-300'"
              @click="selectFloor(4)"
            >
              Putra
            </button>
          </div>
          <div v-if="!roomRevealed" class="flex items-center gap-2 mt-1">
            <PhLockKey :size="18" weight="duotone" class="text-[#FFCB80] shrink-0" />
            <div class="min-w-0">
              <div class="text-xs font-extrabold text-white">Kamar Terkunci</div>
              <div class="text-[11px] text-zinc-400">Dibuka pukul 17.05 WIB</div>
            </div>
          </div>
          <div v-else class="flex items-baseline gap-2 mt-0.5">
            <span class="text-lg font-black tabular-nums text-[#FFCB80] leading-none">
              {{ selectedHotelRoom?.room_number || pass.room_number || '01' }}
            </span>
            <div class="min-w-0">
              <div class="text-xs font-extrabold text-white truncate">
                Kamar {{ selectedHotelRoom?.room_number || pass.room_number }}
                <span v-if="selectedHotelRoom?.physical_room_number">
                  · No. {{ selectedHotelRoom.physical_room_number }}
                </span>
              </div>
              <div class="text-[11px] text-zinc-400 truncate">
                {{
                  selectedHotelRoom?.occupants?.length
                    ? selectedHotelRoom.occupants.join(' & ')
                    : selectedHotelRoom?.bed_type || 'Twin Bed'
                }}
              </div>
            </div>
          </div>
        </div>

        <div class="flex items-center gap-1.5 shrink-0">
          <button
            v-if="roomRevealed"
            type="button"
            class="px-3 py-2 rounded-full kestrel-glass-soft text-[#FFCB80] text-[10px] font-extrabold uppercase tracking-wider flex items-center gap-1 hover:border-[#FFCB80]/60 transition-colors"
            @click="roomDoorOpen = !roomDoorOpen"
          >
            <PhDoorOpen :size="13" weight="duotone" />
            {{ roomDoorOpen ? 'Tutup' : 'Buka' }}
          </button>
          <button
            type="button"
            class="px-3.5 py-2 rounded-full bg-white text-[#0A0D14] text-[10px] font-extrabold tracking-[0.1em] uppercase hover:bg-[#FFCB80] transition-colors"
            @click="drawerOpen = true"
          >
            Detail
          </button>
        </div>
      </div>

      <!-- Compact Kamar Detail Card -->
      <aside
        v-else
        class="fixed z-25 left-3 right-3 bottom-[84px] md:right-auto md:left-5 md:top-20 md:bottom-auto md:w-[295px] kestrel-glass rounded-3xl p-4 shadow-2xl space-y-3 text-xs"
      >
        <div class="flex items-start justify-between gap-2">
          <div class="flex items-center gap-2.5">
            <div class="w-9 h-9 rounded-2xl bg-[#911CCB]/30 text-[#FFCB80] flex items-center justify-center shrink-0">
              <PhKey v-if="roomRevealed" :size="19" weight="duotone" />
              <PhLockKey v-else :size="19" weight="duotone" />
            </div>
            <div>
              <div class="text-[10px] font-bold uppercase tracking-wider text-[#FFCB80]">
                Lantai {{ selectedHotelRoom?.floor_num || floor }}
              </div>
              <h2 class="text-sm font-extrabold text-white">
                {{
                  !roomRevealed
                    ? 'Kamar Terkunci'
                    : `Kamar ${selectedHotelRoom?.room_number || pass.room_number || '-'}`
                }}
                <span v-if="roomRevealed && selectedHotelRoom?.physical_room_number" class="text-[#FFCB80]">
                  · No. {{ selectedHotelRoom.physical_room_number }}
                </span>
              </h2>
            </div>
          </div>
          <button
            type="button"
            class="w-7 h-7 rounded-full bg-white/10 hover:bg-white hover:text-[#0A0D14] text-white flex items-center justify-center transition-colors"
            @click="drawerOpen = false"
          >
            <PhX :size="14" weight="bold" />
          </button>
        </div>

        <div v-if="!roomRevealed" class="p-3 rounded-2xl bg-white/6 border border-white/10 text-zinc-300 leading-relaxed">
          Pembagian kamar dan teman sekamar dibuka pukul <strong class="text-[#FFCB80]">17.05 WIB</strong>.
        </div>

        <div v-else class="space-y-2.5 pt-1 border-t border-white/10">
          <div class="flex items-center justify-between">
            <span class="text-zinc-400 flex items-center gap-1.5">
              <PhBed :size="15" weight="duotone" class="text-[#FFCB80]" /> Tipe Kasur
            </span>
            <span class="font-bold text-white">{{ selectedHotelRoom?.bed_type || pass.bed_type || 'Twin Bed' }}</span>
          </div>

          <div class="space-y-1">
            <div class="text-zinc-400 flex items-center gap-1.5">
              <PhUsersThree :size="15" weight="duotone" class="text-[#FFCB80]" /> Penghuni Kamar
            </div>
            <div class="flex flex-wrap gap-1.5">
              <span
                v-for="occ in (selectedHotelRoom?.occupants?.length ? selectedHotelRoom.occupants : [pass.full_name, ...(pass.roommates || [])])"
                :key="occ"
                class="px-2.5 py-1 rounded-full text-[11px] font-bold"
                :class="
                  occ === pass.full_name
                    ? 'bg-[#661190] text-[#FFCB80] border border-[#FFCB80]/60'
                    : 'bg-white/10 text-white'
                "
              >
                {{ occ === pass.full_name ? `${occ} (Anda)` : occ }}
              </span>
            </div>
            <div
              v-if="(selectedHotelRoom?.children_count || 0) > 0"
              class="text-[11px] text-zinc-400"
            >
              + {{ selectedHotelRoom?.children_count }} anak
            </div>
          </div>

          <div class="p-2.5 rounded-2xl bg-white/6 border border-white/10 flex items-center justify-between">
            <span class="text-zinc-400 font-semibold">Status Kunci</span>
            <span
              v-if="(selectedHotelRoom?.status || pass.room_handover?.status) === 'HANDED_OVER'"
              class="text-emerald-400 font-extrabold"
            >
              Dipegang {{ selectedHotelRoom?.picked_up_by_name || pass.room_handover?.picked_up_by_name }}
            </span>
            <span
              v-else-if="(selectedHotelRoom?.status || pass.room_handover?.status) === 'RETURNED'"
              class="text-purple-300 font-extrabold"
            >
              Sudah Dikembalikan
            </span>
            <span v-else class="text-[#FFCB80] font-extrabold">
              Belum Diambil
            </span>
          </div>

          <div class="flex items-center gap-2 pt-0.5">
            <button
              type="button"
              class="flex-1 py-2 rounded-full bg-white text-[#0A0D14] text-[10px] font-extrabold uppercase tracking-wider hover:bg-[#FFCB80] flex items-center justify-center gap-1.5 transition-colors"
              @click="roomDoorOpen = !roomDoorOpen"
            >
              <PhDoorOpen :size="14" weight="bold" />
              {{ roomDoorOpen ? 'Tutup Pintu 3D' : 'Buka Pintu 3D' }}
            </button>
            <button
              v-if="pass.room_number && selectedPinId !== `R${pass.room_number}`"
              type="button"
              class="px-3 py-2 rounded-full bg-[#661190] text-[#FFCB80] text-[10px] font-extrabold uppercase tracking-wider"
              @click="jumpToMyRoom"
            >
              Kamar Saya
            </button>
          </div>
        </div>
      </aside>
    </template>

    <!-- =======================================================================
         MODE 4: STARTING KIT — COMPACT ROBLOX OUTFIT & CHECKLIST PANEL
         (Never blocks the 3D Roblox Character on narrow or mobile screens!)
         ======================================================================= -->
    <aside
      v-if="pass && mode === 'kit'"
      class="fixed z-25 left-3 right-3 bottom-[84px] md:right-auto md:left-5 md:top-20 md:bottom-auto md:w-[285px] kestrel-glass rounded-3xl p-3.5 shadow-2xl space-y-2.5 text-xs"
    >
      <div class="flex items-center justify-between gap-2">
        <div class="min-w-0">
          <div class="text-[10px] font-extrabold tracking-[0.14em] uppercase text-[#FFCB80] flex items-center gap-1">
            <PhBagSimple :size="13" weight="duotone" />
            Starting Kit · {{ kitCheckedCount }}/{{ kitItems.length }}
          </div>
          <div class="text-sm font-extrabold text-white truncate">
            {{ OUTFIT_LABELS[kitOutfit] }}
          </div>
        </div>
        <div class="flex items-center gap-1 shrink-0">
          <button
            type="button"
            title="Yel-Yel BRIGHT"
            class="p-2 rounded-full bg-white/10 hover:bg-white/20 text-[#FFCB80] transition-colors"
            @click="showYelYel = !showYelYel"
          >
            <PhMusicNotes :size="14" weight="duotone" />
          </button>
          <button
            type="button"
            class="px-2.5 py-1.5 rounded-full bg-white text-[#0A0D14] text-[10px] font-extrabold uppercase tracking-wider hover:bg-[#FFCB80] flex items-center gap-1 transition-colors"
            @click="waveTrigger++"
          >
            <PhHandWaving :size="13" weight="bold" />
            Sapa
          </button>
        </div>
      </div>

      <!-- Optional Yel-Yel Lyrics Popover -->
      <Transition name="elok-reveal">
        <div
          v-if="showYelYel"
          class="p-2.5 rounded-2xl bg-[#661190]/85 border border-[#FFCB80]/30 text-[11px] text-white space-y-1"
        >
          <div class="font-extrabold text-[#FFCB80]">Yel-Yel BRIGHT</div>
          <p class="leading-relaxed text-zinc-100">
            {{ eventStore.info?.yel_yel_lyrics || 'ELOK 2027 — XPANSION!' }}
          </p>
        </div>
      </Transition>

      <!-- Dress Code Switcher -->
      <div class="grid grid-cols-3 gap-1 bg-white/6 p-1 rounded-full border border-white/10">
        <button
          v-for="oKey in OUTFIT_KEYS"
          :key="oKey"
          type="button"
          class="py-1.5 rounded-full text-[10px] font-extrabold uppercase tracking-wider transition-all"
          :class="
            kitOutfit === oKey
              ? 'bg-white text-[#0A0D14] shadow-sm'
              : 'text-zinc-300 hover:text-white'
          "
          @click="kitOutfit = oKey"
        >
          {{ oKey }}
        </button>
      </div>

      <!-- Official Gender-Matched Dresscode Guide -->
      <div class="px-2.5 py-2 rounded-2xl bg-white/6 border border-white/10 space-y-1">
        <div class="flex items-center justify-between text-[10px] font-extrabold uppercase tracking-wider text-[#FFCB80]">
          <span>Panduan Outfit · {{ avatarGender === 'P' ? 'Perempuan' : 'Laki-Laki' }}</span>
        </div>
        <div class="flex flex-wrap gap-1">
          <span
            v-for="(line, idx) in activeOutfitBullets"
            :key="idx"
            class="px-2 py-0.5 rounded-full bg-white/10 text-[10px] font-semibold text-zinc-100"
          >
            {{ line }}
          </span>
        </div>
        <p v-if="activeOutfitNote" class="text-[10px] text-zinc-400 leading-snug pt-0.5">
          {{ activeOutfitNote }}
        </p>
      </div>

      <!-- Compact Scrollable Checklist (max-h-[16vh] on mobile so 3D character stays 100% visible!) -->
      <div class="space-y-1 max-h-[15vh] md:max-h-[220px] overflow-y-auto no-scrollbar pr-0.5">
        <label
          v-for="item in kitItems"
          :key="item.id"
          class="flex items-center gap-2.5 px-2.5 py-1.5 rounded-xl bg-white/5 hover:bg-white/10 border border-white/8 cursor-pointer select-none transition-colors"
          @mouseenter="kitHighlight = item.part"
          @mouseleave="kitHighlight = ''"
        >
          <input
            type="checkbox"
            :checked="Boolean(checkedMap[item.id])"
            class="accent-[#FFCB80] w-3.5 h-3.5 rounded shrink-0"
            @change="toggleChecklist(item)"
          />
          <span
            class="text-[11px] truncate flex-1"
            :class="checkedMap[item.id] ? 'line-through text-zinc-500' : 'text-zinc-100 font-medium'"
          >
            {{ item.label }}
          </span>
        </label>
      </div>
    </aside>

    <!-- ERROR STATE OVERLAY -->
    <div
      v-if="!pass && loadErr"
      class="fixed inset-0 z-30 flex items-center justify-center p-4"
    >
      <div class="w-full max-w-xs kestrel-glass rounded-3xl p-5 text-center space-y-3 shadow-2xl">
        <div class="w-11 h-11 mx-auto rounded-2xl bg-[#911CCB]/30 text-[#FFCB80] flex items-center justify-center">
          <PhWifiSlash :size="22" weight="duotone" />
        </div>
        <h2 class="text-sm font-extrabold text-white">Gagal Memuat</h2>
        <p class="text-xs text-zinc-400">{{ loadErr }}</p>
        <button
          type="button"
          :disabled="loadingPass"
          class="px-4 py-2 rounded-full bg-white text-[#0A0D14] text-xs font-extrabold inline-flex items-center gap-1.5 disabled:opacity-60"
          @click="loadPass"
        >
          <PhArrowClockwise :size="14" weight="bold" :class="loadingPass ? 'animate-spin' : ''" />
          {{ loadingPass ? 'Memuat…' : 'Coba Lagi' }}
        </button>
      </div>
    </div>
  </div>
</template>
