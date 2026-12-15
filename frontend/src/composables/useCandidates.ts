import { api, type ApiError } from '@/composables/useAuth'

export type Position = 'floor' | 'kitchen'
export type ContractType = 'cdi' | 'cdd' | 'extra'

export interface Candidate {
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

// Backend error codes → messages that say what to do.
const messages: Record<string, string> = {
  missing_cv: 'Ajoutez le CV du candidat (PDF).',
  invalid_cv: "Le CV doit être un fichier PDF. Exportez-le en PDF, puis ajoutez-le à nouveau.",
  cv_too_large: 'Le CV dépasse 5 Mo. Ajoutez une version plus légère.',
  invalid_position: 'Choisissez le poste : salle ou cuisine.',
  invalid_contract_type: 'Choisissez le contrat : CDI, CDD ou extra.',
  candidate_not_found: "Ce candidat n'existe plus. Il a peut-être été supprimé.",
  forbidden: "Votre profil n'a pas accès à cette action.",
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
