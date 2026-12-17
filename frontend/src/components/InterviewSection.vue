<script setup lang="ts">
import { SHIFT_HOURS } from '@/composables/useWeek'
import { CalendarClock, LoaderCircle, Square, Upload } from '@lucide/vue'
import { computed, onMounted, onUnmounted, reactive, ref, watch } from 'vue'
import { onBeforeRouteLeave } from 'vue-router'
import ConfirmDialog from '@/components/ConfirmDialog.vue'
import { Button } from '@/components/ui/button'
import { useAuth } from '@/composables/useAuth'
import {
  type Candidate,
  errorMessage,
  generateReport,
  MAX_AUDIO_BYTES,
  type Report,
  scheduleInterview,
  scheduleTrial,
  validateReport,
} from '@/composables/useCandidates'
import { useRecorder } from '@/composables/useRecorder'

const props = defineProps<{ candidate: Candidate }>()
const emit = defineEmits<{ update: [Candidate] }>()
const { user } = useAuth()
const isManager = computed(() => user.value?.role === 'manager')
const stage = computed(() => props.candidate.stage)

const busy = ref(false)
const error = ref('')
async function run(action: () => Promise<Candidate>) {
  busy.value = true
  error.value = ''
  try {
    emit('update', await action())
    return true
  } catch (e) {
    error.value = errorMessage(e)
    return false
  } finally {
    busy.value = false
  }
}

// Dates: <input type="datetime-local"> works in local time, the API in ISO.
const toInput = (iso: string | null) =>
  iso ? new Date(new Date(iso).getTime() - new Date(iso).getTimezoneOffset() * 60_000).toISOString().slice(0, 16) : ''
const dateTime = (iso: string) =>
  new Date(iso).toLocaleString('fr-FR', { weekday: 'long', day: 'numeric', month: 'long', hour: '2-digit', minute: '2-digit' })

const interviewAt = ref(toInput(props.candidate.interview_at))
const trialAt = ref(toInput(props.candidate.trial_at))
const editingInterview = ref(false)
const editingTrial = ref(false)

async function saveInterview() {
  if (!interviewAt.value) return (error.value = "Choisissez la date et l'heure de l'entretien.")
  if (await run(() => scheduleInterview(props.candidate.id, new Date(interviewAt.value).toISOString())))
    editingInterview.value = false
}
async function saveTrial() {
  if (!trialAt.value) return (error.value = "Choisissez la date et l'heure de l'essai.")
  if (await run(() => scheduleTrial(props.candidate.id, new Date(trialAt.value).toISOString())))
    editingTrial.value = false
}

// Notes and recording
const { recording, seconds, audio, start, stop } = useRecorder()
const notes = ref(props.candidate.interview_notes)
const consent = ref(false)
const redo = ref(false)
const confirmRedo = ref(false)
const clock = computed(() => `${Math.floor(seconds.value / 60)}:${String(seconds.value % 60).padStart(2, '0')}`)

async function record() {
  error.value = ''
  try {
    await start()
  } catch (e) {
    error.value =
      (e as Error).message === 'insecure'
        ? 'Le micro exige une connexion sécurisée (HTTPS). Importez un fichier audio à la place.'
        : 'Micro indisponible. Autorisez-le dans les réglages, ou importez un fichier audio.'
  }
}
function pickAudio(e: Event) {
  const file = (e.target as HTMLInputElement).files?.[0]
  if (file) audio.value = file
}
const canSend = computed(
  () => !recording.value && (audio.value ? consent.value : notes.value.trim().length > 0),
)
async function send() {
  if (audio.value && audio.value.size > MAX_AUDIO_BYTES) return (error.value = "L'enregistrement dépasse 14 Mo.")
  // On failure the audio stays here, so it can be sent again.
  if (await run(() => generateReport(props.candidate.id, notes.value, audio.value))) {
    audio.value = null
    redo.value = false
  }
}

// An unsent recording only exists on this screen.
const unsent = () => recording.value || audio.value !== null
const warn = (e: BeforeUnloadEvent) => unsent() && e.preventDefault()
onMounted(() => addEventListener('beforeunload', warn))
onUnmounted(() => removeEventListener('beforeunload', warn))
onBeforeRouteLeave(() => !unsent() || confirm("L'enregistrement n'a pas été envoyé. Quitter et le perdre ?"))

// Report
const rubrics: { key: keyof Report; title: string }[] = [
  { key: 'strengths', title: 'Points forts' },
  { key: 'concerns', title: 'Points de vigilance' },
  { key: 'experience', title: 'Expérience' },
  { key: 'availability', title: 'Disponibilités' },
]
const draft = reactive<Report>({ strengths: '', concerns: '', experience: '', availability: '' })
watch(
  () => props.candidate.report,
  (r) => r && Object.assign(draft, r),
  { immediate: true },
)
const editable = computed(() => isManager.value && stage.value === 'report_to_validate')
const showCapture = computed(
  () => isManager.value && (stage.value === 'interview_scheduled' || (stage.value === 'report_to_validate' && redo.value)),
)
const showReport = computed(() => !!props.candidate.report && !showCapture.value)

// Only the arrival time is asked: the shift length sent to Skello is an assumption.
const hour = (d: Date) => d.toLocaleTimeString('fr-FR', { hour: '2-digit', minute: '2-digit' })
const skelloShift = computed(() => {
  if (!props.candidate.trial_at) return ''
  const from = new Date(props.candidate.trial_at)
  const to = new Date(from.getTime() + SHIFT_HOURS * 3_600_000)
  const day = from.toLocaleDateString('fr-FR', { day: 'numeric', month: 'long' })
  const position = props.candidate.position === 'kitchen' ? 'cuisine' : 'salle'
  return `${props.candidate.first_name} ${props.candidate.last_name}, essai en ${position}, le ${day} de ${hour(from)} à ${hour(to)}`
})

const card = 'flex flex-col gap-4 rounded-md border bg-card p-5 text-sm'
const field = 'w-full rounded-md border border-input bg-card px-3 py-2 text-sm text-foreground outline-none placeholder:text-muted-foreground focus-visible:border-primary focus-visible:ring-2 focus-visible:ring-primary/20'
const link = 'w-fit cursor-pointer text-base text-muted-foreground underline underline-offset-4 hover:text-primary'
</script>

<template>
  <!-- Interview date -->
  <section :class="card">
    <h2 class="text-base">Entretien</h2>
    <template v-if="stage === 'interview_to_schedule' || editingInterview">
      <label class="flex flex-col gap-2">
        <span class="req">Date et heure</span>
        <input v-model="interviewAt" type="datetime-local" :class="field" />
      </label>
      <Button class="h-10 px-4" :disabled="busy" @click="saveInterview">
        <CalendarClock aria-hidden="true" /> {{ editingInterview ? 'Enregistrer la date' : "Planifier l'entretien" }}
      </Button>
    </template>
    <template v-else>
      <p class="first-letter:uppercase">{{ dateTime(candidate.interview_at!) }}</p>
      <button v-if="stage === 'interview_scheduled'" type="button" :class="link" @click="editingInterview = true">
        Changer la date
      </button>
      <p v-if="stage === 'interview_scheduled' && !isManager" class="text-muted-foreground">
        En attente du compte rendu du manager.
      </p>
    </template>
  </section>

  <!-- Notes / recording (manager) -->
  <section v-if="showCapture" :class="card">
    <h2 class="text-base">Compte rendu</h2>
    <label class="flex cursor-pointer items-start gap-3">
      <input v-model="consent" type="checkbox" class="mt-1 size-5 accent-primary" />
      <span class="req">Le candidat accepte que l'entretien soit enregistré et analysé par une IA.</span>
    </label>

    <Button v-if="recording" class="h-10 px-4" @click="stop">
      <Square aria-hidden="true" /> Arrêter ({{ clock }})
    </Button>
    <template v-else>
      <Button class="h-10 px-4" :disabled="!consent || busy" @click="record">
        {{ audio ? 'Recommencer' : "Enregistrer l'entretien" }}
      </Button>
      <label class="flex w-fit cursor-pointer items-center gap-2 text-muted-foreground hover:text-primary">
        <Upload class="size-4" aria-hidden="true" /> Importer un fichier audio
        <input type="file" accept="audio/*" class="sr-only" @change="pickAudio" />
      </label>
    </template>
    <p v-if="recording" role="status">Enregistrement en cours. Gardez cet écran ouvert.</p>
    <p v-else-if="audio" role="status">Audio prêt ({{ (audio.size / 1024 / 1024).toFixed(1) }} Mo), pas encore envoyé.</p>

    <label class="flex flex-col gap-2">
      <span>Notes écrites</span>
      <textarea v-model="notes" rows="5" maxlength="20000" :class="[field, 'resize-y']" />
    </label>

    <Button class="h-10 px-4" :disabled="!canSend || busy" @click="send">
      <LoaderCircle v-if="busy" class="animate-spin" aria-hidden="true" />
      {{ busy ? "L'IA rédige le rapport…" : 'Rédiger le rapport' }}
    </Button>
    <button v-if="redo" type="button" :class="link" :disabled="busy" @click="redo = false">Garder le rapport actuel</button>
  </section>

  <!-- AI report -->
  <section v-if="showReport" :class="card">
    <h2 class="text-base">Rapport d'entretien</h2>
    <p v-if="stage === 'report_to_validate'" class="text-muted-foreground">
      {{ isManager ? "Rédigé par une IA : relisez et corrigez avant de valider." : "Rédigé par une IA, pas encore validé par le manager." }}
    </p>
    <div v-for="r in rubrics" :key="r.key">
      <label :for="r.key" class="mb-1 block text-sm font-medium">{{ r.title }}</label>
      <textarea v-if="editable" :id="r.key" v-model="draft[r.key]" rows="4" maxlength="5000" :class="[field, 'resize-y']" />
      <p v-else class="whitespace-pre-line">{{ candidate.report![r.key] }}</p>
    </div>
    <template v-if="editable">
      <Button class="h-10 px-4" :disabled="busy" @click="run(() => validateReport(candidate.id, draft))">
        <LoaderCircle v-if="busy" class="animate-spin" aria-hidden="true" />
        Valider le rapport
      </Button>
      <button type="button" :class="link" @click="confirmRedo = true">Refaire le rapport</button>
    </template>
  </section>

  <ConfirmDialog
    v-model:open="confirmRedo"
    title="Refaire le rapport ?"
    description="L'audio de l'entretien n'est jamais conservé. Pour refaire le rapport, il faudra réenregistrer ou importer un fichier audio, ou partir de vos notes. Le rapport actuel reste en place tant que le nouveau n'est pas rédigé."
    confirm-label="Continuer"
    @confirm="(redo = true), (confirmRedo = false)"
  />

  <!-- Trial date -->
  <section v-if="stage === 'trial_to_schedule' || candidate.trial_at" :class="card">
    <h2 class="text-base">Essai</h2>
    <template v-if="isManager && (stage === 'trial_to_schedule' || (editingTrial && stage === 'trial_scheduled'))">
      <label class="flex flex-col gap-2">
        <span class="req">Date et heure d'arrivée</span>
        <input v-model="trialAt" type="datetime-local" :class="field" />
      </label>
      <Button class="h-10 px-4" :disabled="busy" @click="saveTrial">
        <CalendarClock aria-hidden="true" /> Fixer la date d'essai
      </Button>
    </template>
    <p v-else-if="stage === 'trial_to_schedule'" class="text-muted-foreground">Le manager n'a pas encore fixé la date.</p>
    <template v-else>
      <p class="first-letter:uppercase">{{ dateTime(candidate.trial_at!) }}</p>
      <div class="rounded-sm bg-muted px-4 py-3 text-sm">
        <p class="font-medium text-primary">Créneau envoyé à Skello (simulé)</p>
        <p>{{ skelloShift }}</p>
        <p class="text-muted-foreground">Durée supposée : {{ SHIFT_HOURS }} h.</p>
      </div>
      <button v-if="isManager && stage === 'trial_scheduled'" type="button" :class="link" @click="editingTrial = true">Changer la date</button>
    </template>
  </section>

  <p v-if="error" class="text-destructive" role="alert">{{ error }}</p>
</template>
