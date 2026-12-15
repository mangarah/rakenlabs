import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { useState, type FormEvent } from 'react'
import { api } from '../../api/client'
import type { ApiKey, NewApiKey } from '../../api/types'
import { buttonClass, Card, CopyButton, Empty, ErrorText, Field, inputClass, Loading, secondaryClass, Table } from '../../components/ui'
import { formatDate } from '../../format'

export function ApiKeysPage() {
  const queryClient = useQueryClient()
  const [name, setName] = useState('')
  const [created, setCreated] = useState<NewApiKey | null>(null)
  const keys = useQuery({ queryKey: ['api-keys'], queryFn: () => api<ApiKey[]>('/api-keys') })
  const refresh = () => queryClient.invalidateQueries({ queryKey: ['api-keys'] })
  const create = useMutation({
    mutationFn: () => api<NewApiKey>('/api-keys', { method: 'POST', body: { name } }),
    onSuccess: (key) => {
      setCreated(key)
      setName('')
      refresh()
    },
  })
  const revoke = useMutation({ mutationFn: (id: string) => api(`/api-keys/${encodeURIComponent(id)}`, { method: 'DELETE' }), onSuccess: refresh })
  const submit = (e: FormEvent) => {
    e.preventDefault()
    create.mutate()
  }

  return (
    <div className="space-y-4">
      <Card title="Buat API key">
        <form onSubmit={submit} className="flex flex-wrap items-end gap-3">
          <Field label="Nama key">
            <input required maxLength={80} value={name} onChange={(e) => setName(e.target.value)} className={`${inputClass} w-64`} />
          </Field>
          <button className={buttonClass} disabled={create.isPending}>
            Buat key
          </button>
        </form>
        <div className="mt-3">
          <ErrorText error={create.error} />
        </div>
        {created && (
          <div role="status" className="mt-4 space-y-2 rounded-xl border border-amber-400 bg-amber-50 p-3 text-sm text-amber-950">
            <p className="font-medium">Salin key “{created.name}” sekarang. Key tidak akan ditampilkan lagi.</p>
            <div className="flex flex-wrap items-center gap-2">
              <code className="rounded bg-white px-2 py-1 break-all">{created.key}</code>
              <CopyButton text={created.key} />
              <button className={secondaryClass} onClick={() => setCreated(null)}>
                Tutup
              </button>
            </div>
          </div>
        )}
      </Card>
      <Card title="Key Anda">
        {keys.isPending && <Loading />}
        <ErrorText error={keys.error} />
        <ErrorText error={revoke.error} />
        {keys.data?.length === 0 && <Empty>Belum ada API key.</Empty>}
        {!!keys.data?.length && (
          <Table head={['Nama', 'Key', 'Dibuat', 'Terakhir dipakai', 'Status', '']}>
            {keys.data.map((k) => (
              <tr key={k.id}>
                <td>{k.name}</td>
                <td>
                  <code>{k.prefix}…</code>
                </td>
                <td>{formatDate(k.created_at)}</td>
                <td>{k.last_used_at ? formatDate(k.last_used_at) : '-'}</td>
                <td>{k.revoked_at ? 'Dicabut' : 'Aktif'}</td>
                <td>
                  {!k.revoked_at && (
                    <button
                      className={`${secondaryClass} text-danger`}
                      disabled={revoke.isPending}
                      onClick={() => window.confirm(`Cabut key "${k.name}"? Aplikasi yang memakainya akan berhenti bekerja.`) && revoke.mutate(k.id)}
                    >
                      Cabut
                    </button>
                  )}
                </td>
              </tr>
            ))}
          </Table>
        )}
      </Card>
    </div>
  )
}
