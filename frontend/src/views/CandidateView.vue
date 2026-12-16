<script setup lang="ts">
import { FileText, LoaderCircle, Pencil } from '@lucide/vue'
import { onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import BackButton from '@/components/BackButton.vue'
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
  stageLabels,
} from '@/composables/useCandidates'

const route = useRoute()
const router = useRouter()
const { user } = useAuth()
const id = route.params.id as string

const candidate = ref<Candidate | null>(null)
const loading = ref(true)
const busy = ref<'cv' | 'delete' | null>(null)
const error = ref('')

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
  const c = candidate.value
  if (!c || !confirm(`Supprimer la fiche de ${c.first_name} ${c.last_name} ? Son CV sera supprimé aussi.`)) return
  busy.value = 'delete'
  error.value = ''
  try {
    await deleteCandidate(id)
    router.replace('/home')
  } catch (e) {
    error.value = errorMessage(e)
    busy.value = null
  }
}

const date = (iso: string) => new Date(iso).toLocaleDateString('fr-FR', { day: 'numeric', month: 'long', year: 'numeric' })
</script>

<template>
  <div class="mx-auto flex w-full max-w-xl flex-col gap-6">
    <BackButton to="/home" />

    <p v-if="loading" class="flex items-center gap-2 text-foreground/60">
      <LoaderCircle class="size-5 animate-spin" aria-hidden="true" /> Chargement de la fiche…
    </p>

    <template v-else-if="candidate">
      <div class="space-y-3">
        <h1 class="text-3xl break-words md:text-4xl">{{ candidate.first_name }} {{ candidate.last_name }}</h1>
        <div class="flex flex-wrap gap-2">
          <span class="rounded-full bg-primary px-3 py-1 text-sm font-medium text-primary-foreground">
            {{ positionLabel(candidate.position) }}
          </span>
          <span class="rounded-full bg-primary px-3 py-1 text-sm font-medium text-primary-foreground">
            {{ contractLabel(candidate.contract_type) }}
          </span>
        </div>
        <p class="text-sm text-foreground/60">{{ stageLabels[candidate.stage] }} · fiche créée le {{ date(candidate.created_at) }}</p>
      </div>

      <section class="rounded-3xl border-2 bg-card p-5">
        <h2 class="mb-2 text-lg">Notes des RH</h2>
        <p v-if="candidate.notes" class="whitespace-pre-line">{{ candidate.notes }}</p>
        <p v-else class="text-foreground/60">Aucune note.</p>
      </section>

      <Button class="h-12 text-base" :disabled="busy === 'cv'" @click="showCv">
        <LoaderCircle v-if="busy === 'cv'" class="animate-spin" aria-hidden="true" />
        <FileText v-else aria-hidden="true" />
        Voir le CV
      </Button>

      <InterviewSection :candidate="candidate" @update="candidate = $event" />
      <DebriefSection :candidate="candidate" @update="candidate = $event" />
      <ValidationSection :candidate="candidate" @update="candidate = $event" />

      <template v-if="user?.role === 'hr'">
        <Button as-child class="h-12 text-base">
          <RouterLink :to="`/candidates/${id}/edit`"><Pencil aria-hidden="true" /> Modifier la fiche</RouterLink>
        </Button>
        <button
          type="button"
          class="w-fit cursor-pointer self-center text-base text-destructive/80 transition-colors hover:text-destructive disabled:opacity-50"
          :disabled="busy === 'delete'"
          @click="remove"
        >
          Supprimer la fiche
        </button>
      </template>
    </template>

    <p v-if="error" class="text-destructive" role="alert">{{ error }}</p>
  </div>
</template>
