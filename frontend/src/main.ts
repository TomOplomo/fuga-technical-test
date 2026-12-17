import { createApp } from 'vue'
import App from './App.vue'
import { router } from './router'
import './style.css'
import './composables/useTheme' // applies the theme before the first paint

// Installed iOS app with a translucent status bar: the page starts under the clock but
// innerHeight is one status bar short (793 px on an 852 px iPhone) while 100dvh is not,
// so neither fits. Give the body the real screen height instead (read in style.css).
//
// The keyboard: iOS does not resize the page, it slides the keyboard over it and later
// scrolls the window to the field, a beat behind. Instead the body shrinks to the visible
// height (visualViewport), so the field's own view scrolls it into place. From the second
// opening on, the last keyboard height is applied as soon as a field gets focus, and the
// body's height transition (style.css) runs alongside the keyboard's slide.
const iosApp = (navigator as Navigator & { standalone?: boolean }).standalone === true
const root = document.documentElement
let keyboard = 0 // last keyboard height seen, in px

const isField = (el: Element | null) =>
  el instanceof HTMLTextAreaElement ||
  el instanceof HTMLSelectElement ||
  (el instanceof HTMLInputElement && !['radio', 'checkbox', 'file', 'button', 'submit'].includes(el.type))

function fullHeight() {
  return innerWidth === screen.width ? screen.height : innerHeight // iOS keeps screen.* in portrait
}

function fit() {
  const vv = window.visualViewport
  const open = vv ? Math.max(0, Math.round(innerHeight - vv.height)) : 0
  if (open > 100) keyboard = open // smaller gaps are toolbars, not a keyboard
  root.style.setProperty('--app-h', `${fullHeight() - (open > 100 ? open : 0)}px`)
  scrollTo(0, 0) // undo the window scroll iOS adds when the keyboard opens
  if (open > 100 && isField(document.activeElement)) document.activeElement!.scrollIntoView({ block: 'center' })
}

if (iosApp) {
  root.classList.add('ios-app')
  fit()
  addEventListener('resize', fit)
  window.visualViewport?.addEventListener('resize', fit)
  // Move up with the keyboard, not after it (needs one opening to know its height).
  addEventListener('focusin', (e) => {
    if (keyboard && isField(e.target as Element)) root.style.setProperty('--app-h', `${fullHeight() - keyboard}px`)
  })
  // Leaving all fields: back to full height, unless focus just moved to another field.
  addEventListener('focusout', () => setTimeout(() => !isField(document.activeElement) && fit(), 50))
}

createApp(App).use(router).mount('#app')
