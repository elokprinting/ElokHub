import { ref } from 'vue'
import type { AudioCuePayload, AudioTrack, SynthSfxKey } from '../types/elok'

export interface SynthPresetMeta {
  key: SynthSfxKey
  label: string
  sub: string
  hotkey: string
}

export const SYNTH_SFX_PRESETS: SynthPresetMeta[] = []

export const OFFICIAL_ELOK_TRACKS: AudioTrack[] = [
  {
    id: -1,
    title: 'ELOK ANTHEM - SAMBUTAN',
    channel: 'BGM',
    category: 'Registrasi',
    file_url: '/audio/elok-anthem-sambutan.mp3',
    original_name: 'ELOK ANTHEM - SAMBUTAN.mp3',
    mime_type: 'audio/mpeg',
    file_size: 4980985,
    duration_sec: 213,
    trim_start_sec: 0,
    trim_end_sec: 213,
    default_vol: 0.85,
    fade_in_sec: 1.5,
    fade_out_sec: 2.0,
    loop_enabled: true,
    playback_rate: 1.0,
    hotkey: '1',
  },
  {
    id: -2,
    title: 'ELOK ANTHEM - DINE & COFFEE BREAK',
    channel: 'BGM',
    category: 'Coffee Break',
    file_url: '/audio/elok-anthem-dine-coffee-break.mp3',
    original_name: 'ELOK ANTHEM - DINE & COFFEE BREAK.mp3',
    mime_type: 'audio/mpeg',
    file_size: 4586624,
    duration_sec: 196,
    trim_start_sec: 0,
    trim_end_sec: 196,
    default_vol: 0.85,
    fade_in_sec: 1.5,
    fade_out_sec: 2.0,
    loop_enabled: true,
    playback_rate: 1.0,
    hotkey: '2',
  },
  {
    id: -3,
    title: 'ELOK ANTHEM - ICE BREAK, ENJOY, FOTO BARENG',
    channel: 'BGM',
    category: 'Latar',
    file_url: '/audio/elok-anthem-ice-break-foto.mp3',
    original_name: 'ELOK ANTHEM - ICE BREAK, ENJOY, FOTO BARENG.mp3',
    mime_type: 'audio/mpeg',
    file_size: 5281367,
    duration_sec: 221,
    trim_start_sec: 0,
    trim_end_sec: 221,
    default_vol: 0.85,
    fade_in_sec: 1.5,
    fade_out_sec: 2.0,
    loop_enabled: true,
    playback_rate: 1.0,
    hotkey: '3',
  },
  {
    id: -4,
    title: 'ELOK ANTHEM - AWARDING',
    channel: 'BGM',
    category: 'Awarding',
    file_url: '/audio/elok-anthem-awarding.mp3',
    original_name: 'ELOK ANTHEM - AWARDING.mp3',
    mime_type: 'audio/mpeg',
    file_size: 4728104,
    duration_sec: 207,
    trim_start_sec: 0,
    trim_end_sec: 207,
    default_vol: 0.85,
    fade_in_sec: 1.5,
    fade_out_sec: 2.0,
    loop_enabled: true,
    playback_rate: 1.0,
    hotkey: '4',
  },
  {
    id: -5,
    title: 'Elok dan Indonesia',
    channel: 'BGM',
    category: 'Launching',
    file_url: '/audio/elok-dan-indonesia.mp3',
    original_name: 'Elok dan Indonesia.mp3',
    mime_type: 'audio/mpeg',
    file_size: 2341868,
    duration_sec: 150,
    trim_start_sec: 0,
    trim_end_sec: 150,
    default_vol: 0.9,
    fade_in_sec: 0.5,
    fade_out_sec: 1.5,
    loop_enabled: false,
    playback_rate: 1.0,
    hotkey: '5',
  },
  {
    id: -6,
    title: 'Elok untuk Indonesia',
    channel: 'BGM',
    category: 'Launching',
    file_url: '/audio/elok-untuk-indonesia.mp3',
    original_name: 'Elok untuk Indonesia.mp3',
    mime_type: 'audio/mpeg',
    file_size: 2992748,
    duration_sec: 191,
    trim_start_sec: 0,
    trim_end_sec: 191,
    default_vol: 0.9,
    fade_in_sec: 0.5,
    fade_out_sec: 1.5,
    loop_enabled: false,
    playback_rate: 1.0,
    hotkey: '6',
  },
  {
    id: -7,
    title: 'Pengingat 5 Menit',
    channel: 'SFX',
    category: 'Pengingat Waktu',
    file_url: '/audio/pengingat-5-menit.mp3',
    original_name: 'Pengingat 5 Menit.mp3',
    mime_type: 'audio/mpeg',
    file_size: 75903,
    duration_sec: 3.1,
    trim_start_sec: 0,
    trim_end_sec: 3.1,
    default_vol: 1.0,
    fade_in_sec: 0,
    fade_out_sec: 0.2,
    loop_enabled: false,
    playback_rate: 1.0,
    hotkey: '7',
  },
  {
    id: -8,
    title: 'Pengingat 3 Menit',
    channel: 'SFX',
    category: 'Pengingat Waktu',
    file_url: '/audio/pengingat-3-menit.mp3',
    original_name: 'Pengingat 3 Menit.mp3',
    mime_type: 'audio/mpeg',
    file_size: 82800,
    duration_sec: 3.39,
    trim_start_sec: 0,
    trim_end_sec: 3.39,
    default_vol: 1.0,
    fade_in_sec: 0,
    fade_out_sec: 0.2,
    loop_enabled: false,
    playback_rate: 1.0,
    hotkey: '8',
  },
  {
    id: -9,
    title: 'Pengingat 1 Menit',
    channel: 'SFX',
    category: 'Pengingat Waktu',
    file_url: '/audio/pengingat-1-menit.mp3',
    original_name: 'Pengingat 1 Menit.mp3',
    mime_type: 'audio/mpeg',
    file_size: 78411,
    duration_sec: 3.19,
    trim_start_sec: 0,
    trim_end_sec: 3.19,
    default_vol: 1.0,
    fade_in_sec: 0,
    fade_out_sec: 0.2,
    loop_enabled: false,
    playback_rate: 1.0,
    hotkey: '9',
  },
]

// Singleton Web Audio Studio Engine (persists across Operator Studio tab switches!)
let audioCtx: AudioContext | null = null
let masterGain: GainNode | null = null
let duckGain: GainNode | null = null
let eqLow: BiquadFilterNode | null = null
let eqMid: BiquadFilterNode | null = null
let eqHigh: BiquadFilterNode | null = null
let limiter: DynamicsCompressorNode | null = null
let analyser: AnalyserNode | null = null
let meterData: Uint8Array<ArrayBuffer> | null = null

const bufferCache = new Map<string, AudioBuffer>()

interface ActiveDeck {
  track: AudioTrack
  source: AudioBufferSourceNode
  gain: GainNode
  startedCtxTime: number
  startOffsetSec: number
  clipStart: number
  clipEnd: number
  rate: number
  fadeOutTimer: number | null
}

let currentBgm: ActiveDeck | null = null
let activeSfxSources: { source: AudioBufferSourceNode; gain: GainNode }[] = []
let meterRaf = 0
let progressTimer: number | null = null

// Reactive public studio state
const audioUnlocked = ref(false)
const masterVolume = ref(0.85) // 0 .. 1.2
const isMuted = ref(false)
const isDucking = ref(false)
const duckLevel = ref(0.18) // 0.05 .. 0.6
const crossfadeSec = ref(2.0)

const eqBass = ref(0) // -12 .. +12 dB
const eqMidVal = ref(0)
const eqTreble = ref(0)

const vuLevel = ref(0) // 0 .. 100
const bgmPlaying = ref(false)
const bgmPaused = ref(false)
const bgmLoading = ref(false)
const activeBgmTrack = ref<AudioTrack | null>(null)
const bgmCurrentSec = ref(0)
const bgmDurationSec = ref(0)
const bgmClipStart = ref(0)
const bgmClipEnd = ref(0)
const bgmRate = ref(1.0)
const bgmLoop = ref(true)

// Operator output & auto-cue preferences
const outputTarget = ref<'operator' | 'stage' | 'both'>('operator')
const autoCueTimerBell = ref(false)
const autoCueLaunching = ref(false)

function ensureContext(): AudioContext | null {
  if (typeof window === 'undefined') return null
  if (!audioCtx) {
    const AudioCtor = window.AudioContext || (window as any).webkitAudioContext
    if (!AudioCtor) return null
    audioCtx = new AudioCtor()

    duckGain = audioCtx.createGain()
    duckGain.gain.value = isDucking.value ? duckLevel.value : 1.0

    eqLow = audioCtx.createBiquadFilter()
    eqLow.type = 'lowshelf'
    eqLow.frequency.value = 120
    eqLow.gain.value = eqBass.value

    eqMid = audioCtx.createBiquadFilter()
    eqMid.type = 'peaking'
    eqMid.frequency.value = 1000
    eqMid.Q.value = 1.0
    eqMid.gain.value = eqMidVal.value

    eqHigh = audioCtx.createBiquadFilter()
    eqHigh.type = 'highshelf'
    eqHigh.frequency.value = 6000
    eqHigh.gain.value = eqTreble.value

    limiter = audioCtx.createDynamicsCompressor()
    limiter.threshold.value = -3
    limiter.knee.value = 12
    limiter.ratio.value = 8
    limiter.attack.value = 0.005
    limiter.release.value = 0.15

    masterGain = audioCtx.createGain()
    masterGain.gain.value = isMuted.value ? 0 : masterVolume.value

    analyser = audioCtx.createAnalyser()
    analyser.fftSize = 256
    meterData = new Uint8Array(new ArrayBuffer(analyser.frequencyBinCount))

    // Signal chain: duckGain -> eqLow -> eqMid -> eqHigh -> limiter -> masterGain -> analyser -> speakers
    duckGain.connect(eqLow)
    eqLow.connect(eqMid)
    eqMid.connect(eqHigh)
    eqHigh.connect(limiter)
    limiter.connect(masterGain)
    masterGain.connect(analyser)
    analyser.connect(audioCtx.destination)

    startMeterLoop()
  }
  if (audioCtx.state === 'suspended') {
    audioCtx.resume().catch(() => {})
  }
  audioUnlocked.value = audioCtx.state === 'running'
  return audioCtx
}

async function unlockAudio(): Promise<boolean> {
  const ctx = ensureContext()
  if (!ctx) return false
  try {
    if (ctx.state === 'suspended') {
      await ctx.resume()
    }
    audioUnlocked.value = (ctx.state as AudioContextState) === 'running'
    return audioUnlocked.value
  } catch {
    return false
  }
}

function startMeterLoop() {
  if (meterRaf) return
  const tick = () => {
    meterRaf = requestAnimationFrame(tick)
    if (!analyser || !meterData || !audioCtx || audioCtx.state !== 'running') {
      if (vuLevel.value > 0) vuLevel.value = Math.max(0, vuLevel.value - 6)
      return
    }
    analyser.getByteTimeDomainData(meterData)
    let sumSq = 0
    for (let i = 0; i < meterData.length; i++) {
      const norm = (meterData[i] - 128) / 128
      sumSq += norm * norm
    }
    const rms = Math.sqrt(sumSq / meterData.length)
    const pct = Math.min(100, Math.round(rms * 240))
    vuLevel.value = pct > vuLevel.value ? pct : Math.max(0, Math.round(vuLevel.value * 0.86 + pct * 0.14))
  }
  meterRaf = requestAnimationFrame(tick)
}

function startProgressTicker() {
  if (progressTimer !== null) return
  progressTimer = window.setInterval(() => {
    if (!currentBgm || !audioCtx || !bgmPlaying.value) return
    const elapsed = (audioCtx.currentTime - currentBgm.startedCtxTime) * currentBgm.rate
    const span = Math.max(0.1, currentBgm.clipEnd - currentBgm.clipStart)
    if (currentBgm.track.loop_enabled) {
      const pos = ((currentBgm.startOffsetSec - currentBgm.clipStart + elapsed) % span + span) % span
      bgmCurrentSec.value = currentBgm.clipStart + pos
    } else {
      bgmCurrentSec.value = Math.min(currentBgm.clipEnd, currentBgm.startOffsetSec + elapsed)
    }
  }, 100)
}

async function loadAudioBuffer(url: string): Promise<AudioBuffer> {
  const cached = bufferCache.get(url)
  if (cached) return cached
  const ctx = ensureContext()
  if (!ctx) throw new Error('Browser tidak mendukung Web Audio API')
  const res = await fetch(url)
  if (!res.ok) throw new Error('Gagal mengunduh file audio')
  const arr = await res.arrayBuffer()
  const decoded = await ctx.decodeAudioData(arr)
  bufferCache.set(url, decoded)
  return decoded
}

function clearDeckFadeTimer(deck: ActiveDeck | null) {
  if (deck?.fadeOutTimer !== null && deck?.fadeOutTimer !== undefined) {
    clearTimeout(deck.fadeOutTimer)
    deck.fadeOutTimer = null
  }
}

function fadeOutAndStopDeck(deck: ActiveDeck, fadeSec: number) {
  clearDeckFadeTimer(deck)
  if (!audioCtx) return
  const now = audioCtx.currentTime
  const f = Math.max(0.05, fadeSec)
  try {
    deck.gain.gain.cancelScheduledValues(now)
    deck.gain.gain.setValueAtTime(Math.max(0.0001, deck.gain.gain.value), now)
    deck.gain.gain.linearRampToValueAtTime(0.0001, now + f)
    deck.source.stop(now + f + 0.05)
  } catch {
    // ignore already stopped source
  }
}

async function playBgm(
  track: AudioTrack,
  opts?: { seekSec?: number; overrideFadeIn?: number; crossfadeOverride?: number }
) {
  const ctx = ensureContext()
  if (!ctx || !duckGain) return
  if (ctx.state === 'suspended') {
    try {
      await ctx.resume()
      audioUnlocked.value = (ctx.state as AudioContextState) === 'running'
    } catch {
      // continue
    }
  }

  bgmLoading.value = true
  try {
    const buf = await loadAudioBuffer(track.file_url)
    const totalDur = buf.duration || track.duration_sec || 0
    const clipStart = Math.max(0, Math.min(track.trim_start_sec || 0, Math.max(0, totalDur - 0.2)))
    const rawEnd = track.trim_end_sec && track.trim_end_sec > clipStart ? track.trim_end_sec : totalDur
    const clipEnd = Math.max(clipStart + 0.2, Math.min(rawEnd, totalDur))
    const offset =
      opts?.seekSec !== undefined
        ? Math.max(clipStart, Math.min(opts.seekSec, clipEnd - 0.1))
        : clipStart

    const prevDeck = currentBgm
    if (prevDeck) {
      const cf =
        opts?.crossfadeOverride !== undefined
          ? opts.crossfadeOverride
          : prevDeck.track.id === track.id
            ? 0.08
            : Math.max(0.1, crossfadeSec.value)
      fadeOutAndStopDeck(prevDeck, cf)
      currentBgm = null
    }

    const src = ctx.createBufferSource()
    src.buffer = buf
    const rate = Math.max(0.5, Math.min(1.5, track.playback_rate || 1.0))
    src.playbackRate.value = rate

    const gNode = ctx.createGain()
    const targetVol = Math.max(0, Math.min(1.5, track.default_vol ?? 0.85))
    const fadeIn =
      opts?.overrideFadeIn !== undefined
        ? opts.overrideFadeIn
        : prevDeck && prevDeck.track.id !== track.id
          ? Math.max(track.fade_in_sec || 0, crossfadeSec.value)
          : track.fade_in_sec || 0

    const now = ctx.currentTime
    if (fadeIn > 0.05) {
      gNode.gain.setValueAtTime(0.0001, now)
      gNode.gain.linearRampToValueAtTime(targetVol, now + fadeIn)
    } else {
      gNode.gain.setValueAtTime(targetVol, now)
    }

    src.connect(gNode)
    gNode.connect(duckGain)

    const shouldLoop = Boolean(track.loop_enabled)
    let fadeOutTimer: number | null = null
    if (shouldLoop) {
      src.loop = true
      src.loopStart = clipStart
      src.loopEnd = clipEnd
      src.start(now, offset)
    } else {
      const remainingSourceSec = Math.max(0.05, clipEnd - offset)
      const remainingWallSec = remainingSourceSec / rate
      const fadeOut = Math.min(track.fade_out_sec || 0, remainingWallSec * 0.45)
      if (fadeOut > 0.05) {
        const fadeStartWall = Math.max(0, remainingWallSec - fadeOut)
        gNode.gain.setValueAtTime(targetVol, now + fadeStartWall)
        gNode.gain.linearRampToValueAtTime(0.0001, now + remainingWallSec)
      }
      src.start(now, offset, remainingSourceSec)
      fadeOutTimer = window.setTimeout(() => {
        if (currentBgm?.source === src) {
          currentBgm = null
          bgmPlaying.value = false
          bgmPaused.value = false
          bgmCurrentSec.value = clipStart
        }
      }, remainingWallSec * 1000 + 80)
    }

    const deck: ActiveDeck = {
      track: { ...track },
      source: src,
      gain: gNode,
      startedCtxTime: now,
      startOffsetSec: offset,
      clipStart,
      clipEnd,
      rate,
      fadeOutTimer,
    }
    currentBgm = deck

    src.onended = () => {
      if (currentBgm?.source === src) {
        clearDeckFadeTimer(deck)
        currentBgm = null
        bgmPlaying.value = false
        bgmPaused.value = false
      }
    }

    activeBgmTrack.value = { ...track }
    bgmDurationSec.value = totalDur
    bgmClipStart.value = clipStart
    bgmClipEnd.value = clipEnd
    bgmCurrentSec.value = offset
    bgmRate.value = rate
    bgmLoop.value = shouldLoop
    bgmPlaying.value = true
    bgmPaused.value = false
    startProgressTicker()
  } finally {
    bgmLoading.value = false
  }
}

function pauseBgm() {
  if (!currentBgm) return
  const savedPos = bgmCurrentSec.value
  const deck = currentBgm
  currentBgm = null
  fadeOutAndStopDeck(deck, 0.25)
  bgmPlaying.value = false
  bgmPaused.value = true
  bgmCurrentSec.value = savedPos
}

async function resumeBgm() {
  if (!activeBgmTrack.value) return
  await playBgm(activeBgmTrack.value, { seekSec: bgmCurrentSec.value, overrideFadeIn: 0.4 })
}

function stopBgm(fadeSec = 0.25) {
  if (currentBgm) {
    const deck = currentBgm
    currentBgm = null
    fadeOutAndStopDeck(deck, fadeSec)
  }
  bgmPlaying.value = false
  bgmPaused.value = false
  bgmCurrentSec.value = bgmClipStart.value
}

async function seekBgm(targetSec: number) {
  if (!activeBgmTrack.value) return
  const clamped = Math.max(bgmClipStart.value, Math.min(targetSec, bgmClipEnd.value - 0.1))
  bgmCurrentSec.value = clamped
  if (bgmPlaying.value) {
    await playBgm(activeBgmTrack.value, { seekSec: clamped, overrideFadeIn: 0.08, crossfadeOverride: 0.08 })
  }
}

function setLiveBgmVolume(vol: number) {
  const clamped = Math.max(0, Math.min(1.5, vol))
  if (activeBgmTrack.value) activeBgmTrack.value.default_vol = clamped
  if (currentBgm && audioCtx) {
    const now = audioCtx.currentTime
    currentBgm.gain.gain.cancelScheduledValues(now)
    currentBgm.gain.gain.setTargetAtTime(clamped, now, 0.05)
  }
}

function setLiveBgmRate(rate: number) {
  const clamped = Math.max(0.5, Math.min(1.5, rate))
  bgmRate.value = clamped
  if (activeBgmTrack.value) activeBgmTrack.value.playback_rate = clamped
  if (currentBgm && audioCtx) {
    currentBgm.source.playbackRate.setTargetAtTime(clamped, audioCtx.currentTime, 0.05)
    currentBgm.rate = clamped
  }
}

async function playSfxTrack(track: AudioTrack) {
  const ctx = ensureContext()
  if (!ctx || !eqLow) return
  if (ctx.state === 'suspended') {
    await ctx.resume().catch(() => {})
  }
  const buf = await loadAudioBuffer(track.file_url)
  const totalDur = buf.duration || track.duration_sec || 0
  const clipStart = Math.max(0, Math.min(track.trim_start_sec || 0, Math.max(0, totalDur - 0.1)))
  const rawEnd = track.trim_end_sec && track.trim_end_sec > clipStart ? track.trim_end_sec : totalDur
  const clipEnd = Math.max(clipStart + 0.1, Math.min(rawEnd, totalDur))
  const dur = Math.max(0.05, clipEnd - clipStart)

  const src = ctx.createBufferSource()
  src.buffer = buf
  const rate = Math.max(0.5, Math.min(1.5, track.playback_rate || 1.0))
  src.playbackRate.value = rate

  const g = ctx.createGain()
  const vol = Math.max(0, Math.min(1.5, track.default_vol ?? 1.0))
  const now = ctx.currentTime
  const fi = Math.min(track.fade_in_sec || 0, dur / 2)
  const fo = Math.min(track.fade_out_sec || 0, dur / 2)
  if (fi > 0.02) {
    g.gain.setValueAtTime(0.0001, now)
    g.gain.linearRampToValueAtTime(vol, now + fi)
  } else {
    g.gain.setValueAtTime(vol, now)
  }
  const wallDur = dur / rate
  if (fo > 0.02) {
    g.gain.setValueAtTime(vol, now + Math.max(0, wallDur - fo))
    g.gain.linearRampToValueAtTime(0.0001, now + wallDur)
  }

  src.connect(g)
  g.connect(eqLow)
  const entry = { source: src, gain: g }
  activeSfxSources.push(entry)
  src.onended = () => {
    activeSfxSources = activeSfxSources.filter((s) => s !== entry)
  }
  src.start(now, clipStart, dur)
}

// Built-in Synthesized Ballroom Stingers (100% offline Web Audio API — instant ready!)
function playSynthSfx(key: SynthSfxKey) {
  const ctx = ensureContext()
  if (!ctx || !eqLow) return
  if (ctx.state === 'suspended') {
    ctx.resume().catch(() => {})
  }
  const now = ctx.currentTime

  if (key === 'countdown') {
    // Crisp 3-2-1-GO broadcast beeps
    const notes = [
      { t: 0, f: 523.25, d: 0.18 },
      { t: 0.55, f: 523.25, d: 0.18 },
      { t: 1.1, f: 523.25, d: 0.18 },
      { t: 1.65, f: 1046.5, d: 0.45 },
    ]
    for (const n of notes) {
      const osc = ctx.createOscillator()
      const g = ctx.createGain()
      osc.type = 'triangle'
      osc.frequency.setValueAtTime(n.f, now + n.t)
      g.gain.setValueAtTime(0.001, now + n.t)
      g.gain.linearRampToValueAtTime(0.45, now + n.t + 0.02)
      g.gain.exponentialRampToValueAtTime(0.001, now + n.t + n.d)
      osc.connect(g)
      g.connect(eqLow)
      osc.start(now + n.t)
      osc.stop(now + n.t + n.d + 0.05)
    }
  } else if (key === 'launching') {
    // Dramatic Grand Launching sub-bass boom + shimmering major chord swell
    const sub = ctx.createOscillator()
    const subG = ctx.createGain()
    sub.type = 'sine'
    sub.frequency.setValueAtTime(140, now)
    sub.frequency.exponentialRampToValueAtTime(38, now + 1.35)
    subG.gain.setValueAtTime(0.001, now)
    subG.gain.linearRampToValueAtTime(0.75, now + 0.04)
    subG.gain.exponentialRampToValueAtTime(0.001, now + 1.6)
    sub.connect(subG)
    subG.connect(eqLow)
    sub.start(now)
    sub.stop(now + 1.7)

    const chord = [261.63, 329.63, 392.0, 523.25, 659.25]
    chord.forEach((freq, i) => {
      const osc = ctx.createOscillator()
      const g = ctx.createGain()
      osc.type = i % 2 === 0 ? 'sawtooth' : 'triangle'
      osc.frequency.setValueAtTime(freq, now + 0.08)
      const filt = ctx.createBiquadFilter()
      filt.type = 'lowpass'
      filt.frequency.setValueAtTime(450, now + 0.08)
      filt.frequency.exponentialRampToValueAtTime(3600, now + 0.7)
      g.gain.setValueAtTime(0.001, now + 0.08)
      g.gain.linearRampToValueAtTime(0.14, now + 0.35)
      g.gain.exponentialRampToValueAtTime(0.001, now + 2.3)
      osc.connect(filt)
      filt.connect(g)
      g.connect(eqLow!)
      osc.start(now + 0.08)
      osc.stop(now + 2.4)
    })
  } else if (key === 'fanfare') {
    // Uplifting Awarding Brass-style Fanfare arpeggio
    const steps = [
      { t: 0, f: 392.0, d: 0.16 },
      { t: 0.16, f: 523.25, d: 0.16 },
      { t: 0.32, f: 659.25, d: 0.16 },
      { t: 0.48, f: 783.99, d: 0.85 },
    ]
    for (const s of steps) {
      const osc = ctx.createOscillator()
      const filt = ctx.createBiquadFilter()
      const g = ctx.createGain()
      osc.type = 'sawtooth'
      osc.frequency.setValueAtTime(s.f, now + s.t)
      filt.type = 'lowpass'
      filt.frequency.value = 2200
      g.gain.setValueAtTime(0.001, now + s.t)
      g.gain.linearRampToValueAtTime(0.28, now + s.t + 0.03)
      g.gain.exponentialRampToValueAtTime(0.001, now + s.t + s.d)
      osc.connect(filt)
      filt.connect(g)
      g.connect(eqLow)
      osc.start(now + s.t)
      osc.stop(now + s.t + s.d + 0.05)
    }
  } else if (key === 'drumroll') {
    // Suspense Snare Drumroll crescendo (1.8s)
    const sampleRate = ctx.sampleRate
    const hitCount = 26
    for (let i = 0; i < hitCount; i++) {
      const t = now + i * 0.068
      const len = Math.floor(sampleRate * 0.07)
      const noiseBuf = ctx.createBuffer(1, len, sampleRate)
      const ch = noiseBuf.getChannelData(0)
      for (let j = 0; j < len; j++) ch[j] = (Math.random() * 2 - 1) * Math.exp(-j / (sampleRate * 0.018))
      const src = ctx.createBufferSource()
      src.buffer = noiseBuf
      const bp = ctx.createBiquadFilter()
      bp.type = 'bandpass'
      bp.frequency.value = 1300
      const g = ctx.createGain()
      const amp = 0.12 + (i / hitCount) * 0.42
      g.gain.setValueAtTime(amp, t)
      g.gain.exponentialRampToValueAtTime(0.001, t + 0.07)
      src.connect(bp)
      bp.connect(g)
      g.connect(eqLow)
      src.start(t)
    }
  } else if (key === 'bell') {
    // Warm Hotel / Ballroom Desk Bell chime (Timer 00:00)
    const freqs = [880, 1760, 2637]
    freqs.forEach((f, idx) => {
      const osc = ctx.createOscillator()
      const g = ctx.createGain()
      osc.type = 'sine'
      osc.frequency.setValueAtTime(f, now)
      g.gain.setValueAtTime(0.32 / (idx + 1), now)
      g.gain.exponentialRampToValueAtTime(0.001, now + 1.65 - idx * 0.3)
      osc.connect(g)
      g.connect(eqLow!)
      osc.start(now)
      osc.stop(now + 1.7)
    })
  } else {
    // Bright 2-note Quiz / Notification Chime
    ;[587.33, 880.0].forEach((f, idx) => {
      const t = now + idx * 0.12
      const osc = ctx.createOscillator()
      const g = ctx.createGain()
      osc.type = 'sine'
      osc.frequency.setValueAtTime(f, t)
      g.gain.setValueAtTime(0.001, t)
      g.gain.linearRampToValueAtTime(0.34, t + 0.02)
      g.gain.exponentialRampToValueAtTime(0.001, t + 0.52)
      osc.connect(g)
      g.connect(eqLow!)
      osc.start(t)
      osc.stop(t + 0.56)
    })
  }
}

function setDucking(active: boolean, customLevel?: number) {
  if (customLevel !== undefined) {
    duckLevel.value = Math.max(0.05, Math.min(0.6, customLevel))
  }
  isDucking.value = active
  const ctx = ensureContext()
  if (!ctx || !duckGain) return
  const now = ctx.currentTime
  const target = active ? duckLevel.value : 1.0
  duckGain.gain.cancelScheduledValues(now)
  duckGain.gain.setValueAtTime(duckGain.gain.value, now)
  duckGain.gain.linearRampToValueAtTime(target, now + 0.75)
}

function setMasterVolume(vol: number) {
  masterVolume.value = Math.max(0, Math.min(1.2, vol))
  const ctx = ensureContext()
  if (!ctx || !masterGain) return
  if (!isMuted.value) {
    masterGain.gain.setTargetAtTime(masterVolume.value, ctx.currentTime, 0.04)
  }
}

function setMuted(mute: boolean) {
  isMuted.value = mute
  const ctx = ensureContext()
  if (!ctx || !masterGain) return
  masterGain.gain.setTargetAtTime(mute ? 0 : masterVolume.value, ctx.currentTime, 0.04)
}

function setEq(bass: number, mid: number, treble: number) {
  eqBass.value = Math.max(-12, Math.min(12, bass))
  eqMidVal.value = Math.max(-12, Math.min(12, mid))
  eqTreble.value = Math.max(-12, Math.min(12, treble))
  const ctx = ensureContext()
  if (!ctx) return
  if (eqLow) eqLow.gain.setTargetAtTime(eqBass.value, ctx.currentTime, 0.05)
  if (eqMid) eqMid.gain.setTargetAtTime(eqMidVal.value, ctx.currentTime, 0.05)
  if (eqHigh) eqHigh.gain.setTargetAtTime(eqTreble.value, ctx.currentTime, 0.05)
}

function resetEq() {
  setEq(0, 0, 0)
}

function fadeOutAll(sec = 2.0) {
  const f = Math.max(0.2, sec)
  if (currentBgm) {
    const deck = currentBgm
    currentBgm = null
    fadeOutAndStopDeck(deck, f)
  }
  bgmPlaying.value = false
  bgmPaused.value = false
  if (audioCtx) {
    const now = audioCtx.currentTime
    for (const s of activeSfxSources) {
      try {
        s.gain.gain.cancelScheduledValues(now)
        s.gain.gain.setValueAtTime(Math.max(0.0001, s.gain.gain.value), now)
        s.gain.gain.linearRampToValueAtTime(0.0001, now + f)
        s.source.stop(now + f + 0.05)
      } catch {
        // ignore
      }
    }
    activeSfxSources = []
  }
}

async function applyRemoteCue(cue: AudioCuePayload) {
  if (!cue?.action) return
  if (cue.action === 'play_bgm' && cue.track) {
    if (cue.crossfade_sec !== undefined) crossfadeSec.value = cue.crossfade_sec
    await playBgm(cue.track, { seekSec: cue.seek_sec })
  } else if (cue.action === 'pause_bgm') {
    pauseBgm()
  } else if (cue.action === 'stop_bgm') {
    stopBgm(cue.fade_sec ?? 0.3)
  } else if (cue.action === 'seek_bgm' && cue.seek_sec !== undefined) {
    await seekBgm(cue.seek_sec)
  } else if (cue.action === 'fade_all') {
    fadeOutAll(cue.fade_sec ?? 2.0)
  } else if (cue.action === 'play_sfx' && cue.track) {
    await playSfxTrack(cue.track)
  } else if (cue.action === 'play_synth' && cue.synth) {
    playSynthSfx(cue.synth)
  } else if (cue.action === 'duck') {
    setDucking(Boolean(cue.ducking), cue.duck_level)
  } else if (cue.action === 'master') {
    if (cue.master_vol !== undefined) setMasterVolume(cue.master_vol)
    if (cue.muted !== undefined) setMuted(cue.muted)
  } else if (cue.action === 'eq') {
    setEq(cue.bass ?? eqBass.value, cue.mid ?? eqMidVal.value, cue.treble ?? eqTreble.value)
  }
}

export function formatAudioTime(sec: number): string {
  const s = Math.max(0, Math.floor(sec || 0))
  const m = Math.floor(s / 60)
  const r = s % 60
  return `${String(m).padStart(2, '0')}:${String(r).padStart(2, '0')}`
}

export function useSoundEngine() {
  return {
    audioUnlocked,
    masterVolume,
    isMuted,
    isDucking,
    duckLevel,
    crossfadeSec,
    eqBass,
    eqMid: eqMidVal,
    eqTreble,
    vuLevel,
    bgmPlaying,
    bgmPaused,
    bgmLoading,
    activeBgmTrack,
    bgmCurrentSec,
    bgmDurationSec,
    bgmClipStart,
    bgmClipEnd,
    bgmRate,
    bgmLoop,
    outputTarget,
    autoCueTimerBell,
    autoCueLaunching,
    unlockAudio,
    playBgm,
    pauseBgm,
    resumeBgm,
    stopBgm,
    seekBgm,
    setLiveBgmVolume,
    setLiveBgmRate,
    playSfxTrack,
    playSynthSfx,
    setDucking,
    setMasterVolume,
    setMuted,
    setEq,
    resetEq,
    fadeOutAll,
    applyRemoteCue,
  }
}
