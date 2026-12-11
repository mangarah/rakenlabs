import { useSyncExternalStore } from 'react'
import type { Session } from './types'

// shortcut: refresh token masih di localStorage (terbaca XSS); pindah ke cookie httpOnly kalau backend mendukung.
const KEY = 'rakenlabs.session'
const listeners = new Set<() => void>()
let raw: string | null | undefined
let parsed: Session | null = null

export function getSession(): Session | null {
  const next = localStorage.getItem(KEY)
  if (next !== raw) {
    raw = next
    try {
      parsed = next ? (JSON.parse(next) as Session) : null
    } catch {
      parsed = null
    }
  }
  return parsed
}

export function setSession(session: Session | null) {
  // Pilih field satu per satu: access_token di body respons tidak boleh ikut tersimpan.
  const { refresh_token, user } = session ?? {}
  if (session) localStorage.setItem(KEY, JSON.stringify({ refresh_token, user }))
  else localStorage.removeItem(KEY)
  listeners.forEach((listener) => listener())
}

export function subscribeSession(listener: () => void) {
  listeners.add(listener)
  globalThis.addEventListener?.('storage', listener) // login/logout dari tab lain
  return () => {
    listeners.delete(listener)
    globalThis.removeEventListener?.('storage', listener)
  }
}

// Sesi versi lama masih menyimpan access token: tulis ulang tanpa itu.
const stored = getSession()
if (stored) setSession(stored)

export const useSession = () => useSyncExternalStore(subscribeSession, getSession)
