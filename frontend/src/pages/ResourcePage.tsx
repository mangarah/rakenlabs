import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { useState, type FormEvent } from 'react'
import { api } from '../api/client'
import { buttonClass, Card, Empty, ErrorText, Field, inputClass, Loading, secondaryClass, Table } from '../components/ui'
import { formatDate } from '../format'
import type { ResourceConfig } from './resources'

type Row = { id: string; status: string; created_at: string; [k: string]: string }

export function ResourcePage({ config }: { config: ResourceConfig }) {
  const queryClient = useQueryClient()
  const key = ['svc', config.kind]
  const initial = () => Object.fromEntries(config.fields.map((f) => [f.name, f.options?.[0] ?? '']))
  const [form, setForm] = useState<Record<string, string>>(initial)
  const list = useQuery({ queryKey: key, queryFn: () => api<Row[]>(`/svc/${config.kind}`) })
  const create = useMutation({
    mutationFn: () => api(`/svc/${config.kind}`, { method: 'POST', body: form }),
    onSuccess: () => {
      setForm(initial())
      queryClient.invalidateQueries({ queryKey: key })
    },
  })
  const remove = useMutation({
    mutationFn: (id: string) => api(`/svc/${config.kind}/${encodeURIComponent(id)}`, { method: 'DELETE' }),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: key }),
  })
  const submit = (e: FormEvent) => {
    e.preventDefault()
    create.mutate()
  }

  return (
    <div className="space-y-4">
      <div>
        <h1 className="text-xl font-bold">{config.title}</h1>
        <p className="text-sm text-slate-600">{config.intro}</p>
      </div>
      <div className="grid gap-4 lg:grid-cols-[1fr_20rem]">
        <Card title="Daftar">
          {list.isPending ? (
            <Loading />
          ) : list.error ? (
            <ErrorText error={list.error} />
          ) : list.data.length === 0 ? (
            <Empty>{config.empty}</Empty>
          ) : (
            <Table head={[...config.fields.map((f) => f.label), 'Status', 'Dibuat', '']}>
              {list.data.map((row) => (
                <tr key={row.id}>
                  {config.fields.map((f) => (
                    <td key={f.name}>{row[f.name]}</td>
                  ))}
                  <td>{row.status}</td>
                  <td>{formatDate(row.created_at)}</td>
                  <td>
                    <button className={secondaryClass} disabled={remove.isPending} onClick={() => remove.mutate(row.id)}>
                      {config.remove}
                    </button>
                  </td>
                </tr>
              ))}
            </Table>
          )}
          <ErrorText error={remove.error} />
        </Card>
        <Card title={config.create}>
          <form onSubmit={submit} className="space-y-3">
            {config.fields.map((f) => (
              <Field key={f.name} label={f.label}>
                {f.options ? (
                  <select value={form[f.name]} onChange={(e) => setForm({ ...form, [f.name]: e.target.value })} className={inputClass}>
                    {f.options.map((o) => (
                      <option key={o}>{o}</option>
                    ))}
                  </select>
                ) : (
                  <input
                    required
                    value={form[f.name]}
                    pattern={f.pattern}
                    title={f.title}
                    placeholder={f.placeholder}
                    onChange={(e) => setForm({ ...form, [f.name]: e.target.value })}
                    className={inputClass}
                  />
                )}
              </Field>
            ))}
            <ErrorText error={create.error} />
            <button className={buttonClass} disabled={create.isPending}>
              {config.create}
            </button>
          </form>
        </Card>
      </div>
    </div>
  )
}
