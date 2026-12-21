<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import { useAdminStore } from '../stores/admin'
import {
  PhBellRinging,
  PhPaperPlaneRight,
  PhX,
  PhUsers,
  PhWarning,
  PhCheckCircle,
  PhClockCounterClockwise,
} from '@phosphor-icons/vue'

const props = withDefaults(
  defineProps<{
    open: boolean
    sentBy?: string
    presetParticipant?: { id: number; full_name: string; division?: string } | null
  }>(),
  {
    sentBy: 'Panitia',
    presetParticipant: null,
  }
)

const emit = defineEmits<{
  (e: 'close'): void
  (e: 'notify', msg: string, isErr?: boolean): void
}>()

const adminStore = useAdminStore()

const targetType = ref<'ALL' | 'UNCHECKED' | 'DIVISION' | 'PARTICIPANT'>('ALL')
const selectedDivision = ref('')
const selectedParticipantIds = ref<number[]>([])
const participantSearch = ref('')
const title = ref('Panggilan Elok 2027')
const body = ref('')
const urgent = ref(true)
const sending = ref(false)

const statusData = ref<{
  total_subscriptions: number
  unique_participants: number
  subscribed_participant_ids: number[]
  sse_clients: number
  recent_logs: any[]
}>({
  total_subscriptions: 0,
  unique_participants: 0,
  subscribed_participant_ids: [],
  sse_clients: 0,
  recent_logs: [],
})

const QUICK_PRESETS = [
  {
    label: 'Ke Ballroom',
    title: 'Segera ke Ballroom',
    body: 'Sesi segera dimulai. Mohon segera menuju Ballroom Meeting sekarang juga.',
  },
  {
    label: '5 Menit Lagi',
    title: '5 Menit Lagi Mulai',
    body: 'Agenda berikutnya dimulai 5 menit lagi. Mohon kembali ke tempat duduk.',
  },
  {
    label: 'Belum Absen',
    title: 'Pengingat Presensi',
    body: 'Anda terdeteksi belum absen sesi aktif. Silakan buka ElokHub & konfirmasi kehadiran.',
  },
  {
    label: 'Foto Bersama',
    title: 'Kumpul Foto Bersama',
    body: 'Seluruh tim dimohon segera merapat ke depan panggung untuk sesi foto bersama.',
  },
  {
    label: 'Ambil Kunci',
    title: 'Pembagian Kunci Kamar',
    body: 'Daftar kamar sudah dibuka! Silakan cek pasangan kamar dan ambil kunci di meja LO.',
  },
]

const divisions = computed(() => {
  const s = new Set<string>()
  for (const p of adminStore.participants) {
    if (p.division) s.add(p.division)
  }
  return Array.from(s).sort()
})

const subscribedSet = computed(() => new Set(statusData.value.subscribed_participant_ids || []))

const filteredParticipants = computed(() => {
  const q = participantSearch.value.trim().toLowerCase()
  return adminStore.participants.filter((p) => {
    if (!q) return true
    return (
      p.full_name?.toLowerCase().includes(q) ||
      p.division?.toLowerCase().includes(q)
    )
  })
})

function applyPreset(p: { title: string; body: string; label: string }) {
  title.value = p.title
  body.value = p.body
  if (p.label === 'Belum Absen' && targetType.value === 'ALL') {
    targetType.value = 'UNCHECKED'
  }
}

function toggleParticipantPick(id: number) {
  if (selectedParticipantIds.value.includes(id)) {
    selectedParticipantIds.value = selectedParticipantIds.value.filter((x) => x !== id)
  } else {
    selectedParticipantIds.value = [...selectedParticipantIds.value, id]
  }
}

async function loadStatus() {
  try {
    if (adminStore.participants.length === 0) {
      await adminStore.fetchParticipants().catch(() => {})
    }
    statusData.value = await adminStore.fetchPushStatus()
    if (!selectedDivision.value && divisions.value.length > 0) {
      selectedDivision.value = divisions.value[0]
    }
  } catch {
    // non-fatal
  }
}

async function handleSend() {
  if (!body.value.trim()) {
    emit('notify', 'Isi pesan notifikasi wajib diisi', true)
    return
  }
  if (targetType.value === 'DIVISION' && !selectedDivision.value) {
    emit('notify', 'Pilih divisi tujuan', true)
    return
  }
  if (targetType.value === 'PARTICIPANT' && selectedParticipantIds.value.length === 0) {
    emit('notify', 'Pilih minimal 1 peserta tujuan', true)
    return
  }

  sending.value = true
  try {
    const res = await adminStore.sendPushNotification({
      title: title.value.trim() || 'Panggilan Elok 2027',
      body: body.value.trim(),
      target_type: targetType.value,
      target_value: targetType.value === 'DIVISION' ? selectedDivision.value : '',
      participant_ids: targetType.value === 'PARTICIPANT' ? selectedParticipantIds.value : [],
      urgent: urgent.value,
      sent_by: props.sentBy,
    })
    emit('notify', res.message || 'Notifikasi push terkirim!')
    body.value = ''
    await loadStatus()
  } catch (e: any) {
    emit('notify', e?.message || 'Gagal mengirim notifikasi push', true)
  } finally {
    sending.value = false
  }
}

watch(
  () => props.open,
  (isOpen) => {
    if (!isOpen) return
    loadStatus()
    if (props.presetParticipant) {
      targetType.value = 'PARTICIPANT'
      selectedParticipantIds.value = [props.presetParticipant.id]
      title.value = `Panggilan untuk ${props.presetParticipant.full_name}`
      body.value = `Halo ${props.presetParticipant.full_name}, dimohon segera merapat ke Ballroom ya!`
      urgent.value = true
    } else if (targetType.value === 'PARTICIPANT' && selectedParticipantIds.value.length === 0) {
      targetType.value = 'ALL'
    }
  }
)
</script>

<template>
  <div
    v-if="open"
    class="fixed inset-0 z-50 bg-black/55 backdrop-blur-xs flex items-center justify-center p-3 sm:p-4 text-xs"
    @click.self="emit('close')"
  >
    <div class="w-full max-w-2xl max-h-[90dvh] rounded-2xl bg-white border border-[#DCDFF2] shadow-2xl flex flex-col overflow-hidden">
      <!-- Header -->
      <div class="px-4 py-3 border-b border-[#DCDFF2] flex items-center justify-between gap-2 shrink-0">
        <div class="flex items-center gap-2">
          <div class="w-7 h-7 rounded-lg elok-purple-grad text-white flex items-center justify-center">
            <PhBellRinging weight="duotone" class="w-4 h-4" />
          </div>
          <h3 class="text-sm font-extrabold">Kirim Notif Push</h3>
        </div>
        <div class="flex items-center gap-2">
          <span class="px-2 py-0.5 rounded-lg bg-emerald-100 text-emerald-800 font-bold text-[10px] flex items-center gap-1">
            <PhCheckCircle weight="duotone" class="w-3 h-3" /> {{ statusData.total_subscriptions }} HP Push · {{ statusData.sse_clients }} Online
          </span>
          <button type="button" class="p-1.5 rounded-lg bg-[#F4F2FA]" @click="emit('close')">
            <PhX weight="bold" class="w-4 h-4" />
          </button>
        </div>
      </div>

      <!-- Body -->
      <div class="flex-1 overflow-y-auto p-4 grid grid-cols-1 md:grid-cols-12 gap-3">
        <!-- Left: Compose & Target -->
        <div class="md:col-span-7 space-y-2.5">
          <!-- Target Tabs -->
          <div class="grid grid-cols-4 gap-1">
            <button
              v-for="t in [
                { id: 'ALL', label: 'Semua' },
                { id: 'UNCHECKED', label: 'Belum Absen' },
                { id: 'DIVISION', label: 'Divisi' },
                { id: 'PARTICIPANT', label: 'Personal' },
              ]"
              :key="t.id"
              type="button"
              class="py-1.5 px-1 rounded-lg font-extrabold text-[11px] border transition-colors"
              :class="targetType === t.id ? 'bg-[#661190] text-white border-[#661190]' : 'bg-[#F4F2FA] text-[#6B5B7B] border-[#DCDFF2]'"
              @click="targetType = t.id as any"
            >
              {{ t.label }}
            </button>
          </div>

          <!-- Division Selector -->
          <select
            v-if="targetType === 'DIVISION'"
            v-model="selectedDivision"
            class="w-full p-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2] font-bold"
          >
            <option v-for="div in divisions" :key="div" :value="div">{{ div }}</option>
          </select>

          <!-- Participant Multi-Picker -->
          <div v-else-if="targetType === 'PARTICIPANT'" class="p-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2] space-y-1.5">
            <div class="flex items-center justify-between gap-2">
              <input
                v-model="participantSearch"
                type="text"
                placeholder="Cari nama peserta..."
                class="flex-1 px-2 py-1 rounded-lg bg-white border border-[#DCDFF2]"
              />
              <span class="font-extrabold text-[#661190] text-[10px] shrink-0">
                {{ selectedParticipantIds.length }} dipilih
              </span>
            </div>
            <div class="max-h-32 overflow-y-auto space-y-1 pr-0.5">
              <label
                v-for="p in filteredParticipants"
                :key="p.id"
                class="flex items-center justify-between gap-2 px-2 py-1 rounded-lg bg-white border cursor-pointer"
                :class="selectedParticipantIds.includes(p.id) ? 'border-[#911CCB] bg-[#F3E8FF]/60' : 'border-[#DCDFF2]'"
              >
                <span class="flex items-center gap-1.5 min-w-0">
                  <input
                    type="checkbox"
                    :checked="selectedParticipantIds.includes(p.id)"
                    class="accent-[#661190]"
                    @change="toggleParticipantPick(p.id)"
                  />
                  <span class="font-bold truncate">{{ p.full_name }}</span>
                </span>
                <span class="text-[10px] flex items-center gap-1 shrink-0">
                  <span v-if="subscribedSet.has(p.id)" class="px-1.5 py-0.5 rounded bg-emerald-100 text-emerald-800 font-bold">Push</span>
                  <span class="text-[#6B5B7B]">{{ p.division }}</span>
                </span>
              </label>
            </div>
          </div>

          <!-- Quick Presets -->
          <div class="flex flex-wrap gap-1">
            <button
              v-for="pre in QUICK_PRESETS"
              :key="pre.label"
              type="button"
              class="px-2 py-1 rounded-lg bg-[#F4F2FA] hover:bg-[#F3E8FF] border border-[#DCDFF2] text-[#661190] font-bold text-[10px]"
              @click="applyPreset(pre)"
            >
              {{ pre.label }}
            </button>
          </div>

          <!-- Title & Body -->
          <input
            v-model="title"
            type="text"
            placeholder="Judul notifikasi..."
            class="w-full p-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2] font-bold"
          />
          <textarea
            v-model="body"
            rows="3"
            placeholder="Tulis pesan panggilan / pengingat..."
            class="w-full p-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]"
          ></textarea>

          <div class="flex items-center justify-between gap-2">
            <label class="flex items-center gap-1.5 font-bold cursor-pointer">
              <input v-model="urgent" type="checkbox" class="accent-[#661190]" />
              <PhWarning weight="duotone" class="w-3.5 h-3.5 text-amber-500" />
              <span>Prioritas Tinggi (Bunyi &amp; Getar)</span>
            </label>
            <button
              type="button"
              :disabled="sending || !body.trim()"
              class="px-4 py-2 rounded-xl elok-purple-grad text-white font-extrabold flex items-center gap-1.5 disabled:opacity-50"
              @click="handleSend"
            >
              <PhPaperPlaneRight weight="bold" class="w-3.5 h-3.5" />
              {{ sending ? 'Mengirim...' : 'Kirim' }}
            </button>
          </div>
        </div>

        <!-- Right: Recent Dispatch History -->
        <div class="md:col-span-5 bg-[#F4F2FA] rounded-xl border border-[#DCDFF2] p-2.5 flex flex-col min-h-[200px] max-h-[340px]">
          <div class="font-extrabold text-[11px] text-[#6B5B7B] uppercase tracking-wider flex items-center gap-1 mb-2 shrink-0">
            <PhClockCounterClockwise weight="bold" class="w-3.5 h-3.5" /> Riwayat Terkirim
          </div>
          <div v-if="!statusData.recent_logs.length" class="flex-1 flex items-center justify-center text-center text-[#6B5B7B] p-4">
            Belum ada notifikasi terkirim.
          </div>
          <div v-else class="flex-1 overflow-y-auto space-y-1.5 pr-0.5">
            <div
              v-for="lg in statusData.recent_logs"
              :key="lg.id"
              class="p-2 rounded-lg bg-white border border-[#DCDFF2] space-y-0.5"
            >
              <div class="flex items-center justify-between gap-1 text-[10px]">
                <span class="px-1.5 py-0.5 rounded bg-[#F3E8FF] text-[#661190] font-extrabold truncate flex items-center gap-1">
                  <PhUsers weight="duotone" class="w-3 h-3 shrink-0" /> {{ lg.target_label }}
                </span>
                <span class="text-emerald-700 font-bold shrink-0">{{ lg.push_delivered }}/{{ lg.push_total }} HP</span>
              </div>
              <div class="font-extrabold text-[11px] truncate">{{ lg.title }}</div>
              <div class="text-[10px] text-[#6B5B7B] line-clamp-2">{{ lg.body }}</div>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>
