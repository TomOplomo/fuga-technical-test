import { api, type ApiError } from '@/composables/useAuth'

export type Position = 'floor' | 'kitchen'
export type ContractType = 'cdi' | 'cdd' | 'extra'

export type Stage =
  | 'interview_to_schedule'
  | 'interview_scheduled'
  | 'report_to_validate'
  | 'trial_to_schedule'
  | 'trial_scheduled'
  | 'hr_to_validate'
  | 'rejected'
  | 'validated'
export const stageLabels: Record<Stage, string> = {
  interview_to_schedule: 'Entretien à planifier',
  interview_scheduled: 'Entretien prévu',
  report_to_validate: 'Rapport à valider',
  trial_to_schedule: 'Essai à planifier',
  trial_scheduled: 'Essai prévu',
  hr_to_validate: 'À valider par les RH',
  rejected: 'Non retenu',
  validated: 'Dossier validé',
}

// Badge tone of each stage: amber when someone must act, green when hired, grey when closed.
export type Tone = 'info' | 'warning' | 'success' | 'neutral'
export const stageTone: Record<Stage, Tone> = {
  interview_to_schedule: 'info',
  interview_scheduled: 'info',
  report_to_validate: 'warning',
  trial_to_schedule: 'info',
  trial_scheduled: 'info',
  hr_to_validate: 'warning',
  rejected: 'neutral',
  validated: 'success',
}

/** The hiring process grouped by step, in order (dashboard funnel, list filter). */
export const stageGroups: { label: string; stages: Stage[] }[] = [
  { label: 'Entretien', stages: ['interview_to_schedule', 'interview_scheduled'] },
  { label: 'Rapport IA', stages: ['report_to_validate'] },
  { label: 'Essai', stages: ['trial_to_schedule', 'trial_scheduled'] },
  { label: 'Validation RH', stages: ['hr_to_validate'] },
  { label: 'Validés', stages: ['validated'] },
  { label: 'Non retenus', stages: ['rejected'] },
]

export interface Report {
  strengths: string
  concerns: string
  experience: string
  availability: string
}

export interface Debrief {
  hired: boolean
  comment: string
  start_date: string | null // YYYY-MM-DD
  end_date: string | null
  weekly_hours: number | null
}

export interface PayrollForm {
  job_title: string
  email: string
  phone: string
  birth_date: string
  birth_place: string
  social_security_number: string
  street_number: number
  street: string
  postal_code: string
  city: string
}

/** What would be sent to PayFit (HR only). */
export interface PayfitRecord {
  collaborator: {
    firstName: string
    lastName: string
    personalEmail: string
    personalPhoneNumber?: string
    socialSecurityNumber?: string
    personalAddress: { streetNumber: number; addressFirstLine: string; postCode: string; city: string; country: string }
    birthInformation: { birthDate: string; birthPlace?: string }
  }
  contract: { jobTitle: string; startDate: string }
  to_complete_in_payfit: { contract_type: ContractType; end_date: string | null; weekly_hours: number | null }
}

export interface Candidate {
  validated_at: string | null
  debrief: Debrief | null
  debriefed_at: string | null
  stage: Stage
  interview_at: string | null
  interview_notes: string
  report: Report | null
  report_validated_at: string | null
  trial_at: string | null
  id: string
  first_name: string
  last_name: string
  position: Position
  contract_type: ContractType
  notes: string
  cv_filename: string
  has_cv: boolean
  created_at: string
  updated_at: string
}

export interface CandidateForm {
  first_name: string
  last_name: string
  position: Position
  contract_type: ContractType
  notes: string
  cv: File | null
}

export const positions: { value: Position; label: string }[] = [
  { value: 'floor', label: 'Salle' },
  { value: 'kitchen', label: 'Cuisine' },
]
export const contracts: { value: ContractType; label: string }[] = [
  { value: 'cdi', label: 'CDI' },
  { value: 'cdd', label: 'CDD' },
  { value: 'extra', label: 'Extra' },
]
export const positionLabel = (p: Position) => positions.find((x) => x.value === p)?.label ?? p
export const contractLabel = (c: ContractType) => contracts.find((x) => x.value === c)?.label ?? c

export const MAX_CV_BYTES = 5 * 1024 * 1024
export const MAX_AUDIO_BYTES = 14 * 1024 * 1024

// Backend error codes → messages that say what to do.
const messages: Record<string, string> = {
  missing_cv: 'Ajoutez le CV du candidat (PDF).',
  invalid_cv: "Le CV doit être un fichier PDF. Exportez-le en PDF, puis ajoutez-le à nouveau.",
  cv_too_large: 'Le CV dépasse 5 Mo. Ajoutez une version plus légère.',
  invalid_position: 'Choisissez le poste : salle ou cuisine.',
  invalid_contract_type: 'Choisissez le contrat : CDI, CDD ou extra.',
  candidate_not_found: "Ce candidat n'existe plus. Il a peut-être été supprimé.",
  forbidden: "Votre profil n'a pas accès à cette action.",
  invalid_stage: 'La fiche a changé entre-temps. Rechargez la page.',
  invalid_date: 'Choisissez une date à venir.',
  missing_input: 'Ajoutez des notes ou un enregistrement.',
  consent_required: "Cochez l'accord du candidat avant d'envoyer l'enregistrement.",
  invalid_audio: "Ce format audio n'est pas accepté. Utilisez un fichier m4a, mp3, wav ou webm.",
  audio_too_large: "L'enregistrement dépasse 14 Mo.",
  ai_not_configured: "L'IA n'est pas configurée sur le serveur (clé Gemini manquante).",
  invalid_email: 'Vérifiez l’adresse e-mail.',
  invalid_postal_code: 'Le code postal comporte 5 chiffres.',
  invalid_ssn: 'Le numéro de sécurité sociale comporte 15 chiffres.',
  invalid_hours: 'Indiquez les heures par semaine, de 1 à 48.',
  contract_locked: 'Le contrat ne peut plus changer : le débrief en dépend.',
  ai_failed: "L'IA n'a pas pu rédiger le rapport. Réessayez, rien n'est perdu.",
}
export function errorMessage(e: unknown): string {
  const err = e as ApiError
  if (err.code && messages[err.code]) return messages[err.code]!
  if (err.code === 'invalid_body') return 'Vérifiez le prénom et le nom : ils sont obligatoires (100 caractères max).'
  if (err.status === undefined) return 'Le serveur ne répond pas. Vérifiez votre connexion, puis réessayez.'
  return 'Une erreur est survenue. Réessayez dans un instant.'
}

/** Multipart body: only the given fields are sent (an update changes only those). */
function toFormData(form: Partial<CandidateForm>): FormData {
  const fd = new FormData()
  for (const [key, value] of Object.entries(form)) {
    if (value === undefined || value === null) continue
    fd.append(key, value as string | Blob)
  }
  return fd
}

export const listCandidates = () => api<Candidate[]>('/candidates')
export const getCandidate = (id: string) => api<Candidate>(`/candidates/${id}`)
export const createCandidate = (form: CandidateForm) =>
  api<Candidate>('/candidates', { method: 'POST', body: toFormData(form) })
export const updateCandidate = (id: string, form: Partial<CandidateForm>) =>
  api<Candidate>(`/candidates/${id}`, { method: 'PATCH', body: toFormData(form) })
export const deleteCandidate = (id: string) => api<void>(`/candidates/${id}`, { method: 'DELETE' })

const putJson = (path: string, body: unknown) =>
  api<Candidate>(path, { method: 'PUT', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body) })
export const scheduleInterview = (id: string, at: string) => putJson(`/candidates/${id}/interview`, { interview_at: at })
export const validateReport = (id: string, report: Report) => putJson(`/candidates/${id}/report`, report)
export const scheduleTrial = (id: string, at: string) => putJson(`/candidates/${id}/trial`, { trial_at: at })

export const saveDebrief = (id: string, debrief: Debrief) => putJson(`/candidates/${id}/debrief`, debrief)

export const validateCandidate = (id: string, form: PayrollForm) => putJson(`/candidates/${id}/validation`, form)
export const getPayfit = (id: string) => api<PayfitRecord>(`/candidates/${id}/payfit`)

/** Sends notes and/or audio to the AI. The audio is not stored by the server. */
export function generateReport(id: string, notes: string, audio: Blob | null) {
  const fd = new FormData()
  if (notes.trim()) fd.append('notes', notes)
  if (audio) {
    fd.append('audio', audio, 'interview')
    fd.append('consent', 'true') // the UI only enables sending once the box is ticked
  }
  return api<Candidate>(`/candidates/${id}/report`, { method: 'POST', body: fd })
}

/** The CV route needs the token, so it is fetched as a blob and opened from a local URL. */
export async function openCv(id: string, filename: string) {
  // Opened before the await: browsers only allow a new tab straight from the click.
  const tab = window.open('', '_blank')
  try {
    const res = await api<Response>(`/candidates/${id}/cv`, {}, true)
    const url = URL.createObjectURL(await res.blob())
    if (tab) tab.location.href = url
    else Object.assign(document.createElement('a'), { href: url, download: filename }).click() // no tab (installed app): iOS previews the download
    setTimeout(() => URL.revokeObjectURL(url), 60_000)
  } catch (e) {
    tab?.close()
    throw e
  }
}
