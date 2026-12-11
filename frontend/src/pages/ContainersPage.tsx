import { useQuery } from '@tanstack/react-query'
import { Link } from 'react-router'
import { api } from '../api/client'
import type { Container } from '../api/types'
import { ContainerActions, StatusBadge } from '../components/containers'
import { buttonClass, Card, Empty, ErrorText, Loading, Table } from '../components/ui'
import { formatMoney } from '../format'

export function ContainersPage() {
  const containers = useQuery({
    queryKey: ['containers'],
    queryFn: () => api<Container[]>('/containers'),
    refetchInterval: 5000,
  })

  return (
    <div className="space-y-4">
      <div className="flex items-center justify-between">
        <h1 className="text-xl font-bold">Container</h1>
        <Link to="/containers/new" className={buttonClass}>
          Deploy baru
        </Link>
      </div>
      <Card>
        {containers.isPending && <Loading />}
        <ErrorText error={containers.error} />
        {containers.data?.length === 0 && <Empty>Belum ada container.</Empty>}
        {!!containers.data?.length && (
          <Table head={['Nama', 'Status', 'Resource', 'Biaya/jam', 'Aksi']}>
            {containers.data.map((c) => (
              <tr key={c.id}>
                <td>
                  <Link className="font-medium text-indigo-700 underline" to={`/containers/${encodeURIComponent(c.id)}`}>
                    {c.name}
                  </Link>
                  <div className="text-xs text-slate-500">{c.image}</div>
                </td>
                <td>
                  <StatusBadge status={c.status} />
                </td>
                <td>
                  {c.cpu_limit} vCPU · {c.mem_limit_mb} MB
                </td>
                <td>{formatMoney(c.hourly_cost)}</td>
                <td>
                  <ContainerActions container={c} />
                </td>
              </tr>
            ))}
          </Table>
        )}
      </Card>
    </div>
  )
}
