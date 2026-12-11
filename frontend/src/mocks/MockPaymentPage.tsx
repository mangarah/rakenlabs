import { useMutation } from '@tanstack/react-query'
import { useParams } from 'react-router'
import { api } from '../api/client'
import { buttonClass, Card, ErrorText, secondaryClass } from '../components/ui'
import { formatMoney } from '../format'
import { load } from './db'

export default function MockPaymentPage() {
  const { paymentId } = useParams()
  const payment = load().payments.find((p) => p.id === paymentId)
  const pay = useMutation({
    mutationFn: (status: 'paid' | 'failed') =>
      api('/webhooks/payment/mock', { method: 'POST', body: { payment_id: paymentId, status } }),
    onSuccess: () => window.location.assign('/dashboard'),
  })

  return (
    <main className="mx-auto mt-16 max-w-sm px-4">
      <Card title="Sandbox pembayaran (mock)">
        {payment?.status === 'pending' ? (
          <div className="space-y-3">
            <p className="text-3xl font-bold">{formatMoney(payment.amount)}</p>
            <p className="text-sm text-slate-500">Simulasi QRIS/VA. Tidak ada uang yang berpindah.</p>
            <ErrorText error={pay.error} />
            <div className="flex gap-2">
              <button className={buttonClass} disabled={pay.isPending} onClick={() => pay.mutate('paid')}>
                Simulasikan berhasil
              </button>
              <button className={secondaryClass} disabled={pay.isPending} onClick={() => pay.mutate('failed')}>
                Batalkan
              </button>
            </div>
          </div>
        ) : (
          <p className="text-sm">
            Transaksi tidak ditemukan atau sudah selesai.{' '}
            <a className="text-indigo-700 underline" href="/dashboard">
              Kembali
            </a>
          </p>
        )}
      </Card>
    </main>
  )
}
