<script setup lang="ts">
import { ChevronLeft, ChevronRight } from '@lucide/vue'
import { computed, ref } from 'vue'
import { Button } from '@/components/ui/button'
import { contractLabel, positionLabel } from '@/composables/useCandidates'
import { useReminders } from '@/composables/useReminders'
import { hour, sameDay, SHIFT_HOURS, startOfWeek, trialsOn, weekDays } from '@/composables/useWeek'

// Trials of one week, laid out like the staff schedule they are sent to (Skello, simulated).
const { candidates, loaded, error, refresh } = useReminders()

const today = new Date()
const monday = ref(startOfWeek(today))
const shift = (weeks: number) => {
  const d = new Date(monday.value)
  d.setDate(d.getDate() + 7 * weeks)
  monday.value = d
}
const isThisWeek = computed(() => sameDay(monday.value, startOfWeek(today)))

const days = computed(() =>
  weekDays(monday.value).map((d) => ({
    key: d.toISOString(),
    isToday: sameDay(d, today),
    day: d.toLocaleDateString('fr-FR', { weekday: 'long' }),
    date: d.toLocaleDateString('fr-FR', { day: 'numeric', month: 'short' }),
    trials: trialsOn(d, candidates.value),
  })),
)
const count = computed(() => days.value.reduce((n, d) => n + d.trials.length, 0))

const range = computed(() => {
  const end = new Date(monday.value)
  end.setDate(end.getDate() + 6)
  const f = (d: Date, o: Intl.DateTimeFormatOptions) => d.toLocaleDateString('fr-FR', o)
  return `${f(monday.value, { day: 'numeric', month: 'long' })} – ${f(end, { day: 'numeric', month: 'long', year: 'numeric' })}`
})

const until = (iso: string) => hour(new Date(Date.parse(iso) + SHIFT_HOURS * 3_600_000).toISOString())
</script>

<template>
  <div class="flex flex-1 flex-col gap-6">
    <header class="flex flex-wrap items-end justify-between gap-4">
      <div>
        <h1 class="text-2xl md:text-3xl">Planning des essais</h1>
        <p class="mt-1 text-sm text-muted-foreground">
          Chaque essai est envoyé à Skello comme un créneau de {{ SHIFT_HOURS }} h (simulé).
        </p>
      </div>
      <div class="flex items-center gap-2">
        <Button variant="outline" size="icon" class="size-9" aria-label="Semaine précédente" @click="shift(-1)">
          <ChevronLeft aria-hidden="true" />
        </Button>
        <Button variant="outline" class="h-9 px-3" :disabled="isThisWeek" @click="monday = startOfWeek(today)">Cette semaine</Button>
        <Button variant="outline" size="icon" class="size-9" aria-label="Semaine suivante" @click="shift(1)">
          <ChevronRight aria-hidden="true" />
        </Button>
      </div>
    </header>

    <p class="-mt-3 text-sm font-medium">
      {{ range }} <span class="font-normal text-muted-foreground">· {{ count }} essai{{ count > 1 ? 's' : '' }}</span>
    </p>

    <p v-if="!loaded && !error" role="status" class="text-sm text-muted-foreground">Chargement…</p>
    <div v-else-if="!loaded" class="space-y-3 rounded-md border bg-card p-4" role="alert">
      <p>{{ error }}</p>
      <Button variant="outline" class="h-9" @click="refresh">Réessayer</Button>
    </div>

    <template v-else>
      <!-- Desktop: the week as 7 columns -->
      <div class="hidden grid-cols-7 overflow-hidden rounded-md border bg-card md:grid">
        <div v-for="d in days" :key="d.key" class="flex min-h-80 flex-col border-r last:border-r-0">
          <div class="border-b px-3 py-2" :class="d.isToday && 'bg-accent'">
            <p class="text-xs capitalize" :class="d.isToday ? 'font-semibold text-accent-foreground' : 'text-muted-foreground'">{{ d.day }}</p>
            <p class="text-sm font-semibold" :class="d.isToday && 'text-accent-foreground'">{{ d.date }}</p>
          </div>
          <div class="flex flex-col gap-2 p-2">
            <RouterLink
              v-for="c in d.trials"
              :key="c.id"
              :to="`/candidates/${c.id}`"
              class="rounded-sm border-l-2 border-primary bg-info p-2 text-xs text-info-foreground hover:brightness-95"
            >
              <span class="block font-semibold tabular-nums">{{ hour(c.trial_at!) }} – {{ until(c.trial_at!) }}</span>
              <span class="mt-0.5 block truncate text-sm font-medium">{{ c.first_name }} {{ c.last_name }}</span>
              <span class="block truncate">{{ positionLabel(c.position) }} · {{ contractLabel(c.contract_type) }}</span>
              <span v-if="c.debriefed_at" class="mt-1 block font-medium">Débrief fait</span>
            </RouterLink>
          </div>
        </div>
      </div>

      <!-- Mobile: days with trials, as a list -->
      <div class="flex flex-col gap-4 md:hidden">
        <template v-for="d in days" :key="d.key">
          <section v-if="d.trials.length">
            <h2 class="mb-2 text-sm font-semibold capitalize" :class="d.isToday && 'text-primary'">
              {{ d.day }} {{ d.date }}<span v-if="d.isToday" class="font-normal normal-case"> · aujourd'hui</span>
            </h2>
            <ul class="divide-y overflow-hidden rounded-md border bg-card">
              <li v-for="c in d.trials" :key="c.id">
                <RouterLink :to="`/candidates/${c.id}`" class="flex items-center gap-3 px-4 py-3 hover:bg-muted">
                  <span class="w-24 shrink-0 text-sm font-semibold tabular-nums">{{ hour(c.trial_at!) }} – {{ until(c.trial_at!) }}</span>
                  <span class="min-w-0 flex-1">
                    <span class="block truncate text-sm font-medium">{{ c.first_name }} {{ c.last_name }}</span>
                    <span class="block truncate text-xs text-muted-foreground">{{ positionLabel(c.position) }} · {{ contractLabel(c.contract_type) }}</span>
                  </span>
                  <ChevronRight class="size-4 shrink-0 text-muted-foreground" aria-hidden="true" />
                </RouterLink>
              </li>
            </ul>
          </section>
        </template>
        <p v-if="!count" class="rounded-md border border-dashed px-4 py-10 text-center text-sm text-muted-foreground">
          Aucun essai cette semaine.
        </p>
      </div>
    </template>
  </div>
</template>
