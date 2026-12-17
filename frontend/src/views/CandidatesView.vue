<script setup lang="ts">
import { ChevronDown, ChevronRight, Plus, Search, Users } from '@lucide/vue'
import { computed, onMounted, ref } from 'vue'
import Badge from '@/components/Badge.vue'
import { Button } from '@/components/ui/button'
import { useAuth } from '@/composables/useAuth'
import {
  type Candidate,
  contractLabel,
  contracts,
  errorMessage,
  listCandidates,
  positionLabel,
  positions,
  stageGroups,
  stageLabels,
  stageTone,
} from '@/composables/useCandidates'

const { user } = useAuth()
const candidates = ref<Candidate[]>([])
const loading = ref(true)
const error = ref('')

async function load() {
  loading.value = true
  error.value = ''
  try {
    candidates.value = await listCandidates()
  } catch (e) {
    error.value = errorMessage(e)
  } finally {
    loading.value = false
  }
}
onMounted(load)

// Filters, all in the browser: the list is short.
const query = ref('')
const step = ref('')
const contract = ref('')
const position = ref('')
const filtered = computed(() => {
  const q = query.value.trim().toLowerCase()
  const stages = stageGroups.find((g) => g.label === step.value)?.stages
  return candidates.value.filter(
    (c) =>
      (!q || `${c.first_name} ${c.last_name}`.toLowerCase().includes(q)) &&
      (!stages || stages.includes(c.stage)) &&
      (!contract.value || c.contract_type === contract.value) &&
      (!position.value || c.position === position.value),
  )
})
const filtering = computed(() => !!(query.value || step.value || contract.value || position.value))
function clear() {
  query.value = step.value = contract.value = position.value = ''
}

// Next date on the record: the interview or the trial still to come.
function next(c: Candidate) {
  const now = Date.now()
  const at = (iso: string | null) => (iso && Date.parse(iso) > now ? iso : null)
  const trial = at(c.trial_at)
  const interview = at(c.interview_at)
  const iso = trial ?? interview
  if (!iso) return '—'
  const d = new Date(iso).toLocaleString('fr-FR', { day: 'numeric', month: 'short', hour: '2-digit', minute: '2-digit' })
  return `${trial ? 'Essai' : 'Entretien'} · ${d}`
}
const initials = (c: Candidate) => `${c.first_name[0] ?? ''}${c.last_name[0] ?? ''}`.toUpperCase()

const select = 'h-9 rounded-md border border-input bg-card px-2.5 text-sm text-foreground'
// Grey while no filter is chosen, like the search placeholder; appearance-none so the chevron is ours.
const sel = (v: string) => [select, 'w-full appearance-none pr-8', !v && 'text-muted-foreground']
</script>

<template>
  <div class="flex min-h-0 flex-1 flex-col gap-5">
    <header class="shrink-0">
      <h1 class="text-2xl md:text-3xl">Candidats</h1>
      <p class="mt-1 text-sm text-muted-foreground">Toutes les fiches, de l'entretien à l'embauche.</p>
    </header>

    <!-- Mobile: action, search, filters stacked. Desktop: one row, action on the right. -->
    <div class="flex shrink-0 flex-col gap-3 md:flex-row md:items-center md:gap-2">
      <Button v-if="user?.role === 'hr'" as-child class="h-10 w-full md:order-last md:ml-auto md:h-9 md:w-auto md:px-3">
        <RouterLink to="/candidates/new"><Plus aria-hidden="true" /> Nouveau candidat</RouterLink>
      </Button>
      <template v-if="!loading && !error && candidates.length">
        <label class="relative md:w-64">
          <span class="sr-only">Rechercher un candidat</span>
          <Search class="pointer-events-none absolute top-1/2 left-2.5 size-4 -translate-y-1/2 text-muted-foreground" aria-hidden="true" />
          <input v-model="query" type="search" placeholder="Rechercher un nom" :class="[select, 'w-full pl-8']" />
        </label>
        <div class="grid grid-cols-3 gap-2 md:flex">
          <!-- The empty option is the field's name: picking it clears that filter -->
          <div class="relative">
            <select v-model="step" aria-label="Filtrer par étape" :class="sel(step)">
              <option value="" class="text-foreground">Étape</option>
              <option v-for="g in stageGroups" :key="g.label" :value="g.label" class="text-foreground">{{ g.label }}</option>
            </select>
            <ChevronDown class="pointer-events-none absolute top-1/2 right-2.5 size-4 -translate-y-1/2 text-muted-foreground" aria-hidden="true" />
          </div>
          <div class="relative">
            <select v-model="contract" aria-label="Filtrer par contrat" :class="sel(contract)">
              <option value="" class="text-foreground">Contrat</option>
              <option v-for="c in contracts" :key="c.value" :value="c.value" class="text-foreground">{{ c.label }}</option>
            </select>
            <ChevronDown class="pointer-events-none absolute top-1/2 right-2.5 size-4 -translate-y-1/2 text-muted-foreground" aria-hidden="true" />
          </div>
          <div class="relative">
            <select v-model="position" aria-label="Filtrer par poste" :class="sel(position)">
              <option value="" class="text-foreground">Poste</option>
              <option v-for="p in positions" :key="p.value" :value="p.value" class="text-foreground">{{ p.label }}</option>
            </select>
            <ChevronDown class="pointer-events-none absolute top-1/2 right-2.5 size-4 -translate-y-1/2 text-muted-foreground" aria-hidden="true" />
          </div>
        </div>
      </template>
    </div>

    <!-- Skeleton rows while loading -->
    <div v-if="loading" class="overflow-hidden rounded-md border bg-card" role="status">
      <span class="sr-only">Chargement des candidats…</span>
      <div v-for="i in 5" :key="i" class="flex animate-pulse items-center gap-3 border-b px-4 py-3 last:border-b-0 motion-reduce:animate-none" aria-hidden="true">
        <div class="size-8 rounded-full bg-muted" />
        <div class="h-3 w-40 rounded-xs bg-muted" />
        <div class="ml-auto h-3 w-20 rounded-xs bg-muted" />
      </div>
    </div>

    <div v-else-if="error" class="space-y-3 rounded-md border bg-card p-4" role="alert">
      <p>{{ error }}</p>
      <Button variant="outline" class="h-9" @click="load">Réessayer</Button>
    </div>

    <section v-else-if="!candidates.length" class="grid flex-1 place-items-center rounded-md border border-dashed bg-card p-8 text-center">
      <div class="space-y-2">
        <Users class="mx-auto size-8 text-muted-foreground" aria-hidden="true" />
        <h2 class="text-lg">Aucun candidat pour l'instant</h2>
        <p v-if="user?.role === 'hr'" class="text-sm text-muted-foreground">Créez la première fiche avec « Nouveau candidat ».</p>
        <p v-else class="text-sm text-muted-foreground">Les fiches créées par les RH apparaîtront ici.</p>
      </div>
    </section>

    <template v-else>
      <!-- Result count, right above what it counts -->
      <div class="-mb-2 flex h-6 shrink-0 items-center justify-between text-sm text-muted-foreground">
        <p aria-live="polite">{{ filtered.length }} candidat{{ filtered.length > 1 ? 's' : '' }}</p>
        <button v-if="filtering" type="button" class="cursor-pointer font-medium text-primary hover:underline" @click="clear">
          Effacer les filtres
        </button>
      </div>

      <p v-if="!filtered.length" class="rounded-md border border-dashed bg-card px-4 py-10 text-center text-sm text-muted-foreground">
        Aucun candidat ne correspond à ces filtres.
      </p>

      <!-- Desktop: table -->
      <div v-else class="hidden min-h-0 overflow-y-auto overscroll-contain rounded-md border bg-card md:block">
        <table class="w-full text-sm">
          <thead class="sticky top-0 z-10 bg-muted">
            <tr class="text-left text-xs text-muted-foreground">
              <th class="px-4 py-2.5 font-medium">Candidat</th>
              <th class="px-4 py-2.5 font-medium">Poste</th>
              <th class="px-4 py-2.5 font-medium">Contrat</th>
              <th class="px-4 py-2.5 font-medium">Étape</th>
              <th class="px-4 py-2.5 font-medium">Prochaine échéance</th>
              <th class="w-10" />
            </tr>
          </thead>
          <tbody class="divide-y border-t">
            <tr v-for="c in filtered" :key="c.id" class="cursor-pointer hover:bg-muted" @click="$router.push(`/candidates/${c.id}`)">
              <td class="px-4 py-2.5">
                <RouterLink :to="`/candidates/${c.id}`" class="flex items-center gap-3" @click.stop>
                  <span class="grid size-8 shrink-0 place-items-center rounded-full bg-accent text-xs font-semibold text-accent-foreground">{{ initials(c) }}</span>
                  <span class="font-medium">{{ c.first_name }} {{ c.last_name }}</span>
                </RouterLink>
              </td>
              <td class="px-4 py-2.5 text-muted-foreground">{{ positionLabel(c.position) }}</td>
              <td class="px-4 py-2.5 text-muted-foreground">{{ contractLabel(c.contract_type) }}</td>
              <td class="px-4 py-2.5"><Badge :tone="stageTone[c.stage]">{{ stageLabels[c.stage] }}</Badge></td>
              <td class="px-4 py-2.5 text-muted-foreground tabular-nums">{{ next(c) }}</td>
              <td class="pr-3"><ChevronRight class="size-4 text-muted-foreground" aria-hidden="true" /></td>
            </tr>
          </tbody>
        </table>
      </div>

      <!-- Mobile: rows -->
      <ul v-if="filtered.length" class="min-h-0 divide-y overflow-y-auto overscroll-contain rounded-md border bg-card md:hidden">
        <li v-for="c in filtered" :key="c.id">
          <RouterLink :to="`/candidates/${c.id}`" class="flex items-center gap-3 px-4 py-3 hover:bg-muted">
            <span class="grid size-9 shrink-0 place-items-center rounded-full bg-accent text-xs font-semibold text-accent-foreground">{{ initials(c) }}</span>
            <span class="min-w-0 flex-1">
              <span class="block truncate text-sm font-medium">{{ c.first_name }} {{ c.last_name }}</span>
              <span class="block truncate text-xs text-muted-foreground">{{ positionLabel(c.position) }} · {{ contractLabel(c.contract_type) }}</span>
              <Badge class="mt-1" :tone="stageTone[c.stage]">{{ stageLabels[c.stage] }}</Badge>
            </span>
            <ChevronRight class="size-4 shrink-0 text-muted-foreground" aria-hidden="true" />
          </RouterLink>
        </li>
      </ul>
    </template>
  </div>
</template>
