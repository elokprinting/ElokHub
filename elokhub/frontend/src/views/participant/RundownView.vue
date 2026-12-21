<script setup lang="ts">
import { ref, computed, watch, onMounted } from 'vue'
import { useEventStore } from '../../stores/event'
import { useTheme } from '../../composables/useTheme'
import {
  PhCalendarStar,
  PhMapPin,
  PhTShirt,
  PhPhoneCall,
  PhFolderOpen,
  PhDownloadSimple,
  PhArrowSquareOut,
  PhClock,
  PhSun,
  PhMoon,
} from '@phosphor-icons/vue'

const eventStore = useEventStore()
const { isDark, toggleTheme } = useTheme()
const activeTab = ref<'rundown' | 'info' | 'materials'>('rundown')
const defaultDays = ['Sabtu, 2 Januari 2027', 'Minggu, 3 Januari 2027']
const selectedDay = ref(defaultDays[0])

const days = computed(() => {
  const unique: string[] = []
  for (const r of eventStore.info?.rundown || []) {
    if (r.day_label && !unique.includes(r.day_label)) {
      unique.push(r.day_label)
    }
  }
  return unique.length > 0 ? unique : defaultDays
})

watch(
  days,
  (list) => {
    if (list.length > 0 && !list.includes(selectedDay.value)) {
      selectedDay.value = list[0]
    }
  },
  { immediate: true }
)

const filteredRundown = computed(() => {
  return (eventStore.info?.rundown || []).filter((r) => r.day_label === selectedDay.value)
})

onMounted(async () => {
  await Promise.all([eventStore.fetchEventInfo(), eventStore.fetchMaterials()])
  eventStore.connectSSE()
})
</script>

<template>
  <div
    class="min-h-[100dvh] px-4 sm:px-6 lg:px-8 pt-4 sm:pt-7 pb-safe-dock transition-colors duration-300"
    :class="isDark ? 'elok-studio-dark' : 'elok-grid-bg text-[#2B0942]'"
  >
    <div class="max-w-5xl mx-auto space-y-4">
      <!-- Header & Sub Tabs aligned cleanly on wide screens -->
      <div class="flex flex-col md:flex-row md:items-center md:justify-between gap-3">
        <div style="--d: 0ms" class="elok-card-in flex items-center justify-between gap-2">
          <h1 class="text-lg sm:text-xl font-extrabold text-[#2B0942]">Jadwal &amp; Info</h1>
          <button
            type="button"
            :title="isDark ? 'Tema Terang' : 'Tema Gelap'"
            class="px-2.5 py-1.5 rounded-xl bg-white border border-[#DCDFF2] text-xs font-bold text-[#661190] flex items-center gap-1 shadow-xs"
            @click="toggleTheme"
          >
            <PhSun v-if="isDark" :size="15" weight="duotone" class="text-[#FFCB80]" />
            <PhMoon v-else :size="15" weight="duotone" />
            <span>{{ isDark ? 'Terang' : 'Gelap' }}</span>
          </button>
        </div>

        <!-- Sub Tabs -->
        <div style="--d: 80ms" class="elok-card-in grid grid-cols-3 md:w-[360px] gap-1.5 p-1 rounded-2xl bg-white border border-[#DCDFF2] shadow-xs">
          <button
            @click="activeTab = 'rundown'"
            class="py-2 rounded-xl text-xs font-bold transition-all flex items-center justify-center gap-1"
            :class="activeTab === 'rundown' ? 'elok-purple-grad text-white shadow-xs' : 'text-[#6B5B7B]'"
          >
            <PhCalendarStar :size="15" weight="duotone" /> Jadwal
          </button>
          <button
            @click="activeTab = 'info'"
            class="py-2 rounded-xl text-xs font-bold transition-all flex items-center justify-center gap-1"
            :class="activeTab === 'info' ? 'elok-purple-grad text-white shadow-xs' : 'text-[#6B5B7B]'"
          >
            <PhMapPin :size="15" weight="duotone" /> Lokasi
          </button>
          <button
            @click="activeTab = 'materials'"
            class="py-2 rounded-xl text-xs font-bold transition-all flex items-center justify-center gap-1"
            :class="activeTab === 'materials' ? 'elok-purple-grad text-white shadow-xs' : 'text-[#6B5B7B]'"
          >
            <PhFolderOpen :size="15" weight="duotone" /> Materi
          </button>
        </div>
      </div>

      <!-- TAB 1: RUNDOWN -->
      <Transition name="elok-tab" mode="out-in">
      <div v-if="activeTab === 'rundown'" key="rd-tab" class="space-y-3.5">
        <div class="flex gap-2 md:max-w-md">
          <button
            v-for="d in days"
            :key="d"
            @click="selectedDay = d"
            class="flex-1 py-2 px-3 rounded-xl text-xs font-bold border transition-all"
            :class="selectedDay === d ? 'bg-[#661190] text-white border-[#661190]' : 'bg-white text-[#6B5B7B] border-[#DCDFF2]'"
          >
            {{ d.split(',')[0] }}
          </button>
        </div>

        <div class="grid grid-cols-1 md:grid-cols-2 gap-3">
          <div
            v-for="(it, idx) in filteredRundown"
            :key="it.id"
            :style="{ '--d': `${Math.min(idx * 35, 350)}ms` }"
            class="elok-card-in p-3.5 rounded-2xl border transition-all"
            :class="it.is_active ? 'elok-deep-grad text-white border-transparent shadow-md' : 'bg-white border-[#DCDFF2]'"
          >
            <div class="flex items-center justify-between gap-2 text-xs">
              <span
                class="font-bold flex items-center gap-1"
                :class="it.is_active ? 'text-[#FDE68A]' : 'text-[#911CCB]'"
              >
                <PhClock :size="14" weight="duotone" />
                {{ it.start_time }} – {{ it.end_time }}
              </span>
              <span
                class="px-2 py-0.5 rounded-full text-[10px] font-bold uppercase inline-flex items-center gap-1.5"
                :class="it.is_active ? 'bg-white/20 text-white' : 'bg-[#F4F2FA] text-[#661190]'"
              >
                <span v-if="it.is_active" class="elok-ping w-1.5 h-1.5 rounded-full bg-[#FDE68A]"></span>
                {{ it.is_active ? 'Sedang Berlangsung' : it.block_name }}
              </span>
            </div>
            <div class="font-bold text-sm mt-1">{{ it.title }}</div>
            <div class="text-xs mt-1" :class="it.is_active ? 'text-[#E9D5FF]' : 'text-[#6B5B7B]'">
              {{ it.pic_label }} · {{ it.dress_code }}
            </div>
          </div>
        </div>
      </div>

      <!-- TAB 2: INFO HOTEL & LO -->
      <div v-else-if="activeTab === 'info' && eventStore.info" key="rd-info" class="elok-stagger grid grid-cols-1 md:grid-cols-2 gap-4 items-start">
        <div class="elok-stagger space-y-4">
        <div class="elok-hover-lift p-4 sm:p-5 rounded-2xl bg-white border border-[#DCDFF2] space-y-2.5 text-xs shadow-xs">
          <h2 class="text-sm font-bold text-[#2B0942] flex items-center gap-2">
            <PhMapPin :size="18" weight="duotone" class="text-[#911CCB]" />
            Lokasi ({{ eventStore.info.venue_name }})
          </h2>
          <div class="space-y-1.5 text-[#2B0942]">
            <div><strong>Ruang Meeting:</strong> {{ eventStore.info.default_hall_name }} ({{ eventStore.info.default_hall_floor }})</div>
            <div><strong>Makan:</strong> {{ eventStore.info.dining_location }}</div>
            <div><strong>Salat:</strong> {{ eventStore.info.prayer_location }}</div>
            <div><strong>Penitipan Barang:</strong> {{ eventStore.info.luggage_location }}</div>
            <div><strong>Check-Out:</strong> {{ eventStore.info.checkout_info }}</div>
          </div>
        </div>

        <div class="elok-hover-lift p-4 sm:p-5 rounded-2xl bg-white border border-[#DCDFF2] space-y-2 text-xs shadow-xs">
          <h2 class="text-sm font-bold text-[#2B0942] flex items-center gap-2">
            <PhTShirt :size="18" weight="duotone" class="text-[#911CCB]" />
            Dress Code
          </h2>
          <div><strong>Pagi–Sore:</strong> {{ eventStore.info.dresscode_day }}</div>
          <div><strong>Malam:</strong> {{ eventStore.info.dresscode_night }}</div>
        </div>
        </div>

        <div class="elok-hover-lift p-4 sm:p-5 rounded-2xl bg-white border border-[#DCDFF2] space-y-2.5 text-xs shadow-xs">
          <h2 class="text-sm font-bold text-[#2B0942] flex items-center gap-2">
            <PhPhoneCall :size="18" weight="duotone" class="text-[#911CCB]" />
            Kontak LO
          </h2>
          <div class="space-y-2">
            <a
              v-for="c in eventStore.info.contacts"
              :key="c.name"
              :href="`https://wa.me/${c.phone}`"
              target="_blank"
              class="flex items-center justify-between p-2.5 rounded-xl bg-[#F4F2FA] hover:bg-[#EDEAF5]"
            >
              <div>
                <div class="font-bold text-[#2B0942]">{{ c.name }}</div>
                <div class="text-[#6B5B7B]">{{ c.role }}</div>
              </div>
              <span class="px-2.5 py-1 rounded-lg bg-[#661190] text-white font-bold">Chat WA</span>
            </a>
          </div>
        </div>
      </div>

      <!-- TAB 3: GUDANG MATERI & BAHAN -->
      <div v-else-if="activeTab === 'materials'" key="rd-mat" class="space-y-3">
        <div v-if="eventStore.materials.length === 0" class="elok-card-in p-6 rounded-2xl bg-white border border-[#DCDFF2] text-center text-xs text-[#6B5B7B]">
          Belum ada materi.
        </div>
        <div v-else class="grid grid-cols-1 md:grid-cols-2 gap-3">
          <div
            v-for="(m, idx) in eventStore.materials"
            :key="m.id"
            :style="{ '--d': `${Math.min(idx * 45, 360)}ms` }"
            class="elok-card-in elok-hover-lift p-3.5 rounded-2xl bg-white border border-[#DCDFF2] flex items-center justify-between gap-3 shadow-xs"
          >
            <div class="min-w-0">
              <span class="text-[10px] font-bold uppercase text-[#911CCB]">{{ m.category }}</span>
              <h3 class="text-sm font-bold text-[#2B0942] truncate">{{ m.title }}</h3>
              <p v-if="m.description" class="text-xs text-[#6B5B7B] truncate">{{ m.description }}</p>
            </div>
            <a
              :href="m.download_url"
              target="_blank"
              class="px-3 py-2 rounded-xl elok-purple-grad text-white text-xs font-bold flex items-center gap-1 shrink-0"
            >
              <PhArrowSquareOut v-if="m.item_type === 'LINK'" :size="15" weight="duotone" />
              <PhDownloadSimple v-else :size="15" weight="duotone" />
              {{ m.item_type === 'LINK' ? 'Buka' : 'Unduh' }}
            </a>
          </div>
        </div>
      </div>
      </Transition>
    </div>
  </div>
</template>
