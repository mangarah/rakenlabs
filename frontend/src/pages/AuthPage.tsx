import { useMutation } from '@tanstack/react-query'
import type { FormEvent } from 'react'
import { Link, Navigate } from 'react-router'
import { api } from '../api/client'
import { setSession, useSession } from '../api/session'
import type { Session } from '../api/types'
import { buttonClass, Card, ErrorText, Field, inputClass } from '../components/ui'

export function AuthPage({ mode }: { mode: 'login' | 'register' }) {
  const session = useSession()
  const isRegister = mode === 'register'
  const auth = useMutation({
    mutationFn: (body: Record<string, unknown>) => api<Session>(`/auth/${mode}`, { method: 'POST', body }),
    onSuccess: setSession,
  })

  if (session) return <Navigate to="/dashboard" replace />

  const submit = (e: FormEvent<HTMLFormElement>) => {
    e.preventDefault()
    auth.mutate(Object.fromEntries(new FormData(e.currentTarget)))
  }

  return (
    <main className="mx-auto mt-16 w-full max-w-sm px-4">
      <h1 className="mb-4 text-center text-2xl font-bold">Rakenlabs</h1>
      <Card title={isRegister ? 'Buat akun' : 'Masuk'}>
        <form onSubmit={submit} className="space-y-3">
          {isRegister && (
            <Field label="Nama">
              <input name="name" required autoComplete="name" className={inputClass} />
            </Field>
          )}
          <Field label="Email">
            <input name="email" type="email" required autoComplete="email" className={inputClass} />
          </Field>
          <Field label="Password">
            <input
              name="password"
              type="password"
              required
              minLength={8}
              autoComplete={isRegister ? 'new-password' : 'current-password'}
              className={inputClass}
            />
          </Field>
          <ErrorText error={auth.error} />
          <button className={`${buttonClass} w-full`} disabled={auth.isPending}>
            {isRegister ? 'Daftar' : 'Masuk'}
          </button>
        </form>
        <p className="mt-3 text-center text-sm">
          <Link className="text-indigo-700 underline" to={isRegister ? '/login' : '/register'}>
            {isRegister ? 'Sudah punya akun? Masuk' : 'Belum punya akun? Daftar'}
          </Link>
        </p>
      </Card>
      {import.meta.env.VITE_USE_MOCKS === 'true' && (
        <p className="mt-3 text-center text-xs text-slate-500">
          Mode mock: demo@rakenlabs.test, password apa saja (min. 8 karakter).
        </p>
      )}
    </main>
  )
}
