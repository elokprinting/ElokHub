<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useAdminStore } from '../stores/admin'
import {
  useSoundEngine,
  SYNTH_SFX_PRESETS,
  formatAudioTime,
} from '../composables/useSoundEngine'
import type { AudioCuePayload, AudioTrack, SynthSfxKey } from '../types/elok'
import {
  PhArrowsClockwise,
  PhBell,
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
  PhWaveform,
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

const uploading = ref(false)
const uploadChannel = ref<'BGM' | 'SFX'>('BGM')
const uploadCategory = ref('Latar')
const fileInputRef = ref<HTMLInputElement | null>(null)
const listFilter = ref<'ALL' | 'BGM' | 'SFX'>('ALL')

const editingTrack = ref<AudioTrack | null>(null)
const savingEdit = ref(false)

const CATEGORIES = ['Latar', 'Registrasi', 'Coffee Break', 'Launching', 'Awarding', 'Wisuda', 'Efek']

const bgmTracks = computed(() => adminStore.audioTracks.filter((t) => t.channel === 'BGM'))
const sfxTracks = computed(() => adminStore.audioTracks.filter((t) => t.channel === 'SFX'))

const filteredTracks = computed(() => {
  if (listFilter.value === 'ALL') return adminStore.audioTracks
  return adminStore.audioTracks.filter((t) => t.channel === listFilter.value)
})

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

const shouldPlayLocally = () =>
  sound.outputTarget.value === 'operator' || sound.outputTarget.value === 'both'
const shouldRelayStage = () =>
  sound.outputTarget.value === 'stage' || sound.outputTarget.value === 'both'

async function relayCue(payload: AudioCuePayload) {
  if (!shouldRelayStage()) return
  try {
    await adminStore.sendAudioCue(payload)
  } catch (e: any) {
    emit('notify', e?.message || 'Gagal mengirim cue audio ke panggung', true)
  }
}

async function triggerPlayBgm(track: AudioTrack) {
  try {
    if (shouldPlayLocally()) {
      await sound.playBgm(track)
    }
    await relayCue({
      action: 'play_bgm',
      track,
      crossfade_sec: sound.crossfadeSec.value,
    })
  } catch (e: any) {
    emit('notify', e?.message || 'Gagal memutar audio BGM', true)
  }
}

async function triggerToggleBgm() {
  if (sound.bgmPlaying.value) {
    if (shouldPlayLocally()) sound.pauseBgm()
    await relayCue({ action: 'pause_bgm' })
  } else if (sound.activeBgmTrack.value) {
    if (shouldPlayLocally()) await sound.resumeBgm()
    await relayCue({
      action: 'play_bgm',
      track: sound.activeBgmTrack.value,
      seek_sec: sound.bgmCurrentSec.value,
    })
  } else if (bgmTracks.value.length > 0) {
    await triggerPlayBgm(bgmTracks.value[0])
  }
}

async function triggerStopBgm(fadeSec = 0.25) {
  if (shouldPlayLocally()) sound.stopBgm(fadeSec)
  await relayCue({ action: 'stop_bgm', fade_sec: fadeSec })
}

async function triggerFadeAll() {
  if (shouldPlayLocally()) sound.fadeOutAll(2.0)
  await relayCue({ action: 'fade_all', fade_sec: 2.0 })
  emit('notify', 'Fade out semua audio (2 detik)')
}

async function triggerSeek(ev: MouseEvent) {
  const el = ev.currentTarget as HTMLElement
  const rect = el.getBoundingClientRect()
  const ratio = Math.min(1, Math.max(0, (ev.clientX - rect.left) / Math.max(1, rect.width)))
  const targetSec = ratio * (sound.bgmDurationSec.value || 0)
  if (shouldPlayLocally()) await sound.seekBgm(targetSec)
  await relayCue({ action: 'seek_bgm', seek_sec: targetSec })
}

async function triggerDuckToggle() {
  const next = !sound.isDucking.value
  sound.setDucking(next)
  await relayCue({ action: 'duck', ducking: next, duck_level: sound.duckLevel.value })
}

async function onDuckLevelInput(val: number) {
  sound.setDucking(sound.isDucking.value, val)
  await relayCue({ action: 'duck', ducking: sound.isDucking.value, duck_level: val })
}

async function onMasterVolInput(val: number) {
  sound.setMasterVolume(val)
  await relayCue({ action: 'master', master_vol: val, muted: sound.isMuted.value })
}

async function triggerMuteToggle() {
  const next = !sound.isMuted.value
  sound.setMuted(next)
  await relayCue({ action: 'master', master_vol: sound.masterVolume.value, muted: next })
}

async function onEqChange(bass: number, mid: number, treble: number) {
  sound.setEq(bass, mid, treble)
  await relayCue({ action: 'eq', bass, mid, treble })
}

async function triggerResetEq() {
  sound.resetEq()
  await relayCue({ action: 'eq', bass: 0, mid: 0, treble: 0 })
}

async function triggerSynthSfx(key: SynthSfxKey) {
  if (shouldPlayLocally()) sound.playSynthSfx(key)
  await relayCue({ action: 'play_synth', synth: key })
}

async function triggerPlaySfx(track: AudioTrack) {
  try {
    if (shouldPlayLocally()) await sound.playSfxTrack(track)
    await relayCue({ action: 'play_sfx', track })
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
    emit('notify', `${files.length} file audio berhasil diunggah`)
  } catch (e: any) {
    emit('notify', e?.message || 'Gagal mengunggah file audio', true)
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
    // Sync live playback parameters if this track is currently active
    if (sound.activeBgmTrack.value?.id === editingTrack.value.id) {
      sound.setLiveBgmVolume(editingTrack.value.default_vol)
      sound.setLiveBgmRate(editingTrack.value.playback_rate)
    }
    emit('notify', `Pengaturan "${editingTrack.value.title}" disimpan`)
    editingTrack.value = null
  } catch (e: any) {
    emit('notify', e?.message || 'Gagal menyimpan pengaturan audio', true)
  } finally {
    savingEdit.value = false
  }
}

async function removeTrack(track: AudioTrack) {
  if (!confirm(`Hapus audio "${track.title}" secara permanen?`)) return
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
    const customSfx = sfxTracks.value.find((t) => t.hotkey === e.key)
    if (customSfx) {
      e.preventDefault()
      triggerPlaySfx(customSfx)
      return
    }
    const preset = SYNTH_SFX_PRESETS.find((p) => p.hotkey === e.key)
    if (preset) {
      e.preventDefault()
      triggerSynthSfx(preset.key)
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
    <!-- =======================================================================
         1. MASTER CONSOLE BAR (Output Routing, MC Bicara Ducking, VU Meter, EQ)
         ======================================================================= -->
    <div class="bg-white rounded-2xl border border-[#DCDFF2] p-4 shadow-xs space-y-4">
      <div class="flex flex-wrap items-center justify-between gap-3">
        <div class="flex items-center gap-2.5">
          <div class="w-9 h-9 rounded-xl elok-purple-grad text-white flex items-center justify-center shrink-0">
            <PhSpeakerHigh :size="19" weight="duotone" />
          </div>
          <div>
            <h2 class="text-sm font-extrabold text-[#2B0942]">Sound Desk</h2>
            <p class="text-[11px] text-[#6B5B7B]">
              Pintasan: tombol <span class="font-bold">D</span> (MC Bicara) · <span class="font-bold">1–6</span> (SFX)
            </p>
          </div>
        </div>

        <!-- Output Routing Switcher -->
        <div class="flex flex-wrap items-center gap-2">
          <div class="inline-flex items-center rounded-xl bg-[#F4F2FA] border border-[#DCDFF2] p-1 text-[11px] font-bold">
            <button
              type="button"
              class="px-2.5 py-1 rounded-lg transition-all"
              :class="sound.outputTarget.value === 'operator' ? 'elok-purple-grad text-white' : 'text-[#6B5B7B]'"
              @click="sound.outputTarget.value = 'operator'"
            >
              Laptop Operator
            </button>
            <button
              type="button"
              class="px-2.5 py-1 rounded-lg transition-all"
              :class="sound.outputTarget.value === 'stage' ? 'elok-purple-grad text-white' : 'text-[#6B5B7B]'"
              @click="sound.outputTarget.value = 'stage'"
            >
              Panggung
            </button>
            <button
              type="button"
              class="px-2.5 py-1 rounded-lg transition-all"
              :class="sound.outputTarget.value === 'both' ? 'elok-purple-grad text-white' : 'text-[#6B5B7B]'"
              @click="sound.outputTarget.value = 'both'"
            >
              Keduanya
            </button>
          </div>

          <button
            type="button"
            class="px-3 py-1.5 rounded-xl bg-rose-600 hover:bg-rose-700 text-white text-xs font-extrabold flex items-center gap-1.5 shadow-xs transition-colors"
            @click="triggerFadeAll"
          >
            <PhStop :size="14" weight="fill" /> Fade Out All (2s)
          </button>
        </div>
      </div>

      <!-- Master Controls Grid -->
      <div class="grid grid-cols-1 lg:grid-cols-12 gap-3 pt-2 border-t border-[#DCDFF2]/70">
        <!-- MC Bicara (Auto-Ducking) -->
        <div class="lg:col-span-4 p-3 rounded-2xl bg-[#F4F2FA] border border-[#DCDFF2] space-y-2.5">
          <div class="flex items-center justify-between gap-2">
            <span class="text-xs font-extrabold text-[#2B0942] flex items-center gap-1.5">
              <PhMicrophoneStage :size="15" weight="duotone" class="text-[#911CCB]" />
              Auto-Ducking
            </span>
            <span class="text-[11px] font-bold text-[#6B5B7B]">
              Turun ke {{ Math.round(sound.duckLevel.value * 100) }}%
            </span>
          </div>
          <button
            type="button"
            class="w-full py-2.5 px-4 rounded-xl text-xs font-extrabold flex items-center justify-center gap-2 transition-all shadow-xs"
            :class="
              sound.isDucking.value
                ? 'bg-amber-500 text-[#0A0D14] ring-2 ring-amber-300'
                : 'bg-white border border-[#DCDFF2] text-[#2B0942] hover:border-[#911CCB]'
            "
            @click="triggerDuckToggle"
          >
            <PhMicrophoneStage :size="16" weight="fill" />
            {{ sound.isDucking.value ? 'MC Bicara Aktif (BGM Turun)' : 'MC Bicara (Turunkan BGM)' }}
          </button>
          <input
            type="range"
            min="0.05"
            max="0.55"
            step="0.01"
            :value="sound.duckLevel.value"
            class="w-full accent-[#661190]"
            @input="onDuckLevelInput(Number(($event.target as HTMLInputElement).value))"
          />
        </div>

        <!-- Master Volume & Live VU Meter -->
        <div class="lg:col-span-4 p-3 rounded-2xl bg-[#F4F2FA] border border-[#DCDFF2] space-y-2.5">
          <div class="flex items-center justify-between gap-2">
            <span class="text-xs font-extrabold text-[#2B0942] flex items-center gap-1.5">
              <PhWaveform :size="15" weight="duotone" class="text-[#911CCB]" />
              Master Volume
            </span>
            <div class="flex items-center gap-2">
              <span class="text-xs font-extrabold tabular-nums text-[#661190]">
                {{ sound.isMuted.value ? 'MUTE' : `${Math.round(sound.masterVolume.value * 100)}%` }}
              </span>
              <button
                type="button"
                class="p-1.5 rounded-lg border border-[#DCDFF2] bg-white text-[#661190]"
                :title="sound.isMuted.value ? 'Unmute' : 'Mute'"
                @click="triggerMuteToggle"
              >
                <PhSpeakerSlash v-if="sound.isMuted.value" :size="15" weight="bold" class="text-rose-500" />
                <PhSpeakerHigh v-else :size="15" weight="bold" />
              </button>
            </div>
          </div>

          <input
            type="range"
            min="0"
            max="1.2"
            step="0.02"
            :value="sound.masterVolume.value"
            class="w-full accent-[#661190]"
            @input="onMasterVolInput(Number(($event.target as HTMLInputElement).value))"
          />

          <!-- Live VU Level Meter -->
          <div class="space-y-1">
            <div class="flex items-center justify-between text-[10px] font-bold text-[#6B5B7B]">
              <span>VU Level</span>
              <span class="tabular-nums">{{ sound.vuLevel.value }}%</span>
            </div>
            <div class="h-2.5 w-full rounded-full bg-black/25 overflow-hidden p-0.5 flex gap-0.5">
              <div
                v-for="seg in 20"
                :key="seg"
                class="flex-1 rounded-xs transition-opacity duration-75"
                :class="
                  seg <= 13
                    ? 'bg-emerald-400'
                    : seg <= 17
                      ? 'bg-amber-400'
                      : 'bg-rose-500'
                "
                :style="{ opacity: sound.vuLevel.value >= seg * 5 ? 1 : 0.14 }"
              ></div>
            </div>
          </div>
        </div>

        <!-- 3-Band Ballroom EQ + Auto-Cue Toggles -->
        <div class="lg:col-span-4 p-3 rounded-2xl bg-[#F4F2FA] border border-[#DCDFF2] space-y-2">
          <div class="flex items-center justify-between">
            <span class="text-xs font-extrabold text-[#2B0942] flex items-center gap-1.5">
              <PhEqualizer :size="15" weight="duotone" class="text-[#911CCB]" />
              EQ Ballroom
            </span>
            <button
              type="button"
              class="text-[10px] font-bold text-[#661190] hover:underline flex items-center gap-1"
              @click="triggerResetEq"
            >
              <PhArrowsClockwise :size="11" weight="bold" /> Reset
            </button>
          </div>
          <div class="grid grid-cols-3 gap-2 text-[10px] font-bold">
            <div>
              <div class="flex justify-between text-[#6B5B7B]">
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
              <div class="flex justify-between text-[#6B5B7B]">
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
              <div class="flex justify-between text-[#6B5B7B]">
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

          <div class="pt-1.5 border-t border-[#DCDFF2]/70 flex flex-wrap items-center gap-3 text-[11px] font-semibold">
            <label class="flex items-center gap-1.5 cursor-pointer select-none">
              <input v-model="sound.autoCueTimerBell.value" type="checkbox" class="accent-[#661190]" />
              <PhBell :size="13" weight="duotone" class="text-[#911CCB]" />
              <span>Auto Bell Timer</span>
            </label>
            <label class="flex items-center gap-1.5 cursor-pointer select-none">
              <input v-model="sound.autoCueLaunching.value" type="checkbox" class="accent-[#661190]" />
              <PhLightning :size="13" weight="duotone" class="text-[#911CCB]" />
              <span>Auto SFX Launching</span>
            </label>
          </div>
        </div>
      </div>
    </div>

    <!-- =======================================================================
         2. DUAL-DECK SPLIT: ACTIVE BGM DECK (LEFT) + SFX SOUNDBOARD (RIGHT)
         ======================================================================= -->
    <div class="grid grid-cols-1 lg:grid-cols-12 gap-4">
      <!-- BGM DECK NOW PLAYING -->
      <div class="lg:col-span-7 bg-white rounded-2xl border border-[#DCDFF2] p-4 shadow-xs space-y-3">
        <div class="flex items-center justify-between gap-2">
          <div class="flex items-center gap-2 min-w-0">
            <PhMusicNotes :size="18" weight="duotone" class="text-[#911CCB] shrink-0" />
            <div class="min-w-0">
              <div class="text-xs font-extrabold text-[#2B0942] truncate">
                {{ sound.activeBgmTrack.value?.title || 'Deck BGM Siap' }}
              </div>
              <div class="text-[11px] text-[#6B5B7B] truncate">
                {{
                  sound.activeBgmTrack.value
                    ? `${sound.activeBgmTrack.value.category} · Trim ${formatAudioTime(sound.bgmClipStart.value)}–${formatAudioTime(sound.bgmClipEnd.value)}`
                    : 'Pilih lagu BGM dari perpustakaan di bawah untuk memutar'
                }}
              </div>
            </div>
          </div>
          <span
            class="px-2.5 py-0.5 rounded-full text-[10px] font-extrabold uppercase shrink-0"
            :class="
              sound.bgmPlaying.value
                ? 'bg-emerald-50 text-emerald-700 border border-emerald-200'
                : 'bg-[#F4F2FA] text-[#6B5B7B]'
            "
          >
            {{ sound.bgmLoading.value ? 'Memuat...' : sound.bgmPlaying.value ? 'Diputar' : sound.bgmPaused.value ? 'Jeda' : 'Berhenti' }}
          </span>
        </div>

        <!-- Interactive Seek & Trim Window Bar -->
        <div class="space-y-1.5">
          <div
            class="relative h-6 rounded-xl bg-[#F4F2FA] border border-[#DCDFF2] overflow-hidden cursor-pointer"
            @click="triggerSeek"
          >
            <!-- Active Trim Window Highlight -->
            <div
              v-if="sound.bgmDurationSec.value > 0"
              class="absolute inset-y-0 bg-[#911CCB]/20 border-x-2 border-[#911CCB]/70"
              :style="{ left: `${trimStartPct}%`, width: `${trimWidthPct}%` }"
            ></div>
            <!-- Live Playhead Fill -->
            <div
              class="absolute inset-y-0 left-0 elok-purple-grad opacity-75 transition-all duration-100"
              :style="{ width: `${progressPct}%` }"
            ></div>
          </div>
          <div class="flex items-center justify-between text-[11px] font-bold tabular-nums text-[#6B5B7B]">
            <span>{{ formatAudioTime(sound.bgmCurrentSec.value) }}</span>
            <span>Total {{ formatAudioTime(sound.bgmDurationSec.value) }}</span>
          </div>
        </div>

        <!-- Transport & Live Adjusters -->
        <div class="flex flex-wrap items-center justify-between gap-2 pt-1">
          <div class="flex items-center gap-2">
            <button
              type="button"
              :disabled="!sound.activeBgmTrack.value && bgmTracks.length === 0"
              class="px-4 py-2 rounded-xl elok-purple-grad text-white text-xs font-extrabold flex items-center gap-1.5 shadow-xs disabled:opacity-50"
              @click="triggerToggleBgm"
            >
              <PhPause v-if="sound.bgmPlaying.value" :size="15" weight="fill" />
              <PhPlay v-else :size="15" weight="fill" />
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
              Fade Out
            </button>
          </div>

          <div class="flex flex-wrap items-center gap-3 text-[11px] font-bold text-[#6B5B7B]">
            <label class="flex items-center gap-1.5">
              <span>Crossfade</span>
              <select
                v-model.number="sound.crossfadeSec.value"
                class="px-2 py-1 rounded-lg border border-[#DCDFF2] bg-white text-xs font-bold"
              >
                <option :value="0">0 dtk</option>
                <option :value="1">1 dtk</option>
                <option :value="2">2 dtk</option>
                <option :value="3">3 dtk</option>
                <option :value="5">5 dtk</option>
              </select>
            </label>
            <label class="flex items-center gap-1.5">
              <span>Tempo</span>
              <select
                :value="sound.bgmRate.value"
                class="px-2 py-1 rounded-lg border border-[#DCDFF2] bg-white text-xs font-bold"
                @change="sound.setLiveBgmRate(Number(($event.target as HTMLSelectElement).value))"
              >
                <option :value="0.85">0.85x</option>
                <option :value="0.95">0.95x</option>
                <option :value="1.0">1.0x</option>
                <option :value="1.05">1.05x</option>
                <option :value="1.15">1.15x</option>
              </select>
            </label>
          </div>
        </div>
      </div>

      <!-- SFX INSTANT SOUNDBOARD PADS -->
      <div class="lg:col-span-5 bg-white rounded-2xl border border-[#DCDFF2] p-4 shadow-xs space-y-3">
        <div class="flex items-center justify-between">
          <h3 class="text-xs font-extrabold text-[#2B0942] flex items-center gap-1.5">
            <PhLightning :size="16" weight="duotone" class="text-[#911CCB]" />
            Soundboard SFX Instan
          </h3>
          <span class="text-[10px] font-bold text-[#6B5B7B]">Bisa menimpa BGM</span>
        </div>

        <div class="grid grid-cols-2 sm:grid-cols-3 gap-2">
          <button
            v-for="preset in SYNTH_SFX_PRESETS"
            :key="preset.key"
            type="button"
            class="p-2.5 rounded-xl bg-[#F4F2FA] hover:bg-[#F3E8FF] border border-[#DCDFF2] hover:border-[#911CCB] text-left transition-all active:scale-95"
            @click="triggerSynthSfx(preset.key)"
          >
            <div class="flex items-center justify-between gap-1">
              <span class="text-xs font-extrabold text-[#2B0942] truncate">{{ preset.label }}</span>
              <span class="px-1.5 py-0.5 rounded bg-white border border-[#DCDFF2] text-[9px] font-black text-[#661190]">
                {{ preset.hotkey }}
              </span>
            </div>
            <div class="text-[10px] text-[#6B5B7B] truncate mt-0.5">{{ preset.sub }}</div>
          </button>

          <!-- Custom Uploaded SFX Pads -->
          <button
            v-for="sf in sfxTracks"
            :key="sf.id"
            type="button"
            class="p-2.5 rounded-xl bg-amber-50 border border-amber-200 hover:border-[#911CCB] text-left transition-all active:scale-95"
            @click="triggerPlaySfx(sf)"
          >
            <div class="flex items-center justify-between gap-1">
              <span class="text-xs font-extrabold text-[#2B0942] truncate">{{ sf.title }}</span>
              <span
                v-if="sf.hotkey"
                class="px-1.5 py-0.5 rounded bg-white border border-[#DCDFF2] text-[9px] font-black text-[#661190]"
              >
                {{ sf.hotkey }}
              </span>
            </div>
            <div class="text-[10px] text-[#6B5B7B] truncate mt-0.5">
              Custom · {{ formatAudioTime(sf.trim_end_sec || sf.duration_sec) }}
            </div>
          </button>
        </div>
      </div>
    </div>

    <!-- =======================================================================
         3. AUDIO LIBRARY: UPLOAD, TRACK LIST & TRIM/FADE/VOLUME EDITOR
         ======================================================================= -->
    <div class="bg-white rounded-2xl border border-[#DCDFF2] p-4 shadow-xs space-y-4">
      <div class="flex flex-wrap items-center justify-between gap-3">
        <div class="flex items-center gap-2">
          <PhFaders :size="18" weight="duotone" class="text-[#911CCB]" />
          <h3 class="text-sm font-extrabold text-[#2B0942]">
            Daftar Audio ({{ adminStore.audioTracks.length }})
          </h3>
          <div class="inline-flex rounded-xl bg-[#F4F2FA] border border-[#DCDFF2] p-0.5 text-[11px] font-bold">
            <button
              v-for="f in (['ALL', 'BGM', 'SFX'] as const)"
              :key="f"
              type="button"
              class="px-2.5 py-1 rounded-lg"
              :class="listFilter === f ? 'elok-purple-grad text-white' : 'text-[#6B5B7B]'"
              @click="listFilter = f"
            >
              {{ f === 'ALL' ? 'Semua' : f }}
            </button>
          </div>
        </div>

        <!-- Upload Controls -->
        <div class="flex flex-wrap items-center gap-2">
          <select
            v-model="uploadChannel"
            class="px-2.5 py-2 rounded-xl border border-[#DCDFF2] bg-white text-xs font-bold"
          >
            <option value="BGM">Jalur BGM</option>
            <option value="SFX">Jalur SFX</option>
          </select>
          <select
            v-model="uploadCategory"
            class="px-2.5 py-2 rounded-xl border border-[#DCDFF2] bg-white text-xs font-bold"
          >
            <option v-for="cat in CATEGORIES" :key="cat" :value="cat">{{ cat }}</option>
          </select>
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
            class="px-3.5 py-2 rounded-xl elok-purple-grad text-white text-xs font-extrabold flex items-center gap-1.5 shadow-xs disabled:opacity-60"
            @click="fileInputRef?.click()"
          >
            <PhCloudArrowUp :size="16" weight="bold" />
            {{ uploading ? 'Mengunggah...' : 'Upload Audio' }}
          </button>
        </div>
      </div>

      <!-- Empty State -->
      <div
        v-if="filteredTracks.length === 0"
        class="p-6 rounded-2xl bg-[#F4F2FA] border border-dashed border-[#DCDFF2] text-center space-y-1.5"
      >
        <PhMusicNotes :size="26" weight="duotone" class="mx-auto text-[#911CCB]" />
        <div class="text-xs font-extrabold text-[#2B0942]">Belum ada file audio diunggah</div>
        <p class="text-[11px] text-[#6B5B7B]">
          Unggah file .MP3, .WAV, .OGG, atau .M4A (maks. 35 MB) untuk BGM atau SFX khusus acara.
        </p>
      </div>

      <!-- Track Cards -->
      <div v-else class="grid grid-cols-1 md:grid-cols-2 gap-2.5">
        <div
          v-for="tr in filteredTracks"
          :key="tr.id"
          class="p-3 rounded-2xl border transition-all flex items-center justify-between gap-3"
          :class="
            sound.activeBgmTrack.value?.id === tr.id && sound.bgmPlaying.value
              ? 'bg-[#F3E8FF] border-[#911CCB]'
              : 'bg-[#F4F2FA] border-[#DCDFF2]'
          "
        >
          <div class="flex items-center gap-2.5 min-w-0">
            <button
              type="button"
              class="w-9 h-9 rounded-xl elok-purple-grad text-white flex items-center justify-center shrink-0 shadow-xs active:scale-95"
              @click="tr.channel === 'SFX' ? triggerPlaySfx(tr) : triggerPlayBgm(tr)"
            >
              <PhPlay :size="16" weight="fill" />
            </button>
            <div class="min-w-0">
              <div class="flex items-center gap-1.5">
                <span class="text-xs font-extrabold text-[#2B0942] truncate">{{ tr.title }}</span>
                <span class="px-1.5 py-0.5 rounded bg-white border border-[#DCDFF2] text-[9px] font-black text-[#661190] shrink-0">
                  {{ tr.channel }}
                </span>
                <PhRepeat v-if="tr.loop_enabled" :size="12" weight="bold" class="text-[#911CCB] shrink-0" />
              </div>
              <div class="text-[11px] text-[#6B5B7B] truncate">
                {{ tr.category }} · Vol {{ Math.round(tr.default_vol * 100) }}% ·
                {{ formatAudioTime(tr.trim_start_sec) }}–{{ formatAudioTime(tr.trim_end_sec || tr.duration_sec) }} ·
                Fade {{ tr.fade_in_sec }}s/{{ tr.fade_out_sec }}s
              </div>
            </div>
          </div>

          <div class="flex items-center gap-1 shrink-0">
            <button
              type="button"
              title="Atur Volume, Durasi & Fade"
              class="p-2 rounded-xl bg-white border border-[#DCDFF2] text-[#661190] hover:border-[#911CCB]"
              @click="openEdit(tr)"
            >
              <PhPencilSimple :size="14" weight="bold" />
            </button>
            <button
              type="button"
              title="Hapus"
              class="p-2 rounded-xl bg-white border border-[#DCDFF2] text-rose-600 hover:bg-rose-50"
              @click="removeTrack(tr)"
            >
              <PhTrash :size="14" weight="bold" />
            </button>
          </div>
        </div>
      </div>

      <!-- Inline Track Editor Panel (Volume, Trim Start/End, Fade In/Out, Speed, Loop, Hotkey) -->
      <div
        v-if="editingTrack"
        class="p-4 rounded-2xl bg-[#F4F2FA] border-2 border-[#911CCB]/50 space-y-3"
      >
        <div class="flex items-center justify-between">
          <div class="text-xs font-extrabold text-[#2B0942] flex items-center gap-1.5">
            <PhSlidersHorizontal :size="15" weight="duotone" class="text-[#911CCB]" />
            Atur Track: {{ editingTrack.title }}
          </div>
          <button
            type="button"
            class="p-1.5 rounded-lg bg-white border border-[#DCDFF2] text-[#6B5B7B]"
            @click="editingTrack = null"
          >
            <PhX :size="14" weight="bold" />
          </button>
        </div>

        <div class="grid grid-cols-1 sm:grid-cols-3 gap-3 text-xs">
          <label class="space-y-1">
            <span class="font-bold text-[#6B5B7B]">Judul Audio</span>
            <input
              v-model="editingTrack.title"
              type="text"
              class="w-full px-3 py-2 rounded-xl border border-[#DCDFF2] bg-white font-semibold"
            />
          </label>
          <label class="space-y-1">
            <span class="font-bold text-[#6B5B7B]">Jalur</span>
            <select
              v-model="editingTrack.channel"
              class="w-full px-3 py-2 rounded-xl border border-[#DCDFF2] bg-white font-semibold"
            >
              <option value="BGM">BGM (Musik Latar)</option>
              <option value="SFX">SFX (Efek Instan)</option>
            </select>
          </label>
          <label class="space-y-1">
            <span class="font-bold text-[#6B5B7B]">Kategori</span>
            <select
              v-model="editingTrack.category"
              class="w-full px-3 py-2 rounded-xl border border-[#DCDFF2] bg-white font-semibold"
            >
              <option v-for="cat in CATEGORIES" :key="cat" :value="cat">{{ cat }}</option>
            </select>
          </label>
        </div>

        <div class="grid grid-cols-2 sm:grid-cols-5 gap-3 text-xs">
          <label class="space-y-1">
            <span class="font-bold text-[#6B5B7B]">Volume ({{ Math.round(editingTrack.default_vol * 100) }}%)</span>
            <input
              v-model.number="editingTrack.default_vol"
              type="range"
              min="0"
              max="1.5"
              step="0.05"
              class="w-full accent-[#661190] mt-2"
            />
          </label>
          <label class="space-y-1">
            <span class="font-bold text-[#6B5B7B]">Mulai (detik)</span>
            <input
              v-model.number="editingTrack.trim_start_sec"
              type="number"
              min="0"
              step="0.5"
              class="w-full px-2.5 py-1.5 rounded-xl border border-[#DCDFF2] bg-white font-semibold"
            />
          </label>
          <label class="space-y-1">
            <span class="font-bold text-[#6B5B7B]">Selesai (0=akhir)</span>
            <input
              v-model.number="editingTrack.trim_end_sec"
              type="number"
              min="0"
              step="0.5"
              class="w-full px-2.5 py-1.5 rounded-xl border border-[#DCDFF2] bg-white font-semibold"
            />
          </label>
          <label class="space-y-1">
            <span class="font-bold text-[#6B5B7B]">Fade In (detik)</span>
            <input
              v-model.number="editingTrack.fade_in_sec"
              type="number"
              min="0"
              max="12"
              step="0.5"
              class="w-full px-2.5 py-1.5 rounded-xl border border-[#DCDFF2] bg-white font-semibold"
            />
          </label>
          <label class="space-y-1">
            <span class="font-bold text-[#6B5B7B]">Fade Out (detik)</span>
            <input
              v-model.number="editingTrack.fade_out_sec"
              type="number"
              min="0"
              max="12"
              step="0.5"
              class="w-full px-2.5 py-1.5 rounded-xl border border-[#DCDFF2] bg-white font-semibold"
            />
          </label>
        </div>

        <div class="flex flex-wrap items-center justify-between gap-3 pt-1 text-xs">
          <div class="flex flex-wrap items-center gap-4">
            <label class="flex items-center gap-1.5 font-bold cursor-pointer">
              <input v-model="editingTrack.loop_enabled" type="checkbox" class="accent-[#661190]" />
              <span>Loop Otomatis</span>
            </label>
            <label class="flex items-center gap-1.5 font-bold">
              <span class="text-[#6B5B7B]">Tempo</span>
              <input
                v-model.number="editingTrack.playback_rate"
                type="number"
                min="0.5"
                max="1.5"
                step="0.05"
                class="w-20 px-2 py-1 rounded-lg border border-[#DCDFF2] bg-white"
              />
            </label>
            <label v-if="editingTrack.channel === 'SFX'" class="flex items-center gap-1.5 font-bold">
              <span class="text-[#6B5B7B]">Hotkey (1–9)</span>
              <input
                v-model="editingTrack.hotkey"
                type="text"
                maxlength="1"
                placeholder="-"
                class="w-12 px-2 py-1 rounded-lg border border-[#DCDFF2] bg-white text-center"
              />
            </label>
          </div>

          <div class="flex items-center gap-2">
            <button
              type="button"
              class="px-3 py-1.5 rounded-xl bg-white border border-[#DCDFF2] font-bold text-[#661190]"
              @click="editingTrack.channel === 'SFX' ? triggerPlaySfx(editingTrack) : triggerPlayBgm(editingTrack)"
            >
              Tes Putar
            </button>
            <button
              type="button"
              :disabled="savingEdit"
              class="px-4 py-1.5 rounded-xl elok-purple-grad text-white font-extrabold shadow-xs disabled:opacity-60"
              @click="saveEdit"
            >
              {{ savingEdit ? 'Menyimpan...' : 'Simpan Pengaturan' }}
            </button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>
