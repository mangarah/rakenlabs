import { useQuery } from '@tanstack/react-query'
import { NavLink, Outlet } from 'react-router'
import { api } from '../../api/client'
import type { AiUsage, Wallet } from '../../api/types'
import { Card } from '../../components/ui'
import { formatMoney } from '../../format'

const TABS = [
  ['quick-start', 'Quick Start'],
  ['chat', 'Chat'],
  ['usage', 'Usage'],
  ['models', 'Model'],
  ['keys', 'API Keys'],
]

export function AiLayout() {
  const wallet = useQuery({ queryKey: ['wallet'], queryFn: () => api<Wallet>('/wallet') })
  const usage = useQuery({ queryKey: ['ai', 'usage'], queryFn: () => api<AiUsage[]>('/ai/usage') })
  const spent = usage.data?.reduce((sum, u) => sum + u.cost, 0)

  return (
    <div className="space-y-4">
      <h1 className="text-xl font-bold">AI</h1>
      <Card>
        <div className="flex flex-wrap gap-x-10 gap-y-2">
          <div>
            <p className="text-sm text-slate-500">Saldo AI</p>
            <p className="text-2xl font-bold">{wallet.data ? formatMoney(wallet.data.balance) : '…'}</p>
          </div>
          <div>
            <p className="text-sm text-slate-500">Total pemakaian</p>
            <p className="text-2xl font-bold">{spent === undefined ? '…' : formatMoney(spent)}</p>
          </div>
        </div>
      </Card>
      <nav aria-label="Bagian AI" className="flex flex-wrap gap-1 border-b border-slate-200">
        {TABS.map(([to, label]) => (
          <NavLink
            key={to}
            to={to}
            className={({ isActive }) =>
              `-mb-px border-b-2 px-3 py-2 text-sm font-medium ${isActive ? 'border-indigo-600 text-accent' : 'border-transparent hover:bg-slate-100'}`
            }
          >
            {label}
          </NavLink>
        ))}
      </nav>
      <Outlet />
    </div>
  )
}
