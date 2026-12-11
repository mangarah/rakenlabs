import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { useState, type FormEvent } from 'react'
import { api } from '../api/client'
import type { AiCompletion, AiProduct, AiUsage } from '../api/types'
import { buttonClass, Card, Empty, ErrorText, Field, inputClass, Loading, Table } from '../components/ui'
import { formatDate, formatMoney } from '../format'

const UNIT = { per_1k_token: '1k token', per_image: 'gambar' } // satuan harga
// units_used: jumlah token atau jumlah gambar, bukan kelipatan satuan harga.
const used = (units: number, unit?: AiProduct['unit']) =>
  `${units.toLocaleString('id-ID')} ${unit === 'per_image' ? 'gambar' : 'token'}`

function TryProduct({ product }: { product: AiProduct }) {
  const queryClient = useQueryClient()
  const [prompt, setPrompt] = useState('')
  const complete = useMutation({
    mutationFn: (text: string) =>
      api<AiCompletion>(`/ai/${encodeURIComponent(product.id)}/complete`, { method: 'POST', body: { prompt: text } }),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['ai', 'usage'] })
      queryClient.invalidateQueries({ queryKey: ['wallet'] })
    },
  })
  const submit = (e: FormEvent) => {
    e.preventDefault()
    complete.mutate(prompt)
  }

  return (
    <Card title={`Coba ${product.name}`}>
      <form onSubmit={submit} className="space-y-3">
        <Field label="Prompt">
          <textarea required rows={4} maxLength={4000} value={prompt} onChange={(e) => setPrompt(e.target.value)} className={inputClass} />
        </Field>
        <ErrorText error={complete.error} />
        <button className={buttonClass} disabled={complete.isPending}>
          {complete.isPending ? 'Memproses…' : 'Kirim (saldo terpotong)'}
        </button>
      </form>
      <div aria-live="polite">
        {complete.data && (
          <div className="mt-4 space-y-2 border-t border-slate-100 pt-4">
            {product.unit === 'per_image' ? (
              <img src={complete.data.output} alt={`Hasil: ${complete.variables}`} className="max-w-full rounded-md" />
            ) : (
              <p className="text-sm whitespace-pre-wrap">{complete.data.output}</p>
            )}
            <p className="text-xs text-slate-500">
              {used(complete.data.units_used, product.unit)} · {formatMoney(complete.data.cost)}
            </p>
          </div>
        )}
      </div>
    </Card>
  )
}

export function AiPage() {
  const [selectedId, setSelectedId] = useState<string>()
  const products = useQuery({ queryKey: ['ai', 'products'], queryFn: () => api<AiProduct[]>('/ai/products') })
  const usage = useQuery({ queryKey: ['ai', 'usage'], queryFn: () => api<AiUsage[]>('/ai/usage') })
  const active = products.data?.filter((p) => p.is_active)
  const selected = active?.find((p) => p.id === selectedId)
  const productName = (id: string) => products.data?.find((p) => p.id === id)?.name ?? id

  return (
    <div className="space-y-4">
      <h1 className="text-xl font-bold">Marketplace AI</h1>
      {products.isPending && <Loading />}
      <ErrorText error={products.error} />
      {active?.length === 0 && <Empty>Belum ada produk AI.</Empty>}
      <ul className="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
        {active?.map((p) => (
          <li key={p.id}>
            <button
              aria-pressed={p.id === selectedId}
              onClick={() => setSelectedId(p.id)}
              className="h-full w-full rounded-lg border border-slate-200 bg-white p-4 text-left hover:border-indigo-400 aria-pressed:border-indigo-600 aria-pressed:ring-1 aria-pressed:ring-indigo-600"
            >
              <span className="block font-semibold">{p.name}</span>
              <span className="block text-xs text-slate-500">{p.provider}</span>
              <span className="mt-2 block text-sm">
                {formatMoney(p.price_per_unit)} / {UNIT[p.unit]}
              </span>
            </button>
          </li>
        ))}
      </ul>
      {/* key: reset prompt & hasil saat ganti produk */}
      {selected && <TryProduct key={selected.id} product={selected} />}
      <Card title="Riwayat pemakaian">
        {usage.isPending && <Loading />}
        <ErrorText error={usage.error} />
        {usage.data?.length === 0 && <Empty>Belum ada pemakaian.</Empty>}
        {!!usage.data?.length && (
          <Table head={['Waktu', 'Produk', 'Unit', 'Biaya']}>
            {usage.data.map((u) => (
              <tr key={u.id}>
                <td>{formatDate(u.created_at)}</td>
                <td>{productName(u.ai_product_id)}</td>
                <td>{used(u.units_used, products.data?.find((p) => p.id === u.ai_product_id)?.unit)}</td>
                <td>{formatMoney(u.cost)}</td>
              </tr>
            ))}
          </Table>
        )}
      </Card>
    </div>
  )
}
