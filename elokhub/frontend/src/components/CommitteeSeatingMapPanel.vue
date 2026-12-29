<script setup lang="ts">
import { ref, computed, defineAsyncComponent, watch } from 'vue'
import { useAdminStore } from '../stores/admin'
import { useEventStore } from '../stores/event'
import { usePanitiaTheme } from '../composables/useTheme'
import type { SeatAttendanceEntry } from './KestrelWorld3D.vue'
import {
  PhArrowClockwise,
  PhCheckCircle,
  PhCube,
  PhUserCheck,
  PhUsers,
  PhX,
} from '@phosphor-icons/vue'

const KestrelWorld3D = defineAsyncComponent(() => import('./KestrelWorld3D.vue'))

const props = withDefaults(
  defineProps<{
    divisionFilter?: string
    heightClass?: string
  }>(),
  {
    divisionFilter: 'ALL',
    heightClass: 'h-[430px] sm:h-[500px]',
  }
)

const emit = defineEmits<{
  (e: 'notify', msg: string, isError?: boolean): void
}>()

const adminStore = useAdminStore()
const eventStore = useEventStore()
const panitiaTheme = usePanitiaTheme()

const worldRef = ref<any>(null)
const sessionMode = ref<'MORNING' | 'NIGHT'>(
  eventStore.info?.active_checkin_session === 'NIGHT' ? 'NIGHT' : 'MORNING'
)
const statusFilter = ref<'ALL' | 'ATTENDED' | 'ABSENT'>('ALL')
const selectedPinId = ref('')
const togglingId = ref<number | null>(null)

watch(
  () => eventStore.info?.active_checkin_session,
  (next) => {
    if (next === 'NIGHT' || next === 'MORNING') {
      sessionMode.value = next
    }
  }
)

const SEAT_REGEX = /\b(D0[1-6]|L(?:0[1-9]|10)|R0[1-9]|OP01|P0[1-5]|MC01)\b/i

function extractSeatCode(tableLabel?: string | null): string {
  const m = String(tableLabel || '').match(SEAT_REGEX)
  return m ? m[1]!.toUpperCase() : ''
}

interface MappedSeatRecord extends SeatAttendanceEntry {
  participant: any
}

const mappedSeats = computed<MappedSeatRecord[]>(() => {
  const out: MappedSeatRecord[] = []
  for (const p of adminStore.participants) {
    if (p.participant_type === 'PENDAMPING') continue
    const code = extractSeatCode(p.table_label)
    if (!code) continue
    const divMatches =
      !props.divisionFilter || props.divisionFilter === 'ALL' || p.division === props.divisionFilter
    const checkedIn =
      sessionMode.value === 'NIGHT' ? Boolean(p.night_checked_in) : Boolean(p.morning_checked_in)
    const statusMatches =
      statusFilter.value === 'ALL' ||
      (statusFilter.value === 'ATTENDED' && checkedIn) ||
      (statusFilter.value === 'ABSENT' && !checkedIn)

    out.push({
      seatCode: code,
      fullName: p.full_name,
      division: p.division,
      gender: p.gender === 'P' ? 'P' : 'L',
      checkedIn,
      participantId: p.id,
      visible: divMatches && statusMatches,
      participant: p,
    })
  }
  return out
})

const attendanceOverlay = computed<SeatAttendanceEntry[]>(() =>
  mappedSeats.value.map(({ participant: _p, ...entry }) => entry)
)

const stats = computed(() => {
  const activeList = mappedSeats.value.filter(
    (s) =>
      !props.divisionFilter ||
      props.divisionFilter === 'ALL' ||
      s.division === props.divisionFilter
  )
  const total = activeList.length
  const attended = activeList.filter((s) => s.checkedIn).length
  const absent = Math.max(0, total - attended)
  const pct = total ? Math.round((attended / total) * 100) : 0
  return { total, attended, absent, pct }
})

const selectedRecord = computed<MappedSeatRecord | null>(() => {
  if (!selectedPinId.value.startsWith('SEAT_')) return null
  const code = selectedPinId.value.slice(5).toUpperCase()
  return mappedSeats.value.find((s) => s.seatCode === code) || null
})

function handleSelectPin(pinId: string) {
  selectedPinId.value = pinId
}

async function toggleSelectedAttendance() {
  const rec = selectedRecord.value
  if (!rec || togglingId.value) return
  togglingId.value = rec.participant.id
  try {
    await adminStore.toggleAttendance(rec.participant.id, sessionMode.value, !rec.checkedIn)
    emit(
      'notify',
      `${rec.seatCode} · ${rec.fullName}: ${!rec.checkedIn ? 'Ditandai HADIR' : 'Status hadir dibatalkan'}`
    )
  } catch (e: any) {
    emit('notify', e?.message || 'Gagal memperbarui status absen', true)
  } finally {
    togglingId.value = null
  }
}
</script>

<template>
  <div class="space-y-2.5 text-xs">
    <!-- Controls & Live Attendance Summary Bar -->
    <div class="flex flex-wrap items-center justify-between gap-2 px-1">
      <div class="flex flex-wrap items-center gap-1.5">
        <span class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-lg bg-emerald-100 text-emerald-800 font-extrabold text-[11px]">
          <PhUserCheck weight="duotone" class="w-3.5 h-3.5" />
          Hadir: <span class="tabular-nums">{{ stats.attended }}/{{ stats.total }}</span> ({{ stats.pct }}%)
        </span>
        <span class="inline-flex items-center gap-1 px-2 py-1 rounded-lg bg-[#F4F2FA] border border-[#DCDFF2] text-[#6B5B7B] font-bold text-[11px]">
          <PhUsers weight="duotone" class="w-3.5 h-3.5" />
          Belum: <span class="tabular-nums">{{ stats.absent }}</span>
        </span>
      </div>

      <div class="flex flex-wrap items-center gap-1.5">
        <!-- Session toggle -->
        <div class="inline-flex rounded-lg border border-[#DCDFF2] bg-[#F4F2FA] p-0.5 text-[10px] font-bold">
          <button
            type="button"
            class="px-2 py-1 rounded-md transition-colors"
            :class="sessionMode === 'MORNING' ? 'bg-[#661190] text-white' : 'text-[#6B5B7B]'"
            @click="sessionMode = 'MORNING'"
          >
            Sesi Pagi
          </button>
          <button
            type="button"
            class="px-2 py-1 rounded-md transition-colors"
            :class="sessionMode === 'NIGHT' ? 'bg-[#661190] text-white' : 'text-[#6B5B7B]'"
            @click="sessionMode = 'NIGHT'"
          >
            Sesi Malam
          </button>
        </div>

        <!-- Pin status filter -->
        <div class="inline-flex rounded-lg border border-[#DCDFF2] bg-[#F4F2FA] p-0.5 text-[10px] font-bold">
          <button
            v-for="opt in [
              { id: 'ALL', label: 'Semua' },
              { id: 'ATTENDED', label: 'Hadir' },
              { id: 'ABSENT', label: 'Belum' },
            ]"
            :key="opt.id"
            type="button"
            class="px-2 py-1 rounded-md transition-colors"
            :class="statusFilter === opt.id ? 'bg-[#661190] text-white' : 'text-[#6B5B7B]'"
            @click="statusFilter = opt.id as any"
          >
            {{ opt.label }}
          </button>
        </div>

        <button
          type="button"
          class="px-2 py-1 rounded-lg bg-[#F4F2FA] border border-[#DCDFF2] font-bold text-[10px] flex items-center gap-1"
          title="Reset posisi kamera 3D"
          @click="worldRef?.resetCameraToFront()"
        >
          <PhArrowClockwise weight="bold" class="w-3 h-3" /> Reset
        </button>
      </div>
    </div>

    <!-- Embedded 3D Ballroom Live Attendance Viewport (Always Full Crisp Quality!) -->
    <div
      class="relative w-full rounded-xl overflow-hidden border border-[#DCDFF2] shadow-inner"
      :class="heightClass"
    >
      <KestrelWorld3D
        ref="worldRef"
        mode="ballroom"
        :floor="2"
        :embedded="true"
        :kit-outfit="sessionMode === 'NIGHT' ? 'malam' : 'pagi'"
        :attendance-overlay="attendanceOverlay"
        :selected-pin-id="selectedPinId"
        :theme="panitiaTheme.theme.value"
        @select-pin="handleSelectPin"
      />

      <!-- Compact Legend Overlay (Top-Left) -->
      <div
        class="pointer-events-none absolute top-2.5 left-2.5 z-20 px-2.5 py-1.5 rounded-xl text-[10px] font-bold flex flex-wrap items-center gap-2.5 shadow-lg"
        :class="
          panitiaTheme.isDark.value
            ? 'bg-[#0F131D]/85 text-zinc-200 border border-white/10'
            : 'bg-white/90 text-[#111318] border border-slate-200'
        "
      >
        <span class="inline-flex items-center gap-1">
          <PhCube weight="duotone" class="w-3.5 h-3.5 text-emerald-500" />
          Khusus Panitia · Live Absen
        </span>
        <span class="inline-flex items-center gap-1">
          <span class="w-2 h-2 rounded-full bg-emerald-500"></span> Hadir (+ Avatar)
        </span>
        <span class="inline-flex items-center gap-1">
          <span class="w-2 h-2 rounded-full bg-slate-400"></span> Belum
        </span>
      </div>

      <!-- Selected Seat Quick Action Bar (Bottom) -->
      <Transition name="elok-reveal">
        <div
          v-if="selectedRecord"
          class="absolute bottom-2.5 left-2.5 right-2.5 sm:left-auto sm:right-3 sm:w-80 z-20 rounded-xl p-3 border shadow-2xl flex items-center justify-between gap-2.5"
          :class="
            panitiaTheme.isDark.value
              ? 'bg-[#121622]/95 border-white/15 text-zinc-100'
              : 'bg-white/95 border-slate-200 text-[#111318]'
          "
        >
          <div class="min-w-0 flex-1">
            <div class="flex items-center gap-1.5">
              <span
                class="px-1.5 py-0.5 rounded text-[10px] font-black"
                :class="
                  selectedRecord.checkedIn
                    ? 'bg-emerald-600 text-white'
                    : 'bg-slate-600 text-white'
                "
              >
                {{ selectedRecord.seatCode }}
              </span>
              <span class="font-extrabold text-xs truncate">{{ selectedRecord.fullName }}</span>
            </div>
            <div class="text-[10px] opacity-75 truncate mt-0.5">
              {{ selectedRecord.division || 'Peserta' }} ·
              {{ selectedRecord.checkedIn ? `Sudah Absen (${sessionMode === 'NIGHT' ? 'Malam' : 'Pagi'})` : 'Belum Absen' }}
            </div>
          </div>

          <div class="flex items-center gap-1.5 shrink-0">
            <button
              type="button"
              :disabled="togglingId === selectedRecord.participant.id"
              class="px-2.5 py-1.5 rounded-lg text-[10px] font-extrabold flex items-center gap-1 disabled:opacity-60"
              :class="
                selectedRecord.checkedIn
                  ? 'bg-rose-600 hover:bg-rose-700 text-white'
                  : 'bg-emerald-600 hover:bg-emerald-700 text-white'
              "
              @click="toggleSelectedAttendance"
            >
              <PhCheckCircle weight="fill" class="w-3.5 h-3.5" />
              {{ selectedRecord.checkedIn ? 'Batalkan' : 'Tandai Hadir' }}
            </button>
            <button
              type="button"
              class="p-1.5 rounded-lg opacity-75 hover:opacity-100"
              @click="selectedPinId = ''"
            >
              <PhX weight="bold" class="w-3.5 h-3.5" />
            </button>
          </div>
        </div>
      </Transition>
    </div>
  </div>
</template>
