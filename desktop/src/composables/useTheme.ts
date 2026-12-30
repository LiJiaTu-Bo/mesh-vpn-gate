import { ref } from 'vue'
import type { ThemeMode } from '../types'

const STORAGE_KEY = 'vpn_desktop_theme'

export function useTheme() {
  const theme = ref<ThemeMode>(localStorage.getItem(STORAGE_KEY) === 'dark' ? 'dark' : 'light')

  function applyTheme(next: ThemeMode) {
    theme.value = next
    document.documentElement.dataset.theme = next
    localStorage.setItem(STORAGE_KEY, next)
  }

  function toggleTheme() {
    applyTheme(theme.value === 'light' ? 'dark' : 'light')
  }

  function initTheme() {
    applyTheme(theme.value)
  }

  return { theme, applyTheme, toggleTheme, initTheme }
}
