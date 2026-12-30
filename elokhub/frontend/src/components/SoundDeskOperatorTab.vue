<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useAdminStore } from '../stores/admin'
import { confirmAction } from '../composables/useConfirmDialog'
import {
  useSoundEngine,
  OFFICIAL_ELOK_TRACKS,
  formatAudioTime,
} from '../composables/useSoundEngine'
import type { AudioTrack } from '../types/elok'
import {
  PhArrowsClockwise,
  PhCloudArrowUp,
  PhEqualizer,
  PhFaders,
  PhLightning,
  PhMicrophoneStage,
  PhMusicNotes,
  PhPause,
  PhPencilSimple,
  PhPlay,
  PhRepeat,
  PhSlidersHorizontal,
  PhSpeakerHigh,
  PhSpeakerSlash,
  PhStop,
  PhTrash,
  PhX,
} from '@phosphor-icons/vue'

const props = defineProps<{
  isActiveTab?: boolean
}>()

const emit = defineEmits<{
  (e: 'notify', msg: string, isError?: boolean): void
}>()

const adminStore = useAdminStore()
const sound = useSoundEngine()

const showAdvanced = ref(false)
const showUpload = ref(false)
const uploading = ref(false)
const uploadChannel = ref<'BGM' | 'SFX'>('BGM')
const uploadCategory = ref('Latar')
const fileInputRef = ref<HTMLInputElement | null>(null)
const listFilter = ref<'ALL' | 'BGM' | 'SFX'>('ALL')

const editingTrack = ref<AudioTrack | null>(null)
const savingEdit = ref(false)

const CATEGORIES = ['Latar', 'Registrasi', 'Coffee Break', 'Launching', 'Awarding', 'Wisuda', 'Pengingat Waktu', 'Efek']

const allTracks = computed(() => {
  const src = adminStore.audioTracks.length ? adminStore.audioTracks : OFFICIAL_ELOK_TRACKS
  return [...src].sort((a, b) => {
    const ha = a.hotkey || '99'
    const hb = b.hotkey || '99'
    if (ha !== hb) return ha.localeCompare(hb)
    return a.id - b.id
  })
})

const bgmTracks = computed(() => allTracks.value.filter((t) => t.channel === 'BGM'))

const filteredTracks = computed(() => {
  if (listFilter.value === 'ALL') return allTracks.value
  return allTracks.value.filter((t) => t.channel === listFilter.value)
})

function shortPadTitle(title: string): string {
  return title
    .replace(/^ELOK ANTHEM\s*-\s*/i, '')
    .replace(/,\s*ENJOY,\s*/i, ' / ')
    .trim()
}

const progressPct = computed(() => {
  const dur = sound.bgmDurationSec.value || 1
  return Math.min(100, Math.max(0, (sound.bgmCurrentSec.value / dur) * 100))
})

const trimStartPct = computed(() => {
  const dur = sound.bgmDurationSec.value || 1
  return Math.min(100, Math.max(0, (sound.bgmClipStart.value / dur) * 100))
})

const trimWidthPct = computed(() => {
  const dur = sound.bgmDurationSec.value || 1
  const span = Math.max(0, sound.bgmClipEnd.value - sound.bgmClipStart.value)
  return Math.min(100 - trimStartPct.value, Math.max(1, (span / dur) * 100))
})

async function triggerPlayBgm(track: AudioTrack) {
  try {
    await sound.playBgm(track)
  } catch (e: any) {
    emit('notify', e?.message || 'Gagal memutar BGM', true)
  }
}

async function triggerToggleBgm() {
  if (sound.bgmPlaying.value) {
    sound.pauseBgm()
  } else if (sound.activeBgmTrack.value) {
    await sound.resumeBgm()
  } else if (bgmTracks.value.length > 0) {
    await triggerPlayBgm(bgmTracks.value[0])
  }
}

function triggerStopBgm(fadeSec = 0.25) {
  sound.stopBgm(fadeSec)
}

function triggerFadeAll() {
  sound.fadeOutAll(2.0)
  emit('notify', 'Fade out semua audio')
}

async function triggerSeek(ev: MouseEvent) {
  const el = ev.currentTarget as HTMLElement
  const rect = el.getBoundingClientRect()
  const ratio = Math.min(1, Math.max(0, (ev.clientX - rect.left) / Math.max(1, rect.width)))
  const targetSec = ratio * (sound.bgmDurationSec.value || 0)
  await sound.seekBgm(targetSec)
}

function triggerDuckToggle() {
  sound.setDucking(!sound.isDucking.value)
}

function onDuckLevelInput(val: number) {
  sound.setDucking(sound.isDucking.value, val)
}

function onMasterVolInput(val: number) {
  sound.setMasterVolume(val)
}

function triggerMuteToggle() {
  sound.setMuted(!sound.isMuted.value)
}

function onEqChange(bass: number, mid: number, treble: number) {
  sound.setEq(bass, mid, treble)
}

function triggerResetEq() {
  sound.resetEq()
}

async function triggerPlayPad(track: AudioTrack) {
  if (track.channel === 'SFX') {
    await triggerPlaySfx(track)
    return
  }
  if (sound.activeBgmTrack.value?.file_url === track.file_url && sound.bgmPlaying.value) {
    sound.pauseBgm()
    return
  }
  await triggerPlayBgm(track)
}

async function triggerPlaySfx(track: AudioTrack) {
  try {
    await sound.playSfxTrack(track)
  } catch (e: any) {
    emit('notify', e?.message || 'Gagal memutar SFX', true)
  }
}

function probeAudioDuration(file: File): Promise<number> {
  return new Promise((resolve) => {
    const objUrl = URL.createObjectURL(file)
    const el = document.createElement('audio')
    el.preload = 'metadata'
    el.onloadedmetadata = () => {
      const dur = Number.isFinite(el.duration) ? el.duration : 0
      URL.revokeObjectURL(objUrl)
      resolve(Math.round(dur * 10) / 10)
    }
    el.onerror = () => {
      URL.revokeObjectURL(objUrl)
      resolve(0)
    }
    el.src = objUrl
  })
}

async function handleAudioUpload(ev: Event) {
  const input = ev.target as HTMLInputElement
  const files = Array.from(input.files || [])
  input.value = ''
  if (!files.length) return

  uploading.value = true
  try {
    for (const file of files) {
      const dur = await probeAudioDuration(file)
      await adminStore.uploadAudioTrack(file, {
        channel: uploadChannel.value,
        category: uploadCategory.value,
        duration_sec: dur,
      })
    }
    showUpload.value = false
    emit('notify', `${files.length} audio diunggah`)
  } catch (e: any) {
    emit('notify', e?.message || 'Gagal mengunggah audio', true)
  } finally {
    uploading.value = false
  }
}

function openEdit(track: AudioTrack) {
  editingTrack.value = { ...track }
}

async function saveEdit() {
  if (!editingTrack.value) return
  savingEdit.value = true
  try {
    await adminStore.updateAudioTrack(editingTrack.value.id, editingTrack.value)
    if (sound.activeBgmTrack.value?.id === editingTrack.value.id) {
      sound.setLiveBgmVolume(editingTrack.value.default_vol)
      sound.setLiveBgmRate(editingTrack.value.playback_rate)
    }
    emit('notify', `"${editingTrack.value.title}" disimpan`)
    editingTrack.value = null
  } catch (e: any) {
    emit('notify', e?.message || 'Gagal menyimpan audio', true)
  } finally {
    savingEdit.value = false
  }
}

async function removeTrack(track: AudioTrack) {
  const ok = await confirmAction({
    title: 'Hapus Audio?',
    message: `Audio "${track.title}" akan dihapus dari daftar soundboard.`,
    confirmLabel: 'Hapus Audio',
    danger: true,
  })
  if (!ok) return
  try {
    if (sound.activeBgmTrack.value?.id === track.id) {
      sound.stopBgm(0.15)
    }
    await adminStore.deleteAudioTrack(track.id)
    if (editingTrack.value?.id === track.id) editingTrack.value = null
    emit('notify', `"${track.title}" dihapus`)
  } catch (e: any) {
    emit('notify', e?.message || 'Gagal menghapus audio', true)
  }
}

function handleDeskHotkey(e: KeyboardEvent) {
  if (!props.isActiveTab) return
  const tag = (e.target as HTMLElement | null)?.tagName
  if (tag === 'INPUT' || tag === 'TEXTAREA' || tag === 'SELECT') return
  if (e.metaKey || e.ctrlKey || e.altKey) return

  if (e.key === 'd' || e.key === 'D') {
    e.preventDefault()
    triggerDuckToggle()
    return
  }
  if (e.key >= '1' && e.key <= '9') {
    const matched = allTracks.value.find((t) => t.hotkey === e.key)
    if (matched) {
      e.preventDefault()
      triggerPlayPad(matched)
    }
  }
}

onMounted(() => {
  adminStore.fetchAudioTracks().catch(() => {})
  window.addEventListener('keydown', handleDeskHotkey)
})

onUnmounted(() => {
  window.removeEventListener('keydown', handleDeskHotkey)
})
</script>

<template>
  <div class="space-y-4">
    <!-- 1. MASTER BAR (1 Output Langsung: MC Bicara, Master Volume, VU Meter, Fade All) -->
    <div class="bg-white rounded-2xl border border-[#DCDFF2] p-4 shadow-xs space-y-3">
      <div class="flex flex-wrap items-center justify-between gap-2">
        <div class="flex items-center gap-2">
          <div class="w-8 h-8 rounded-xl elok-purple-grad text-white flex items-center justify-center shrink-0">
            <PhSpeakerHigh :size="17" weight="duotone" />
          </div>
          <h2 class="text-sm font-extrabold text-[#2B0942]">Audio</h2>
        </div>

        <div class="flex items-center gap-1.5">
          <button
            type="button"
            class="px-3 py-1.5 rounded-xl border text-xs font-bold flex items-center gap-1.5 transition-colors"
            :class="showAdvanced ? 'bg-[#F3E8FF] border-[#911CCB] text-[#661190]' : 'bg-[#F4F2FA] border-[#DCDFF2] text-[#6B5B7B]'"
            @click="showAdvanced = !showAdvanced"
          >
            <PhEqualizer :size="14" weight="duotone" />
            Lanjutan
          </button>
          <button
            type="button"
            class="px-3 py-1.5 rounded-xl bg-rose-600 hover:bg-rose-700 text-white text-xs font-extrabold flex items-center gap-1.5 shadow-xs transition-colors"
            @click="triggerFadeAll"
          >
            <PhStop :size="13" weight="fill" /> Fade All
          </button>
        </div>
      </div>

      <div class="grid grid-cols-1 md:grid-cols-12 gap-3 pt-2 border-t border-[#DCDFF2]/70 items-center">
        <!-- MC Bicara (Auto-Ducking) -->
        <div class="md:col-span-5">
          <button
            type="button"
            class="w-full py-2.5 px-4 rounded-xl text-xs font-extrabold flex items-center justify-center gap-2 transition-all shadow-xs"
            :class="
              sound.isDucking.value
                ? 'bg-amber-500 text-[#0A0D14] ring-2 ring-amber-300'
                : 'bg-[#F4F2FA] border border-[#DCDFF2] text-[#2B0942] hover:border-[#911CCB]'
            "
            @click="triggerDuckToggle"
          >
            <PhMicrophoneStage :size="16" weight="fill" />
            {{ sound.isDucking.value ? 'MC Bicara · Aktif' : 'MC Bicara' }}
          </button>
        </div>

        <!-- Master Volume & Live VU Meter -->
        <div class="md:col-span-7 p-2.5 rounded-2xl bg-[#F4F2FA] border border-[#DCDFF2] space-y-2">
          <div class="flex items-center gap-2.5">
            <button
              type="button"
              class="p-1.5 rounded-lg border border-[#DCDFF2] bg-white text-[#661190] shrink-0"
              :title="sound.isMuted.value ? 'Unmute' : 'Mute'"
              @click="triggerMuteToggle"
            >
              <PhSpeakerSlash v-if="sound.isMuted.value" :size="15" weight="bold" class="text-rose-500" />
              <PhSpeakerHigh v-else :size="15" weight="bold" />
            </button>
            <input
              type="range"
              min="0"
              max="1.2"
              step="0.02"
              :value="sound.masterVolume.value"
              class="flex-1 accent-[#661190]"
              @input="onMasterVolInput(Number(($event.target as HTMLInputElement).value))"
            />
            <span class="text-xs font-extrabold tabular-nums text-[#661190] w-11 text-right">
              {{ sound.isMuted.value ? 'MUTE' : `${Math.round(sound.masterVolume.value * 100)}%` }}
            </span>
          </div>

          <div class="h-2 w-full rounded-full bg-black/25 overflow-hidden p-0.5 flex gap-0.5">
            <div
              v-for="seg in 20"
              :key="seg"
              class="flex-1 rounded-xs transition-opacity duration-75"
              :class="seg <= 13 ? 'bg-emerald-400' : seg <= 17 ? 'bg-amber-400' : 'bg-rose-500'"
              :style="{ opacity: sound.vuLevel.value >= seg * 5 ? 1 : 0.14 }"
            ></div>
          </div>
        </div>
      </div>

      <!-- Collapsible Advanced Panel (EQ, Ducking Depth, Crossfade, Tempo, Auto-Cue) -->
      <div
        v-if="showAdvanced"
        class="p-3 rounded-2xl bg-[#F4F2FA] border border-[#DCDFF2] space-y-3 text-xs"
      >
        <div class="grid grid-cols-1 sm:grid-cols-3 gap-3">
          <div>
            <div class="flex justify-between font-bold text-[#6B5B7B] text-[11px]">
              <span>Bass</span>
              <span>{{ sound.eqBass.value > 0 ? `+${sound.eqBass.value}` : sound.eqBass.value }}dB</span>
            </div>
            <input
              type="range"
              min="-12"
              max="12"
              step="1"
              :value="sound.eqBass.value"
              class="w-full accent-[#661190]"
              @input="onEqChange(Number(($event.target as HTMLInputElement).value), sound.eqMid.value, sound.eqTreble.value)"
            />
          </div>
          <div>
            <div class="flex justify-between font-bold text-[#6B5B7B] text-[11px]">
              <span>Mid</span>
              <span>{{ sound.eqMid.value > 0 ? `+${sound.eqMid.value}` : sound.eqMid.value }}dB</span>
            </div>
            <input
              type="range"
              min="-12"
              max="12"
              step="1"
              :value="sound.eqMid.value"
              class="w-full accent-[#661190]"
              @input="onEqChange(sound.eqBass.value, Number(($event.target as HTMLInputElement).value), sound.eqTreble.value)"
            />
          </div>
          <div>
            <div class="flex justify-between font-bold text-[#6B5B7B] text-[11px]">
              <span>Treble</span>
              <span>{{ sound.eqTreble.value > 0 ? `+${sound.eqTreble.value}` : sound.eqTreble.value }}dB</span>
            </div>
            <input
              type="range"
              min="-12"
              max="12"
              step="1"
              :value="sound.eqTreble.value"
              class="w-full accent-[#661190]"
              @input="onEqChange(sound.eqBass.value, sound.eqMid.value, Number(($event.target as HTMLInputElement).value))"
            />
          </div>
        </div>

        <div class="flex flex-wrap items-center justify-between gap-3 pt-2 border-t border-[#DCDFF2]/70 text-[11px] font-bold">
          <div class="flex flex-wrap items-center gap-3">
            <label class="flex items-center gap-1.5 text-[#6B5B7B]">
              <span>Duck {{ Math.round(sound.duckLevel.value * 100) }}%</span>
              <input
                type="range"
                min="0.05"
                max="0.55"
                step="0.01"
                :value="sound.duckLevel.value"
                class="w-20 accent-[#661190]"
                @input="onDuckLevelInput(Number(($event.target as HTMLInputElement).value))"
              />
            </label>
            <label class="flex items-center gap-1.5 text-[#6B5B7B]">
              <span>Fade</span>
              <select v-model.number="sound.crossfadeSec.value" class="px-2 py-1 rounded-lg border border-[#DCDFF2] bg-white">
                <option :value="0">0s</option>
                <option :value="1">1s</option>
                <option :value="2">2s</option>
                <option :value="3">3s</option>
                <option :value="5">5s</option>
              </select>
            </label>
            <label class="flex items-center gap-1.5 text-[#6B5B7B]">
              <span>Tempo</span>
              <select
                :value="sound.bgmRate.value"
                class="px-2 py-1 rounded-lg border border-[#DCDFF2] bg-white"
                @change="sound.setLiveBgmRate(Number(($event.target as HTMLSelectElement).value))"
              >
                <option :value="0.85">0.85x</option>
                <option :value="1.0">1.0x</option>
                <option :value="1.1">1.1x</option>
                <option :value="1.2">1.2x</option>
              </select>
            </label>
          </div>
          <button type="button" class="text-[#661190] hover:underline flex items-center gap-1" @click="triggerResetEq">
            <PhArrowsClockwise :size="12" weight="bold" /> Reset EQ
          </button>
        </div>
      </div>
    </div>

    <!-- 2. BGM PLAYER & SFX SOUNDBOARD -->
    <div class="grid grid-cols-1 lg:grid-cols-12 gap-4">
      <!-- BGM DECK -->
      <div class="lg:col-span-6 bg-white rounded-2xl border border-[#DCDFF2] p-4 shadow-xs space-y-3">
        <div class="flex items-center justify-between gap-2">
          <div class="flex items-center gap-2 min-w-0">
            <PhMusicNotes :size="17" weight="duotone" class="text-[#911CCB] shrink-0" />
            <div class="min-w-0">
              <div class="text-xs font-extrabold text-[#2B0942] truncate">
                {{ sound.activeBgmTrack.value?.title || 'BGM' }}
              </div>
              <div class="text-[11px] text-[#6B5B7B] truncate">
                {{
                  sound.activeBgmTrack.value
                    ? `${formatAudioTime(sound.bgmClipStart.value)}–${formatAudioTime(sound.bgmClipEnd.value)}`
                    : 'Pilih lagu di bawah'
                }}
              </div>
            </div>
          </div>
          <span
            class="px-2 py-0.5 rounded-full text-[10px] font-extrabold shrink-0"
            :class="sound.bgmPlaying.value ? 'bg-emerald-50 text-emerald-700' : 'bg-[#F4F2FA] text-[#6B5B7B]'"
          >
            {{ sound.bgmLoading.value ? 'Muat...' : sound.bgmPlaying.value ? 'Aktif' : 'Siap' }}
          </span>
        </div>

        <div class="space-y-1">
          <div
            class="relative h-5 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2] overflow-hidden cursor-pointer"
            @click="triggerSeek"
          >
            <div
              v-if="sound.bgmDurationSec.value > 0"
              class="absolute inset-y-0 bg-[#911CCB]/20 border-x-2 border-[#911CCB]/70"
              :style="{ left: `${trimStartPct}%`, width: `${trimWidthPct}%` }"
            ></div>
            <div
              class="absolute inset-y-0 left-0 elok-purple-grad opacity-75 transition-all duration-100"
              :style="{ width: `${progressPct}%` }"
            ></div>
          </div>
          <div class="flex items-center justify-between text-[10px] font-bold tabular-nums text-[#6B5B7B]">
            <span>{{ formatAudioTime(sound.bgmCurrentSec.value) }}</span>
            <span>{{ formatAudioTime(sound.bgmDurationSec.value) }}</span>
          </div>
        </div>

        <div class="flex items-center gap-2">
          <button
            type="button"
            :disabled="!sound.activeBgmTrack.value && bgmTracks.length === 0"
            class="flex-1 py-2 px-3 rounded-xl elok-purple-grad text-white text-xs font-extrabold flex items-center justify-center gap-1.5 shadow-xs disabled:opacity-50"
            @click="triggerToggleBgm"
          >
            <PhPause v-if="sound.bgmPlaying.value" :size="14" weight="fill" />
            <PhPlay v-else :size="14" weight="fill" />
            {{ sound.bgmPlaying.value ? 'Jeda' : 'Putar' }}
          </button>
          <button
            type="button"
            :disabled="!sound.bgmPlaying.value && !sound.bgmPaused.value"
            class="px-3 py-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2] text-xs font-bold text-[#2B0942] disabled:opacity-50"
            @click="triggerStopBgm(0.2)"
          >
            Stop
          </button>
          <button
            type="button"
            :disabled="!sound.bgmPlaying.value"
            class="px-3 py-2 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2] text-xs font-bold text-[#661190] disabled:opacity-50"
            @click="triggerStopBgm(sound.activeBgmTrack.value?.fade_out_sec || 2.5)"
          >
            Fade
          </button>
        </div>
      </div>

      <!-- SOUNDBOARD PADS (Audio Resmi Elok & Upload Operator) -->
      <div class="lg:col-span-6 bg-white rounded-2xl border border-[#DCDFF2] p-4 shadow-xs space-y-2.5">
        <h3 class="text-xs font-extrabold text-[#2B0942] flex items-center gap-1.5">
          <PhLightning :size="15" weight="duotone" class="text-[#911CCB]" />
          Soundboard ({{ allTracks.length }})
        </h3>

        <div class="grid grid-cols-2 gap-2">
          <button
            v-for="tr in allTracks"
            :key="tr.id"
            type="button"
            class="p-2.5 rounded-xl border text-left transition-all active:scale-95"
            :class="
              sound.activeBgmTrack.value?.file_url === tr.file_url && sound.bgmPlaying.value
                ? 'elok-purple-grad text-white border-transparent shadow-sm'
                : 'bg-[#F4F2FA] hover:bg-[#F3E8FF] border-[#DCDFF2] hover:border-[#911CCB]'
            "
            :title="tr.title"
            @click="triggerPlayPad(tr)"
          >
            <div class="flex items-center justify-between gap-1.5">
              <span
                class="text-[11px] font-extrabold truncate"
                :class="sound.activeBgmTrack.value?.file_url === tr.file_url && sound.bgmPlaying.value ? 'text-white' : 'text-[#2B0942]'"
              >
                {{ shortPadTitle(tr.title) }}
              </span>
              <span
                v-if="tr.hotkey"
                class="text-[9px] font-black shrink-0"
                :class="sound.activeBgmTrack.value?.file_url === tr.file_url && sound.bgmPlaying.value ? 'text-[#FDE68A]' : 'text-[#661190]'"
              >
                {{ tr.hotkey }}
              </span>
            </div>
            <div
              class="text-[9px] font-semibold mt-0.5 truncate"
              :class="sound.activeBgmTrack.value?.file_url === tr.file_url && sound.bgmPlaying.value ? 'text-white/80' : 'text-[#6B5B7B]'"
            >
              {{ tr.category }} · {{ formatAudioTime(tr.duration_sec) }}
            </div>
          </button>
        </div>
      </div>
    </div>

    <!-- 3. AUDIO LIBRARY -->
    <div class="bg-white rounded-2xl border border-[#DCDFF2] p-4 shadow-xs space-y-3">
      <div class="flex flex-wrap items-center justify-between gap-2">
        <div class="flex items-center gap-2">
          <PhFaders :size="17" weight="duotone" class="text-[#911CCB]" />
          <h3 class="text-sm font-extrabold text-[#2B0942]">Daftar ({{ allTracks.length }})</h3>
          <div class="inline-flex rounded-xl bg-[#F4F2FA] border border-[#DCDFF2] p-0.5 text-[11px] font-bold">
            <button
              v-for="f in (['ALL', 'BGM', 'SFX'] as const)"
              :key="f"
              type="button"
              class="px-2 py-0.5 rounded-lg"
              :class="listFilter === f ? 'elok-purple-grad text-white' : 'text-[#6B5B7B]'"
              @click="listFilter = f"
            >
              {{ f === 'ALL' ? 'Semua' : f }}
            </button>
          </div>
        </div>

        <button
          type="button"
          class="px-3 py-1.5 rounded-xl elok-purple-grad text-white text-xs font-extrabold flex items-center gap-1.5 shadow-xs"
          @click="showUpload = !showUpload"
        >
          <PhCloudArrowUp :size="15" weight="bold" />
          Upload
        </button>
      </div>

      <!-- Collapsible Upload Bar -->
      <div
        v-if="showUpload"
        class="p-3 rounded-2xl bg-[#F4F2FA] border border-[#DCDFF2] flex flex-wrap items-center justify-between gap-2 text-xs"
      >
        <div class="flex flex-wrap items-center gap-2">
          <select v-model="uploadChannel" class="px-2.5 py-1.5 rounded-xl border border-[#DCDFF2] bg-white font-bold">
            <option value="BGM">BGM</option>
            <option value="SFX">SFX</option>
          </select>
          <select v-model="uploadCategory" class="px-2.5 py-1.5 rounded-xl border border-[#DCDFF2] bg-white font-bold">
            <option v-for="cat in CATEGORIES" :key="cat" :value="cat">{{ cat }}</option>
          </select>
        </div>
        <div class="flex items-center gap-2">
          <input
            ref="fileInputRef"
            type="file"
            accept=".mp3,.wav,.ogg,.m4a,.flac,.webm,audio/*"
            multiple
            class="hidden"
            @change="handleAudioUpload"
          />
          <button
            type="button"
            :disabled="uploading"
            class="px-3.5 py-1.5 rounded-xl elok-purple-grad text-white font-extrabold flex items-center gap-1.5 disabled:opacity-60"
            @click="fileInputRef?.click()"
          >
            <PhCloudArrowUp :size="15" weight="bold" />
            {{ uploading ? 'Mengunggah...' : 'Pilih File' }}
          </button>
        </div>
      </div>

      <div
        v-if="filteredTracks.length === 0"
        class="p-5 rounded-2xl bg-[#F4F2FA] border border-dashed border-[#DCDFF2] text-center text-xs text-[#6B5B7B]"
      >
        Belum ada file audio. Klik <strong>Upload</strong> untuk menambah MP3/WAV.
      </div>

      <div v-else class="grid grid-cols-1 md:grid-cols-2 gap-2">
        <div
          v-for="tr in filteredTracks"
          :key="tr.id"
          class="p-2.5 rounded-2xl border transition-all flex items-center justify-between gap-2.5"
          :class="
            sound.activeBgmTrack.value?.id === tr.id && sound.bgmPlaying.value
              ? 'bg-[#F3E8FF] border-[#911CCB]'
              : 'bg-[#F4F2FA] border-[#DCDFF2]'
          "
        >
          <div class="flex items-center gap-2.5 min-w-0">
            <button
              type="button"
              class="w-8 h-8 rounded-xl elok-purple-grad text-white flex items-center justify-center shrink-0 active:scale-95"
              @click="tr.channel === 'SFX' ? triggerPlaySfx(tr) : triggerPlayBgm(tr)"
            >
              <PhPlay :size="14" weight="fill" />
            </button>
            <div class="min-w-0">
              <div class="flex items-center gap-1.5">
                <span class="text-xs font-extrabold text-[#2B0942] truncate">{{ tr.title }}</span>
                <span class="px-1.5 py-0.5 rounded bg-white border border-[#DCDFF2] text-[9px] font-black text-[#661190] shrink-0">
                  {{ tr.channel }}
                </span>
                <PhRepeat v-if="tr.loop_enabled" :size="11" weight="bold" class="text-[#911CCB] shrink-0" />
              </div>
              <div class="text-[10px] text-[#6B5B7B] truncate">
                {{ Math.round(tr.default_vol * 100) }}% · {{ formatAudioTime(tr.trim_start_sec) }}–{{ formatAudioTime(tr.trim_end_sec || tr.duration_sec) }}
              </div>
            </div>
          </div>

          <div v-if="tr.id > 0" class="flex items-center gap-1 shrink-0">
            <button
              type="button"
              title="Edit"
              class="p-1.5 rounded-lg bg-white border border-[#DCDFF2] text-[#661190]"
              @click="openEdit(tr)"
            >
              <PhPencilSimple :size="14" weight="bold" />
            </button>
            <button
              type="button"
              title="Hapus"
              class="p-1.5 rounded-lg bg-white border border-[#DCDFF2] text-rose-600"
              @click="removeTrack(tr)"
            >
              <PhTrash :size="14" weight="bold" />
            </button>
          </div>
        </div>
      </div>

      <!-- Inline Track Editor -->
      <div
        v-if="editingTrack"
        class="p-3.5 rounded-2xl bg-[#F4F2FA] border-2 border-[#911CCB]/50 space-y-3 text-xs"
      >
        <div class="flex items-center justify-between">
          <div class="font-extrabold text-[#2B0942] flex items-center gap-1.5">
            <PhSlidersHorizontal :size="14" weight="duotone" class="text-[#911CCB]" />
            Edit · {{ editingTrack.title }}
          </div>
          <button type="button" class="p-1 rounded-lg bg-white border border-[#DCDFF2]" @click="editingTrack = null">
            <PhX :size="13" weight="bold" />
          </button>
        </div>

        <div class="grid grid-cols-1 sm:grid-cols-3 gap-2.5">
          <input v-model="editingTrack.title" placeholder="Judul" class="px-3 py-1.5 rounded-xl border border-[#DCDFF2] bg-white font-semibold" />
          <select v-model="editingTrack.channel" class="px-3 py-1.5 rounded-xl border border-[#DCDFF2] bg-white font-semibold">
            <option value="BGM">BGM</option>
            <option value="SFX">SFX</option>
          </select>
          <select v-model="editingTrack.category" class="px-3 py-1.5 rounded-xl border border-[#DCDFF2] bg-white font-semibold">
            <option v-for="cat in CATEGORIES" :key="cat" :value="cat">{{ cat }}</option>
          </select>
        </div>

        <div class="grid grid-cols-2 sm:grid-cols-5 gap-2.5">
          <label class="space-y-1">
            <span class="font-bold text-[#6B5B7B] text-[11px]">Vol {{ Math.round(editingTrack.default_vol * 100) }}%</span>
            <input v-model.number="editingTrack.default_vol" type="range" min="0" max="1.5" step="0.05" class="w-full accent-[#661190] mt-1.5" />
          </label>
          <label class="space-y-1">
            <span class="font-bold text-[#6B5B7B] text-[11px]">Mulai (dtk)</span>
            <input v-model.number="editingTrack.trim_start_sec" type="number" min="0" step="0.5" class="w-full px-2 py-1 rounded-xl border border-[#DCDFF2] bg-white font-semibold" />
          </label>
          <label class="space-y-1">
            <span class="font-bold text-[#6B5B7B] text-[11px]">Akhir (dtk)</span>
            <input v-model.number="editingTrack.trim_end_sec" type="number" min="0" step="0.5" class="w-full px-2 py-1 rounded-xl border border-[#DCDFF2] bg-white font-semibold" />
          </label>
          <label class="space-y-1">
            <span class="font-bold text-[#6B5B7B] text-[11px]">Fade In</span>
            <input v-model.number="editingTrack.fade_in_sec" type="number" min="0" max="12" step="0.5" class="w-full px-2 py-1 rounded-xl border border-[#DCDFF2] bg-white font-semibold" />
          </label>
          <label class="space-y-1">
            <span class="font-bold text-[#6B5B7B] text-[11px]">Fade Out</span>
            <input v-model.number="editingTrack.fade_out_sec" type="number" min="0" max="12" step="0.5" class="w-full px-2 py-1 rounded-xl border border-[#DCDFF2] bg-white font-semibold" />
          </label>
        </div>

        <div class="flex flex-wrap items-center justify-between gap-2 pt-1">
          <div class="flex flex-wrap items-center gap-3">
            <label class="flex items-center gap-1.5 font-bold cursor-pointer">
              <input v-model="editingTrack.loop_enabled" type="checkbox" class="accent-[#661190]" />
              <span>Loop</span>
            </label>
            <label class="flex items-center gap-1.5 font-bold">
              <span class="text-[#6B5B7B]">Tempo</span>
              <input v-model.number="editingTrack.playback_rate" type="number" min="0.5" max="1.5" step="0.05" class="w-16 px-2 py-1 rounded-lg border border-[#DCDFF2] bg-white" />
            </label>
            <label v-if="editingTrack.channel === 'SFX'" class="flex items-center gap-1.5 font-bold">
              <span class="text-[#6B5B7B]">Tombol</span>
              <input v-model="editingTrack.hotkey" type="text" maxlength="1" placeholder="-" class="w-10 px-2 py-1 rounded-lg border border-[#DCDFF2] bg-white text-center" />
            </label>
          </div>

          <div class="flex items-center gap-2">
            <button
              type="button"
              class="px-3 py-1.5 rounded-xl bg-white border border-[#DCDFF2] font-bold text-[#661190]"
              @click="editingTrack.channel === 'SFX' ? triggerPlaySfx(editingTrack) : triggerPlayBgm(editingTrack)"
            >
              Tes
            </button>
            <button
              type="button"
              :disabled="savingEdit"
              class="px-4 py-1.5 rounded-xl elok-purple-grad text-white font-extrabold disabled:opacity-60"
              @click="saveEdit"
            >
              Simpan
            </button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>
