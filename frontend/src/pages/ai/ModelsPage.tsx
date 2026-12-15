import { useQuery } from '@tanstack/react-query'
import { useState } from 'react'
import { api } from '../../api/client'
import type { AiProduct } from '../../api/types'
import { Card, Empty, ErrorText, Field, inputClass, Loading, Table } from '../../components/ui'
import { formatMoney } from '../../format'

export function ModelsPage() {
  const [q, setQ] = useState('')
  const products = useQuery({ queryKey: ['ai', 'products'], queryFn: () => api<AiProduct[]>('/ai/products') })
  const rows = products.data?.filter((p) => `${p.name} ${p.provider}`.toLowerCase().includes(q.trim().toLowerCase()))

  return (
    <Card>
      <Field label="Cari model">
        <input type="search" value={q} onChange={(e) => setQ(e.target.value)} className={`${inputClass} max-w-xs`} />
      </Field>
      <div className="mt-4">
        {products.isPending && <Loading />}
        <ErrorText error={products.error} />
        {rows?.length === 0 && <Empty>Tidak ada model yang cocok.</Empty>}
        {!!rows?.length && (
          <Table head={['Model', 'ID untuk API', 'Input / 1 juta token', 'Output / 1 juta token']}>
            {rows.map((p) => (
              <tr key={p.id}>
                <td>{p.name}</td>
                <td>
                  <code>{p.provider}</code>
                </td>
                {p.unit === 'per_1k_token' ? (
                  <>
                    <td>{formatMoney(p.input_price_per_million)}</td>
                    <td>{formatMoney(p.output_price_per_million)}</td>
                  </>
                ) : (
                  <td colSpan={2}>{formatMoney(p.price_per_unit)} / gambar</td>
                )}
              </tr>
            ))}
          </Table>
        )}
      </div>
    </Card>
  )
}
