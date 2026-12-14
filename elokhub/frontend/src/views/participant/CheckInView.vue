<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useParticipantStore } from '../../stores/participant'
import { useEventStore } from '../../stores/event'
import type { ParticipantLookupItem } from '../../types/elok'
import {
  PhQrCode,
  PhMagnifyingGlass,
  PhCheckCircle,
  PhShieldCheck,
  PhSparkle,
  PhArrowRight,
  PhLockKey,
  PhX,
} from '@phosphor-icons/vue'

const router = useRouter()
const participantStore = useParticipantStore()
const eventStore = useEventStore()

const search = ref('')
const list = ref<ParticipantLookupItem[]>([])
const loadingList = ref(true)
const selectedPerson = ref<ParticipantLookupItem | null>(null)
const submitting = ref(false)
const errMsg = ref('')

const checkinEnabled = computed(() => eventStore.info?.checkin_enabled !== false)

const activeSession = computed(() => eventStore.info?.active_checkin_session || 'MORNING')

const activeSessionLabel = computed(() =>
  activeSession.value === 'NIGHT' ? 'Sesi Malam (20.00 WIB)' : 'Sesi Pagi (07.30 WIB)'
)

function isAlreadyCheckedInActiveSession(p: ParticipantLookupItem) {
  return activeSession.value === 'NIGHT' ? p.night_checked_in : p.morning_checked_in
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
  } catch (e: any) {
    errMsg.value = e.message || 'Gagal memuat daftar peserta'
  } finally {
    loadingList.value = false
  }
}

function selectParticipant(p: ParticipantLookupItem) {
  if (!checkinEnabled.value) return
  if (isAlreadyCheckedInActiveSession(p)) return
  selectedPerson.value = p
}

async function confirmCheckIn() {
  if (!selectedPerson.value) return
  submitting.value = true
  errMsg.value = ''
  try {
    await participantStore.selfCheckIn(selectedPerson.value.id)
    selectedPerson.value = null
    router.push('/')
  } catch (e: any) {
    errMsg.value = e.message || 'Gagal mencatat presensi'
  } finally {
    submitting.value = false
  }
}

onMounted(() => {
  loadData()
  eventStore.connectSSE({
    onSettingsUpdated: loadData,
    onAttendanceUpdated: loadData,
  })
})
</script>

<template>
  <div class="min-h-[100dvh] elok-grid-bg text-[#2B0942] px-4 sm:px-6 lg:px-8 pt-5 sm:pt-8 pb-16">
    <div class="max-w-5xl mx-auto grid grid-cols-1 md:grid-cols-12 gap-5 lg:gap-6 items-start">
      <!-- Left Rail (Sticky on Tablet/Laptop/PC) -->
      <div class="md:col-span-5 md:sticky md:top-6 space-y-4">
        <!-- Header Brand -->
        <div class="flex items-center justify-between gap-2">
          <div class="flex items-center gap-2.5 min-w-0">
            <div class="w-10 h-10 rounded-xl elok-purple-grad flex items-center justify-center text-white shadow-sm shrink-0">
              <PhQrCode :size="22" weight="duotone" />
            </div>
            <div class="min-w-0">
              <div class="text-[11px] font-extrabold tracking-wider uppercase text-[#911CCB]">ELOKHUB · PRESENSI</div>
              <h1 class="text-base sm:text-lg font-bold text-[#2B0942] truncate">{{ eventStore.info?.event_title || 'Annual Meeting 2027' }}</h1>
            </div>
          </div>
          <RouterLink
            to="/admin/login"
            class="px-2.5 py-2 rounded-xl bg-white border border-[#DCDFF2] text-xs font-semibold text-[#661190] flex items-center gap-1 shadow-xs shrink-0"
          >
            <PhShieldCheck :size="15" weight="duotone" />
            Panitia
          </RouterLink>
        </div>

        <!-- Active Session Banner -->
        <div class="p-4 rounded-2xl elok-deep-grad text-white shadow-md space-y-1.5">
          <div class="flex items-center justify-between text-xs text-[#E9D5FF] gap-2">
            <span class="flex items-center gap-1.5 font-semibold">
              <PhSparkle :size="15" weight="duotone" class="text-[#FDE68A]" />
              {{ activeSessionLabel }}
            </span>
            <span class="truncate">{{ eventStore.info?.venue_name }}</span>
          </div>
          <p class="text-sm font-bold leading-snug">
            {{ checkinEnabled ? 'Pilih nama karyawan (Tim Elok) di samping/bawah untuk mencatat kehadiran (1x per sesi) dan membuka Kartu Akses. Pendamping/Keluarga tidak perlu absen.' : 'Presensi QR sedang ditutup oleh panitia.' }}
          </p>
        </div>

        <!-- Search Box on Desktop/Tablet inside left rail -->
        <div v-if="checkinEnabled" class="relative">
          <PhMagnifyingGlass :size="18" weight="duotone" class="absolute left-3.5 top-1/2 -translate-y-1/2 text-[#911CCB]" />
          <input
            v-model="search"
            type="text"
            placeholder="Cari nama karyawan atau divisi..."
            class="w-full pl-10 pr-4 py-3 rounded-2xl bg-white border border-[#DCDFF2] text-sm focus:outline-none focus:border-[#911CCB] shadow-xs"
          />
        </div>

        <div v-if="errMsg" class="p-3 rounded-xl bg-rose-50 border border-rose-200 text-rose-700 text-xs font-semibold">
          {{ errMsg }}
        </div>
      </div>

      <!-- Right Column: Closed Notice or Participant Grid -->
      <div class="md:col-span-7">
        <!-- Closed Check-In Notice -->
        <div
          v-if="!checkinEnabled"
          class="p-6 rounded-3xl bg-white border border-[#DCDFF2] text-center space-y-2.5 shadow-xs"
        >
          <div class="w-12 h-12 rounded-2xl bg-[#F3E8FF] text-[#661190] mx-auto flex items-center justify-center">
            <PhLockKey :size="24" weight="duotone" />
          </div>
          <h2 class="text-sm font-extrabold text-[#2B0942]">Presensi QR Ditutup Sementara</h2>
          <p class="text-xs text-[#6B5B7B] leading-relaxed">
            Pendaftaran presensi melalui QR umum saat ini sedang ditutup oleh panitia. Jika baru tiba di lokasi, silakan hubungi petugas LO di meja registrasi.
          </p>
        </div>

        <template v-else>
          <!-- Participant List -->
          <div v-if="loadingList" class="text-center py-10 text-xs text-[#6B5B7B]">
            Memuat daftar peserta...
          </div>

          <div v-else class="grid grid-cols-1 sm:grid-cols-2 md:grid-cols-1 lg:grid-cols-2 gap-2.5">
            <button
              v-for="(p, idx) in filteredList"
              :key="p.id"
              @click="selectParticipant(p)"
              :disabled="isAlreadyCheckedInActiveSession(p)"
              :style="{ '--d': `${Math.min(idx * 35, 320)}ms` }"
              class="elok-card-in w-full text-left p-3.5 rounded-2xl border transition-all flex items-center justify-between gap-3 shadow-xs"
              :class="
                isAlreadyCheckedInActiveSession(p)
                  ? 'bg-white/60 border-[#DCDFF2] opacity-75 cursor-not-allowed'
                  : 'bg-white border-[#DCDFF2] hover:border-[#911CCB] active:scale-[0.99]'
              "
            >
              <div class="min-w-0">
                <div class="font-bold text-sm text-[#2B0942] truncate">{{ p.full_name }}</div>
                <div class="text-xs text-[#6B5B7B] truncate mt-0.5">
                  {{ p.division }} <span v-if="p.role_title">· {{ p.role_title }}</span>
                </div>
              </div>
              <div class="flex items-center gap-1.5 shrink-0">
                <span
                  v-if="p.morning_checked_in"
                  class="px-2 py-0.5 rounded-full bg-emerald-50 text-emerald-700 text-[11px] font-semibold flex items-center gap-1"
                >
                  <PhCheckCircle :size="13" weight="duotone" /> Pagi
                </span>
                <span
                  v-if="p.night_checked_in"
                  class="px-2 py-0.5 rounded-full bg-[#F3E8FF] text-[#661190] text-[11px] font-semibold flex items-center gap-1"
                >
                  <PhCheckCircle :size="13" weight="duotone" /> Malam
                </span>
                <span
                  v-if="isAlreadyCheckedInActiveSession(p)"
                  class="px-2 py-0.5 rounded-full bg-[#EDEAF5] text-[#6B5B7B] text-[10px] font-bold"
                >
                  Terkunci
                </span>
                <PhArrowRight v-else :size="16" weight="bold" class="text-[#911CCB]" />
              </div>
            </button>
          </div>
        </template>
      </div>
    </div>

    <!-- Confirmation Modal -->
    <Transition name="elok-modal">
      <div
        v-if="selectedPerson"
        class="fixed inset-0 z-50 bg-[#2B0942]/50 backdrop-blur-xs flex items-end sm:items-center justify-center p-4"
      >
      <div class="w-full max-w-sm rounded-3xl bg-white p-5 space-y-4 shadow-xl border border-[#DCDFF2]">
        <div class="flex items-start justify-between gap-2">
          <div>
            <div class="text-xs font-bold uppercase tracking-wider text-[#911CCB]">Konfirmasi Identitas</div>
            <h2 class="text-lg font-bold text-[#2B0942] mt-0.5">{{ selectedPerson.full_name }}</h2>
            <p class="text-xs text-[#6B5B7B]">{{ selectedPerson.division }} · {{ selectedPerson.role_title || selectedPerson.participant_type }}</p>
          </div>
          <button @click="selectedPerson = null" class="p-1.5 rounded-xl bg-[#F4F2FA] text-[#6B5B7B]">
            <PhX :size="18" weight="bold" />
          </button>
        </div>

        <p class="text-xs text-[#6B5B7B] bg-[#F4F2FA] p-3 rounded-xl leading-relaxed">
          Dengan menekan tombol di bawah, kehadiran Anda pada <strong>{{ activeSessionLabel }}</strong> akan dicatat (1x per sesi) dan HP ini otomatis tersambung sebagai kartu akses Anda.
        </p>

        <div class="flex gap-2.5">
          <button
            @click="selectedPerson = null"
            class="flex-1 py-3 rounded-xl border border-[#DCDFF2] text-xs font-bold text-[#6B5B7B]"
          >
            Batal
          </button>
          <button
            @click="confirmCheckIn"
            :disabled="submitting"
            class="flex-2 py-3 px-4 rounded-xl elok-purple-grad text-white text-xs font-bold shadow-md disabled:opacity-60"
          >
            {{ submitting ? 'Menyimpan...' : 'Ya, Masuk & Absen' }}
          </button>
        </div>
      </div>
      </div>
    </Transition>
  </div>
</template>
