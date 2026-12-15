// Peta menu PRD "Peta menu dan prioritas". soon = halaman "Segera hadir".
export type NavItem = { to: string; label: string; desc: string; soon?: boolean }

export const GROUPS: { title: string; items: NavItem[] }[] = [
  {
    title: 'Belajar',
    items: [{ to: '/belajar', label: 'Belajar', desc: 'Panduan, tutorial, dan artikel singkat tentang produk Rakenlabs.', soon: true }],
  },
  {
    title: 'Layanan',
    items: [
      { to: '/obrolan', label: 'Obrolan', desc: 'Chat dengan model AI di web, lengkap dengan riwayat percakapan.' },
      { to: '/ai', label: 'AI', desc: 'Quick Start, chat, usage, model, dan API key.' },
      { to: '/aplikasi', label: 'Aplikasi', desc: 'Katalog aplikasi siap pasang dengan satu klik.', soon: true },
      { to: '/layanan-api', label: 'Layanan API', desc: 'Katalog API pihak ketiga, mulai dari lokasi dan peta.', soon: true },
      { to: '/pembayaran', label: 'Pembayaran Terkelola', desc: 'Terima pembayaran lewat gateway milik platform, dengan mode sandbox.', soon: true },
      { to: '/keamanan', label: 'Penasihat Keamanan', desc: 'Pemindaian dan saran keamanan sederhana untuk sumber daya Anda.', soon: true },
      { to: '/tagihan-cloud', label: 'Tagihan Cloud', desc: 'Isi saldo akun penyedia cloud lewat platform.', soon: true },
    ],
  },
  {
    title: 'Infrastruktur',
    items: [
      { to: '/pod', label: 'Pod', desc: 'Deploy dan kelola container.' },
      { to: '/vps', label: 'VPS', desc: 'Sewa server virtual dengan tagihan bulanan dari saldo.', soon: true },
      { to: '/database', label: 'Database', desc: 'Postgres dan Redis terkelola.', soon: true },
      { to: '/penyimpanan', label: 'Penyimpanan', desc: 'Bucket kompatibel S3.', soon: true },
      { to: '/domain', label: 'Domain', desc: 'Cari, sambungkan, dan kelola DNS.', soon: true },
    ],
  },
]
