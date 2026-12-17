import { createApp } from 'vue'
import App from './App.vue'
import { router } from './router'
import './style.css'
import './composables/useTheme' // applies the theme before the first paint

// Installed iOS app with a translucent status bar: the page starts under the clock but
// innerHeight is one status bar short (793 px on an 852 px iPhone) while 100dvh is not,
// so neither fits. Give the body the real screen height instead (read in style.css).
const iosApp = (navigator as Navigator & { standalone?: boolean }).standalone === true
const root = document.documentElement

// The keyboard (iOS): the page is not resized. iOS slides the keyboard over it and pans the
// visible area (visualViewport) up to the field, by its own amount. So when the keyboard is
// open, the body takes exactly the visible area: its height, and its offset (--vv-top), so
// nothing is pushed above the screen or cut under the keyboard. The field's own view
// (main) then scrolls the field into place. Android resizes the page itself: offset 0, no-op.
function fit() {
  const vv = window.visualViewport
  const keyboard = vv && innerHeight - vv.height > 100 // smaller gaps are toolbars, not a keyboard
  if (keyboard) {
    root.style.setProperty('--app-h', `${vv.height}px`)
    root.style.setProperty('--vv-top', `${vv.offsetTop}px`)
  } else {
    root.style.removeProperty('--vv-top')
    const portrait = innerWidth === screen.width // iOS keeps screen.* in portrait
    if (iosApp && portrait) root.style.setProperty('--app-h', `${screen.height}px`)
    else root.style.removeProperty('--app-h')
  }
}
fit()
addEventListener('resize', fit)
window.visualViewport?.addEventListener('resize', fit)
window.visualViewport?.addEventListener('scroll', fit) // the user drags the page while typing
// Keyboard open: keep the focused field in view inside its scrolling container.
window.visualViewport?.addEventListener('resize', () => {
  const el = document.activeElement
  if (root.style.getPropertyValue('--vv-top') && el instanceof HTMLElement && el.matches('input, textarea, select'))
    el.scrollIntoView({ block: 'nearest' })
})

// iOS ignores user-scalable=no in Safari and sends pinches as gesture events: cancel them.
document.addEventListener('gesturestart', (e) => e.preventDefault())

createApp(App).use(router).mount('#app')
