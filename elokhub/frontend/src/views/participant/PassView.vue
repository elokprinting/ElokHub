<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { useParticipantStore } from '../../stores/participant'
import { useEventStore } from '../../stores/event'
import {
  PhCheckCircle,
  PhMegaphone,
  PhArmchair,
  PhBuildings,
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
} from '@phosphor-icons/vue'

const router = useRouter()
const route = useRoute()
const participantStore = useParticipantStore()
const eventStore = useEventStore()

const starterPack = ref<{ key: string; label: string; checked: boolean }[]>([
  { key: 'corp_shirt', label: 'Kemeja Elok Corp + Bawahan Krem (non-jeans) — Pagi/Sore', checked: false },
  { key: 'jersey', label: 'Baseball Jersey + Bawahan Menyesuaikan — Acara Malam', checked: false },
  { key: 'shoes', label: 'Sepatu Nyaman & Pakaian Bebas Sopan untuk Minggu Pagi', checked: false },
  { key: 'personal', label: 'Perlengkapan Ibadah, Obat Pribadi & Charger HP', checked: false },
])

const showYelYel = ref(false)
const confirmingSession = ref(false)
const actionErr = ref('')
const loadErr = ref('')
const loadingPass = ref(false)

const pass = computed(() => participantStore.pass)
const activeRundown = computed(() => eventStore.activeRundownItem)

function loadChecklist() {
  try {
    const saved = localStorage.getItem('elokhub_starter_pack')
    if (saved) {
      const map = JSON.parse(saved) as Record<string, boolean>
      starterPack.value.forEach((it) => {
        if (typeof map[it.key] === 'boolean') it.checked = map[it.key]
      })
    }
  } catch {
    // ignore
  }
}

function toggleChecklist(key: string) {
  const item = starterPack.value.find((i) => i.key === key)
  if (!item) return
  item.checked = !item.checked
  const map: Record<string, boolean> = {}
  starterPack.value.forEach((i) => (map[i.key] = i.checked))
  localStorage.setItem('elokhub_starter_pack', JSON.stringify(map))
}

async function handleQuickSessionCheckIn(sess: 'MORNING' | 'NIGHT') {
  confirmingSession.value = true
  actionErr.value = ''
  try {
    await participantStore.confirmSession(sess)
  } catch (e: any) {
    actionErr.value = e?.message || 'Gagal mencatat presensi sesi. Silakan coba lagi.'
  } finally {
    confirmingSession.value = false
  }
}

function switchParticipant() {
  const name = pass.value?.full_name || 'peserta ini'
  const ok = confirm(
    `Keluar dari kartu akses ${name}?\n\n` +
      'Jika nama ini sudah absen, nama tersebut tidak bisa dipilih lagi dari daftar ' +
      'dan perlu bantuan LO untuk membuka kartu aksesnya kembali.'
  )
  if (!ok) return
  participantStore.clearSession()
  router.push('/checkin')
}

// Background refresh triggered by realtime events: keep the current pass on
// transient failures instead of surfacing an error or logging out.
function refreshInBackground() {
  participantStore.refreshPass().catch(() => {})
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
    }
  } catch (e: any) {
    loadErr.value = e?.message || 'Gagal memuat kartu akses.'
  } finally {
    loadingPass.value = false
  }
}

onMounted(async () => {
  loadChecklist()
  eventStore.fetchEventInfo().catch(() => {})
  eventStore.connectSSE({
    onSettingsUpdated: refreshInBackground,
    onAttendanceUpdated: refreshInBackground,
  })
  await loadPass()
})
</script>

<template>
  <div class="min-h-[100dvh] elok-grid-bg text-[#2B0942] px-4 sm:px-6 lg:px-8 pt-4 sm:pt-7 pb-safe-dock">
    <div v-if="pass" class="max-w-5xl mx-auto space-y-4">
      <!-- Top Bar -->
      <div class="flex items-center justify-between gap-3">
        <div>
          <div class="text-[11px] font-extrabold tracking-wider uppercase text-[#911CCB]">ELOK CREATIVE · XPANSION 2027</div>
          <div class="text-xs sm:text-sm text-[#6B5B7B]">{{ eventStore.info?.venue_name }}</div>
        </div>
        <div class="flex items-center gap-2">
          <button
            @click="switchParticipant"
            class="px-3 py-1.5 rounded-xl bg-white border border-[#DCDFF2] text-xs font-semibold text-[#6B5B7B] flex items-center gap-1"
          >
            <PhSwap :size="14" weight="bold" /> Ganti
          </button>
          <RouterLink
            to="/admin"
            class="p-2 rounded-xl bg-white border border-[#DCDFF2] text-[#661190]"
            title="Mode Panitia"
          >
            <PhShieldCheck :size="18" weight="duotone" />
          </RouterLink>
        </div>
      </div>

      <!-- Bento Responsive Grid: 1 col on Mobile, 2 cols on Tablet/Laptop/PC -->
      <div class="grid grid-cols-1 md:grid-cols-12 gap-4 lg:gap-5 items-start">
        <div class="md:col-span-7 space-y-3.5">

      <!-- Live Announcement Pill -->
      <div
        v-if="eventStore.info?.live_announcement"
        style="--d: 40ms"
        class="elok-card-in p-3 rounded-2xl bg-white/95 border border-[#661190]/15 shadow-xs flex items-start gap-2.5"
      >
        <div class="w-8 h-8 rounded-xl bg-[#911CCB]/12 text-[#911CCB] flex items-center justify-center shrink-0">
          <PhMegaphone :size="18" weight="duotone" />
        </div>
        <div class="min-w-0 text-xs leading-relaxed">
          <div v-if="activeRundown" class="font-bold text-[#661190] flex items-center gap-1">
            <PhClock :size="13" weight="duotone" />
            SEKARANG: {{ activeRundown.start_time }} · {{ activeRundown.public_title || activeRundown.title }}
          </div>
          <p class="text-[#2B0942] mt-0.5">{{ eventStore.info.live_announcement }}</p>
        </div>
      </div>

      <!-- Digital E-Pass Hero Card -->
      <div style="--d: 100ms" class="elok-card-in p-4 rounded-3xl elok-deep-grad text-white shadow-lg space-y-4">
        <div class="flex items-start justify-between gap-2">
          <div>
            <span class="text-[11px] uppercase tracking-widest text-[#E9D5FF] font-semibold">Kartu Akses Peserta</span>
            <h1 class="text-xl font-extrabold mt-0.5">{{ pass.full_name }}</h1>
            <p class="text-xs text-[#E9D5FF] mt-0.5">
              {{ pass.division }} <span v-if="pass.role_title">· {{ pass.role_title }}</span>
            </p>
          </div>
          <span class="px-2.5 py-1 rounded-lg bg-white/15 text-[#FDE68A] text-[11px] font-bold tracking-wider">
            {{ pass.participant_type === 'TIM_ELOK' ? 'TIM ELOK' : 'PENDAMPING' }}
          </span>
        </div>

        <!-- Seat & Ballroom Placement -->
        <div class="grid grid-cols-2 gap-2.5 pt-3 border-t border-white/15">
          <div class="bg-white/10 rounded-2xl p-3">
            <div class="text-[11px] text-[#E9D5FF] flex items-center gap-1">
              <PhArmchair :size="14" weight="duotone" /> Tempat Duduk
            </div>
            <div class="text-sm font-bold mt-1">{{ pass.table_label || 'Sesuai Divisi' }}</div>
          </div>
          <div class="bg-white/10 rounded-2xl p-3">
            <div class="text-[11px] text-[#E9D5FF] flex items-center gap-1">
              <PhBuildings :size="14" weight="duotone" /> Ruangan &amp; Lantai
            </div>
            <div class="text-sm font-bold mt-1">{{ pass.hall_floor }}</div>
            <div class="text-[11px] text-[#E9D5FF] truncate">{{ pass.hall_name }}</div>
          </div>
        </div>

        <!-- Attendance Pagi & Malam Status (Pendamping/Keluarga bebas absensi) -->
        <div
          v-if="pass.participant_type === 'PENDAMPING'"
          class="rounded-xl bg-white/10 px-3 py-2.5 text-xs text-[#FDE68A] font-semibold flex items-center justify-between gap-2"
        >
          <span>Status Presensi</span>
          <span class="px-2.5 py-0.5 rounded-lg bg-emerald-500/20 text-emerald-200 font-bold">
            Bebas Absensi (Pendamping)
          </span>
        </div>
        <div v-else class="grid grid-cols-2 gap-2.5">
          <div class="rounded-xl bg-white/10 px-3 py-2 flex items-center justify-between">
            <span class="text-xs font-semibold">Sesi Pagi</span>
            <span v-if="pass.morning_checked_in" class="text-xs font-bold text-emerald-300 flex items-center gap-1">
              <PhCheckCircle :size="15" weight="duotone" /> Hadir
            </span>
            <button
              v-else
              @click="handleQuickSessionCheckIn('MORNING')"
              :disabled="confirmingSession"
              class="px-2 py-0.5 rounded-lg bg-[#F5CB5C] text-[#2B0942] text-[11px] font-bold"
            >
              Absen Pagi
            </button>
          </div>
          <div class="rounded-xl bg-white/10 px-3 py-2 flex items-center justify-between">
            <span class="text-xs font-semibold">Sesi Malam</span>
            <span v-if="pass.night_checked_in" class="text-xs font-bold text-emerald-300 flex items-center gap-1">
              <PhCheckCircle :size="15" weight="duotone" /> Hadir
            </span>
            <button
              v-else
              @click="handleQuickSessionCheckIn('NIGHT')"
              :disabled="confirmingSession"
              class="px-2 py-0.5 rounded-lg bg-[#F5CB5C] text-[#2B0942] text-[11px] font-bold"
            >
              Absen Malam
            </button>
          </div>
        </div>

        <!-- Committee Note if any -->
        <div v-if="pass.committee_notes" class="rounded-xl bg-white/10 px-3 py-2 text-xs text-[#FDE68A] flex items-start gap-2">
          <PhSparkle :size="15" weight="duotone" class="shrink-0 mt-0.5" />
          <span>{{ pass.committee_notes }}</span>
        </div>
        <div v-if="actionErr" class="rounded-xl bg-rose-500/20 border border-rose-300/40 px-3 py-2 text-xs text-rose-100 font-semibold">
          {{ actionErr }}
        </div>
      </div>

      <!-- GajiHub Reminder ONLY for Tim Elok -->
      <div
        v-if="pass.show_gajihub_reminder"
        style="--d: 170ms"
        class="elok-card-in p-3.5 rounded-2xl bg-amber-50 border border-amber-200 text-amber-900 flex items-start gap-2.5 text-xs"
      >
        <PhCheckCircle :size="18" weight="duotone" class="text-amber-600 shrink-0 mt-0.5" />
        <div>
          <div class="font-bold">Pengingat Tim Elok: Jangan Lupa Presensi GajiHub!</div>
          <p class="text-amber-800 mt-0.5">Presensi ElokHub sudah tercatat. Pastikan Anda juga melakukan presensi pagi di aplikasi <strong>GajiHub</strong>.</p>
        </div>
      </div>
        </div>

        <div class="md:col-span-5 space-y-3.5">
      <!-- Room Reveal & Key Handover Card -->
      <div style="--d: 240ms" class="elok-card-in p-4 rounded-2xl bg-white border border-[#DCDFF2] shadow-xs space-y-2.5">
        <div class="flex items-center justify-between">
          <div class="flex items-center gap-2.5">
            <div class="w-9 h-9 rounded-xl bg-[#911CCB]/12 text-[#661190] flex items-center justify-center">
              <PhKey v-if="pass.room_revealed" :size="20" weight="duotone" />
              <PhLockKey v-else :size="20" weight="duotone" />
            </div>
            <div>
              <h2 class="text-sm font-bold text-[#2B0942]">Kamar &amp; Pasangan Kamar</h2>
              <p v-if="!pass.room_revealed" class="text-xs text-[#6B5B7B]">
                Terkunci · Diumumkan saat pembagian kamar (16.50–17.00 WIB)
              </p>
              <p v-else class="text-xs font-semibold text-[#661190]">
                Urut Kamar {{ pass.room_number }}
                <span v-if="pass.physical_room_number"> · No. Kamar {{ pass.physical_room_number }}</span>
              </p>
            </div>
          </div>
        </div>

        <div v-if="pass.room_revealed" class="pt-2 border-t border-[#DCDFF2] space-y-2 text-xs">
          <div class="flex items-center justify-between">
            <span class="text-[#6B5B7B] flex items-center gap-1.5">
              <PhBed :size="15" weight="duotone" class="text-[#911CCB]" /> Tipe Tempat Tidur
            </span>
            <span class="font-bold">{{ pass.bed_type || 'Twin Bed' }}</span>
          </div>
          <div class="flex items-start justify-between gap-2">
            <span class="text-[#6B5B7B] flex items-center gap-1.5 shrink-0">
              <PhUsersThree :size="15" weight="duotone" class="text-[#911CCB]" /> Sekamar Dengan
            </span>
            <span class="font-bold text-right">
              {{ pass.roommates.length ? pass.roommates.join(', ') : 'Single Occupancy' }}
              <span v-if="pass.room_children_count > 0" class="block text-[11px] font-normal text-[#6B5B7B]">
                (+ {{ pass.room_children_count }} anak)
              </span>
            </span>
          </div>
          <div
            v-if="pass.room_handover"
            class="p-2.5 rounded-xl bg-[#F4F2FA] text-[#2B0942] flex items-center justify-between"
          >
            <span class="font-semibold">Status Kunci:</span>
            <span v-if="pass.room_handover.status === 'WAITING'" class="text-amber-700 font-bold">
              Belum Diambil (Ambil di LO Zidhan)
            </span>
            <span v-else-if="pass.room_handover.status === 'HANDED_OVER'" class="text-emerald-700 font-bold">
              Dipegang {{ pass.room_handover.picked_up_by_name }}
            </span>
            <span v-else class="text-[#661190] font-bold">
              Sudah Dikembalikan
            </span>
          </div>
        </div>
      </div>

      <!-- Starter Pack Checklist & Yel-Yel BRIGHT -->
      <div class="p-4 rounded-2xl bg-white border border-[#DCDFF2] shadow-xs space-y-3">
        <div class="flex items-center justify-between">
          <h2 class="text-sm font-bold text-[#2B0942] flex items-center gap-2">
            <PhBagSimple :size="18" weight="duotone" class="text-[#911CCB]" />
            Starter Pack &amp; Dress Code
          </h2>
          <button
            @click="showYelYel = !showYelYel"
            class="px-2.5 py-1 rounded-lg bg-[#F3E8FF] text-[#661190] text-xs font-bold flex items-center gap-1"
          >
            <PhMusicNotes :size="14" weight="duotone" /> Yel-Yel BRIGHT
          </button>
        </div>

        <div v-if="showYelYel" class="p-3 rounded-xl elok-purple-grad text-white text-xs space-y-1">
          <div class="font-bold text-[#FDE68A]">YEL-YEL BRIGHT VERSI LENGKAP</div>
          <p class="leading-relaxed">{{ eventStore.info?.yel_yel_lyrics }}</p>
        </div>

        <div class="space-y-2">
          <label
            v-for="item in starterPack"
            :key="item.key"
            class="flex items-start gap-2.5 text-xs cursor-pointer select-none"
          >
            <input
              type="checkbox"
              :checked="item.checked"
              class="mt-0.5 accent-[#661190] w-4 h-4 rounded"
              @change="toggleChecklist(item.key)"
            />
            <span :class="item.checked ? 'line-through text-[#6B5B7B]' : 'text-[#2B0942]'">
              {{ item.label }}
            </span>
          </label>
        </div>
      </div>
        </div>
      </div>
    </div>

    <!-- Pass could not be loaded (network/server issue): token is kept, offer retry -->
    <div v-else-if="loadErr" class="max-w-md mx-auto mt-16 p-5 rounded-2xl bg-white border border-[#DCDFF2] shadow-xs text-center space-y-3">
      <div class="w-12 h-12 mx-auto rounded-2xl bg-[#F3E8FF] text-[#661190] flex items-center justify-center">
        <PhWifiSlash :size="24" weight="duotone" />
      </div>
      <h2 class="text-sm font-bold text-[#2B0942]">Kartu akses belum bisa dimuat</h2>
      <p class="text-xs text-[#6B5B7B]">{{ loadErr }} Data absen Anda tetap tersimpan di perangkat ini.</p>
      <button
        @click="loadPass"
        :disabled="loadingPass"
        class="px-4 py-2 rounded-xl bg-[#661190] text-white text-xs font-bold inline-flex items-center gap-1.5 disabled:opacity-60"
      >
        <PhArrowClockwise :size="14" weight="bold" :class="loadingPass ? 'animate-spin' : ''" />
        {{ loadingPass ? 'Memuat…' : 'Coba Lagi' }}
      </button>
    </div>
  </div>
</template>
