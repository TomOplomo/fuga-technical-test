<script setup lang="ts">
import { Bell, CalendarDays, House, LayoutDashboard, LogOut, Moon, Sun, User, Users } from '@lucide/vue'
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

// Desktop: sidebar sections. A section stays active on its sub-pages (a candidate's record).
const sections = [
  { to: '/home', label: 'Tableau de bord', icon: LayoutDashboard },
  { to: '/candidates', label: 'Candidats', icon: Users },
  { to: '/planning', label: 'Planning des essais', icon: CalendarDays },
  { to: '/notifications', label: 'Rappels', icon: Bell },
]
const isActive = (to: string) => route.path === to || route.path.startsWith(`${to}/`)

// Mobile: bottom tab bar, only on the tab pages; every other page has its own back button.
const tabs = [
  { to: '/home', label: 'Accueil', icon: House },
  { to: '/candidates', label: 'Candidats', icon: Users },
  { to: '/planning', label: 'Planning', icon: CalendarDays },
  { to: '/notifications', label: 'Rappels', icon: Bell },
  { to: '/profile', label: 'Profil', icon: User },
]
const tabIndex = computed(() => tabs.findIndex((t) => t.to === route.path))
const onTab = computed(() => tabIndex.value >= 0)

// Simulated integrations: shown so the link to Skello and PayFit is visible, labelled as such.
const integrations = ['Skello', 'PayFit']

const name = computed(() => user.value?.name.split(' (')[0] ?? '')
const initials = computed(() => name.value.slice(0, 2).toUpperCase())
const roleLabel = computed(() => (user.value?.role === 'hr' ? 'RH' : 'Manager / Chef'))

function leave() {
  logout()
  router.replace('/login')
}
</script>

<template>
  <div class="relative flex min-h-0 flex-1">
    <!-- Desktop: fixed sidebar -->
    <aside class="hidden w-64 shrink-0 flex-col border-r bg-card md:flex">
      <RouterLink to="/home" class="flex h-16 items-center gap-2 border-b px-5">
        <span class="bg-primary px-2 py-0.5 font-heading text-lg font-extrabold text-primary-foreground">FUGA</span>
        <span class="text-sm font-medium text-muted-foreground">Recrutement</span>
      </RouterLink>

      <nav class="flex flex-col gap-0.5 p-3" aria-label="Navigation principale">
        <RouterLink
          v-for="s in sections"
          :key="s.to"
          :to="s.to"
          class="flex h-9 items-center gap-3 rounded-md px-3 text-sm font-medium transition-colors"
          :class="isActive(s.to) ? 'bg-accent text-accent-foreground' : 'text-muted-foreground hover:bg-muted hover:text-foreground'"
          :aria-current="isActive(s.to) ? 'page' : undefined"
        >
          <component :is="s.icon" class="size-4" aria-hidden="true" />
          {{ s.label }}
          <span v-if="badge(s.to)" class="ml-auto size-2 rounded-full bg-destructive">
            <span class="sr-only">Nouveau rappel</span>
          </span>
        </RouterLink>
      </nav>

      <div class="mt-auto border-t p-3">
        <p class="px-3 pb-1 text-xs font-medium text-muted-foreground">Intégrations</p>
        <ul>
          <li v-for="i in integrations" :key="i" class="flex h-8 items-center gap-2.5 px-3 text-sm">
            <span class="size-2 rounded-full bg-success-foreground" aria-hidden="true" />
            {{ i }}
            <span class="ml-auto text-xs text-muted-foreground">Simulé</span>
          </li>
        </ul>
      </div>

      <div class="flex items-center gap-2 border-t p-3">
        <RouterLink to="/profile" class="flex min-w-0 flex-1 items-center gap-2.5 rounded-md p-1.5 hover:bg-muted">
          <span class="grid size-8 shrink-0 place-items-center rounded-full bg-accent text-xs font-semibold text-accent-foreground">
            {{ initials }}
          </span>
          <span class="min-w-0">
            <span class="block truncate text-sm font-medium">{{ name }}</span>
            <span class="block text-xs text-muted-foreground">{{ roleLabel }}</span>
          </span>
        </RouterLink>
        <button
          type="button"
          :aria-label="isDark ? 'Passer en mode clair' : 'Passer en mode sombre'"
          class="grid size-8 cursor-pointer place-items-center rounded-md text-muted-foreground hover:bg-muted hover:text-foreground"
          @click="toggle"
        >
          <Sun v-if="isDark" class="size-4" aria-hidden="true" />
          <Moon v-else class="size-4" aria-hidden="true" />
        </button>
        <button
          type="button"
          aria-label="Se déconnecter"
          class="grid size-8 cursor-pointer place-items-center rounded-md text-muted-foreground hover:bg-muted hover:text-foreground"
          @click="leave"
        >
          <LogOut class="size-4" aria-hidden="true" />
        </button>
      </div>
    </aside>

    <div class="relative flex min-h-0 min-w-0 flex-1 flex-col">
      <!-- Keeps content clear of the iPhone clock -->
      <div class="h-[env(safe-area-inset-top)] shrink-0 md:hidden" aria-hidden="true" />

      <!-- The only scrolling area: the page itself never scrolls or bounces.
           relative: hidden inputs (sr-only is absolute) must stay inside it, or focusing one scrolls the whole page. -->
      <main class="relative min-h-0 flex-1 overflow-y-auto overscroll-contain">
        <div
          class="mx-auto flex max-w-6xl flex-col px-3 pt-5 md:px-8 md:py-8"
          :class="[route.meta.fill ? 'h-full' : 'min-h-full', onTab ? 'pb-[calc(max(0.75rem,env(safe-area-inset-bottom))+4.875rem)] md:pb-8' : 'pb-[max(1.5rem,env(safe-area-inset-bottom))]']"
        >
          <RouterView />
        </div>
      </main>

      <!-- Mobile: floating bar above the content (main pads its bottom to clear it).
           Absolute, not fixed, and off the screen edge: iOS 26 paints a band over fixed edge elements. -->
      <!-- Soft shadow on the screen's bottom edge, behind and below the bar -->
      <div
        v-if="onTab"
        class="pointer-events-none absolute inset-x-0 bottom-0 h-[calc(max(0.75rem,env(safe-area-inset-bottom))+5.5rem)] bg-gradient-to-t from-black/15 to-transparent md:hidden dark:from-black/45"
        aria-hidden="true"
      />
      <nav
        v-if="onTab"
        class="absolute inset-x-3 bottom-[max(0.75rem,env(safe-area-inset-bottom))] grid grid-cols-5 gap-1 rounded-full border bg-card/95 p-1.5 shadow-lg backdrop-blur md:hidden"
        aria-label="Navigation principale"
      >
        <!-- Active-tab indicator: slides between tabs. Width = one column (inner width minus padding and 4 gaps, / 5);
             each step moves one column plus one gap. Pill bar: the indicator is a pill too. -->
        <span
          class="absolute top-1.5 bottom-1.5 left-1.5 w-[calc((100%-28px)/5)] rounded-full bg-accent transition-transform duration-300 ease-out motion-reduce:transition-none"
          :style="{ transform: `translateX(calc(${tabIndex} * (100% + 4px)))` }"
          aria-hidden="true"
        />
        <RouterLink
          v-for="t in tabs"
          :key="t.to"
          :to="t.to"
          class="relative flex h-13 flex-col items-center justify-center gap-0.5 text-[11px] text-muted-foreground transition-colors"
          active-class="!text-accent-foreground font-medium"
        >
          <component :is="t.icon" class="size-5" aria-hidden="true" />
          <span v-if="badge(t.to)" class="absolute left-1/2 top-1.5 ml-1.5 size-2 rounded-full bg-destructive">
            <span class="sr-only">Nouveau rappel</span>
          </span>
          {{ t.label }}
        </RouterLink>
      </nav>
    </div>
  </div>
</template>
