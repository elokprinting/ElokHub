export type StageBgPresetId =
  | 'ROYAL_PURPLE'
  | 'IMPERIAL_GOLD'
  | 'GALA_NIGHT'
  | 'EMERALD_TECH'
  | 'CUSTOM_IMAGE'

export interface StageBgPresetMeta {
  id: StageBgPresetId
  label: string
  hint: string
  gradient: string
  tintColor: string
  swatch: string
}

export const STAGE_BG_PRESETS: StageBgPresetMeta[] = [
  {
    id: 'ROYAL_PURPLE',
    label: 'Royal Purple XPANSION',
    hint: 'Standar Resmi PPT',
    gradient: 'linear-gradient(125deg, #5A1CA0 0%, #241D78 52%, #0D3590 100%)',
    tintColor: 'transparent',
    swatch: 'from-[#6D24B8] via-[#261E7E] to-[#0D3590]',
  },
  {
    id: 'IMPERIAL_GOLD',
    label: 'Imperial Gold Launching',
    hint: 'Launching & Awarding',
    gradient: 'linear-gradient(125deg, #6E430C 0%, #2A194E 50%, #0A102E 100%)',
    tintColor: 'rgba(130, 82, 12, 0.36)',
    swatch: 'from-[#9A6012] via-[#2B174D] to-[#07091F]',
  },
  {
    id: 'GALA_NIGHT',
    label: 'Deep Gala Night',
    hint: 'Wisuda LDP & Malam',
    gradient: 'linear-gradient(125deg, #74105B 0%, #26144C 52%, #091338 100%)',
    tintColor: 'rgba(116, 16, 91, 0.32)',
    swatch: 'from-[#7A0E5C] via-[#24124A] to-[#050517]',
  },
  {
    id: 'EMERALD_TECH',
    label: 'Emerald Expansion',
    hint: 'Action Plan & Games',
    gradient: 'linear-gradient(125deg, #0E5A68 0%, #152B68 52%, #061430 100%)',
    tintColor: 'rgba(12, 90, 108, 0.38)',
    swatch: 'from-[#0E5A68] via-[#12265E] to-[#060D21]',
  },
]

export function getStageBackdropGradient(preset?: string): string {
  return STAGE_BG_PRESETS.find((p) => p.id === preset)?.gradient || STAGE_BG_PRESETS[0]!.gradient
}

export function getStageBackdropTint(preset?: string): string {
  return STAGE_BG_PRESETS.find((p) => p.id === preset)?.tintColor || 'transparent'
}
