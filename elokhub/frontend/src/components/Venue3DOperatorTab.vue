<script setup lang="ts">
import { ref, computed, watch, defineAsyncComponent, onMounted, nextTick } from 'vue'
import { useAdminStore } from '../stores/admin'
import { usePanitiaTheme } from '../composables/useTheme'
import { confirmAction } from '../composables/useConfirmDialog'
const CommitteeSeatingMapPanel = defineAsyncComponent(() => import('./CommitteeSeatingMapPanel.vue'))
const KestrelWorld3D = defineAsyncComponent(() => import('./KestrelWorld3D.vue'))
import type { VenueKitItem, VenueKitPart, VenuePin, VenueSpace } from '../types/elok'
import {
  PhBagSimple,
  PhCheckCircle,
  PhCloudArrowUp,
  PhCube,
  PhImage,
  PhMapPin,
  PhPencilSimple,
  PhPlus,
  PhTrash,
  PhX,
} from '@phosphor-icons/vue'

const emit = defineEmits<{
  (e: 'notify', msg: string, isError?: boolean): void
}>()

const adminStore = useAdminStore()
const panitiaTheme = usePanitiaTheme()

const showForm = ref(false)
const showLiveAttendance3D = ref(true)
const showDresscodePanel = ref(false)
const previewGender = ref<'L' | 'P'>('P')
const savingDresscode = ref(false)
const dresscodeForm = ref({
  dresscode_default_outfit: 'pagi' as 'pagi' | 'malam' | 'minggu',
  dresscode_day:
    'Kemeja Elok Corp Navy lengan panjang + bawahan krem (Perempuan: jilbab krem menutup dada & rok/rokcel panjang krem)',
  dresscode_night:
    'Jersey Baseball Elok + celana/rok panjang krem (Perempuan: manset lengan putih & jilbab krem menutup dada)',
  dresscode_sunday: 'Kasual santai & sepatu nyaman',
})

function syncDresscodeFromSettings() {
  const s = adminStore.dashboard?.settings || {}
  const def = s.dresscode_default_outfit
  if (def === 'pagi' || def === 'malam' || def === 'minggu') {
    dresscodeForm.value.dresscode_default_outfit = def
  }
  if (s.dresscode_day) dresscodeForm.value.dresscode_day = s.dresscode_day
  if (s.dresscode_night) dresscodeForm.value.dresscode_night = s.dresscode_night
  if (s.dresscode_sunday) dresscodeForm.value.dresscode_sunday = s.dresscode_sunday
}

async function saveDresscodeSettings() {
  savingDresscode.value = true
  try {
    await adminStore.updateSettings({
      dresscode_default_outfit: dresscodeForm.value.dresscode_default_outfit,
      dresscode_day: dresscodeForm.value.dresscode_day,
      dresscode_night: dresscodeForm.value.dresscode_night,
      dresscode_sunday: dresscodeForm.value.dresscode_sunday,
    })
    emit('notify', 'Pengaturan Dresscode & Starting Kit disimpan dan disiarkan ke peserta!')
  } catch (err: any) {
    emit('notify', err?.message || 'Gagal menyimpan pengaturan dresscode', true)
  } finally {
    savingDresscode.value = false
  }
}
const savingSpace = ref(false)
const uploadingModel = ref(false)
const uploadingPhoto = ref(false)
const selectedPinIdx = ref<number>(-1)
const pinCanvasRef = ref<HTMLCanvasElement | null>(null)

const DEFAULT_KIT: VenueKitItem[] = [
  { id: 'shirt', label: 'Kemeja Elok Corp & Baseball Jersey', part: 'shirt' },
  { id: 'pants', label: 'Bawahan Krem (Non-Jeans)', part: 'pants' },
  { id: 'lanyard', label: 'ID Card & Lanyard', part: 'lanyard' },
  { id: 'shoes', label: 'Sepatu Nyaman', part: 'shoes' },
  { id: 'bag', label: 'Perlengkapan Ibadah & Charger HP', part: 'bag' },
]

const KIT_PART_LABELS: Record<VenueKitPart, string> = {
  shirt: 'Baju',
  pants: 'Celana',
  lanyard: 'Lanyard',
  shoes: 'Sepatu',
  bag: 'Tas',
}

const form = ref<{
  id: number
  name: string
  source_type: 'TEMPLATE' | 'GLB' | 'PHOTO'
  layout_type: 'ushape' | 'round' | 'class'
  seat_capacity: number
  floor_label: string
  model_url: string
  photo_url: string
  pins: VenuePin[]
  kit_items: VenueKitItem[]
  is_active: boolean
}>({
  id: 0,
  name: '',
  source_type: 'TEMPLATE',
  layout_type: 'ushape',
  seat_capacity: 32,
  floor_label: 'Lantai 2',
  model_url: '',
  photo_url: '',
  pins: [],
  kit_items: DEFAULT_KIT.map((k) => ({ ...k })),
  is_active: true,
})

const newKitLabel = ref('')
const newKitPart = ref<VenueKitPart>('shirt')

const tableOptions = computed(() => {
  const seen = new Set<string>()
  for (const p of adminStore.participants) {
    const lbl = String(p.table_label || '').trim()
    if (lbl) seen.add(lbl)
  }
  return Array.from(seen).sort()
})

const selectedPin = computed(() => {
  if (selectedPinIdx.value < 0 || selectedPinIdx.value >= form.value.pins.length) return null
  return form.value.pins[selectedPinIdx.value]
})

// Coordinate bounds matching the spacious 3D Ballroom room (RW=16.8, RD=22.8)
const WORLD_X_HALF = 8.4
const WORLD_Z_HALF = 11.4

function drawFloorEditor() {
  const canvas = pinCanvasRef.value
  if (!canvas) return
  const rect = canvas.getBoundingClientRect()
  const w = Math.max(260, Math.floor(rect.width || 420))
  const h = Math.max(240, Math.floor(rect.height || 300))
  const dpr = Math.min(window.devicePixelRatio || 1, 2)
  canvas.width = w * dpr
  canvas.height = h * dpr
  const ctx = canvas.getContext('2d')
  if (!ctx) return
  ctx.setTransform(dpr, 0, 0, dpr, 0, 0)

  ctx.fillStyle = '#0D1324'
  ctx.fillRect(0, 0, w, h)

  const pad = 22
  const rw = w - pad * 2
  const rh = h - pad * 2

  // Room boundary
  ctx.fillStyle = '#182036'
  ctx.strokeStyle = 'rgba(255, 203, 128, 0.45)'
  ctx.lineWidth = 1.5
  ctx.beginPath()
  ctx.roundRect(pad, pad, rw, rh, 12)
  ctx.fill()
  ctx.stroke()

  // Subtle blueprint grid
  ctx.strokeStyle = 'rgba(255, 255, 255, 0.06)'
  ctx.lineWidth = 1
  for (let i = 1; i < 8; i++) {
    const gx = pad + (rw / 8) * i
    ctx.beginPath()
    ctx.moveTo(gx, pad)
    ctx.lineTo(gx, pad + rh)
    ctx.stroke()
  }
  for (let j = 1; j < 8; j++) {
    const gy = pad + (rh / 8) * j
    ctx.beginPath()
    ctx.moveTo(pad, gy)
    ctx.lineTo(pad + rw, gy)
    ctx.stroke()
  }

  // Front projector wall indicator at top (-Z)
  ctx.fillStyle = '#FFCB80'
  ctx.fillRect(pad + rw * 0.32, pad + 4, rw * 0.36, 5)
  ctx.fillStyle = 'rgba(255, 203, 128, 0.85)'
  ctx.font = 'bold 10px system-ui, sans-serif'
  ctx.textAlign = 'center'
  ctx.fillText('LAYAR DEPAN', pad + rw * 0.5, pad + 19)

  // Furniture layout silhouette
  ctx.fillStyle = 'rgba(145, 28, 203, 0.25)'
  if (form.value.layout_type === 'ushape') {
    ctx.fillRect(pad + rw * 0.28, pad + rh * 0.22, rw * 0.44, rh * 0.08)
    ctx.fillRect(pad + rw * 0.28, pad + rh * 0.22, rw * 0.09, rh * 0.56)
    ctx.fillRect(pad + rw * 0.63, pad + rh * 0.22, rw * 0.09, rh * 0.56)
    ctx.fillRect(pad + rw * 0.28, pad + rh * 0.70, rw * 0.44, rh * 0.08)
  } else if (form.value.layout_type === 'round') {
    const pts = [
      [0.32, 0.32],
      [0.68, 0.32],
      [0.32, 0.54],
      [0.68, 0.54],
      [0.32, 0.76],
      [0.68, 0.76],
    ]
    for (const [cx, cy] of pts) {
      ctx.beginPath()
      ctx.arc(pad + rw * cx, pad + rh * cy, Math.min(rw, rh) * 0.08, 0, Math.PI * 2)
      ctx.fill()
    }
  } else {
    for (let r = 0; r < 4; r++) {
      const ry = pad + rh * (0.26 + r * 0.14)
      ctx.fillRect(pad + rw * 0.16, ry, rw * 0.30, rh * 0.06)
      ctx.fillRect(pad + rw * 0.54, ry, rw * 0.30, rh * 0.06)
    }
  }

  // Draw pins
  form.value.pins.forEach((p, idx) => {
    const nx = (p.x + WORLD_X_HALF) / (WORLD_X_HALF * 2)
    const nz = (p.z + WORLD_Z_HALF) / (WORLD_Z_HALF * 2)
    const px = pad + Math.max(0.04, Math.min(0.96, nx)) * rw
    const py = pad + Math.max(0.04, Math.min(0.96, nz)) * rh
    const isSel = idx === selectedPinIdx.value

    ctx.beginPath()
    ctx.arc(px, py, isSel ? 12 : 9, 0, Math.PI * 2)
    ctx.fillStyle = isSel ? '#FFFFFF' : '#661190'
    ctx.fill()
    ctx.lineWidth = 2
    ctx.strokeStyle = '#FFCB80'
    ctx.stroke()

    ctx.fillStyle = isSel ? '#0D1324' : '#FFFFFF'
    ctx.font = 'bold 9px system-ui, sans-serif'
    ctx.textAlign = 'center'
    ctx.textBaseline = 'middle'
    ctx.fillText(p.code || `M${idx + 1}`, px, py)
  })
}

function onFloorCanvasClick(ev: MouseEvent) {
  const canvas = pinCanvasRef.value
  if (!canvas) return
  const rect = canvas.getBoundingClientRect()
  const w = rect.width
  const h = rect.height
  const pad = 22
  const rw = Math.max(40, w - pad * 2)
  const rh = Math.max(40, h - pad * 2)

  const cx = ev.clientX - rect.left
  const cy = ev.clientY - rect.top

  // Check if clicking an existing pin
  for (let i = 0; i < form.value.pins.length; i++) {
    const p = form.value.pins[i]
    const px = pad + ((p.x + WORLD_X_HALF) / (WORLD_X_HALF * 2)) * rw
    const py = pad + ((p.z + WORLD_Z_HALF) / (WORLD_Z_HALF * 2)) * rh
    if (Math.hypot(cx - px, cy - py) <= 15) {
      selectedPinIdx.value = i
      drawFloorEditor()
      return
    }
  }

  const nx = Math.max(0.05, Math.min(0.95, (cx - pad) / rw))
  const nz = Math.max(0.05, Math.min(0.95, (cy - pad) / rh))
  const wx = Number(((nx * 2 - 1) * WORLD_X_HALF).toFixed(2))
  const wz = Number(((nz * 2 - 1) * WORLD_Z_HALF).toFixed(2))

  const nextNum = form.value.pins.length + 1
  const newPin: VenuePin = {
    id: `PIN_${Date.now()}`,
    code: `M${nextNum}`,
    title: `Meja ${nextNum}`,
    sub: form.value.floor_label || 'Lantai 2',
    zone: wz < 0 ? 'Depan' : 'Belakang',
    table_label: '',
    x: wx,
    y: 1.9,
    z: wz,
  }
  form.value.pins.push(newPin)
  selectedPinIdx.value = form.value.pins.length - 1
  drawFloorEditor()
}

function removeSelectedPin() {
  if (selectedPinIdx.value < 0) return
  form.value.pins.splice(selectedPinIdx.value, 1)
  selectedPinIdx.value = form.value.pins.length > 0 ? 0 : -1
  drawFloorEditor()
}

function onPinTablePicked() {
  const p = selectedPin.value
  if (!p) return
  if (p.table_label && (!p.title || p.title.startsWith('Meja '))) {
    p.title = p.table_label
  }
  drawFloorEditor()
}

function openCreateForm() {
  form.value = {
    id: 0,
    name: '',
    source_type: 'TEMPLATE',
    layout_type: 'ushape',
    seat_capacity: 32,
    floor_label: 'Lantai 2',
    model_url: '',
    photo_url: '',
    pins: [
      { id: 'P_STAGE', code: 'P0', title: 'Layar & Panggung', sub: 'Depan', zone: 'Depan', table_label: '', x: 0, y: 2.3, z: -7.2 },
    ],
    kit_items: DEFAULT_KIT.map((k) => ({ ...k })),
    is_active: true,
  }
  selectedPinIdx.value = 0
  showForm.value = true
  nextTick(drawFloorEditor)
}

function openEditForm(sp: VenueSpace) {
  form.value = {
    id: sp.id,
    name: sp.name,
    source_type: sp.source_type,
    layout_type: sp.layout_type,
    seat_capacity: sp.seat_capacity,
    floor_label: sp.floor_label || 'Lantai 2',
    model_url: sp.model_url || '',
    photo_url: sp.photo_url || '',
    pins: (sp.pins || []).map((p) => ({ ...p })),
    kit_items: (sp.kit_items?.length ? sp.kit_items : DEFAULT_KIT).map((k) => ({ ...k })),
    is_active: sp.is_active,
  }
  selectedPinIdx.value = form.value.pins.length > 0 ? 0 : -1
  showForm.value = true
  nextTick(drawFloorEditor)
}

async function onModelFilePicked(e: Event) {
  const input = e.target as HTMLInputElement
  const file = input.files?.[0]
  if (!file) return
  uploadingModel.value = true
  try {
    const res = await adminStore.uploadVenue3DAsset(file, 'model')
    form.value.model_url = res.url
    form.value.source_type = 'GLB'
    emit('notify', 'File .GLB berhasil diunggah')
  } catch (err: any) {
    emit('notify', err?.message || 'Gagal mengunggah file .GLB', true)
  } finally {
    uploadingModel.value = false
    input.value = ''
  }
}

async function onPhotoFilePicked(e: Event) {
  const input = e.target as HTMLInputElement
  const file = input.files?.[0]
  if (!file) return
  uploadingPhoto.value = true
  try {
    const res = await adminStore.uploadVenue3DAsset(file, 'photo')
    form.value.photo_url = res.url
    if (form.value.source_type === 'TEMPLATE') {
      form.value.source_type = 'PHOTO'
    }
    emit('notify', 'Foto ruangan berhasil diunggah')
  } catch (err: any) {
    emit('notify', err?.message || 'Gagal mengunggah foto ruangan', true)
  } finally {
    uploadingPhoto.value = false
    input.value = ''
  }
}

function addKitItem() {
  const lbl = newKitLabel.value.trim()
  if (!lbl) return
  form.value.kit_items.push({
    id: `${newKitPart.value}_${Date.now()}`,
    label: lbl,
    part: newKitPart.value,
  })
  newKitLabel.value = ''
}

function removeKitItem(idx: number) {
  form.value.kit_items.splice(idx, 1)
}

async function handleSaveSpace() {
  if (!form.value.name.trim()) {
    emit('notify', 'Nama ruang wajib diisi', true)
    return
  }
  savingSpace.value = true
  try {
    await adminStore.saveVenueSpace({
      id: form.value.id || undefined,
      name: form.value.name.trim(),
      source_type: form.value.source_type,
      layout_type: form.value.layout_type,
      seat_capacity: form.value.seat_capacity,
      floor_label: form.value.floor_label.trim() || 'Lantai 2',
      model_url: form.value.model_url,
      photo_url: form.value.photo_url,
      pins: form.value.pins,
      kit_items: form.value.kit_items,
      is_active: form.value.is_active,
    })
    showForm.value = false
    emit('notify', form.value.id ? 'Ruang 3D diperbarui' : 'Ruang 3D ditambahkan')
  } catch (err: any) {
    emit('notify', err?.message || 'Gagal menyimpan ruang 3D', true)
  } finally {
    savingSpace.value = false
  }
}

async function handleActivate(sp: VenueSpace) {
  try {
    await adminStore.activateVenueSpace(sp.id)
    emit('notify', `${sp.name} diaktifkan`)
  } catch (err: any) {
    emit('notify', err?.message || 'Gagal mengaktifkan ruang', true)
  }
}

async function handleDelete(sp: VenueSpace) {
  const ok = await confirmAction({
    title: 'Hapus Ruang 3D?',
    message: `Ruang "${sp.name}" akan dihapus permanen dari daftar Ruang 3D.`,
    confirmLabel: 'Hapus Ruang',
    danger: true,
  })
  if (!ok) return
  try {
    await adminStore.deleteVenueSpace(sp.id)
    if (form.value.id === sp.id) showForm.value = false
    emit('notify', `${sp.name} dihapus`)
  } catch (err: any) {
    emit('notify', err?.message || 'Gagal menghapus ruang', true)
  }
}

watch(
  () => [form.value.layout_type, form.value.pins.length, selectedPinIdx.value],
  () => {
    if (showForm.value) nextTick(drawFloorEditor)
  }
)

onMounted(async () => {
  await Promise.all([
    adminStore.fetchVenueSpaces(),
    adminStore.participants.length ? Promise.resolve() : adminStore.fetchParticipants(),
    adminStore.dashboard ? Promise.resolve() : adminStore.fetchDashboard(),
  ])
  syncDresscodeFromSettings()
})
</script>

<template>
  <div class="elok-stagger space-y-4 text-xs">
    <!-- Live Denah Duduk Absensi 3D (Khusus Panitia) -->
    <div class="bg-white rounded-2xl border border-[#DCDFF2] p-4 space-y-3 shadow-xs">
      <div class="flex flex-wrap items-center justify-between gap-2">
        <div class="font-extrabold text-sm flex items-center gap-2">
          <span class="w-8 h-8 rounded-xl bg-emerald-100 text-emerald-700 flex items-center justify-center shrink-0">
            <PhMapPin weight="duotone" class="w-4 h-4" />
          </span>
          <div>
            <div>Denah Duduk Live Absensi (Khusus Panitia)</div>
            <div class="text-[10px] font-semibold text-[#6B5B7B]">
              Menampilkan seluruh peserta yang sudah absen di kursi Ballroom · Tampilan peserta biasa tetap 1 avatar pribadi
            </div>
          </div>
        </div>
        <button
          type="button"
          class="px-3 py-1.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2] font-bold text-[11px]"
          @click="showLiveAttendance3D = !showLiveAttendance3D"
        >
          {{ showLiveAttendance3D ? 'Sembunyikan 3D' : 'Buka Denah 3D' }}
        </button>
      </div>

      <CommitteeSeatingMapPanel
        v-if="showLiveAttendance3D"
        height-class="h-[420px] sm:h-[480px]"
        @notify="(msg, isErr) => emit('notify', msg, isErr)"
      />
    </div>

    <!-- Pengaturan Dresscode & Avatar Starting Kit (Khusus Panitia) -->
    <div class="bg-white rounded-2xl border border-[#DCDFF2] p-4 space-y-3 shadow-xs">
      <div class="flex flex-wrap items-center justify-between gap-2">
        <div class="font-extrabold text-sm flex items-center gap-2">
          <span class="w-8 h-8 rounded-xl bg-[#F3E8FF] text-[#661190] flex items-center justify-center shrink-0">
            <PhBagSimple weight="duotone" class="w-4 h-4" />
          </span>
          <div>
            <div>Pengaturan Dresscode &amp; Starting Kit 3D</div>
            <div class="text-[10px] font-semibold text-[#6B5B7B]">
              Atur outfit aktif (Elok Corp Pagi–Sore / Jersey Malam) &amp; pratinjau avatar Laki-Laki / Perempuan
            </div>
          </div>
        </div>
        <button
          type="button"
          class="px-3 py-1.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2] font-bold text-[11px]"
          @click="showDresscodePanel = !showDresscodePanel"
        >
          {{ showDresscodePanel ? 'Tutup Pengaturan' : 'Atur Outfit & Kit' }}
        </button>
      </div>

      <div v-if="showDresscodePanel" class="grid grid-cols-1 lg:grid-cols-12 gap-4 pt-1">
        <!-- Live 3D Avatar Preview (Male / Female + Outfit Switcher) -->
        <div class="lg:col-span-5 space-y-2">
          <div class="flex items-center justify-between gap-2">
            <div class="inline-flex rounded-lg border border-[#DCDFF2] bg-[#F4F2FA] p-0.5 text-[10px] font-bold">
              <button
                type="button"
                class="px-2.5 py-1 rounded-md"
                :class="previewGender === 'L' ? 'bg-[#661190] text-white' : 'text-[#6B5B7B]'"
                @click="previewGender = 'L'"
              >
                Avatar Laki-Laki
              </button>
              <button
                type="button"
                class="px-2.5 py-1 rounded-md"
                :class="previewGender === 'P' ? 'bg-[#661190] text-white' : 'text-[#6B5B7B]'"
                @click="previewGender = 'P'"
              >
                Avatar Perempuan
              </button>
            </div>
            <span class="text-[10px] font-bold text-[#6B5B7B] uppercase">
              {{ dresscodeForm.dresscode_default_outfit === 'pagi' ? 'Elok Corp' : dresscodeForm.dresscode_default_outfit === 'malam' ? 'Jersey Malam' : 'Minggu' }}
            </span>
          </div>

          <div class="relative h-[280px] rounded-xl overflow-hidden border border-[#DCDFF2]">
            <KestrelWorld3D
              mode="kit"
              :embedded="true"
              :kit-outfit="dresscodeForm.dresscode_default_outfit"
              :avatar-gender="previewGender"
              :avatar-name="previewGender === 'P' ? 'Peserta Putri' : 'Peserta Putra'"
              :theme="panitiaTheme.theme.value"
            />
          </div>
        </div>

        <!-- Settings Form -->
        <div class="lg:col-span-7 space-y-2.5">
          <div>
            <label class="block font-bold text-[#6B5B7B] mb-1">Outfit Aktif Default Peserta</label>
            <div class="grid grid-cols-3 gap-1.5">
              <button
                v-for="opt in ([
                  { id: 'pagi', label: 'Elok Corp (Pagi–Sore)' },
                  { id: 'malam', label: 'Jersey (Malam)' },
                  { id: 'minggu', label: 'Kasual (Minggu)' },
                ] as const)"
                :key="opt.id"
                type="button"
                class="py-2 px-2 rounded-xl border text-[11px] font-extrabold transition-all"
                :class="
                  dresscodeForm.dresscode_default_outfit === opt.id
                    ? 'elok-purple-grad text-white border-transparent shadow-xs'
                    : 'bg-[#F4F2FA] text-[#2B0942] border-[#DCDFF2]'
                "
                @click="dresscodeForm.dresscode_default_outfit = opt.id"
              >
                {{ opt.label }}
              </button>
            </div>
          </div>

          <div>
            <label class="block font-bold text-[#6B5B7B] mb-1">Keterangan Dresscode Pagi–Sore (Elok Corp)</label>
            <textarea
              v-model="dresscodeForm.dresscode_day"
              rows="2"
              class="w-full p-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]"
            ></textarea>
          </div>

          <div>
            <label class="block font-bold text-[#6B5B7B] mb-1">Keterangan Dresscode Malam (Jersey Baseball Elok)</label>
            <textarea
              v-model="dresscodeForm.dresscode_night"
              rows="2"
              class="w-full p-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]"
            ></textarea>
          </div>

          <div>
            <label class="block font-bold text-[#6B5B7B] mb-1">Keterangan Dresscode Minggu</label>
            <input
              v-model="dresscodeForm.dresscode_sunday"
              type="text"
              class="w-full p-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]"
            />
          </div>

          <div class="flex justify-end pt-1">
            <button
              type="button"
              :disabled="savingDresscode"
              class="px-4 py-2 rounded-xl elok-purple-grad text-white font-extrabold disabled:opacity-60"
              @click="saveDresscodeSettings"
            >
              {{ savingDresscode ? 'Menyimpan...' : 'Simpan & Siarkan Dresscode' }}
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- Daftar Ruang 3D -->
    <div class="bg-white rounded-2xl border border-[#DCDFF2] p-5 space-y-3.5 shadow-xs">
      <div class="flex flex-wrap items-center justify-between gap-2">
        <h2 class="text-sm font-extrabold flex items-center gap-2">
          <span class="w-8 h-8 rounded-xl bg-[#F3E8FF] text-[#661190] flex items-center justify-center shrink-0">
            <PhCube weight="duotone" class="w-4 h-4" />
          </span>
          <span>Ruang 3D ({{ adminStore.venueSpaces.length }})</span>
        </h2>

        <button
          @click="openCreateForm"
          class="px-3.5 py-2 rounded-xl elok-purple-grad text-white font-extrabold flex items-center gap-1.5 shadow-xs"
        >
          <PhPlus weight="bold" class="w-4 h-4" /> Tambah / Import
        </button>
      </div>

      <div v-if="adminStore.venueSpaces.length === 0" class="p-8 rounded-2xl bg-[#F4F2FA] text-center text-[#6B5B7B] space-y-2">
        <PhCube weight="duotone" class="w-8 h-8 text-[#911CCB] mx-auto" />
        <div class="font-bold text-[#2B0942]">Belum ada ruang 3D</div>
        <button @click="openCreateForm" class="px-4 py-2 rounded-xl elok-purple-grad text-white font-bold">
          Tambah Ruang
        </button>
      </div>

      <div v-else class="grid grid-cols-1 sm:grid-cols-2 gap-3">
        <div
          v-for="sp in adminStore.venueSpaces"
          :key="sp.id"
          class="rounded-2xl border p-3.5 flex flex-col justify-between gap-3 transition-all"
          :class="sp.is_active ? 'border-[#911CCB] bg-[#F3E8FF]/45 shadow-xs' : 'border-[#DCDFF2] bg-[#F4F2FA]/70'"
        >
          <div class="flex items-start gap-3">
            <div class="w-16 h-14 rounded-xl overflow-hidden bg-[#182036] border border-[#DCDFF2] shrink-0 flex items-center justify-center">
              <img v-if="sp.photo_url" :src="sp.photo_url" class="w-full h-full object-cover" :alt="sp.name" />
              <PhCube v-else weight="duotone" class="w-6 h-6 text-[#FFCB80]" />
            </div>

            <div class="min-w-0 flex-1">
              <div class="flex items-center gap-1.5">
                <span class="font-extrabold text-sm text-[#2B0942] truncate">{{ sp.name }}</span>
                <span
                  v-if="sp.is_active"
                  class="px-2 py-0.5 rounded-full bg-emerald-100 text-emerald-800 text-[10px] font-extrabold shrink-0"
                >
                  Aktif
                </span>
              </div>
              <div class="text-[11px] text-[#6B5B7B] mt-0.5">
                {{ sp.floor_label }} · {{ sp.layout_type.toUpperCase() }} · {{ sp.seat_capacity }} kursi
              </div>
              <div class="flex flex-wrap items-center gap-1.5 mt-1 text-[10px] font-bold text-[#661190]">
                <span class="px-2 py-0.5 rounded bg-white border border-[#DCDFF2]">{{ sp.source_type }}</span>
                <span class="px-2 py-0.5 rounded bg-white border border-[#DCDFF2]">{{ sp.pins?.length || 0 }} Pin</span>
                <span v-if="sp.model_url" class="px-2 py-0.5 rounded bg-amber-100 text-amber-900">File .GLB</span>
              </div>
            </div>
          </div>

          <div class="flex items-center gap-1.5 pt-2 border-t border-[#DCDFF2]/70">
            <button
              v-if="!sp.is_active"
              @click="handleActivate(sp)"
              class="px-3 py-1.5 rounded-xl bg-[#661190] text-white font-bold"
            >
              Aktifkan
            </button>
            <span v-else class="px-2.5 py-1.5 rounded-xl bg-emerald-50 text-emerald-700 font-bold flex items-center gap-1">
              <PhCheckCircle weight="duotone" class="w-3.5 h-3.5" /> Tayang
            </span>

            <button
              @click="openEditForm(sp)"
              class="px-3 py-1.5 rounded-xl bg-white border border-[#DCDFF2] hover:bg-[#F3E8FF] text-[#2B0942] font-bold flex items-center gap-1"
            >
              <PhPencilSimple weight="duotone" class="w-3.5 h-3.5" /> Edit
            </button>

            <button
              @click="handleDelete(sp)"
              class="px-2.5 py-1.5 rounded-xl bg-rose-50 hover:bg-rose-100 text-rose-700 font-bold flex items-center gap-1 ml-auto"
            >
              <PhTrash weight="duotone" class="w-3.5 h-3.5" /> Hapus
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- Form Tambah / Import / Edit Ruang 3D -->
    <div v-if="showForm" class="bg-white rounded-2xl border-2 border-[#911CCB]/50 p-5 space-y-4 shadow-sm">
      <div class="flex items-center justify-between gap-2">
        <h3 class="text-sm font-extrabold text-[#2B0942]">
          {{ form.id ? `Edit ${form.name}` : 'Tambah / Import Ruang 3D' }}
        </h3>
        <button @click="showForm = false" class="p-1.5 rounded-xl bg-[#F4F2FA] text-[#6B5B7B] hover:text-[#2B0942]">
          <PhX weight="bold" class="w-4 h-4" />
        </button>
      </div>

      <div class="grid grid-cols-1 sm:grid-cols-12 gap-2.5">
        <div class="sm:col-span-5">
          <label class="font-bold text-[#6B5B7B] block mb-1">Nama Ruang</label>
          <input
            v-model="form.name"
            placeholder="Mis. Ballroom ASTON"
            class="w-full p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2] font-bold"
          />
        </div>
        <div class="sm:col-span-3">
          <label class="font-bold text-[#6B5B7B] block mb-1">Lantai</label>
          <input
            v-model="form.floor_label"
            placeholder="Lantai 2"
            class="w-full p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2] font-semibold"
          />
        </div>
        <div class="sm:col-span-2">
          <label class="font-bold text-[#6B5B7B] block mb-1">Layout</label>
          <select v-model="form.layout_type" class="w-full p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2] font-bold">
            <option value="ushape">Hollow / U</option>
            <option value="round">Bundar</option>
            <option value="class">Kelas</option>
          </select>
        </div>
        <div class="sm:col-span-2">
          <label class="font-bold text-[#6B5B7B] block mb-1">Kursi</label>
          <input
            v-model.number="form.seat_capacity"
            type="number"
            min="1"
            max="500"
            class="w-full p-2.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2] font-bold"
          />
          <p class="mt-1 text-[10px] text-[#6B5B7B]">Denah 3D menggambar maks. 48 kursi (U-shape maks. 41).</p>
        </div>
      </div>

      <!-- Import Model 3D (.GLB) & Foto Ruangan -->
      <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
        <div class="p-3.5 rounded-2xl bg-[#F4F2FA] border border-[#DCDFF2] space-y-2">
          <div class="flex items-center justify-between">
            <span class="font-extrabold text-[#2B0942] flex items-center gap-1.5">
              <PhCube weight="duotone" class="w-4 h-4 text-[#661190]" /> Import Model (.GLB)
            </span>
            <button v-if="form.model_url" @click="form.model_url = ''" class="text-rose-600 font-bold">Reset</button>
          </div>
          <div v-if="form.model_url" class="text-[11px] font-bold text-emerald-700 truncate">
            Tersimpan: {{ form.model_url }}
          </div>
          <label class="w-full py-2 px-3 rounded-xl bg-white border border-[#DCDFF2] hover:border-[#911CCB] text-[#661190] font-bold flex items-center justify-center gap-1.5 cursor-pointer">
            <PhCloudArrowUp weight="duotone" class="w-4 h-4" />
            <span>{{ uploadingModel ? 'Mengunggah...' : 'Pilih File .GLB' }}</span>
            <input type="file" accept=".glb" class="hidden" :disabled="uploadingModel" @change="onModelFilePicked" />
          </label>
        </div>

        <div class="p-3.5 rounded-2xl bg-[#F4F2FA] border border-[#DCDFF2] space-y-2">
          <div class="flex items-center justify-between">
            <span class="font-extrabold text-[#2B0942] flex items-center gap-1.5">
              <PhImage weight="duotone" class="w-4 h-4 text-[#661190]" /> Foto Ruangan
            </span>
            <button v-if="form.photo_url" @click="form.photo_url = ''" class="text-rose-600 font-bold">Reset</button>
          </div>
          <div v-if="form.photo_url" class="flex items-center gap-2">
            <img :src="form.photo_url" class="w-12 h-8 rounded-lg object-cover border border-[#DCDFF2]" />
            <span class="text-[11px] font-bold text-emerald-700 truncate">{{ form.photo_url }}</span>
          </div>
          <label class="w-full py-2 px-3 rounded-xl bg-white border border-[#DCDFF2] hover:border-[#911CCB] text-[#661190] font-bold flex items-center justify-center gap-1.5 cursor-pointer">
            <PhCloudArrowUp weight="duotone" class="w-4 h-4" />
            <span>{{ uploadingPhoto ? 'Mengunggah...' : 'Pilih Foto' }}</span>
            <input type="file" accept="image/jpeg,image/png,image/webp" class="hidden" :disabled="uploadingPhoto" @change="onPhotoFilePicked" />
          </label>
        </div>
      </div>

      <!-- Interactive Floorplan Pin Editor -->
      <div class="pt-3 border-t border-[#DCDFF2] space-y-3">
        <div class="flex items-center justify-between">
          <span class="font-extrabold text-[#2B0942] flex items-center gap-1.5">
            <PhMapPin weight="duotone" class="w-4 h-4 text-[#661190]" /> Pin Lokasi ({{ form.pins.length }})
          </span>
          <span class="text-[11px] text-[#6B5B7B]">Klik denah untuk tambah / pilih pin</span>
        </div>

        <div class="grid grid-cols-1 md:grid-cols-12 gap-3 items-start">
          <div class="md:col-span-7">
            <canvas
              ref="pinCanvasRef"
              @click="onFloorCanvasClick"
              class="w-full h-[260px] rounded-2xl border border-[#DCDFF2] cursor-crosshair block"
            ></canvas>
          </div>

          <div class="md:col-span-5 space-y-2.5">
            <div v-if="selectedPin" class="p-3.5 rounded-2xl bg-[#F4F2FA] border border-[#DCDFF2] space-y-2">
              <div class="flex items-center justify-between">
                <span class="font-extrabold text-[#661190]">Edit Pin {{ selectedPin.code }}</span>
                <button @click="removeSelectedPin" class="text-rose-600 font-bold flex items-center gap-1">
                  <PhTrash weight="duotone" class="w-3.5 h-3.5" /> Hapus
                </button>
              </div>
              <div class="grid grid-cols-3 gap-1.5">
                <input
                  v-model="selectedPin.code"
                  @input="drawFloorEditor"
                  placeholder="Kode"
                  class="p-2 rounded-xl bg-white border border-[#DCDFF2] font-extrabold"
                />
                <input
                  v-model="selectedPin.title"
                  placeholder="Nama Pin"
                  class="col-span-2 p-2 rounded-xl bg-white border border-[#DCDFF2] font-bold"
                />
              </div>
              <select
                v-model="selectedPin.table_label"
                @change="onPinTablePicked"
                class="w-full p-2 rounded-xl bg-white border border-[#DCDFF2] font-semibold"
              >
                <option value="">-- Bukan Meja Peserta --</option>
                <option v-for="tbl in tableOptions" :key="tbl" :value="tbl">{{ tbl }}</option>
              </select>
              <div class="grid grid-cols-2 gap-1.5">
                <input v-model="selectedPin.zone" placeholder="Zona (mis. Kanan)" class="p-2 rounded-xl bg-white border border-[#DCDFF2]" />
                <input v-model="selectedPin.sub" placeholder="Keterangan" class="p-2 rounded-xl bg-white border border-[#DCDFF2]" />
              </div>
            </div>
            <div v-else class="p-4 rounded-2xl bg-[#F4F2FA] text-[#6B5B7B] text-center">
              Klik area denah untuk menaruh pin meja.
            </div>
          </div>
        </div>
      </div>

      <!-- Starting Kit Items (Karakter Roblox) -->
      <div class="pt-3 border-t border-[#DCDFF2] space-y-2.5">
        <span class="font-extrabold text-[#2B0942] flex items-center gap-1.5">
          <PhBagSimple weight="duotone" class="w-4 h-4 text-[#661190]" /> Starting Kit ({{ form.kit_items.length }})
        </span>
        <div class="flex flex-wrap gap-1.5">
          <span
            v-for="(it, idx) in form.kit_items"
            :key="it.id"
            class="inline-flex items-center gap-1.5 px-2.5 py-1.5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2] font-semibold"
          >
            <span class="px-1.5 py-0.5 rounded bg-[#F3E8FF] text-[#661190] font-extrabold text-[10px]">
              {{ KIT_PART_LABELS[it.part] || it.part }}
            </span>
            <span>{{ it.label }}</span>
            <button @click="removeKitItem(idx)" class="text-rose-600 font-bold hover:text-rose-800">
              <PhX weight="bold" class="w-3 h-3" />
            </button>
          </span>
        </div>
        <div class="flex flex-wrap gap-1.5">
          <select v-model="newKitPart" class="p-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2] font-bold">
            <option value="shirt">Baju</option>
            <option value="pants">Celana</option>
            <option value="lanyard">Lanyard</option>
            <option value="shoes">Sepatu</option>
            <option value="bag">Tas</option>
          </select>
          <input
            v-model="newKitLabel"
            @keyup.enter="addKitItem"
            placeholder="Tambah item starting kit..."
            class="flex-1 min-w-[160px] p-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2]"
          />
          <button @click="addKitItem" type="button" class="px-3 py-2 rounded-xl bg-[#2B0942] text-[#FDE68A] font-extrabold">
            Tambah
          </button>
        </div>
      </div>

      <div class="pt-3 border-t border-[#DCDFF2] flex flex-wrap items-center justify-between gap-3">
        <label class="flex items-center gap-2 font-bold text-[#2B0942] cursor-pointer">
          <input v-model="form.is_active" type="checkbox" class="accent-[#661190] w-4 h-4 rounded" />
          <span>Langsung aktifkan ruang ini</span>
        </label>
        <div class="flex items-center gap-2">
          <button @click="showForm = false" class="px-4 py-2.5 rounded-xl bg-[#F4F2FA] font-bold text-[#6B5B7B]">
            Batal
          </button>
          <button
            @click="handleSaveSpace"
            :disabled="savingSpace"
            class="px-5 py-2.5 rounded-xl elok-purple-grad text-white font-extrabold shadow-xs disabled:opacity-60"
          >
            {{ savingSpace ? 'Menyimpan...' : 'Simpan Ruang' }}
          </button>
        </div>
      </div>
    </div>
  </div>
</template>
