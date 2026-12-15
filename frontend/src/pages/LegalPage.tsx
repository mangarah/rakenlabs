import { Link } from 'react-router'
import { FooterLinks } from '../components/FooterLinks'

const EMAIL = import.meta.env.VITE_CONTACT_EMAIL as string | undefined

type Doc = { title: string; sections: [string, string][] }

// Draf awal: tinjau dan sesuaikan dengan kebijakan bisnis Anda sebelum dipakai sebagai dokumen resmi.
export const DOCS: Record<string, Doc> = {
  faq: {
    title: 'Pertanyaan umum',
    sections: [
      ['Apa itu Rakenlabs?', 'Platform untuk menjalankan aplikasi dalam container (Pod) dan memakai banyak model AI lewat satu API key, dengan saldo prabayar.'],
      ['Bagaimana cara membayar?', 'Isi saldo lewat menu Topup (minimal Rp 10.000). Biaya Pod dan AI dipotong dari saldo sesuai pemakaian.'],
      ['Bagaimana Pod ditagih?', 'Per jam berdasarkan vCPU dan RAM yang Anda pilih, selama Pod berjalan. Pod yang dihentikan tidak ditagih.'],
      ['Bagaimana AI ditagih?', 'Per jumlah token yang diproses. Harga tiap model tampil di AI → Model.'],
      ['Apa yang terjadi kalau saldo habis?', 'Permintaan baru ditolak dengan pesan saldo tidak cukup. Isi saldo untuk melanjutkan.'],
      ['Apakah API key saya aman?', 'Key hanya tampil sekali saat dibuat. Simpan baik-baik; kalau bocor, cabut dari AI → API Keys lalu buat yang baru.'],
    ],
  },
  refund: {
    title: 'Kebijakan refund',
    sections: [
      ['Saldo prabayar', 'Saldo adalah kredit layanan untuk dipakai di Rakenlabs dan tidak dapat ditarik tunai.'],
      ['Saldo yang belum terpakai', 'Anda dapat meminta pengembalian dana atas saldo yang belum terpakai dalam 7 hari setelah topup, lewat halaman Kontak.'],
      ['Pemakaian', 'Biaya Pod dan AI yang sudah berjalan tidak dapat dikembalikan.'],
      ['Pembayaran gagal atau ganda', 'Jika pembayaran terpotong tetapi saldo tidak bertambah, atau terpotong dua kali, hubungi kami dengan bukti pembayaran. Kami akan menambah saldo atau mengembalikan dana.'],
      ['Proses', 'Permintaan yang disetujui diproses dalam waktu wajar setelah verifikasi.'],
    ],
  },
  'syarat-ketentuan': {
    title: 'Syarat & ketentuan',
    sections: [
      ['Penggunaan', 'Dengan membuat akun, Anda setuju memakai layanan secara sah dan bertanggung jawab atas aktivitas di akun Anda.'],
      ['Larangan', 'Dilarang menjalankan konten ilegal, spam, penyerangan jaringan, penambangan kripto, atau hal lain yang merugikan pihak lain atau platform.'],
      ['Akun dan keamanan', 'Jaga kerahasiaan password dan API key. Kami tidak bertanggung jawab atas kerugian akibat kredensial yang bocor dari sisi Anda.'],
      ['Biaya', 'Layanan ditagih dari saldo prabayar sesuai harga yang tampil di aplikasi. Harga dapat berubah; perubahan berlaku untuk pemakaian berikutnya.'],
      ['Penghentian', 'Kami dapat menghentikan Pod atau akun yang melanggar ketentuan, atau bila saldo tidak mencukupi.'],
      ['Ketersediaan', 'Layanan diberikan apa adanya. Kami berusaha menjaga ketersediaan tetapi tidak menjamin bebas gangguan.'],
      ['Perubahan', 'Ketentuan dapat diperbarui; penggunaan setelah perubahan berarti Anda menyetujuinya.'],
    ],
  },
  kontak: {
    title: 'Kontak',
    sections: [
      ['Hubungi kami', EMAIL ? `Kirim email ke ${EMAIL}. Sertakan email akun Anda dan penjelasan singkat agar kami bisa membantu lebih cepat.` : 'Informasi kontak akan segera ditambahkan.'],
      ['Untuk refund atau pembayaran bermasalah', 'Sertakan bukti pembayaran, nominal, dan waktu transaksi.'],
    ],
  },
}

export function LegalPage({ slug }: { slug: keyof typeof DOCS }) {
  const doc = DOCS[slug]
  return (
    <div className="min-h-screen bg-slate-50">
      <main className="mx-auto max-w-2xl px-4 py-10">
        <Link to="/dashboard" className="text-sm text-accent underline">
          ← Kembali
        </Link>
        <h1 className="mt-4 mb-6 text-3xl font-bold">{doc.title}</h1>
        <div className="space-y-5 rounded-2xl bg-surface p-6">
          {doc.sections.map(([h, body]) => (
            <section key={h}>
              <h2 className="mb-1 font-semibold">{h}</h2>
              <p className="text-sm leading-6 text-slate-600">{body}</p>
            </section>
          ))}
          {slug === 'kontak' && EMAIL && (
            <a href={`mailto:${EMAIL}`} className="inline-block text-sm font-medium text-accent underline">
              Kirim email
            </a>
          )}
        </div>
        <FooterLinks className="mt-8" />
      </main>
    </div>
  )
}
