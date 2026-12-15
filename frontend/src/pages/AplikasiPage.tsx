import { useMutation, useQueryClient } from '@tanstack/react-query'
import { useState, type FormEvent } from 'react'
import { useNavigate } from 'react-router'
import { api } from '../api/client'
import type { Container, NewContainer } from '../api/types'
import { buttonClass, Card, ErrorText, inputClass } from '../components/ui'

// Dibatasi image yang diizinkan backend (ALLOWED_IMAGES); katalog lebih luas butuh endpoint template.
const APPS: App[] = [
  { image: 'nginx:alpine', name: 'Situs statis', desc: 'Web server Nginx untuk HTML dan aset statis.' },
  { image: 'traefik/whoami', name: 'Whoami', desc: 'Layanan kecil yang menampilkan info permintaan; cocok untuk uji domain.' },
  { image: 'python:3.12-slim', name: 'Starter Python', desc: 'Lingkungan Python 3.12 siap dipakai.' },
  { image: 'node:20-alpine', name: 'Starter Node.js', desc: 'Lingkungan Node.js 20 siap dipakai.' },
  { image: 'n8nio/n8n:latest', name: 'n8n', desc: 'Otomasi alur kerja dengan editor visual. Berjalan di port 5678.', cpu: 0.5, mem: 512, port: 5678 },
]

type App = { image: string; name: string; desc: string; cpu?: number; mem?: number; port?: number }

function AppCard({ app }: { app: App }) {
  const navigate = useNavigate()
  const queryClient = useQueryClient()
  const [name, setName] = useState('')
  const install = useMutation({
    mutationFn: () => {
      const body: NewContainer & { port?: number } = { name, image: app.image, cpu_limit: app.cpu ?? 0.25, mem_limit_mb: app.mem ?? 256, port: app.port }
      return api<Container>('/containers', { method: 'POST', body })
    },
    onSuccess: (c) => {
      queryClient.invalidateQueries({ queryKey: ['containers'] })
      navigate(`/pod/${encodeURIComponent(c.id)}`)
    },
  })
  const submit = (e: FormEvent) => {
    e.preventDefault()
    install.mutate()
  }
  return (
    <Card title={app.name}>
      <p className="mb-1 text-sm text-slate-600">{app.desc}</p>
      <p className="mb-4 text-xs text-slate-500">
        {(app.cpu ?? 0.25).toString().replace('.', ',')} vCPU · {app.mem ?? 256} MB
      </p>
      <form onSubmit={submit} className="space-y-3">
        <input
          required
          aria-label={`Nama Pod untuk ${app.name}`}
          placeholder="nama-pod"
          pattern="[a-z0-9][a-z0-9\-]{1,29}[a-z0-9]"
          title="3-31 karakter: huruf kecil, angka, tanda -"
          value={name}
          onChange={(e) => setName(e.target.value)}
          className={inputClass}
        />
        <ErrorText error={install.error} />
        <button className={buttonClass} disabled={install.isPending}>
          Pasang
        </button>
      </form>
    </Card>
  )
}

export function AplikasiPage() {
  return (
    <div className="space-y-4">
      <div>
        <h1 className="text-xl font-bold">Aplikasi</h1>
        <p className="text-sm text-slate-600">Pasang aplikasi siap pakai sebagai Pod dengan satu klik (ukuran awal tertera di tiap kartu; bisa diubah di halaman Pod).</p>
      </div>
      <div className="grid gap-4 md:grid-cols-2">
        {APPS.map((a) => (
          <AppCard key={a.image} app={a} />
        ))}
      </div>
    </div>
  )
}
