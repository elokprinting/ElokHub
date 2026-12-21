<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRouter, RouterLink } from 'vue-router'
import { useParticipantStore } from '../../stores/participant'
import { useEventStore } from '../../stores/event'
import { useTheme } from '../../composables/useTheme'
import KestrelWorld3D from '../../components/KestrelWorld3D.vue'
import type { ParticipantLookupItem } from '../../types/elok'
import {
  PhMagnifyingGlass,
  PhCheckCircle,
  PhShieldCheck,
  PhSparkle,
  PhArrowRight,
  PhLockKey,
  PhX,
  PhUserList,
  PhHandSwipeLeft,
  PhSun,
  PhMoon,
} from '@phosphor-icons/vue'

const router = useRouter()
const participantStore = useParticipantStore()
const eventStore = useEventStore()
const { theme, isDark, toggleTheme } = useTheme()

const search = ref('')
const list = ref<ParticipantLookupItem[]>([])
const loadingList = ref(true)
const showPicker = ref(false)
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
    showPicker.value = false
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
  <div
    class="relative min-h-[100dvh] w-full overflow-hidden transition-colors duration-300"
    :class="isDark ? 'text-slate-100 kestrel-sky-bg' : 'text-[#2B0942] kestrel-sky-light'"
  >
    <!-- FULL-SCREEN 12-FLOOR 3D ASTON JAMBI HOTEL EXTERIOR (Unobstructed by default!) -->
    <KestrelWorld3D
      mode="gedung"
      :floor="2"
      :auto-rotate="!showPicker"
      :hide-pins="true"
      :theme="theme"
    />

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

    <!-- COMPACT BOTTOM LAUNCHER BAR (Keeps full 12-floor 3D Aston building visible on mobile & desktop!) -->
    <Transition name="elok-reveal">
      <section
        v-if="!showPicker"
        class="fixed inset-x-3 bottom-4 sm:inset-x-auto sm:left-6 sm:bottom-7 sm:w-[410px] z-20 space-y-2.5 pointer-events-none"
      >
        <div
          class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-full text-[10px] font-bold tracking-[0.12em] uppercase"
          :class="isDark ? 'kestrel-glass-soft text-zinc-300' : 'kestrel-glass-soft-light text-[#2B0942]'"
        >
          <PhHandSwipeLeft
            :size="13"
            weight="duotone"
            :class="isDark ? 'text-[#FFCB80]' : 'text-[#661190]'"
          />
          Geser layar untuk putar gedung 3D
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
              {{ eventStore.info?.venue_name || 'Aston Jambi · 12 Lantai' }}
            </div>
            <h1
              class="text-sm sm:text-base font-extrabold truncate mt-0.5"
              :class="isDark ? 'text-white' : 'text-[#2B0942]'"
            >
              {{ eventStore.info?.event_title || 'Annual Meeting Elok 2027' }}
            </h1>
            <p
              class="text-[11px] truncate mt-0.5"
              :class="isDark ? 'text-zinc-400' : 'text-[#6B5B7B]'"
            >
              {{ checkinEnabled ? 'Ketuk Pilih Nama untuk absen & masuk 3D' : 'Presensi sedang ditutup oleh panitia' }}
            </p>
          </div>

          <button
            v-if="checkinEnabled"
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
            <PhLockKey :size="14" weight="duotone" />
            Ditutup
          </span>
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
                {{ checkinEnabled ? 'Pilih Nama Anda' : 'Presensi Ditutup' }}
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
          <div v-if="checkinEnabled" class="relative shrink-0">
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

          <!-- Closed Check-in Notice -->
          <div
            v-if="!checkinEnabled"
            class="flex-1 flex flex-col items-center justify-center text-center p-5 space-y-2"
          >
            <div
              class="w-12 h-12 rounded-2xl flex items-center justify-center"
              :class="isDark ? 'bg-white/8 text-[#FFCB80]' : 'bg-[#F3E8FF] text-[#661190]'"
            >
              <PhLockKey :size="24" weight="duotone" />
            </div>
            <div class="text-sm font-extrabold">Presensi Sedang Ditutup</div>
            <p class="text-xs" :class="isDark ? 'text-zinc-400' : 'text-[#6B5B7B]'">
              Silakan hubungi LO di meja registrasi.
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
                :disabled="isAlreadyCheckedInActiveSession(p)"
                class="w-full text-left px-3.5 py-2.5 rounded-2xl border transition-all flex items-center justify-between gap-2.5"
                :class="
                  isAlreadyCheckedInActiveSession(p)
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
                    v-if="isAlreadyCheckedInActiveSession(p)"
                    class="px-2 py-0.5 rounded-full text-[10px] font-bold"
                    :class="isDark ? 'bg-white/10 text-zinc-400' : 'bg-[#EDEAF5] text-[#6B5B7B]'"
                  >
                    Terkunci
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
  </div>
</template>
