import { useMutation } from '@tanstack/react-query'
import { useState, type FormEvent } from 'react'
import { api } from '../api/client'
import { buttonClass, Card, ErrorText, Field, inputClass } from '../components/ui'
import type { NavItem } from '../nav'

export function ComingSoonPage({ item }: { item: NavItem }) {
  const [note, setNote] = useState('')
  // Endpoint usulan (belum ada di backend, lihat CHANGELOG.md).
  const interest = useMutation({ mutationFn: () => api('/interest', { method: 'POST', body: { menu: item.to.slice(1), note } }) })
  const submit = (e: FormEvent) => {
    e.preventDefault()
    interest.mutate()
  }

  return (
    <div className="max-w-lg space-y-4">
      <h1 className="text-xl font-bold">{item.label}</h1>
      <Card title="Segera hadir">
        <p className="mb-4 text-sm">{item.desc}</p>
        {interest.isSuccess ? (
          <p role="status" className="text-sm text-success">
            Terima kasih, minat Anda tercatat.
          </p>
        ) : (
          <form onSubmit={submit} className="space-y-3">
            <Field label="Apa yang Anda butuhkan dari menu ini? (opsional)">
              <textarea rows={3} maxLength={500} value={note} onChange={(e) => setNote(e.target.value)} className={inputClass} />
            </Field>
            <ErrorText error={interest.error} />
            <button className={buttonClass} disabled={interest.isPending}>
              Beri tahu saya saat tersedia
            </button>
          </form>
        )}
      </Card>
    </div>
  )
}
