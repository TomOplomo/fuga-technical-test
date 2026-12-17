<script setup lang="ts">
import { Bell, House, Moon, Sun, User, Users } from '@lucide/vue'
import { computed, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useAuth } from '@/composables/useAuth'
import { useReminders } from '@/composables/useReminders'
import { useTheme } from '@/composables/useTheme'

const router = useRouter()
const route = useRoute()
const { user, token, logout } = useAuth()
// An expired session (401 from the API) logs out: go back to the login screen.
watch(token, (t) => !t && router.replace('/login'))
const { isDark, toggle } = useTheme()
const { hasNew } = useReminders({ poll: true })
const badge = (to: string) => to === '/notifications' && hasNew.value

// One list, two renderings: bottom tab bar on mobile, top bar on desktop (CSS only).
const tabs = [
  { to: '/home', label: 'Accueil', icon: House },
  { to: '/candidates', label: 'Candidats', icon: Users },
  { to: '/notifications', label: 'Notifications', icon: Bell },
  { to: '/profile', label: 'Profil', icon: User },
]

// Mobile tab bar only on the tab pages; every other page has its own back button.
const tabIndex = computed(() => tabs.findIndex((t) => t.to === route.path))
const onTab = computed(() => tabIndex.value >= 0)

function leave() {
  logout()
  router.replace('/login')
}
</script>

<template>
  <div class="relative flex min-h-0 flex-1 flex-col">
    <!-- Keeps content clear of the iPhone clock; cream like the rest of the screen -->
    <div class="h-[env(safe-area-inset-top)] shrink-0" aria-hidden="true" />
    <!-- Desktop: classic top bar -->
    <header class="hidden border-b-2 bg-card md:block">
      <div class="mx-auto flex h-16 w-full max-w-7xl items-center gap-10 px-8">
        <RouterLink to="/home" class="font-heading text-2xl font-extrabold text-primary">FUGA</RouterLink>
        <!-- Text-only links: faded, blue on hover only -->
        <nav class="flex gap-8" aria-label="Navigation principale">
          <RouterLink
            v-for="t in tabs.slice(0, 3)"
            :key="t.to"
            :to="t.to"
            class="text-base text-foreground/50 transition-colors hover:text-primary"
          >
            {{ t.label }}
            <span v-if="badge(t.to)" class="ml-1 inline-block size-2 rounded-full bg-destructive align-top">
              <span class="sr-only">Nouveau rappel</span>
            </span>
          </RouterLink>
        </nav>
        <div class="ml-auto flex items-center gap-3">
          <button
            type="button"
            :aria-label="isDark ? 'Passer en mode clair' : 'Passer en mode sombre'"
            class="grid size-10 cursor-pointer place-items-center rounded-md border border-transparent text-primary hover:border-primary"
            @click="toggle"
          >
            <Sun v-if="isDark" class="size-5" aria-hidden="true" />
            <Moon v-else class="size-5" aria-hidden="true" />
          </button>
          <RouterLink
            to="/profile"
            :aria-label="`Profil de ${user?.name ?? ''}`"
            class="grid size-10 place-items-center rounded-md border border-transparent text-primary hover:border-primary"
          >
            <User class="size-6" aria-hidden="true" />
          </RouterLink>
          <!-- Filled pill; deliberately no hover effect beyond the pointer -->
          <button
            type="button"
            class="h-10 cursor-pointer rounded-md bg-primary px-5 text-base font-medium text-primary-foreground"
            @click="leave"
          >
            Déconnexion
          </button>
        </div>
      </div>
    </header>

    <!-- The only scrolling area: the page itself never scrolls or bounces.
         relative: hidden inputs (sr-only is absolute) must stay inside it, or focusing one scrolls the whole page. -->
    <main class="relative min-h-0 flex-1 overflow-y-auto overscroll-contain">
      <div
        class="mx-auto flex min-h-full max-w-5xl flex-col px-6 pt-6 md:py-10"
        :class="onTab ? 'pb-32' : 'pb-[max(1.5rem,env(safe-area-inset-bottom))]'"
      >
        <RouterView />
      </div>
    </main>

    <!-- Mobile: floating pill above the content (main pads its bottom to clear it).
         Absolute, not fixed, and off the screen edge: iOS 26 paints a band over fixed edge elements. -->
    <nav
      v-if="onTab"
      class="absolute inset-x-4 bottom-[max(1rem,env(safe-area-inset-bottom))] grid grid-cols-4 gap-1 rounded-xl border bg-card/90 p-1.5 shadow-lg backdrop-blur md:hidden"
      aria-label="Navigation principale"
    >
      <!-- Active-tab indicator: slides between tabs. Width = one column (inner width minus padding and 3 gaps, / 4);
           each step moves one column plus one gap. Radius = bar radius (24px) minus its padding (6px), so the curves stay parallel. -->
      <span
        class="absolute top-1.5 bottom-1.5 left-1.5 w-[calc((100%-24px)/4)] rounded-[18px] bg-muted transition-transform duration-300 ease-out motion-reduce:transition-none"
        :style="{ transform: `translateX(calc(${tabIndex} * (100% + 4px)))` }"
        aria-hidden="true"
      />
      <RouterLink
        v-for="t in tabs"
        :key="t.to"
        :to="t.to"
        class="relative flex h-14 flex-col items-center justify-center gap-0.5 rounded-[18px] text-xs text-foreground/50 transition-colors"
        active-class="!text-primary font-medium"
      >
        <component :is="t.icon" class="size-6" aria-hidden="true" />
        <span v-if="badge(t.to)" class="absolute left-1/2 top-2 ml-1.5 size-2.5 rounded-full bg-destructive">
          <span class="sr-only">Nouveau rappel</span>
        </span>
        {{ t.label }}
      </RouterLink>
    </nav>
  </div>
</template>
