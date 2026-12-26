import { ref } from 'vue'
import type { HubThemeConfig } from '../types/elok'
import { applyHubDefaultMode } from './useTheme'

export interface HubThemePreset {
  id: string
  name: string
  subtitle: string
  config: HubThemeConfig
}

export const DEFAULT_HUB_THEME: HubThemeConfig = {
  preset: 'xpansion_purple',
  primary: '#661190',
  secondary: '#911CCB',
  accent: '#AF6CDA',
  deep: '#2B0942',
  gold: '#F5CB5C',
  surface_bg: '#F4F2FA',
  default_mode: 'dark',
  lock_mode: false,
}

export const HUB_THEME_PRESETS: HubThemePreset[] = [
  {
    id: 'xpansion_purple',
    name: 'Xpansion Purple',
    subtitle: 'Resmi Annual Meeting 2027',
    config: { ...DEFAULT_HUB_THEME },
  },
  {
    id: 'emerald_gala',
    name: 'Emerald Gala',
    subtitle: 'Hijau zamrud modern & elegan',
    config: {
      preset: 'emerald_gala',
      primary: '#065F46',
      secondary: '#059669',
      accent: '#34D399',
      deep: '#022C22',
      gold: '#F5CB5C',
      surface_bg: '#F0FDF7',
      default_mode: 'dark',
      lock_mode: false,
    },
  },
  {
    id: 'ocean_summit',
    name: 'Ocean Summit',
    subtitle: 'Biru korporat futuristik',
    config: {
      preset: 'ocean_summit',
      primary: '#0C4A6E',
      secondary: '#0284C7',
      accent: '#38BDF8',
      deep: '#082F49',
      gold: '#FBBF24',
      surface_bg: '#F0F9FF',
      default_mode: 'dark',
      lock_mode: false,
    },
  },
  {
    id: 'executive_gold',
    name: 'Executive Gold',
    subtitle: 'Emas hangat & premium gala',
    config: {
      preset: 'executive_gold',
      primary: '#78350F',
      secondary: '#B45309',
      accent: '#F59E0B',
      deep: '#271506',
      gold: '#FDE68A',
      surface_bg: '#FFFBEB',
      default_mode: 'dark',
      lock_mode: false,
    },
  },
  {
    id: 'crimson_prestige',
    name: 'Crimson Prestige',
    subtitle: 'Merah marun tegas & eksklusif',
    config: {
      preset: 'crimson_prestige',
      primary: '#881337',
      secondary: '#E11D48',
      accent: '#FB7185',
      deep: '#3B0719',
      gold: '#F5CB5C',
      surface_bg: '#FFF1F2',
      default_mode: 'dark',
      lock_mode: false,
    },
  },
  {
    id: 'monochrome_onyx',
    name: 'Monochrome Onyx',
    subtitle: 'Netral minimalis hitam & perak',
    config: {
      preset: 'monochrome_onyx',
      primary: '#18181B',
      secondary: '#3F3F46',
      accent: '#A1A1AA',
      deep: '#09090B',
      gold: '#E4E4E7',
      surface_bg: '#F4F4F5',
      default_mode: 'dark',
      lock_mode: false,
    },
  },
]

const HEX_RE = /^#[0-9a-fA-F]{6}$/

function cleanHex(val: string | undefined, fallback: string): string {
  const s = (val || '').trim()
  return HEX_RE.test(s) ? s.toUpperCase() : fallback
}

function hexToRgbTriplet(hex: string): string {
  const clean = hex.replace('#', '')
  if (clean.length !== 6) return '102, 17, 144'
  const r = parseInt(clean.slice(0, 2), 16)
  const g = parseInt(clean.slice(2, 4), 16)
  const b = parseInt(clean.slice(4, 6), 16)
  return `${r}, ${g}, ${b}`
}

export function normalizeHubTheme(raw?: Partial<HubThemeConfig> | null): HubThemeConfig {
  if (!raw || typeof raw !== 'object') return { ...DEFAULT_HUB_THEME }
  return {
    preset: (raw.preset || 'xpansion_purple').trim() || 'xpansion_purple',
    primary: cleanHex(raw.primary, DEFAULT_HUB_THEME.primary),
    secondary: cleanHex(raw.secondary, DEFAULT_HUB_THEME.secondary),
    accent: cleanHex(raw.accent, DEFAULT_HUB_THEME.accent),
    deep: cleanHex(raw.deep, DEFAULT_HUB_THEME.deep),
    gold: cleanHex(raw.gold, DEFAULT_HUB_THEME.gold),
    surface_bg: cleanHex(raw.surface_bg, DEFAULT_HUB_THEME.surface_bg),
    default_mode: raw.default_mode === 'light' ? 'light' : 'dark',
    lock_mode: Boolean(raw.lock_mode),
  }
}

export function parseHubThemeJSON(raw?: string | null): HubThemeConfig {
  if (!raw || !raw.trim()) return { ...DEFAULT_HUB_THEME }
  try {
    return normalizeHubTheme(JSON.parse(raw))
  } catch {
    return { ...DEFAULT_HUB_THEME }
  }
}

const activeHubTheme = ref<HubThemeConfig>({ ...DEFAULT_HUB_THEME })

export function applyHubThemeToDOM(raw?: Partial<HubThemeConfig> | null) {
  const cfg = normalizeHubTheme(raw)
  activeHubTheme.value = cfg
  if (typeof document === 'undefined') return

  const root = document.documentElement
  root.style.setProperty('--elok-purple', cfg.primary)
  root.style.setProperty('--elok-orchid', cfg.secondary)
  root.style.setProperty('--elok-violet', cfg.accent)
  root.style.setProperty('--elok-plum', cfg.deep)
  root.style.setProperty('--elok-gold', cfg.gold)
  root.style.setProperty('--elok-bg', cfg.surface_bg)

  root.style.setProperty('--elok-purple-rgb', hexToRgbTriplet(cfg.primary))
  root.style.setProperty('--elok-orchid-rgb', hexToRgbTriplet(cfg.secondary))
  root.style.setProperty('--elok-violet-rgb', hexToRgbTriplet(cfg.accent))
  root.style.setProperty('--elok-plum-rgb', hexToRgbTriplet(cfg.deep))
  root.style.setProperty('--elok-gold-rgb', hexToRgbTriplet(cfg.gold))
  root.dataset.hubPreset = cfg.preset

  applyHubDefaultMode(cfg.default_mode, cfg.lock_mode)
}

export function useHubTheme() {
  return {
    hubTheme: activeHubTheme,
    presets: HUB_THEME_PRESETS,
    applyHubThemeToDOM,
    normalizeHubTheme,
    parseHubThemeJSON,
  }
}
