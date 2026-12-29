<script lang="ts">
/** Pin id of the participant's own avatar in Gedung mode; the parent opens Kit mode for it. */
export const AVATAR_PIN_ID = 'BLD_ME'
</script>

<script setup lang="ts">
import { ref, computed, watch, onMounted, onBeforeUnmount } from 'vue'
import * as THREE from 'three'
import { GLTFLoader } from 'three/examples/jsm/loaders/GLTFLoader.js'
import { mergeGeometries } from 'three/examples/jsm/utils/BufferGeometryUtils.js'
import { RoundedBoxGeometry } from 'three/examples/jsm/geometries/RoundedBoxGeometry.js'
import { useTheme, type ElokTheme } from '../composables/useTheme'
import type { PublicVenue3DPayload, VenueHotelRoom, VenueKitPart } from '../types/elok'
import { PhLockKey, PhStar, PhCube, PhCheckCircle } from '@phosphor-icons/vue'

export type KestrelMode = 'gedung' | 'parkir' | 'makan' | 'ballroom' | 'kamar' | 'kit'
export type KitOutfitKey = 'pagi' | 'malam' | 'minggu'

export interface SeatAttendanceEntry {
  seatCode: string
  fullName: string
  division?: string
  gender?: 'L' | 'P'
  checkedIn: boolean
  participantId?: number
  visible?: boolean
}

export interface ProjectedPin {
  id: string
  code: string
  title: string
  sub: string
  tag: string
  photoUrl: string
  isMine: boolean
  isLocked: boolean
  isAttended?: boolean
  isAbsent?: boolean
  screenX: number
  screenY: number
  visible: boolean
  wx: number
  wy: number
  wz: number
}

const props = withDefaults(
  defineProps<{
    mode: KestrelMode
    floor?: number
    venueData?: PublicVenue3DPayload | null
    myTableLabel?: string
    myRoomNumber?: string
    roomRevealed?: boolean
    roomDoorOpen?: boolean
    selectedPinId?: string
    kitOutfit?: KitOutfitKey
    kitHighlight?: VenueKitPart | ''
    waveTrigger?: number
    autoRotate?: boolean
    hidePins?: boolean
    theme?: ElokTheme
    /** Logged-in participant's name; shows their personal avatar (Gedung entrance + Kit). */
    avatarName?: string
    /** Logged-in participant's gender ('L' male | 'P' female with hijab & skirt). */
    avatarGender?: 'L' | 'P'
    /** Embed inside a sized parent container instead of fixed full-viewport. */
    embedded?: boolean
    /** Committee-only live attendance overlay on Ballroom seats (kept unset for regular participants). */
    attendanceOverlay?: SeatAttendanceEntry[] | null
  }>(),
  {
    floor: 2,
    venueData: null,
    myTableLabel: '',
    myRoomNumber: '',
    roomRevealed: false,
    roomDoorOpen: false,
    selectedPinId: '',
    kitOutfit: 'pagi',
    kitHighlight: '',
    waveTrigger: 0,
    autoRotate: false,
    hidePins: false,
    theme: undefined,
    avatarName: '',
    avatarGender: 'L',
    embedded: false,
    attendanceOverlay: null,
  }
)

const { theme: sharedTheme } = useTheme()
const isLightMode = computed(() => (props.theme ?? sharedTheme.value) === 'light')

const emit = defineEmits<{
  (e: 'select-pin', pinId: string): void
  (e: 'select-floor', floorNum: number): void
  (e: 'compass-yaw', yawRad: number): void
}>()

const containerRef = ref<HTMLDivElement | null>(null)
const canvasRef = ref<HTMLCanvasElement | null>(null)
const projectedPins = ref<ProjectedPin[]>([])
const hoveredPin = ref<ProjectedPin | null>(null)
const hoverPos = ref({ x: 0, y: 0 })
const glbLoading = ref(false)
const webglUnsupported = ref(false)
const hoverImgBroken = ref(false)
const prefersReducedMotion = ref(false)

const canvasLabel = computed(() => {
  switch (props.mode) {
    case 'gedung':
      return 'Denah 3D gedung hotel: tower kamar, ballroom lantai 2, ruang makan lantai 1, dan parkir basement'
    case 'ballroom': {
      const space = props.venueData?.active_space
      const seats = space?.source_type === 'GLB' && space.model_url ? null : resolveSeatCount()
      return seats
        ? `Denah 3D ballroom dengan ${seats} kursi peserta dan 2 layar proyektor`
        : 'Denah 3D ballroom'
    }
    case 'makan':
      return 'Denah 3D ruang makan dan buffet'
    case 'parkir':
      return 'Denah 3D parkir basement'
    case 'kamar':
      return 'Denah 3D lantai kamar hotel'
    default:
      return props.avatarName
        ? `Avatar 3D ${props.avatarName} dengan Starting Kit`
        : 'Avatar 3D dengan Starting Kit'
  }
})

// Official Elok 2027 Dresscode Palettes (Matches official Elok Corp Navy & Jersey Malam guide)
const OUTFIT_THEMES: Record<
  KitOutfitKey,
  {
    shirt: number
    trim: number
    pants: number
    shoes: number
    hijab: number
    hasCap: boolean
    hasBag: boolean
    shortSleeve: boolean
    outfitKey: KitOutfitKey
  }
> = {
  pagi: {
    // ELOK CORP · PAGI–SORE: Kemeja Elok Corp Navy lengan panjang + bawahan krem + sepatu putih
    shirt: 0x1a264f,
    trim: 0xe2d4be,
    pants: 0xe5d7c0,
    shoes: 0xf8fafc,
    hijab: 0xe2d4be,
    hasCap: false,
    hasBag: true,
    shortSleeve: false,
    outfitKey: 'pagi',
  },
  malam: {
    // JERSEY · MALAM: Jersey baseball Elok biru royal garis putih + bawahan krem (P: manset lengan putih + jilbab krem)
    shirt: 0x18358f,
    trim: 0xf8fafc,
    pants: 0xe5d7c0,
    shoes: 0xf8fafc,
    hijab: 0xe2d4be,
    hasCap: false,
    hasBag: false,
    shortSleeve: true,
    outfitKey: 'malam',
  },
  minggu: {
    // MINGGU: Kasual santai nyaman
    shirt: 0x0f766e,
    trim: 0xfde68a,
    pants: 0x334155,
    shoes: 0xf8fafc,
    hijab: 0xe2d4be,
    hasCap: false,
    hasBag: true,
    shortSleeve: false,
    outfitKey: 'minggu',
  },
}

// Camera spherical controller (STRICTLY clamped above floor — NEVER goes underneath!)
const camTarget = {
  yaw: 0.36,
  pitch: 0.24,
  dist: 35.0,
  tx: 0,
  ty: 9.2,
  tz: 0,
}
const camCur = { ...camTarget }

function getViewportAspect(): number {
  const w = containerRef.value?.clientWidth || window.innerWidth || 1024
  const h = containerRef.value?.clientHeight || window.innerHeight || 768
  return w / Math.max(h, 1)
}

function getPitchBounds(m: KestrelMode): [number, number] {
  if (m === 'kit') return [0.09, 0.62]
  if (m === 'gedung') return [0.1, 0.78]
  if (m === 'ballroom' || m === 'makan' || m === 'parkir') return [0.3, 1.12]
  return [0.36, 1.18]
}

function getDistBounds(m: KestrelMode): [number, number] {
  if (m === 'kit') return [4.2, 14.0]
  if (m === 'gedung') return [17.0, 64.0]
  if (m === 'ballroom') return [12.0, 44.0]
  if (m === 'makan' || m === 'parkir') return [10.5, 34.0]
  return [9.5, 30.0]
}

function resetCameraToFront() {
  const isPortrait = getViewportAspect() < 0.85
  if (props.mode === 'gedung') {
    if (props.floor === 12) {
      // Focus Sky Lounge & ASTON rooftop crown
      Object.assign(camTarget, {
        yaw: 0.32,
        pitch: 0.22,
        dist: isPortrait ? 24.0 : 19.5,
        tx: 0,
        ty: 16.5,
        tz: 0,
      })
    } else if (props.floor === 0) {
      // Focus Underground Basement Parking Cutaway
      Object.assign(camTarget, {
        yaw: 0.32,
        pitch: 0.16,
        dist: isPortrait ? 26.0 : 21.0,
        tx: 0,
        ty: 0.4,
        tz: 3.5,
      })
    } else if (props.floor === 1) {
      // Focus Grand Lobby & Canopy Drop-off
      Object.assign(camTarget, {
        yaw: 0.26,
        pitch: 0.2,
        dist: isPortrait ? 25.0 : 20.5,
        tx: 0,
        ty: 3.4,
        tz: 3.2,
      })
    } else {
      // Full tower framing, pulled back so the lobby entrance (and the participant's avatar) clears the bottom dock
      Object.assign(camTarget, {
        yaw: 0.38,
        pitch: 0.21,
        dist: isPortrait ? 54.0 : 42.0,
        tx: 0,
        ty: isPortrait ? 7.2 : 7.6,
        tz: 2.0,
      })
    }
  } else if (props.mode === 'ballroom') {
    Object.assign(camTarget, {
      yaw: 0.22,
      pitch: 0.56,
      dist: isPortrait ? 31.5 : 24.8,
      tx: 0,
      ty: 1.0,
      tz: 0.4,
    })
  } else if (props.mode === 'makan' || props.mode === 'parkir') {
    Object.assign(camTarget, {
      yaw: props.mode === 'parkir' ? 0.28 : 0.22,
      pitch: 0.54,
      dist: isPortrait ? 25.5 : 19.8,
      tx: 0,
      ty: 1.1,
      tz: 0,
    })
  } else if (props.mode === 'kamar') {
    Object.assign(camTarget, {
      yaw: 0.16,
      pitch: 0.64,
      dist: isPortrait ? 22.0 : 17.5,
      tx: 0,
      ty: 0.85,
      tz: 0,
    })
  } else {
    Object.assign(camTarget, {
      yaw: 0.0,
      pitch: 0.15,
      // Portrait: pull back and aim low so avatar + starter pack sit above the kit panel.
      dist: isPortrait ? 12.5 : 7.0,
      tx: 0,
      ty: isPortrait ? 1.05 : 1.62,
      tz: 0,
    })
  }
}

defineExpose({ resetCameraToFront })

// Three.js core instances
let renderer: THREE.WebGLRenderer | null = null
let scene: THREE.Scene | null = null
let camera: THREE.PerspectiveCamera | null = null
let worldRoot: THREE.Group | null = null
let hemiLight: THREE.HemisphereLight | null = null
let dirLight: THREE.DirectionalLight | null = null
let warmFillLight: THREE.PointLight | null = null
let purpleRimLight: THREE.PointLight | null = null
let starsPoints: THREE.Points | null = null
let rafId = 0
let lastFrameMs = 0

// Adaptive device profile so older / budget smartphones stay cool and responsive
const isMobileDevice =
  typeof window !== 'undefined' &&
  (window.innerWidth <= 820 || /Android|iPhone|iPad|iPod|Mobile/i.test(navigator.userAgent || ''))
const deviceMemGB =
  typeof navigator !== 'undefined' && typeof (navigator as any).deviceMemory === 'number'
    ? (navigator as any).deviceMemory
    : 4
const cpuCores =
  typeof navigator !== 'undefined' && typeof navigator.hardwareConcurrency === 'number'
    ? navigator.hardwareConcurrency
    : 4
const isLowEndDevice = isMobileDevice && (deviceMemGB <= 3 || cpuCores <= 4)

// Ballroom & Kamar (Teman Sekamar) ALWAYS render at full crisp quality (never downscaled/blurry).
// Other modes (Gedung, Parkir, Makan, Kit) use a lighter budget on mobile to save battery & RAM.
function isCrispDetailMode(m: KestrelMode): boolean {
  return m === 'ballroom' || m === 'kamar'
}

const LITE_MAX_PIXEL_RATIO = isLowEndDevice ? 0.9 : isMobileDevice ? 1.1 : 1.5
const LITE_MAX_CANVAS_PIXELS = isLowEndDevice ? 450_000 : isMobileDevice ? 850_000 : 2_600_000
const MIN_FRAME_MS_LITE = isLowEndDevice ? 42 : isMobileDevice ? 33 : 0 // ~24-30fps on non-detail mobile modes
const MIN_FRAME_MS_CRISP = isMobileDevice ? 22 : 0 // smooth ~45fps on Ballroom & Kamar mobile
let qualityScale = 1
let perfWindow = { frames: 0, slow: 0 }
let shadowFrame = 0
let lastRenderMs = 0

function targetPixelRatio(w: number, h: number): number {
  if (isCrispDetailMode(props.mode)) {
    const dpr = Math.min(window.devicePixelRatio || 1, 2.0)
    const byPixels = Math.sqrt(3_200_000 / Math.max(1, w * h))
    return Math.max(1.0, Math.min(dpr, byPixels))
  }
  const dpr = Math.min(window.devicePixelRatio || 1, LITE_MAX_PIXEL_RATIO)
  const byPixels = Math.sqrt(LITE_MAX_CANVAS_PIXELS / Math.max(1, w * h))
  return Math.max(0.55, Math.min(dpr, byPixels) * qualityScale)
}

function applyRenderSize() {
  if (!containerRef.value || !renderer) return
  const w = containerRef.value.clientWidth || window.innerWidth
  const h = containerRef.value.clientHeight || window.innerHeight
  renderer.setPixelRatio(targetPixelRatio(w, h))
  renderer.setSize(w, h, false)
}

// Every ~2 s: drop resolution only on non-detail modes if frames are slow; Ballroom & Kamar stay crisp.
function adaptQuality(dt: number) {
  if (sceneTx || worldIntroElapsed >= 0 || isCrispDetailMode(props.mode)) return
  perfWindow.frames++
  const slowThreshold = isLowEndDevice ? 1 / 18 : isMobileDevice ? 1 / 24 : 1 / 40
  if (dt > slowThreshold) perfWindow.slow++
  const sampleTarget = isMobileDevice ? 60 : 120
  if (perfWindow.frames < sampleTarget) return
  const slowShare = perfWindow.slow / perfWindow.frames
  const prev = qualityScale
  if (slowShare > 0.45) qualityScale = Math.max(0.5, qualityScale - 0.15)
  else if (slowShare < 0.05) qualityScale = Math.min(1, qualityScale + 0.1)
  perfWindow = { frames: 0, slow: 0 }
  if (qualityScale !== prev) applyRenderSize()
}
let clockStart = performance.now()
let waveUntilMs = 0
let glbLoadToken = 0

// Animated object handles
let car1Group: THREE.Group | null = null
let car2Group: THREE.Group | null = null
let poolMesh: THREE.Mesh | null = null
let floorPickMeshes: { mesh: THREE.Mesh; floor: number }[] = []
let wavingArms: { pivot: THREE.Group; alwaysWave: boolean }[] = []
let bobbingAvatars: { group: THREE.Group; baseY: number; phase: number }[] = []
let doorPivots: { roomNum: string; pivot: THREE.Group; dir: number; isOpen: () => boolean }[] = []
let kitHighlightMeshes: Record<VenueKitPart, THREE.MeshStandardMaterial[]> = {
  shirt: [],
  pants: [],
  lanyard: [],
  shoes: [],
  bag: [],
}

// Active world pins before screen projection
interface WorldAnchor {
  id: string
  code: string
  title: string
  sub: string
  tag: string
  photoUrl: string
  isMine: boolean
  isLocked: boolean
  isAttended?: boolean
  isAbsent?: boolean
  wx: number
  wy: number
  wz: number
}
let activeAnchors: WorldAnchor[] = []

const activePhotoUrl = computed(() => {
  const u = props.venueData?.active_space?.photo_url?.trim()
  return u || '/ballroom_aston.jpg'
})

function normalizeLabel(s?: string | null) {
  return (s || '').trim().toLowerCase()
}

function disposeGroup(group: THREE.Object3D) {
  group.traverse((obj) => {
    const mesh = obj as THREE.Mesh
    if (mesh.geometry) {
      mesh.geometry.dispose()
    }
    if (mesh.material) {
      const mats = Array.isArray(mesh.material) ? mesh.material : [mesh.material]
      mats.forEach((m) => {
        const anyMat = m as any
        if (anyMat.map && typeof anyMat.map.dispose === 'function') anyMat.map.dispose()
        if (anyMat.emissiveMap && typeof anyMat.emissiveMap.dispose === 'function')
          anyMat.emissiveMap.dispose()
        m.dispose()
      })
    }
  })
}

// Procedural Canvas Textures for sharp architectural realism (zero external texture downloads)
function createSignBannerTexture(
  title: string,
  subtitle: string,
  bgHex: string,
  accentHex: string
): THREE.CanvasTexture {
  const c = document.createElement('canvas')
  c.width = 512
  c.height = 128
  const ctx = c.getContext('2d')
  if (ctx) {
    ctx.fillStyle = bgHex
    ctx.fillRect(0, 0, c.width, c.height)
    ctx.fillStyle = accentHex
    ctx.fillRect(0, 114, c.width, 14)
    ctx.fillStyle = '#FFFFFF'
    ctx.font = '900 44px Inter, system-ui, sans-serif'
    ctx.textAlign = 'center'
    ctx.textBaseline = 'middle'
    ctx.fillText(title, c.width / 2, 48)
    ctx.fillStyle = accentHex
    ctx.font = '700 24px Inter, system-ui, sans-serif'
    ctx.fillText(subtitle, c.width / 2, 92)
  }
  const tex = new THREE.CanvasTexture(c)
  tex.colorSpace = THREE.SRGBColorSpace
  return tex
}

function createAstonCrownTexture(): THREE.CanvasTexture {
  const c = document.createElement('canvas')
  c.width = 512
  c.height = 160
  const ctx = c.getContext('2d')
  if (ctx) {
    ctx.fillStyle = '#141926'
    ctx.fillRect(0, 0, c.width, c.height)

    // Subtle crimson/gold Aston architectural top & bottom trim bar
    const barGrad = ctx.createLinearGradient(0, 0, c.width, 0)
    barGrad.addColorStop(0, '#991B1B')
    barGrad.addColorStop(0.5, '#DC2626')
    barGrad.addColorStop(1, '#991B1B')
    ctx.fillStyle = barGrad
    ctx.fillRect(36, 126, c.width - 72, 10)

    // Illuminated ASTON architectural crown typography
    ctx.fillStyle = '#FFFFFF'
    ctx.font = '900 84px Inter, system-ui, -apple-system, sans-serif'
    ctx.textAlign = 'center'
    ctx.textBaseline = 'middle'
    ctx.shadowColor = 'rgba(255, 224, 160, 0.75)'
    ctx.shadowBlur = 18
    ctx.fillText('A S T O N', c.width / 2, 70)
  }
  const tex = new THREE.CanvasTexture(c)
  tex.colorSpace = THREE.SRGBColorSpace
  return tex
}

function createRibbonWindowTexture(seedOffset: number): THREE.CanvasTexture {
  const isDay = isLightMode.value
  const c = document.createElement('canvas')
  c.width = 512
  c.height = 96
  const ctx = c.getContext('2d')
  if (ctx) {
    ctx.fillStyle = isDay ? '#334155' : '#0E1526'
    ctx.fillRect(0, 0, c.width, c.height)

    const panes = 8
    const paneW = c.width / panes
    for (let i = 0; i < panes; i++) {
      const h = (i * 7 + seedOffset * 13) % 11
      const x = i * paneW + 4
      const w = paneW - 8
      if (isDay) {
        const g = ctx.createLinearGradient(x, 6, x, c.height - 6)
        g.addColorStop(0, h % 3 === 0 ? '#93C5FD' : '#60A5FA')
        g.addColorStop(0.55, '#3B82F6')
        g.addColorStop(1, '#1E3A5F')
        ctx.fillStyle = g
      } else {
        const isWarmLit = h !== 2 && h !== 6 && h !== 9
        if (isWarmLit) {
          const g = ctx.createLinearGradient(x, 6, x, c.height - 6)
          const bright = h % 3 === 0
          g.addColorStop(0, bright ? '#FFE7B0' : '#E0AE6E')
          g.addColorStop(0.65, bright ? '#F4BD6D' : '#A97845')
          g.addColorStop(1, '#3B2C28')
          ctx.fillStyle = g
        } else {
          const g = ctx.createLinearGradient(x, 6, x, c.height - 6)
          g.addColorStop(0, '#23324D')
          g.addColorStop(1, '#121B2E')
          ctx.fillStyle = g
        }
      }
      ctx.fillRect(x, 8, w, c.height - 16)

      // Subtle glass sheen highlight
      ctx.fillStyle = isDay ? 'rgba(255,255,255,0.28)' : 'rgba(255,255,255,0.08)'
      ctx.fillRect(x + 2, 8, w * 0.28, c.height - 16)

      // Vertical mullion divider inside glass pane
      ctx.fillStyle = isDay ? '#475569' : '#0F1524'
      ctx.fillRect(x + w / 2 - 1.5, 8, 3, c.height - 16)
    }
  }
  const tex = new THREE.CanvasTexture(c)
  tex.colorSpace = THREE.SRGBColorSpace
  return tex
}

function createSkylineWindowTexture(): THREE.CanvasTexture {
  const isDay = isLightMode.value
  const c = document.createElement('canvas')
  c.width = 256
  c.height = 128
  const ctx = c.getContext('2d')
  if (ctx) {
    const g = ctx.createLinearGradient(0, 0, 0, c.height)
    if (isDay) {
      g.addColorStop(0, '#7DD3FC')
      g.addColorStop(0.62, '#BAE6FD')
      g.addColorStop(1, '#E2E8F0')
    } else {
      g.addColorStop(0, '#091124')
      g.addColorStop(0.62, '#1A2847')
      g.addColorStop(1, '#2D2542')
    }
    ctx.fillStyle = g
    ctx.fillRect(0, 0, c.width, c.height)

    if (!isDay) {
      ctx.fillStyle = 'rgba(255, 203, 128, 0.25)'
      ctx.fillRect(0, 88, c.width, 40)
      for (let i = 0; i < 36; i++) {
        const lx = (i * 37) % c.width
        const ly = 78 + ((i * 19) % 42)
        ctx.fillStyle = i % 3 === 0 ? '#FFE29E' : '#93C5FD'
        ctx.fillRect(lx, ly, 3, 2)
      }
    }
  }
  const tex = new THREE.CanvasTexture(c)
  tex.colorSpace = THREE.SRGBColorSpace
  return tex
}

interface RobloxBuildOpts {
  shirt: number
  trim: number
  pants: number
  shoes: number
  hijab?: number
  skin?: number
  hair?: number
  gender?: 'L' | 'P'
  outfitKey?: KitOutfitKey
  shortSleeve?: boolean
  hasCap?: boolean
  hasBag?: boolean
  scale?: number
  alwaysWave?: boolean
  registerHighlight?: boolean
  phase?: number
  /** Participant name: printed on the ID card and shown as a floating name tag. */
  name?: string
  nameTag?: boolean
}

const HAIR_PALETTE = [0x261815, 0x3b2314, 0x111827, 0x5b3a29, 0x1f1b2e]

function hashName(name: string): number {
  let h = 0
  for (let i = 0; i < name.length; i++) h = (h * 31 + name.charCodeAt(i)) >>> 0
  return h
}

function shortDisplayName(name: string, maxLen = 18): string {
  const words = name.trim().split(/\s+/).filter(Boolean)
  let out = ''
  for (const w of words) {
    const next = out ? `${out} ${w}` : w
    if (next.length > maxLen) break
    out = next
  }
  return out || name.trim().slice(0, maxLen)
}

function firstName(name: string): string {
  const words = name
    .trim()
    .split(/\s+/)
    .filter((w) => w.replace(/[^A-Za-z]/g, '').length > 2)
  return (words[0] || name.trim().split(/\s+/)[0] || 'Saya').slice(0, 12)
}

function createAvatarFaceTexture(): THREE.CanvasTexture {
  const c = document.createElement('canvas')
  c.width = 128
  c.height = 128
  const ctx = c.getContext('2d')
  if (ctx) {
    ctx.fillStyle = '#111827'
    for (const ex of [40, 88]) {
      ctx.beginPath()
      ctx.ellipse(ex, 52, 9, 13, 0, 0, Math.PI * 2)
      ctx.fill()
    }
    ctx.fillStyle = '#ffffff'
    for (const ex of [43, 91]) {
      ctx.beginPath()
      ctx.arc(ex, 47, 3.4, 0, Math.PI * 2)
      ctx.fill()
    }
    ctx.strokeStyle = '#111827'
    ctx.lineWidth = 6
    ctx.lineCap = 'round'
    ctx.beginPath()
    ctx.arc(64, 74, 22, 0.18 * Math.PI, 0.82 * Math.PI)
    ctx.stroke()
    ctx.fillStyle = 'rgba(244, 114, 182, 0.35)'
    for (const cx of [24, 104]) {
      ctx.beginPath()
      ctx.ellipse(cx, 78, 10, 6, 0, 0, Math.PI * 2)
      ctx.fill()
    }
  }
  const tex = new THREE.CanvasTexture(c)
  tex.colorSpace = THREE.SRGBColorSpace
  return tex
}

function createIdCardTexture(name: string): THREE.CanvasTexture {
  const c = document.createElement('canvas')
  c.width = 256
  c.height = 320
  const ctx = c.getContext('2d')
  if (ctx) {
    ctx.fillStyle = '#ffffff'
    ctx.fillRect(0, 0, c.width, c.height)
    ctx.fillStyle = '#661190'
    ctx.fillRect(0, 0, c.width, 92)
    ctx.fillStyle = '#FFCB80'
    ctx.fillRect(0, 92, c.width, 10)
    ctx.textAlign = 'center'
    ctx.textBaseline = 'middle'
    ctx.fillStyle = '#ffffff'
    ctx.font = '900 40px Inter, system-ui, sans-serif'
    ctx.fillText('ELOK 2027', c.width / 2, 48)

    ctx.fillStyle = '#ede9fe'
    ctx.beginPath()
    ctx.arc(c.width / 2, 160, 40, 0, Math.PI * 2)
    ctx.fill()
    ctx.fillStyle = '#661190'
    ctx.font = '900 40px Inter, system-ui, sans-serif'
    ctx.fillText(firstName(name).charAt(0).toUpperCase(), c.width / 2, 162)

    ctx.fillStyle = '#111827'
    let size = 34
    const label = shortDisplayName(name, 16)
    do {
      ctx.font = `900 ${size}px Inter, system-ui, sans-serif`
      size -= 2
    } while (ctx.measureText(label).width > c.width - 24 && size > 16)
    ctx.fillText(label, c.width / 2, 238)
    ctx.fillStyle = '#661190'
    ctx.font = '800 22px Inter, system-ui, sans-serif'
    ctx.fillText('PESERTA', c.width / 2, 282)
  }
  const tex = new THREE.CanvasTexture(c)
  tex.colorSpace = THREE.SRGBColorSpace
  return tex
}

function createNameTagSprite(name: string): THREE.Sprite {
  const c = document.createElement('canvas')
  c.width = 512
  c.height = 112
  const ctx = c.getContext('2d')
  const label = shortDisplayName(name, 20)
  if (ctx) {
    ctx.font = '800 52px Inter, system-ui, sans-serif'
    const textW = Math.min(c.width - 16, ctx.measureText(label).width + 56)
    const x = (c.width - textW) / 2
    ctx.fillStyle = 'rgba(10, 13, 20, 0.62)'
    ctx.beginPath()
    ctx.roundRect(x, 10, textW, 92, 46)
    ctx.fill()
    ctx.fillStyle = '#ffffff'
    ctx.textAlign = 'center'
    ctx.textBaseline = 'middle'
    ctx.fillText(label, c.width / 2, 58, c.width - 40)
  }
  const tex = new THREE.CanvasTexture(c)
  tex.colorSpace = THREE.SRGBColorSpace
  const sprite = new THREE.Sprite(
    new THREE.SpriteMaterial({ map: tex, transparent: true, depthWrite: false, toneMapped: false })
  )
  sprite.scale.set(2.3, 0.5, 1)
  sprite.renderOrder = 5
  return sprite
}

let cachedCorpChestTex: THREE.CanvasTexture | null = null
let cachedJerseyChestTex: THREE.CanvasTexture | null = null

function createOutfitChestTexture(kind: 'pagi' | 'malam'): THREE.CanvasTexture {
  if (kind === 'pagi' && cachedCorpChestTex) return cachedCorpChestTex
  if (kind === 'malam' && cachedJerseyChestTex) return cachedJerseyChestTex

  const c = document.createElement('canvas')
  c.width = 256
  c.height = 280
  const ctx = c.getContext('2d')
  if (ctx) {
    if (kind === 'pagi') {
      // ELOK CORP Navy Long-Sleeve Work Shirt: button placket, dual chest pockets, ELOKCORP logo
      ctx.fillStyle = '#1A264F'
      ctx.fillRect(0, 0, c.width, c.height)

      // Subtle center placket + buttons
      ctx.fillStyle = '#141E40'
      ctx.fillRect(118, 0, 20, c.height)
      ctx.fillStyle = '#2B3A6E'
      for (let y = 44; y <= 244; y += 44) {
        ctx.beginPath()
        ctx.arc(128, y, 4.5, 0, Math.PI * 2)
        ctx.fill()
      }

      // Left & Right chest flap pockets
      ctx.strokeStyle = '#2E3F78'
      ctx.lineWidth = 4
      ctx.strokeRect(24, 96, 72, 76)
      ctx.strokeRect(160, 96, 72, 76)
      ctx.fillStyle = '#223163'
      ctx.fillRect(24, 96, 72, 22)
      ctx.fillRect(160, 96, 72, 22)

      // ELOKCORP emblem on right chest (viewer left)
      ctx.fillStyle = '#E2E8F0'
      ctx.font = '800 18px Inter, system-ui, sans-serif'
      ctx.textAlign = 'left'
      ctx.fillText('ELOKCORP', 24, 72)
    } else {
      // JERSEY BASEBALL ELOK: royal blue + crisp white vertical pinstripes & "Elok" script
      const grad = ctx.createLinearGradient(0, 0, 0, c.height)
      grad.addColorStop(0, '#1D3FA8')
      grad.addColorStop(1, '#122975')
      ctx.fillStyle = grad
      ctx.fillRect(0, 0, c.width, c.height)

      // Subtle darker vertical jersey texture stripes
      ctx.fillStyle = 'rgba(255,255,255,0.06)'
      for (let x = 16; x < c.width; x += 24) {
        ctx.fillRect(x, 0, 4, c.height)
      }

      // Signature twin white vertical piping along front button placket
      ctx.fillStyle = '#F8FAFC'
      ctx.fillRect(108, 0, 4, c.height)
      ctx.fillRect(144, 0, 4, c.height)
      for (let y = 32; y <= 252; y += 38) {
        ctx.beginPath()
        ctx.arc(128, y, 4.5, 0, Math.PI * 2)
        ctx.fill()
      }

      // Bold slanted white "Elok" baseball wordmark across chest
      ctx.save()
      ctx.translate(128, 134)
      ctx.rotate(-0.11)
      ctx.fillStyle = '#FFFFFF'
      ctx.shadowColor = 'rgba(10, 20, 60, 0.55)'
      ctx.shadowBlur = 8
      ctx.font = 'italic 900 72px Georgia, serif'
      ctx.textAlign = 'center'
      ctx.textBaseline = 'middle'
      ctx.fillText('Elok', 0, 0)
      ctx.fillRect(-74, 34, 148, 5)
      ctx.restore()
    }
  }

  const tex = new THREE.CanvasTexture(c)
  tex.colorSpace = THREE.SRGBColorSpace
  if (kind === 'pagi') cachedCorpChestTex = tex
  else cachedJerseyChestTex = tex
  return tex
}

function createRobloxCharacter(opts: RobloxBuildOpts): THREE.Group {
  const s = opts.scale ?? 1
  const isFemale = opts.gender === 'P'
  const root = new THREE.Group()
  root.scale.setScalar(s)

  const hairHex = opts.hair ?? (opts.name ? HAIR_PALETTE[hashName(opts.name) % HAIR_PALETTE.length] : 0x261815)
  const skinMat = new THREE.MeshStandardMaterial({ color: opts.skin ?? 0xf4c79b, roughness: 0.55 })
  const hairMat = new THREE.MeshStandardMaterial({
    color: opts.hasCap ? 0x661190 : hairHex,
    roughness: 0.6,
  })
  const hijabMat = new THREE.MeshStandardMaterial({
    color: opts.hijab ?? 0xe2d4be,
    roughness: 0.72,
  })
  const shirtMat = new THREE.MeshStandardMaterial({ color: opts.shirt, roughness: 0.5 })
  const whiteMansetMat = new THREE.MeshStandardMaterial({ color: 0xf8fafc, roughness: 0.55 })
  const trimMat = new THREE.MeshStandardMaterial({
    color: opts.trim,
    roughness: 0.35,
    emissive: opts.trim,
    emissiveIntensity: 0.14,
  })
  const pantsMat = new THREE.MeshStandardMaterial({ color: opts.pants, roughness: 0.65 })
  const shoesMat = new THREE.MeshStandardMaterial({ color: opts.shoes, roughness: 0.45 })
  const lanyardStrapMat = new THREE.MeshStandardMaterial({
    color: 0xffcb80,
    roughness: 0.3,
    emissive: 0xffcb80,
    emissiveIntensity: 0.25,
  })
  const cardTex = opts.name ? createIdCardTexture(opts.name) : null
  const idCardMat = new THREE.MeshStandardMaterial({
    color: 0xffffff,
    map: cardTex,
    emissiveMap: cardTex,
    roughness: 0.25,
    emissive: 0xffffff,
    emissiveIntensity: 0.22,
  })
  const bagMat = new THREE.MeshStandardMaterial({ color: 0x3b1768, roughness: 0.55 })

  if (opts.registerHighlight) {
    kitHighlightMeshes.shirt.push(shirtMat)
    kitHighlightMeshes.pants.push(pantsMat)
    kitHighlightMeshes.lanyard.push(lanyardStrapMat, idCardMat)
    kitHighlightMeshes.shoes.push(shoesMat)
    kitHighlightMeshes.bag.push(bagMat)
  }

  // Soft-edged blocks give the toy-figure look.
  const block = (w: number, h: number, d: number, r = 0.06) => new RoundedBoxGeometry(w, h, d, 2, r)

  // Lower body: Long flared cream skirt (Rok/Rokcel panjang) for Female; trousers for Male
  if (isFemale) {
    const skirt = new THREE.Mesh(new THREE.CylinderGeometry(0.46, 0.72, 0.96, 20), pantsMat)
    skirt.position.set(0, 0.58, 0)
    skirt.scale.set(1.04, 1, 0.78)
    skirt.castShadow = true
    root.add(skirt)
    for (const side of [-0.21, 0.21]) {
      const shoe = new THREE.Mesh(block(0.38, 0.2, 0.48, 0.07), shoesMat)
      shoe.position.set(side, 0.1, 0.06)
      shoe.castShadow = true
      root.add(shoe)
    }
  } else {
    for (const side of [-0.23, 0.23]) {
      const leg = new THREE.Mesh(block(0.42, 0.86, 0.42), pantsMat)
      leg.position.set(side, 0.56, 0)
      leg.castShadow = true
      root.add(leg)

      const shoe = new THREE.Mesh(block(0.44, 0.22, 0.54, 0.07), shoesMat)
      shoe.position.set(side, 0.11, 0.05)
      shoe.castShadow = true
      root.add(shoe)
    }
  }

  // Torso (slightly longer tunic silhouette for female Elok Corp / Jersey)
  const torsoH = isFemale ? 1.12 : 1.06
  const torso = new THREE.Mesh(block(0.96, torsoH, 0.5, 0.08), shirtMat)
  torso.position.set(0, isFemale ? 1.48 : 1.5, 0)
  torso.castShadow = true
  root.add(torso)

  // Official Elok Corp Navy or Baseball Jersey front chest print
  if (opts.outfitKey === 'pagi' || opts.outfitKey === 'malam') {
    const chestPrint = new THREE.Mesh(
      new THREE.PlaneGeometry(0.9, torsoH - 0.08),
      new THREE.MeshStandardMaterial({
        map: createOutfitChestTexture(opts.outfitKey),
        roughness: 0.55,
      })
    )
    chestPrint.position.set(0, isFemale ? 1.48 : 1.5, 0.254)
    root.add(chestPrint)
  } else {
    const collar = new THREE.Mesh(new THREE.BoxGeometry(0.52, 0.15, 0.04), trimMat)
    collar.position.set(0, 1.88, 0.25)
    root.add(collar)
  }

  // Lanyard & ID Card Badge (skip obstructing the "Elok" baseball jersey in Kit mode if no name, or hang neatly lower)
  const showLanyard = Boolean(opts.name || opts.registerHighlight)
  if (showLanyard) {
    const strapL = new THREE.Mesh(new THREE.BoxGeometry(0.045, 0.48, 0.03), lanyardStrapMat)
    strapL.position.set(-0.1, 1.72, 0.268)
    strapL.rotation.z = 0.16
    root.add(strapL)

    const strapR = new THREE.Mesh(new THREE.BoxGeometry(0.045, 0.48, 0.03), lanyardStrapMat)
    strapR.position.set(0.1, 1.72, 0.268)
    strapR.rotation.z = -0.16
    root.add(strapR)

    const badge = new THREE.Mesh(
      opts.name ? new THREE.BoxGeometry(0.3, 0.36, 0.03) : new THREE.BoxGeometry(0.24, 0.28, 0.04),
      idCardMat
    )
    badge.position.set(0, isFemale ? 1.2 : 1.26, 0.278)
    root.add(badge)
  }

  // Backpack / Kit Bag
  if (opts.hasBag) {
    const bag = new THREE.Mesh(block(0.68, 0.78, 0.28, 0.07), bagMat)
    bag.position.set(0, 1.5, -0.38)
    bag.castShadow = true
    root.add(bag)
    const bagFlap = new THREE.Mesh(new THREE.BoxGeometry(0.5, 0.06, 0.02), trimMat)
    bagFlap.position.set(0, 1.62, -0.53)
    root.add(bagFlap)
  }

  // Arms: short baseball jersey sleeve (with white manset for female, skin forearm for male) vs full long sleeve
  const buildArmAssembly = (isRight: boolean) => {
    const g = new THREE.Group()
    if (opts.shortSleeve) {
      // Short baseball sleeve on upper arm + white trim band
      const upper = new THREE.Mesh(block(0.4, 0.46, 0.42), shirtMat)
      upper.position.set(0, isRight ? -0.22 : 1.7, 0)
      upper.castShadow = true
      g.add(upper)

      const cuff = new THREE.Mesh(new THREE.BoxGeometry(0.41, 0.05, 0.43), trimMat)
      cuff.position.set(0, isRight ? -0.44 : 1.48, 0)
      g.add(cuff)

      // Forearm: white manset for female, skin forearm for male
      const foreMat = isFemale ? whiteMansetMat : skinMat
      const fore = new THREE.Mesh(block(0.33, 0.46, 0.35), foreMat)
      fore.position.set(0, isRight ? -0.68 : 1.24, 0)
      fore.castShadow = true
      g.add(fore)
    } else {
      const fullArm = new THREE.Mesh(block(0.38, 0.94, 0.4), shirtMat)
      fullArm.position.set(0, isRight ? -0.44 : 1.48, 0)
      fullArm.castShadow = true
      g.add(fullArm)
    }

    const hand = new THREE.Mesh(block(0.32, 0.21, 0.34, 0.07), skinMat)
    hand.position.set(0, isRight ? -0.99 : 0.93, 0)
    g.add(hand)
    return g
  }

  // Left Arm
  const leftArmGrp = buildArmAssembly(false)
  leftArmGrp.position.x = -0.69
  root.add(leftArmGrp)

  // Right Arm pivoted at shoulder
  const rightShoulder = new THREE.Group()
  rightShoulder.position.set(0.69, 1.92, 0)
  rightShoulder.add(buildArmAssembly(true))
  root.add(rightShoulder)

  wavingArms.push({ pivot: rightShoulder, alwaysWave: Boolean(opts.alwaysWave) })

  // Rounded head with a printed face decal
  const head = new THREE.Mesh(block(0.72, 0.7, 0.7, 0.16), skinMat)
  head.position.set(0, 2.39, 0)
  head.castShadow = true
  root.add(head)

  const face = new THREE.Mesh(
    new THREE.PlaneGeometry(0.56, 0.56),
    new THREE.MeshBasicMaterial({ map: createAvatarFaceTexture(), transparent: true, depthWrite: false })
  )
  face.position.set(0, 2.36, 0.356)
  root.add(face)

  if (isFemale) {
    // Modest Cream Hijab covering head, neck, shoulders & upper chest ("Jilbab menutup dada")
    const hijabHood = new THREE.Mesh(block(0.84, 0.8, 0.8, 0.22), hijabMat)
    hijabHood.position.set(0, 2.43, -0.06)
    hijabHood.castShadow = true
    root.add(hijabHood)

    // Chin/neck wrap
    const hijabNeck = new THREE.Mesh(new THREE.CylinderGeometry(0.38, 0.52, 0.32, 18), hijabMat)
    hijabNeck.position.set(0, 1.98, 0.04)
    root.add(hijabNeck)

    // Soft draped front chest cape ("menutup dada")
    const hijabFrontDrape = new THREE.Mesh(new THREE.ConeGeometry(0.56, 0.62, 16), hijabMat)
    hijabFrontDrape.rotation.x = Math.PI
    hijabFrontDrape.scale.set(1.02, 1, 0.52)
    hijabFrontDrape.position.set(0, 1.72, 0.15)
    hijabFrontDrape.castShadow = true
    root.add(hijabFrontDrape)

    // Back drape of hijab
    const hijabBackDrape = new THREE.Mesh(block(0.82, 0.72, 0.22, 0.09), hijabMat)
    hijabBackDrape.position.set(0, 1.88, -0.34)
    root.add(hijabBackDrape)
  } else {
    const hairTop = new THREE.Mesh(block(0.78, 0.22, 0.76, 0.08), hairMat)
    hairTop.position.set(0, 2.78, -0.02)
    root.add(hairTop)

    if (opts.hasCap) {
      const visor = new THREE.Mesh(block(0.68, 0.07, 0.32, 0.03), trimMat)
      visor.position.set(0, 2.7, 0.44)
      root.add(visor)
    } else {
      const fringe = new THREE.Mesh(block(0.78, 0.16, 0.14, 0.05), hairMat)
      fringe.position.set(-0.04, 2.66, 0.32)
      fringe.rotation.z = 0.06
      root.add(fringe)
      const back = new THREE.Mesh(block(0.78, 0.42, 0.14, 0.05), hairMat)
      back.position.set(0, 2.52, -0.34)
      root.add(back)
    }
  }

  if (opts.name && opts.nameTag) {
    const tag = createNameTagSprite(opts.name)
    tag.position.set(0, 3.3, 0)
    tag.scale.multiplyScalar(1 / s)
    root.add(tag)
  }

  return root
}

function buildCarMesh(bodyHex: number, cabinHex: number, facingRight: boolean): THREE.Group {
  const g = new THREE.Group()
  const body = new THREE.Mesh(
    new THREE.BoxGeometry(2.25, 0.48, 1.02),
    new THREE.MeshStandardMaterial({ color: bodyHex, roughness: 0.35, metalness: 0.25 })
  )
  body.position.y = 0.34
  body.castShadow = true
  g.add(body)

  const cabin = new THREE.Mesh(
    new THREE.BoxGeometry(1.22, 0.36, 0.88),
    new THREE.MeshStandardMaterial({ color: cabinHex, roughness: 0.25, metalness: 0.3 })
  )
  cabin.position.set(facingRight ? -0.1 : 0.1, 0.7, 0)
  g.add(cabin)

  const headMat = new THREE.MeshBasicMaterial({ color: 0xfff3c4 })
  const tailMat = new THREE.MeshBasicMaterial({ color: 0xef4444 })
  const frontX = facingRight ? 1.14 : -1.14
  const backX = -frontX
  for (const zOff of [-0.28, 0.28]) {
    const hl = new THREE.Mesh(new THREE.BoxGeometry(0.08, 0.14, 0.22), headMat)
    hl.position.set(frontX, 0.35, zOff)
    g.add(hl)

    const tl = new THREE.Mesh(new THREE.BoxGeometry(0.08, 0.13, 0.2), tailMat)
    tl.position.set(backX, 0.35, zOff)
    g.add(tl)
  }
  return g
}

function createTreeCluster(x: number, z: number, scale = 1): THREE.Group {
  const g = new THREE.Group()
  g.position.set(x, 0, z)
  const trunk = new THREE.Mesh(
    new THREE.CylinderGeometry(0.12 * scale, 0.16 * scale, 1.5 * scale, 8),
    new THREE.MeshStandardMaterial({ color: 0x3b2a20, roughness: 0.9 })
  )
  trunk.position.y = 0.75 * scale
  g.add(trunk)

  const crown = new THREE.Mesh(
    new THREE.DodecahedronGeometry(0.85 * scale, 1),
    new THREE.MeshStandardMaterial({ color: 0x1e4234, roughness: 0.85 })
  )
  crown.position.y = 1.9 * scale
  crown.castShadow = true
  g.add(crown)
  return g
}

// =============================================================================
// LIVING CITY AROUND THE HOTEL: lit window grids, rooftops, shophouses, signs.
// Built from merged geometry (one draw call per material) so it stays cheap.
// =============================================================================
// Where the logged-in participant's avatar stands: just outside the canopy, facing the street.
const AVATAR_LOBBY = { x: 0, y: 0.13, z: 10.45 }

type CityStyle = 'office' | 'apartment' | 'ruko'

interface CitySpec {
  x: number
  z: number
  w: number
  h: number
  d: number
  style: CityStyle
  /** +1: front faces +Z (toward the avenue), -1: faces -Z (toward the hotel). */
  facing: 1 | -1
  sign?: string
  billboard?: boolean
}

// Neighbourhood layout: stays off the hotel plot (|x| < 12.3, -8.4 < z < 10.4) and the avenue.
const CITY_SPECS: CitySpec[] = [
  { x: -19.5, z: -3.0, w: 7.2, h: 9.6, d: 10.0, style: 'office', facing: 1, billboard: true },
  { x: -19.0, z: 7.4, w: 6.2, h: 4.6, d: 6.0, style: 'apartment', facing: 1 },
  { x: 19.5, z: -3.5, w: 7.4, h: 9.0, d: 10.0, style: 'office', facing: 1 },
  { x: 19.2, z: 7.2, w: 6.0, h: 5.4, d: 6.0, style: 'apartment', facing: 1 },
  { x: -9.0, z: -14.5, w: 9.0, h: 7.6, d: 6.6, style: 'apartment', facing: 1 },
  { x: 8.5, z: -15.0, w: 10.0, h: 12.4, d: 6.6, style: 'office', facing: 1 },
  { x: -23.5, z: -15.5, w: 6.0, h: 5.6, d: 6.0, style: 'apartment', facing: 1 },
  { x: 23.0, z: -15.0, w: 6.4, h: 7.8, d: 6.0, style: 'office', facing: 1 },
  { x: 0.0, z: -22.5, w: 12.0, h: 6.2, d: 5.0, style: 'apartment', facing: 1 },
  // Shophouses (ruko) across the avenue, shopfronts facing the hotel.
  { x: -21.0, z: 21.5, w: 6.4, h: 3.4, d: 4.6, style: 'ruko', facing: -1, sign: 'PEMPEK' },
  { x: -13.6, z: 21.5, w: 6.4, h: 3.0, d: 4.6, style: 'ruko', facing: -1, sign: 'KOPI 24' },
  { x: -6.2, z: 21.5, w: 6.0, h: 3.4, d: 4.6, style: 'ruko', facing: -1, sign: 'APOTEK' },
  { x: 6.2, z: 21.5, w: 6.0, h: 3.0, d: 4.6, style: 'ruko', facing: -1, sign: 'BAKERY' },
  { x: 13.6, z: 21.5, w: 6.4, h: 3.4, d: 4.6, style: 'ruko', facing: -1, sign: 'MINIMARKET' },
  { x: 21.0, z: 21.5, w: 6.4, h: 3.0, d: 4.6, style: 'ruko', facing: -1, sign: 'TEKWAN' },
]

const RUKO_COLORS = [0xf2c18d, 0x9fd4c7, 0xe8a5a0, 0xc7b8ea, 0xf4dd8f, 0xa9c9ee]
const RUKO_ACCENTS = ['#b91c1c', '#0f766e', '#1d4ed8', '#a16207', '#7e22ce', '#be123c']

// Window lights that switch on and off at random, like people moving between rooms.
let cityFlicker: { mesh: THREE.InstancedMesh; lit: boolean[]; nextAt: number } | null = null
let cityBlinkMats: THREE.MeshBasicMaterial[] = []
let cityNeonMats: THREE.MeshBasicMaterial[] = []

function seededRandom(seed: number): () => number {
  let a = seed >>> 0
  return () => {
    a = (a + 0x6d2b79f5) >>> 0
    let t = a
    t = Math.imul(t ^ (t >>> 15), t | 1)
    t ^= t + Math.imul(t ^ (t >>> 7), t | 61)
    return ((t ^ (t >>> 14)) >>> 0) / 4294967296
  }
}

// One window tile = 4 columns x 4 floors; UVs repeat it across each facade.
function createCityWindowTexture(style: CityStyle, seed: number): THREE.CanvasTexture {
  const isDay = isLightMode.value
  const rand = seededRandom(seed)
  const c = document.createElement('canvas')
  c.width = 256
  c.height = 256
  const ctx = c.getContext('2d')
  if (ctx) {
    const wallDay = style === 'office' ? '#9fb3c8' : '#d6d0c4'
    const wallNight = style === 'office' ? '#121a2c' : '#1c1a2a'
    ctx.fillStyle = isDay ? wallDay : wallNight
    ctx.fillRect(0, 0, 256, 256)
    const cell = 64
    for (let row = 0; row < 4; row++) {
      for (let col = 0; col < 4; col++) {
        const x = col * cell
        const y = row * cell
        const pad = style === 'office' ? 6 : 14
        const wx = x + pad
        const wy = y + (style === 'office' ? 8 : 14)
        const ww = cell - pad * 2
        const wh = cell - (style === 'office' ? 16 : 26)
        if (isDay) {
          const g = ctx.createLinearGradient(wx, wy, wx + ww, wy + wh)
          g.addColorStop(0, '#bfe3ff')
          g.addColorStop(1, style === 'office' ? '#3b6ea8' : '#5b7fa6')
          ctx.fillStyle = g
        } else {
          const r = rand()
          ctx.fillStyle =
            r < 0.3 ? '#f5c77e' : r < 0.36 ? '#f3e3c3' : r < 0.42 ? '#8fb8ff' : r < 0.47 ? '#e9965a' : '#18213a'
        }
        ctx.fillRect(wx, wy, ww, wh)
        if (style !== 'office') {
          ctx.fillStyle = isDay ? '#a8a092' : '#2a2638'
          ctx.fillRect(x + 8, y + cell - 10, cell - 16, 5)
        }
      }
    }
    if (style === 'office') {
      ctx.fillStyle = isDay ? '#6b7f96' : '#0b1120'
      for (let col = 0; col <= 4; col++) ctx.fillRect(col * cell - 3, 0, 6, 256)
    }
  }
  const tex = new THREE.CanvasTexture(c)
  tex.colorSpace = THREE.SRGBColorSpace
  tex.wrapS = THREE.RepeatWrapping
  tex.wrapT = THREE.RepeatWrapping
  return tex
}

// All six shopfronts in one atlas texture (one row each), so they share a material.
function createShopfrontAtlas(signs: string[]): THREE.CanvasTexture {
  const isDay = isLightMode.value
  const rowH = 192
  const c = document.createElement('canvas')
  c.width = 512
  c.height = rowH * signs.length
  const ctx = c.getContext('2d')
  if (ctx) {
    signs.forEach((sign, i) => {
      const y0 = i * rowH
      const accent = RUKO_ACCENTS[i % RUKO_ACCENTS.length]
      ctx.fillStyle = isDay ? '#f1ece2' : '#18141f'
      ctx.fillRect(0, y0, 512, rowH)
      ctx.fillStyle = accent
      ctx.fillRect(16, y0 + 10, 480, 54)
      ctx.fillStyle = '#ffffff'
      ctx.font = '900 38px Inter, system-ui, sans-serif'
      ctx.textAlign = 'center'
      ctx.textBaseline = 'middle'
      ctx.fillText(sign, 256, y0 + 38, 460)
      const g = ctx.createLinearGradient(0, y0 + 74, 0, y0 + rowH)
      g.addColorStop(0, isDay ? '#cfe6f5' : '#ffe2a8')
      g.addColorStop(1, isDay ? '#8fb3cc' : '#d98b3a')
      ctx.fillStyle = g
      ctx.fillRect(24, y0 + 78, 464, 110)
      ctx.fillStyle = isDay ? 'rgba(30,41,59,0.35)' : 'rgba(60,30,10,0.45)'
      for (let k = 0; k < 3; k++) ctx.fillRect(40, y0 + 96 + k * 28, 200, 6)
      ctx.fillStyle = isDay ? 'rgba(30,41,59,0.55)' : 'rgba(40,20,10,0.7)'
      for (const px of [300, 372]) {
        ctx.beginPath()
        ctx.arc(px, y0 + 128, 12, 0, Math.PI * 2)
        ctx.fill()
        ctx.fillRect(px - 13, y0 + 140, 26, 48)
      }
      ctx.fillStyle = isDay ? '#64748b' : '#0d0b12'
      for (const mx of [24, 256, 484]) ctx.fillRect(mx - 2, y0 + 78, 4, 110)
    })
  }
  const tex = new THREE.CanvasTexture(c)
  tex.colorSpace = THREE.SRGBColorSpace
  return tex
}

// BoxGeometry faces are ordered +X, -X, +Y, -Y, +Z, -Z with 4 vertices each.
function facadeBoxGeometry(spec: CitySpec, wallUV: [number, number]): THREE.BufferGeometry {
  const floorH = spec.style === 'office' ? 0.85 : 1.0
  const colW = spec.style === 'office' ? 0.95 : 1.2
  const geo = new THREE.BoxGeometry(spec.w, spec.h, spec.d)
  const uv = geo.getAttribute('uv') as THREE.BufferAttribute
  const repY = Math.max(1, spec.h / (4 * floorH))
  for (let face = 0; face < 6; face++) {
    const span = face < 2 ? spec.d : spec.w
    for (let k = 0; k < 4; k++) {
      const i = face * 4 + k
      if (face === 2 || face === 3) {
        // Roof and underside sample a single wall-coloured texel.
        uv.setXY(i, wallUV[0], wallUV[1])
      } else {
        uv.setXY(i, uv.getX(i) * Math.max(1, span / (4 * colW)), uv.getY(i) * repY)
      }
    }
  }
  geo.translate(spec.x, spec.h / 2, spec.z)
  return geo
}

function colorize(geo: THREE.BufferGeometry, hex: number): THREE.BufferGeometry {
  const c = new THREE.Color(hex)
  const count = geo.getAttribute('position').count
  const arr = new Float32Array(count * 3)
  for (let i = 0; i < count; i++) {
    arr[i * 3] = c.r
    arr[i * 3 + 1] = c.g
    arr[i * 3 + 2] = c.b
  }
  geo.setAttribute('color', new THREE.BufferAttribute(arr, 3))
  return geo
}

function addMerged(group: THREE.Group, geos: THREE.BufferGeometry[], mat: THREE.Material): THREE.Mesh | null {
  if (geos.length === 0) {
    mat.dispose()
    return null
  }
  const merged = mergeGeometries(geos)
  geos.forEach((g) => g.dispose())
  const mesh = new THREE.Mesh(merged, mat)
  mesh.receiveShadow = true
  group.add(mesh)
  return mesh
}

function buildLivingCity(group: THREE.Group) {
  cityBlinkMats = []
  cityNeonMats = []
  cityFlicker = null
  const isDay = isLightMode.value
  const rand = seededRandom(2027)
  const towers = CITY_SPECS.filter((s) => s.style !== 'ruko')
  const rukos = CITY_SPECS.filter((s) => s.style === 'ruko')

  // Facades: one textured mesh per style.
  for (const style of ['office', 'apartment'] as const) {
    const specs = towers.filter((s) => s.style === style)
    const tex = createCityWindowTexture(style, style === 'office' ? 7 : 38)
    const wallUV: [number, number] = style === 'office' ? [0.004, 0.5] : [0.02, 0.98]
    addMerged(
      group,
      specs.map((s) => facadeBoxGeometry(s, wallUV)),
      new THREE.MeshStandardMaterial({
        map: tex,
        emissive: 0xffffff,
        emissiveMap: isDay ? null : tex,
        emissiveIntensity: isDay ? 0 : 0.6,
        roughness: style === 'office' ? 0.35 : 0.75,
        metalness: style === 'office' ? 0.15 : 0,
      })
    )
  }

  // Street-level lobby bands, roof parapets, AC units, water tanks, masts.
  const lobbies: THREE.BufferGeometry[] = []
  const parapets: THREE.BufferGeometry[] = []
  const acs: THREE.BufferGeometry[] = []
  const tanks: THREE.BufferGeometry[] = []
  const beacons: THREE.BufferGeometry[] = []
  const flickerSlots: THREE.Matrix4[] = []
  for (const s of towers) {
    lobbies.push(new THREE.BoxGeometry(s.w + 0.06, 0.9, s.d + 0.06).translate(s.x, 0.45, s.z))
    parapets.push(new THREE.BoxGeometry(s.w + 0.2, 0.22, s.d + 0.2).translate(s.x, s.h + 0.11, s.z))
    const acCount = 1 + Math.floor(rand() * 3)
    for (let i = 0; i < acCount; i++) {
      acs.push(
        new THREE.BoxGeometry(0.9, 0.5, 0.7).translate(
          s.x + (rand() - 0.5) * (s.w - 1.6),
          s.h + 0.25,
          s.z + (rand() - 0.5) * (s.d - 1.6)
        )
      )
    }
    if (s.style === 'apartment' || rand() < 0.5) {
      tanks.push(new THREE.CylinderGeometry(0.42, 0.42, 0.9, 12).translate(s.x - s.w / 2 + 1.0, s.h + 0.62, s.z - s.d / 2 + 1.0))
    }
    if (s.h > 7) {
      parapets.push(new THREE.CylinderGeometry(0.04, 0.06, 2.2, 6).translate(s.x + s.w / 2 - 1.0, s.h + 1.1, s.z))
      beacons.push(new THREE.SphereGeometry(0.1, 8, 6).translate(s.x + s.w / 2 - 1.0, s.h + 2.25, s.z))
    }
    if (!isDay) {
      const floorH = s.style === 'office' ? 0.85 : 1.0
      const colW = s.style === 'office' ? 0.95 : 1.2
      const floors = Math.floor((s.h - 1.2) / floorH)
      const cols = Math.floor(s.w / colW)
      for (let i = 0; i < 4; i++) {
        const fx = s.x - s.w / 2 + colW * (Math.floor(rand() * cols) + 0.5)
        const fy = 1.2 + floorH * (Math.floor(rand() * floors) + 0.5)
        flickerSlots.push(new THREE.Matrix4().makeTranslation(fx, fy, s.z + s.d / 2 + 0.03))
      }
    }
  }
  addMerged(
    group,
    lobbies,
    new THREE.MeshStandardMaterial({
      color: isDay ? 0x475569 : 0x2a1f12,
      emissive: isDay ? 0x000000 : 0xffcb80,
      emissiveIntensity: isDay ? 0 : 0.35,
      roughness: 0.4,
    })
  )
  const parapetMat = new THREE.MeshStandardMaterial({ color: isDay ? 0x64748b : 0x0c111d, roughness: 0.7 })
  addMerged(group, parapets, parapetMat)
  addMerged(group, acs, new THREE.MeshStandardMaterial({ color: isDay ? 0xe2e8f0 : 0x3a4357, roughness: 0.6 }))
  addMerged(group, tanks, new THREE.MeshStandardMaterial({ color: isDay ? 0x60a5fa : 0x2b3a55, roughness: 0.5 }))
  const beaconMat = new THREE.MeshBasicMaterial({ color: 0xff3b3b })
  if (addMerged(group, beacons, beaconMat)) cityBlinkMats.push(beaconMat)

  // Event billboard on the tower that asks for it.
  const bb = towers.find((s) => s.billboard)
  if (bb) {
    const board = new THREE.Mesh(
      new THREE.PlaneGeometry(5.2, 1.3),
      new THREE.MeshBasicMaterial({
        map: createSignBannerTexture('ELOK 2027', 'ANNUAL MEETING · XPANSION', '#2B0942', '#FFCB80'),
        toneMapped: false,
      })
    )
    board.position.set(bb.x, bb.h + 1.25, bb.z + bb.d / 2 - 0.6)
    group.add(board)
    const neonMat = new THREE.MeshBasicMaterial({ color: 0xc026d3 })
    const neonGeos = [bb.h + 1.95, bb.h + 0.55].map((y) =>
      new THREE.BoxGeometry(5.4, 0.08, 0.06).translate(bb.x, y, bb.z + bb.d / 2 - 0.6)
    )
    if (addMerged(group, neonGeos, neonMat)) cityNeonMats.push(neonMat)
    addMerged(
      group,
      [-1.8, 1.8].map((lx) => new THREE.BoxGeometry(0.1, 0.7, 0.1).translate(bb.x + lx, bb.h + 0.35, bb.z + bb.d / 2 - 0.65)),
      parapetMat.clone()
    )
  }

  // Shophouses: walls and awnings use vertex colours, shopfronts share one atlas.
  const rukoRoofMat = isDay ? 0x94a3b8 : 0x1a2132
  const rukoBodies: THREE.BufferGeometry[] = []
  const awnings: THREE.BufferGeometry[] = []
  const shops: THREE.BufferGeometry[] = []
  const uppers: THREE.BufferGeometry[] = []
  rukos.forEach((s, i) => {
    rukoBodies.push(colorize(new THREE.BoxGeometry(s.w, s.h, s.d).translate(s.x, s.h / 2, s.z), RUKO_COLORS[i % RUKO_COLORS.length]))
    rukoBodies.push(colorize(new THREE.BoxGeometry(s.w + 0.1, 0.12, s.d + 0.1).translate(s.x, s.h + 0.06, s.z), rukoRoofMat))
    const front = s.z + s.facing * (s.d / 2 + 0.02)
    const turn = s.facing === 1 ? 0 : Math.PI

    const shop = new THREE.PlaneGeometry(s.w - 0.4, 1.9)
    const uv = shop.getAttribute('uv') as THREE.BufferAttribute
    const n = rukos.length
    for (let k = 0; k < uv.count; k++) uv.setY(k, (n - 1 - i + uv.getY(k)) / n)
    shops.push(shop.rotateY(turn).translate(s.x, 1.05, front))

    const awning = new THREE.BoxGeometry(s.w - 0.2, 0.08, 0.9)
      .rotateX(s.facing * 0.18)
      .translate(s.x, 2.05, s.z + s.facing * (s.d / 2 + 0.45))
    awnings.push(colorize(awning, new THREE.Color(RUKO_ACCENTS[i % RUKO_ACCENTS.length]).getHex()))

    const lit = isDay ? 0x93c5fd : rand() < 0.65 ? 0xffd38a : 0x1b2540
    for (const wx of [-s.w / 4, s.w / 4]) {
      uppers.push(colorize(new THREE.PlaneGeometry(1.4, 0.7).rotateY(turn).translate(s.x + wx, s.h - 0.75, front + s.facing * 0.01), lit))
    }
  })
  addMerged(
    group,
    rukoBodies,
    new THREE.MeshStandardMaterial({
      vertexColors: true,
      roughness: 0.8,
      emissive: isDay ? 0x000000 : 0x2a2030,
      emissiveIntensity: isDay ? 0 : 0.4,
    })
  )
  addMerged(group, awnings, new THREE.MeshStandardMaterial({ vertexColors: true, roughness: 0.6 }))
  addMerged(
    group,
    shops,
    new THREE.MeshBasicMaterial({ map: createShopfrontAtlas(rukos.map((s) => s.sign || 'TOKO')), toneMapped: false })
  )
  addMerged(group, uppers, new THREE.MeshBasicMaterial({ vertexColors: true }))

  // Sidewalk in front of the shophouses
  const sidewalk = new THREE.Mesh(
    new THREE.BoxGeometry(52, 0.1, 2.2),
    new THREE.MeshStandardMaterial({ color: isDay ? 0xcbd5e1 : 0x1a2132, roughness: 0.85 })
  )
  sidewalk.position.set(0, 0.05, 18.2)
  sidewalk.receiveShadow = true
  group.add(sidewalk)

  if (flickerSlots.length > 0) {
    const mesh = new THREE.InstancedMesh(
      new THREE.PlaneGeometry(0.9, 0.62),
      new THREE.MeshBasicMaterial({ color: 0xffffff, toneMapped: false }),
      flickerSlots.length
    )
    const lit: boolean[] = []
    const fr = seededRandom(4242)
    flickerSlots.forEach((m, i) => {
      mesh.setMatrixAt(i, m)
      const on = fr() < 0.5
      lit.push(on)
      mesh.setColorAt(i, on ? FLICKER_WARM : FLICKER_DARK)
    })
    mesh.instanceMatrix.needsUpdate = true
    if (mesh.instanceColor) mesh.instanceColor.needsUpdate = true
    mesh.computeBoundingSphere()
    group.add(mesh)
    cityFlicker = { mesh, lit, nextAt: 0 }
  }
}

const FLICKER_WARM = new THREE.Color(0xffd38a)
const FLICKER_DARK = new THREE.Color(0x1b2540)

function animateLivingCity(t: number) {
  // Aviation beacons blink; billboard neon breathes.
  const beaconOn = t % 1.6 < 0.22
  for (const m of cityBlinkMats) m.color.setHex(beaconOn ? 0xff3b3b : 0x3a0a0a)
  const neon = 0.55 + 0.45 * Math.sin(t * 2.4)
  for (const m of cityNeonMats) m.color.setRGB(0.75 * neon + 0.2, 0.15 * neon + 0.05, 0.83 * neon + 0.15)
  if (cityFlicker && t >= cityFlicker.nextAt) {
    const f = cityFlicker
    const i = Math.floor(Math.random() * f.lit.length)
    f.lit[i] = !f.lit[i]
    f.mesh.setColorAt(i, f.lit[i] ? FLICKER_WARM : FLICKER_DARK)
    if (f.mesh.instanceColor) f.mesh.instanceColor.needsUpdate = true
    f.nextAt = t + 0.6 + Math.random() * 1.4
  }
}

// =============================================================================
// SCENE 1: REALISTIC 12-FLOOR ASTON JAMBI HOTEL & CONFERENCE CENTER
// =============================================================================
function buildGedungScene(group: THREE.Group) {
  floorPickMeshes = []
  activeAnchors = []
  poolMesh = null
  const isDay = isLightMode.value

  // Ground Plane & Jalan Sultan Agung Jambi Avenue
  const ground = new THREE.Mesh(
    new THREE.BoxGeometry(64, 0.3, 56),
    new THREE.MeshStandardMaterial({ color: isDay ? 0xdbe4ef : 0x0a101d, roughness: 0.92 })
  )
  ground.position.y = -0.15
  ground.receiveShadow = true
  group.add(ground)

  // ===========================================================================
  // UNDERGROUND BASEMENT PARKING CUTAWAY (B1: y = -2.3 .. 0.0)
  // ===========================================================================
  const b1W = 21.8
  const b1D = 15.2
  const b1H = 2.15
  const b1Floor = new THREE.Mesh(
    new THREE.BoxGeometry(b1W, 0.24, b1D),
    new THREE.MeshStandardMaterial({ color: isDay ? 0x334155 : 0x111726, roughness: 0.85 })
  )
  b1Floor.position.set(0, -b1H, 1.0)
  b1Floor.receiveShadow = true
  group.add(b1Floor)
  floorPickMeshes.push({ mesh: b1Floor, floor: 0 })

  // Concrete basement back & side retaining walls
  const b1WallMat = new THREE.MeshStandardMaterial({
    color: isDay ? 0x475569 : 0x1b2336,
    roughness: 0.8,
  })
  const b1BackWall = new THREE.Mesh(new THREE.BoxGeometry(b1W, b1H, 0.3), b1WallMat)
  b1BackWall.position.set(0, -b1H / 2, 1.0 - b1D / 2)
  group.add(b1BackWall)

  for (const sx of [-b1W / 2, b1W / 2]) {
    const b1Side = new THREE.Mesh(new THREE.BoxGeometry(0.3, b1H, b1D), b1WallMat)
    b1Side.position.set(sx, -b1H / 2, 1.0)
    group.add(b1Side)
  }

  // Clickable Translucent Cutaway Front Glass so B1 parking interior is visible from outside!
  const b1CutawayGlass = new THREE.Mesh(
    new THREE.BoxGeometry(b1W - 0.4, b1H - 0.12, 0.14),
    new THREE.MeshStandardMaterial({
      color: props.floor === 0 ? 0xf5cb5c : 0x38bdf8,
      emissive: props.floor === 0 ? 0xf5cb5c : 0x0284c7,
      emissiveIntensity: props.floor === 0 ? 0.35 : 0.14,
      transparent: true,
      opacity: 0.24,
      roughness: 0.2,
    })
  )
  b1CutawayGlass.position.set(0, -b1H / 2, 1.0 + b1D / 2)
  group.add(b1CutawayGlass)
  floorPickMeshes.push({ mesh: b1CutawayGlass, floor: 0 })

  // Yellow-black basement structural pillars & fluorescent ceiling lights inside B1
  const b1ColMat = new THREE.MeshStandardMaterial({ color: 0x64748b, roughness: 0.7 })
  const b1YellowMat = new THREE.MeshBasicMaterial({ color: 0xfacc15 })
  const b1TubeMat = new THREE.MeshBasicMaterial({ color: 0xe0f2fe })
  for (const px of [-7.8, -2.6, 2.6, 7.8]) {
    const col = new THREE.Mesh(new THREE.BoxGeometry(0.42, b1H - 0.2, 0.42), b1ColMat)
    col.position.set(px, -b1H / 2, 5.8)
    group.add(col)

    const stripe = new THREE.Mesh(new THREE.BoxGeometry(0.46, 0.28, 0.46), b1YellowMat)
    stripe.position.set(px, -b1H + 0.65, 5.8)
    group.add(stripe)

    const lightTube = new THREE.Mesh(new THREE.BoxGeometry(2.2, 0.08, 0.14), b1TubeMat)
    lightTube.position.set(px, -0.28, 6.2)
    group.add(lightTube)
  }

  // Miniature parked cars visible inside Basement B1 cutaway
  const b1CarPalette = [0xe2e8f0, 0x3b82f6, 0xef4444, 0xf59e0b, 0x10b981]
  b1CarPalette.forEach((colHex, idx) => {
    const mCar = buildCarMesh(colHex, 0x1e293b, idx % 2 === 0)
    mCar.scale.setScalar(0.72)
    mCar.position.set(-7.4 + idx * 3.6, -b1H + 0.14, 6.9)
    mCar.rotation.y = Math.PI / 2
    group.add(mCar)
  })

  // Basement Ramp Entrance Portal on Right Wing of Plaza (+X)
  const rampPortal = new THREE.Mesh(
    new THREE.BoxGeometry(3.2, 1.35, 3.6),
    new THREE.MeshStandardMaterial({ color: 0x1e293b, roughness: 0.55 })
  )
  rampPortal.position.set(10.6, 0.68, 6.2)
  group.add(rampPortal)
  floorPickMeshes.push({ mesh: rampPortal, floor: 0 })

  const rampStrip = new THREE.Mesh(
    new THREE.BoxGeometry(2.6, 0.18, 0.1),
    new THREE.MeshBasicMaterial({ color: 0x22c55e })
  )
  rampStrip.position.set(10.6, 1.24, 8.02)
  group.add(rampStrip)

  // Elevated Hotel Granite Plaza & Curved Drop-off Forecourt
  const plaza = new THREE.Mesh(
    new THREE.BoxGeometry(24.5, 0.12, 18.8),
    new THREE.MeshStandardMaterial({ color: isDay ? 0xe8edf5 : 0x1d2538, roughness: 0.78 })
  )
  plaza.position.set(0, 0.06, 1.0)
  plaza.receiveShadow = true
  group.add(plaza)

  // Drop-off Asphalt Loop right under the Grand Canopy
  const dropOffLane = new THREE.Mesh(
    new THREE.BoxGeometry(19.0, 0.05, 3.6),
    new THREE.MeshStandardMaterial({ color: isDay ? 0x64748b : 0x151b2b, roughness: 0.86 })
  )
  dropOffLane.position.set(0, 0.13, 8.2)
  dropOffLane.receiveShadow = true
  group.add(dropOffLane)

  // Main Avenue Road (+Z)
  const avenue = new THREE.Mesh(
    new THREE.BoxGeometry(64, 0.06, 6.2),
    new THREE.MeshStandardMaterial({ color: isDay ? 0x475569 : 0x12192a, roughness: 0.88 })
  )
  avenue.position.set(0, 0.03, 14.5)
  avenue.receiveShadow = true
  group.add(avenue)

  const laneMat = new THREE.MeshBasicMaterial({ color: isDay ? 0xf8fafc : 0x475569 })
  for (let x = -24; x <= 24; x += 4.6) {
    const dash = new THREE.Mesh(new THREE.BoxGeometry(2.0, 0.02, 0.14), laneMat)
    dash.position.set(x, 0.07, 14.5)
    group.add(dash)
  }

  // Surrounding neighbourhood: lit offices, apartments and shophouses (all lower than the tower)
  buildLivingCity(group)

  // Tropical Landscaping & Palm/Tree Planters around Plaza
  const planterCoords: [number, number][] = [
    [-10.4, 8.8],
    [-7.8, 10.2],
    [7.8, 10.2],
    [10.4, 8.8],
    [-11.2, 2.0],
    [11.2, 2.0],
  ]
  planterCoords.forEach(([tx, tz], i) => {
    group.add(createTreeCluster(tx, tz, i % 2 === 0 ? 1.05 : 0.88))
  })

  // Warm Bollards & Sidewalk Streetlamps
  const poleMat = new THREE.MeshStandardMaterial({ color: 0x334155, roughness: 0.55 })
  const bulbMat = new THREE.MeshBasicMaterial({ color: 0xffe4a3 })
  for (const lx of [-10.5, -5.2, 5.2, 10.5]) {
    const pole = new THREE.Mesh(new THREE.BoxGeometry(0.13, 3.1, 0.13), poleMat)
    pole.position.set(lx, 1.55, 11.2)
    group.add(pole)

    const lamp = new THREE.Mesh(new THREE.BoxGeometry(0.36, 0.24, 0.36), bulbMat)
    lamp.position.set(lx, 3.18, 11.2)
    group.add(lamp)
  }

  // ===========================================================================
  // PODIUM LEVELS (L1 LOBBY, L2 CONFERENCE CENTER/BALLROOM, L3 POOL DECK)
  // ===========================================================================
  const podW = 17.6
  const podD = 11.4
  const stoneCladMat = new THREE.MeshStandardMaterial({ color: isDay ? 0xd9dde6 : 0x2a2d3d, roughness: 0.62 })
  const darkBronzeMat = new THREE.MeshStandardMaterial({
    color: isDay ? 0x475569 : 0x1b2030,
    roughness: 0.42,
    metalness: 0.35,
  })
  const warmGlassMat = new THREE.MeshStandardMaterial({
    color: isDay ? 0x93c5fd : 0xffd592,
    emissive: isDay ? 0x3b82f6 : 0xffcb80,
    emissiveIntensity: isDay ? 0.25 : 0.72,
    roughness: 0.2,
    metalness: 0.2,
  })

  // L1 Ground Lobby Level (y = 0 .. 2.2)
  const l1Core = new THREE.Mesh(new THREE.BoxGeometry(podW, 2.2, podD), stoneCladMat)
  l1Core.position.set(0, 1.1, 0)
  l1Core.castShadow = true
  l1Core.receiveShadow = true
  group.add(l1Core)
  floorPickMeshes.push({ mesh: l1Core, floor: 1 })

  // Floor-to-ceiling glowing Lobby Glass Curtain Wall (+Z front)
  const lobbyGlass = new THREE.Mesh(new THREE.BoxGeometry(podW - 2.4, 1.75, 0.12), warmGlassMat)
  lobbyGlass.position.set(0, 1.0, podD / 2 + 0.04)
  group.add(lobbyGlass)

  // Lobby structural mullions
  for (let mx = -6.8; mx <= 6.8; mx += 2.25) {
    const mullion = new THREE.Mesh(new THREE.BoxGeometry(0.16, 2.15, 0.2), darkBronzeMat)
    mullion.position.set(mx, 1.08, podD / 2 + 0.09)
    group.add(mullion)
  }

  // GRAND CANTILEVERED DROP-OFF CANOPY (Signature Aston Jambi Feature!)
  const canopyRoof = new THREE.Mesh(
    new THREE.BoxGeometry(9.6, 0.34, 4.4),
    new THREE.MeshStandardMaterial({ color: 0x22293c, roughness: 0.4, metalness: 0.3 })
  )
  canopyRoof.position.set(0, 2.25, podD / 2 + 2.1)
  canopyRoof.castShadow = true
  group.add(canopyRoof)

  // Warm recessed soffit glow under canopy
  const canopySoffit = new THREE.Mesh(
    new THREE.BoxGeometry(8.8, 0.06, 3.8),
    new THREE.MeshBasicMaterial({ color: 0xffe4ad })
  )
  canopySoffit.position.set(0, 2.06, podD / 2 + 2.1)
  group.add(canopySoffit)

  // Subtle Aston Crimson-Gold Edge Trim on Front Canopy Fascia
  const canopyFascia = new THREE.Mesh(
    new THREE.BoxGeometry(9.65, 0.09, 0.08),
    new THREE.MeshBasicMaterial({ color: 0xdc2626 })
  )
  canopyFascia.position.set(0, 2.24, podD / 2 + 4.32)
  group.add(canopyFascia)

  // 4 Sleek Illuminated Canopy Support Pillars
  for (const px of [-4.2, -1.6, 1.6, 4.2]) {
    const col = new THREE.Mesh(new THREE.BoxGeometry(0.28, 2.18, 0.28), darkBronzeMat)
    col.position.set(px, 1.09, podD / 2 + 3.9)
    col.castShadow = true
    group.add(col)
  }

  // L2 Conference Center & Ballroom Podium (y = 2.2 .. 4.3)
  const l2Body = new THREE.Mesh(
    new THREE.BoxGeometry(podW + 0.3, 2.05, podD + 0.2),
    new THREE.MeshStandardMaterial({
      color: isDay ? 0xe2e8f0 : props.floor === 2 ? 0x3b284d : 0x2e2a3e,
      roughness: 0.58,
      emissive: !isDay && props.floor === 2 ? 0x661190 : 0x000000,
      emissiveIntensity: !isDay && props.floor === 2 ? 0.18 : 0,
    })
  )
  l2Body.position.set(0, 3.25, 0)
  l2Body.castShadow = true
  l2Body.receiveShadow = true
  group.add(l2Body)
  floorPickMeshes.push({ mesh: l2Body, floor: 2 })

  // L2 Conference Panoramic Ballroom Ribbon Windows (front & sides)
  const ballroomGlassTex = createRibbonWindowTexture(2)
  const ballroomGlassMat = new THREE.MeshStandardMaterial({
    map: ballroomGlassTex,
    emissiveMap: ballroomGlassTex,
    emissive: 0xffffff,
    emissiveIntensity: 0.82,
    roughness: 0.2,
    metalness: 0.25,
  })
  const l2FrontWin = new THREE.Mesh(new THREE.BoxGeometry(podW - 0.9, 1.38, 0.12), ballroomGlassMat)
  l2FrontWin.position.set(0, 3.25, (podD + 0.2) / 2 + 0.04)
  group.add(l2FrontWin)

  const l2BackWin = l2FrontWin.clone()
  l2BackWin.position.z = -(podD + 0.2) / 2 - 0.04
  group.add(l2BackWin)

  for (const sideX of [-1, 1]) {
    const l2SideWin = new THREE.Mesh(new THREE.BoxGeometry(0.12, 1.38, podD - 1.2), ballroomGlassMat)
    l2SideWin.position.set(sideX * ((podW + 0.3) / 2 + 0.04), 3.25, 0)
    group.add(l2SideWin)
  }

  // Podium Roof Cornice + L3 Outdoor Swimming Pool Wing Deck (y = 4.35)
  const podiumRoof = new THREE.Mesh(new THREE.BoxGeometry(podW + 0.6, 0.24, podD + 0.5), darkBronzeMat)
  podiumRoof.position.set(0, 4.38, 0)
  group.add(podiumRoof)

  // Glowing purple-gold conference accent strip around L2
  const confTrim = new THREE.Mesh(
    new THREE.BoxGeometry(podW + 0.66, 0.07, podD + 0.56),
    new THREE.MeshBasicMaterial({ color: 0x911ccb })
  )
  confTrim.position.set(0, 4.32, 0)
  group.add(confTrim)

  // Outdoor Pool Deck on Left Podium Wing (L3 Recreational Terrace!)
  const poolDeck = new THREE.Mesh(
    new THREE.BoxGeometry(3.3, 0.12, 7.6),
    new THREE.MeshStandardMaterial({ color: 0x5c4635, roughness: 0.72 })
  )
  poolDeck.position.set(-6.9, 4.54, 0.3)
  group.add(poolDeck)

  poolMesh = new THREE.Mesh(
    new THREE.BoxGeometry(2.1, 0.08, 6.2),
    new THREE.MeshStandardMaterial({
      color: 0x38bdf8,
      emissive: 0x0284c7,
      emissiveIntensity: 0.65,
      roughness: 0.15,
      metalness: 0.2,
    })
  )
  poolMesh.position.set(-6.9, 4.58, 0.3)
  group.add(poolMesh)

  // Right Podium Terrace Garden
  const gardenDeck = new THREE.Mesh(
    new THREE.BoxGeometry(3.2, 0.12, 7.6),
    new THREE.MeshStandardMaterial({ color: 0x25483a, roughness: 0.85 })
  )
  gardenDeck.position.set(6.9, 4.54, 0.3)
  group.add(gardenDeck)

  // ===========================================================================
  // SLENDER GUEST ROOM TOWER (LANTAI 3 – 11: 9 STACKED CONTEMPORARY FLOORS!)
  // ===========================================================================
  const towW = 10.6
  const towD = 7.4
  const floorH = 1.38
  const towerStartY = 4.5
  const towerWallMat = new THREE.MeshStandardMaterial({ color: isDay ? 0xedf2f7 : 0x2d3244, roughness: 0.55 })
  const finMat = new THREE.MeshStandardMaterial({
    color: isDay ? 0x94a3b8 : 0x454e66,
    roughness: 0.42,
    metalness: 0.25,
  })
  const spandrelMat = new THREE.MeshStandardMaterial({ color: isDay ? 0x64748b : 0x1c2233, roughness: 0.5 })

  // 9 Guest-Room Tower Floors (L3-L6 Putra/Laki-Laki, L7-L11 Putri/Perempuan)
  for (let fl = 3; fl <= 11; fl++) {
    const idx = fl - 3
    const yc = towerStartY + idx * floorH + floorH / 2
    const mappedRoomFloor = fl >= 7 ? 5 : 4
    const isHighlighted = (props.floor === 4 || props.floor === 5) && props.floor === mappedRoomFloor

    const floorSlab = new THREE.Mesh(
      new THREE.BoxGeometry(towW, floorH - 0.1, towD),
      isHighlighted
        ? new THREE.MeshStandardMaterial({
            color: mappedRoomFloor === 5 ? 0x4a2545 : 0x1f3054,
            emissive: mappedRoomFloor === 5 ? 0xdb2777 : 0x2563eb,
            emissiveIntensity: 0.2,
            roughness: 0.55,
          })
        : towerWallMat
    )
    floorSlab.position.set(0, yc, 0)
    floorSlab.castShadow = true
    floorSlab.receiveShadow = true
    group.add(floorSlab)
    floorPickMeshes.push({ mesh: floorSlab, floor: mappedRoomFloor })

    // Horizontal architectural spandrel band between floors
    const spandrel = new THREE.Mesh(new THREE.BoxGeometry(towW + 0.18, 0.14, towD + 0.18), spandrelMat)
    spandrel.position.set(0, yc + floorH / 2 - 0.04, 0)
    group.add(spandrel)

    // Continuous Ribbon Glass Windows (+Z front, -Z back, ±X sides)
    const winTex = createRibbonWindowTexture(fl)
    const winMat = new THREE.MeshStandardMaterial({
      map: winTex,
      emissiveMap: winTex,
      emissive: 0xffffff,
      emissiveIntensity: 0.78,
      roughness: 0.18,
      metalness: 0.3,
    })

    const wFront = new THREE.Mesh(new THREE.BoxGeometry(towW - 0.65, floorH * 0.62, 0.08), winMat)
    wFront.position.set(0, yc + 0.02, towD / 2 + 0.03)
    group.add(wFront)

    const wBack = wFront.clone()
    wBack.position.z = -towD / 2 - 0.03
    group.add(wBack)

    const wRight = new THREE.Mesh(new THREE.BoxGeometry(0.08, floorH * 0.62, towD - 0.8), winMat)
    wRight.position.set(towW / 2 + 0.03, yc + 0.02, 0)
    group.add(wRight)

    const wLeft = wRight.clone()
    wLeft.position.x = -towW / 2 - 0.03
    group.add(wLeft)
  }

  // Slender Vertical Architectural Pilaster Fins spanning the full Tower Height (L3–L11)
  const towerTotalH = 9 * floorH
  const towerMidY = towerStartY + towerTotalH / 2
  for (const fx of [-towW / 2 - 0.02, -towW * 0.22, towW * 0.22, towW / 2 + 0.02]) {
    const fFront = new THREE.Mesh(new THREE.BoxGeometry(0.28, towerTotalH + 0.4, 0.26), finMat)
    fFront.position.set(fx, towerMidY, towD / 2 + 0.08)
    group.add(fFront)

    const fBack = fFront.clone()
    fBack.position.z = -towD / 2 - 0.08
    group.add(fBack)
  }
  // Subtle vertical warm LED accent strips on tower edges
  const edgeLightMat = new THREE.MeshBasicMaterial({ color: 0xffcb80 })
  for (const ex of [-towW / 2 - 0.14, towW / 2 + 0.14]) {
    const strip = new THREE.Mesh(new THREE.BoxGeometry(0.05, towerTotalH, 0.06), edgeLightMat)
    strip.position.set(ex, towerMidY, towD / 2 + 0.12)
    group.add(strip)
  }

  // ===========================================================================
  // LANTAI 12: SKY LOUNGE TERRACE & ARCHITECTURAL CROWN WITH "ASTON" SIGNAGE
  // ===========================================================================
  const skyY = towerStartY + towerTotalH // ~16.92m
  const skySlab = new THREE.Mesh(new THREE.BoxGeometry(towW + 0.5, 0.26, towD + 0.5), darkBronzeMat)
  skySlab.position.set(0, skyY + 0.13, 0)
  group.add(skySlab)

  // L12 Panoramic Glass Sky Lounge Pavilion
  const skyLoungeGlass = new THREE.Mesh(
    new THREE.BoxGeometry(towW - 1.6, 1.55, towD - 1.6),
    new THREE.MeshStandardMaterial({
      color: 0xffd79b,
      emissive: 0xffcb80,
      emissiveIntensity: 0.72,
      roughness: 0.18,
      metalness: 0.2,
    })
  )
  skyLoungeGlass.position.set(0, skyY + 1.0, -0.25)
  group.add(skyLoungeGlass)
  floorPickMeshes.push({ mesh: skyLoungeGlass, floor: 12 })

  // Sky Lounge Perimeter Glass Balustrade (+Z open terrace edge)
  const terraceGlass = new THREE.Mesh(
    new THREE.BoxGeometry(towW + 0.1, 0.48, 0.08),
    new THREE.MeshStandardMaterial({
      color: 0x93c5fd,
      transparent: true,
      opacity: 0.38,
      roughness: 0.15,
    })
  )
  terraceGlass.position.set(0, skyY + 0.5, towD / 2 + 0.12)
  group.add(terraceGlass)

  // Architectural Overhanging Crown Roof above Sky Lounge
  const crownRoof = new THREE.Mesh(new THREE.BoxGeometry(towW + 0.7, 0.32, towD + 0.7), darkBronzeMat)
  crownRoof.position.set(0, skyY + 1.92, 0)
  group.add(crownRoof)

  // Glowing warm roof soffit under Sky Lounge overhang
  const crownGlow = new THREE.Mesh(
    new THREE.BoxGeometry(towW + 0.2, 0.05, towD + 0.2),
    new THREE.MeshBasicMaterial({ color: 0xffcb80 })
  )
  crownGlow.position.set(0, skyY + 1.74, 0)
  group.add(crownGlow)

  // Parapet Crown Wall + Illuminated "ASTON" Rooftop Signboard (+Z & -Z)
  const crownParapet = new THREE.Mesh(
    new THREE.BoxGeometry(towW * 0.82, 1.48, towD * 0.65),
    new THREE.MeshStandardMaterial({ color: 0x192030, roughness: 0.5 })
  )
  crownParapet.position.set(0, skyY + 2.75, 0)
  group.add(crownParapet)

  const astonSignTex = createAstonCrownTexture()
  const astonSignMat = new THREE.MeshStandardMaterial({
    map: astonSignTex,
    emissiveMap: astonSignTex,
    emissive: 0xffffff,
    emissiveIntensity: 0.95,
    roughness: 0.25,
  })
  const signFront = new THREE.Mesh(new THREE.PlaneGeometry(5.8, 1.45), astonSignMat)
  signFront.position.set(0, skyY + 2.78, (towD * 0.65) / 2 + 0.06)
  group.add(signFront)

  const signBack = new THREE.Mesh(new THREE.PlaneGeometry(5.8, 1.45), astonSignMat)
  signBack.position.set(0, skyY + 2.78, -(towD * 0.65) / 2 - 0.06)
  signBack.rotation.y = Math.PI
  group.add(signBack)

  // Animated Streetcars along Jalan Sultan Agung
  car1Group = buildCarMesh(0x1e293b, 0x334155, true)
  car1Group.traverse((o) => (o.castShadow = false))
  car1Group.position.set(-10, 0.05, 13.3)
  group.add(car1Group)

  car2Group = buildCarMesh(0x0f172a, 0x1e293b, false)
  car2Group.traverse((o) => (o.castShadow = false))
  car2Group.position.set(11, 0.05, 15.8)
  group.add(car2Group)

  // Logged-in participant waits at the lobby entrance, at the end of a welcome carpet.
  const myName = props.avatarName.trim()
  if (myName) {
    const meAvatar = createRobloxCharacter({
      ...OUTFIT_THEMES[props.kitOutfit],
      gender: props.avatarGender,
      scale: 0.9,
      alwaysWave: true,
      name: myName,
      phase: 0.6,
    })
    meAvatar.position.set(AVATAR_LOBBY.x, AVATAR_LOBBY.y, AVATAR_LOBBY.z)
    meAvatar.rotation.y = 0.2
    group.add(meAvatar)
    bobbingAvatars.push({ group: meAvatar, baseY: AVATAR_LOBBY.y, phase: 0.6 })

    const carpetLen = AVATAR_LOBBY.z - podD / 2 - 0.2
    const carpet = new THREE.Mesh(
      new THREE.BoxGeometry(1.7, 0.03, carpetLen),
      new THREE.MeshStandardMaterial({ color: 0x661190, roughness: 0.8 })
    )
    carpet.position.set(AVATAR_LOBBY.x, 0.165, podD / 2 + 0.2 + carpetLen / 2)
    carpet.receiveShadow = true
    group.add(carpet)
    for (const side of [-1, 1]) {
      const edge = new THREE.Mesh(
        new THREE.BoxGeometry(0.06, 0.035, carpetLen),
        new THREE.MeshBasicMaterial({ color: 0xffcb80 })
      )
      edge.position.set(AVATAR_LOBBY.x + side * 0.85, 0.17, carpet.position.z)
      group.add(edge)
    }

    const meRing = new THREE.Mesh(
      new THREE.RingGeometry(0.62, 0.78, 40),
      new THREE.MeshBasicMaterial({ color: 0xffcb80, transparent: true, opacity: 0.85, depthWrite: false })
    )
    meRing.rotation.x = -Math.PI / 2
    meRing.position.set(AVATAR_LOBBY.x, AVATAR_LOBBY.y + 0.06, AVATAR_LOBBY.z)
    group.add(meRing)
  }

  // Building Interactive Anchors: B1 Parkir, L1 Makan, L2 Ballroom, Putra (L4), Putri (L5)
  if (!props.hidePins) {
    const spaceName = props.venueData?.active_space?.name || 'Ballroom Meeting'
    activeAnchors = [
      {
        id: 'BLD_PARKIR',
        code: 'B1 · Parkir',
        title: 'Parkiran Bawah Tanah',
        sub: 'Denah Parkir Mobil, Motor & Lift',
        tag: 'BASEMENT B1',
        photoUrl: '',
        isMine: false,
        isLocked: false,
        wx: 6.4,
        wy: -0.9,
        wz: 8.7,
      },
      {
        id: 'BLD_MAKAN',
        code: 'L1 · Makan',
        title: 'Ruang Makan & Buffet',
        sub: 'Jade Restaurant · Area Lobi Lt. 1',
        tag: 'LANTAI 1',
        photoUrl: '',
        isMine: false,
        isLocked: false,
        wx: -6.8,
        wy: 1.4,
        wz: 6.3,
      },
      {
        id: 'BLD_BALLROOM',
        code: 'L2 · Ballroom',
        title: spaceName,
        sub: props.myTableLabel || 'Denah Lokasi Duduk 3D',
        tag: 'BALLROOM MEETING',
        photoUrl: activePhotoUrl.value,
        isMine: Boolean(props.myTableLabel),
        isLocked: false,
        wx: 5.8,
        wy: 3.6,
        wz: 6.2,
      },
      {
        id: 'BLD_KAMAR_PUTRA',
        code: 'Putra',
        title: 'Lantai Kamar Laki-Laki',
        sub: props.roomRevealed ? 'Denah Kamar Putra (Kamar 09–16)' : 'Denah Lantai Kamar Putra · Kunci 17.05',
        tag: 'KAMAR LAKI-LAKI',
        photoUrl: '',
        isMine: Boolean(props.roomRevealed && props.myRoomNumber && Number(props.myRoomNumber) >= 9 && Number(props.myRoomNumber) <= 16),
        isLocked: false,
        wx: -5.4,
        wy: 8.6,
        wz: 4.1,
      },
      {
        id: 'BLD_KAMAR_PUTRI',
        code: 'Putri',
        title: 'Lantai Kamar Perempuan',
        sub: props.roomRevealed ? 'Denah Kamar Putri (Kamar 01–08)' : 'Denah Lantai Kamar Putri · Kunci 17.05',
        tag: 'KAMAR PEREMPUAN',
        photoUrl: '',
        isMine: Boolean(props.roomRevealed && props.myRoomNumber && Number(props.myRoomNumber) <= 8),
        isLocked: false,
        wx: 5.4,
        wy: 13.8,
        wz: 4.1,
      },
    ]
    if (myName) {
      activeAnchors.push({
        id: AVATAR_PIN_ID,
        code: firstName(myName),
        title: `${shortDisplayName(myName, 24)} (Anda)`,
        sub: 'Lihat avatar & Starting Kit',
        tag: 'AVATAR SAYA',
        photoUrl: '',
        isMine: true,
        isLocked: false,
        wx: AVATAR_LOBBY.x,
        wy: AVATAR_LOBBY.y + 3.1,
        wz: AVATAR_LOBBY.z,
      })
    }
  }
}

// =============================================================================
// SCENE 1B: DENAH 3D PARKIRAN BAWAH TANAH (BASEMENT B1 ASTON JAMBI)
// =============================================================================
function buildParkirScene(group: THREE.Group) {
  floorPickMeshes = []
  activeAnchors = []
  const PW = 16.4
  const PD = 13.2
  const WH = 2.4

  // Basement Concrete Floor Slab
  const slab = new THREE.Mesh(
    new THREE.BoxGeometry(PW + 0.8, 0.34, PD + 0.8),
    new THREE.MeshStandardMaterial({ color: 0x161c2a, roughness: 0.88 })
  )
  slab.position.y = -0.17
  slab.receiveShadow = true
  group.add(slab)

  // Epoxy Grey Driveway Deck
  const deck = new THREE.Mesh(
    new THREE.BoxGeometry(PW, 0.05, PD),
    new THREE.MeshStandardMaterial({ color: 0x263042, roughness: 0.82 })
  )
  deck.position.y = 0.025
  deck.receiveShadow = true
  group.add(deck)

  // Retaining Concrete Walls (Back -Z, Left -X, Right +X low cut)
  const wallMat = new THREE.MeshStandardMaterial({ color: 0x334155, roughness: 0.78 })
  const backW = new THREE.Mesh(new THREE.BoxGeometry(PW, WH, 0.24), wallMat)
  backW.position.set(0, WH / 2, -PD / 2)
  group.add(backW)

  const leftW = new THREE.Mesh(new THREE.BoxGeometry(0.24, WH, PD), wallMat)
  leftW.position.set(-PW / 2, WH / 2, 0)
  group.add(leftW)

  const rightRim = new THREE.Mesh(new THREE.BoxGeometry(0.24, 0.65, PD), wallMat)
  rightRim.position.set(PW / 2, 0.32, 0)
  group.add(rightRim)

  // Glowing Basement Banner on Back Wall
  const b1BannerTex = createSignBannerTexture('BASEMENT B1 · PARKIR', 'ASTON JAMBI · AKSES LIFT KE LOBI & BALLROOM', '#0F172A', '#FACC15')
  const b1Banner = new THREE.Mesh(
    new THREE.PlaneGeometry(6.8, 1.35),
    new THREE.MeshStandardMaterial({ map: b1BannerTex, emissiveMap: b1BannerTex, emissive: 0xffffff, emissiveIntensity: 0.75 })
  )
  b1Banner.position.set(0, 1.55, -PD / 2 + 0.16)
  group.add(b1Banner)

  // LIFT LOBBY CORE (Center-Back)
  const liftBox = new THREE.Mesh(
    new THREE.BoxGeometry(3.2, 2.2, 2.0),
    new THREE.MeshStandardMaterial({ color: 0x3b1768, roughness: 0.5 })
  )
  liftBox.position.set(0, 1.1, -PD / 2 + 1.2)
  liftBox.castShadow = true
  group.add(liftBox)

  const liftDoorMat = new THREE.MeshStandardMaterial({ color: 0xcbd5e1, metalness: 0.7, roughness: 0.25 })
  for (const lx of [-0.65, 0.65]) {
    const lDoor = new THREE.Mesh(new THREE.BoxGeometry(0.95, 1.75, 0.08), liftDoorMat)
    lDoor.position.set(lx, 0.9, -PD / 2 + 2.22)
    group.add(lDoor)
  }
  const liftGlow = new THREE.Mesh(new THREE.BoxGeometry(3.3, 0.1, 0.12), new THREE.MeshBasicMaterial({ color: 0xffcb80 }))
  liftGlow.position.set(0, 2.15, -PD / 2 + 2.24)
  group.add(liftGlow)

  // DRIVEWAY RAMP (Right-Front sloping up toward Lobby Exit)
  const rampMat = new THREE.MeshStandardMaterial({ color: 0x475569, roughness: 0.85 })
  const ramp = new THREE.Mesh(new THREE.BoxGeometry(3.0, 0.18, 6.2), rampMat)
  ramp.position.set(6.3, 0.72, 2.6)
  ramp.rotation.x = -0.24
  ramp.receiveShadow = true
  group.add(ramp)

  // Green Masuk / Red Keluar Overhead Arch at Ramp
  const archMat = new THREE.MeshStandardMaterial({ color: 0x1e293b, roughness: 0.5 })
  const archTop = new THREE.Mesh(new THREE.BoxGeometry(3.4, 0.35, 0.35), archMat)
  archTop.position.set(6.3, 2.1, -0.3)
  group.add(archTop)
  const masukLight = new THREE.Mesh(new THREE.BoxGeometry(1.3, 0.14, 0.12), new THREE.MeshBasicMaterial({ color: 0x22c55e }))
  masukLight.position.set(5.6, 2.1, -0.1)
  group.add(masukLight)
  const keluarLight = new THREE.Mesh(new THREE.BoxGeometry(1.3, 0.14, 0.12), new THREE.MeshBasicMaterial({ color: 0xef4444 }))
  keluarLight.position.set(7.0, 2.1, -0.1)
  group.add(keluarLight)

  // Parking Lane Markings & Safety Pillars
  const lineMat = new THREE.MeshBasicMaterial({ color: 0xe2e8f0 })
  const vipLineMat = new THREE.MeshBasicMaterial({ color: 0xfacc15 })
  const colMat = new THREE.MeshStandardMaterial({ color: 0x64748b, roughness: 0.65 })
  const safetyMat = new THREE.MeshBasicMaterial({ color: 0xfacc15 })

  for (const px of [-4.2, 2.8]) {
    for (const pz of [-1.2, 3.6]) {
      const p = new THREE.Mesh(new THREE.BoxGeometry(0.45, WH, 0.45), colMat)
      p.position.set(px, WH / 2, pz)
      p.castShadow = true
      group.add(p)
      const band = new THREE.Mesh(new THREE.BoxGeometry(0.49, 0.32, 0.49), safetyMat)
      band.position.set(px, 0.65, pz)
      group.add(band)
    }
  }

  // VIP / DIREKSI PARKING BAYS (Near Lift, Right-Back)
  for (let i = 0; i < 3; i++) {
    const bx = 2.6 + i * 1.85
    const strip = new THREE.Mesh(new THREE.BoxGeometry(0.08, 0.02, 2.8), vipLineMat)
    strip.position.set(bx - 0.9, 0.06, -4.6)
    group.add(strip)
    if (i < 2) {
      const vipCar = buildCarMesh(i === 0 ? 0x0f172a : 0x334155, 0x1e293b, true)
      vipCar.scale.setScalar(0.82)
      vipCar.position.set(bx, 0.06, -4.6)
      vipCar.rotation.y = Math.PI / 2
      group.add(vipCar)
    }
  }

  // MAIN CAR BAYS (Center & Front Row)
  const carColors = [0xf8fafc, 0x3b82f6, 0x475569, 0xef4444, 0x10b981, 0x6366f1]
  for (let i = 0; i < 6; i++) {
    const cx = -5.0 + i * 1.85
    const lStrip = new THREE.Mesh(new THREE.BoxGeometry(0.08, 0.02, 2.9), lineMat)
    lStrip.position.set(cx - 0.9, 0.06, 4.3)
    group.add(lStrip)
    if (i !== 2 && i !== 5) {
      const car = buildCarMesh(carColors[i % carColors.length], 0x1e293b, false)
      car.scale.setScalar(0.82)
      car.position.set(cx, 0.06, 4.3)
      car.rotation.y = -Math.PI / 2
      group.add(car)
    }
  }

  // MOTORCYCLE ZONE (Left Wing -X)
  const motorPad = new THREE.Mesh(
    new THREE.BoxGeometry(3.2, 0.04, 7.6),
    new THREE.MeshStandardMaterial({ color: 0x1e3a5f, roughness: 0.75 })
  )
  motorPad.position.set(-6.2, 0.05, -1.6)
  group.add(motorPad)

  const bikeBodyMat = new THREE.MeshStandardMaterial({ color: 0x94a3b8, roughness: 0.4 })
  const bikeSeatMat = new THREE.MeshStandardMaterial({ color: 0x0f172a, roughness: 0.7 })
  for (let m = 0; m < 6; m++) {
    const mz = -4.6 + m * 1.15
    const bike = new THREE.Mesh(new THREE.BoxGeometry(1.15, 0.42, 0.32), bikeBodyMat)
    bike.position.set(-6.4, 0.32, mz)
    group.add(bike)
    const seat = new THREE.Mesh(new THREE.BoxGeometry(0.55, 0.14, 0.28), bikeSeatMat)
    seat.position.set(-6.5, 0.56, mz)
    group.add(seat)
  }

  // Directional Driveway Arrows
  const arrowMat = new THREE.MeshBasicMaterial({ color: 0xfef08a })
  for (const ax of [-2.4, 0.8, 3.6]) {
    const arr = new THREE.Mesh(new THREE.BoxGeometry(1.1, 0.02, 0.22), arrowMat)
    arr.position.set(ax, 0.06, 0.9)
    group.add(arr)
  }

  activeAnchors = [
    {
      id: 'PK_RAMP',
      code: 'RAMP',
      title: 'Ramp Masuk & Keluar',
      sub: 'Akses kendaraan dari Jalan Sultan Agung ke Basement B1',
      tag: 'BASEMENT B1',
      photoUrl: '',
      isMine: false,
      isLocked: false,
      wx: 6.3,
      wy: 2.3,
      wz: 1.5,
    },
    {
      id: 'PK_LIFT',
      code: 'LIFT',
      title: 'Lift Lobby Basement',
      sub: 'Naik langsung ke L1 Ruang Makan, L2 Ballroom & Kamar',
      tag: 'AKSES LIFT',
      photoUrl: '',
      isMine: true,
      isLocked: false,
      wx: 0,
      wy: 2.4,
      wz: -4.8,
    },
    {
      id: 'PK_VIP',
      code: 'VIP',
      title: 'Parkir VIP & Direksi',
      sub: 'Dekat pintu Lift Lobby Basement B1',
      tag: 'ZONA VIP',
      photoUrl: '',
      isMine: false,
      isLocked: false,
      wx: 4.3,
      wy: 1.5,
      wz: -4.4,
    },
    {
      id: 'PK_MOBIL',
      code: 'MOBIL',
      title: 'Area Parkir Mobil',
      sub: 'Baris parkir kendaraan roda 4 peserta',
      tag: 'ZONA MOBIL',
      photoUrl: '',
      isMine: false,
      isLocked: false,
      wx: -0.5,
      wy: 1.5,
      wz: 4.3,
    },
    {
      id: 'PK_MOTOR',
      code: 'MOTOR',
      title: 'Area Parkir Motor',
      sub: 'Sayap kiri Basement B1 dekat akses lift',
      tag: 'ZONA MOTOR',
      photoUrl: '',
      isMine: false,
      isLocked: false,
      wx: -6.2,
      wy: 1.4,
      wz: -1.5,
    },
  ]
}

// =============================================================================
// SCENE 1C: DENAH 3D RUANG MAKAN / RESTORAN (LANTAI 1 ASTON JAMBI)
// =============================================================================
function buildMakanScene(group: THREE.Group) {
  floorPickMeshes = []
  activeAnchors = []
  const RW = 15.2
  const RD = 12.6
  const WH = 3.2

  // Floor Slab & Warm Cream Marble/Parquet Dining Floor
  const slab = new THREE.Mesh(
    new THREE.BoxGeometry(RW + 0.7, 0.32, RD + 0.7),
    new THREE.MeshStandardMaterial({ color: 0x1a2235, roughness: 0.85 })
  )
  slab.position.y = -0.16
  slab.receiveShadow = true
  group.add(slab)

  const floorMesh = new THREE.Mesh(
    new THREE.BoxGeometry(RW, 0.05, RD),
    new THREE.MeshStandardMaterial({ color: 0xd6c7b2, roughness: 0.55 })
  )
  floorMesh.position.y = 0.025
  floorMesh.receiveShadow = true
  group.add(floorMesh)

  // Warm Accent Carpet Strip in Center Dining Zone
  const centerCarpet = new THREE.Mesh(
    new THREE.BoxGeometry(8.8, 0.06, 6.4),
    new THREE.MeshStandardMaterial({ color: 0x4b384c, roughness: 0.9 })
  )
  centerCarpet.position.set(0.4, 0.03, 0.6)
  group.add(centerCarpet)

  // Architectural Walls: Back Walnut Wall (-Z), Left Glass/Timber Wall (-X)
  const woodWallMat = new THREE.MeshStandardMaterial({ color: 0x6c4226, roughness: 0.6 })
  const creamWallMat = new THREE.MeshStandardMaterial({ color: 0xd9cbb8, roughness: 0.65 })
  const backW = new THREE.Mesh(new THREE.BoxGeometry(RW, WH, 0.24), woodWallMat)
  backW.position.set(0, WH / 2, -RD / 2)
  group.add(backW)

  const leftW = new THREE.Mesh(new THREE.BoxGeometry(0.24, WH, RD), creamWallMat)
  leftW.position.set(-RW / 2, WH / 2, 0)
  group.add(leftW)

  // Warm Cove LED Trim
  const coveMat = new THREE.MeshBasicMaterial({ color: 0xffcb80 })
  const backCove = new THREE.Mesh(new THREE.BoxGeometry(RW - 0.4, 0.1, 0.14), coveMat)
  backCove.position.set(0, WH - 0.1, -RD / 2 + 0.2)
  group.add(backCove)

  // Restaurant Signboard on Back Wall
  const dineSignTex = createSignBannerTexture('RUANG MAKAN · BUFFET', 'JADE RESTAURANT · LANTAI 1 LOBI', '#2B0942', '#FFCB80')
  const dineSign = new THREE.Mesh(
    new THREE.PlaneGeometry(6.4, 1.25),
    new THREE.MeshStandardMaterial({ map: dineSignTex, emissiveMap: dineSignTex, emissive: 0xffffff, emissiveIntensity: 0.72 })
  )
  dineSign.position.set(0, 2.25, -RD / 2 + 0.16)
  group.add(dineSign)

  // MAIN BUFFET COUNTER (Back Wall)
  const marbleTopMat = new THREE.MeshStandardMaterial({ color: 0xf8fafc, roughness: 0.28 })
  const counterBaseMat = new THREE.MeshStandardMaterial({ color: 0x3b2316, roughness: 0.6 })
  const silverDishMat = new THREE.MeshStandardMaterial({ color: 0xe2e8f0, metalness: 0.75, roughness: 0.2 })

  const buffetBase = new THREE.Mesh(new THREE.BoxGeometry(9.2, 0.88, 1.15), counterBaseMat)
  buffetBase.position.set(0, 0.44, -4.7)
  buffetBase.castShadow = true
  group.add(buffetBase)

  const buffetTop = new THREE.Mesh(new THREE.BoxGeometry(9.35, 0.08, 1.24), marbleTopMat)
  buffetTop.position.set(0, 0.92, -4.7)
  group.add(buffetTop)

  // 6 Chafing Dishes on Main Buffet
  for (let i = 0; i < 6; i++) {
    const dish = new THREE.Mesh(new THREE.BoxGeometry(0.88, 0.26, 0.56), silverDishMat)
    dish.position.set(-3.6 + i * 1.44, 1.09, -4.7)
    group.add(dish)
  }

  // COFFEE & TEA / PASTRY STATION (Left Wall -X)
  const coffeeBase = new THREE.Mesh(new THREE.BoxGeometry(1.15, 0.88, 5.2), counterBaseMat)
  coffeeBase.position.set(-6.3, 0.44, -0.4)
  coffeeBase.castShadow = true
  group.add(coffeeBase)

  const coffeeTop = new THREE.Mesh(new THREE.BoxGeometry(1.24, 0.08, 5.35), marbleTopMat)
  coffeeTop.position.set(-6.3, 0.92, -0.4)
  group.add(coffeeTop)

  for (const cz of [-2.0, -0.4, 1.2]) {
    const urn = new THREE.Mesh(new THREE.CylinderGeometry(0.2, 0.22, 0.45, 14), silverDishMat)
    urn.position.set(-6.3, 1.18, cz)
    group.add(urn)
  }

  // 6 ROUND DINING TABLES + CHAIRS
  const clothMat = new THREE.MeshStandardMaterial({ color: 0xf8fafc, roughness: 0.7 })
  const diningChairMat = new THREE.MeshStandardMaterial({ color: 0x5c3a24, roughness: 0.65 })
  const tableLampMat = new THREE.MeshBasicMaterial({ color: 0xffe4a8 })
  const roundCoords: [number, number][] = [
    [-2.4, -1.2],
    [1.4, -1.2],
    [-2.4, 2.4],
    [1.4, 2.4],
  ]
  roundCoords.forEach(([tx, tz]) => {
    const tbl = new THREE.Mesh(new THREE.CylinderGeometry(1.02, 1.02, 0.78, 22), clothMat)
    tbl.position.set(tx, 0.4, tz)
    tbl.castShadow = true
    group.add(tbl)
    const lamp = new THREE.Mesh(new THREE.CylinderGeometry(0.11, 0.14, 0.22, 10), tableLampMat)
    lamp.position.set(tx, 0.9, tz)
    group.add(lamp)
    for (let a = 0; a < 6; a++) {
      const ang = (a / 6) * Math.PI * 2
      const ch = new THREE.Mesh(new THREE.BoxGeometry(0.42, 0.56, 0.42), diningChairMat)
      ch.position.set(tx + Math.cos(ang) * 1.38, 0.28, tz + Math.sin(ang) * 1.38)
      ch.rotation.y = -ang
      group.add(ch)
    }
  })

  // VIP / LONG EXECUTIVE TABLE (Right Side +X)
  const vipTbl = new THREE.Mesh(new THREE.BoxGeometry(1.55, 0.78, 5.2), clothMat)
  vipTbl.position.set(5.3, 0.4, 0.6)
  vipTbl.castShadow = true
  group.add(vipTbl)

  const vipRunner = new THREE.Mesh(
    new THREE.BoxGeometry(0.48, 0.04, 5.22),
    new THREE.MeshStandardMaterial({ color: 0x661190, roughness: 0.5 })
  )
  vipRunner.position.set(5.3, 0.81, 0.6)
  group.add(vipRunner)

  for (let i = 0; i < 4; i++) {
    const cz = -1.35 + i * 1.3
    for (const sx of [-1.15, 1.15]) {
      const ch = new THREE.Mesh(new THREE.BoxGeometry(0.44, 0.58, 0.44), diningChairMat)
      ch.position.set(5.3 + sx, 0.29, cz)
      group.add(ch)
    }
  }

  // PINTU LOBI & AKSES LIFT (Front +Z)
  const lobbyDoor = new THREE.Mesh(
    new THREE.BoxGeometry(3.4, 2.2, 0.16),
    new THREE.MeshStandardMaterial({ color: 0x93c5fd, transparent: true, opacity: 0.42, roughness: 0.15 })
  )
  lobbyDoor.position.set(0, 1.1, RD / 2 - 0.1)
  group.add(lobbyDoor)

  activeAnchors = [
    {
      id: 'MK_BUFFET',
      code: 'BUFFET',
      title: 'Meja Prasmanan Utama',
      sub: 'Sarapan, makan siang & makan malam buffet',
      tag: 'RUANG MAKAN',
      photoUrl: '',
      isMine: false,
      isLocked: false,
      wx: 0,
      wy: 1.85,
      wz: -4.7,
    },
    {
      id: 'MK_KOPI',
      code: 'KOPI',
      title: 'Coffee & Tea Station',
      sub: 'Kopi, teh & kudapan coffee break',
      tag: 'STATION',
      photoUrl: '',
      isMine: false,
      isLocked: false,
      wx: -6.2,
      wy: 1.8,
      wz: -0.4,
    },
    {
      id: 'MK_MEJA',
      code: 'MEJA',
      title: 'Area Meja Peserta',
      sub: 'Meja bundar makan bersama seluruh divisi',
      tag: 'AREA MAKAN',
      photoUrl: '',
      isMine: true,
      isLocked: false,
      wx: -0.5,
      wy: 1.55,
      wz: 0.7,
    },
    {
      id: 'MK_VIP',
      code: 'VIP',
      title: 'Meja Panjang Direksi / Tamu',
      sub: 'Sayap kanan Ruang Makan Lantai 1',
      tag: 'MEJA VIP',
      photoUrl: '',
      isMine: false,
      isLocked: false,
      wx: 5.3,
      wy: 1.55,
      wz: 0.6,
    },
    {
      id: 'MK_PINTU',
      code: 'LOBI',
      title: 'Pintu Lobi & Lift',
      sub: 'Akses langsung ke Lobi Utama & Lift ke Ballroom / Kamar',
      tag: 'AKSES',
      photoUrl: '',
      isMine: false,
      isLocked: false,
      wx: 0,
      wy: 2.35,
      wz: RD / 2 - 0.2,
    },
  ]
}

function populateBallroomAnchorsAndAvatar(group: THREE.Group) {
  // COMMITTEE-ONLY LIVE ATTENDANCE OVERLAY:
  // Renders seated/standing avatars + green attended pins on every checked-in seat
  // while regular participants (who never pass attendanceOverlay) keep only their own 1 avatar.
  if (props.attendanceOverlay) {
    const byCode = new Map<string, SeatAttendanceEntry>()
    for (const entry of props.attendanceOverlay) {
      const k = (entry.seatCode || '').trim().toUpperCase()
      if (k) byCode.set(k, entry)
    }

    const attendedRingMat = new THREE.MeshStandardMaterial({
      color: 0x10b981,
      emissive: 0x10b981,
      emissiveIntensity: 0.72,
      roughness: 0.28,
    })
    const absentRingMat = new THREE.MeshStandardMaterial({
      color: 0x64748b,
      emissive: 0x334155,
      emissiveIntensity: 0.18,
      roughness: 0.65,
      transparent: true,
      opacity: 0.5,
    })
    const ringGeo = new THREE.CylinderGeometry(0.46, 0.54, 0.055, 20)

    activeAnchors = []
    OFFICIAL_USHAPE_32_SEATS.forEach((seat, idx) => {
      const code = (seat.code || `S${idx + 1}`).toUpperCase()
      const entry = byCode.get(code)
      const isAttended = Boolean(entry?.checkedIn)
      const isAssigned = Boolean(entry)
      const showPin = entry ? entry.visible !== false : true
      const displayName = entry?.fullName || seat.label || code
      const shortName = displayName.split(/\s+/)[0] || code

      if (isAttended) {
        const ring = new THREE.Mesh(ringGeo, attendedRingMat)
        ring.position.set(seat.x, 0.045, seat.z)
        group.add(ring)

        const miniAvatar = createRobloxCharacter({
          ...OUTFIT_THEMES[props.kitOutfit],
          gender: entry?.gender || 'L',
          scale: 0.44,
          alwaysWave: false,
        })
        miniAvatar.position.set(seat.x, 0.07, seat.z)
        miniAvatar.rotation.y = seat.rot + Math.PI
        group.add(miniAvatar)
        bobbingAvatars.push({ group: miniAvatar, baseY: 0.07, phase: idx * 0.45 })
      } else if (isAssigned) {
        const ring = new THREE.Mesh(ringGeo, absentRingMat)
        ring.position.set(seat.x, 0.04, seat.z)
        group.add(ring)
      }

      if (showPin) {
        activeAnchors.push({
          id: `SEAT_${code}`,
          code: isAttended ? `${code} · ${shortName}` : code,
          title: `${code} · ${displayName}`,
          sub: isAttended
            ? `Sudah Absen · ${entry?.division || 'Hadir'}`
            : isAssigned
              ? `Belum Absen · ${entry?.division || 'Peserta'}`
              : 'Standby / Tamu',
          tag: isAttended ? 'HADIR' : isAssigned ? 'BELUM ABSEN' : 'STANDBY',
          photoUrl: '',
          isMine: false,
          isLocked: false,
          isAttended,
          isAbsent: !isAttended,
          wx: seat.x,
          wy: isAttended ? 1.52 : 1.08,
          wz: seat.z,
        })
      }
    })
    return
  }

  const space = props.venueData?.active_space
  const tables = props.venueData?.seating_tables || []
  const myTblNorm = normalizeLabel(props.myTableLabel)
  const mySeatMatch = (props.myTableLabel || '').match(/\b(D0[1-6]|L(?:0[1-9]|10)|R0[1-9]|OP01|P0[1-5]|MC01)\b/i)
  const mySeatCode = mySeatMatch ? mySeatMatch[1]!.toUpperCase() : ''
  const OFFICIAL_PIN_POSITIONS: Record<string, { x: number; y: number; z: number }> = {
    P_STAGE: { x: 0, y: 2.35, z: -10.1 },
    P_MC: { x: -5.5, y: 1.85, z: -8.05 },
    P_OPR: { x: 3.65, y: 1.85, z: -7.55 },
    P_KIRI_A: { x: -4.25, y: 1.85, z: -3.4 },
    P_KIRI_B: { x: -4.25, y: 1.85, z: 2.0 },
    P_KANAN_A: { x: 4.25, y: 1.85, z: -3.0 },
    P_KANAN_B: { x: 4.25, y: 1.85, z: 2.0 },
    P_DEPAN: { x: 0, y: 1.85, z: 6.55 },
    P_PANITIA: { x: -1.2, y: 1.85, z: 9.65 },
  }

  const rawPins =
    space?.pins && space.pins.length > 0
      ? space.pins
      : [
          {
            id: 'P_DEPAN',
            code: 'D1–D6',
            title: 'Baris Manajemen',
            sub: 'D01 Gia · D02 Sabirin · D03 Yusuf · D04 Dedy · D05 Pandi · D06 Rohima',
            zone: 'U-Shape Depan',
            table_label: 'U-Shape Depan · D03',
            x: 0,
            y: 1.85,
            z: 6.55,
          },
          {
            id: 'P_OPR',
            code: 'OP01',
            title: 'Meja Operator & Equalizer',
            sub: 'OP01 Zidhan · Equalizer ASTON',
            zone: 'Depan Kanan',
            table_label: 'Meja Operator · OP01',
            x: 3.65,
            y: 1.85,
            z: -7.55,
          },
        ]

  activeAnchors = rawPins.map((p) => {
    const tblMatch = tables.find((t) => normalizeLabel(t.table_label) === normalizeLabel(p.table_label))
    const isMine = !mySeatCode && Boolean(myTblNorm && normalizeLabel(p.table_label) === myTblNorm)
    const countTxt = p.sub || (tblMatch?.members?.length ? `${tblMatch.members.length} peserta` : p.zone || 'Area Ballroom')
    const mapped = space?.layout_type === 'ushape' || !space?.layout_type ? OFFICIAL_PIN_POSITIONS[p.id] : undefined
    return {
      id: p.id,
      code: p.code,
      title: isMine ? `${p.title} (Anda)` : p.title,
      sub: countTxt,
      tag: p.zone || space?.floor_label || 'BALLROOM',
      photoUrl: activePhotoUrl.value,
      isMine,
      isLocked: false,
      wx: mapped ? mapped.x : p.x,
      wy: mapped ? mapped.y : p.y || 1.9,
      wz: mapped ? mapped.z : p.z,
    }
  })

  const exactSeat = mySeatCode ? OFFICIAL_USHAPE_32_SEATS.find((s) => s.code === mySeatCode) : undefined
  if (exactSeat) {
    const seatCode = exactSeat.code || mySeatCode
    activeAnchors.unshift({
      id: `MY_SEAT_${seatCode}`,
      code: seatCode,
      title: `Kursi Anda · ${seatCode}`,
      sub: `${exactSeat.label || 'Peserta'} · ${props.myTableLabel || 'Ballroom U-Shape'}`,
      tag: 'POSISI ANDA',
      photoUrl: activePhotoUrl.value,
      isMine: true,
      isLocked: false,
      wx: exactSeat.x,
      wy: 1.95,
      wz: exactSeat.z,
    })

    const ring = new THREE.Mesh(
      new THREE.CylinderGeometry(0.56, 0.64, 0.06, 24),
      new THREE.MeshStandardMaterial({
        color: 0xffcb80,
        emissive: 0xffcb80,
        emissiveIntensity: 0.72,
        roughness: 0.25,
      })
    )
    ring.position.set(exactSeat.x, 0.05, exactSeat.z)
    group.add(ring)

    const outfit = OUTFIT_THEMES[props.kitOutfit]
    const miniAvatar = createRobloxCharacter({
      ...outfit,
      gender: props.avatarGender,
      scale: 0.5,
      alwaysWave: true,
    })
    miniAvatar.position.set(exactSeat.x, 0.08, exactSeat.z)
    miniAvatar.rotation.y = exactSeat.rot + Math.PI
    group.add(miniAvatar)
    bobbingAvatars.push({ group: miniAvatar, baseY: 0.08, phase: 0 })
    return
  }

  const mineAnchor = activeAnchors.find((a) => a.isMine)
  if (mineAnchor) {
    const ring = new THREE.Mesh(
      new THREE.CylinderGeometry(0.68, 0.76, 0.06, 24),
      new THREE.MeshStandardMaterial({
        color: 0xffcb80,
        emissive: 0xffcb80,
        emissiveIntensity: 0.65,
        roughness: 0.25,
      })
    )
    // Stand beside the seat line: outside the arm for side tables, behind the head/back table otherwise.
    const isCenterTable = Math.abs(mineAnchor.wx) < 2
    const offsetX = isCenterTable
      ? mineAnchor.wx
      : mineAnchor.wx >= 0
        ? Math.min(5.2, mineAnchor.wx + 0.85)
        : Math.max(-5.2, mineAnchor.wx - 0.85)
    const offsetZ = isCenterTable ? (mineAnchor.wz < 0 ? mineAnchor.wz - 1.75 : mineAnchor.wz + 1.4) : mineAnchor.wz
    ring.position.set(offsetX, 0.05, offsetZ)
    group.add(ring)

    const outfit = OUTFIT_THEMES[props.kitOutfit]
    const miniAvatar = createRobloxCharacter({
      ...outfit,
      gender: props.avatarGender,
      scale: 0.54,
      alwaysWave: true,
    })
    miniAvatar.position.set(offsetX, 0.08, offsetZ)
    miniAvatar.rotation.y = Math.atan2(-offsetX, -offsetZ)
    group.add(miniAvatar)
    bobbingAvatars.push({ group: miniAvatar, baseY: 0.08, phase: 0 })
  }
}

// Ballroom seat plan: one slot per participant chair, driven by venue seat_capacity.
interface SeatSlot {
  code?: string
  label?: string
  color?: number
  x: number
  z: number
  /** Y rotation so the chair's front (local -Z) faces its table. */
  rot: number
  /** Distance from the chair to the notepad laid on the table in front of it. */
  pad: number
}

const BALLROOM_DEFAULT_SEATS = 32
const BALLROOM_MAX_SEATS = 48
const USHAPE_MAX_SEATS = 41

const SEAT_COL_MGMT = 0x8b6b1e // Manajemen (Yusuf)
const SEAT_COL_FHC = 0x2563eb  // Finance & Human Capital
const SEAT_COL_MS = 0x1e7a44   // Marketing & Sales
const SEAT_COL_OPS = 0xc2571a  // Operational
const SEAT_COL_STAFF = 0x3f4756 // Panitia, tamu, standby

// Official 32-seat U-Shape 2D/3D Ballroom layout (Spacious RW=16.8 x RD=22.8, zero chair overlap!)
const OFFICIAL_USHAPE_32_SEATS: SeatSlot[] = (() => {
  const out: SeatSlot[] = []
  // D01-D06: Bottom U-Shape bar facing stage (-Z), left to right (spacing 1.20)
  const dMeta: [string, string, number][] = [
    ['D01', 'Gia', SEAT_COL_FHC],
    ['D02', 'Sabirin', SEAT_COL_FHC],
    ['D03', 'Yusuf', SEAT_COL_MGMT],
    ['D04', 'Dedy', SEAT_COL_OPS],
    ['D05', 'Pandi', SEAT_COL_MS],
    ['D06', 'Rohima', SEAT_COL_MS],
  ]
  dMeta.forEach(([code, label, color], idx) => {
    const x = -3.0 + idx * 1.2
    out.push({ code, label, color, x, z: 6.55, rot: 0, pad: 0.92 })
  })

  // L01-L10: Left wing (L01 bottom -> L10 top near MC01), facing right (+X) (spacing 1.08)
  const lMeta: [string, string, number][] = [
    ['L01', 'Tri', SEAT_COL_FHC],
    ['L02', 'Dea', SEAT_COL_FHC],
    ['L03', 'Kiki', SEAT_COL_OPS],
    ['L04', 'Shalsa', SEAT_COL_OPS],
    ['L05', 'Handika', SEAT_COL_OPS],
    ['L06', 'Panji', SEAT_COL_OPS],
    ['L07', 'Dicka', SEAT_COL_OPS],
    ['L08', 'Gilang', SEAT_COL_OPS],
    ['L09', 'Fajar', SEAT_COL_OPS],
    ['L10', 'Padel', SEAT_COL_OPS],
  ]
  lMeta.forEach(([code, label, color], idx) => {
    const z = 4.15 - idx * 1.08
    out.push({ code, label, color, x: -4.25, z, rot: -Math.PI / 2, pad: 0.92 })
  })

  // R01-R09: Right wing (R01 bottom -> R09 top near Operator OP01), facing left (-X) (spacing 1.16)
  const rMeta: [string, string, number][] = [
    ['R01', 'Faridah', SEAT_COL_MS],
    ['R02', 'Melisa', SEAT_COL_MS],
    ['R03', 'Widi', SEAT_COL_MS],
    ['R04', 'Gendis', SEAT_COL_MS],
    ['R05', 'Putri', SEAT_COL_OPS],
    ['R06', 'Sekar', SEAT_COL_OPS],
    ['R07', 'Adam', SEAT_COL_OPS],
    ['R08', 'Ardian', SEAT_COL_OPS],
    ['R09', 'Sukirman', SEAT_COL_OPS],
  ]
  rMeta.forEach(([code, label, color], idx) => {
    const z = 4.15 - idx * 1.16
    out.push({ code, label, color, x: 4.25, z, rot: Math.PI / 2, pad: 0.92 })
  })

  // MC01: Standby MC front-left near left screen (plenty of clearance from L10)
  out.push({ code: 'MC01', label: 'Standby MC', color: SEAT_COL_STAFF, x: -5.5, z: -8.05, rot: Math.PI, pad: 0.68 })

  // OP01: Meja Operator front-right near Equalizer ASTON (Zidhan)
  out.push({ code: 'OP01', label: 'Zidhan', color: SEAT_COL_STAFF, x: 3.65, z: -7.35, rot: 0, pad: 0.68 })

  // P01-P05: Panitia & Tamu back-bottom row facing stage (-Z) (spacing 1.30)
  ;[
    ['P01', 'Ari'],
    ['P02', 'Adinda'],
    ['P03', 'Willy'],
    ['P04', 'Tamu 1'],
    ['P05', 'Tamu 2'],
  ].forEach(([code, label], idx) => {
    const x = -3.8 + idx * 1.3
    out.push({ code, label, color: SEAT_COL_STAFF, x, z: 9.65, rot: 0, pad: 0.85 })
  })

  return out
})()

function resolveSeatCount(): number {
  const raw = Number(props.venueData?.active_space?.seat_capacity)
  if (!Number.isFinite(raw) || raw <= 0) return BALLROOM_DEFAULT_SEATS
  return Math.min(BALLROOM_MAX_SEATS, Math.max(4, Math.round(raw)))
}

function faceToward(x: number, z: number, tx: number, tz: number): number {
  return Math.atan2(-(tx - x), -(tz - z))
}

function spread(count: number, from: number, to: number): number[] {
  if (count <= 0) return []
  return Array.from({ length: count }, (_, i) => from + ((to - from) * (i + 0.5)) / count)
}

// U-shape: matches the official 32-seat layout by default, scaling cleanly if operator adjusts capacity.
function planUShapeSeats(total: number): SeatSlot[] {
  if (total === 32) return OFFICIAL_USHAPE_32_SEATS
  if (total < 32) return OFFICIAL_USHAPE_32_SEATS.slice(0, total)
  const n = Math.min(total, USHAPE_MAX_SEATS)
  const extra = n - 32
  const out = [...OFFICIAL_USHAPE_32_SEATS]
  for (let i = 0; i < extra; i++) {
    out.push({
      x: 2.2 + i * 0.85,
      z: 6.95,
      rot: 0,
      pad: 0.75,
      color: SEAT_COL_STAFF,
    })
  }
  return out
}

const ROUND_TABLE_CENTERS: [number, number][] = [
  [-2.8, -3.2],
  [2.8, -3.2],
  [-2.8, 0.9],
  [2.8, 0.9],
  [-2.8, 5.0],
  [2.8, 5.0],
]

function planRoundTables(total: number): { cx: number; cz: number; seats: number }[] {
  const tableCount = Math.min(ROUND_TABLE_CENTERS.length, Math.max(1, Math.ceil(total / 6)))
  const base = Math.floor(total / tableCount)
  const extra = total % tableCount
  return ROUND_TABLE_CENTERS.slice(0, tableCount).map(([cx, cz], i) => {
    // An odd last table sits centred instead of hugging one side.
    const lone = tableCount % 2 === 1 && i === tableCount - 1
    return { cx: lone ? 0 : cx, cz, seats: base + (i < extra ? 1 : 0) }
  })
}

function planClassRows(total: number): { rz: number; left: number; right: number }[] {
  const perRow = total > 40 ? 10 : 8
  const rows = Math.min(6, Math.ceil(total / perRow))
  const out: { rz: number; left: number; right: number }[] = []
  let remaining = total
  for (let r = 0; r < rows; r++) {
    const k = Math.min(perRow, remaining)
    remaining -= k
    out.push({ rz: -3.4 + r * 2.0, left: Math.ceil(k / 2), right: Math.floor(k / 2) })
  }
  return out
}

// One draw call per chair part, however many seats the room has.
function addInstancedChairs(group: THREE.Group, seats: SeatSlot[], isDay: boolean) {
  if (seats.length === 0) return

  const box = (w: number, h: number, d: number, x: number, y: number, z: number) =>
    new THREE.BoxGeometry(w, h, d).translate(x, y, z)

  const frameParts = [
    box(0.46, 0.05, 0.46, 0, 0.46, 0),
    box(0.46, 0.05, 0.04, 0, 1.02, 0.21),
    box(0.46, 0.035, 0.03, 0, 0.62, 0.21),
  ]
  for (const lx of [-0.2, 0.2]) {
    frameParts.push(box(0.04, 0.46, 0.04, lx, 0.23, -0.2))
    frameParts.push(box(0.04, 1.02, 0.04, lx, 0.51, 0.21))
  }
  const frameGeo = mergeGeometries(frameParts)
  frameParts.forEach((g) => g.dispose())

  const cushionParts = [box(0.43, 0.07, 0.42, 0, 0.52, -0.01), box(0.38, 0.32, 0.035, 0, 0.8, 0.19)]
  const cushionGeo = mergeGeometries(cushionParts)
  cushionParts.forEach((g) => g.dispose())

  const frameMat = new THREE.MeshStandardMaterial({
    color: 0xd4a94f,
    roughness: 0.38,
    metalness: 0.28,
  })
  const hasCustomColors = seats.some((s) => typeof s.color === 'number')
  const defaultCushionHex = isDay ? 0x6d28a8 : 0x5b1a8a
  const cushionMat = new THREE.MeshStandardMaterial({
    color: hasCustomColors ? 0xffffff : defaultCushionHex,
    roughness: 0.72,
  })
  const padMat = new THREE.MeshStandardMaterial({ color: 0xf8fafc, roughness: 0.6 })

  const frames = new THREE.InstancedMesh(frameGeo, frameMat, seats.length)
  const cushions = new THREE.InstancedMesh(cushionGeo, cushionMat, seats.length)
  const pads = new THREE.InstancedMesh(new THREE.BoxGeometry(0.3, 0.02, 0.4), padMat, seats.length)

  const m = new THREE.Matrix4()
  const q = new THREE.Quaternion()
  const up = new THREE.Vector3(0, 1, 0)
  const pos = new THREE.Vector3()
  const one = new THREE.Vector3(1, 1, 1)
  const tmpColor = new THREE.Color()
  seats.forEach((s, i) => {
    q.setFromAxisAngle(up, s.rot)
    m.compose(pos.set(s.x, 0, s.z), q, one)
    frames.setMatrixAt(i, m)
    cushions.setMatrixAt(i, m)
    if (hasCustomColors) {
      tmpColor.setHex(s.color ?? defaultCushionHex)
      cushions.setColorAt(i, tmpColor)
    }
    m.compose(pos.set(s.x - Math.sin(s.rot) * s.pad, 0.855, s.z - Math.cos(s.rot) * s.pad), q, one)
    pads.setMatrixAt(i, m)
  })
  if (hasCustomColors && cushions.instanceColor) {
    cushions.instanceColor.needsUpdate = true
  }
  for (const mesh of [frames, cushions, pads]) {
    mesh.instanceMatrix.needsUpdate = true
    mesh.computeBoundingSphere()
    group.add(mesh)
  }
  frames.castShadow = true
  cushions.castShadow = true
}

function addBanquetTable(
  group: THREE.Group,
  w: number,
  d: number,
  x: number,
  z: number,
  clothMat: THREE.Material,
  skirtMat: THREE.Material
) {
  const skirt = new THREE.Mesh(new THREE.BoxGeometry(w, 0.8, d), skirtMat)
  skirt.position.set(x, 0.4, z)
  skirt.castShadow = true
  skirt.receiveShadow = true
  group.add(skirt)

  const cloth = new THREE.Mesh(new THREE.BoxGeometry(w + 0.04, 0.05, d + 0.04), clothMat)
  cloth.position.set(x, 0.82, z)
  cloth.receiveShadow = true
  group.add(cloth)
}

function createBallroomCarpetTexture(): THREE.CanvasTexture {
  const c = document.createElement('canvas')
  c.width = 512
  c.height = 672
  const ctx = c.getContext('2d')
  if (ctx) {
    ctx.fillStyle = '#2a2744'
    ctx.fillRect(0, 0, c.width, c.height)
    const cell = 64
    for (let y = 0; y < c.height; y += cell) {
      for (let x = 0; x < c.width; x += cell) {
        const cx = x + cell / 2
        const cy = y + cell / 2
        ctx.fillStyle = (x / cell + y / cell) % 2 === 0 ? '#312d52' : '#2d2a4b'
        ctx.fillRect(x, y, cell, cell)
        ctx.strokeStyle = '#4a4380'
        ctx.lineWidth = 2
        ctx.beginPath()
        ctx.moveTo(cx, y + 8)
        ctx.lineTo(x + cell - 8, cy)
        ctx.lineTo(cx, y + cell - 8)
        ctx.lineTo(x + 8, cy)
        ctx.closePath()
        ctx.stroke()
        ctx.fillStyle = '#a8843f'
        ctx.beginPath()
        ctx.arc(cx, cy, 3.2, 0, Math.PI * 2)
        ctx.fill()
      }
    }
    // Woven border band around the whole room.
    ctx.strokeStyle = '#5b1a8a'
    ctx.lineWidth = 22
    ctx.strokeRect(11, 11, c.width - 22, c.height - 22)
    ctx.strokeStyle = '#a8843f'
    ctx.lineWidth = 3
    ctx.strokeRect(26, 26, c.width - 52, c.height - 52)
  }
  const tex = new THREE.CanvasTexture(c)
  tex.colorSpace = THREE.SRGBColorSpace
  return tex
}

function createProjectorSlideTexture(eyebrow: string, title: string, sub: string): THREE.CanvasTexture {
  const c = document.createElement('canvas')
  c.width = 1024
  c.height = 576
  const ctx = c.getContext('2d')
  if (ctx) {
    const bg = ctx.createLinearGradient(0, 0, c.width, c.height)
    bg.addColorStop(0, '#2B0942')
    bg.addColorStop(0.6, '#4a0f6e')
    bg.addColorStop(1, '#661190')
    ctx.fillStyle = bg
    ctx.fillRect(0, 0, c.width, c.height)

    ctx.fillStyle = 'rgba(255, 203, 128, 0.12)'
    ctx.beginPath()
    ctx.arc(c.width - 120, 110, 220, 0, Math.PI * 2)
    ctx.fill()

    ctx.fillStyle = '#FFCB80'
    ctx.fillRect(84, 150, 120, 8)

    ctx.textAlign = 'left'
    ctx.textBaseline = 'alphabetic'
    ctx.fillStyle = '#FFCB80'
    ctx.font = '800 34px Inter, system-ui, sans-serif'
    ctx.fillText(eyebrow, 84, 128)

    ctx.fillStyle = '#FFFFFF'
    ctx.font = '900 132px Inter, system-ui, sans-serif'
    ctx.fillText(title, 78, 300)

    ctx.fillStyle = '#FFCB80'
    ctx.font = '900 64px Inter, system-ui, sans-serif'
    ctx.fillText(sub, 84, 392)

    ctx.fillStyle = 'rgba(255, 255, 255, 0.7)'
    ctx.font = '600 28px Inter, system-ui, sans-serif'
    ctx.fillText('Ballroom ASTON · Lantai 2', 84, 500)
  }
  const tex = new THREE.CanvasTexture(c)
  tex.colorSpace = THREE.SRGBColorSpace
  return tex
}

// Two fast-fold projector screens either side of the stage, each lit by a ceiling projector.
function addTwinProjectorScreens(group: THREE.Group, RD: number, WH: number) {
  const slideMat = new THREE.MeshBasicMaterial({
    map: createProjectorSlideTexture('ANNUAL MEETING', 'ELOK 2027', 'XPANSION'),
    toneMapped: false,
  })
  const frameMat = new THREE.MeshStandardMaterial({ color: 0x111827, roughness: 0.6 })
  const projectorMat = new THREE.MeshStandardMaterial({ color: 0xe5e7eb, roughness: 0.45 })
  const lensMat = new THREE.MeshBasicMaterial({ color: 0xfff7e0 })
  const beamMat = new THREE.MeshBasicMaterial({
    color: 0xfff1cf,
    transparent: true,
    opacity: 0.07,
    blending: THREE.AdditiveBlending,
    depthWrite: false,
    side: THREE.DoubleSide,
  })

  const SW = 4.2
  const SH = 2.36
  const SY = 2.45
  const SZ = -RD / 2 + 1.15

  for (const side of [-1, 1]) {
    const sx = side * 4.95
    const yaw = -side * 0.2
    const screen = new THREE.Group()
    screen.position.set(sx, 0, SZ)
    screen.rotation.y = yaw

    const frame = new THREE.Mesh(new THREE.BoxGeometry(SW + 0.18, SH + 0.18, 0.06), frameMat)
    frame.position.set(0, SY, -0.04)
    frame.castShadow = true
    screen.add(frame)

    const surface = new THREE.Mesh(new THREE.PlaneGeometry(SW, SH), slideMat)
    surface.position.set(0, SY, 0)
    screen.add(surface)

    for (const lx of [-(SW / 2 + 0.04), SW / 2 + 0.04]) {
      const leg = new THREE.Mesh(new THREE.BoxGeometry(0.06, SY + SH / 2 + 0.1, 0.06), frameMat)
      leg.position.set(lx, (SY + SH / 2 + 0.1) / 2, -0.08)
      screen.add(leg)
      const foot = new THREE.Mesh(new THREE.BoxGeometry(0.08, 0.05, 0.7), frameMat)
      foot.position.set(lx, 0.025, -0.08)
      screen.add(foot)
    }
    group.add(screen)

    // Ceiling projector aimed at the screen centre.
    const lens = new THREE.Vector3(side * 2.4, WH - 0.42, -0.6)
    const proj = new THREE.Group()
    proj.position.copy(lens)
    const body = new THREE.Mesh(new THREE.BoxGeometry(0.46, 0.16, 0.4), projectorMat)
    body.position.z = 0.2
    proj.add(body)
    const rod = new THREE.Mesh(new THREE.BoxGeometry(0.05, 0.34, 0.05), frameMat)
    rod.position.set(0, 0.25, 0.2)
    proj.add(rod)
    const lensMesh = new THREE.Mesh(new THREE.CylinderGeometry(0.06, 0.06, 0.05, 12), lensMat)
    lensMesh.rotation.x = Math.PI / 2
    lensMesh.position.z = -0.01
    proj.add(lensMesh)
    const target = new THREE.Vector3(sx, SY, SZ)
    proj.lookAt(target)
    proj.rotateY(Math.PI)
    group.add(proj)

    // Light beam: a pyramid from the lens to the four screen corners.
    const right = new THREE.Vector3(Math.cos(yaw), 0, -Math.sin(yaw)).multiplyScalar(SW / 2)
    const upV = new THREE.Vector3(0, SH / 2, 0)
    const centre = new THREE.Vector3(sx, SY, SZ).addScaledVector(
      new THREE.Vector3(Math.sin(yaw), 0, Math.cos(yaw)),
      0.02
    )
    const corners = [
      centre.clone().sub(right).add(upV),
      centre.clone().add(right).add(upV),
      centre.clone().add(right).sub(upV),
      centre.clone().sub(right).sub(upV),
    ]
    const verts: number[] = []
    for (let i = 0; i < 4; i++) {
      const a = corners[i]
      const b = corners[(i + 1) % 4]
      verts.push(lens.x, lens.y, lens.z, a.x, a.y, a.z, b.x, b.y, b.z)
    }
    const beamGeo = new THREE.BufferGeometry()
    beamGeo.setAttribute('position', new THREE.Float32BufferAttribute(verts, 3))
    const beam = new THREE.Mesh(beamGeo, beamMat)
    beam.renderOrder = 2
    group.add(beam)
  }

  // Stage riser + lectern (left side) between the twin screens, branded backdrop on the wall behind.
  const riser = new THREE.Mesh(
    new THREE.BoxGeometry(4.6, 0.26, 1.9),
    new THREE.MeshStandardMaterial({ color: 0x3b1768, roughness: 0.7 })
  )
  riser.position.set(0, 0.13, -RD / 2 + 1.15)
  riser.receiveShadow = true
  riser.castShadow = true
  group.add(riser)

  const riserEdge = new THREE.Mesh(
    new THREE.BoxGeometry(4.64, 0.04, 0.05),
    new THREE.MeshBasicMaterial({ color: 0xffcb80 })
  )
  riserEdge.position.set(0, 0.24, -RD / 2 + 2.11)
  group.add(riserEdge)

  const lectern = new THREE.Mesh(
    new THREE.BoxGeometry(0.62, 1.12, 0.46),
    new THREE.MeshStandardMaterial({ color: 0x5a3720, roughness: 0.55 })
  )
  lectern.position.set(-1.55, 0.26 + 0.56, -RD / 2 + 1.15)
  lectern.castShadow = true
  group.add(lectern)

  const lecternLogo = new THREE.Mesh(
    new THREE.PlaneGeometry(0.5, 0.18),
    new THREE.MeshBasicMaterial({ color: 0xffcb80 })
  )
  lecternLogo.position.set(-1.55, 1.06, -RD / 2 + 1.39)
  group.add(lecternLogo)

  const backdrop = new THREE.Mesh(
    new THREE.PlaneGeometry(3.8, 0.92),
    new THREE.MeshBasicMaterial({
      map: createSignBannerTexture('ELOK 2027', 'ANNUAL MEETING · XPANSION', '#2B0942', '#FFCB80'),
      toneMapped: false,
    })
  )
  backdrop.position.set(0, 3.05, -RD / 2 + 0.16)
  group.add(backdrop)
}

function buildProceduralBallroom(group: THREE.Group, layout: 'ushape' | 'round' | 'class') {
  const RW = 16.8
  const RD = 22.8
  const WH = 4.4
  const isDay = isLightMode.value

  const plinth = new THREE.Mesh(
    new THREE.BoxGeometry(RW + 0.8, 0.34, RD + 0.8),
    new THREE.MeshStandardMaterial({ color: 0x1a2235, roughness: 0.85 })
  )
  plinth.position.y = -0.17
  plinth.receiveShadow = true
  group.add(plinth)

  // Patterned ballroom carpet: one textured plane instead of dozens of tile meshes.
  const carpet = new THREE.Mesh(
    new THREE.PlaneGeometry(RW, RD),
    new THREE.MeshStandardMaterial({ map: createBallroomCarpetTexture(), roughness: 0.92 })
  )
  carpet.rotation.x = -Math.PI / 2
  carpet.position.y = 0.02
  carpet.receiveShadow = true
  group.add(carpet)

  // Front Walnut Wood Panel Wall (-Z)
  const woodA = new THREE.MeshStandardMaterial({ color: 0x7c4d2b, roughness: 0.62 })
  const woodB = new THREE.MeshStandardMaterial({ color: 0x6c4122, roughness: 0.65 })
  for (let i = 0; i < 10; i++) {
    const panel = new THREE.Mesh(new THREE.BoxGeometry(1.66, WH, 0.28), i % 2 === 0 ? woodA : woodB)
    panel.position.set(-RW / 2 + 0.84 + i * 1.68, WH / 2, -RD / 2)
    panel.castShadow = true
    panel.receiveShadow = true
    group.add(panel)
  }

  const coveMat = new THREE.MeshBasicMaterial({ color: 0xffcb80 })
  const frontCove = new THREE.Mesh(new THREE.BoxGeometry(RW - 0.3, 0.11, 0.16), coveMat)
  frontCove.position.set(0, WH - 0.08, -RD / 2 + 0.2)
  group.add(frontCove)

  addTwinProjectorScreens(group, RD, WH)

  // Right Wall (+X): Cream Geometric Acoustic Panels + Lattice Columns + 2 Dark Wood Double Doors
  const creamPanelMat = new THREE.MeshStandardMaterial({ color: 0xc6a782, roughness: 0.65 })
  const latticeMat = new THREE.MeshStandardMaterial({ color: 0xdfd1bc, roughness: 0.55 })
  for (let j = 0; j < 10; j++) {
    const isLattice = j === 1 || j === 5 || j === 8
    const rPanel = new THREE.Mesh(new THREE.BoxGeometry(0.28, WH, 2.26), isLattice ? latticeMat : creamPanelMat)
    rPanel.position.set(RW / 2, WH / 2, -RD / 2 + 1.14 + j * 2.28)
    rPanel.castShadow = true
    group.add(rPanel)
  }

  const rightCove = new THREE.Mesh(new THREE.BoxGeometry(0.16, 0.11, RD - 0.3), coveMat)
  rightCove.position.set(RW / 2 - 0.2, WH - 0.08, 0)
  group.add(rightCove)

  const doorWoodMat = new THREE.MeshStandardMaterial({ color: 0x4a2b18, roughness: 0.55 })
  for (const dz of [-3.2, 4.2]) {
    const dblDoor = new THREE.Mesh(new THREE.BoxGeometry(0.12, 2.95, 2.1), doorWoodMat)
    dblDoor.position.set(RW / 2 - 0.16, 1.48, dz)
    group.add(dblDoor)
  }

  const rimMat = new THREE.MeshStandardMaterial({ color: 0x2b344c, roughness: 0.75 })
  const leftRim = new THREE.Mesh(new THREE.BoxGeometry(0.24, 0.52, RD), rimMat)
  leftRim.position.set(-RW / 2, 0.26, 0)
  group.add(leftRim)

  const frontRim = new THREE.Mesh(new THREE.BoxGeometry(RW, 0.36, 0.24), rimMat)
  frontRim.position.set(0, 0.18, RD / 2)
  group.add(frontRim)

  // Standby MC desk (MC01) front-left + Operator desk (OP01) & Equalizer ASTON front-right
  const deskMat = new THREE.MeshStandardMaterial({ color: 0x191c25, roughness: 0.78 })
  const mcDesk = new THREE.Mesh(new THREE.BoxGeometry(1.3, 0.8, 0.66), deskMat)
  mcDesk.position.set(-5.5, 0.4, -7.32)
  mcDesk.castShadow = true
  group.add(mcDesk)

  const opDesk = new THREE.Mesh(new THREE.BoxGeometry(1.75, 0.8, 0.7), deskMat)
  opDesk.position.set(3.65, 0.4, -8.12)
  opDesk.castShadow = true
  group.add(opDesk)
  const laptop = new THREE.Mesh(
    new THREE.BoxGeometry(0.48, 0.28, 0.03),
    new THREE.MeshBasicMaterial({ color: 0x93c5fd })
  )
  laptop.position.set(3.65, 0.94, -8.12)
  laptop.rotation.x = -0.25
  group.add(laptop)

  // Equalizer ASTON console right next to Operator on front-right
  const eqRack = new THREE.Mesh(
    new THREE.BoxGeometry(1.25, 0.95, 0.58),
    new THREE.MeshStandardMaterial({ color: 0x262936, roughness: 0.65 })
  )
  eqRack.position.set(5.75, 0.48, -8.35)
  eqRack.castShadow = true
  group.add(eqRack)

  const clothMat = new THREE.MeshStandardMaterial({ color: 0xf3efe6, roughness: 0.82 })
  const skirtMat = new THREE.MeshStandardMaterial({ color: isDay ? 0x4c1d95 : 0x2b1145, roughness: 0.8 })
  const seatCount = resolveSeatCount()
  let seats: SeatSlot[] = []

  if (layout === 'ushape') {
    // Spacious Open-top U-Shape (opening faces stage -Z):
    // Left arm (L01-L10), Right arm (R01-R09), Bottom bar (D01-D06), Back Panitia & Tamu table (P01-P05)
    for (let s = 0; s < 5; s++) {
      const tz = -4.95 + s * 2.28
      addBanquetTable(group, 1.15, 2.26, -3.05, tz, clothMat, skirtMat)
      addBanquetTable(group, 1.15, 2.26, 3.05, tz, clothMat, skirtMat)
    }
    for (const bx of [-2.35, 0, 2.35]) {
      addBanquetTable(group, 2.34, 1.12, bx, 5.35, clothMat, skirtMat)
    }
    // Panitia & Tamu table behind U-Shape (P01-P05)
    addBanquetTable(group, 6.8, 0.95, -1.2, 8.65, clothMat, skirtMat)
    seats = planUShapeSeats(seatCount)
  } else if (layout === 'round') {
    for (const t of planRoundTables(seatCount)) {
      const skirt = new THREE.Mesh(new THREE.CylinderGeometry(1.15, 1.15, 0.8, 32), skirtMat)
      skirt.position.set(t.cx, 0.4, t.cz)
      skirt.castShadow = true
      group.add(skirt)
      const cloth = new THREE.Mesh(new THREE.CylinderGeometry(1.18, 1.18, 0.05, 32), clothMat)
      cloth.position.set(t.cx, 0.82, t.cz)
      group.add(cloth)
      const centerpiece = new THREE.Mesh(
        new THREE.CylinderGeometry(0.12, 0.16, 0.34, 12),
        new THREE.MeshStandardMaterial({ color: 0xffcb80, roughness: 0.35 })
      )
      centerpiece.position.set(t.cx, 1.02, t.cz)
      group.add(centerpiece)
      for (let a = 0; a < t.seats; a++) {
        const ang = (a / t.seats) * Math.PI * 2 + Math.PI / 2
        const x = t.cx + Math.cos(ang) * 1.62
        const z = t.cz + Math.sin(ang) * 1.62
        seats.push({ x, z, rot: faceToward(x, z, t.cx, t.cz), pad: 0.78 })
      }
    }
  } else {
    for (const row of planClassRows(seatCount)) {
      for (const [cx, count] of [
        [-2.6, row.left],
        [2.6, row.right],
      ] as const) {
        if (count === 0) continue
        addBanquetTable(group, 3.8, 0.86, cx, row.rz, clothMat, skirtMat)
        spread(count, cx - 1.9, cx + 1.9).forEach((x) => {
          const z = row.rz + 0.84
          seats.push({ x, z, rot: faceToward(x, z, x, row.rz), pad: 0.7 })
        })
      }
    }
  }

  addInstancedChairs(group, seats, isDay)
}

function buildBallroomScene(group: THREE.Group) {
  floorPickMeshes = []
  const space = props.venueData?.active_space
  const layout = space?.layout_type || 'ushape'

  if (space?.source_type === 'GLB' && space.model_url) {
    const plinth = new THREE.Mesh(
      new THREE.BoxGeometry(15.6, 0.3, 18.2),
      new THREE.MeshStandardMaterial({ color: 0x182032, roughness: 0.85 })
    )
    plinth.position.y = -0.15
    plinth.receiveShadow = true
    group.add(plinth)

    populateBallroomAnchorsAndAvatar(group)

    const token = ++glbLoadToken
    glbLoading.value = true
    const loader = new GLTFLoader()
    loader.load(
      space.model_url,
      (gltf) => {
        if (token !== glbLoadToken || props.mode !== 'ballroom' || !worldRoot) return
        glbLoading.value = false
        const model = gltf.scene
        const box = new THREE.Box3().setFromObject(model)
        const size = new THREE.Vector3()
        box.getSize(size)
        const maxHoriz = Math.max(size.x, size.z, 0.001)
        const scale = 14.2 / maxHoriz
        model.scale.setScalar(scale)

        const scaledBox = new THREE.Box3().setFromObject(model)
        const scaledCenter = new THREE.Vector3()
        scaledBox.getCenter(scaledCenter)
        model.position.x -= scaledCenter.x
        model.position.z -= scaledCenter.z
        model.position.y -= scaledBox.min.y

        model.traverse((child) => {
          const m = child as THREE.Mesh
          if (m.isMesh) {
            m.castShadow = true
            m.receiveShadow = true
          }
        })
        group.add(model)
      },
      undefined,
      () => {
        if (token !== glbLoadToken) return
        glbLoading.value = false
        buildProceduralBallroom(group, layout)
      }
    )
    return
  }

  glbLoading.value = false
  buildProceduralBallroom(group, layout)
  populateBallroomAnchorsAndAvatar(group)
}

function getFloorRooms(floorNum: number): (VenueHotelRoom & { x: number; z: number; isSuite: boolean })[] {
  const allRooms = props.venueData?.hotel_rooms || []
  const targetFloor = floorNum >= 3 && floorNum <= 5 ? floorNum : 5
  const filtered = allRooms.filter((r) => r.floor_num === targetFloor)

  const list: VenueHotelRoom[] =
    filtered.length > 0
      ? filtered
      : targetFloor === 3
        ? [{ room_number: '17', floor_num: 3, bed_type: 'Suite', locked: !props.roomRevealed }]
        : Array.from({ length: 8 }, (_, idx) => {
            const num = targetFloor === 5 ? idx + 1 : idx + 9
            return {
              room_number: String(num).padStart(2, '0'),
              floor_num: targetFloor,
              locked: !props.roomRevealed,
            }
          })

  if (list.length === 1) {
    return [{ ...list[0], x: 0, z: -1.1, isSuite: true }]
  }

  const slotCoords: [number, number][] = [
    [-5.25, -3.1],
    [-1.75, -3.1],
    [1.75, -3.1],
    [5.25, -3.1],
    [-5.25, 3.1],
    [-1.75, 3.1],
    [1.75, 3.1],
    [5.25, 3.1],
  ]
  return list.slice(0, 8).map((rm, idx) => ({
    ...rm,
    x: slotCoords[idx]?.[0] ?? 0,
    z: slotCoords[idx]?.[1] ?? 0,
    isSuite: (rm.bed_type || '').toLowerCase().includes('suite'),
  }))
}

// =============================================================================
// SCENE 3: CONTEMPORARY ASTON JAMBI HOTEL ROOMS (SUPERIOR, DELUXE, SUITE)
// =============================================================================
function buildKamarScene(group: THREE.Group) {
  floorPickMeshes = []
  doorPivots = []
  const activeFloor = props.floor >= 3 && props.floor <= 5 ? props.floor : 5
  const rooms = getFloorRooms(activeFloor)
  const isSingleSuiteFloor = rooms.length === 1 && rooms[0].isSuite

  const FW = isSingleSuiteFloor ? 9.2 : 14.4
  const FD = isSingleSuiteFloor ? 7.6 : 9.8
  const WH = 1.82

  // Architectural floorplan slab
  const slab = new THREE.Mesh(
    new THREE.BoxGeometry(FW + 0.65, 0.32, FD + 0.65),
    new THREE.MeshStandardMaterial({ color: 0x182032, roughness: 0.85 })
  )
  slab.position.y = -0.16
  slab.receiveShadow = true
  group.add(slab)

  // Central Luxury Hotel Corridor Carpet (Distinct accent per floor: Putri vs Putra vs Suite)
  const isPutriFloor = activeFloor === 5
  const isPutraFloor = activeFloor === 4
  const corridorHex = isPutriFloor ? 0x4c2448 : isPutraFloor ? 0x1e2e52 : 0x342847
  const corridor = new THREE.Mesh(
    new THREE.BoxGeometry(FW, 0.05, isSingleSuiteFloor ? 1.9 : 2.35),
    new THREE.MeshStandardMaterial({ color: corridorHex, roughness: 0.9 })
  )
  corridor.position.set(0, 0.025, isSingleSuiteFloor ? 2.65 : 0)
  corridor.receiveShadow = true
  group.add(corridor)

  // Illuminated Floor Gender Zone Sign & Lift Lobby Marker at Corridor End (-X)
  const zoneTitle = isPutriFloor
    ? 'LANTAI KAMAR PUTRI'
    : isPutraFloor
      ? 'LANTAI KAMAR PUTRA'
      : 'LANTAI SUITE · KELUARGA'
  const zoneSub = isPutriFloor
    ? 'KHUSUS PEREMPUAN · LANTAI 5'
    : isPutraFloor
      ? 'KHUSUS LAKI-LAKI · LANTAI 4'
      : 'KAMAR SUITE · LANTAI 3'
  const zoneAccent = isPutriFloor ? '#F472B6' : isPutraFloor ? '#38BDF8' : '#FFCB80'
  const zoneSignTex = createSignBannerTexture(zoneTitle, zoneSub, '#111827', zoneAccent)
  const zoneSign = new THREE.Mesh(
    new THREE.PlaneGeometry(3.8, 0.85),
    new THREE.MeshStandardMaterial({
      map: zoneSignTex,
      emissiveMap: zoneSignTex,
      emissive: 0xffffff,
      emissiveIntensity: 0.72,
    })
  )
  zoneSign.position.set(0, WH + 0.48, -FD / 2 + 0.14)
  group.add(zoneSign)

  // Elevator Lobby Core Accent on Left Corridor Wall (-X)
  const elevMat = new THREE.MeshStandardMaterial({
    color: 0xcbd5e1,
    metalness: 0.65,
    roughness: 0.25,
  })
  const elevDoor = new THREE.Mesh(new THREE.BoxGeometry(0.1, 1.5, 1.4), elevMat)
  elevDoor.position.set(-FW / 2 + 0.14, 0.78, isSingleSuiteFloor ? 2.65 : 0)
  group.add(elevDoor)

  // Outer Low-Cut Architectural Facade Walls
  const outerWallMat = new THREE.MeshStandardMaterial({ color: 0x2c3448, roughness: 0.68 })
  const backWall = new THREE.Mesh(new THREE.BoxGeometry(FW, WH, 0.18), outerWallMat)
  backWall.position.set(0, WH / 2, -FD / 2)
  group.add(backWall)

  const frontLowWall = new THREE.Mesh(new THREE.BoxGeometry(FW, WH * 0.46, 0.18), outerWallMat)
  frontLowWall.position.set(0, WH * 0.23, FD / 2)
  group.add(frontLowWall)

  for (const sx of [-FW / 2, FW / 2]) {
    const sideW = new THREE.Mesh(new THREE.BoxGeometry(0.18, WH, FD), outerWallMat)
    sideW.position.set(sx, WH / 2, 0)
    group.add(sideW)
  }

  // Contemporary Interior Material Palette (Aston Jambi)
  const partWallMat = new THREE.MeshStandardMaterial({ color: 0xe6dfd3, roughness: 0.68 })
  const parquetMat = new THREE.MeshStandardMaterial({ color: 0xb89066, roughness: 0.62 })
  const parquetMineMat = new THREE.MeshStandardMaterial({
    color: 0xe2bc88,
    emissive: 0xffcb80,
    emissiveIntensity: 0.12,
    roughness: 0.52,
  })
  const rugMat = new THREE.MeshStandardMaterial({ color: 0x4b4658, roughness: 0.92 })
  const sheetMat = new THREE.MeshStandardMaterial({ color: 0xf8fafc, roughness: 0.72 })
  const pillowMat = new THREE.MeshStandardMaterial({ color: 0xffffff, roughness: 0.65 })
  const runnerMat = new THREE.MeshStandardMaterial({ color: 0x661190, roughness: 0.6 })
  const walnutMat = new THREE.MeshStandardMaterial({ color: 0x563520, roughness: 0.55 })
  const paddedHeadMat = new THREE.MeshStandardMaterial({ color: 0x8f7a68, roughness: 0.75 })
  const tvMat = new THREE.MeshStandardMaterial({
    color: 0x0f172a,
    emissive: 0x1e293b,
    emissiveIntensity: 0.45,
    roughness: 0.2,
  })
  const chairFabMat = new THREE.MeshStandardMaterial({ color: 0x334155, roughness: 0.75 })
  const sofaMat = new THREE.MeshStandardMaterial({ color: 0x645b72, roughness: 0.8 })
  const curtainMat = new THREE.MeshStandardMaterial({ color: 0xd6cbb8, roughness: 0.85 })
  const frostedGlassMat = new THREE.MeshStandardMaterial({
    color: 0xcbe7f8,
    transparent: true,
    opacity: 0.48,
    roughness: 0.18,
  })
  const tileBathMat = new THREE.MeshStandardMaterial({ color: 0xd8dce3, roughness: 0.42 })
  const lampGlowMat = new THREE.MeshBasicMaterial({ color: 0xffe4a8 })
  const skylineTex = createSkylineWindowTexture()
  const windowGlassMat = new THREE.MeshStandardMaterial({
    map: skylineTex,
    emissiveMap: skylineTex,
    emissive: 0xffffff,
    emissiveIntensity: 0.65,
    roughness: 0.15,
  })

  activeAnchors = []

  rooms.forEach((rm) => {
    const pinId = `R${rm.room_number}`
    const isMine = Boolean(
      props.roomRevealed &&
        (rm.is_mine || (props.myRoomNumber && rm.room_number === props.myRoomNumber))
    )
    const isLocked = !props.roomRevealed || rm.locked
    const isSuite = rm.isSuite || isSingleSuiteFloor
    const bedLower = (rm.bed_type || '').toLowerCase()
    const isKingOrDeluxe = bedLower.includes('king') || bedLower.includes('extra') || bedLower.includes('deluxe')

    const rw = isSuite ? 8.2 : 3.42
    const rd = isSuite ? 5.1 : 3.55
    const northSide = rm.z <= 0

    // Warm Parquet Floor
    const floorPad = new THREE.Mesh(
      new THREE.BoxGeometry(rw, 0.05, rd),
      isMine && !isLocked ? parquetMineMat : parquetMat
    )
    floorPad.position.set(rm.x, 0.03, rm.z)
    floorPad.receiveShadow = true
    group.add(floorPad)

    // Left & Right Suite Partition Walls
    for (const px of [rm.x - rw / 2, rm.x + rw / 2]) {
      const pWall = new THREE.Mesh(new THREE.BoxGeometry(0.11, WH * 0.94, rd), partWallMat)
      pWall.position.set(px, WH * 0.47, rm.z)
      pWall.castShadow = true
      group.add(pWall)
    }

    // Corridor Partition + Hinged 3D Hotel Door
    const doorZ = northSide ? rm.z + rd / 2 : rm.z - rd / 2
    const doorOffsetX = isSuite ? -2.2 : -0.68
    const leftSegW = Math.max(0.2, rw / 2 + doorOffsetX - 0.44)
    const rightSegW = Math.max(0.2, rw / 2 - doorOffsetX - 0.44)

    const cWallL = new THREE.Mesh(new THREE.BoxGeometry(leftSegW, WH * 0.94, 0.12), partWallMat)
    cWallL.position.set(rm.x - rw / 2 + leftSegW / 2, WH * 0.47, doorZ)
    group.add(cWallL)

    const cWallR = new THREE.Mesh(new THREE.BoxGeometry(rightSegW, WH * 0.94, 0.12), partWallMat)
    cWallR.position.set(rm.x + rw / 2 - rightSegW / 2, WH * 0.47, doorZ)
    group.add(cWallR)

    const hingeGroup = new THREE.Group()
    hingeGroup.position.set(rm.x + doorOffsetX - 0.42, 0, doorZ)
    const doorHex = isLocked ? 0x382636 : isMine ? 0xffcb80 : 0x5c3820
    const doorMesh = new THREE.Mesh(
      new THREE.BoxGeometry(0.84, WH * 0.88, 0.09),
      new THREE.MeshStandardMaterial({
        color: doorHex,
        emissive: isMine && !isLocked ? 0xffcb80 : isLocked ? 0xef4444 : 0x000000,
        emissiveIntensity: isMine && !isLocked ? 0.25 : isLocked ? 0.12 : 0,
        roughness: 0.48,
      })
    )
    doorMesh.position.set(0.42, WH * 0.44, 0)
    doorMesh.castShadow = true
    hingeGroup.add(doorMesh)
    group.add(hingeGroup)

    const swingDir = northSide ? -1 : 1
    doorPivots.push({
      roomNum: rm.room_number,
      pivot: hingeGroup,
      dir: swingDir,
      isOpen: () => {
        if (isLocked || !props.roomDoorOpen) return false
        if (props.selectedPinId) return props.selectedPinId === pinId
        return isMine
      },
    })

    if (isLocked) {
      // Frosted privacy cover while locked before 17.05 WIB
      const privacyRoof = new THREE.Mesh(
        new THREE.BoxGeometry(rw - 0.08, 0.08, rd - 0.08),
        new THREE.MeshStandardMaterial({
          color: 0x171e30,
          roughness: 0.4,
          transparent: true,
          opacity: 0.93,
        })
      )
      privacyRoof.position.set(rm.x, WH * 0.86, rm.z)
      group.add(privacyRoof)
    } else if (isSuite) {
      // =====================================================================
      // FULL ASTON SUITE INTERIOR (Bedroom + Living Room + Dining + Bathtub!)
      // =====================================================================
      // Wide Panoramic City Window on Outer Back Wall (-Z) with Curtains
      const suiteWin = new THREE.Mesh(new THREE.BoxGeometry(6.4, 1.24, 0.07), windowGlassMat)
      suiteWin.position.set(rm.x, 1.05, rm.z - rd / 2 + 0.08)
      group.add(suiteWin)
      for (const cx of [rm.x - 3.35, rm.x + 3.35]) {
        const drape = new THREE.Mesh(new THREE.BoxGeometry(0.42, 1.48, 0.14), curtainMat)
        drape.position.set(cx, 0.94, rm.z - rd / 2 + 0.14)
        group.add(drape)
      }

      // Wood-Slat Room Divider between Bedroom (Left) & Living Room (Right)
      for (let s = 0; s < 5; s++) {
        const slat = new THREE.Mesh(new THREE.BoxGeometry(0.08, WH * 0.86, 0.12), walnutMat)
        slat.position.set(rm.x - 0.15, WH * 0.43, rm.z - 1.4 + s * 0.48)
        group.add(slat)
      }

      // LEFT ZONE: Master King Bedroom
      const bedRug = new THREE.Mesh(new THREE.BoxGeometry(2.8, 0.03, 2.3), rugMat)
      bedRug.position.set(rm.x - 2.2, 0.06, rm.z - 0.85)
      group.add(bedRug)

      const kingBed = new THREE.Mesh(new THREE.BoxGeometry(1.78, 0.38, 1.85), sheetMat)
      kingBed.position.set(rm.x - 2.2, 0.25, rm.z - 1.05)
      kingBed.castShadow = true
      group.add(kingBed)

      const runner = new THREE.Mesh(new THREE.BoxGeometry(1.8, 0.05, 0.45), runnerMat)
      runner.position.set(rm.x - 2.2, 0.46, rm.z - 0.45)
      group.add(runner)

      for (const px of [-0.42, 0.42]) {
        const pil = new THREE.Mesh(new THREE.BoxGeometry(0.62, 0.14, 0.34), pillowMat)
        pil.position.set(rm.x - 2.2 + px, 0.5, rm.z - 1.72)
        group.add(pil)
      }

      const hb = new THREE.Mesh(new THREE.BoxGeometry(2.4, 0.88, 0.12), paddedHeadMat)
      hb.position.set(rm.x - 2.2, 0.52, rm.z - 2.02)
      group.add(hb)

      const hbGlow = new THREE.Mesh(new THREE.BoxGeometry(2.2, 0.05, 0.06), lampGlowMat)
      hbGlow.position.set(rm.x - 2.2, 0.98, rm.z - 1.98)
      group.add(hbGlow)

      // RIGHT ZONE: Living Room (Large L-Sofa, Coffee Table, TV Console & Small Dining Set)
      const livRug = new THREE.Mesh(new THREE.BoxGeometry(3.1, 0.03, 2.6), rugMat)
      livRug.position.set(rm.x + 2.0, 0.06, rm.z - 0.7)
      group.add(livRug)

      const sofaMain = new THREE.Mesh(new THREE.BoxGeometry(2.15, 0.48, 0.82), sofaMat)
      sofaMain.position.set(rm.x + 2.2, 0.28, rm.z - 1.65)
      sofaMain.castShadow = true
      group.add(sofaMain)

      const sofaBack = new THREE.Mesh(new THREE.BoxGeometry(2.15, 0.42, 0.18), sofaMat)
      sofaBack.position.set(rm.x + 2.2, 0.65, rm.z - 2.0)
      group.add(sofaBack)

      const coffeeTbl = new THREE.Mesh(new THREE.BoxGeometry(1.15, 0.32, 0.65), walnutMat)
      coffeeTbl.position.set(rm.x + 2.15, 0.2, rm.z - 0.65)
      group.add(coffeeTbl)

      // Long Work/Media Console + Flat-Screen TV
      const mediaDesk = new THREE.Mesh(new THREE.BoxGeometry(2.2, 0.55, 0.42), walnutMat)
      mediaDesk.position.set(rm.x + 2.15, 0.31, rm.z + 0.55)
      group.add(mediaDesk)

      const suiteTV = new THREE.Mesh(new THREE.BoxGeometry(1.25, 0.68, 0.06), tvMat)
      suiteTV.position.set(rm.x + 2.15, 1.0, rm.z + 0.62)
      group.add(suiteTV)

      // Small Dining Table + 2 Chairs near entrance
      const dineTbl = new THREE.Mesh(new THREE.CylinderGeometry(0.48, 0.48, 0.62, 16), walnutMat)
      dineTbl.position.set(rm.x + 2.6, 0.34, rm.z + 1.65)
      group.add(dineTbl)

      // EN-SUITE LUXURY BATHROOM WITH BATHTUB (Front-Left Corner)
      const bathFloor = new THREE.Mesh(new THREE.BoxGeometry(2.3, 0.06, 1.65), tileBathMat)
      bathFloor.position.set(rm.x - 2.8, 0.05, rm.z + 1.65)
      group.add(bathFloor)

      const bathGlass = new THREE.Mesh(new THREE.BoxGeometry(0.06, 1.38, 1.55), frostedGlassMat)
      bathGlass.position.set(rm.x - 1.66, 0.72, rm.z + 1.65)
      group.add(bathGlass)

      // Freestanding White Bathtub
      const tubOuter = new THREE.Mesh(new THREE.BoxGeometry(1.45, 0.48, 0.78), pillowMat)
      tubOuter.position.set(rm.x - 3.0, 0.28, rm.z + 1.82)
      group.add(tubOuter)
      const tubWater = new THREE.Mesh(
        new THREE.BoxGeometry(1.25, 0.05, 0.58),
        new THREE.MeshBasicMaterial({ color: 0x7dd3fc })
      )
      tubWater.position.set(rm.x - 3.0, 0.51, rm.z + 1.82)
      group.add(tubWater)
    } else {
      // =====================================================================
      // SUPERIOR (24m²) & DELUXE (36m²) CONTEMPORARY ASTON JAMBI ROOMS
      // =====================================================================
      const dir = northSide ? -1 : 1 // Outer window wall direction
      const outerZ = rm.z + dir * (rd / 2 - 0.12)

      // Wide Picture Window on Outer Wall + Left/Right Curtains (North rooms show full window, South rooms low-cut for clear camera view)
      if (northSide) {
        const winPane = new THREE.Mesh(new THREE.BoxGeometry(2.25, 1.16, 0.07), windowGlassMat)
        winPane.position.set(rm.x, 1.0, outerZ)
        group.add(winPane)
        for (const cx of [-1.25, 1.25]) {
          const drape = new THREE.Mesh(new THREE.BoxGeometry(0.32, 1.44, 0.14), curtainMat)
          drape.position.set(rm.x + cx, 0.9, outerZ + 0.06)
          group.add(drape)
        }
      }

      // Soft Area Rug under Bed Zone
      const areaRug = new THREE.Mesh(new THREE.BoxGeometry(2.15, 0.025, 1.78), rugMat)
      areaRug.position.set(rm.x + 0.35, 0.06, rm.z + dir * 0.42)
      group.add(areaRug)

      // Padded Headboard against Right Partition Wall (+X) with warm recessed glow!
      const hbX = rm.x + rw / 2 - 0.18
      const headBoard = new THREE.Mesh(new THREE.BoxGeometry(0.12, 0.82, 1.92), paddedHeadMat)
      headBoard.position.set(hbX, 0.48, rm.z + dir * 0.42)
      group.add(headBoard)

      const hbLight = new THREE.Mesh(new THREE.BoxGeometry(0.05, 0.05, 1.76), lampGlowMat)
      hbLight.position.set(hbX - 0.05, 0.92, rm.z + dir * 0.42)
      group.add(hbLight)

      // Bedside Lamp Glow
      const lamp = new THREE.Mesh(new THREE.CylinderGeometry(0.09, 0.11, 0.18, 10), lampGlowMat)
      lamp.position.set(hbX - 0.18, 0.56, rm.z + dir * 1.26)
      group.add(lamp)

      // Beds: King (Deluxe / King) OR Twin 2 Single Beds (Superior Twin)
      if (isKingOrDeluxe) {
        const mattress = new THREE.Mesh(new THREE.BoxGeometry(1.56, 0.36, 1.44), sheetMat)
        mattress.position.set(rm.x + 0.65, 0.22, rm.z + dir * 0.42)
        mattress.castShadow = true
        group.add(mattress)

        const runner = new THREE.Mesh(new THREE.BoxGeometry(0.42, 0.04, 1.46), runnerMat)
        runner.position.set(rm.x + 0.12, 0.41, rm.z + dir * 0.42)
        group.add(runner)

        for (const pz of [-0.34, 0.34]) {
          const pillow = new THREE.Mesh(new THREE.BoxGeometry(0.3, 0.13, 0.52), pillowMat)
          pillow.position.set(rm.x + 1.22, 0.45, rm.z + dir * 0.42 + pz)
          group.add(pillow)
        }

        // Deluxe Lounge Armchair / Small Sofa near the Wide Window!
        const armchair = new THREE.Mesh(new THREE.BoxGeometry(0.56, 0.44, 0.56), sofaMat)
        armchair.position.set(rm.x - 0.92, 0.26, rm.z + dir * 1.22)
        armchair.castShadow = true
        group.add(armchair)
      } else {
        // 2 Single / Twin Beds
        for (const bz of [-0.46, 0.46]) {
          const mattress = new THREE.Mesh(new THREE.BoxGeometry(1.52, 0.34, 0.72), sheetMat)
          mattress.position.set(rm.x + 0.66, 0.21, rm.z + dir * 0.42 + bz)
          mattress.castShadow = true
          group.add(mattress)

          const runner = new THREE.Mesh(new THREE.BoxGeometry(0.36, 0.04, 0.74), runnerMat)
          runner.position.set(rm.x + 0.15, 0.39, rm.z + dir * 0.42 + bz)
          group.add(runner)

          const pillow = new THREE.Mesh(new THREE.BoxGeometry(0.28, 0.12, 0.48), pillowMat)
          pillow.position.set(rm.x + 1.22, 0.42, rm.z + dir * 0.42 + bz)
          group.add(pillow)
        }
      }

      // Long Work Desk + Chair + Wall-Mounted Flat-Screen TV facing the Bed (Left Partition Wall -X!)
      const deskX = rm.x - rw / 2 + 0.32
      const desk = new THREE.Mesh(new THREE.BoxGeometry(0.42, 0.56, 1.56), walnutMat)
      desk.position.set(deskX, 0.31, rm.z + dir * 0.36)
      desk.castShadow = true
      group.add(desk)

      const deskChair = new THREE.Mesh(new THREE.BoxGeometry(0.36, 0.44, 0.36), chairFabMat)
      deskChair.position.set(deskX + 0.42, 0.24, rm.z + dir * 0.2)
      group.add(deskChair)

      const tvPanel = new THREE.Mesh(new THREE.BoxGeometry(0.06, 0.64, 0.98), tvMat)
      tvPanel.position.set(rm.x - rw / 2 + 0.1, 1.02, rm.z + dir * 0.42)
      group.add(tvPanel)

      // Minibar / Mini-Fridge + Coffee/Tea Station near Entrance Corridor
      const minibar = new THREE.Mesh(new THREE.BoxGeometry(0.44, 0.72, 0.48), walnutMat)
      minibar.position.set(rm.x - rw / 2 + 0.32, 0.38, doorZ - dir * 0.38)
      group.add(minibar)

      const kettle = new THREE.Mesh(
        new THREE.CylinderGeometry(0.06, 0.07, 0.14, 10),
        new THREE.MeshStandardMaterial({ color: 0xe2e8f0, metalness: 0.6, roughness: 0.2 })
      )
      kettle.position.set(rm.x - rw / 2 + 0.32, 0.81, doorZ - dir * 0.38)
      group.add(kettle)

      // En-Suite Bathroom with Frosted Glass Shower Partition (Entrance Corner opposite door)
      const bathFloor = new THREE.Mesh(new THREE.BoxGeometry(1.22, 0.06, 1.02), tileBathMat)
      bathFloor.position.set(rm.x + rw / 2 - 0.68, 0.05, doorZ - dir * 0.56)
      group.add(bathFloor)

      const showerGlass = new THREE.Mesh(new THREE.BoxGeometry(0.05, 1.32, 0.98), frostedGlassMat)
      showerGlass.position.set(rm.x + rw / 2 - 1.28, 0.68, doorZ - dir * 0.56)
      group.add(showerGlass)
    }

    // Roommates Roblox characters inside selected / own unlocked room!
    if (!isLocked) {
      const isFocusedRoom = props.selectedPinId ? props.selectedPinId === pinId : isMine
      if (isFocusedRoom) {
        const occCount = Math.max(1, Math.min(2, rm.occupants?.length || 2))
        const charX = isSuite ? rm.x + 0.6 : rm.x - 0.25
        const charZ = isSuite ? rm.z + 1.15 : doorZ - (northSide ? 0.85 : -0.85)
        const av1 = createRobloxCharacter({
          ...OUTFIT_THEMES.pagi,
          scale: 0.46,
          alwaysWave: true,
        })
        av1.position.set(occCount > 1 ? charX - 0.34 : charX, 0.06, charZ)
        av1.rotation.y = occCount > 1 ? 0.25 : 0
        group.add(av1)
        bobbingAvatars.push({ group: av1, baseY: 0.06, phase: 0 })

        if (occCount > 1) {
          const av2 = createRobloxCharacter({
            ...OUTFIT_THEMES.malam,
            skin: 0xeab688,
            scale: 0.46,
            alwaysWave: true,
          })
          av2.position.set(charX + 0.34, 0.06, charZ)
          av2.rotation.y = -0.25
          group.add(av2)
          bobbingAvatars.push({ group: av2, baseY: 0.06, phase: 1.6 })
        }
      }
    }

    const occSummary = isLocked
      ? 'Terkunci · Dibuka 17.05 WIB'
      : rm.occupants && rm.occupants.length > 0
        ? rm.occupants.join(' & ')
        : rm.bed_type || 'Superior Twin'

    const genderTag = isSuite
      ? 'SUITE · LT. 3'
      : isPutriFloor
        ? 'PUTRI · PEREMPUAN'
        : isPutraFloor
          ? 'PUTRA · LAKI-LAKI'
          : `KAMAR · LT. ${activeFloor}`

    activeAnchors.push({
      id: pinId,
      code: rm.room_number,
      title: isLocked
        ? `Kamar ${rm.room_number}`
        : `Kamar ${rm.room_number}${rm.physical_room_number ? ` · No. ${rm.physical_room_number}` : ''}`,
      sub: occSummary,
      tag: genderTag,
      photoUrl: '',
      isMine,
      isLocked,
      wx: rm.x,
      wy: 1.72,
      wz: rm.z,
    })
  })
}

function createToteLogoTexture(): THREE.CanvasTexture {
  const c = document.createElement('canvas')
  c.width = 256
  c.height = 256
  const ctx = c.getContext('2d')
  if (ctx) {
    ctx.fillStyle = '#FFCB80'
    ctx.textAlign = 'center'
    ctx.textBaseline = 'middle'
    ctx.font = '900 76px Inter, system-ui, sans-serif'
    ctx.fillText('ELOK', 128, 104)
    ctx.font = '800 38px Inter, system-ui, sans-serif'
    ctx.fillText('2027', 128, 168)
    ctx.strokeStyle = '#FFCB80'
    ctx.lineWidth = 6
    ctx.strokeRect(22, 22, 212, 212)
  }
  const tex = new THREE.CanvasTexture(c)
  tex.colorSpace = THREE.SRGBColorSpace
  return tex
}

// Starter pack shown on the pedestal next to the avatar: tote bag, notebook + pen, tumbler.
function addStarterPackProps(group: THREE.Group) {
  const toteMat = new THREE.MeshStandardMaterial({ color: 0x4c1d95, roughness: 0.62 })
  kitHighlightMeshes.bag.push(toteMat)

  const tote = new THREE.Group()
  const toteBody = new THREE.Mesh(new RoundedBoxGeometry(0.7, 0.74, 0.2, 2, 0.05), toteMat)
  toteBody.position.y = 0.37
  toteBody.castShadow = true
  tote.add(toteBody)
  const toteLogo = new THREE.Mesh(
    new THREE.PlaneGeometry(0.46, 0.46),
    new THREE.MeshBasicMaterial({ map: createToteLogoTexture(), transparent: true, toneMapped: false })
  )
  toteLogo.position.set(0, 0.38, 0.104)
  tote.add(toteLogo)
  const handleMat = new THREE.MeshStandardMaterial({ color: 0xffcb80, roughness: 0.4 })
  for (const hz of [-0.06, 0.06]) {
    const handle = new THREE.Mesh(new THREE.TorusGeometry(0.17, 0.022, 8, 20, Math.PI), handleMat)
    handle.position.set(0, 0.74, hz)
    tote.add(handle)
  }
  tote.position.set(-1.28, 0.29, 0.42)
  tote.rotation.y = 0.42
  group.add(tote)
  bobbingAvatars.push({ group: tote, baseY: 0.29, phase: 1.3 })

  const stack = new THREE.Group()
  const notebook = new THREE.Mesh(
    new RoundedBoxGeometry(0.46, 0.62, 0.07, 2, 0.02),
    new THREE.MeshStandardMaterial({ color: 0x661190, roughness: 0.5 })
  )
  notebook.position.set(-0.08, 0.32, 0)
  notebook.rotation.x = -0.12
  notebook.castShadow = true
  stack.add(notebook)
  const notebookBand = new THREE.Mesh(
    new THREE.BoxGeometry(0.47, 0.06, 0.075),
    new THREE.MeshStandardMaterial({ color: 0xffcb80, roughness: 0.35 })
  )
  notebookBand.position.set(-0.08, 0.46, 0.002)
  notebookBand.rotation.x = -0.12
  stack.add(notebookBand)

  const pen = new THREE.Mesh(
    new THREE.CylinderGeometry(0.018, 0.018, 0.5, 8),
    new THREE.MeshStandardMaterial({ color: 0xf8fafc, roughness: 0.3, metalness: 0.2 })
  )
  pen.position.set(0.2, 0.3, 0.05)
  pen.rotation.z = -0.22
  stack.add(pen)

  const tumblerMat = new THREE.MeshStandardMaterial({ color: 0xf1f5f9, roughness: 0.32, metalness: 0.15 })
  const tumbler = new THREE.Mesh(new THREE.CylinderGeometry(0.12, 0.1, 0.46, 20), tumblerMat)
  tumbler.position.set(0.36, 0.23, -0.16)
  tumbler.castShadow = true
  stack.add(tumbler)
  const tumblerLid = new THREE.Mesh(
    new THREE.CylinderGeometry(0.125, 0.125, 0.07, 20),
    new THREE.MeshStandardMaterial({ color: 0x661190, roughness: 0.4 })
  )
  tumblerLid.position.set(0.36, 0.49, -0.16)
  stack.add(tumblerLid)

  stack.position.set(1.22, 0.29, 0.42)
  stack.rotation.y = -0.4
  group.add(stack)
  bobbingAvatars.push({ group: stack, baseY: 0.29, phase: 2.6 })
}

function buildKitScene(group: THREE.Group) {
  floorPickMeshes = []
  activeAnchors = []
  kitHighlightMeshes = { shirt: [], pants: [], lanyard: [], shoes: [], bag: [] }

  const outerBase = new THREE.Mesh(
    new THREE.CylinderGeometry(2.35, 2.55, 0.22, 48),
    new THREE.MeshStandardMaterial({ color: 0x151c2e, roughness: 0.6, metalness: 0.2 })
  )
  outerBase.position.y = 0.11
  outerBase.receiveShadow = true
  group.add(outerBase)

  const goldRing = new THREE.Mesh(
    new THREE.CylinderGeometry(1.88, 1.92, 0.25, 48),
    new THREE.MeshStandardMaterial({
      color: 0xffcb80,
      emissive: 0xffcb80,
      emissiveIntensity: 0.55,
      roughness: 0.3,
    })
  )
  goldRing.position.y = 0.13
  group.add(goldRing)

  const stageTop = new THREE.Mesh(
    new THREE.CylinderGeometry(1.78, 1.78, 0.28, 48),
    new THREE.MeshStandardMaterial({ color: 0x221a36, roughness: 0.5 })
  )
  stageTop.position.y = 0.15
  stageTop.receiveShadow = true
  group.add(stageTop)

  // Soft halo behind the avatar so it reads clearly against the sky.
  const halo = new THREE.Mesh(
    new THREE.RingGeometry(1.5, 2.25, 64),
    new THREE.MeshBasicMaterial({
      color: 0x911ccb,
      transparent: true,
      opacity: isLightMode.value ? 0.12 : 0.2,
      depthWrite: false,
    })
  )
  halo.position.set(0, 1.75, -1.6)
  group.add(halo)

  const outfit = OUTFIT_THEMES[props.kitOutfit]
  const name = props.avatarName.trim()
  const heroAvatar = createRobloxCharacter({
    ...outfit,
    gender: props.avatarGender,
    scale: 1.05,
    alwaysWave: false,
    registerHighlight: true,
    name: name || undefined,
    nameTag: Boolean(name),
  })
  heroAvatar.position.set(0, 0.29, 0)
  heroAvatar.rotation.y = 0
  group.add(heroAvatar)
  bobbingAvatars.push({ group: heroAvatar, baseY: 0.29, phase: 0 })

  addStarterPackProps(group)
}

function rebuildActiveScene() {
  if (!scene) return
  glbLoadToken++
  wavingArms = []
  bobbingAvatars = []
  doorPivots = []
  car1Group = null
  car2Group = null
  poolMesh = null
  cityFlicker = null
  cityBlinkMats = []
  cityNeonMats = []
  hoveredPin.value = null
  lastPinKey = ''
  builtMode = props.mode
  const crisp = isCrispDetailMode(props.mode)
  if (dirLight) dirLight.castShadow = crisp || !isLowEndDevice
  if (renderer) {
    renderer.shadowMap.enabled = crisp || !isLowEndDevice
    renderer.shadowMap.needsUpdate = true
    applyRenderSize()
  }

  if (worldRoot) {
    scene.remove(worldRoot)
    disposeGroup(worldRoot)
  }
  worldRoot = new THREE.Group()
  scene.add(worldRoot)

  if (props.mode === 'gedung') {
    buildGedungScene(worldRoot)
  } else if (props.mode === 'parkir') {
    buildParkirScene(worldRoot)
  } else if (props.mode === 'makan') {
    buildMakanScene(worldRoot)
  } else if (props.mode === 'ballroom') {
    buildBallroomScene(worldRoot)
  } else if (props.mode === 'kamar') {
    buildKamarScene(worldRoot)
  } else {
    buildKitScene(worldRoot)
  }
}

function focusAnchorIfSelected(pinId: string) {
  if (!pinId) return
  const hit = activeAnchors.find((a) => a.id === pinId)
  if (!hit) return
  const isPortrait = getViewportAspect() < 0.85
  if (props.mode === 'ballroom' || props.mode === 'makan' || props.mode === 'parkir') {
    camTarget.tx = hit.wx * 0.36
    camTarget.tz = hit.wz * 0.36
    camTarget.pitch = Math.max(0.44, camTarget.pitch)
    camTarget.dist = isPortrait ? 19.5 : 16.2
  } else if (props.mode === 'kamar') {
    camTarget.tx = hit.wx * 0.52
    camTarget.tz = hit.wz * 0.48
    camTarget.pitch = Math.max(0.58, camTarget.pitch)
    camTarget.dist = isPortrait ? 15.2 : 12.6
  }
}

function triggerWave(durationMs = 2600) {
  waveUntilMs = performance.now() + durationMs
}

// Pointer Orbit, Zoom & Building Floor Raycasting
let isDragging = false
let dragMoved = false
let pointerDownPos = { x: 0, y: 0 }
let lastPointerPos = { x: 0, y: 0 }
const activePointers = new Map<number, { x: number; y: number }>()
let lastPinchDist = 0

function onPointerDown(e: PointerEvent) {
  if (!canvasRef.value) return
  canvasRef.value.setPointerCapture(e.pointerId)
  activePointers.set(e.pointerId, { x: e.clientX, y: e.clientY })
  if (activePointers.size === 1) {
    isDragging = true
    dragMoved = false
    pointerDownPos = { x: e.clientX, y: e.clientY }
    lastPointerPos = { x: e.clientX, y: e.clientY }
  } else if (activePointers.size === 2) {
    const pts = Array.from(activePointers.values())
    lastPinchDist = Math.hypot(pts[0].x - pts[1].x, pts[0].y - pts[1].y)
  }
}

function onPointerMove(e: PointerEvent) {
  if (!activePointers.has(e.pointerId)) return
  activePointers.set(e.pointerId, { x: e.clientX, y: e.clientY })

  if (activePointers.size === 2) {
    const pts = Array.from(activePointers.values())
    const d = Math.hypot(pts[0].x - pts[1].x, pts[0].y - pts[1].y)
    if (lastPinchDist > 0) {
      const delta = (lastPinchDist - d) * 0.06
      const [minD, maxD] = getDistBounds(props.mode)
      camTarget.dist = Math.min(maxD, Math.max(minD, camTarget.dist + delta))
    }
    lastPinchDist = d
    dragMoved = true
    return
  }

  if (!isDragging) return
  const dx = e.clientX - lastPointerPos.x
  const dy = e.clientY - lastPointerPos.y
  lastPointerPos = { x: e.clientX, y: e.clientY }

  if (Math.hypot(e.clientX - pointerDownPos.x, e.clientY - pointerDownPos.y) > 5) {
    dragMoved = true
  }

  camTarget.yaw -= dx * 0.0068
  const [minP, maxP] = getPitchBounds(props.mode)
  camTarget.pitch = Math.min(maxP, Math.max(minP, camTarget.pitch + dy * 0.0055))
}

function onPointerUp(e: PointerEvent) {
  activePointers.delete(e.pointerId)
  if (activePointers.size < 2) lastPinchDist = 0
  if (activePointers.size === 0) {
    const wasClick = isDragging && !dragMoved
    isDragging = false
    if (wasClick && props.mode === 'gedung' && !props.hidePins && camera && canvasRef.value && floorPickMeshes.length) {
      const rect = canvasRef.value.getBoundingClientRect()
      const ndc = new THREE.Vector2(
        ((e.clientX - rect.left) / rect.width) * 2 - 1,
        -((e.clientY - rect.top) / rect.height) * 2 + 1
      )
      const raycaster = new THREE.Raycaster()
      raycaster.setFromCamera(ndc, camera)
      const hits = raycaster.intersectObjects(
        floorPickMeshes.map((f) => f.mesh),
        false
      )
      if (hits.length > 0) {
        const hitFloor = floorPickMeshes.find((f) => f.mesh === hits[0].object)
        if (hitFloor) {
          emit('select-floor', hitFloor.floor)
        }
      }
    }
  }
}

function onWheel(e: WheelEvent) {
  e.preventDefault()
  const [minD, maxD] = getDistBounds(props.mode)
  camTarget.dist = Math.min(maxD, Math.max(minD, camTarget.dist + e.deltaY * 0.015))
}

function handleResize() {
  if (!containerRef.value || !renderer || !camera) return
  const w = containerRef.value.clientWidth || window.innerWidth
  const h = containerRef.value.clientHeight || window.innerHeight
  camera.aspect = w / h
  camera.updateProjectionMatrix()
  applyRenderSize()
}

let lastEmittedYaw = Number.NaN
let lastPinKey = ''

function updateProjectedPins() {
  if (!camera || !containerRef.value || props.hidePins || activeAnchors.length === 0) {
    if (projectedPins.value.length > 0) projectedPins.value = []
    lastPinKey = ''
    return
  }
  const w = containerRef.value.clientWidth || window.innerWidth
  const h = containerRef.value.clientHeight || window.innerHeight
  // Skip re-projecting (and re-rendering the pin layer) while the camera is still.
  const e = camera.matrixWorld.elements
  const key = `${w}x${h}:${activeAnchors.length}:${activeAnchors[0]?.id}:${e[12].toFixed(3)},${e[13].toFixed(3)},${e[14].toFixed(3)},${e[8].toFixed(4)},${e[9].toFixed(4)},${e[10].toFixed(4)}`
  if (key === lastPinKey) return
  lastPinKey = key
  const v = new THREE.Vector3()

  projectedPins.value = activeAnchors.map((a) => {
    v.set(a.wx, a.wy, a.wz)
    v.project(camera!)
    const inFront = v.z >= -1 && v.z <= 1
    const sx = (v.x * 0.5 + 0.5) * w
    const sy = (-v.y * 0.5 + 0.5) * h
    const visible = inFront && sx >= -40 && sx <= w + 40 && sy >= 36 && sy <= h - 40
    return {
      ...a,
      screenX: sx,
      screenY: sy,
      visible,
    }
  })
}

function onPinClick(pin: ProjectedPin) {
  hoveredPin.value = null
  if (pin.id === 'BLD_PARKIR') {
    emit('select-floor', 0)
    return
  }
  if (pin.id === 'BLD_MAKAN') {
    emit('select-floor', 1)
    return
  }
  if (pin.id === 'BLD_BALLROOM') {
    emit('select-floor', 2)
    return
  }
  if (pin.id === 'BLD_KAMAR_PUTRA') {
    emit('select-floor', 4)
    return
  }
  if (pin.id === 'BLD_KAMAR_PUTRI' || pin.id === 'BLD_KAMAR') {
    emit('select-floor', 5)
    return
  }
  if (pin.id === 'BLD_SKY') {
    emit('select-floor', 12)
    return
  }
  emit('select-pin', pin.id)
}

function onPinHover(pin: ProjectedPin | null, ev?: MouseEvent) {
  if (!pin) {
    hoveredPin.value = null
    return
  }
  hoverImgBroken.value = false
  hoveredPin.value = pin
  if (ev && containerRef.value) {
    const w = containerRef.value.clientWidth || window.innerWidth
    hoverPos.value = {
      x: Math.min(w - 208, Math.max(12, pin.screenX - 96)),
      y: Math.max(64, pin.screenY - 156),
    }
  }
}

// =============================================================================
// SCENE TRANSITIONS: dive into a space, swap the scene behind a soft veil, swoop in
// =============================================================================
type SceneTxKind = 'dive' | 'fade'

let builtMode: KestrelMode | null = null
// Elapsed times follow real time, except the frame right after a scene swap (shader compile)
// is not counted, so that hitch never eats the fade-in.
let sceneTx: { kind: SceneTxKind; phase: 'out' | 'in'; elapsed: number; outMs: number; skipFrame?: boolean } | null =
  null
let worldIntroElapsed = -1
let worldIntroSkipFrame = false
const pinsShown = ref(true)

const smoothstep = (a: number, b: number, x: number) => {
  const p = Math.min(1, Math.max(0, (x - a) / (b - a)))
  return p * p * (3 - 2 * p)
}

// Veil the canvas per frame (0 = clear, 1 = hidden): soft fade and push-in (compositor-only, no blur).
function applyVeil(v: number) {
  const c = canvasRef.value
  if (!c) return
  if (v <= 0.001) {
    c.style.opacity = ''
    c.style.transform = ''
    return
  }
  c.style.opacity = (1 - v).toFixed(3)
  c.style.transform = `scale(${(1 + v * 0.035).toFixed(4)})`
}

// Where the camera dives on the building before entering each space.
const DIVE_POINTS: Partial<Record<KestrelMode, { x: number; y: number; z: number }>> = {
  ballroom: { x: 5.8, y: 3.6, z: 6.2 },
  makan: { x: -6.8, y: 1.4, z: 6.3 },
  parkir: { x: 6.4, y: -0.9, z: 8.7 },
  kit: { x: AVATAR_LOBBY.x, y: AVATAR_LOBBY.y + 1.6, z: AVATAR_LOBBY.z },
}

function divePointFor(dest: KestrelMode): { x: number; y: number; z: number } {
  if (dest === 'kamar') {
    return props.floor === 4 ? { x: -5.4, y: 8.6, z: 4.1 } : { x: 5.4, y: 13.8, z: 4.1 }
  }
  return DIVE_POINTS[dest] || { x: 0, y: 4, z: 4 }
}

function startSceneTransition(kind: SceneTxKind, fromMode: KestrelMode | null) {
  if (!renderer || !scene) {
    applySceneSwap(null)
    return
  }
  // A swap is already pending: it reads the latest props when it fires.
  if (sceneTx?.phase === 'out') return

  const effectiveKind: SceneTxKind = prefersReducedMotion.value ? 'fade' : kind
  hoveredPin.value = null
  pinsShown.value = false
  sceneTx = {
    kind: effectiveKind,
    phase: 'out',
    elapsed: 0,
    outMs: effectiveKind === 'dive' ? 460 : 240,
  }

  if (effectiveKind !== 'dive') return
  if (fromMode === 'gedung') {
    const p = divePointFor(props.mode)
    Object.assign(camTarget, { tx: p.x, ty: p.y, tz: p.z, dist: 7.5 })
  } else {
    // Leaving an interior: rise and pull back before the building appears.
    camTarget.dist *= 1.8
    camTarget.pitch = Math.min(1.3, camTarget.pitch + 0.3)
  }
}

function applySceneSwap(kind: SceneTxKind | null) {
  resetCameraToFront()
  rebuildActiveScene()
  if (props.mode === 'kit') triggerWave(2800)
  if (props.selectedPinId) focusAnchorIfSelected(props.selectedPinId)

  if (kind === 'dive' && !prefersReducedMotion.value) {
    Object.assign(camCur, camTarget)
    const [, maxP] = getPitchBounds(props.mode)
    if (props.mode === 'gedung') {
      // Back outside: start close and above, then pull out to the full tower.
      camCur.dist = camTarget.dist * 0.5
      camCur.pitch = Math.min(maxP, camTarget.pitch + 0.25)
      camCur.yaw = camTarget.yaw + 0.35
    } else {
      // Entering a space: swoop down and around into the resting view.
      camCur.dist = camTarget.dist * 1.6
      camCur.pitch = Math.min(maxP + 0.2, camTarget.pitch + 0.3)
      camCur.yaw = camTarget.yaw - 0.6
    }
    worldIntroElapsed = 0
    worldIntroSkipFrame = true
  } else if (kind === 'fade' && !prefersReducedMotion.value) {
    worldIntroElapsed = 0
    worldIntroSkipFrame = true
  } else {
    Object.assign(camCur, camTarget)
    worldIntroElapsed = -1
  }
}

function stepSceneTransition(dtMs: number) {
  if (!sceneTx) return
  if (sceneTx.skipFrame) sceneTx.skipFrame = false
  else sceneTx.elapsed += Math.min(dtMs, 250)
  const elapsed = sceneTx.elapsed
  if (sceneTx.phase === 'out') {
    // Let the dive play first, then veil the canvas for the swap.
    const veilFrom = sceneTx.kind === 'dive' ? sceneTx.outMs * 0.4 : 0
    applyVeil(smoothstep(veilFrom, sceneTx.outMs, elapsed))
    if (elapsed >= sceneTx.outMs) {
      applyVeil(1)
      applySceneSwap(sceneTx.kind)
      sceneTx = { ...sceneTx, phase: 'in', elapsed: 0, skipFrame: true }
    }
  } else {
    applyVeil(1 - smoothstep(0, 400, elapsed))
    if (elapsed > 440) {
      applyVeil(0)
      sceneTx = null
      pinsShown.value = true
    }
  }
}

const easeOutCubic = (p: number) => 1 - Math.pow(1 - p, 3)
const easeOutBack = (p: number) => {
  const c1 = 1.4
  return 1 + (c1 + 1) * Math.pow(p - 1, 3) + c1 * Math.pow(p - 1, 2)
}

// The new scene settles in: a gentle rise and scale with a little overshoot.
function stepWorldIntro(dtMs: number) {
  if (!worldRoot || worldIntroElapsed < 0) return
  if (worldIntroSkipFrame) worldIntroSkipFrame = false
  else worldIntroElapsed += Math.min(dtMs, 250)
  const p = Math.min(1, worldIntroElapsed / 800)
  worldRoot.scale.setScalar(0.92 + 0.08 * easeOutBack(p))
  worldRoot.position.y = -0.6 * (1 - easeOutCubic(p))
  if (p >= 1) {
    worldRoot.scale.setScalar(1)
    worldRoot.position.y = 0
    worldIntroElapsed = -1
  }
}

function animate(nowMs: number) {
  rafId = requestAnimationFrame(animate)
  if (!renderer || !scene || !camera) return

  // Cap FPS on mobile (higher responsiveness for Ballroom & Kamar; lower on other modes)
  const baseMinMs = isCrispDetailMode(props.mode) ? MIN_FRAME_MS_CRISP : MIN_FRAME_MS_LITE
  const minInterval = props.hidePins && isMobileDevice ? 120 : baseMinMs
  if (minInterval > 0 && lastRenderMs && nowMs - lastRenderMs < minInterval) return
  lastRenderMs = nowMs

  const t = (nowMs - clockStart) * 0.001
  const rawDtMs = lastFrameMs ? nowMs - lastFrameMs : 1000 / 60
  const dt = Math.min(0.08, rawDtMs / 1000)
  lastFrameMs = nowMs

  const still = prefersReducedMotion.value
  stepSceneTransition(rawDtMs)
  adaptQuality(rawDtMs / 1000)

  if (props.autoRotate && !still && !sceneTx && !isDragging && !hoveredPin.value && props.mode === 'gedung') {
    camTarget.yaw += 0.09 * dt
  }

  const [minP, maxP] = getPitchBounds(props.mode)
  if (sceneTx?.phase !== 'out') {
    camTarget.pitch = Math.min(maxP, Math.max(minP, camTarget.pitch))
  }

  // Frame-rate independent easing: same feel at 30, 60 or 120 fps; quicker while diving out.
  const damp = 1 - Math.exp(-(sceneTx?.phase === 'out' ? 7.5 : 4.8) * dt)
  camCur.yaw += (camTarget.yaw - camCur.yaw) * damp
  camCur.pitch += (camTarget.pitch - camCur.pitch) * damp
  camCur.dist += (camTarget.dist - camCur.dist) * damp
  camCur.tx += (camTarget.tx - camCur.tx) * damp
  camCur.ty += (camTarget.ty - camCur.ty) * damp
  camCur.tz += (camTarget.tz - camCur.tz) * damp

  const cosP = Math.cos(camCur.pitch)
  const ex = camCur.tx + camCur.dist * cosP * Math.sin(camCur.yaw)
  const ey = Math.max(0.65, camCur.ty + camCur.dist * Math.sin(camCur.pitch))
  const ez = camCur.tz + camCur.dist * cosP * Math.cos(camCur.yaw)

  camera.position.set(ex, ey, ez)
  camera.lookAt(camCur.tx, camCur.ty, camCur.tz)
  if (Math.abs(camCur.yaw - lastEmittedYaw) > 0.003) {
    lastEmittedYaw = camCur.yaw
    emit('compass-yaw', camCur.yaw)
  }

  stepWorldIntro(rawDtMs)
  if (!still && props.mode === 'gedung') animateLivingCity(t)

  // Streetcars motion along Jalan Sultan Agung
  if (car1Group && !still) {
    car1Group.position.x = ((t * 4.2 + 28) % 56) - 28
  }
  if (car2Group && !still) {
    car2Group.position.x = 28 - ((t * 3.4 + 11) % 56)
  }

  // Gentle outdoor swimming pool shimmer
  if (poolMesh && !still) {
    const pm = poolMesh.material as THREE.MeshStandardMaterial
    pm.emissiveIntensity = 0.55 + Math.sin(t * 2.2) * 0.14
  }

  // Roblox avatar breathing/bobbing & cheerful arm waving
  const waveActive = nowMs < waveUntilMs
  for (const av of bobbingAvatars) {
    av.group.position.y = still ? av.baseY : av.baseY + Math.sin(t * 2.8 + av.phase) * 0.025
  }
  for (const arm of wavingArms) {
    // Reduced motion: no endless waving, only the short wave the user asks for ("Sapa").
    const shouldWave = (arm.alwaysWave && !still) || waveActive
    const targetRotX = shouldWave ? -2.45 : 0
    const targetRotZ = shouldWave ? 0.35 + Math.sin(t * 9.5) * 0.34 : 0
    arm.pivot.rotation.x += (targetRotX - arm.pivot.rotation.x) * 0.16
    arm.pivot.rotation.z += (targetRotZ - arm.pivot.rotation.z) * 0.22
  }

  // 3D Hotel Door Hinge Swing Animation
  for (const dp of doorPivots) {
    const targetAngle = dp.isOpen() ? dp.dir * 1.82 : 0
    dp.pivot.rotation.y += (targetAngle - dp.pivot.rotation.y) * 0.1
  }

  // Kit Highlight Pulse
  if (props.mode === 'kit') {
    const pulse = still ? 0.6 : 0.45 + 0.35 * Math.sin(t * 6.5)
    ;(['shirt', 'pants', 'lanyard', 'shoes', 'bag'] as VenueKitPart[]).forEach((part) => {
      const isHl = props.kitHighlight === part
      for (const mat of kitHighlightMeshes[part]) {
        if (isHl) {
          mat.emissive.setHex(0xffcb80)
          mat.emissiveIntensity = pulse
        } else if (part === 'lanyard') {
          mat.emissive.setHex(0xffcb80)
          mat.emissiveIntensity = 0.22
        } else {
          mat.emissive.setHex(0x000000)
          mat.emissiveIntensity = 0
        }
      }
    })
  }

  // Shadows: refresh while a scene settles, otherwise a few times per second (avatars bob, arms wave).
  shadowFrame++
  if (renderer.shadowMap.enabled && (worldIntroElapsed >= 0 || sceneTx || shadowFrame % (isMobileDevice ? 30 : 15) === 0)) {
    renderer.shadowMap.needsUpdate = true
  }
  renderer.render(scene, camera)
  updateProjectedPins()
}

function applyLightingTheme() {
  const isDay = isLightMode.value
  if (hemiLight) {
    hemiLight.color.setHex(isDay ? 0xf0f7ff : 0xa9c7ff)
    hemiLight.groundColor.setHex(isDay ? 0x94a3b8 : 0x1b152a)
    hemiLight.intensity = isDay ? 1.85 : 1.08
  }
  if (dirLight) {
    dirLight.color.setHex(isDay ? 0xfffaf0 : 0xffe6bd)
    dirLight.intensity = isDay ? 2.15 : 1.48
  }
  if (warmFillLight) {
    warmFillLight.color.setHex(isDay ? 0xffffff : 0xffcb80)
    warmFillLight.intensity = isDay ? 0.9 : 1.65
  }
  if (purpleRimLight) {
    purpleRimLight.color.setHex(isDay ? 0x93c5fd : 0x911ccb)
    purpleRimLight.intensity = isDay ? 0.65 : 1.0
  }
  if (starsPoints) {
    starsPoints.visible = !isDay
  }
  if (renderer) {
    renderer.toneMappingExposure = isDay ? 1.25 : 1.14
  }
}

watch(isLightMode, () => {
  applyLightingTheme()
  rebuildActiveScene()
})

watch(
  () => props.mode,
  (_next, prev) => startSceneTransition('dive', prev)
)

const attendanceSignature = computed(() => {
  if (!props.attendanceOverlay) return ''
  return props.attendanceOverlay
    .map((e) => `${e.seatCode}:${e.checkedIn ? 1 : 0}:${e.visible === false ? 0 : 1}`)
    .join('|')
})

watch(
  () => [
    props.floor,
    props.roomRevealed,
    props.myTableLabel,
    props.myRoomNumber,
    props.kitOutfit,
    props.hidePins,
    props.avatarName,
    props.avatarGender,
    attendanceSignature.value,
    props.venueData?.active_space?.seat_capacity,
    props.venueData?.active_space?.id,
    props.venueData?.active_space?.updated_at,
    props.venueData?.active_space?.layout_type,
    props.venueData?.active_space?.model_url,
    props.venueData?.hotel_rooms?.length,
  ],
  (next, prev) => {
    // A mode switch in flight rebuilds with the latest props when it swaps scenes.
    if (sceneTx?.phase === 'out' || props.mode !== builtMode) return
    if (props.mode === 'kamar' && next[0] !== prev[0]) {
      startSceneTransition('fade', props.mode)
      return
    }
    if (props.mode === 'gedung') {
      resetCameraToFront()
    }
    rebuildActiveScene()
    if (props.mode === 'kit') triggerWave(2000)
    if (props.selectedPinId) focusAnchorIfSelected(props.selectedPinId)
  }
)

watch(
  () => props.selectedPinId,
  (pinId) => {
    if (sceneTx?.phase === 'out' || props.mode !== builtMode) return
    if (props.mode === 'kamar') {
      rebuildActiveScene()
    }
    if (pinId) focusAnchorIfSelected(pinId)
  }
)

watch(
  () => props.waveTrigger,
  () => {
    triggerWave(2800)
  }
)

let reducedMotionQuery: MediaQueryList | null = null
let containerResizeObserver: ResizeObserver | null = null

function onReducedMotionChange(e: MediaQueryListEvent) {
  prefersReducedMotion.value = e.matches
}

// Stop rendering while the tab is in the background; resume when it returns.
function onVisibilityChange() {
  if (document.hidden) {
    cancelAnimationFrame(rafId)
    rafId = 0
  } else if (!rafId && renderer) {
    lastFrameMs = 0
    rafId = requestAnimationFrame(animate)
  }
}

onMounted(() => {
  if (!canvasRef.value || !containerRef.value) return
  try {
    renderer = new THREE.WebGLRenderer({
      canvas: canvasRef.value,
      alpha: true,
      antialias: true,
      powerPreference: isMobileDevice ? 'default' : 'high-performance',
    })
    const initialCrisp = isCrispDetailMode(props.mode)
    renderer.shadowMap.enabled = initialCrisp || !isLowEndDevice
    // The scene is mostly static: shadows are re-rendered on demand, not every frame.
    renderer.shadowMap.autoUpdate = false
    renderer.shadowMap.type = isMobileDevice ? THREE.BasicShadowMap : THREE.PCFSoftShadowMap
    renderer.toneMapping = THREE.ACESFilmicToneMapping
    renderer.toneMappingExposure = 1.14
  } catch {
    webglUnsupported.value = true
    return
  }

  scene = new THREE.Scene()
  const w = containerRef.value.clientWidth || window.innerWidth
  const h = containerRef.value.clientHeight || window.innerHeight
  camera = new THREE.PerspectiveCamera(42, w / h, 0.25, 220)

  // Kestrel Wharf Blue-Hour / Daylight Architectural Lighting Rig
  hemiLight = new THREE.HemisphereLight(0xa9c7ff, 0x1b152a, 1.08)
  scene.add(hemiLight)

  dirLight = new THREE.DirectionalLight(0xffe6bd, 1.48)
  dirLight.position.set(16, 28, 22)
  dirLight.castShadow = isCrispDetailMode(props.mode) || !isLowEndDevice
  const shadowSize = isMobileDevice ? 768 : 1024
  dirLight.shadow.mapSize.set(shadowSize, shadowSize)
  dirLight.shadow.camera.near = 1
  dirLight.shadow.camera.far = 90
  const d = 24
  dirLight.shadow.camera.left = -d
  dirLight.shadow.camera.right = d
  dirLight.shadow.camera.top = d
  dirLight.shadow.camera.bottom = -d
  scene.add(dirLight)

  warmFillLight = new THREE.PointLight(0xffcb80, 1.65, 48)
  warmFillLight.position.set(0, 10, 12)
  scene.add(warmFillLight)

  purpleRimLight = new THREE.PointLight(0x911ccb, 1.0, 42)
  purpleRimLight.position.set(-14, 12, -10)
  scene.add(purpleRimLight)

  // Subtle twilight starfield in upper sky (hidden in light/daylight mode)
  const starGeo = new THREE.BufferGeometry()
  const starPts = new Float32Array(90 * 3)
  for (let i = 0; i < 90; i++) {
    const ang = (i / 90) * Math.PI * 2
    const rad = 64 + (i % 7) * 5
    starPts[i * 3] = Math.cos(ang) * rad
    starPts[i * 3 + 1] = 22 + (i % 13) * 3.1
    starPts[i * 3 + 2] = Math.sin(ang) * rad - 10
  }
  starGeo.setAttribute('position', new THREE.BufferAttribute(starPts, 3))
  starsPoints = new THREE.Points(
    starGeo,
    new THREE.PointsMaterial({ color: 0xfff4d6, size: 0.42, transparent: true, opacity: 0.75 })
  )
  scene.add(starsPoints)

  applyLightingTheme()
  resetCameraToFront()
  Object.assign(camCur, camTarget)
  handleResize()
  rebuildActiveScene()
  if (props.selectedPinId) focusAnchorIfSelected(props.selectedPinId)

  window.addEventListener('resize', handleResize)
  if (typeof ResizeObserver !== 'undefined' && containerRef.value) {
    containerResizeObserver = new ResizeObserver(() => handleResize())
    containerResizeObserver.observe(containerRef.value)
  }
  reducedMotionQuery = window.matchMedia('(prefers-reduced-motion: reduce)')
  prefersReducedMotion.value = reducedMotionQuery.matches
  reducedMotionQuery.addEventListener('change', onReducedMotionChange)
  document.addEventListener('visibilitychange', onVisibilityChange)
  rafId = requestAnimationFrame(animate)
})

onBeforeUnmount(() => {
  cancelAnimationFrame(rafId)
  rafId = 0
  window.removeEventListener('resize', handleResize)
  containerResizeObserver?.disconnect()
  containerResizeObserver = null
  reducedMotionQuery?.removeEventListener('change', onReducedMotionChange)
  document.removeEventListener('visibilitychange', onVisibilityChange)
  glbLoadToken++
  if (worldRoot && scene) {
    scene.remove(worldRoot)
    disposeGroup(worldRoot)
  }
  if (renderer) {
    renderer.dispose()
    renderer = null
  }
})
</script>

<template>
  <div
    ref="containerRef"
    class="overflow-hidden select-none transition-colors duration-500"
    :class="[
      embedded ? 'absolute inset-0' : 'fixed inset-0',
      isLightMode ? 'kestrel-sky-light' : 'kestrel-sky-bg',
    ]"
  >
    <!-- Ambient Atmospheric Glow Backdrop -->
    <div
      aria-hidden="true"
      class="pointer-events-none absolute inset-0"
      :class="
        isLightMode
          ? 'bg-[radial-gradient(circle_at_50%_22%,rgba(255,255,255,0.55),rgba(145,28,203,0.06)_55%,transparent_80%)]'
          : 'bg-[radial-gradient(circle_at_50%_46%,rgba(255,203,128,0.14),rgba(145,28,203,0.08)_50%,transparent_78%)]'
      "
    ></div>

    <!-- WebGL 3D World Canvas -->
    <canvas
      v-if="!webglUnsupported"
      ref="canvasRef"
      role="img"
      :aria-label="canvasLabel"
      class="block w-full h-full cursor-grab active:cursor-grabbing touch-none"
      @pointerdown="onPointerDown"
      @pointermove="onPointerMove"
      @pointerup="onPointerUp"
      @pointercancel="onPointerUp"
      @wheel.passive="false"
      @wheel="onWheel"
    ></canvas>

    <!-- Fallback if WebGL disabled -->
    <div
      v-else
      class="w-full h-full flex items-center justify-center p-6 text-center text-zinc-300 text-xs"
    >
      <div class="max-w-xs kestrel-glass rounded-3xl p-5 space-y-2">
        <PhCube :size="28" weight="duotone" class="mx-auto text-[#FFCB80]" />
        <div class="font-bold text-white text-sm">Mode Grafis Ringan</div>
        <p class="text-zinc-400">Aktifkan akselerasi WebGL browser untuk memutar model 3D penuh.</p>
      </div>
    </div>

    <!-- Subtle GLB Loading Indicator -->
    <div
      v-if="glbLoading"
      class="fixed top-16 left-1/2 -translate-x-1/2 z-20 kestrel-glass rounded-full px-3.5 py-1.5 text-[11px] font-bold text-[#FFCB80] flex items-center gap-2 pointer-events-none"
    >
      <span class="w-2 h-2 rounded-full bg-[#FFCB80] animate-ping"></span>
      Memuat Model 3D...
    </div>

    <!-- 3D Projected Pins Layer (Outer div handles 3D screen translation; inner button scales in-place with zero teleport!) -->
    <div
      v-if="!hidePins"
      class="pointer-events-none z-10 overflow-hidden transition-opacity duration-300"
      :class="[
        embedded ? 'absolute inset-0' : 'fixed inset-0',
        pinsShown ? 'opacity-100' : 'opacity-0',
      ]"
      :inert="!pinsShown"
    >
      <template v-for="pin in projectedPins" :key="pin.id">
        <div
          v-if="pin.visible"
          :style="{
            transform: `translate3d(${pin.screenX}px, ${pin.screenY}px, 0) translate(-50%, -50%)`,
          }"
          class="pointer-events-none absolute left-0 top-0 will-change-transform"
        >
          <button
            type="button"
            class="pointer-events-auto rounded-full font-extrabold tracking-wide whitespace-nowrap flex items-center gap-1 transition-transform duration-150 hover:scale-110 active:scale-95 shadow-xl cursor-pointer"
            :class="[
              pin.isAbsent ? 'px-2 py-0.5 text-[10px]' : 'px-2.5 py-1 text-[11px]',
              selectedPinId === pin.id
                ? (pin.isAttended || pin.isAbsent)
                  ? 'bg-amber-400 text-[#0C0E12] ring-2 ring-white shadow-lg'
                  : isLightMode
                    ? 'bg-[#661190] text-white ring-2 ring-[#FFCB80]'
                    : 'bg-white text-[#0A0D14] ring-2 ring-[#FFCB80]'
                : pin.isAttended
                  ? 'bg-emerald-600/95 text-white border border-emerald-300/80 shadow-[0_0_14px_rgba(16,185,129,0.45)]'
                  : pin.isAbsent
                    ? isLightMode
                      ? 'bg-white/80 text-slate-600 border border-slate-300/80'
                      : 'bg-[#121726]/80 text-zinc-400 border border-white/15'
                    : pin.isMine
                      ? 'bg-[#661190]/95 text-[#FFCB80] border border-[#FFCB80]/80 shadow-[0_0_18px_rgba(145,28,203,0.35)]'
                      : isLightMode
                        ? 'kestrel-glass-light text-[#2B0942] hover:border-[#661190]/50'
                        : 'kestrel-glass text-white hover:border-white/40',
            ]"
            @click.stop="onPinClick(pin)"
            @mouseenter="onPinHover(pin, $event)"
            @mouseleave="onPinHover(null)"
          >
            <PhCheckCircle v-if="pin.isAttended" :size="12" weight="fill" class="text-emerald-200 shrink-0" />
            <PhStar v-else-if="pin.isMine" :size="11" weight="fill" class="text-[#FFCB80]" />
            <PhLockKey v-else-if="pin.isLocked" :size="11" weight="bold" class="text-zinc-400" />
            <span>{{ pin.code }}</span>
          </button>
        </div>
      </template>
    </div>

    <!-- Kestrel Wharf Floating Photo Hover Popover (Desktop) -->
    <div
      v-if="hoveredPin"
      :style="{ left: `${hoverPos.x}px`, top: `${hoverPos.y}px` }"
      class="hidden md:block z-30 pointer-events-none w-48 rounded-2xl p-2 shadow-2xl"
      :class="[
        embedded ? 'absolute' : 'fixed',
        isLightMode ? 'kestrel-glass-light text-[#2B0942]' : 'kestrel-glass text-white',
      ]"
    >
      <div class="relative h-24 rounded-xl overflow-hidden bg-[#131929]">
        <img
          v-if="hoveredPin.photoUrl && !hoverImgBroken"
          :src="hoveredPin.photoUrl"
          alt=""
          class="w-full h-full object-cover"
          @error="hoverImgBroken = true"
        />
        <div
          v-else
          class="absolute inset-0 bg-gradient-to-br from-[#2B1745] via-[#182038] to-[#3B2618] flex items-center justify-center text-sm font-black tracking-wider text-[#FFCB80]"
        >
          {{ hoveredPin.code }}
        </div>
        <div class="absolute inset-x-0 bottom-0 h-10 bg-gradient-to-t from-black/80 to-transparent"></div>
        <span class="absolute top-1.5 left-1.5 px-2 py-0.5 rounded-full bg-black/75 text-[9px] font-bold tracking-wider uppercase text-[#FFCB80]">
          {{ hoveredPin.tag }}
        </span>
      </div>
      <div class="px-1.5 pt-1.5 pb-0.5">
        <div class="text-xs font-bold truncate" :class="isLightMode ? 'text-[#2B0942]' : 'text-white'">
          {{ hoveredPin.title }}
        </div>
        <div class="text-[11px] truncate" :class="isLightMode ? 'text-[#6B5B7B]' : 'text-zinc-400'">
          {{ hoveredPin.sub }}
        </div>
        <div
          class="pt-1 text-[9px] font-extrabold tracking-[0.14em] uppercase"
          :class="isLightMode ? 'text-[#661190]' : 'text-[#FFCB80]'"
        >
          Klik untuk buka
        </div>
      </div>
    </div>
  </div>
</template>
