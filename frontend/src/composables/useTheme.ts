import { computed, ref, watchEffect } from 'vue'

export type ThemeMode = 'system' | 'light' | 'dark'

const KEY = 'fuga.theme'
const mode = ref<ThemeMode>((localStorage.getItem(KEY) as ThemeMode | null) ?? 'system')
const media = matchMedia('(prefers-color-scheme: dark)')
const systemDark = ref(media.matches)
media.addEventListener('change', (e) => (systemDark.value = e.matches))

const isDark = computed(() => (mode.value === 'system' ? systemDark.value : mode.value === 'dark'))

watchEffect(() => localStorage.setItem(KEY, mode.value))
// App-wide, login and install screens included.
watchEffect(() => document.documentElement.classList.toggle('dark', isDark.value))

export function useTheme() {
  return {
    mode,
    isDark,
    toggle: () => (mode.value = isDark.value ? 'light' : 'dark'),
  }
}
