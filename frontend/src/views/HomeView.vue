<script setup lang="ts">
import { Bell, ChevronRight, Users } from '@lucide/vue'
import { computed } from 'vue'
import { Button } from '@/components/ui/button'
import { useAuth } from '@/composables/useAuth'
import { contractLabel, positionLabel, type Stage, stageLabels } from '@/composables/useCandidates'
import { useReminders } from '@/composables/useReminders'

const { user } = useAuth()
// Same list as the reminders: one request for the whole page.
const { candidates, reminders, loaded, error, refresh } = useReminders()

const today = new Date().toLocaleDateString('fr-FR', { weekday: 'long', day: 'numeric', month: 'long' })

// The hiring process, step by step: how many candidates are at each one right now.
const steps: { label: string; more?: string; stages: Stage[] }[] = [
  { label: 'Entretien', stages: ['interview_to_schedule', 'interview_scheduled'] },
  { label: 'Rapport', stages: ['report_to_validate'] },
  { label: 'Essai', stages: ['trial_to_schedule', 'trial_scheduled'] },
  { label: 'Validation', more: ' RH', stages: ['hr_to_validate'] },
  { label: 'Validés', stages: ['validated'] },
]
const pipeline = computed(() =>
  steps.map((s) => ({ ...s, count: candidates.value.filter((c) => s.stages.includes(c.stage)).length })),
)

const recent = computed(() =>
  [...candidates.value].sort((a, b) => Date.parse(b.updated_at) - Date.parse(a.updated_at)).slice(0, 3),
)
// Latest sent first, then the next ones to come.
const latest = computed(() =>
  [...reminders.value.filter((r) => r.due).reverse(), ...reminders.value.filter((r) => !r.due)].slice(0, 3),
)

const ago = (iso: string) => {
  const min = Math.round((Date.now() - Date.parse(iso)) / 60_000)
  if (min < 1) return "à l'instant"
  if (min < 60) return `il y a ${min} min`
  if (min < 24 * 60) return `il y a ${Math.round(min / 60)} h`
  return `le ${new Date(iso).toLocaleDateString('fr-FR', { day: 'numeric', month: 'long' })}`
}
const at = (d: Date) => d.toLocaleString('fr-FR', { weekday: 'short', day: 'numeric', month: 'short', hour: '2-digit', minute: '2-digit' })

// Field use: square corners, thin rules, no decoration.
const panel = 'overflow-hidden rounded-md border bg-card'
const rowLink = 'flex items-center gap-3 px-4 py-3 transition-colors hover:bg-muted'
const tag = 'shrink-0 rounded-sm px-2 py-0.5 text-xs font-medium'
const title = 'font-heading text-base font-bold text-foreground'
</script>

<template>
  <div class="flex flex-1 flex-col gap-6">
    <header class="flex flex-wrap items-baseline justify-between gap-x-4 gap-y-1 border-b pb-4">
      <h1 class="text-2xl font-bold first-letter:uppercase md:text-3xl">{{ today }}</h1>
      <p class="text-sm text-foreground/60">{{ user?.name }}</p>
    </header>

    <p v-if="!loaded && !error" role="status">Chargement…</p>
    <div v-else-if="!loaded" class="space-y-4 rounded-md border p-4" role="alert">
      <p>{{ error }}</p>
      <Button class="h-11 rounded-md px-5 text-base" @click="refresh">Réessayer</Button>
    </div>

    <template v-else>
      <section aria-labelledby="pipeline" class="space-y-2">
        <h2 id="pipeline" :class="title">Candidats par étape</h2>
        <ol :class="[panel, 'grid grid-cols-5 divide-x']">
          <li v-for="s in pipeline" :key="s.label" class="flex flex-col-reverse gap-1 px-1 py-3 text-center md:flex-col md:px-4 md:text-left">
            <!-- Mobile: number on top, label under it, so the five columns fit -->
            <span class="text-[11px] leading-tight text-foreground/60 md:text-sm">
              {{ s.label }}<span class="hidden md:inline">{{ s.more }}</span>
            </span>
            <span class="font-heading text-2xl font-bold tabular-nums md:text-3xl" :class="s.count ? 'text-primary' : 'text-foreground/30'">
              {{ s.count }}
            </span>
          </li>
        </ol>
      </section>

      <div class="grid gap-6 lg:grid-cols-5">
        <section class="flex flex-col gap-2 lg:col-span-3" aria-labelledby="recent">
          <div class="flex items-center justify-between gap-4">
            <h2 id="recent" :class="title">Derniers candidats modifiés</h2>
            <Button v-if="candidates.length" as-child variant="outline" class="size-8 rounded-md px-0">
              <RouterLink to="/candidates" aria-label="Voir tous les candidats">
                <ChevronRight class="size-4" aria-hidden="true" />
              </RouterLink>
            </Button>
          </div>
          <ul v-if="recent.length" :class="[panel, 'flex flex-1 flex-col divide-y']">
            <li v-for="c in recent" :key="c.id" class="flex flex-1 flex-col justify-center">
              <RouterLink :to="`/candidates/${c.id}`" :class="rowLink">
                <div class="min-w-0 flex-1">
                  <p class="truncate font-semibold">{{ c.first_name }} {{ c.last_name }}</p>
                  <p class="truncate text-sm text-foreground/60">
                    {{ positionLabel(c.position) }} · {{ contractLabel(c.contract_type) }} · {{ ago(c.updated_at) }}
                  </p>
                </div>
                <span :class="[tag, c.stage === 'rejected' ? 'bg-muted text-foreground/60' : 'bg-primary/10 text-primary']">
                  {{ stageLabels[c.stage] }}
                </span>
                <ChevronRight class="size-4 shrink-0 text-foreground/40" aria-hidden="true" />
              </RouterLink>
            </li>
          </ul>
          <div v-else class="flex flex-1 items-center gap-3 rounded-md border border-dashed p-4">
            <Users class="size-5 shrink-0 text-foreground/40" aria-hidden="true" />
            <p class="text-foreground/60">Aucun candidat pour l'instant.</p>
          </div>
        </section>

        <section class="flex flex-col gap-2 lg:col-span-2" aria-labelledby="notifs">
          <div class="flex items-center justify-between gap-4">
            <h2 id="notifs" :class="title">Rappels d'essai</h2>
            <Button v-if="reminders.length" as-child variant="outline" class="size-8 rounded-md px-0">
              <RouterLink to="/notifications" aria-label="Voir toutes les notifications">
                <ChevronRight class="size-4" aria-hidden="true" />
              </RouterLink>
            </Button>
          </div>
          <ul v-if="latest.length" :class="[panel, 'flex flex-1 flex-col divide-y']">
            <li v-for="r in latest" :key="r.candidate.id" class="flex flex-1 flex-col justify-center">
              <RouterLink :to="`/candidates/${r.candidate.id}`" :class="rowLink">
                <div class="min-w-0 flex-1">
                  <p class="truncate font-semibold">{{ r.candidate.first_name }} {{ r.candidate.last_name }}</p>
                  <p class="truncate text-sm text-foreground/60">Essai {{ at(new Date(r.candidate.trial_at!)) }}</p>
                </div>
                <span :class="[tag, r.due ? 'bg-primary text-primary-foreground' : 'bg-muted text-foreground/60']">
                  {{ r.due ? 'Envoyé' : 'Programmé' }}
                </span>
              </RouterLink>
            </li>
          </ul>
          <div v-else class="flex flex-1 items-center gap-3 rounded-md border border-dashed p-4">
            <Bell class="size-5 shrink-0 text-foreground/40" aria-hidden="true" />
            <p class="text-foreground/60">Aucun essai prévu.</p>
          </div>
        </section>
      </div>
    </template>
  </div>
</template>
