<script setup lang="ts">
import { BadgeCheck, LoaderCircle } from '@lucide/vue'
import { computed, reactive, ref, watch } from 'vue'
import { Button } from '@/components/ui/button'
import { type ApiError, useAuth } from '@/composables/useAuth'
import {
  type Candidate,
  contractLabel,
  errorMessage,
  getPayfit,
  type PayfitRecord,
  validateCandidate,
} from '@/composables/useCandidates'

const props = defineProps<{ candidate: Candidate }>()
const emit = defineEmits<{ update: [Candidate] }>()
const { user } = useAuth()
const isHr = computed(() => user.value?.role === 'hr')

const busy = ref(false)
const error = ref('')
const form = reactive({
  job_title: props.candidate.position === 'kitchen' ? 'Commis de cuisine' : 'Serveur / Serveuse',
  email: '',
  phone: '',
  birth_date: '',
  birth_place: '',
  social_security_number: '',
  street_number: '' as number | '',
  street: '',
  postal_code: '',
  city: '',
})

const fields: { key: keyof typeof form; label: string; type?: string; autocomplete?: string; optional?: boolean }[] = [
  { key: 'job_title', label: 'Intitulé du poste' },
  { key: 'email', label: 'E-mail personnel', type: 'email' },
  { key: 'phone', label: 'Téléphone', type: 'tel', optional: true },
  { key: 'birth_date', label: 'Date de naissance', type: 'date' },
  { key: 'birth_place', label: 'Lieu de naissance', optional: true },
  { key: 'social_security_number', label: 'Numéro de sécurité sociale', optional: true },
  { key: 'street_number', label: 'Numéro de rue', type: 'number' },
  { key: 'street', label: 'Rue (avec bis ou ter)' }, // PayFit's street number is a plain number
  { key: 'postal_code', label: 'Code postal' },
  { key: 'city', label: 'Ville' },
]

async function submit() {
  if (fields.some((f) => !f.optional && !String(form[f.key]).trim()))
    return (error.value = 'Remplissez tous les champs non facultatifs.')
  busy.value = true
  error.value = ''
  try {
    emit('update', await validateCandidate(props.candidate.id, { ...form, street_number: Number(form.street_number) }))
  } catch (e) {
    // These two codes mean something else on this form than elsewhere.
    const { code } = e as ApiError
    error.value =
      code === 'invalid_date'
        ? 'Vérifiez la date de naissance.'
        : code === 'invalid_body'
          ? 'Vérifiez le numéro de rue et la longueur des champs.'
          : errorMessage(e)
  } finally {
    busy.value = false
  }
}

// The payroll record holds personal data: only HR may read it, so it has its own route.
const record = ref<PayfitRecord | null>(null)
async function loadRecord() {
  error.value = ''
  try {
    record.value = await getPayfit(props.candidate.id)
  } catch (e) {
    error.value = errorMessage(e)
  }
}
watch(
  () => props.candidate.validated_at,
  (at) => at && isHr.value && loadRecord(),
  { immediate: true },
)

const day = (iso: string) => new Date(`${iso}T00:00`).toLocaleDateString('fr-FR', { day: 'numeric', month: 'long', year: 'numeric' })
const rows = computed(() => {
  const r = record.value
  if (!r) return []
  const { collaborator: p, contract, to_complete_in_payfit: rest } = r
  const a = p.personalAddress
  return [
    { title: 'Salarié', value: `${p.firstName} ${p.lastName}` },
    { title: 'E-mail personnel', value: p.personalEmail },
    { title: 'Téléphone', value: p.personalPhoneNumber },
    { title: 'Naissance', value: [day(p.birthInformation.birthDate), p.birthInformation.birthPlace].filter(Boolean).join(', ') },
    { title: 'Numéro de sécurité sociale', value: p.socialSecurityNumber },
    { title: 'Adresse', value: `${a.streetNumber} ${a.addressFirstLine}, ${a.postCode} ${a.city}` },
    { title: 'Poste', value: contract.jobTitle },
    { title: 'Contrat', value: contractLabel(rest.contract_type) },
    { title: 'Début', value: day(contract.startDate) },
    { title: 'Fin', value: rest.end_date && day(rest.end_date) },
    { title: 'Heures par semaine', value: rest.weekly_hours && `${rest.weekly_hours} h` },
  ].filter((x) => x.value)
})

const field = 'w-full rounded-md border border-input bg-card px-3 py-2 text-sm text-foreground outline-none placeholder:text-muted-foreground focus-visible:border-primary focus-visible:ring-2 focus-visible:ring-primary/20'
</script>

<template>
  <section
    v-if="candidate.stage === 'hr_to_validate' || candidate.validated_at"
    class="flex flex-col gap-4 rounded-md border bg-card p-5 text-sm"
  >
    <h2 class="text-base">Validation RH</h2>

    <template v-if="!candidate.validated_at">
      <form v-if="isHr" class="flex flex-col gap-4" @submit.prevent="submit">
        <p class="text-muted-foreground">Relisez le rapport ci-dessus, complétez les informations de paie, puis validez.</p>
        <label v-for="f in fields" :key="f.key" class="flex flex-col gap-2">
          <span :class="!f.optional && 'req'">{{ f.label }}<span v-if="f.optional" class="text-muted-foreground"> (facultatif)</span></span>
          <input v-model="form[f.key]" :type="f.type ?? 'text'" :class="field" autocomplete="off" />
        </label>
        <p v-if="error" class="text-destructive" role="alert">{{ error }}</p>
        <Button type="submit" class="h-10 px-4" :disabled="busy">
          <LoaderCircle v-if="busy" class="animate-spin" aria-hidden="true" />
          <BadgeCheck v-else aria-hidden="true" />
          Valider le dossier
        </Button>
      </form>
      <p v-else class="text-muted-foreground">En attente de la validation des RH.</p>
    </template>

    <template v-else>
      <p>Dossier validé.</p>
      <template v-if="isHr">
        <h3 class="text-base">Fiche salarié pour Payfit</h3>
        <p class="text-sm text-muted-foreground">
          Envoi simulé. Contrat, date de fin et heures se complètent ensuite dans Payfit.
        </p>
        <dl class="space-y-3">
          <div v-for="r in rows" :key="r.title">
            <dt class="text-sm font-semibold">{{ r.title }}</dt>
            <dd class="break-words">{{ r.value }}</dd>
          </div>
        </dl>
        <details v-if="record">
          <summary class="cursor-pointer text-muted-foreground">Voir les données envoyées</summary>
          <pre class="mt-2 overflow-x-auto rounded-sm bg-muted p-4 text-xs">{{ JSON.stringify(record, null, 2) }}</pre>
        </details>
        <template v-if="error">
          <p class="text-destructive" role="alert">{{ error }}</p>
          <Button class="h-10 px-4" @click="loadRecord">Réessayer</Button>
        </template>
      </template>
    </template>
  </section>
</template>
