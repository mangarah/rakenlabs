import { getSession, setSession } from './session'

export const API_URL: string = (import.meta.env.VITE_API_URL || '/api').replace(/\/$/, '')

export class ApiError extends Error {
  status: number
  constructor(status: number, message: string) {
    super(message)
    this.status = status
  }
}

// credentials: cookie access token ikut terkirim dan Set-Cookie diterima.
const request = (path: string, init: RequestInit) => fetch(API_URL + path, { ...init, credentials: 'include' })

let refreshing: Promise<void> | null = null

async function refresh() {
  const used = getSession()
  if (!used) return
  const res = await request('/auth/refresh', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ refresh_token: used.refresh_token }),
  })
  // Logout / ganti akun selagi menunggu: jangan hidupkan sesi lama.
  const current = getSession()
  if (!current || current.refresh_token !== used.refresh_token) return
  if (res.ok) setSession({ ...current, ...(await res.json()) })
  else if (res.status === 401 || res.status === 403) setSession(null)
  // 5xx: biarkan sesi, request aslinya gagal dan bisa dicoba lagi.
}

export async function api<T>(path: string, options: { method?: string; body?: unknown } = {}): Promise<T> {
  const send = () =>
    request(path, {
      method: options.method ?? 'GET',
      headers: options.body === undefined ? undefined : { 'Content-Type': 'application/json' },
      body: options.body === undefined ? undefined : JSON.stringify(options.body),
    })

  const sent = getSession()
  let res = await send()

  if (res.status === 401 && sent && path !== '/auth/login' && path !== '/auth/register') {
    // Satu refresh untuk semua request yang 401 bersamaan (refresh token bisa dirotasi).
    // Refresh token dirotasi tiap refresh: kalau sudah berubah, cookie-nya sudah baru.
    if (getSession()?.refresh_token === sent.refresh_token) {
      refreshing ??= refresh().finally(() => (refreshing = null))
      await refreshing
    }
    const next = getSession()
    // Hanya ulangi kalau masih akun yang sama.
    if (next && next.user.id === sent.user.id && next.refresh_token !== sent.refresh_token) {
      res = await send()
    }
  }

  if (!res.ok) {
    const body = await res.json().catch(() => null)
    throw new ApiError(res.status, body?.error ?? body?.message ?? `Permintaan gagal (${res.status})`)
  }
  return (res.status === 204 ? undefined : await res.json()) as T
}
