<script setup lang="ts">
import { ref, watch } from 'vue'
import { useAdminStore } from '../stores/admin'
import { useEventStore } from '../stores/event'
import { usePanitiaTheme } from '../composables/useTheme'
import {
  DEFAULT_HUB_THEME,
  HUB_THEME_PRESETS,
  applyHubThemeToDOM,
  normalizeHubTheme,
  parseHubThemeJSON,
} from '../composables/useHubTheme'
import type { HubThemeConfig } from '../types/elok'
import {
  PhArrowCounterClockwise,
  PhCheck,
  PhLock,
  PhMoon,
  PhPalette,
  PhSparkle,
  PhSun,
  PhX,
} from '@phosphor-icons/vue'

const props = defineProps<{
  open: boolean
}>()

const emit = defineEmits<{
  (e: 'close'): void
  (e: 'saved', message: string): void
}>()

const adminStore = useAdminStore()
const eventStore = useEventStore()
const panitiaTheme = usePanitiaTheme()

const draft = ref<HubThemeConfig>({ ...DEFAULT_HUB_THEME })
const saving = ref(false)
const errMsg = ref('')

function hydrateDraft() {
  const fromSettings = adminStore.dashboard?.settings?.hub_theme_json
  if (fromSettings) {
    draft.value = parseHubThemeJSON(fromSettings)
  } else if (eventStore.info?.hub_theme) {
    draft.value = normalizeHubTheme(eventStore.info.hub_theme)
  } else {
    draft.value = { ...DEFAULT_HUB_THEME }
  }
  errMsg.value = ''
}

watch(
  () => props.open,
  (isOpen) => {
    if (isOpen) hydrateDraft()
  },
  { immediate: true }
)

function selectPreset(presetId: string) {
  const hit = HUB_THEME_PRESETS.find((p) => p.id === presetId)
  if (!hit) return
  draft.value = {
    ...hit.config,
    default_mode: draft.value.default_mode,
    lock_mode: draft.value.lock_mode,
  }
}

function markCustom() {
  draft.value.preset = 'custom'
}

function resetDefault() {
  draft.value = { ...DEFAULT_HUB_THEME }
}

async function saveTheme() {
  saving.value = true
  errMsg.value = ''
  try {
    const clean = normalizeHubTheme(draft.value)
    await adminStore.updateSettings({
      hub_theme_json: JSON.stringify(clean),
    })
    applyHubThemeToDOM(clean)
    eventStore.broadcastLocalSync('settings_updated', { hub_theme: clean })
    await Promise.all([
      adminStore.fetchDashboard().catch(() => {}),
      eventStore.fetchEventInfo().catch(() => {}),
    ])
    emit('saved', 'Tema ElokHub diperbarui secara real-time untuk seluruh peserta')
    emit('close')
  } catch (e: any) {
    errMsg.value = e?.message || 'Gagal menyimpan tema ElokHub'
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <Transition name="elok-modal">
    <div
      v-if="open"
      class="fixed inset-0 z-50 bg-black/65 backdrop-blur-xs flex items-center justify-center p-3 sm:p-5"
      @click.self="emit('close')"
    >
      <div
        class="w-full max-w-2xl rounded-2xl border shadow-2xl overflow-hidden flex flex-col max-h-[90dvh]"
        :class="
          panitiaTheme.isDark.value
            ? 'bg-[#14171F] border-white/10 text-[#F4F5F7]'
            : 'bg-white border-[#E2E5EB] text-[#111318]'
        "
      >
        <!-- Header -->
        <div
          class="px-5 py-3.5 border-b flex items-center justify-between gap-3 shrink-0"
          :class="panitiaTheme.isDark.value ? 'border-white/10' : 'border-[#E2E5EB]'"
        >
          <div class="flex items-center gap-2.5 min-w-0">
            <div
              class="w-8 h-8 rounded-lg flex items-center justify-center shrink-0"
              :class="panitiaTheme.isDark.value ? 'bg-white/10 text-white' : 'bg-[#18181B] text-white'"
            >
              <PhPalette weight="duotone" class="w-4 h-4" />
            </div>
            <div class="min-w-0">
              <h2 class="text-sm font-bold leading-tight">Pengaturan Tema</h2>
              <p
                class="text-[11px] truncate"
                :class="panitiaTheme.isDark.value ? 'text-[#9CA3AF]' : 'text-[#5A6270]'"
              >
                Ubah tema publik ElokHub (HP peserta) tanpa memengaruhi tampilan netral Panitia.
              </p>
            </div>
          </div>
          <button
            type="button"
            class="w-7 h-7 rounded-lg flex items-center justify-center shrink-0 transition-colors"
            :class="
              panitiaTheme.isDark.value
                ? 'hover:bg-white/10 text-[#9CA3AF] hover:text-white'
                : 'hover:bg-[#F1F3F6] text-[#5A6270] hover:text-[#111318]'
            "
            @click="emit('close')"
          >
            <PhX weight="bold" class="w-4 h-4" />
          </button>
        </div>

        <!-- Body -->
        <div class="flex-1 overflow-y-auto p-5 space-y-5 text-xs">
          <!-- Workspace Panitia Mode (Independent) -->
          <div
            class="p-3.5 rounded-xl border flex flex-wrap items-center justify-between gap-3"
            :class="
              panitiaTheme.isDark.value
                ? 'bg-[#1B1F2A] border-white/10'
                : 'bg-[#F6F7F9] border-[#E2E5EB]'
            "
          >
            <div>
              <div class="font-bold text-xs">Tampilan Panel Panitia (Lokal)</div>
              <div
                class="text-[11px] mt-0.5"
                :class="panitiaTheme.isDark.value ? 'text-[#9CA3AF]' : 'text-[#5A6270]'"
              >
                Studio Pro Netral · selalu terpisah dari warna event ElokHub.
              </div>
            </div>
            <div
              class="inline-flex rounded-lg p-0.5 border"
              :class="panitiaTheme.isDark.value ? 'bg-[#0C0E12] border-white/10' : 'bg-white border-[#E2E5EB]'"
            >
              <button
                type="button"
                class="px-3 py-1.5 rounded-md font-semibold flex items-center gap-1.5 transition-colors"
                :class="
                  panitiaTheme.isDark.value
                    ? 'bg-white text-[#0C0E12]'
                    : 'text-[#5A6270] hover:text-[#111318]'
                "
                @click="panitiaTheme.setTheme('dark')"
              >
                <PhMoon weight="duotone" class="w-3.5 h-3.5" /> Gelap
              </button>
              <button
                type="button"
                class="px-3 py-1.5 rounded-md font-semibold flex items-center gap-1.5 transition-colors"
                :class="
                  !panitiaTheme.isDark.value
                    ? 'bg-[#18181B] text-white'
                    : 'text-[#9CA3AF] hover:text-white'
                "
                @click="panitiaTheme.setTheme('light')"
              >
                <PhSun weight="duotone" class="w-3.5 h-3.5" /> Terang
              </button>
            </div>
          </div>

          <!-- Live Mini Preview of ElokHub Participant UI -->
          <div class="space-y-2">
            <div class="flex items-center justify-between">
              <span
                class="text-[11px] font-bold uppercase tracking-wider"
                :class="panitiaTheme.isDark.value ? 'text-[#9CA3AF]' : 'text-[#5A6270]'"
              >
                Pratinjau Tema ElokHub (Peserta)
              </span>
              <span
                class="text-[10px] font-semibold px-2 py-0.5 rounded-full border"
                :class="
                  panitiaTheme.isDark.value
                    ? 'border-white/10 text-[#9CA3AF]'
                    : 'border-[#E2E5EB] text-[#5A6270]'
                "
              >
                Mode: {{ draft.default_mode === 'dark' ? 'Gelap' : 'Terang' }}{{ draft.lock_mode ? ' · Dikunci' : '' }}
              </span>
            </div>

            <div
              class="rounded-xl p-4 border transition-colors"
              :style="{
                background:
                  draft.default_mode === 'dark'
                    ? `linear-gradient(135deg, ${draft.deep} 0%, #0B0E18 65%, ${draft.primary} 145%)`
                    : `linear-gradient(135deg, ${draft.surface_bg} 0%, #FFFFFF 100%)`,
                borderColor: draft.default_mode === 'dark' ? 'rgba(255,255,255,0.12)' : 'rgba(0,0,0,0.08)',
              }"
            >
              <div class="flex flex-wrap items-center justify-between gap-3">
                <div>
                  <div
                    class="text-[10px] font-extrabold uppercase tracking-[0.2em]"
                    :style="{ color: draft.default_mode === 'dark' ? draft.gold : draft.secondary }"
                  >
                    ELOKHUB 2027
                  </div>
                  <div
                    class="text-base font-extrabold mt-0.5"
                    :style="{ color: draft.default_mode === 'dark' ? '#FFFFFF' : draft.deep }"
                  >
                    {{ eventStore.info?.event_title || 'Annual Meeting Elok 2027' }}
                  </div>
                </div>
                <div class="flex items-center gap-2">
                  <span
                    class="px-3 py-1.5 rounded-full text-[11px] font-extrabold text-white shadow-sm"
                    :style="{
                      background: `linear-gradient(135deg, ${draft.primary} 0%, ${draft.secondary} 65%, ${draft.accent} 100%)`,
                    }"
                  >
                    Tombol Utama
                  </span>
                  <span
                    class="px-2.5 py-1.5 rounded-full text-[11px] font-extrabold"
                    :style="{
                      backgroundColor: draft.gold,
                      color: '#0C0E12',
                    }"
                  >
                    Sorotan
                  </span>
                </div>
              </div>
            </div>
          </div>

          <!-- Preset Palette Grid -->
          <div class="space-y-2">
            <div
              class="text-[11px] font-bold uppercase tracking-wider"
              :class="panitiaTheme.isDark.value ? 'text-[#9CA3AF]' : 'text-[#5A6270]'"
            >
              Preset Tema ElokHub
            </div>
            <div class="grid grid-cols-1 sm:grid-cols-2 md:grid-cols-3 gap-2">
              <button
                v-for="p in HUB_THEME_PRESETS"
                :key="p.id"
                type="button"
                class="p-2.5 rounded-xl border text-left transition-all flex flex-col gap-2"
                :class="
                  draft.preset === p.id
                    ? panitiaTheme.isDark.value
                      ? 'bg-[#1F2430] border-white text-white'
                      : 'bg-[#F4F5F7] border-[#18181B] text-[#111318]'
                    : panitiaTheme.isDark.value
                      ? 'bg-[#14171F] border-white/10 hover:border-white/25'
                      : 'bg-white border-[#E2E5EB] hover:border-[#9CA3AF]'
                "
                @click="selectPreset(p.id)"
              >
                <div class="flex items-center justify-between gap-2">
                  <div class="flex items-center -space-x-1">
                    <span
                      class="w-4 h-4 rounded-full border border-white/40"
                      :style="{ backgroundColor: p.config.primary }"
                    ></span>
                    <span
                      class="w-4 h-4 rounded-full border border-white/40"
                      :style="{ backgroundColor: p.config.secondary }"
                    ></span>
                    <span
                      class="w-4 h-4 rounded-full border border-white/40"
                      :style="{ backgroundColor: p.config.accent }"
                    ></span>
                    <span
                      class="w-4 h-4 rounded-full border border-white/40"
                      :style="{ backgroundColor: p.config.gold }"
                    ></span>
                  </div>
                  <PhCheck v-if="draft.preset === p.id" weight="bold" class="w-3.5 h-3.5 shrink-0" />
                </div>
                <div>
                  <div class="font-bold text-xs leading-tight">{{ p.name }}</div>
                  <div
                    class="text-[10px] leading-snug mt-0.5"
                    :class="panitiaTheme.isDark.value ? 'text-[#9CA3AF]' : 'text-[#5A6270]'"
                  >
                    {{ p.subtitle }}
                  </div>
                </div>
              </button>
            </div>
          </div>

          <!-- Custom Color Pickers -->
          <div class="space-y-2">
            <div class="flex items-center justify-between">
              <span
                class="text-[11px] font-bold uppercase tracking-wider"
                :class="panitiaTheme.isDark.value ? 'text-[#9CA3AF]' : 'text-[#5A6270]'"
              >
                Kustomisasi Warna
              </span>
              <span
                v-if="draft.preset === 'custom'"
                class="text-[10px] font-semibold inline-flex items-center gap-1"
                :class="panitiaTheme.isDark.value ? 'text-amber-300' : 'text-amber-700'"
              >
                <PhSparkle weight="fill" class="w-3 h-3" /> Kustom
              </span>
            </div>
            <div class="grid grid-cols-2 sm:grid-cols-3 gap-2">
              <label
                v-for="field in [
                  { key: 'primary', label: 'Utama' },
                  { key: 'secondary', label: 'Sekunder' },
                  { key: 'accent', label: 'Aksen' },
                  { key: 'deep', label: 'Gelap' },
                  { key: 'gold', label: 'Sorotan' },
                  { key: 'surface_bg', label: 'Latar Terang' },
                ] as const"
                :key="field.key"
                class="p-2 rounded-xl border flex items-center justify-between gap-2 cursor-pointer"
                :class="
                  panitiaTheme.isDark.value
                    ? 'bg-[#0C0E12] border-white/10'
                    : 'bg-[#F8F9FB] border-[#E2E5EB]'
                "
              >
                <div class="min-w-0">
                  <div class="text-[11px] font-bold leading-tight">{{ field.label }}</div>
                  <div
                    class="text-[10px] font-mono uppercase mt-0.5"
                    :class="panitiaTheme.isDark.value ? 'text-[#9CA3AF]' : 'text-[#5A6270]'"
                  >
                    {{ draft[field.key] }}
                  </div>
                </div>
                <input
                  v-model="draft[field.key]"
                  type="color"
                  class="w-7 h-7 rounded-lg cursor-pointer border-0 bg-transparent p-0 shrink-0"
                  @input="markCustom"
                />
              </label>
            </div>
          </div>

          <!-- Participant Default Mode & Lock -->
          <div
            class="p-3.5 rounded-xl border space-y-3"
            :class="
              panitiaTheme.isDark.value
                ? 'bg-[#1B1F2A] border-white/10'
                : 'bg-[#F6F7F9] border-[#E2E5EB]'
            "
          >
            <div class="flex flex-wrap items-center justify-between gap-2">
              <div>
                <div class="font-bold text-xs">Mode Bawaan HP Peserta</div>
                <div
                  class="text-[11px] mt-0.5"
                  :class="panitiaTheme.isDark.value ? 'text-[#9CA3AF]' : 'text-[#5A6270]'"
                >
                  Atur apakah halaman peserta default tampil Gelap atau Terang.
                </div>
              </div>
              <div
                class="inline-flex rounded-lg p-0.5 border"
                :class="panitiaTheme.isDark.value ? 'bg-[#0C0E12] border-white/10' : 'bg-white border-[#E2E5EB]'"
              >
                <button
                  type="button"
                  class="px-3 py-1.5 rounded-md font-semibold flex items-center gap-1.5"
                  :class="
                    draft.default_mode === 'dark'
                      ? panitiaTheme.isDark.value
                        ? 'bg-white text-[#0C0E12]'
                        : 'bg-[#18181B] text-white'
                      : panitiaTheme.isDark.value
                        ? 'text-[#9CA3AF]'
                        : 'text-[#5A6270]'
                  "
                  @click="draft.default_mode = 'dark'"
                >
                  <PhMoon weight="duotone" class="w-3.5 h-3.5" /> Gelap
                </button>
                <button
                  type="button"
                  class="px-3 py-1.5 rounded-md font-semibold flex items-center gap-1.5"
                  :class="
                    draft.default_mode === 'light'
                      ? panitiaTheme.isDark.value
                        ? 'bg-white text-[#0C0E12]'
                        : 'bg-[#18181B] text-white'
                      : panitiaTheme.isDark.value
                        ? 'text-[#9CA3AF]'
                        : 'text-[#5A6270]'
                  "
                  @click="draft.default_mode = 'light'"
                >
                  <PhSun weight="duotone" class="w-3.5 h-3.5" /> Terang
                </button>
              </div>
            </div>

            <label class="flex items-center justify-between gap-3 pt-2 border-t cursor-pointer" :class="panitiaTheme.isDark.value ? 'border-white/10' : 'border-[#E2E5EB]'">
              <div class="flex items-center gap-2">
                <PhLock weight="duotone" class="w-4 h-4 shrink-0" />
                <div>
                  <div class="font-bold text-xs">Kunci mode tampilan peserta</div>
                  <div
                    class="text-[11px]"
                    :class="panitiaTheme.isDark.value ? 'text-[#9CA3AF]' : 'text-[#5A6270]'"
                  >
                    Jika aktif, semua HP peserta langsung diseragamkan ke mode di atas.
                  </div>
                </div>
              </div>
              <input v-model="draft.lock_mode" type="checkbox" class="w-4 h-4 accent-zinc-500 cursor-pointer" />
            </label>
          </div>

          <div
            v-if="errMsg"
            class="px-3 py-2 rounded-xl border text-xs font-semibold"
            :class="
              panitiaTheme.isDark.value
                ? 'bg-rose-500/15 border-rose-500/30 text-rose-200'
                : 'bg-rose-50 border-rose-200 text-rose-700'
            "
          >
            {{ errMsg }}
          </div>
        </div>

        <!-- Footer -->
        <div
          class="px-5 py-3 border-t flex flex-wrap items-center justify-between gap-2 shrink-0"
          :class="panitiaTheme.isDark.value ? 'border-white/10 bg-[#0F1218]' : 'border-[#E2E5EB] bg-[#F8F9FB]'"
        >
          <button
            type="button"
            class="px-3 py-2 rounded-lg border text-xs font-semibold flex items-center gap-1.5 transition-colors"
            :class="
              panitiaTheme.isDark.value
                ? 'border-white/10 text-[#9CA3AF] hover:text-white hover:bg-white/5'
                : 'border-[#E2E5EB] text-[#5A6270] hover:text-[#111318] hover:bg-white'
            "
            @click="resetDefault"
          >
            <PhArrowCounterClockwise weight="bold" class="w-3.5 h-3.5" /> Reset Default
          </button>

          <div class="flex items-center gap-2">
            <button
              type="button"
              class="px-3.5 py-2 rounded-lg border text-xs font-semibold transition-colors"
              :class="
                panitiaTheme.isDark.value
                  ? 'border-white/10 text-[#9CA3AF] hover:text-white hover:bg-white/5'
                  : 'border-[#E2E5EB] text-[#5A6270] hover:text-[#111318] hover:bg-white'
              "
              @click="emit('close')"
            >
              Batal
            </button>
            <button
              type="button"
              :disabled="saving"
              class="px-4 py-2 rounded-lg text-xs font-bold flex items-center gap-1.5 transition-all disabled:opacity-60"
              :class="
                panitiaTheme.isDark.value
                  ? 'bg-[#F4F5F7] text-[#0C0E12] hover:bg-white'
                  : 'bg-[#18181B] text-white hover:bg-[#27272A]'
              "
              @click="saveTheme"
            >
              <PhCheck weight="bold" class="w-3.5 h-3.5" />
              {{ saving ? 'Menyimpan...' : 'Terapkan ke ElokHub' }}
            </button>
          </div>
        </div>
      </div>
    </div>
  </Transition>
</template>
