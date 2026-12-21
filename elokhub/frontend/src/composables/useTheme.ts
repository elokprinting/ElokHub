import { ref, computed } from 'vue'

export type ElokTheme = 'dark' | 'light'

const THEME_STORAGE_KEY = 'elokhub_theme'

function readInitialTheme(): ElokTheme {
  try {
    const saved = localStorage.getItem(THEME_STORAGE_KEY)
    if (saved === 'light' || saved === 'dark') return saved
  } catch {
    // ignore storage errors
  }
  return 'dark'
}

const currentTheme = ref<ElokTheme>(readInitialTheme())

export function useTheme() {
  const isDark = computed(() => currentTheme.value === 'dark')

  function setTheme(next: ElokTheme) {
    currentTheme.value = next
    try {
      localStorage.setItem(THEME_STORAGE_KEY, next)
    } catch {
      // ignore storage errors
    }
  }

  function toggleTheme() {
    setTheme(currentTheme.value === 'dark' ? 'light' : 'dark')
  }

  return {
    theme: currentTheme,
    isDark,
    setTheme,
    toggleTheme,
  }
}
