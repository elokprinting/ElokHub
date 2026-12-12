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
  swatch: string
}

export const STAGE_BG_PRESETS: StageBgPresetMeta[] = [
  {
    id: 'ROYAL_PURPLE',
    label: 'Royal Purple XPANSION',
    hint: 'Pembukaan & Resmi',
    gradient: 'radial-gradient(circle at 18% 22%, #4A1985 0%, #192260 45%, #070A24 100%)',
    swatch: 'from-[#4A1985] via-[#192260] to-[#070A24]',
  },
  {
    id: 'IMPERIAL_GOLD',
    label: 'Imperial Gold Launching',
    hint: 'Launching & Awarding',
    gradient: 'radial-gradient(circle at 24% 20%, #7C4A0B 0%, #2B174D 48%, #07091F 100%)',
    swatch: 'from-[#9A6012] via-[#2B174D] to-[#07091F]',
  },
  {
    id: 'GALA_NIGHT',
    label: 'Deep Gala Night',
    hint: 'Wisuda LDP & Malam',
    gradient: 'radial-gradient(circle at 75% 22%, #7A0E5C 0%, #24124A 50%, #050517 100%)',
    swatch: 'from-[#7A0E5C] via-[#24124A] to-[#050517]',
  },
  {
    id: 'EMERALD_TECH',
    label: 'Emerald Expansion',
    hint: 'Action Plan & Games',
    gradient: 'radial-gradient(circle at 22% 24%, #0E5A68 0%, #12265E 50%, #060D21 100%)',
    swatch: 'from-[#0E5A68] via-[#12265E] to-[#060D21]',
  },
]

export function getStageBackdropGradient(preset?: string): string {
  return STAGE_BG_PRESETS.find((p) => p.id === preset)?.gradient || STAGE_BG_PRESETS[0]!.gradient
}
