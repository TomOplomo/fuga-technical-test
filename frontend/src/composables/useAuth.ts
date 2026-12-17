import { ref } from 'vue'

export type Role = 'hr' | 'manager'
export interface User { id: string | number; name: string; role: Role }

const API = import.meta.env.VITE_API_URL ?? ''
const TOKEN_KEY = 'fuga_token'
const USER_KEY = 'fuga_user'

const token = ref(localStorage.getItem(TOKEN_KEY))
const user = ref<User | null>(JSON.parse(localStorage.getItem(USER_KEY) ?? 'null'))

export interface ApiError extends Error { status?: number; code?: string }

/** Calls the API with the session token; returns undefined on 204, the Response itself when raw. */
export async function api<T>(path: string, init: RequestInit = {}, raw = false): Promise<T> {
  const headers = new Headers(init.headers)
  if (token.value) headers.set('Authorization', `Bearer ${token.value}`)
  const res = await fetch(`${API}/api/v1${path}`, { ...init, headers })
  if (!res.ok) {
    const body = await res.json().catch(() => ({}))
    if (res.status === 401 && token.value) logout()
    throw Object.assign(new Error(body.message ?? 'Erreur serveur'), { status: res.status, code: body.error })
  }
  if (raw) return res as T
  return (res.status === 204 ? undefined : await res.json()) as T
}

function logout() {
  token.value = null
  user.value = null
  localStorage.removeItem(TOKEN_KEY)
  localStorage.removeItem(USER_KEY)
}

async function login(role: Role, password: string) {
  const data = await api<{ access_token: string; user: User }>('/auth/login', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ role, password }),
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
    user.value = await api<User>('/users/me')
    localStorage.setItem(USER_KEY, JSON.stringify(user.value))
    return true
  } catch (e) {
    if ((e as { status?: number }).status === 401) logout()
    return !!token.value
  }
}

export const useAuth = () => ({ token, user, login, logout, validate })
