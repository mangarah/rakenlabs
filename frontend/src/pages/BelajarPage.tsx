import { Link } from 'react-router'
import { Card } from '../components/ui'

const GUIDES = [
  { title: 'Isi saldo', body: 'Buka Topup, pilih nominal (minimal Rp 10.000), lalu bayar. Saldo masuk otomatis setelah pembayaran terkonfirmasi.', to: '/topup', cta: 'Buka Topup' },
  { title: 'Deploy Pod pertama', body: 'Pilih image (nginx, Python, Node, atau whoami), atur CPU dan memori, lalu deploy. Biaya dihitung per jam dari saldo, dan log tampil langsung di halaman Pod.', to: '/pod/new', cta: 'Deploy Pod' },
  { title: 'Pakai AI lewat API', body: 'Buat API key, lalu arahkan aplikasi yang kompatibel dengan OpenAI (termasuk n8n) ke base URL di Quick Start. Key hanya tampil sekali, simpan baik-baik.', to: '/ai/quick-start', cta: 'Lihat Quick Start' },
  { title: 'Ngobrol dengan model AI', body: 'Pilih model, tulis pesan, dan riwayat percakapan tersimpan di akun Anda. Biaya dipotong dari saldo sesuai jumlah token.', to: '/obrolan', cta: 'Mulai Obrolan' },
]

export function BelajarPage() {
  return (
    <div className="space-y-4">
      <h1 className="text-xl font-bold">Belajar</h1>
      <div className="grid gap-4 md:grid-cols-2">
        {GUIDES.map((g) => (
          <Card key={g.title} title={g.title}>
            <p className="mb-4 text-sm text-slate-600">{g.body}</p>
            <Link to={g.to} className="text-sm font-medium text-accent underline">
              {g.cta}
            </Link>
          </Card>
        ))}
      </div>
    </div>
  )
}
