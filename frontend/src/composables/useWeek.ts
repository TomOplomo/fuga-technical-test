import type { Candidate } from '@/composables/useCandidates'

/** Length assumed for a trial shift, as sent to Skello (simulated). */
export const SHIFT_HOURS = 3

/** Monday 00:00 of the week holding `d` (French weeks start on Monday). */
export function startOfWeek(d: Date): Date {
  const day = new Date(d.getFullYear(), d.getMonth(), d.getDate())
  day.setDate(day.getDate() - ((day.getDay() + 6) % 7))
  return day
}

/** The 7 days of the week that starts on `monday`. */
export const weekDays = (monday: Date) =>
  Array.from({ length: 7 }, (_, i) => new Date(monday.getFullYear(), monday.getMonth(), monday.getDate() + i))

export const sameDay = (a: Date, b: Date) =>
  a.getFullYear() === b.getFullYear() && a.getMonth() === b.getMonth() && a.getDate() === b.getDate()

/** Candidates with a trial on `day`, earliest first. */
export const trialsOn = (day: Date, candidates: Candidate[]) =>
  candidates
    .filter((c) => c.trial_at && sameDay(new Date(c.trial_at), day))
    .sort((a, b) => Date.parse(a.trial_at!) - Date.parse(b.trial_at!))

export const hour = (iso: string) => new Date(iso).toLocaleTimeString('fr-FR', { hour: '2-digit', minute: '2-digit' })
