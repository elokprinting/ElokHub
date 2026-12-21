<script setup lang="ts">
import { ref, watch } from 'vue'
import { useAdminStore } from '../stores/admin'
import {
  PhBellRinging,
  PhPaperPlaneRight,
  PhPlus,
  PhX,
} from '@phosphor-icons/vue'

interface PushPreset {
  id: string
  label: string
  title: string
  body: string
}

const PRESETS_STORAGE_KEY = 'elokhub_push_presets_v1'

const DEFAULT_PRESETS: PushPreset[] = [
  {
    id: 'berkumpul',
    label: 'Berkumpul',
    title: 'Waktunya Berkumpul',
    body: 'Dimohon seluruh tim segera berkumpul di Ballroom Meeting sekarang.',
  },
  {
    id: 'sholat',
    label: 'Sholat',
    title: 'Waktunya Sholat',
    body: 'Sesi jeda ibadah. Silakan melaksanakan sholat, lalu kembali tepat waktu.',
  },
  {
    id: 'makan',
    label: 'Makan',
    title: 'Waktunya Makan',
    body: 'Hidangan sudah siap di Ruang Makan Lantai 1. Silakan menuju area makan.',
  },
  {
    id: 'ballroom',
    label: 'Masuk Ballroom',
    title: 'Sesi Segera Mulai',
    body: 'Agenda dimulai 5 menit lagi. Mohon segera masuk dan duduk di Ballroom.',
  },
  {
    id: 'foto',
    label: 'Foto Bersama',
    title: 'Foto Bersama',
    body: 'Seluruh peserta dimohon merapat ke depan panggung untuk foto bersama.',
  },
]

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

function loadPresets(): PushPreset[] {
  try {
    const raw = localStorage.getItem(PRESETS_STORAGE_KEY)
    if (raw) {
      const parsed = JSON.parse(raw)
      if (Array.isArray(parsed) && parsed.length > 0) return parsed
    }
  } catch {
    // ignore
  }
  return [...DEFAULT_PRESETS]
}

function savePresets(list: PushPreset[]) {
  try {
    localStorage.setItem(PRESETS_STORAGE_KEY, JSON.stringify(list))
  } catch {
    // ignore
  }
}

const presets = ref<PushPreset[]>(loadPresets())
const activePresetId = ref<string>('')
const title = ref('Waktunya Berkumpul')
const body = ref('')
const sending = ref(false)
const personalTarget = ref<{ id: number; full_name: string } | null>(null)
const totalPushDevices = ref(0)
const onlineClients = ref(0)

function applyPreset(p: PushPreset) {
  activePresetId.value = p.id
  title.value = p.title
  body.value = p.body
}

function saveCurrentAsPreset() {
  const t = title.value.trim()
  const b = body.value.trim()
  if (!t || !b) {
    emit('notify', 'Isi judul dan pesan dulu untuk disimpan', true)
    return
  }
  const newItem: PushPreset = {
    id: `custom_${Date.now()}`,
    label: t.length > 18 ? `${t.slice(0, 18)}…` : t,
    title: t,
    body: b,
  }
  presets.value = [...presets.value, newItem]
  savePresets(presets.value)
  activePresetId.value = newItem.id
  emit('notify', `Preset "${newItem.label}" disimpan`)
}

function removePreset(id: string) {
  presets.value = presets.value.filter((p) => p.id !== id)
  if (presets.value.length === 0) {
    presets.value = [...DEFAULT_PRESETS]
  }
  savePresets(presets.value)
}

async function loadQuickCount() {
  try {
    const st = await adminStore.fetchPushStatus()
    totalPushDevices.value = st.total_subscriptions || 0
    onlineClients.value = st.sse_clients || 0
  } catch {
    // non-fatal
  }
}

async function handleSend() {
  const b = body.value.trim()
  if (!b) {
    emit('notify', 'Isi pesan notifikasi dulu', true)
    return
  }
  sending.value = true
  try {
    const isPersonal = Boolean(personalTarget.value)
    const res = await adminStore.sendPushNotification({
      title: title.value.trim() || 'Pemberitahuan Elok 2027',
      body: b,
      target_type: isPersonal ? 'PARTICIPANT' : 'ALL',
      participant_ids: isPersonal && personalTarget.value ? [personalTarget.value.id] : [],
      urgent: true,
      sent_by: props.sentBy,
    })
    emit('notify', res.message || 'Notifikasi terkirim!')
    emit('close')
  } catch (e: any) {
    emit('notify', e?.message || 'Gagal mengirim notifikasi', true)
  } finally {
    sending.value = false
  }
}

watch(
  () => props.open,
  (isOpen) => {
    if (!isOpen) return
    loadQuickCount()
    if (props.presetParticipant) {
      personalTarget.value = {
        id: props.presetParticipant.id,
        full_name: props.presetParticipant.full_name,
      }
      activePresetId.value = ''
      title.value = `Panggilan · ${props.presetParticipant.full_name}`
      body.value = `Halo ${props.presetParticipant.full_name}, dimohon segera berkumpul sekarang ya.`
    } else {
      personalTarget.value = null
      if (!body.value.trim() && presets.value[0]) {
        applyPreset(presets.value[0])
      }
    }
  }
)
</script>

<template>
  <div
    v-if="open"
    class="fixed inset-0 z-50 bg-black/55 backdrop-blur-xs flex items-center justify-center p-4 text-xs"
    @click.self="emit('close')"
  >
    <div class="w-full max-w-md rounded-2xl bg-white border border-[#DCDFF2] shadow-2xl overflow-hidden">
      <!-- Header -->
      <div class="px-4 py-3 border-b border-[#DCDFF2] flex items-center justify-between gap-2">
        <div class="flex items-center gap-2">
          <div class="w-7 h-7 rounded-lg elok-purple-grad text-white flex items-center justify-center">
            <PhBellRinging weight="duotone" class="w-4 h-4" />
          </div>
          <h3 class="text-sm font-extrabold">Kirim Notif</h3>
        </div>
        <div class="flex items-center gap-2">
          <span class="px-2 py-0.5 rounded-lg bg-[#F4F2FA] border border-[#DCDFF2] font-bold text-[10px] text-[#6B5B7B]">
            {{ totalPushDevices }} Push · {{ onlineClients }} Online
          </span>
          <button type="button" class="p-1.5 rounded-lg bg-[#F4F2FA]" @click="emit('close')">
            <PhX weight="bold" class="w-4 h-4" />
          </button>
        </div>
      </div>

      <!-- Simple 1-Column Body -->
      <div class="p-4 space-y-3">
        <!-- Optional Personal Target Pill when opened from Colek button -->
        <div
          v-if="personalTarget"
          class="px-3 py-1.5 rounded-xl bg-[#F3E8FF] border border-[#911CCB]/40 flex items-center justify-between text-[#661190] font-bold"
        >
          <span>Khusus: {{ personalTarget.full_name }}</span>
          <button type="button" class="text-[10px] underline" @click="personalTarget = null">
            Kirim ke Semua
          </button>
        </div>

        <!-- Quick Presets (Berkumpul, Sholat, Makan, etc. + Editable!) -->
        <div class="flex flex-wrap gap-1.5">
          <div
            v-for="p in presets"
            :key="p.id"
            class="inline-flex items-center rounded-lg border overflow-hidden transition-colors"
            :class="
              activePresetId === p.id
                ? 'bg-[#661190] text-white border-[#661190]'
                : 'bg-[#F4F2FA] text-[#2B0942] border-[#DCDFF2]'
            "
          >
            <button
              type="button"
              class="px-2.5 py-1 font-bold text-[11px]"
              @click="applyPreset(p)"
            >
              {{ p.label }}
            </button>
            <button
              v-if="p.id.startsWith('custom_')"
              type="button"
              class="pr-1.5 pl-0.5 py-1 opacity-75 hover:opacity-100"
              title="Hapus preset"
              @click="removePreset(p.id)"
            >
              <PhX weight="bold" class="w-3 h-3" />
            </button>
          </div>
        </div>

        <!-- Manual Title & Message -->
        <div class="space-y-2">
          <input
            v-model="title"
            type="text"
            placeholder="Judul (mis. Waktunya Makan / Sholat)"
            class="w-full p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2] font-bold"
          />
          <textarea
            v-model="body"
            rows="3"
            placeholder="Tulis perintah atau pengingat untuk peserta..."
            class="w-full p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]"
          ></textarea>
        </div>

        <!-- Actions -->
        <div class="flex items-center justify-between gap-2 pt-1">
          <button
            type="button"
            class="px-3 py-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2] text-[#661190] font-bold flex items-center gap-1"
            @click="saveCurrentAsPreset"
          >
            <PhPlus weight="bold" class="w-3.5 h-3.5" /> Simpan Preset
          </button>

          <button
            type="button"
            :disabled="sending || !body.trim()"
            class="px-5 py-2.5 rounded-xl elok-purple-grad text-white font-extrabold flex items-center gap-1.5 disabled:opacity-50"
            @click="handleSend"
          >
            <PhPaperPlaneRight weight="bold" class="w-4 h-4" />
            {{ sending ? 'Mengirim...' : personalTarget ? 'Kirim' : 'Kirim ke Semua' }}
          </button>
        </div>
      </div>
    </div>
  </div>
</template>
