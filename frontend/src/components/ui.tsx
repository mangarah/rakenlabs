import { useState, type ReactNode } from 'react'

const focus = 'focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary'
export const buttonClass = `rounded-xl bg-primary px-4 py-2 text-sm font-semibold text-on-primary transition hover:bg-primary-hover active:scale-[.98] disabled:opacity-50 ${focus}`
export const secondaryClass = `rounded-xl bg-slate-100 px-3 py-1.5 text-sm font-medium transition hover:bg-slate-200 active:scale-[.98] disabled:opacity-50 ${focus}`
export const inputClass = `mt-1 w-full rounded-xl border border-slate-200 bg-slate-50 px-3.5 py-2.5 text-sm ${focus}`

export function Card({ title, children }: { title?: string; children: ReactNode }) {
  return (
    <section className="rounded-2xl bg-surface p-6">
      {title && <h2 className="mb-4 text-lg font-semibold">{title}</h2>}
      {children}
    </section>
  )
}

export function Field({ label, children }: { label: string; children: ReactNode }) {
  return (
    <label className="block text-sm font-medium">
      {label}
      {children}
    </label>
  )
}

export function ErrorText({ error }: { error: Error | null }) {
  return error ? (
    <p role="alert" className="rounded-xl bg-red-50 px-3 py-2 text-sm text-red-700">
      {error.message}
    </p>
  ) : null
}

export const Loading = () => <p className="text-sm text-slate-500">Memuat…</p>
export const Empty = ({ children }: { children: ReactNode }) => <p className="text-sm text-slate-500">{children}</p>

export function Table({ head, children }: { head: string[]; children: ReactNode }) {
  return (
    <div className="overflow-x-auto">
      <table className="w-full text-left text-sm [&_td]:py-2 [&_td]:pr-4 [&_th]:pr-4 [&_th]:pb-2">
        <thead className="text-slate-500">
          <tr>
            {head.map((h) => (
              <th key={h} className="font-medium">
                {h}
              </th>
            ))}
          </tr>
        </thead>
        <tbody className="divide-y divide-slate-100">{children}</tbody>
      </table>
    </div>
  )
}

export function CopyButton({ text, label = 'Salin' }: { text: string; label?: string }) {
  const [done, setDone] = useState(false)
  return (
    <button
      type="button"
      className={secondaryClass}
      onClick={() => {
        // Gagal (mis. izin clipboard ditolak): tombol tidak berubah, user bisa salin manual.
        navigator.clipboard.writeText(text).then(() => {
          setDone(true)
          setTimeout(() => setDone(false), 1500)
        }, () => {})
      }}
    >
      <span aria-live="polite">{done ? 'Tersalin' : label}</span>
    </button>
  )
}
