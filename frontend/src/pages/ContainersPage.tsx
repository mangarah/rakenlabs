import { useQuery } from '@tanstack/react-query'
import { Link } from 'react-router'
import { api } from '../api/client'
import type { Container, Wallet } from '../api/types'
import { ContainerActions, StatusBadge } from '../components/containers'
import { buttonClass, Card, Empty, ErrorText, Loading, Table } from '../components/ui'
import { formatMoney } from '../format'

export function ContainersPage() {
  const containers = useQuery({
    queryKey: ['containers'],
    queryFn: () => api<Container[]>('/containers'),
    refetchInterval: 5000,
  })

  const wallet = useQuery({ queryKey: ['wallet'], queryFn: () => api<Wallet>('/wallet') })
  const burn = containers.data?.filter((c) => c.status === 'running').reduce((sum, c) => sum + c.hourly_cost, 0) ?? 0
  const hoursLeft = wallet.data && burn > 0 ? Math.floor(wallet.data.balance / burn) : null

  return (
    <div className="space-y-4">
      <div className="flex items-center justify-between">
        <h1 className="text-xl font-bold">Pod</h1>
        <Link to="/pod/new" className={buttonClass}>
          Deploy baru
        </Link>
      </div>
      {hoursLeft !== null && (
        <p role={hoursLeft < 6 ? 'alert' : undefined} className={`rounded-md px-3 py-2 text-sm ${hoursLeft < 6 ? 'bg-red-50 text-red-700' : 'bg-slate-100'}`}>
          Saldo cukup untuk sekitar {hoursLeft} jam. Pod dihentikan otomatis saat saldo habis.
          {hoursLeft < 6 && ' Segera topup.'}
        </p>
      )}
      <Card>
        {containers.isPending && <Loading />}
        <ErrorText error={containers.error} />
        {containers.data?.length === 0 && <Empty>Belum ada pod.</Empty>}
        {!!containers.data?.length && (
          <Table head={['Nama', 'Status', 'Resource', 'Biaya/jam', 'Aksi']}>
            {containers.data.map((c) => (
              <tr key={c.id}>
                <td>
                  <Link className="font-medium text-accent underline" to={`/pod/${encodeURIComponent(c.id)}`}>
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
