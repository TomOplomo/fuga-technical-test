import { createApp } from 'vue'
import App from './App.vue'
import { router } from './router'
import './style.css'
import './composables/useTheme' // applies the theme before the first paint

// Installed iOS app with a translucent status bar: the page starts under the clock but
// innerHeight is one status bar short (793 px on an 852 px iPhone) while 100dvh is not,
// so neither fits. Give the body the real screen height instead (read in style.css).
function fixIosStandaloneHeight() {
  const ios = (navigator as Navigator & { standalone?: boolean }).standalone === true
  const portrait = innerWidth === screen.width // iOS keeps screen.* in portrait
  if (ios && portrait) document.documentElement.style.setProperty('--app-h', `${screen.height}px`)
  else document.documentElement.style.removeProperty('--app-h')
}
fixIosStandaloneHeight()
addEventListener('resize', fixIosStandaloneHeight)

createApp(App).use(router).mount('#app')
