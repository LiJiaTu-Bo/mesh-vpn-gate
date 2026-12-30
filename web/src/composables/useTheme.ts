import { ref } from 'vue'
import type { ThemeMode } from '../types'

const STORAGE_KEY = 'vpn_manage_theme'

export function useTheme() {
  const theme = ref<ThemeMode>(localStorage.getItem(STORAGE_KEY) === 'light' ? 'light' : 'dark')

  function applyTheme(next: ThemeMode) {
    theme.value = next
    document.documentElement.dataset.theme = next
    localStorage.setItem(STORAGE_KEY, next)
  }

  function toggleTheme() {
    applyTheme(theme.value === 'dark' ? 'light' : 'dark')
  }

  function initTheme() {
    applyTheme(theme.value)
  }

  return { theme, applyTheme, toggleTheme, initTheme }
}
