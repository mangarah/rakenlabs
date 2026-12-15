PRD dan Plan Rakenlabas: dashboard penuh
15 Dec 2026 @kazoku
Ringkasan dan tujuan
Rakenlabas membangun dashboard pelanggan penuh dengan semua grup menu yang sama fungsinya dengan platform container dan AI yang jadi acuan, tetapi dengan nama, teks, ikon, dan tampilan orisinal. Rilis pertama (MVP) menutup alur uang dan nilai inti: daftar, topup saldo, buat API key, pakai AI lewat API OpenAI-compatible, dan deploy container.
Tujuan
• Pelanggan bisa daftar, topup, lalu memanggil model AI lewat satu base URL dalam kurang dari 5 menit.
• Setiap menu di sidebar punya halaman yang berfungsi atau halaman "Segera hadir" yang jelas; tidak ada tautan mati.
• Biaya selalu terkontrol: saldo dihitung dari ledger, key punya batas anggaran.
Bukan tujuan (rilis 1)
• Menyalin teks, logo, atau layout persis dari situs acuan.
• Domain registrar nyata, VPS bare-metal, dan Security Advisor otomatis penuh. Ketiganya diberi halaman kerangka dulu.
Pengguna
• Pelanggan umum: developer dan UMKM yang ingin pakai AI dan hosting murah.
• Admin Rakenlabas: kelola harga model, saldo, dan paket.
Catatan sumber acuan. Peta menu di bawah diambil dari sidebar dan tab halaman AI yang terlihat saat login. Isi halaman selain AI Quick Start belum dibuka satu per satu, jadi detailnya di PRD berstatus asumsi sampai ditinjau.
Peta menu dan prioritas
Dashboard punya 13 menu sidebar dalam 3 grup; fase 1 menutup 3 menu (Obrolan, AI, Pod) plus akun dan saldo, sisanya bertahap.
Grup
Menu acuan
Nama di Rakenlabas
Fungsi
Fase
Belajar
Learn
Belajar
Panduan, tutorial, artikel singkat
3
Layanan
Chat
Obrolan
Chat dengan model AI di web, riwayat percakapan
1
Layanan
AI
AI
Quick Start, Chat, Usage, Models, API Keys, saldo AI
1
Layanan
Apps (Services)
Aplikasi
Katalog aplikasi siap pasang sekali klik
2
Layanan
API Services
Layanan API
Katalog API pihak ketiga yang dijual ulang
3
Layanan
Managed Payment
Pembayaran Terkelola
Terima pembayaran lewat gateway milik platform
3
Layanan
Security Advisor
Penasihat Keamanan
Pemindaian dan saran keamanan sederhana
3
Layanan
Cloud Payments
Tagihan Cloud
Isi saldo akun penyedia cloud lewat platform, riwayat transaksi
2
Infrastruktur
Pods
Pod
Deploy dan kelola container
1
Infrastruktur
VPS
VPS
Sewa server virtual
2
Infrastruktur
Database
Database
Postgres dan Redis terkelola
2
Infrastruktur
Object Storage
Penyimpanan
Bucket kompatibel S3
2
Infrastruktur
Domain
Domain
Cari, sambungkan, dan kelola DNS
3
Komponen global di semua halaman: pemilih tema (terang/gelap), tombol topup, tombol buat API key, dan menu profil. Sidebar di layar kecil jadi laci geser dengan tombol tutup.
PRD per modul
Akun, saldo, dan topup (fase 1)
• Daftar dan masuk lewat email dengan kode verifikasi, ditambah masuk dengan Google. Verifikasi anti-bot (CAPTCHA) di form masuk.
• Saldo disimpan sebagai ledger (debit dan kredit); saldo tampil = jumlah ledger, tidak pernah diedit langsung.
• Topup lewat gateway sandbox dulu; status pembayaran dikonfirmasi lewat webhook bertanda tangan, bukan dari redirect browser.
• Kriteria selesai: topup berhasil menambah saldo tepat sekali, walau webhook terkirim dua kali.
AI (fase 1)
Halaman AI punya header (judul, tombol buat API key, tombol topup), kartu saldo AI, dan lima tab.
Tab
Kebutuhan
Kriteria selesai
Quick Start
Base URL dengan tombol salin; langkah autentikasi; contoh kode cURL, Python, JavaScript, Node.js dengan tombol salin; contoh streaming; cara cek saldo lewat API; daftar model populer; panduan sambung ke n8n
Contoh yang disalin langsung jalan dengan key asli; teks dan contoh ditulis sendiri
Chat
Antarmuka chat ke model terpilih, streaming token, riwayat percakapan, pilih model
Pesan terkirim, jawaban mengalir, biaya masuk ke Usage
Usage
Tabel dan grafik pemakaian per hari, per model, per key; filter tanggal
Total Usage sama dengan total debit ledger
Models
Daftar model, harga per 1 juta token masukan dan keluaran, label kegunaan, pencarian
Harga dibaca dari tabel harga yang diatur admin
API Keys
Buat, ganti nama, cabut key; batas anggaran per key; key ditampilkan sekali saja
Key tersimpan hanya sebagai hash; request dengan key di atas batas ditolak
API publik:
• Gateway kompatibel OpenAI: endpoint chat completions dengan dukungan streaming, di bawah satu base URL milik Rakenlabas.
• Endpoint info pengguna yang mengembalikan pemakaian, batas anggaran, dan limit laju; sisa saldo = batas anggaran dikurangi pemakaian.
• Setiap request: cek key, cek saldo, teruskan ke penyedia model, hitung token, tulis debit ke ledger.
Pod (fase 1)
• Buat pod dari image publik atau repositori; atur env, port, dan ukuran sumber daya.
• Aksi: mulai, hentikan, restart, hapus, lihat log langsung dan status.
• Penagihan per jam dari saldo; pod dihentikan otomatis jika saldo habis, dengan peringatan sebelumnya.
• Kriteria selesai: pod berjalan dari image uji, log terbaca, tagihan jam pertama tercatat.
Fase 2
• Aplikasi: katalog templat (misalnya n8n) yang menyiapkan pod dengan satu klik.
• Database: Postgres dan Redis terkelola, kredensial koneksi, backup harian.
• Penyimpanan: bucket kompatibel S3 dengan access key dan kuota.
• Tagihan Cloud: isi saldo akun penyedia cloud lewat platform (produk per penyedia, tab Produk dan Transaksi).
Fase 3 (kerangka dulu)
Belajar, Layanan API, Pembayaran Terkelola, Penasihat Keamanan, VPS, dan Domain tampil sebagai halaman "Segera hadir" dengan formulir minat, supaya navigasi lengkap sejak awal.
VPS: rencana dan acuan harga
Harga Rakenlabas ditargetkan sama dengan harga setelah diskon pada acuan di bawah; angka final diputuskan nanti. Acuan dibaca dari halaman buat VPS pada 15 Desember 2026 (Rp per bulan, tagihan bulanan, bisa berhenti kapan saja).
Alur buat VPS
1.  Isi nama VPS dan kata sandi root (12 sampai 30 karakter, minimal 3 dari 4 jenis: huruf kecil, huruf besar, angka, simbol). Kata sandi hanya ditampilkan sekali dan tidak disimpan; lupa = reset dari halaman VPS.
2.  Pilih penyedia infrastruktur, lalu wilayah (acuan punya 11: Jakarta, Singapura, Johor Bahru, Bangkok, Hong Kong, Tokyo, Seoul, Virginia, Silicon Valley, Frankfurt, Sao Paulo).
3.  Pilih sistem operasi (bawaan: Ubuntu Server 24.04 LTS 64-bit) dan paket.
4.  Ringkasan konfigurasi menampilkan total per bulan; tombol Buat aktif setelah semua terisi.
Halaman daftar VPS punya pencarian (nama, IP, paket), urutan terbaru atau nama A-Z, dan dua jenis: VPS dan VPS NAT (halaman terpisah).
Acuan paket standar (bandwidth terbatas)
vCPU
RAM
Disk
Transfer per bulan
Harga acuan
Harga coret
2
2 GB
40 GB
512 GB (20 Mbps)
Rp 36.000
Rp 60.000
2
2 GB
50 GB
1,02 TB (30 Mbps)
Rp 45.000
Rp 75.000
2
4 GB
60 GB
1,54 TB (30 Mbps)
Rp 54.000
Rp 90.000
2
4 GB
70 GB
2,05 TB (30 Mbps)
Rp 75.000
Rp 125.000
2
8 GB
80 GB
2,56 TB (30 Mbps)
Rp 90.000
Rp 150.000
2
8 GB
100 GB
3,07 TB (30 Mbps)
Rp 111.000
Rp 185.000
4
8 GB
180 GB
5,12 TB (35 Mbps)
Rp 336.000
Rp 560.000
4
16 GB
220 GB
6,14 TB (40 Mbps)
Rp 513.000
Rp 855.000
8
16 GB
300 GB
7,17 TB (45 Mbps)
Rp 735.000
Rp 1.225.000
8
32 GB
380 GB
8,19 TB (50 Mbps)
Rp 990.000
Rp 1.650.000
16
32 GB
450 GB
9,22 TB (55 Mbps)
Rp 1.473.000
Rp 2.455.000
16
64 GB
540 GB
10,24 TB (60 Mbps)
Rp 1.944.000
Rp 3.240.000
Acuan juga punya 5 paket premium dengan transfer tak terbatas (200 Mbps), dari Rp 62.160 (2 vCPU, 2 GB) sampai Rp 555.000 (4 vCPU, 16 GB), semuanya berstatus stok habis saat dibaca. Semua harga acuan tampil dengan diskon 40% dari harga coret.
Kebutuhan teknis Rakenlabas
• Penyedia: pilih satu penyedia cloud sebagai induk dulu (misalnya yang punya wilayah Jakarta), tambah wilayah lain belakangan.
• Status paket: tersedia atau stok habis, dan tombol Buat dinonaktifkan jika habis.
• Penagihan bulanan dari saldo: potong di awal, ingatkan 3 hari sebelum perpanjangan, matikan layanan jika saldo kurang.
• Aksi per VPS: lihat IP dan status, mulai, hentikan, restart, reset kata sandi, instal ulang OS, hapus.
• Kata sandi root tidak pernah disimpan sebagai teks; hanya diteruskan ke penyedia saat pembuatan.
• Kriteria selesai: satu VPS uji terbuat di Jakarta, bisa SSH dengan kata sandi yang diisi, dan tagihan bulan pertama tercatat di ledger.
VPS NAT (fase 2)
Jenis VPS kedua dengan IP bersama (NAT), halaman buat terpisah, lebih murah dan lebih kecil. Isian: hostname (maksimal 32 karakter, huruf kecil, angka, tanda hubung), sandi root atau SSH (minimal 8 karakter, huruf dan angka, tidak disimpan), wilayah (Jakarta, Eropa; Singapura "segera hadir"), sistem operasi Linux (bawaan Ubuntu 24.04), dan paket. Tagihan bulanan dengan perpanjangan otomatis.
Paket
vCPU
RAM
Disk SSD
Harga acuan per bulan
1C1G
1
1 GB
10 GB
Rp 20.000
1C2G
1
2 GB
10 GB
Rp 25.000
2C2G
2
2 GB
10 GB
Rp 30.000
2C4G
2
4 GB
15 GB
Rp 50.000
2C8G
2
8 GB
20 GB
Rp 90.000
4C8G
4
8 GB
25 GB
Rp 120.000
Semua paket NAT memakai virtualisasi KVM dengan transfer tak terbatas (1 Gbps) dan berstatus stok habis saat dibaca.
Acuan isi menu lain
Semua menu layanan berbayar memakai pola yang sama: halaman daftar (nama, status, paket, perpanjangan otomatis, tanggal kedaluwarsa, aksi), tombol tambah, lalu halaman buat dengan ringkasan biaya. Bangun satu komponen daftar dan satu komponen form-buat yang dipakai ulang di semua menu.
• Pod: di acuan masih daftar tunggu beta. Rakenlabas tetap membangunnya di fase 1 karena jadi pembeda.
• Aplikasi: katalog templat dengan harga mulai per bulan. Acuan berisi agen AI (mulai Rp 10.000), otomasi n8n (Rp 10.000; versi dengan ffmpeg Rp 30.000), agen dengan antarmuka grafis (Rp 20.000), dan router AI untuk menjual token sendiri (Rp 99.000). Halaman daftar punya tombol Refresh dan Tambah Aplikasi.
• Database: jenis PostgreSQL, MySQL, MariaDB, dan Redis; dua mode, Shared dan Dedicated; kolom pemakaian dan harga.
• Penyimpanan: bucket kompatibel S3 dengan kolom pemakaian dan harga; tombol buat bucket.
• Domain: daftar domain dengan paket 1 tahun, perpanjangan otomatis (sakelar), tanggal kedaluwarsa dan hitung mundur hari, tombol Kelola. Harga acuan murah: Rp 3.500 per tahun untuk .my.id dan Rp 4.500 untuk .web.id.
Menu yang tersisa
• Layanan API: punya 6 tab (Quick Start, Uji API, Layanan, Langganan, Usage, API Keys) dan base URL sendiri. Katalog awal: API lokasi (geocoding, zona waktu), peta, pencarian, dan data tempat. Quick Start berisi cara ambil key dan satu contoh request.
• Pembayaran Terkelola: dua mode, Live dan Sandbox. Pengguna baru bisa membuat proyek sandbox seketika tanpa KYC, hanya data uji; mode Live butuh akses yang disetujui.
• Penasihat Keamanan: skor keamanan 0 sampai 100, jumlah masalah terbuka per tingkat (kritis, tinggi, sedang, rendah), pemeriksaan sumber daya milik pengguna, tab Ringkasan, Pemindaian, dan Sumber Daya, tombol pindai baru untuk situs.
• Tagihan Cloud: isi saldo akun penyedia cloud lewat platform; satu kartu per penyedia (empat penyedia, sebagian berstatus segera hadir) dengan tombol isi sekarang; tab Produk dan Transaksi. Menu ini bukan invoice layanan Rakenlabas sendiri; riwayat topup saldo ada di halaman AI dan akun.
• Belajar: kumpulan video tutorial (agen AI, keamanan VPS, pemakaian AI di editor kode) dengan tombol lihat semua. Rakenlabas membuat konten tutorial sendiri tentang produknya.
Harga semua menu di atas adalah acuan saja; harga Rakenlabas diputuskan nanti.
Arsitektur, stack, dan data model
Stack mengikuti keputusan sebelumnya: backend Go, frontend React Vite, database Postgres, cache Redis.
[widget]
Browser hanya bicara dengan API Go. API menulis semua perubahan uang ke ledger di Postgres, meneruskan request AI lewat gateway ke penyedia model, dan memerintahkan orkestrator untuk menjalankan pod di host Docker. Gateway bayar memberi kabar lewat webhook.
Data model inti
Tabel
Isi
Aturan penting
users
akun, email, peran
login email + kode, atau Google
ledger_entries
debit dan kredit saldo
hanya ditambah, tidak pernah diubah; saldo = jumlah entri
payments
topup, status, id transaksi gateway
kunci idempoten agar webhook ganda tidak menambah dua kali
api_keys
hash key, nama, batas anggaran, status
key asli ditampilkan sekali saja
model_prices
model, harga masukan dan keluaran per 1 juta token
diatur admin
usage_events
key, model, jumlah token, biaya, waktu
sumber tab Usage; setiap baris punya entri debit
pods
image, env, port, ukuran, status
penagihan per jam dari saldo
conversations dan messages
riwayat Obrolan
milik satu pengguna
Plan fase, pembagian kerja, dan risiko
Pekerjaan dibagi empat fase; setiap fase berakhir di gerbang yang harus lulus sebelum fase berikutnya. Durasi adalah perkiraan awal untuk satu orang dengan dua agent AI dan perlu dikoreksi setelah fase 0.
Fase
Isi
Gerbang lulus
Perkiraan
0. Fondasi
Repo, CI, desain token (warna, tipografi), kerangka layout dan sidebar 13 menu, auth, skema database, ledger
Sidebar lengkap tampil, login jalan, migrasi database rapi
1 minggu
1. Inti
Topup sandbox, AI (5 tab), gateway API, Obrolan, Pod dasar
Satu pengguna uji: topup, buat key, panggil model, deploy pod, saldo berkurang benar
4 minggu
2. Layanan pendukung
Aplikasi, Database, Penyimpanan, Tagihan Cloud, admin harga
Invoice cocok dengan ledger
4 minggu
3. Sisanya
Belajar, Layanan API, Pembayaran Terkelola, Penasihat Keamanan, VPS, Domain
Per menu, sesuai permintaan pasar
bertahap
Pembagian kerja agent
• OpenCode (backend Go): auth, ledger, gateway AI, penagihan pod, webhook pembayaran, migrasi.
• Claude (frontend React Vite): layout, sidebar, semua halaman, komponen salin kode, grafik Usage.
• Kontrak antar keduanya: satu file spesifikasi OpenAPI yang ditulis di fase 0 dan jadi sumber tipe di frontend.
Risiko
Risiko
Dampak
Penanganan
Saldo salah hitung (webhook ganda, race condition)
Kerugian uang
Ledger append-only, kunci idempoten per transaksi, tes konkurensi
Biaya model melebihi saldo pelanggan
Rugi
Batas anggaran per key, tolak request saat saldo habis, cek sebelum teruskan
Penyalahgunaan pod (penambangan, spam)
Akun diblokir penyedia
Batas sumber daya, verifikasi akun sebelum deploy, laporan abuse
Terlalu mirip situs acuan
Masalah hak cipta dan merek
Nama, teks, ikon, dan layout dibuat sendiri; hanya fungsi yang setara
Lingkup melebar ke 13 menu sekaligus
Tidak ada yang selesai
Fase 3 hanya kerangka "Segera hadir"
Pertanyaan terbuka
[ ] Penyedia model apa yang dipakai di belakang gateway (satu agregator atau langsung ke tiap penyedia)?
[ ] Pod dijalankan di mana: VPS Hostinger yang ada, atau server baru?
[ ] Gateway pembayaran sandbox mana yang dipakai untuk topup?
[ ] Margin harga model: berapa persen di atas harga penyedia?
[ ] Penyedia cloud mana yang jadi induk VPS (API penyedia dan wilayah yang didukung)?