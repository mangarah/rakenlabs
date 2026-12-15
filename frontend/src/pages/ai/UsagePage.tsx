import { useQuery } from '@tanstack/react-query'
import { useState } from 'react'
import { api } from '../../api/client'
import type { AiProduct, AiUsage } from '../../api/types'
import { Card, Empty, ErrorText, Field, inputClass, Loading, Table } from '../../components/ui'
import { formatMoney } from '../../format'

const dayOf = (d: Date) => d.toLocaleDateString('sv-SE') // YYYY-MM-DD, zona waktu lokal
const addDays = (d: Date, n: number) => new Date(d.getFullYear(), d.getMonth(), d.getDate() + n)

function DayChart({ days }: { days: { day: string; cost: number }[] }) {
  const max = Math.max(1, ...days.map((d) => d.cost))
  const w = 600 / days.length
  return (
    <svg viewBox="0 0 600 160" role="img" aria-label="Biaya per hari (tabel di bawah)" className="w-full">
      <text x="0" y="10" className="fill-slate-500 text-[10px]">{formatMoney(max)}</text>
      <line x1="0" x2="600" y1="130" y2="130" className="stroke-slate-300" />
      {days.map((d, i) => {
        const h = (d.cost / max) * 110
        return (
          <rect key={d.day} x={i * w + 1} y={130 - h} width={Math.max(w - 2, 1)} height={h} rx="2" className="fill-indigo-500">
            <title>{`${d.day}: ${formatMoney(d.cost)}`}</title>
          </rect>
        )
      })}
      <text x="0" y="150" className="fill-slate-500 text-[10px]">{days[0].day}</text>
      <text x="600" y="150" textAnchor="end" className="fill-slate-500 text-[10px]">{days[days.length - 1].day}</text>
    </svg>
  )
}

export function UsagePage() {
  const [from, setFrom] = useState(() => dayOf(addDays(new Date(), -29)))
  const [to, setTo] = useState(() => dayOf(new Date()))
  const usage = useQuery({ queryKey: ['ai', 'usage'], queryFn: () => api<AiUsage[]>('/ai/usage') })
  const products = useQuery({ queryKey: ['ai', 'products'], queryFn: () => api<AiProduct[]>('/ai/products') })

  const rows = usage.data?.filter((u) => {
    const day = dayOf(new Date(u.created_at))
    return day >= from && day <= to
  })
  const valid = from <= to
  // Maks. 92 hari supaya batang tetap terbaca.
  const days: { day: string; cost: number }[] = []
  if (valid) {
    const start = new Date(`${from}T00:00`)
    for (let i = 0; i < 92 && dayOf(addDays(start, i)) <= to; i++) days.push({ day: dayOf(addDays(start, i)), cost: 0 })
  }
  const byDay = new Map(days.map((d) => [d.day, d]))
  const byModel = new Map<string, { name: string; requests: number; units: number; cost: number }>()
  for (const u of rows ?? []) {
    const d = byDay.get(dayOf(new Date(u.created_at)))
    if (d) d.cost += u.cost
    const m = byModel.get(u.ai_product_id) ?? { name: products.data?.find((p) => p.id === u.ai_product_id)?.name ?? u.ai_product_id, requests: 0, units: 0, cost: 0 }
    m.requests++
    m.units += u.units_used
    m.cost += u.cost
    byModel.set(u.ai_product_id, m)
  }
  const total = rows?.reduce((sum, u) => sum + u.cost, 0) ?? 0

  return (
    <div className="space-y-4">
      <Card>
        <div className="flex flex-wrap items-end gap-4">
          <Field label="Dari">
            <input type="date" value={from} max={to} onChange={(e) => setFrom(e.target.value)} className={inputClass} />
          </Field>
          <Field label="Sampai">
            <input type="date" value={to} min={from} onChange={(e) => setTo(e.target.value)} className={inputClass} />
          </Field>
          <p className="text-sm">
            Total: <strong>{formatMoney(total)}</strong> · {rows?.length ?? 0} request
          </p>
        </div>
      </Card>
      {usage.isPending && <Loading />}
      <ErrorText error={usage.error} />
      {valid && days.length > 0 && !!rows && (
        <Card title="Biaya per hari">
          {rows.length === 0 ? <Empty>Tidak ada pemakaian pada rentang ini.</Empty> : <DayChart days={days} />}
          {!!rows.length && (
            <details className="mt-3 text-sm">
              <summary className="cursor-pointer">Tabel per hari</summary>
              <Table head={['Tanggal', 'Biaya']}>
                {days.filter((d) => d.cost > 0).map((d) => (
                  <tr key={d.day}>
                    <td>{d.day}</td>
                    <td>{formatMoney(d.cost)}</td>
                  </tr>
                ))}
              </Table>
            </details>
          )}
        </Card>
      )}
      {!valid && <ErrorText error={new Error('Tanggal “Dari” harus sebelum “Sampai”.')} />}
      {!!byModel.size && (
        <Card title="Per model">
          <Table head={['Model', 'Request', 'Token', 'Biaya']}>
            {[...byModel.values()].map((m) => (
              <tr key={m.name}>
                <td>{m.name}</td>
                <td>{m.requests}</td>
                <td>{m.units.toLocaleString('id-ID')}</td>
                <td>{formatMoney(m.cost)}</td>
              </tr>
            ))}
          </Table>
        </Card>
      )}
    </div>
  )
}
