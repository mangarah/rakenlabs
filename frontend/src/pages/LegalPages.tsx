import { useState, type FormEvent, type ReactNode } from 'react'
import { Link } from 'react-router'
import { api } from '../api/client'
import { getSession } from '../api/session'
import { FooterLinks } from '../components/FooterLinks'
import { buttonClass, ErrorText, Field, inputClass } from '../components/ui'

const UPDATED = '15 Desember 2026'

function LegalShell({ title, subtitle, children }: { title: string; subtitle?: string; children: ReactNode }) {
  return (
    <div className="min-h-screen bg-slate-50">
      <header className="border-b border-slate-200 bg-surface">
        <div className="mx-auto flex max-w-3xl items-center justify-between gap-4 px-4 py-4">
          <Link to="/dashboard" className="flex items-center gap-2 text-lg font-bold tracking-tight">
            <span aria-hidden className="grid size-7 place-items-center rounded-lg bg-primary text-sm text-on-primary">
              R
            </span>
            Rakenlabs
          </Link>
          <Link to="/dashboard" className="text-sm text-slate-500 hover:text-accent hover:underline">
            Kembali ke dashboard
          </Link>
        </div>
      </header>
      <main className="mx-auto max-w-3xl px-4 py-10">
        <h1 className="text-3xl font-bold tracking-tight">{title}</h1>
        {subtitle ? <p className="mt-2 text-slate-500">{subtitle}</p> : null}
        <div className="mt-6 space-y-4">{children}</div>
        <FooterLinks className="mt-12 border-t border-slate-200 pt-4" />
      </main>
    </div>
  )
}

function Section({ title, children }: { title: string; children: ReactNode }) {
  return (
    <section className="rounded-2xl bg-surface p-6">
      <h2 className="mb-2 text-lg font-semibold">{title}</h2>
      <div className="space-y-2 text-sm leading-relaxed text-slate-600">{children}</div>
    </section>
  )
}

const FAQ_ITEMS: { q: string; a: string }[] = [
  {
    q: 'Apa itu Rakenlabs?',
    a: 'Rakenlabs adalah platform cloud ringan untuk menjalankan container (Pod) dan memakai model AI lewat satu API key. Anda mengisi saldo prabayar, lalu saldo dipotong sesuai pemakaian.',
  },
  {
    q: 'Bagaimana cara memulai?',
    a: 'Daftar akun, isi saldo lewat halaman Topup, lalu buat API key di menu AI → API Keys atau deploy Pod dari menu Pod. Panduan singkat pemakaian API ada di halaman AI → Quick Start.',
  },
  {
    q: 'Bagaimana saldo dihitung?',
    a: 'Saldo adalah jumlah seluruh catatan ledger (topup, pemakaian AI, biaya Pod, refund). Setiap perubahan saldo selalu ditulis sebagai baris ledger baru dan tidak pernah menimpa saldo lama.',
  },
  {
    q: 'Bagaimana penagihan Pod?',
    a: 'Biaya Pod dihitung per jam dari jumlah vCPU dan memori yang Anda pilih. Saldo didebit berkala dari ledger. Jika saldo tidak cukup untuk biaya minimal satu jam ke depan, Pod dihentikan otomatis.',
  },
  {
    q: 'Bagaimana biaya pemakaian AI?',
    a: 'Setiap model punya harga per 1 juta token masukan dan keluaran. Biaya dihitung dari jumlah token yang dipakai, dipotong dari saldo, dan tercatat di halaman Usage.',
  },
  {
    q: 'Apakah API key aman?',
    a: 'Key asli hanya ditampilkan sekali saat dibuat; server menyimpan hash-nya saja. Anda bisa memberi batas anggaran per key, mengganti nama, atau mencabutnya kapan saja.',
  },
  {
    q: 'Apakah bisa dipakai dengan OpenAI SDK?',
    a: 'Bisa. Rakenlabs menyediakan endpoint kompatibel OpenAI (chat completions dan daftar model) dengan base URL yang tertera di halaman Quick Start. Gunakan API key Rakenlabs sebagai Bearer token.',
  },
  {
    q: 'Saldo saya tidak bertambah setelah topup, apa yang harus dilakukan?',
    a: 'Pembayaran dikonfirmasi lewat webhook gateway, bukan dari halaman redirect. Jika saldo belum masuk setelah beberapa menit, kirim nomor pembayaran/ID transaksi lewat halaman Kontak.',
  },
  {
    q: 'Bagaimana cara mengajukan refund?',
    a: 'Lihat halaman Kebijakan Refund. Ringkasnya: saldo yang belum terpakai dapat diajukan refund melalui halaman Kontak dengan menyertakan email akun dan bukti pembayaran.',
  },
]

export function FaqPage() {
  return (
    <LegalShell title="Pertanyaan yang Sering Diajukan" subtitle={`Terakhir diperbarui ${UPDATED}`}>
      {FAQ_ITEMS.map((item) => (
        <details key={item.q} className="group rounded-2xl bg-surface p-5">
          <summary className="cursor-pointer list-none text-sm font-semibold marker:hidden">
            {item.q}
          </summary>
          <p className="mt-2 text-sm leading-relaxed text-slate-600">{item.a}</p>
        </details>
      ))}
    </LegalShell>
  )
}

export function RefundPage() {
  return (
    <LegalShell title="Kebijakan Refund" subtitle={`Terakhir diperbarui ${UPDATED}`}>
      <Section title="1. Saldo prabayar">
        <p>
          Saldo Rakenlabs bersifat prabayar dan tidak dapat diuangkan secara tunai atau dipindahtangankan ke akun lain.
          Saldo hanya dapat dikembalikan melalui mekanisme refund sesuai ketentuan di halaman ini.
        </p>
      </Section>
      <Section title="2. Topup yang belum terpakai">
        <p>
          Pengajuan refund untuk topup yang belum terpakai dapat dilakukan paling lambat 7 hari kalender setelah
          pembayaran berhasil. Refund diberikan sebesar nilai topup dikurangi biaya layanan payment gateway yang sudah
          tidak dapat dikembalikan oleh gateway tersebut.
        </p>
      </Section>
      <Section title="3. Pemakaian yang sudah berjalan">
        <p>
          Biaya pemakaian AI dan biaya Pod yang sudah tercatat di ledger tidak dapat direfund. Pod yang dihentikan lebih
          awal tetap ditagihkan untuk periode billing yang sudah berjalan.
        </p>
      </Section>
      <Section title="4. Gangguan atau kesalahan sistem">
        <p>
          Jika saldo terpotong tetapi layanan tidak diberikan (misalnya permintaan AI gagal, atau Pod gagal dijalankan),
          laporkan dalam 3×24 jam. Setelah diverifikasi, saldo dikembalikan ke wallet sebagai entri ledger bertipe
          refund.
        </p>
      </Section>
      <Section title="5. Pembayaran gagal atau kedaluwarsa">
        <p>
          Pembayaran yang gagal atau kedaluwarsa tidak menambah dan tidak mengurangi saldo. Jika terjadi pemotongan ganda
          pada satu pembayaran, kelebihan saldo akan dikembalikan otomatis setelah verifikasi.
        </p>
      </Section>
      <Section title="6. Cara mengajukan">
        <p>
          Kirim pengajuan melalui halaman <Link className="text-accent hover:underline" to="/kontak">Kontak</Link>{' '}
          dengan subjek refund, menyertakan email akun, ID pembayaran, nominal, dan alasan. Tim kami akan membalas
          dalam 1–2 hari kerja.
        </p>
      </Section>
      <Section title="7. Waktu proses">
        <p>
          Refund yang disetujui diproses dalam 7–14 hari kerja ke metode pembayaran atau rekening yang disepakati.
          Waktu aktual dapat berbeda tergantung bank atau penyedia pembayaran.
        </p>
      </Section>
    </LegalShell>
  )
}

export function TermsPage() {
  return (
    <LegalShell title="Syarat & Ketentuan" subtitle={`Terakhir diperbarui ${UPDATED}`}>
      <Section title="1. Penerimaan ketentuan">
        <p>
          Dengan membuat akun atau memakai layanan Rakenlabs, Anda dianggap telah membaca dan menyetujui syarat dan
          ketentuan ini beserta Kebijakan Refund.
        </p>
      </Section>
      <Section title="2. Akun">
        <p>
          Anda wajib memberikan data yang benar dan menjaga kerahasiaan kredensial akun, termasuk API key. Aktivitas
          yang dilakukan dengan akun atau API key Anda menjadi tanggung jawab pemilik akun.
        </p>
      </Section>
      <Section title="3. Saldo dan pembayaran">
        <p>
          Layanan menggunakan saldo prabayar. Harga model AI dan Pod dapat berubah dan selalu ditampilkan sebelum
          digunakan. Topup diproses melalui payment gateway; saldo bertambah hanya setelah konfirmasi pembayaran
          diterima.
        </p>
      </Section>
      <Section title="4. Penggunaan yang dilarang">
        <p>Pengguna dilarang memakai layanan untuk:</p>
        <ul className="list-disc space-y-1 pl-5">
          <li>pertambangan kripto, spam, phishing, malware, atau serangan terhadap sistem lain;</li>
          <li>melanggar hukum yang berlaku di Indonesia atau hak pihak ketiga;</li>
          <li>mencoba mengakses akun, data, atau jaringan internal tanpa izin;</li>
          <li>menyalahgunakan kuota, celah harga, atau mekanisme pembayaran.</li>
        </ul>
      </Section>
      <Section title="5. Konten pengguna">
        <p>
          Anda bertanggung jawab atas image, kode, konfigurasi, dan prompt yang dijalankan melalui layanan. Kami dapat
          menangguhkan layanan yang melanggar ketentuan atau menimbulkan risiko keamanan.
        </p>
      </Section>
      <Section title="6. Ketersediaan layanan">
        <p>
          Kami berupaya menjaga layanan tetap tersedia, namun tidak menjamin layanan bebas gangguan sepenuhnya.
          Pemeliharaan terjadwal akan diinformasikan bila memungkinkan.
        </p>
      </Section>
      <Section title="7. Penangguhan dan penghapusan">
        <p>
          Pelanggaran ketentuan dapat menyebabkan penangguhan atau penghapusan Pod, API key, atau akun. Sisa saldo
          ditangani sesuai Kebijakan Refund.
        </p>
      </Section>
      <Section title="8. Batasan tanggung jawab">
        <p>
          Layanan disediakan sebagaimana adanya. Kami tidak bertanggung jawab atas kerugian tidak langsung, kehilangan
          keuntungan, atau kehilangan data akibat pemakaian layanan.
        </p>
      </Section>
      <Section title="9. Perubahan ketentuan">
        <p>
          Ketentuan dapat diperbarui sewaktu-waktu. Perubahan berlaku setelah dipublikasikan di halaman ini dengan
          tanggal pembaruan yang baru.
        </p>
      </Section>
      <Section title="10. Hukum yang berlaku">
        <p>Ketentuan ini tunduk pada hukum Republik Indonesia.</p>
      </Section>
    </LegalShell>
  )
}

export function ContactPage() {
  const session = typeof window !== 'undefined' ? getSession() : null
  const [form, setForm] = useState({
    name: session?.user.name ?? '',
    email: session?.user.email ?? '',
    message: '',
  })
  const [sending, setSending] = useState(false)
  const [sent, setSent] = useState(false)
  const [error, setError] = useState<Error | null>(null)

  const submit = async (e: FormEvent<HTMLFormElement>) => {
    e.preventDefault()
    setSending(true)
    setError(null)
    setSent(false)
    try {
      await api('/contact', { method: 'POST', body: form })
      setSent(true)
      setForm((f) => ({ ...f, message: '' }))
    } catch (err) {
      setError(err instanceof Error ? err : new Error('Gagal mengirim pesan'))
    } finally {
      setSending(false)
    }
  }

  return (
    <LegalShell title="Kontak" subtitle="Ada pertanyaan, kendala, atau pengajuan refund? Kirim pesan ke tim Rakenlabs.">
      <section className="rounded-2xl bg-surface p-6">
        <p className="mb-4 text-sm leading-relaxed text-slate-600">
          Kami membalas ke alamat email Anda dalam 1–2 hari kerja. Untuk pengajuan refund, sertakan ID pembayaran dan
          nominal topup. Untuk masalah API, sertakan ID permintaan dari halaman Usage.
        </p>
        <form onSubmit={submit} className="space-y-3">
          <Field label="Nama (opsional)">
            <input
              name="name"
              autoComplete="name"
              value={form.name}
              onChange={(e) => setForm({ ...form, name: e.target.value })}
              className={inputClass}
            />
          </Field>
          <Field label="Email">
            <input
              name="email"
              type="email"
              required
              autoComplete="email"
              value={form.email}
              onChange={(e) => setForm({ ...form, email: e.target.value })}
              className={inputClass}
            />
          </Field>
          <Field label="Pesan">
            <textarea
              name="message"
              required
              minLength={10}
              maxLength={2000}
              rows={6}
              value={form.message}
              onChange={(e) => setForm({ ...form, message: e.target.value })}
              className={inputClass}
            />
          </Field>
          {sent && (
            <p role="status" className="rounded-xl bg-emerald-50 px-3 py-2 text-sm text-emerald-700">
              Pesan terkirim. Terima kasih, kami akan membalas lewat email.
            </p>
          )}
          <ErrorText error={error} />
          <button className={buttonClass} disabled={sending}>
            {sending ? 'Mengirim...' : 'Kirim pesan'}
          </button>
        </form>
      </section>
    </LegalShell>
  )
}
