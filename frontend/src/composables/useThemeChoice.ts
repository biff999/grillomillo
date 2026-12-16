import { ref } from 'vue'
import { useTheme } from 'vuetify'

export type ThemeChoice = 'light' | 'dark' | 'system'

// Shared module-level state: App.vue applies it, the account page changes it.
const choice = ref<ThemeChoice>((localStorage.getItem('theme') as ThemeChoice) || 'system')
const systemDarkQuery = window.matchMedia('(prefers-color-scheme: dark)')

export function useThemeChoice() {
  const theme = useTheme()

  function apply() {
    theme.global.name.value =
      choice.value === 'system' ? (systemDarkQuery.matches ? 'dark' : 'light') : choice.value
  }

  function setChoice(value: ThemeChoice) {
    choice.value = value
    if (value === 'system') {
      localStorage.removeItem('theme')
    } else {
      localStorage.setItem('theme', value)
    }
    apply()
  }

  /** Applies the theme now and follows OS changes while 'system' is chosen. Returns a cleanup function. */
  function follow() {
    const onChange = () => {
      if (choice.value === 'system') apply()
    }
    apply()
    systemDarkQuery.addEventListener('change', onChange)
    return () => systemDarkQuery.removeEventListener('change', onChange)
  }

  return { choice, setChoice, follow }
}
