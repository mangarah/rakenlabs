import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { useState, type FormEvent } from 'react'
import { useNavigate } from 'react-router'
import { api } from '../api/client'
import type { Container, ContainerPricing, NewContainer } from '../api/types'
import { buttonClass, Card, ErrorText, Field, inputClass } from '../components/ui'
import { formatMoney } from '../format'

// Harus sama dengan ALLOWED_IMAGES backend; belum ada endpoint template (lihat CHANGELOG.md).
const TEMPLATES = [
  { image: 'node:20-alpine', label: 'Node.js 20' },
  { image: 'python:3.12-slim', label: 'Python 3.12 (Flask)' },
  { image: 'nginx:alpine', label: 'Static site (Nginx)' },
]
const CPU = [0.25, 0.5, 1, 2]
const MEMORY = [256, 512, 1024, 2048]

export function DeployPage() {
  const navigate = useNavigate()
  const queryClient = useQueryClient()
  const [form, setForm] = useState<NewContainer>({ name: '', image: TEMPLATES[0].image, cpu_limit: 0.5, mem_limit_mb: 512 })
  // Endpoint usulan; kalau belum ada, form tetap jalan tanpa estimasi.
  const pricing = useQuery({ queryKey: ['pricing'], queryFn: () => api<ContainerPricing>('/pricing/containers'), retry: false })
  const deploy = useMutation({
    mutationFn: () => api<Container>('/containers', { method: 'POST', body: form }),
    onSuccess: (created) => {
      queryClient.invalidateQueries({ queryKey: ['containers'] })
      navigate(`/containers/${encodeURIComponent(created.id)}`)
    },
  })
  const submit = (e: FormEvent) => {
    e.preventDefault()
    deploy.mutate()
  }
  const estimate = pricing.data && form.cpu_limit * pricing.data.cpu_hour + form.mem_limit_mb * pricing.data.mem_mb_hour

  return (
    <div className="max-w-lg space-y-4">
      <h1 className="text-xl font-bold">Deploy container baru</h1>
      <Card>
        <form onSubmit={submit} className="space-y-3">
          <Field label="Nama (jadi subdomain: huruf kecil, angka, tanda -)">
            <input
              required
              pattern="[a-z0-9][a-z0-9\-]{1,29}[a-z0-9]"
              title="3-31 karakter: huruf kecil, angka, atau tanda - (tidak di awal/akhir)"
              value={form.name}
              onChange={(e) => setForm({ ...form, name: e.target.value })}
              className={inputClass}
            />
          </Field>
          <Field label="Template">
            <select value={form.image} onChange={(e) => setForm({ ...form, image: e.target.value })} className={inputClass}>
              {TEMPLATES.map((t) => (
                <option key={t.image} value={t.image}>
                  {t.label}
                </option>
              ))}
            </select>
          </Field>
          <div className="grid grid-cols-2 gap-3">
            <Field label="vCPU">
              <select value={form.cpu_limit} onChange={(e) => setForm({ ...form, cpu_limit: Number(e.target.value) })} className={inputClass}>
                {CPU.map((v) => (
                  <option key={v} value={v}>
                    {v} vCPU
                  </option>
                ))}
              </select>
            </Field>
            <Field label="RAM">
              <select value={form.mem_limit_mb} onChange={(e) => setForm({ ...form, mem_limit_mb: Number(e.target.value) })} className={inputClass}>
                {MEMORY.map((v) => (
                  <option key={v} value={v}>
                    {v} MB
                  </option>
                ))}
              </select>
            </Field>
          </div>
          <p className="text-sm">
            Estimasi biaya: <strong>{estimate === undefined ? 'belum tersedia' : `${formatMoney(estimate)}/jam`}</strong>
          </p>
          <ErrorText error={deploy.error} />
          <button className={buttonClass} disabled={deploy.isPending}>
            {deploy.isPending ? 'Men-deploy…' : 'Deploy'}
          </button>
        </form>
      </Card>
    </div>
  )
}
