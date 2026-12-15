// Harga di opsi = angka contoh untuk demo; ganti sebelum produksi.
// Konfigurasi halaman sumber daya generik. Endpoint = usulan baru di backend (lihat CHANGELOG.md):
// GET /svc/<kind> → [{id, status, created_at, ...field}], POST /svc/<kind>, DELETE /svc/<kind>/:id.
export type ResourceField = { name: string; label: string; options?: string[]; placeholder?: string; pattern?: string; title?: string }
export type ResourceConfig = {
  kind: string
  title: string
  intro: string
  create: string
  empty: string
  remove: string
  fields: ResourceField[]
}

export const RESOURCES: ResourceConfig[] = [
  {
    kind: 'vps',
    title: 'VPS',
    intro: 'Sewa server virtual dengan tagihan bulanan dari saldo.',
    create: 'Sewa VPS',
    empty: 'Belum ada VPS.',
    remove: 'Hapus',
    fields: [
      { name: 'name', label: 'Nama', placeholder: 'server-saya', pattern: '[a-z0-9][a-z0-9\\-]{1,29}[a-z0-9]', title: '3-31 karakter: huruf kecil, angka, tanda -' },
      {
        name: 'plan',
        label: 'Paket',
        options: [
          '2 vCPU · 2 GB RAM · 40 GB · Rp 36.000/bln',
          '2 vCPU · 2 GB RAM · 50 GB · Rp 45.000/bln',
          '2 vCPU · 4 GB RAM · 60 GB · Rp 54.000/bln',
          '2 vCPU · 4 GB RAM · 70 GB · Rp 75.000/bln',
          '2 vCPU · 8 GB RAM · 80 GB · Rp 90.000/bln',
          '2 vCPU · 8 GB RAM · 100 GB · Rp 111.000/bln',
          '4 vCPU · 8 GB RAM · 180 GB · Rp 336.000/bln',
          '4 vCPU · 16 GB RAM · 220 GB · Rp 513.000/bln',
          '8 vCPU · 16 GB RAM · 300 GB · Rp 735.000/bln',
          '8 vCPU · 32 GB RAM · 380 GB · Rp 990.000/bln',
          '16 vCPU · 32 GB RAM · 450 GB · Rp 1.473.000/bln',
          '16 vCPU · 64 GB RAM · 540 GB · Rp 1.944.000/bln',
        ],
      },
      { name: 'os', label: 'Sistem operasi', options: ['Ubuntu 24.04', 'Debian 12', 'Ubuntu 22.04'] },
    ],
  },
  {
    kind: 'vps-nat',
    title: 'VPS NAT',
    intro: 'Server virtual KVM berbagi IP (NAT) yang lebih kecil dan murah. Tagihan bulanan dari saldo.',
    create: 'Sewa VPS NAT',
    empty: 'Belum ada VPS NAT.',
    remove: 'Hapus',
    fields: [
      { name: 'hostname', label: 'Hostname', placeholder: 'nat-saya', pattern: '[a-z0-9][a-z0-9\\-]{0,30}[a-z0-9]', title: 'Maksimal 32 karakter: huruf kecil, angka, tanda -' },
      {
        name: 'plan',
        label: 'Paket',
        options: [
          '1C1G · 1 vCPU · 1 GB · 10 GB · Rp 20.000/bln',
          '1C2G · 1 vCPU · 2 GB · 10 GB · Rp 25.000/bln',
          '2C2G · 2 vCPU · 2 GB · 10 GB · Rp 30.000/bln',
          '2C4G · 2 vCPU · 4 GB · 15 GB · Rp 50.000/bln',
          '2C8G · 2 vCPU · 8 GB · 20 GB · Rp 90.000/bln',
          '4C8G · 4 vCPU · 8 GB · 25 GB · Rp 120.000/bln',
        ],
      },
      { name: 'region', label: 'Wilayah', options: ['Jakarta', 'Eropa'] },
      { name: 'os', label: 'Sistem operasi', options: ['Ubuntu 24.04', 'Debian 12', 'Ubuntu 22.04'] },
    ],
  },
  {
    kind: 'database',
    title: 'Database',
    intro: 'Postgres dan Redis terkelola. String koneksi tersedia setelah status aktif.',
    create: 'Buat database',
    empty: 'Belum ada database.',
    remove: 'Hapus',
    fields: [
      { name: 'name', label: 'Nama', placeholder: 'db-saya', pattern: '[a-z0-9][a-z0-9\\-]{1,29}[a-z0-9]', title: '3-31 karakter: huruf kecil, angka, tanda -' },
      {
        name: 'engine',
        label: 'Mesin (shared, harga per GB per bulan)',
        options: [
          'PostgreSQL 16 · Rp 10.000/GB',
          'MySQL 8 · Rp 10.000/GB',
          'MariaDB 11 · Rp 10.000/GB',
          'PostgreSQL 16 + PostGIS · Rp 12.500/GB',
          'PostgreSQL 16 + pgvector · Rp 12.500/GB',
          'PostgreSQL 16 + PostGIS + pgvector · Rp 15.000/GB',
          'Redis 7 · harga menyusul',
        ],
      },
      { name: 'size', label: 'Ukuran (harga = GB x harga per GB)', options: ['1 GB', '5 GB', '10 GB', '20 GB'] },
    ],
  },
  {
    kind: 'penyimpanan',
    title: 'Penyimpanan',
    intro: 'Bucket kompatibel S3 untuk berkas dan aset aplikasi.',
    create: 'Buat bucket',
    empty: 'Belum ada bucket.',
    remove: 'Hapus',
    fields: [
      { name: 'name', label: 'Nama bucket', placeholder: 'aset-saya', pattern: '[a-z0-9][a-z0-9\\-]{1,29}[a-z0-9]', title: '3-31 karakter: huruf kecil, angka, tanda -' },
      { name: 'access', label: 'Akses', options: ['Privat', 'Publik (baca)'] },
      {
        name: 'size',
        label: 'Ukuran',
        options: [
          '10 GB · Rp 6.500/bln',
          '20 GB · Rp 13.000/bln',
          '50 GB · Rp 32.500/bln',
          '100 GB · Rp 65.000/bln',
          '200 GB · Rp 130.000/bln',
          '500 GB · Rp 325.000/bln',
          '1 TB · Rp 650.000/bln',
          '2 TB · Rp 1.300.000/bln',
        ],
      },
    ],
  },
  {
    kind: 'domain',
    title: 'Domain',
    intro: 'Sambungkan domain Anda ke Pod dan kelola DNS-nya. Harga pendaftaran (draf): .my.id Rp 3.500/tahun, .web.id Rp 4.500/tahun.',
    create: 'Tambah domain',
    empty: 'Belum ada domain.',
    remove: 'Lepas',
    fields: [
      { name: 'domain', label: 'Nama domain', placeholder: 'contoh.com', pattern: '([a-z0-9\\-]+\\.)+[a-z]{2,}', title: 'Contoh: contoh.com' },
      { name: 'target', label: 'Arahkan ke', placeholder: 'nama Pod, mis. web-saya' },
    ],
  },
  {
    kind: 'layanan-api',
    title: 'Layanan API',
    intro: 'Aktifkan API pihak ketiga dengan satu key Rakenlabs. Biaya dipotong dari saldo per pemakaian.',
    create: 'Aktifkan layanan',
    empty: 'Belum ada layanan aktif.',
    remove: 'Nonaktifkan',
    fields: [{ name: 'service', label: 'Layanan', options: ['Geocoding (alamat ke koordinat) · Rp 5/permintaan', 'Peta statis · Rp 10/permintaan', 'Rute dan jarak · Rp 15/permintaan', 'Pencarian tempat · harga menyusul', 'Detail tempat · harga menyusul'] }],
  },
  {
    kind: 'pembayaran',
    title: 'Pembayaran Terkelola',
    intro: 'Terima pembayaran dari pelanggan Anda lewat gateway milik platform. Mode sandbox untuk uji coba.',
    create: 'Buat merchant',
    empty: 'Belum ada merchant.',
    remove: 'Hapus',
    fields: [
      { name: 'name', label: 'Nama usaha', placeholder: 'Toko Saya' },
      { name: 'mode', label: 'Mode', options: ['Sandbox', 'Produksi'] },
      { name: 'callback_url', label: 'URL notifikasi (webhook)', placeholder: 'https://contoh.com/webhook' },
    ],
  },
  {
    kind: 'keamanan',
    title: 'Penasihat Keamanan',
    intro: 'Pindai Pod atau domain Anda dan dapatkan saran perbaikan sederhana.',
    create: 'Mulai pemindaian',
    empty: 'Belum ada pemindaian.',
    remove: 'Hapus',
    fields: [
      { name: 'target', label: 'Target', placeholder: 'nama Pod atau domain' },
      { name: 'scope', label: 'Cakupan', options: ['Header HTTP dan TLS', 'Port terbuka', 'Keduanya'] },
    ],
  },
  {
    kind: 'tagihan-cloud',
    title: 'Tagihan Cloud',
    intro: 'Isi saldo akun penyedia cloud Anda lewat saldo Rakenlabs.',
    create: 'Ajukan isi saldo',
    empty: 'Belum ada pengajuan.',
    remove: 'Batalkan',
    fields: [
      { name: 'provider', label: 'Penyedia', options: ['AWS', 'Google Cloud', 'Azure', 'DigitalOcean'] },
      { name: 'account', label: 'ID akun penyedia', placeholder: 'mis. 1234-5678-9012' },
      { name: 'amount', label: 'Nominal (Rp)', placeholder: '100000', pattern: '[0-9]{5,}', title: 'Angka, minimal 10000' },
    ],
  },
]
