<script setup lang="ts">
import { ClipboardCheck, LoaderCircle } from '@lucide/vue'
import { computed, reactive, ref } from 'vue'
import PillChoice from '@/components/PillChoice.vue'
import { Button } from '@/components/ui/button'
import { type ApiError, useAuth } from '@/composables/useAuth'
import { type Candidate, errorMessage, saveDebrief } from '@/composables/useCandidates'

const props = defineProps<{ candidate: Candidate }>()
const emit = defineEmits<{ update: [Candidate] }>()
const { user } = useAuth()
const isManager = computed(() => user.value?.role === 'manager')

// The fields depend on the contract, and only matter when the candidate is taken.
const needsEnd = computed(() => props.candidate.contract_type !== 'cdi')
const needsHours = computed(() => props.candidate.contract_type === 'extra')

// Local calendar day, in the YYYY-MM-DD format of <input type="date">.
const trialDay = computed(() => (props.candidate.trial_at ? new Date(props.candidate.trial_at).toLocaleDateString('sv-SE') : ''))

const open = ref(false)
const busy = ref(false)
const error = ref('')
const decision = ref<'yes' | 'no' | ''>('')
const form = reactive({ comment: '', start: '', end: '', hours: '' as number | '' })

function edit() {
  const d = props.candidate.debrief
  decision.value = d ? (d.hired ? 'yes' : 'no') : ''
  Object.assign(form, { comment: d?.comment ?? '', start: d?.start_date ?? '', end: d?.end_date ?? '', hours: d?.weekly_hours ?? '' })
  error.value = ''
  open.value = true
}

function problem() {
  if (!decision.value) return 'Choisissez la décision : oui ou non.'
  if (!form.comment.trim()) return 'Expliquez votre choix.'
  if (decision.value === 'no') return ''
  if (!form.start) return 'Indiquez la date de début.'
  if (form.start < trialDay.value) return "La date de début ne peut pas précéder l'essai."
  if (needsEnd.value && !form.end) return 'Indiquez la date de fin.'
  if (needsEnd.value && form.end < form.start) return 'La date de fin ne peut pas précéder la date de début.'
  const h = Number(form.hours)
  if (needsHours.value && !(Number.isInteger(h) && h >= 1 && h <= 48)) return 'Indiquez les heures par semaine, de 1 à 48.'
  return ''
}

async function submit() {
  error.value = problem()
  if (error.value) return
  busy.value = true
  const hired = decision.value === 'yes'
  try {
    emit(
      'update',
      await saveDebrief(props.candidate.id, {
        hired,
        comment: form.comment,
        start_date: hired ? form.start : null,
        end_date: hired && needsEnd.value ? form.end : null,
        weekly_hours: hired && needsHours.value ? Number(form.hours) : null,
      }),
    )
    open.value = false
  } catch (e) {
    // The form already checks the dates: a refusal means the record changed (contract, trial).
    error.value = (e as ApiError).code === 'invalid_date' ? 'La fiche a changé entre-temps. Rechargez la page.' : errorMessage(e)
  } finally {
    busy.value = false
  }
}

const day = (iso: string) => new Date(`${iso}T00:00`).toLocaleDateString('fr-FR', { day: 'numeric', month: 'long', year: 'numeric' })
const summary = computed(() => {
  const d = props.candidate.debrief
  if (!d) return []
  return [
    { title: 'Décision', value: d.hired ? 'Oui, on le prend' : 'Non' },
    { title: 'Explication', value: d.comment },
    { title: 'Date de début', value: d.start_date && day(d.start_date) },
    { title: 'Date de fin', value: d.end_date && day(d.end_date) },
    { title: 'Heures par semaine', value: d.weekly_hours && `${d.weekly_hours} h` },
  ].filter((r) => r.value)
})

const field = 'w-full rounded-md border border-input bg-card px-3 py-2 text-sm text-foreground outline-none placeholder:text-muted-foreground focus-visible:border-primary focus-visible:ring-2 focus-visible:ring-primary/20'
</script>

<template>
  <section
    v-if="candidate.stage === 'trial_scheduled' || candidate.debrief"
    class="flex flex-col gap-4 rounded-md border bg-card p-5 text-sm"
  >
    <h2 class="text-base">Débrief</h2>

    <form v-if="open && isManager" class="flex flex-col gap-4" novalidate @submit.prevent="submit">
      <PillChoice
        v-model="decision"
        legend="Vous le prenez ?"
        name="decision"
        required
        :options="[{ value: 'yes', label: 'Oui' }, { value: 'no', label: 'Non' }]"
      />
      <label class="flex flex-col gap-2">
        <span class="req">Expliquez votre choix</span>
        <textarea v-model="form.comment" rows="4" maxlength="5000" :class="[field, 'resize-y']" />
      </label>
      <template v-if="decision === 'yes'">
        <label class="flex flex-col gap-2">
          <span class="req">Date de début</span>
          <input v-model="form.start" type="date" :min="trialDay" :class="field" />
        </label>
        <label v-if="needsEnd" class="flex flex-col gap-2">
          <span class="req">Date de fin</span>
          <input v-model="form.end" type="date" :min="form.start" :class="field" />
        </label>
        <label v-if="needsHours" class="flex flex-col gap-2">
          <span class="req">Heures disponibles par semaine</span>
          <input v-model="form.hours" type="number" inputmode="numeric" min="1" max="48" :class="field" />
        </label>
      </template>
      <p v-if="error" class="text-destructive" role="alert">{{ error }}</p>
      <Button type="submit" class="h-10 px-4" :disabled="busy">
        <LoaderCircle v-if="busy" class="animate-spin" aria-hidden="true" />
        Envoyer le débrief
      </Button>
      <button
        type="button"
        class="w-fit cursor-pointer text-base text-muted-foreground underline underline-offset-4 hover:text-primary"
        :disabled="busy"
        @click="open = false"
      >
        Annuler
      </button>
    </form>

    <template v-else-if="candidate.debrief">
      <dl class="space-y-3">
        <div v-for="r in summary" :key="r.title">
          <dt class="text-sm font-semibold">{{ r.title }}</dt>
          <dd class="whitespace-pre-line">{{ r.value }}</dd>
        </div>
      </dl>
      <button
        v-if="isManager && !candidate.validated_at"
        type="button"
        class="w-fit cursor-pointer text-base text-muted-foreground underline underline-offset-4 hover:text-primary"
        @click="edit"
      >
        Modifier le débrief
      </button>
    </template>

    <Button v-else-if="isManager" class="h-10 px-4" @click="edit">
      <ClipboardCheck aria-hidden="true" /> Faire le débrief
    </Button>
    <p v-else class="text-muted-foreground">En attente du débrief de l'équipe terrain, après l'essai.</p>
  </section>
</template>
