import { ref } from 'vue'

interface InstallEvent extends Event {
  prompt(): Promise<void>
}

const SKIP_KEY = 'fuga_install_skipped'

// Module level: beforeinstallprompt can fire before any component mounts.
const deferred = ref<InstallEvent | null>(null)
window.addEventListener('beforeinstallprompt', (e) => {
  e.preventDefault()
  deferred.value = e as InstallEvent
})
window.addEventListener('appinstalled', () => (deferred.value = null))

const isMobile = () =>
  window.matchMedia('(max-width: 767px)').matches || window.matchMedia('(pointer: coarse)').matches
const isInstalled = () =>
  window.matchMedia('(display-mode: standalone)').matches ||
  (navigator as Navigator & { standalone?: boolean }).standalone === true
// iPadOS reports as Mac with touch points.
const isIos = /iphone|ipad|ipod/i.test(navigator.userAgent) ||
  (navigator.userAgent.includes('Macintosh') && navigator.maxTouchPoints > 1)

export function shouldShowInstall() {
  return isMobile() && !isInstalled() && !localStorage.getItem(SKIP_KEY)
}

export function skipInstall() {
  localStorage.setItem(SKIP_KEY, '1')
}

export function usePwaInstall() {
  async function install() {
    if (!deferred.value) return
    await deferred.value.prompt()
    deferred.value = null
  }
  return { canPrompt: deferred, isIos, install, skipInstall }
}
