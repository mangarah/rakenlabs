import { Link, useParams } from 'react-router'
import { Card } from '../components/ui'

// Provider mock backend: status hanya berubah lewat webhook bertanda tangan, jadi tidak ada tombol "bayar" di sini.
export function PaymentMockPage() {
  const { paymentId } = useParams()
  return (
    <main className="mx-auto mt-16 max-w-md px-4">
      <Card title="Menunggu pembayaran (sandbox mock)">
        <div className="space-y-3 text-sm">
          <p>Belum ada uang yang berpindah. Saldo bertambah setelah server menerima konfirmasi pembayaran.</p>
          <p>
            ID transaksi: <code className="break-all">{paymentId}</code>
          </p>
          {import.meta.env.DEV && (
            <p>
              Simulasikan dari folder frontend:
              <code className="mt-1 block break-all rounded-md bg-slate-100 p-2">node scripts/pay-mock.mjs {paymentId}</code>
            </p>
          )}
          <Link className="text-indigo-700 underline" to="/dashboard">
            Kembali ke dashboard
          </Link>
        </div>
      </Card>
    </main>
  )
}
