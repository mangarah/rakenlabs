// Peta menu PRD "Peta menu dan prioritas".
export type NavItem = { to: string; label: string; desc: string }

export const GROUPS: { title: string; items: NavItem[] }[] = [
  {
    title: 'Belajar',
    items: [
      { to: '/belajar', label: 'Belajar', desc: 'Panduan, tutorial, dan artikel singkat tentang produk Rakenlabs.' },
      { to: '/harga', label: 'Harga', desc: 'Daftar harga VPS, database, penyimpanan, dan layanan lain.' },
    ],
  },
  {
    title: 'Layanan',
    items: [
      { to: '/obrolan', label: 'Obrolan', desc: 'Chat dengan model AI di web, lengkap dengan riwayat percakapan.' },
      { to: '/ai', label: 'AI', desc: 'Quick Start, chat, usage, model, dan API key.' },
      { to: '/aplikasi', label: 'Aplikasi', desc: 'Katalog aplikasi siap pasang dengan satu klik.' },
      { to: '/layanan-api', label: 'Layanan API', desc: 'Katalog API pihak ketiga, mulai dari lokasi dan peta.' },
      { to: '/pembayaran', label: 'Pembayaran Terkelola', desc: 'Terima pembayaran lewat gateway milik platform, dengan mode sandbox.' },
      { to: '/keamanan', label: 'Penasihat Keamanan', desc: 'Pemindaian dan saran keamanan sederhana untuk sumber daya Anda.' },
      { to: '/tagihan-cloud', label: 'Tagihan Cloud', desc: 'Isi saldo akun penyedia cloud lewat platform.' },
    ],
  },
  {
    title: 'Infrastruktur',
    items: [
      { to: '/pod', label: 'Pod', desc: 'Deploy dan kelola container.' },
      { to: '/vps', label: 'VPS', desc: 'Sewa server virtual dengan tagihan bulanan dari saldo.' },
      { to: '/vps-nat', label: 'VPS NAT', desc: 'Server virtual kecil berbagi IP, lebih murah.' },
      { to: '/database', label: 'Database', desc: 'Postgres dan Redis terkelola.' },
      { to: '/penyimpanan', label: 'Penyimpanan', desc: 'Bucket kompatibel S3.' },
      { to: '/domain', label: 'Domain', desc: 'Cari, sambungkan, dan kelola DNS.' },
    ],
  },
]
