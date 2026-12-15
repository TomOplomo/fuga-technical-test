<script setup lang="ts">
import { ChevronRight, Plus, Users } from '@lucide/vue'
import { onMounted, ref } from 'vue'
import { Button } from '@/components/ui/button'
import { useAuth } from '@/composables/useAuth'
import { type Candidate, contractLabel, errorMessage, listCandidates, positionLabel } from '@/composables/useCandidates'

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

const date = (iso: string) => new Date(iso).toLocaleDateString('fr-FR', { day: 'numeric', month: 'long' })
</script>

<template>
  <div class="flex flex-1 flex-col gap-6">
    <div class="flex items-center justify-between gap-4">
      <h1 class="text-3xl md:text-4xl">Candidats</h1>
      <!-- Icon only on mobile, so it stays on the title's line -->
      <Button v-if="user?.role === 'hr'" as-child class="size-11 px-0 text-base md:w-auto md:px-5">
        <RouterLink to="/candidates/new" aria-label="Nouveau candidat">
          <Plus class="size-6 md:size-4" aria-hidden="true" />
          <span class="hidden md:inline">Nouveau candidat</span>
        </RouterLink>
      </Button>
    </div>

    <!-- Skeleton of the empty state: grey shapes where the icon and text will be -->
    <section v-if="loading" class="grid flex-1 place-items-center rounded-3xl border-2 border-dashed p-8" role="status">
      <span class="sr-only">Chargement des candidats…</span>
      <div class="flex w-full max-w-xs animate-pulse flex-col items-center gap-4 motion-reduce:animate-none" aria-hidden="true">
        <div class="size-10 rounded-full bg-foreground/10" />
        <div class="h-6 w-4/5 rounded-full bg-foreground/10" />
        <div class="h-4 w-full rounded-full bg-foreground/10" />
        <div class="h-4 w-3/5 rounded-full bg-foreground/10" />
      </div>
    </section>

    <div v-else-if="error" class="space-y-4 rounded-3xl border-2 p-6" role="alert">
      <p>{{ error }}</p>
      <Button class="h-11 px-5 text-base" @click="load">Réessayer</Button>
    </div>

    <section
      v-else-if="!candidates.length"
      class="grid flex-1 place-items-center rounded-3xl border-2 border-dashed p-8 text-center"
    >
      <div class="space-y-3">
        <Users class="mx-auto size-10 text-primary" aria-hidden="true" />
        <h2 class="text-2xl">Aucun candidat pour l'instant</h2>
        <p v-if="user?.role === 'hr'">Créez la première fiche avec le bouton +.</p>
        <p v-else>Les fiches créées par les RH apparaîtront ici.</p>
      </div>
    </section>

    <ul v-else class="divide-y-2 overflow-hidden rounded-3xl border-2 bg-card">
      <li v-for="c in candidates" :key="c.id">
        <RouterLink :to="`/candidates/${c.id}`" class="flex items-center gap-4 px-5 py-4 transition-colors hover:bg-muted">
          <div class="min-w-0 flex-1">
            <p class="truncate font-heading text-xl font-extrabold text-primary">{{ c.first_name }} {{ c.last_name }}</p>
            <p class="text-sm text-foreground/60">
              {{ positionLabel(c.position) }} · {{ contractLabel(c.contract_type) }} · ajouté le {{ date(c.created_at) }}
            </p>
          </div>
          <ChevronRight class="size-5 shrink-0 text-primary" aria-hidden="true" />
        </RouterLink>
      </li>
    </ul>
  </div>
</template>
