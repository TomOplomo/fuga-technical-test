import { ref } from 'vue'

export type Role = 'hr' | 'manager'
export interface User { id: string | number; name: string; role: Role }

const API = import.meta.env.VITE_API_URL ?? ''
const TOKEN_KEY = 'fuga_token'
const USER_KEY = 'fuga_user'

const token = ref(localStorage.getItem(TOKEN_KEY))
const user = ref<User | null>(JSON.parse(localStorage.getItem(USER_KEY) ?? 'null'))

async function api<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch(`${API}/api/v1${path}`, init)
  if (!res.ok) {
    const body = await res.json().catch(() => ({}))
    throw Object.assign(new Error(body.message ?? 'Erreur serveur'), { status: res.status })
  }
  return res.json()
}

function logout() {
  token.value = null
  user.value = null
  localStorage.removeItem(TOKEN_KEY)
  localStorage.removeItem(USER_KEY)
}

async function login(role: Role) {
  const data = await api<{ access_token: string; user: User }>('/auth/login', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ role }),
  })
  token.value = data.access_token
  user.value = data.user
  localStorage.setItem(TOKEN_KEY, data.access_token)
  localStorage.setItem(USER_KEY, JSON.stringify(data.user))
}

// Validates the stored token; only a 401 logs out (a network error keeps the session).
async function validate() {
  if (!token.value) return false
  try {
    user.value = await api<User>('/users/me', { headers: { Authorization: `Bearer ${token.value}` } })
    localStorage.setItem(USER_KEY, JSON.stringify(user.value))
    return true
  } catch (e) {
    if ((e as { status?: number }).status === 401) logout()
    return !!token.value
  }
}

export const useAuth = () => ({ token, user, login, logout, validate })
