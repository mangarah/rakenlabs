import { useQuery } from '@tanstack/react-query'
import { useEffect, useState } from 'react'
import { Link, Navigate, NavLink, Outlet, useLocation } from 'react-router'
import { api } from '../api/client'
import { getSession, setSession, useSession } from '../api/session'
import type { Wallet } from '../api/types'
import { formatMoney } from '../format'
import { GROUPS } from '../nav'
import { FooterLinks } from './FooterLinks'
import { buttonClass, secondaryClass } from './ui'

function logout() {
  const session = getSession()
  if (session) {
    // Best effort: sesi lokal tetap dibuang walau server tidak terjangkau.
    api('/auth/logout', { method: 'POST', body: { refresh_token: session.refresh_token } }).catch(() => {})
  }
  setSession(null)
}

function ThemeToggle() {
  const [dark, setDark] = useState(() => document.documentElement.classList.contains('dark'))
  const toggle = () => {
    const next = !dark
    document.documentElement.classList.toggle('dark', next)
    localStorage.setItem('theme', next ? 'dark' : 'light')
    setDark(next)
  }
  return (
    <button className={secondaryClass} onClick={toggle} aria-pressed={dark}>
      {dark ? 'Gelap' : 'Terang'}
    </button>
  )
}

const linkClass = ({ isActive }: { isActive: boolean }) =>
  `flex items-center justify-between gap-2 rounded-xl px-3 py-2 text-sm font-medium transition ${isActive ? 'bg-accent-soft text-accent' : 'text-slate-600 hover:bg-slate-100'}`

function Sidebar({ onNavigate }: { onNavigate: () => void }) {
  return (
    <nav aria-label="Menu utama" className="space-y-5 p-3" onClick={(e) => (e.target as Element).closest('a') && onNavigate()}>
      <NavLink to="/dashboard" className={linkClass}>
        Ringkasan
      </NavLink>
      {GROUPS.map((group) => (
        <div key={group.title}>
          <p className="mb-1 px-3 text-xs font-semibold text-slate-500">{group.title}</p>
          {group.items.map((item) => (
            <NavLink key={item.to} to={item.to} className={linkClass}>
              {item.label}
              {item.soon && <span className="text-xs font-normal text-slate-500">Segera</span>}
            </NavLink>
          ))}
        </div>
      ))}
    </nav>
  )
}

export function Layout() {
  const session = useSession()
  const [open, setOpen] = useState(false)
  const { pathname } = useLocation()
  const wallet = useQuery({ queryKey: ['wallet'], queryFn: () => api<Wallet>('/wallet'), enabled: !!session })

  useEffect(() => {
    if (!open) return
    const onKey = (e: KeyboardEvent) => e.key === 'Escape' && setOpen(false)
    window.addEventListener('keydown', onKey)
    return () => window.removeEventListener('keydown', onKey)
  }, [open])

  if (!session) return <Navigate to="/login" replace />

  return (
    <div className="min-h-screen bg-slate-50 md:grid md:grid-cols-[15rem_1fr]">
      {open && <div className="fixed inset-0 z-20 bg-black/40 md:hidden" onClick={() => setOpen(false)} />}
      <aside
        id="sidebar"
        className={`fixed inset-y-0 left-0 z-30 w-60 overflow-y-auto bg-surface md:sticky md:top-0 md:h-screen md:translate-x-0 ${open ? '' : '-translate-x-full'}`}
      >
        <div className="flex items-center justify-between px-6 pt-4">
          <span className="flex items-center gap-2 text-lg font-bold tracking-tight"><span aria-hidden className="grid size-7 place-items-center rounded-lg bg-primary text-sm text-on-primary">R</span>Rakenlabs</span>
          <button className={`${secondaryClass} md:hidden`} onClick={() => setOpen(false)} aria-label="Tutup menu">
            Tutup
          </button>
        </div>
        <Sidebar onNavigate={() => setOpen(false)} />
      </aside>
      <div className="min-w-0">
        <header className="flex flex-wrap items-center gap-2 bg-surface px-4 py-3 md:px-8">
          <button className={`${secondaryClass} md:hidden`} onClick={() => setOpen(true)} aria-expanded={open} aria-controls="sidebar">
            Menu
          </button>
          <span className="ml-auto text-sm text-slate-500">
            Saldo <strong className="text-slate-900">{wallet.data ? formatMoney(wallet.data.balance) : '…'}</strong>
          </span>
          <Link to="/topup" className={buttonClass}>
            Topup
          </Link>
          <Link to="/ai/keys" className={secondaryClass}>
            Buat API key
          </Link>
          <ThemeToggle />
          <details className="relative">
            <summary className={`${secondaryClass} cursor-pointer list-none`} key={pathname}>
              Profil
            </summary>
            <div className="absolute right-0 z-10 mt-1 w-56 space-y-2 rounded-2xl border border-slate-200 bg-surface p-4 text-sm shadow-lg">
              <p className="font-medium">{session.user.name}</p>
              <p className="break-all text-slate-500">{session.user.email}</p>
              <button className={`${secondaryClass} w-full`} onClick={logout}>
                Keluar
              </button>
            </div>
          </details>
        </header>
        <main className="mx-auto max-w-5xl px-4 py-8 md:px-8">
          <Outlet />
          <FooterLinks className="mt-12 border-t border-slate-200 pt-4" />
        </main>
      </div>
    </div>
  )
}
