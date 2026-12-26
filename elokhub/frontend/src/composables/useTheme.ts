import { ref, computed } from 'vue'

export type ElokTheme = 'dark' | 'light'

const PARTICIPANT_THEME_KEY = 'elokhub_theme'
const PARTICIPANT_THEME_MANUAL_KEY = 'elokhub_theme_manual'
const PANITIA_THEME_KEY = 'elokhub_panitia_theme'

function readStoredTheme(key: string, fallback: ElokTheme): ElokTheme {
  try {
    const saved = localStorage.getItem(key)
    if (saved === 'light' || saved === 'dark') return saved
  } catch {
    // ignore storage errors
  }
  return fallback
}

const currentTheme = ref<ElokTheme>(readStoredTheme(PARTICIPANT_THEME_KEY, 'dark'))
const currentPanitiaTheme = ref<ElokTheme>(readStoredTheme(PANITIA_THEME_KEY, 'dark'))
const hubModeLocked = ref(false)

/**
 * Participant / Public ElokHub Light/Dark theme state.
 * Can be guided or locked by committee via HubThemeConfig.
 */
export function useTheme() {
  const isDark = computed(() => currentTheme.value === 'dark')

  function setTheme(next: ElokTheme, markManual = true) {
    currentTheme.value = next
    try {
      localStorage.setItem(PARTICIPANT_THEME_KEY, next)
      if (markManual) localStorage.setItem(PARTICIPANT_THEME_MANUAL_KEY, '1')
    } catch {
      // ignore storage errors
    }
  }

  function toggleTheme() {
    if (hubModeLocked.value) return
    setTheme(currentTheme.value === 'dark' ? 'light' : 'dark', true)
  }

  return {
    theme: currentTheme,
    isDark,
    isModeLocked: computed(() => hubModeLocked.value),
    setTheme,
    toggleTheme,
  }
}

export function applyHubDefaultMode(defaultMode: ElokTheme, lockMode: boolean) {
  hubModeLocked.value = Boolean(lockMode)
  if (lockMode) {
    currentTheme.value = defaultMode
    return
  }
  let hasManualChoice = false
  try {
    hasManualChoice = localStorage.getItem(PARTICIPANT_THEME_MANUAL_KEY) === '1'
  } catch {
    hasManualChoice = false
  }
  if (!hasManualChoice) {
    currentTheme.value = defaultMode
  }
}

/**
 * Dedicated Committee ("Studio Pro Netral") Light/Dark theme state.
 * Completely independent from the public ElokHub event theme.
 */
export function usePanitiaTheme() {
  const isDark = computed(() => currentPanitiaTheme.value === 'dark')

  function setTheme(next: ElokTheme) {
    currentPanitiaTheme.value = next
    try {
      localStorage.setItem(PANITIA_THEME_KEY, next)
    } catch {
      // ignore storage errors
    }
  }

  function toggleTheme() {
    setTheme(currentPanitiaTheme.value === 'dark' ? 'light' : 'dark')
  }

  return {
    theme: currentPanitiaTheme,
    isDark,
    setTheme,
    toggleTheme,
  }
}
