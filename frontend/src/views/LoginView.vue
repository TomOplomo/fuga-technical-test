<script setup lang="ts">
import { ChevronRight, LoaderCircle } from '@lucide/vue'
import QRCode from 'qrcode'
import { onMounted, onUnmounted, ref, watchEffect } from 'vue'
import { useRouter } from 'vue-router'
import photoLandscape from '@/assets/login-bg.jpg'
import photoPortrait from '@/assets/login-bg-portrait.jpg'
import { useAuth, type Role } from '@/composables/useAuth'
import { useTheme } from '@/composables/useTheme'

const router = useRouter()
const { login } = useAuth()
const loading = ref<Role | null>(null)
const error = ref('')
const password = ref('')

// French menu of fugafamily.com, shown for the look only.
const menu = ['À propos', 'Nos adresses', 'Programmation', 'Carte cadeau', 'Votre événement', 'Fugazette', 'Jobs']

const roles: { role: Role; title: string; desc: string }[] = [
  { role: 'hr', title: 'RH', desc: 'Créer les fiches candidats et valider les embauches' },
  { role: 'manager', title: 'Manager / Chef', desc: 'Mener les entretiens, les essais et les débriefs' },
]

async function choose(role: Role) {
  if (loading.value) return
  loading.value = role
  error.value = ''
  try {
    await login(role, password.value)
    router.replace('/home')
  } catch (e) {
    error.value =
      (e as { code?: string }).code === 'invalid_password'
        ? 'Mot de passe incorrect.'
        : 'Le serveur ne répond pas. Vérifiez votre connexion, puis choisissez à nouveau votre profil.'
  } finally {
    loading.value = null
  }
}

// iOS Safari paints the area behind the clock from the html background. Give it
// the photo itself (in case the band is translucent) over the sky colour of its top.
const SKY = '#A5847A'
onMounted(() => (document.documentElement.style.background = `${SKY} url(${photoPortrait}) center top / cover no-repeat`))
onUnmounted(() => (document.documentElement.style.background = ''))

// Desktop only: QR code to open the app on a phone, in the colours of the current theme
// (cream on grey in dark mode: phone cameras read inverted codes).
const qr = ref('')
const { isDark } = useTheme()
if (window.matchMedia('(min-width: 768px)').matches) {
  watchEffect(() => {
    const color = isDark.value ? { dark: '#F8F4E8', light: '#1B1D21' } : { dark: '#134C81', light: '#F8F4E8' }
    QRCode.toDataURL(location.href, { margin: 0, width: 400, color })
      .then((url) => (qr.value = url))
      .catch(() => {})
  })
}
</script>

<template>
  <div class="flex min-h-0 flex-1 flex-col">
    <!-- Photo: top of the screen on mobile (the sheet rises over it), top two thirds on desktop -->
    <section class="relative flex min-h-0 flex-1 flex-col overflow-hidden md:h-2/3 md:flex-none">
      <picture>
        <source media="(min-width: 768px)" :srcset="photoLandscape" />
        <img :src="photoPortrait" alt="" class="absolute inset-0 size-full object-cover object-[50%_30%] md:object-[50%_45%]" />
      </picture>

      <!-- Header in the style of fugafamily.com. The desktop menu is decorative: it does nothing in this demo. -->
      <header
        class="relative mx-5 mt-[max(1rem,env(safe-area-inset-top))] flex flex-1 items-center justify-center gap-4 pb-8 md:mx-auto md:flex-none md:items-start md:justify-start md:pb-0 md:mt-8 md:w-full md:max-w-6xl md:px-10"
      >
        <p
          class="bg-primary px-3 py-1.5 font-heading text-2xl font-extrabold tracking-tight text-primary-foreground md:flex md:h-14 md:items-center md:px-4 md:text-3xl"
        >
          FUGA
        </p>
        <div class="ml-auto hidden items-start gap-3 md:flex" aria-hidden="true">
          <div class="hidden h-14 items-center gap-5 bg-background px-6 text-sm font-medium whitespace-nowrap text-primary xl:flex">
            <span v-for="item in menu" :key="item">{{ item }}</span>
          </div>
          <div class="flex h-14 items-center gap-1.5 bg-primary px-6 text-sm font-medium text-primary-foreground">
            Contact <ChevronRight class="size-4" />
          </div>
          <div class="flex flex-col gap-1.5 text-xs font-medium text-primary">
            <span class="bg-background px-2 py-1 underline">fr</span>
            <span class="bg-background px-2 py-1">en</span>
          </div>
        </div>
      </header>
    </section>

    <!-- Profile choice: a sheet rising over the photo on mobile, the cream bottom third on desktop -->
    <section
      class="relative -mt-8 rounded-t-xl bg-background px-6 pt-6 pb-[max(1.25rem,env(safe-area-inset-bottom))] md:mt-0 md:flex md:h-1/3 md:items-center md:rounded-none md:px-10 md:py-0"
    >
      <div class="md:mx-auto md:grid md:w-full md:max-w-6xl md:grid-cols-[1fr_1.4fr_auto] md:items-center md:gap-12">
        <h1
          class="font-sans text-base font-medium text-foreground md:font-heading md:text-3xl md:leading-tight xl:text-4xl md:font-extrabold md:text-primary"
        >
          Choisissez votre profil pour tester l'application
        </h1>

        <div class="mt-4 md:mt-0">
          <!-- Shared demo password, given with the link: the profile buttons send it -->
          <label for="demo-password" class="block text-sm font-medium text-foreground">Mot de passe de démo</label>
          <input
            id="demo-password"
            v-model="password"
            type="password"
            autocomplete="current-password"
            class="mt-1 h-11 w-full rounded-md border border-primary/40 bg-card px-3 text-base text-foreground outline-none focus-visible:border-primary focus-visible:ring-2 focus-visible:ring-primary/30"
            @keydown.enter.prevent
          />
          <ul class="mt-2 divide-y divide-primary/15">
            <li v-for="r in roles" :key="r.role">
              <button
                type="button"
                :disabled="!!loading"
                class="group flex min-h-20 w-full items-center gap-4 py-4 text-left disabled:opacity-60 md:min-h-0 md:py-3"
                @click="choose(r.role)"
              >
                <span class="min-w-0 flex-1">
                  <span class="block font-heading text-3xl leading-tight font-extrabold text-primary md:text-2xl">{{ r.title }}</span>
                  <span class="block text-sm text-foreground/80">{{ r.desc }}</span>
                </span>
                <span
                  class="grid size-12 shrink-0 place-items-center rounded-md border border-primary text-primary transition-colors group-hover:bg-primary group-hover:text-primary-foreground md:size-10"
                >
                  <LoaderCircle v-if="loading === r.role" class="size-5 animate-spin" aria-hidden="true" />
                  <ChevronRight v-else class="size-5" aria-hidden="true" />
                </span>
              </button>
            </li>
          </ul>
          <p v-if="error" role="alert" class="mt-2 text-sm font-medium text-brick">{{ error }}</p>
        </div>

        <!-- Desktop only: open the app on a phone -->
        <div v-if="qr" class="hidden w-40 flex-col items-center gap-3 border-l-2 border-primary/15 pl-12 text-center md:flex md:w-auto">
          <img :src="qr" alt="QR code pour ouvrir l'app sur téléphone" width="96" height="96" class="size-24" />
          <p class="max-w-36 text-xs">Testez aussi sur votre téléphone</p>
        </div>
      </div>
    </section>
  </div>
</template>
