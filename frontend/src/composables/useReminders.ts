import { computed, onMounted, onUnmounted, ref } from 'vue'
import { type Candidate, errorMessage, listCandidates, positionLabel } from '@/composables/useCandidates'

const LEAD_MS = 2 * 60 * 60 * 1000
// How long a sent reminder stays listed once the trial has started.
const KEEP_MS = 24 * 60 * 60 * 1000

export interface Reminder {
  candidate: Candidate
  sendAt: Date
  due: boolean
  message: string
}

// Shared by the tab bar badge and the notifications screen.
const candidates = ref<Candidate[]>([])
const now = ref(Date.now())
const loaded = ref(false)
const error = ref('')

async function refresh() {
  try {
    candidates.value = await listCandidates()
    loaded.value = true
    error.value = ''
  } catch (e) {
    error.value = errorMessage(e)
  }
  now.value = Date.now()
}

const time = (d: Date) => d.toLocaleTimeString('fr-FR', { hour: '2-digit', minute: '2-digit' })

// Derived from trial_at on every read: moving or removing a trial moves its reminder.
// shortcut: nothing is pushed to Slack; a real send needs a server-side scheduler.
const reminders = computed<Reminder[]>(() =>
  candidates.value
    .filter((c) => c.trial_at && !c.debriefed_at && Date.parse(c.trial_at) > now.value - KEEP_MS)
    .sort((a, b) => Date.parse(a.trial_at!) - Date.parse(b.trial_at!))
    .map((c) => {
      const trial = new Date(c.trial_at!)
      const sendAt = new Date(trial.getTime() - LEAD_MS)
      const day = trial.toLocaleDateString('fr-FR', { weekday: 'long', day: 'numeric', month: 'long' })
      return {
        candidate: c,
        sendAt,
        due: sendAt.getTime() <= now.value,
        message: `⏰ Rappel d'essai\n${c.first_name} ${c.last_name} arrive ${day} à ${time(trial)}.\nPoste visé : ${positionLabel(c.position).toLowerCase()}.`,
      }
    }),
)

/** Reminders already sent for a trial that has not started yet: what the badge signals. */
const hasNew = computed(() => reminders.value.some((r) => r.due && Date.parse(r.candidate.trial_at!) > now.value))

/** `poll` is for the one component that stays mounted: it keeps the clock and the list fresh. */
export function useReminders({ poll = false } = {}) {
  let timer: ReturnType<typeof setInterval>
  onMounted(() => {
    refresh()
    if (poll) timer = setInterval(refresh, 30_000)
  })
  onUnmounted(() => clearInterval(timer))
  return { candidates, reminders, hasNew, loaded, error, refresh }
}
