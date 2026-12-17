<script setup lang="ts">
import { FileText, LoaderCircle, Upload } from '@lucide/vue'
import { computed, onMounted, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import PillChoice from '@/components/PillChoice.vue'
import BackButton from '@/components/BackButton.vue'
import { Button } from '@/components/ui/button'
import {
  type Candidate,
  type CandidateForm,
  contracts,
  createCandidate,
  errorMessage,
  getCandidate,
  MAX_CV_BYTES,
  positions,
  updateCandidate,
} from '@/composables/useCandidates'

const route = useRoute()
const router = useRouter()
const id = route.params.id as string | undefined // set on /candidates/:id/edit
const editing = !!id

const form = reactive<CandidateForm>({
  first_name: '',
  last_name: '',
  position: 'floor',
  contract_type: 'cdi',
  notes: '',
  cv: null,
})
const original = ref<Candidate | null>(null)
const loading = ref(editing)
const saving = ref(false)
const error = ref('')
const cvError = ref('')

onMounted(async () => {
  if (!id) return
  try {
    const c = await getCandidate(id)
    original.value = c
    Object.assign(form, {
      first_name: c.first_name,
      last_name: c.last_name,
      position: c.position,
      contract_type: c.contract_type,
      notes: c.notes,
    })
  } catch (e) {
    error.value = errorMessage(e)
  } finally {
    loading.value = false
  }
})

const cvName = computed(() => form.cv?.name ?? original.value?.cv_filename ?? '')

function pickCv(e: Event) {
  const file = (e.target as HTMLInputElement).files?.[0] ?? null
  cvError.value = ''
  if (!file) return
  // Same checks as the server, so a wrong file is caught before the upload.
  if (file.type && file.type !== 'application/pdf') cvError.value = 'Le CV doit être un fichier PDF.'
  else if (file.size > MAX_CV_BYTES) cvError.value = 'Le CV dépasse 5 Mo. Ajoutez une version plus légère.'
  else form.cv = file
}

async function submit() {
  error.value = ''
  if (!editing && !form.cv) {
    cvError.value = 'Ajoutez le CV du candidat (PDF).'
    return
  }
  saving.value = true
  try {
    let saved: Candidate
    if (id && original.value) {
      // Only what changed is sent.
      const o = original.value
      const changes: Partial<CandidateForm> = {}
      for (const k of ['first_name', 'last_name', 'position', 'contract_type', 'notes'] as const) {
        if (form[k] !== o[k]) Object.assign(changes, { [k]: form[k] })
      }
      if (form.cv) changes.cv = form.cv
      saved = await updateCandidate(id, changes)
    } else {
      saved = await createCandidate(form)
    }
    router.replace(`/candidates/${saved.id}`)
  } catch (e) {
    error.value = errorMessage(e)
  } finally {
    saving.value = false
  }
}

const field = 'h-10 w-full rounded-md border border-input bg-card px-3 text-sm text-foreground outline-none placeholder:text-muted-foreground focus-visible:border-primary focus-visible:ring-2 focus-visible:ring-primary/20'
const label = 'mb-1.5 block text-sm font-medium'
</script>

<template>
  <div class="mx-auto flex w-full max-w-xl flex-col gap-6">
    <BackButton :to="id ? `/candidates/${id}` : '/candidates'" :label="id ? 'Fiche du candidat' : 'Candidats'" />
    <h1 class="text-2xl md:text-3xl">{{ editing ? 'Modifier la fiche' : 'Nouveau candidat' }}</h1>

    <p v-if="loading" class="flex items-center gap-2 text-muted-foreground">
      <LoaderCircle class="size-5 animate-spin" aria-hidden="true" /> Chargement de la fiche…
    </p>

    <form v-else class="flex flex-col gap-6" novalidate @submit.prevent="submit">
      <div class="grid gap-6 sm:grid-cols-2">
        <div>
          <label for="first_name" :class="[label, 'req']">Prénom</label>
          <input id="first_name" v-model="form.first_name" required maxlength="100" autocomplete="off" :class="field" />
        </div>
        <div>
          <label for="last_name" :class="[label, 'req']">Nom</label>
          <input id="last_name" v-model="form.last_name" required maxlength="100" autocomplete="off" :class="field" />
        </div>
      </div>

      <PillChoice v-model="form.position" legend="Poste visé" name="position" required :options="positions" />
      <PillChoice v-model="form.contract_type" legend="Contrat" name="contract_type" required :options="contracts" />

      <div>
        <label for="notes" :class="label">Notes</label>
        <textarea
          id="notes"
          v-model="form.notes"
          rows="4"
          maxlength="5000"
          placeholder="Disponibilités, recommandation, premier échange…"
          :class="[field, 'h-auto resize-y py-3']"
        />
      </div>

      <div>
        <span :class="[label, !editing && 'req']">CV</span>
        <label
          class="flex cursor-pointer items-center gap-4 rounded-md border border-dashed bg-card p-4 transition-colors hover:bg-muted has-focus-visible:outline-3 has-focus-visible:outline-ring"
        >
          <input type="file" accept="application/pdf" class="sr-only" @change="pickCv" />
          <span class="grid size-11 shrink-0 place-items-center rounded-sm bg-primary text-primary-foreground">
            <FileText v-if="cvName" aria-hidden="true" />
            <Upload v-else aria-hidden="true" />
          </span>
          <span class="min-w-0">
            <span class="block truncate font-medium">{{ cvName || 'Ajouter le CV' }}</span>
            <span class="text-sm text-muted-foreground">
              {{ cvName ? 'Touchez pour le remplacer' : 'PDF, 5 Mo maximum' }}
            </span>
          </span>
        </label>
        <p v-if="cvError" class="mt-2 text-destructive" role="alert">{{ cvError }}</p>
      </div>

      <p v-if="error" class="text-destructive" role="alert">{{ error }}</p>

      <Button type="submit" class="h-10 px-4" :disabled="saving">
        <LoaderCircle v-if="saving" class="animate-spin" aria-hidden="true" />
        {{ editing ? 'Enregistrer les modifications' : 'Créer la fiche' }}
      </Button>
    </form>
  </div>
</template>
