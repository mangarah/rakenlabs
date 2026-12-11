import { useQuery } from '@tanstack/react-query'
import { Link, useNavigate, useParams } from 'react-router'
import { api } from '../api/client'
import type { Container } from '../api/types'
import { ContainerActions, StatusBadge } from '../components/containers'
import { LogViewer } from '../components/LogViewer'
import { Card, ErrorText, Loading } from '../components/ui'
import { formatDate, formatMoney } from '../format'

export function ContainerDetailPage() {
  const { id = '' } = useParams()
  const navigate = useNavigate()
  const container = useQuery({
    queryKey: ['containers', id],
    queryFn: () => api<Container>(`/containers/${encodeURIComponent(id)}`),
    refetchInterval: 5000,
  })
  const c = container.data

  return (
    <div className="space-y-4">
      <Link to="/containers" className="text-sm text-indigo-700 underline">
        ← Semua container
      </Link>
      {container.isPending && <Loading />}
      <ErrorText error={container.error} />
      {c && (
        <>
          <div className="flex flex-wrap items-center justify-between gap-3">
            <h1 className="flex items-center gap-2 text-xl font-bold">
              {c.name} <StatusBadge status={c.status} />
            </h1>
            <ContainerActions container={c} onDeleted={() => navigate('/containers')} />
          </div>
          <Card title="Detail">
            <dl className="grid grid-cols-[auto_1fr] gap-x-6 gap-y-1 text-sm">
              <dt className="text-slate-500">URL</dt>
              <dd>
                <a className="text-indigo-700 underline" href={`https://${c.subdomain}`} target="_blank" rel="noreferrer">
                  {c.subdomain}
                </a>
              </dd>
              <dt className="text-slate-500">Image</dt>
              <dd>{c.image}</dd>
              <dt className="text-slate-500">Resource</dt>
              <dd>
                {c.cpu_limit} vCPU · {c.mem_limit_mb} MB
              </dd>
              <dt className="text-slate-500">Biaya</dt>
              <dd>{formatMoney(c.hourly_cost)}/jam</dd>
              <dt className="text-slate-500">Mulai</dt>
              <dd>{c.started_at ? formatDate(c.started_at) : '-'}</dd>
            </dl>
          </Card>
          <Card title="Log realtime">
            <LogViewer key={c.id} containerId={c.id} running={c.status === 'running'} />
          </Card>
        </>
      )}
    </div>
  )
}
