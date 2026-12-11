import { useMutation, useQuery } from '@tanstack/react-query'
import { useState, type FormEvent } from 'react'
import { Link } from 'react-router'
import { api } from '../api/client'
import type { Container, LedgerEntry, TopupResponse, Wallet } from '../api/types'
import { buttonClass, Card, Empty, ErrorText, Field, inputClass, Loading, secondaryClass, Table } from '../components/ui'
import { formatDate, formatMoney } from '../format'

const PRESETS = [20_000, 50_000, 100_000, 250_000]
const LEDGER_LABEL = { topup: 'Topup', container_billing: 'Biaya container', ai_usage: 'Pemakaian AI', refund: 'Refund' }

function TopupForm() {
  const [amount, setAmount] = useState('50000')
  const topup = useMutation({
    mutationFn: async () => {
      const res = await api<TopupResponse>('/wallet/topup', { method: 'POST', body: { amount: Number(amount) } })
      const url = new URL(res.redirect_url, window.location.href)
      // Tolak javascript: dan skema lain.
      if (url.protocol !== 'https:' && url.protocol !== 'http:') throw new Error('URL pembayaran tidak valid')
      window.location.assign(url)
    },
  })
  const submit = (e: FormEvent) => {
    e.preventDefault()
    topup.mutate()
  }

  return (
    <form onSubmit={submit} className="space-y-3">
      <div className="flex flex-wrap gap-2">
        {PRESETS.map((p) => (
          <button
            type="button"
            key={p}
            aria-pressed={amount === String(p)}
            onClick={() => setAmount(String(p))}
            className={`${secondaryClass} aria-pressed:border-indigo-600 aria-pressed:bg-indigo-50`}
          >
            {formatMoney(p)}
          </button>
        ))}
      </div>
      <Field label="Nominal (Rp, minimal 10.000)">
        <input
          type="number"
          required
          min={10000}
          step={1000}
          value={amount}
          onChange={(e) => setAmount(e.target.value)}
          className={inputClass}
        />
      </Field>
      <ErrorText error={topup.error} />
      <button className={buttonClass} disabled={topup.isPending}>
        Topup
      </button>
    </form>
  )
}

export function DashboardPage() {
  const wallet = useQuery({ queryKey: ['wallet'], queryFn: () => api<Wallet>('/wallet') })
  const ledger = useQuery({ queryKey: ['wallet', 'ledger'], queryFn: () => api<LedgerEntry[]>('/wallet/ledger') })
  const containers = useQuery({ queryKey: ['containers'], queryFn: () => api<Container[]>('/containers') })
  const running = containers.data?.filter((c) => c.status === 'running') ?? []

  return (
    <div className="space-y-4">
      <h1 className="text-xl font-bold">Dashboard</h1>
      <div className="grid gap-4 md:grid-cols-2">
        <Card title="Saldo wallet">
          <p className="text-3xl font-bold">{wallet.data ? formatMoney(wallet.data.balance) : '…'}</p>
          <ErrorText error={wallet.error} />
          <p className="mt-3 text-sm text-slate-500">
            {containers.data
              ? `${running.length} container berjalan · ${formatMoney(running.reduce((sum, c) => sum + c.hourly_cost, 0))}/jam`
              : '…'}
          </p>
          <ErrorText error={containers.error} />
          <Link to="/containers/new" className="mt-2 inline-block text-sm text-indigo-700 underline">
            Deploy container baru
          </Link>
        </Card>
        <Card title="Topup saldo">
          <TopupForm />
        </Card>
      </div>
      <Card title="Riwayat transaksi">
        {ledger.isPending && <Loading />}
        <ErrorText error={ledger.error} />
        {ledger.data?.length === 0 && <Empty>Belum ada transaksi.</Empty>}
        {!!ledger.data?.length && (
          <Table head={['Waktu', 'Jenis', 'Jumlah']}>
            {ledger.data.map((e) => (
              <tr key={e.id}>
                <td>{formatDate(e.created_at)}</td>
                <td>{LEDGER_LABEL[e.type] ?? e.type}</td>
                <td className={e.amount < 0 ? 'text-red-700' : 'text-green-700'}>
                  {e.amount > 0 && '+'}
                  {formatMoney(e.amount)}
                </td>
              </tr>
            ))}
          </Table>
        )}
      </Card>
    </div>
  )
}
