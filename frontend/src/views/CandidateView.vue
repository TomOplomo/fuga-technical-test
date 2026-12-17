<script setup lang="ts">
import { Check, FileText, LoaderCircle, Pencil, Trash2, X } from '@lucide/vue'
import {
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogOverlay,
  AlertDialogPortal,
  AlertDialogRoot,
  AlertDialogTitle,
} from 'reka-ui'
import { computed, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import BackButton from '@/components/BackButton.vue'
import Badge from '@/components/Badge.vue'
import DebriefSection from '@/components/DebriefSection.vue'
import InterviewSection from '@/components/InterviewSection.vue'
import ValidationSection from '@/components/ValidationSection.vue'
import { Button } from '@/components/ui/button'
import { useAuth } from '@/composables/useAuth'
import {
  type Candidate,
  contractLabel,
  deleteCandidate,
  errorMessage,
  getCandidate,
  openCv,
  positionLabel,
  type Stage,
  stageLabels,
  stageTone,
} from '@/composables/useCandidates'

const route = useRoute()
const router = useRouter()
const { user } = useAuth()
const id = route.params.id as string

const candidate = ref<Candidate | null>(null)
const loading = ref(true)
const busy = ref<'cv' | 'delete' | null>(null)
const error = ref('')
const confirmDelete = ref(false)

onMounted(async () => {
  try {
    candidate.value = await getCandidate(id)
  } catch (e) {
    error.value = errorMessage(e)
  } finally {
    loading.value = false
  }
})

async function showCv() {
  if (!candidate.value) return
  busy.value = 'cv'
  error.value = ''
  try {
    await openCv(id, candidate.value.cv_filename)
  } catch (e) {
    error.value = errorMessage(e)
  } finally {
    busy.value = null
  }
}

async function remove() {
  busy.value = 'delete'
  error.value = ''
  try {
    await deleteCandidate(id)
    router.replace('/candidates')
  } catch (e) {
    error.value = errorMessage(e)
    busy.value = null
    confirmDelete.value = false
  }
}

const date = (iso: string | null | undefined) =>
  iso ? new Date(iso).toLocaleDateString('fr-FR', { day: 'numeric', month: 'short', year: 'numeric' }) : ''
const dateTime = (iso: string | null | undefined) =>
  iso ? new Date(iso).toLocaleString('fr-FR', { day: 'numeric', month: 'short', hour: '2-digit', minute: '2-digit' }) : ''

// The 5 steps of the process. `current` is the index of the step the record waits on.
const currentStep: Record<Stage, number> = {
  interview_to_schedule: 1,
  interview_scheduled: 1,
  report_to_validate: 2,
  trial_to_schedule: 3,
  trial_scheduled: 3,
  hr_to_validate: 4,
  rejected: 3, // turned down at the trial debrief
  validated: 5,
}
const steps = computed(() => {
  const c = candidate.value
  if (!c) return []
  const current = currentStep[c.stage]
  const rejected = c.stage === 'rejected'
  return [
    { label: 'Fiche créée', note: date(c.created_at) },
    { label: 'Entretien', note: dateTime(c.interview_at) },
    { label: 'Rapport IA', note: c.report_validated_at ? 'Validé' : c.report ? 'À valider' : '' },
    { label: 'Essai', note: rejected ? 'Non retenu' : dateTime(c.trial_at) },
    { label: 'Validation RH', note: date(c.validated_at) },
  ].map((s, i) => ({
    ...s,
    state: rejected && i === current ? 'rejected' : i < current ? 'done' : i === current && !rejected ? 'current' : 'todo',
  }))
})

const initials = computed(() => `${candidate.value?.first_name[0] ?? ''}${candidate.value?.last_name[0] ?? ''}`.toUpperCase())

// Right-hand summary: the record at a glance, and where the simulated integrations stand.
const summary = computed(() => {
  const c = candidate.value
  if (!c) return []
  const debrief = c.debrief ? (c.debrief.hired ? 'Retenu' : 'Non retenu') : 'À faire après l’essai'
  return [
    { label: 'Poste', value: positionLabel(c.position) },
    { label: 'Contrat', value: contractLabel(c.contract_type) },
    { label: 'Entretien', value: dateTime(c.interview_at) || 'Non planifié' },
    { label: 'Essai', value: dateTime(c.trial_at) || 'Non planifié' },
    { label: 'Débrief', value: debrief },
    { label: 'Début du contrat', value: date(c.debrief?.start_date) || '—' },
  ]
})
const integrations = computed(() => {
  const c = candidate.value
  if (!c) return []
  return [
    { name: 'Skello', done: !!c.trial_at, value: c.trial_at ? 'Créneau d’essai envoyé' : 'En attente de la date d’essai' },
    { name: 'PayFit', done: !!c.validated_at, value: c.validated_at ? 'Fiche salarié prête' : 'Après la validation RH' },
  ]
})
</script>

<template>
  <div class="flex w-full flex-col gap-5">
    <BackButton to="/candidates" label="Candidats" />

    <p v-if="loading" class="flex items-center gap-2 text-sm text-muted-foreground">
      <LoaderCircle class="size-4 animate-spin" aria-hidden="true" /> Chargement de la fiche…
    </p>

    <template v-else-if="candidate">
      <!-- Header: who, where they stand, actions -->
      <header class="flex flex-col gap-4 md:flex-row md:items-center">
        <div class="flex min-w-0 flex-1 items-center gap-4">
          <span class="grid size-12 shrink-0 place-items-center rounded-full bg-accent text-base font-semibold text-accent-foreground">{{ initials }}</span>
          <div class="min-w-0">
            <h1 class="truncate text-2xl md:text-3xl">{{ candidate.first_name }} {{ candidate.last_name }}</h1>
            <div class="mt-1 flex flex-wrap items-center gap-2">
              <Badge :tone="stageTone[candidate.stage]">{{ stageLabels[candidate.stage] }}</Badge>
              <span class="text-sm text-muted-foreground">
                {{ positionLabel(candidate.position) }} · {{ contractLabel(candidate.contract_type) }}
              </span>
            </div>
          </div>
        </div>
        <!-- Mobile: the buttons share the full width, like the blocks below -->
        <div class="flex gap-2 md:flex-wrap">
          <Button variant="outline" class="h-9 flex-1 px-3 md:flex-none" :disabled="busy === 'cv'" @click="showCv">
            <LoaderCircle v-if="busy === 'cv'" class="animate-spin" aria-hidden="true" />
            <FileText v-else aria-hidden="true" />
            Voir le CV
          </Button>
          <template v-if="user?.role === 'hr'">
            <Button as-child variant="outline" class="h-9 flex-1 px-3 md:flex-none">
              <RouterLink :to="`/candidates/${id}/edit`"><Pencil aria-hidden="true" /> Modifier</RouterLink>
            </Button>
            <Button
              variant="outline"
              class="h-9 flex-1 px-3 text-destructive hover:text-destructive md:flex-none"
              :disabled="busy === 'delete'"
              @click="confirmDelete = true"
            >
              <Trash2 aria-hidden="true" /> Supprimer
            </Button>
          </template>
        </div>
      </header>

      <!-- Process timeline -->
      <ol class="grid grid-cols-5 rounded-md border bg-card" aria-label="Avancement du recrutement">
        <li
          v-for="(s, i) in steps"
          :key="s.label"
          class="relative flex flex-col items-center gap-1.5 px-1 py-3 text-center md:flex-row md:items-start md:gap-3 md:px-4 md:text-left"
          :class="i > 0 && 'border-l'"
          :aria-current="s.state === 'current' ? 'step' : undefined"
        >
          <span
            class="grid size-6 shrink-0 place-items-center rounded-full text-xs font-semibold"
            :class="{
              'bg-primary text-primary-foreground': s.state === 'done',
              'bg-accent text-accent-foreground ring-2 ring-primary': s.state === 'current',
              'bg-neutral text-neutral-foreground': s.state === 'todo' || s.state === 'rejected',
            }"
          >
            <Check v-if="s.state === 'done'" class="size-3.5" aria-hidden="true" />
            <X v-else-if="s.state === 'rejected'" class="size-3.5" aria-hidden="true" />
            <template v-else>{{ i + 1 }}</template>
          </span>
          <span class="min-w-0">
            <span class="block text-[11px] leading-tight font-medium md:text-sm" :class="s.state === 'todo' && 'text-muted-foreground'">
              {{ s.label }}
            </span>
            <span class="hidden truncate text-xs text-muted-foreground md:block">{{ s.note || '—' }}</span>
          </span>
        </li>
      </ol>

      <div class="grid items-start gap-5 lg:grid-cols-3">
        <!-- The process itself -->
        <div class="flex min-w-0 flex-col gap-5 lg:col-span-2">
          <section class="rounded-md border bg-card p-5">
            <h2 class="mb-2 text-base">Notes des RH</h2>
            <p v-if="candidate.notes" class="text-sm whitespace-pre-line">{{ candidate.notes }}</p>
            <p v-else class="text-sm text-muted-foreground">Aucune note.</p>
          </section>
          <InterviewSection :candidate="candidate" @update="candidate = $event" />
          <DebriefSection :candidate="candidate" @update="candidate = $event" />
          <ValidationSection :candidate="candidate" @update="candidate = $event" />
        </div>

        <!-- At a glance -->
        <aside class="flex flex-col gap-5 lg:sticky lg:top-0">
          <section class="rounded-md border bg-card">
            <h2 class="border-b px-4 py-3 text-sm font-semibold">Résumé</h2>
            <dl class="divide-y text-sm">
              <div v-for="r in summary" :key="r.label" class="flex justify-between gap-4 px-4 py-2.5">
                <dt class="text-muted-foreground">{{ r.label }}</dt>
                <dd class="text-right font-medium">{{ r.value }}</dd>
              </div>
            </dl>
          </section>
          <section class="rounded-md border bg-card">
            <h2 class="flex items-center justify-between border-b px-4 py-3 text-sm font-semibold">
              Intégrations <span class="text-xs font-normal text-muted-foreground">Simulées</span>
            </h2>
            <ul class="divide-y text-sm">
              <li v-for="i in integrations" :key="i.name" class="flex items-center gap-3 px-4 py-2.5">
                <span class="size-2 shrink-0 rounded-full" :class="i.done ? 'bg-success-foreground' : 'bg-input'" aria-hidden="true" />
                <span class="font-medium">{{ i.name }}</span>
                <span class="ml-auto text-right text-muted-foreground">{{ i.value }}</span>
              </li>
            </ul>
          </section>
          <p class="px-1 text-xs text-muted-foreground">Fiche créée le {{ date(candidate.created_at) }}.</p>
        </aside>
      </div>
    </template>

    <p v-if="error" class="text-sm text-destructive" role="alert">{{ error }}</p>

    <AlertDialogRoot v-model:open="confirmDelete">
      <AlertDialogPortal>
        <AlertDialogOverlay class="fixed inset-0 z-50 bg-black/40" />
        <AlertDialogContent
          class="fixed top-1/2 left-1/2 z-50 w-[calc(100%-1.5rem)] max-w-sm -translate-x-1/2 -translate-y-1/2 rounded-md border bg-card p-5 shadow-lg"
          @escape-key-down="busy === 'delete' && $event.preventDefault()"
        >
          <AlertDialogTitle class="font-heading text-lg font-semibold">Supprimer cette fiche ?</AlertDialogTitle>
          <AlertDialogDescription class="mt-2 text-sm text-muted-foreground">
            La fiche de {{ candidate?.first_name }} {{ candidate?.last_name }} et son CV seront supprimés définitivement.
          </AlertDialogDescription>
          <div class="mt-5 flex flex-col-reverse gap-2 sm:flex-row sm:justify-end">
            <AlertDialogCancel as-child>
              <Button variant="outline" class="h-10 px-4" :disabled="busy === 'delete'">Annuler</Button>
            </AlertDialogCancel>
            <Button
              class="h-10 bg-destructive px-4 text-white hover:bg-destructive/90"
              :disabled="busy === 'delete'"
              @click="remove"
            >
              <LoaderCircle v-if="busy === 'delete'" class="animate-spin" aria-hidden="true" />
              <Trash2 v-else aria-hidden="true" /> Supprimer
            </Button>
          </div>
        </AlertDialogContent>
      </AlertDialogPortal>
    </AlertDialogRoot>
  </div>
</template>
