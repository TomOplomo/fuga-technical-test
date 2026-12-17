<script setup lang="ts">
import { ChevronRight, Users } from '@lucide/vue'
import { computed } from 'vue'
import Badge from '@/components/Badge.vue'
import { Button } from '@/components/ui/button'
import { contractLabel, positionLabel, stageGroups, stageLabels, stageTone } from '@/composables/useCandidates'
import { useReminders } from '@/composables/useReminders'
import { hour, sameDay, startOfWeek, trialsOn, weekDays } from '@/composables/useWeek'

// Same list as the reminders: one request for the whole page.
const { candidates, loaded, error, refresh } = useReminders()

const now = new Date()
const today = now.toLocaleDateString('fr-FR', { weekday: 'long', day: 'numeric', month: 'long' })
const WEEK_MS = 7 * 24 * 3_600_000

const open = computed(() => candidates.value.filter((c) => c.stage !== 'rejected' && c.stage !== 'validated'))
const upcoming = computed(() =>
  candidates.value.filter((c) => c.trial_at && !c.debriefed_at && Date.parse(c.trial_at) > now.getTime()),
)
const hired = computed(() => candidates.value.filter((c) => c.stage === 'validated'))

const kpis = computed(() => {
  const added = candidates.value.filter((c) => now.getTime() - Date.parse(c.created_at) < WEEK_MS).length
  const todayTrials = upcoming.value.filter((c) => sameDay(new Date(c.trial_at!), now)).length
  const toValidate = candidates.value.filter((c) => c.stage === 'hr_to_validate').length
  const byContract = (['cdi', 'cdd', 'extra'] as const)
    .map((t) => ({ t, n: hired.value.filter((c) => c.contract_type === t).length }))
    .filter((x) => x.n)
    .map((x) => `${x.n} ${contractLabel(x.t)}`)
    .join(' · ')
  return [
    { label: 'Candidats en cours', value: open.value.length, note: added ? `+${added} cette semaine` : 'Aucun nouveau cette semaine', tone: added ? 'text-success-foreground' : '' },
    { label: 'Essais à venir', value: upcoming.value.length, note: todayTrials ? `Dont ${todayTrials} aujourd'hui` : "Aucun aujourd'hui", tone: '' },
    { label: 'À valider par les RH', value: toValidate, note: toValidate ? 'Dossiers à finaliser' : 'Rien en attente', tone: toValidate ? 'text-warning-foreground' : '' },
    { label: 'Embauches validées', value: hired.value.length, note: byContract || 'Aucune pour l’instant', tone: '' },
  ]
})

// The hiring process, step by step: how many candidates are at each one right now.
const funnel = computed(() => {
  const rows = stageGroups
    .filter((g) => g.label !== 'Non retenus')
    .map((g) => ({ ...g, done: g.stages.includes('validated'), count: candidates.value.filter((c) => g.stages.includes(c.stage)).length }))
  const max = Math.max(1, ...rows.map((r) => r.count))
  return rows.map((r) => ({ ...r, width: `${(r.count / max) * 100}%` }))
})

const week = computed(() =>
  weekDays(startOfWeek(now)).map((d) => ({
    date: d,
    isToday: sameDay(d, now),
    day: d.toLocaleDateString('fr-FR', { weekday: 'short' }).replace('.', ''),
    num: d.getDate(),
    trials: trialsOn(d, candidates.value),
  })),
)
const weekTrials = computed(() => week.value.flatMap((d) => d.trials.map((c) => ({ c, d }))))

const recent = computed(() =>
  [...candidates.value].sort((a, b) => Date.parse(b.updated_at) - Date.parse(a.updated_at)).slice(0, 5),
)
const ago = (iso: string) => {
  const min = Math.round((Date.now() - Date.parse(iso)) / 60_000)
  if (min < 1) return "À l'instant"
  if (min < 60) return `Il y a ${min} min`
  if (min < 24 * 60) return `Il y a ${Math.round(min / 60)} h`
  return new Date(iso).toLocaleDateString('fr-FR', { day: 'numeric', month: 'short' })
}

const card = 'rounded-md border bg-card'
const cardHead = 'flex items-center justify-between gap-3 border-b px-4 py-3'
const cardTitle = 'text-sm font-semibold'
// Mobile: the chevron alone (with a tap area around it); desktop: label and chevron.
const link = '-my-1.5 -mr-2 inline-flex size-8 items-center justify-center text-sm font-medium text-primary md:mr-0 md:size-auto md:gap-1 md:hover:underline'
</script>

<template>
  <div class="flex flex-1 flex-col gap-6">
    <header class="flex flex-wrap items-end justify-between gap-4">
      <div>
        <h1 class="text-2xl md:text-3xl">Tableau de bord</h1>
        <p class="mt-1 text-sm text-muted-foreground first-letter:uppercase">{{ today }}</p>
      </div>
    </header>

    <p v-if="!loaded && !error" role="status" class="text-sm text-muted-foreground">Chargement…</p>
    <div v-else-if="!loaded" :class="[card, 'space-y-3 p-4']" role="alert">
      <p>{{ error }}</p>
      <Button variant="outline" class="h-9" @click="refresh">Réessayer</Button>
    </div>

    <template v-else>
      <!-- Key figures -->
      <section aria-label="Chiffres clés" class="grid grid-cols-2 gap-3 lg:grid-cols-4">
        <div v-for="k in kpis" :key="k.label" :class="[card, 'p-4']">
          <p class="text-xs font-medium text-muted-foreground">{{ k.label }}</p>
          <p class="mt-1 font-heading text-3xl font-bold tabular-nums">{{ k.value }}</p>
          <p class="mt-1 text-xs text-muted-foreground" :class="k.tone">{{ k.note }}</p>
        </div>
      </section>

      <div class="grid gap-3 lg:grid-cols-5">
        <!-- Funnel: candidates at each step -->
        <section :class="[card, 'lg:col-span-2']">
          <div :class="cardHead"><h2 :class="cardTitle">Candidats par étape</h2></div>
          <ul class="space-y-3 p-4">
            <li v-for="s in funnel" :key="s.label" class="grid grid-cols-[6.5rem_1fr_1.5rem] items-center gap-3 text-sm">
              <span class="text-muted-foreground">{{ s.label }}</span>
              <span class="h-2 overflow-hidden rounded-full bg-muted">
                <span
                  class="block h-full rounded-full transition-[width] duration-500"
                  :class="s.done ? 'bg-success-foreground' : 'bg-primary'"
                  :style="{ width: s.width }"
                />
              </span>
              <span class="text-right font-medium tabular-nums">{{ s.count }}</span>
            </li>
          </ul>
        </section>

        <!-- This week's trials, as in a staff schedule -->
        <section :class="[card, 'flex flex-col lg:col-span-3']">
          <div :class="cardHead">
            <h2 :class="cardTitle">Essais de la semaine</h2>
            <RouterLink to="/planning" aria-label="Planning" :class="link"><span class="hidden md:inline">Planning</span> <ChevronRight class="size-4" aria-hidden="true" /></RouterLink>
          </div>
          <!-- Desktop: 7 days side by side -->
          <div class="hidden flex-1 grid-cols-7 divide-x md:grid">
            <div v-for="d in week" :key="d.num" class="min-h-32 p-2" :class="d.isToday && 'bg-accent/40'">
              <p class="mb-2 text-center text-xs" :class="d.isToday ? 'font-semibold text-accent-foreground' : 'text-muted-foreground'">
                <span class="capitalize">{{ d.day }}</span> {{ d.num }}
              </p>
              <RouterLink
                v-for="c in d.trials"
                :key="c.id"
                :to="`/candidates/${c.id}`"
                class="mb-1 block rounded-sm border-l-2 border-primary bg-info px-1.5 py-1 text-xs text-info-foreground hover:brightness-95"
              >
                <span class="block font-semibold tabular-nums">{{ hour(c.trial_at!) }}</span>
                <span class="block truncate">{{ c.first_name }} {{ c.last_name[0] }}.</span>
              </RouterLink>
            </div>
          </div>
          <!-- Mobile: the week's trials as a list -->
          <ul class="divide-y md:hidden">
            <li v-for="{ c, d } in weekTrials" :key="c.id">
              <RouterLink :to="`/candidates/${c.id}`" class="flex items-center gap-3 px-4 py-3 hover:bg-muted">
                <span class="w-14 shrink-0 text-xs text-muted-foreground"><span class="capitalize">{{ d.day }}</span> {{ d.num }}</span>
                <span class="w-12 shrink-0 text-sm font-semibold tabular-nums">{{ hour(c.trial_at!) }}</span>
                <span class="min-w-0 flex-1 truncate text-sm">{{ c.first_name }} {{ c.last_name }}</span>
                <span class="text-xs text-muted-foreground">{{ positionLabel(c.position) }}</span>
              </RouterLink>
            </li>
            <li v-if="!weekTrials.length" class="px-4 py-6 text-center text-sm text-muted-foreground">Aucun essai cette semaine.</li>
          </ul>
        </section>
      </div>

      <!-- Latest activity -->
      <section :class="card">
        <div :class="cardHead">
          <h2 :class="cardTitle">Derniers candidats modifiés</h2>
          <RouterLink to="/candidates" aria-label="Tous les candidats" :class="link"><span class="hidden md:inline">Tous les candidats</span> <ChevronRight class="size-4" aria-hidden="true" /></RouterLink>
        </div>
        <div v-if="!recent.length" class="flex flex-col items-center gap-2 px-4 py-10 text-center text-sm text-muted-foreground">
          <Users class="size-6" aria-hidden="true" />
          Aucun candidat pour l'instant.
        </div>
        <!-- Desktop: table -->
        <table v-if="recent.length" class="hidden w-full text-sm md:table">
          <thead>
            <tr class="text-left text-xs text-muted-foreground">
              <th class="px-4 py-2 font-medium">Candidat</th>
              <th class="px-4 py-2 font-medium">Poste</th>
              <th class="px-4 py-2 font-medium">Contrat</th>
              <th class="px-4 py-2 font-medium">Étape</th>
              <th class="px-4 py-2 text-right font-medium">Mis à jour</th>
            </tr>
          </thead>
          <tbody class="divide-y border-t">
            <tr v-for="c in recent" :key="c.id" class="cursor-pointer hover:bg-muted" @click="$router.push(`/candidates/${c.id}`)">
              <td class="px-4 py-2.5 font-medium">
                <RouterLink :to="`/candidates/${c.id}`" @click.stop>{{ c.first_name }} {{ c.last_name }}</RouterLink>
              </td>
              <td class="px-4 py-2.5 text-muted-foreground">{{ positionLabel(c.position) }}</td>
              <td class="px-4 py-2.5 text-muted-foreground">{{ contractLabel(c.contract_type) }}</td>
              <td class="px-4 py-2.5"><Badge :tone="stageTone[c.stage]">{{ stageLabels[c.stage] }}</Badge></td>
              <td class="px-4 py-2.5 text-right text-muted-foreground">{{ ago(c.updated_at) }}</td>
            </tr>
          </tbody>
        </table>
        <!-- Mobile: rows -->
        <ul class="divide-y md:hidden">
          <li v-for="c in recent" :key="c.id">
            <RouterLink :to="`/candidates/${c.id}`" class="flex items-center gap-3 px-4 py-3 hover:bg-muted">
              <span class="min-w-0 flex-1">
                <span class="block truncate text-sm font-medium">{{ c.first_name }} {{ c.last_name }}</span>
                <span class="block truncate text-xs text-muted-foreground">
                  {{ positionLabel(c.position) }} · {{ contractLabel(c.contract_type) }} · {{ ago(c.updated_at) }}
                </span>
              </span>
              <Badge :tone="stageTone[c.stage]">{{ stageLabels[c.stage] }}</Badge>
            </RouterLink>
          </li>
        </ul>
      </section>
    </template>
  </div>
</template>
