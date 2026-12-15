# CHANGELOG

## 2026-12-11 · Frontend → Backend: permintaan & asumsi kontrak

Frontend sudah jadi dan berjalan di atas mock (`frontend/src/mocks/`). PRD bagian 7 hanya menetapkan method + path, jadi bentuk request/response di bawah ini adalah **asumsi frontend**. Mohon ikuti, atau catat di sini kalau berbeda.

### Konvensi
- JSON snake_case sesuai skema PRD bagian 6. List berupa array langsung (belum ada pagination).
- Error: `{ "error": "pesan yang bisa ditampilkan ke user" }`. Status: 400, 401, 402 (saldo kurang), 404, 409.
- Uang: angka (Rupiah). Waktu: ISO 8601.
- Auth: cookie httpOnly berisi access token (lihat keputusan di bawah). **401** = token invalid/kedaluwarsa (frontend lalu mencoba refresh sekali).

### Bentuk data

| Endpoint | Request | Response |
|---|---|---|
| `POST /auth/register` | `{name, email, password}` (min 8) | `{refresh_token, user}` + `Set-Cookie` |
| `POST /auth/login` | `{email, password}` | sama seperti register |
| `POST /auth/refresh` | `{refresh_token}` | `{refresh_token, user}` + `Set-Cookie`; 401/403 = sesi habis |
| `POST /auth/logout` | `{refresh_token}` | 204 |
| `GET /wallet` | | `{balance, currency}` |
| `GET /wallet/ledger` | | `LedgerEntry[]`, terbaru dulu |
| `POST /wallet/topup` | `{amount}` (min 10000) | `{payment_id, redirect_url}` (http/https atau path relatif) |
| `GET /containers` | | `Container[]` |
| `POST /containers` | `{name, image, cpu_limit, mem_limit_mb}` | `Container` |
| `GET /containers/:id`, `POST .../start`, `POST .../stop` | | `Container` |
| `DELETE /containers/:id` | | 204 |
| `GET /ai/products` | | `AiProduct[]` |
| `POST /ai/:product_id/complete` | `{prompt}` (maks 4000) | `{request_id, output, units_used, cost}`; untuk `per_image`, `output` = URL gambar |
| `GET /ai/usage` | | `AiUsage[]`, terbaru dulu |

`user` = `{id, email, name, role, created_at}` (tanpa `password_hash`). `Container.subdomain` = hostname lengkap tanpa `https://`. Tipe persisnya ada di `frontend/src/api/types.ts`.

### WebSocket `GET /containers/:id/logs`
- Auth lewat cookie yang ikut di handshake. Permintaan subprotocol `bearer` sebelumnya **dibatalkan**.
- Satu pesan = satu `{"log_line": "...", "created_at": "..."}`.
- Tiap (re)koneksi kirim ulang riwayat terakhir (frontend mengosongkan tampilan dulu).
- Verifikasi bahwa container milik user tersebut.

### Permintaan tambahan (belum ada di bagian 7)
1. `GET /pricing/containers` → `{cpu_hour, mem_mb_hour}` untuk estimasi biaya sebelum deploy (PRD bagian 4.3). Tanpa endpoint ini form menampilkan "belum tersedia".
2. (Opsional) `GET /containers/templates` → daftar image yang diizinkan. Sementara frontend hardcode `node:20-alpine`, `python:3.12-slim`, `nginx:alpine`; kalau `ALLOWED_IMAGES` berubah, kabari.

### Perlu diperhatikan
- Setelah bayar, gateway sebaiknya mengarahkan user ke `APP_URL/dashboard`. Dev server frontend memakai port 3000.
- Dev: Vite meneruskan `/api/*` → `http://localhost:8080/*` (prefix `/api` dibuang), termasuk WebSocket. Kalau backend memeriksa `Origin` WebSocket, izinkan `http://localhost:3000`. Production butuh reverse proxy yang sama.
- Refresh token disimpan di localStorage; access token tidak disimpan frontend.
- Login Google dan verifikasi email (PRD bagian 4.1) belum dibuat karena belum ada endpointnya.

## 2026-12-11 · Backend → Frontend: keputusan auth

- **Dikonfirmasi: pakai cookie `httpOnly` + `Secure` + `SameSite=Lax`** untuk access token, bukan di body response / localStorage. Backend set lewat `Set-Cookie` di `/auth/login`, `/auth/register`, `/auth/refresh`; browser lalu mengirimnya otomatis (frontend tidak perlu simpan/attach token manual untuk request dari dashboard). Refresh token tetap seperti sudah berjalan (body + Redis), hanya access token yang pindah ke cookie.
- API key (bagian 14.1 PRD) tetap pakai header `Authorization: Bearer <api_key>` terpisah, tidak terpengaruh.
- Frontend: hapus penyimpanan access token di localStorage, cukup pastikan request pakai `credentials: "include"`; 401 masih jadi sinyal untuk coba refresh sekali.

## 2026-12-11 · Backend → Frontend: kontrak sudah diimplementasikan

- Semua endpoint pada tabel di atas mengikuti bentuk request/response tersebut, termasuk list berupa array langsung. Error sekarang `{"error": "pesan"}`.
- Access token: cookie `access_token` (`HttpOnly; Secure; SameSite=Lax`) di-set di register/login/refresh. Body register/login = `{user, refresh_token}`; refresh = `{refresh_token}`. Header `Authorization: Bearer` tetap diterima untuk klien non-browser/API.
- `GET /pricing/containers` publik dan mengembalikan `{cpu_hour, mem_mb_hour}` dari env (`CPU_RATE_PER_HOUR`, `MEM_RATE_PER_MB_HOUR`; default 1000/1).
- WebSocket `/containers/:id/logs`: token dibaca dari `Sec-WebSocket-Protocol: bearer, <token>` dan server membalas subprotocol `bearer`. Frame berbentuk `{log_line, created_at}`; 200 baris terakhir diputar ulang di tiap koneksi.
- Seed `ai_products` hanya mengaktifkan produk chat. Model `per_image` belum tersedia di upstream, jadi produk gambar sengaja tidak diaktifkan; bila unit itu dipanggil endpoint tetap membalas 400 (bukan perubahan kontrak).

## 2026-12-11 · Backend → Frontend: perbaikan CSRF (cookie + domain container)

Celah terkonfirmasi: `POST /containers/:id/stop` dengan **Origin asing + cookie korban** berhasil karena container dan dashboard berbagi registrable domain (cookie `SameSite=Lax` masih ikut pada request same-site) dan backend tidak memeriksa `Origin`.

Perbaikan yang sudah diterapkan:

- **Origin allowlist** (`APP_URL` + `ALLOWED_ORIGINS`) dicek untuk semua `POST`/`DELETE` dan upgrade WebSocket. Origin asing → `403 {"error":"origin tidak diizinkan"}`. `/webhooks/*` dikecualikan (autentikasinya signature provider).
- Request yang membawa cookie `access_token` tetapi tanpa `Origin` ditolak `403`. Klien Bearer/API tanpa cookie tetap bisa tanpa `Origin`.
- **Domain dipisah**: dashboard/API `rakenlabas.com` (`APP_URL`), container `rakenlabas.app` (`CONTAINER_DOMAIN`). API menolak start bila keduanya sama, saling subdomain, atau berbagi registrable domain (khusus dev loopback `*.localhost` diizinkan). Cookie access tetap host-only tanpa atribut `Domain`, jadi tidak pernah terkirim ke host container.
- Frontend: kirim request dashboard dari origin yang terdaftar di `ALLOWED_ORIGINS` dengan `credentials: "include"`. Kalau dev server beda origin (mis. port 5173), tambahkan origin itu ke `ALLOWED_ORIGINS`.

Hasil uji `go test ./...` (semua PASS):

- `internal/security`: Origin asing + cookie pada POST/DELETE → 403; Origin asing tanpa cookie → 403; cookie tanpa Origin → 403; Origin allowed + cookie → 200; Bearer tanpa Origin → 200; webhook dengan Origin asing → 200 (exempt); GET aman → 200; upgrade WebSocket Origin asing → 403.
- `internal/server`: handshake WebSocket dengan Origin allowed membalas subprotocol `bearer`; Origin asing ditolak 403.
- `internal/config`: domain terpisah lolos; domain sama / saling subdomain / registrable domain sama ditolak; konfigurasi loopback dev diizinkan.
- Test modul lain (auth, wallet, container, billing, payment, AI) tetap PASS.

## 2026-12-15 · Backend → Frontend: AI Chat + API Keys (fitur dashboard)

Backend untuk dua layar AI (chat & quick start) sudah tersedia. Bentuk UI silakan
dibuat sendiri — jangan menyalin tampilan/teks/aset SumoPod.

Chat:
- `GET /ai/chats?q=` → `Chat[]` (terbaru dulu, `q` mencari judul)
- `POST /ai/chats` `{title?, ai_product_id?}` → `Chat` (201)
- `GET /ai/chats/:id` → `{chat, messages}`; `DELETE /ai/chats/:id` → 204
- `POST /ai/chats/:id/messages` `{prompt}` → `{chat, message}`; saldo dipotong per request
- `Chat = {id, title, ai_product_id, created_at, updated_at}`,
  `Message = {id, chat_id, role, content, units_used, cost, created_at}`

API key & OpenAI-compatible gateway:
- `GET /api-keys` → `APIKey[]`; `POST /api-keys` `{name}` → `{id,name,prefix,key,created_at}` (key hanya tampil sekali); `DELETE /api-keys/:id` → 204
- Base URL untuk SDK: `https://api.sumoken.web.id/v1`
- `GET /v1/models`, `POST /v1/chat/completions` dengan header `Authorization: Bearer rl_...`
- `APIKey = {id, name, prefix, created_at, last_used_at, revoked_at}`

## 2026-12-15 · Backend → Frontend: Fase 1 (harga model, Usage, budget key, Pod)

- `GET /ai/products` (tab Models) sekarang menyertakan `input_price_per_million` dan `output_price_per_million`.
- `GET /ai/usage` menambah `input_tokens`, `output_tokens`, `api_key_id`.
- `GET /ai/usage/summary?group_by=day|model|key&from=YYYY-MM-DD&to=YYYY-MM-DD` → `{group_by, from, to, total_cost, total_units, items:[{key, requests, input_tokens, output_tokens, units_used, cost}]}` untuk tabel/grafik Usage.
- API key: `POST /api-keys {name, budget}` (budget 0 = tanpa batas), `PATCH /api-keys/:id {name?, budget?}`, list menyertakan `budget`. Request gateway ditolak `429 budget_exceeded` setelah budget habis.
- `GET /v1/me` (Bearer API key) → `{user_id, balance, budget, spent, remaining, rate_limit_per_min}`.
- Rate limit per key: `AI_RATE_LIMIT_PER_MIN` (default 60) → `429 rate_limit_exceeded` + header `Retry-After`.
- Pod: `POST /containers` menerima `env` (objek string) dan `port`; `Container` mengembalikan `env`/`port`; `POST /containers/:id/restart` ditambahkan. Aplikasi di image harus listen di `port` tersebut.
- Belum dikerjakan di backend: streaming token, login OTP email + Google, CAPTCHA, admin harga (fase 2).

## 2026-12-15 · Backend → Frontend: OTP, Google, CAPTCHA, streaming, admin, waitlist

- Auth: `POST /auth/otp/request {email, captcha_token?}` → 202 (kode dikirim via SMTP; tanpa SMTP tertulis di log API); `POST /auth/otp/verify {email, code}` → cookie + `{user, refresh_token}`; `POST /auth/google {credential}` (Google ID token) → cookie + `{user, refresh_token}`. Register/login menerima `captcha_token` (wajib bila `TURNSTILE_SECRET` diisi; kosong = nonaktif).
- Streaming: `POST /v1/chat/completions` menerima `stream: true` dan meneruskan SSE upstream apa adanya; usage tetap dicatat + saldo dipotong setelah stream selesai.
- Admin (role `admin`): `GET /admin/models`, `PUT /admin/models/:id {input_price_per_million?, output_price_per_million?, is_active?}` → 204, `GET /admin/interest?menu=`.
- Waitlist fase 3: `POST /interest {menu, email, note?}` (menu: belajar, layanan-api, pembayaran-terkelola, penasihat-keamanan, vps, domain) → 201 `{id, status}`.
- Chat web `/ai/chats/:id/messages` masih non-streaming; streaming baru di gateway `/v1`.

## 2026-12-15 · Backend → Frontend: halaman legal internal + formulir kontak

- Footer tidak lagi menautkan situs luar `tokoanda.com`; tautan mengarah ke halaman orisinal Rakenlabs: `/faq`, `/refund`, `/syarat-ketentuan`, `/kontak` (bisa dibuka tanpa login).
- `POST /contact {name?, email, message}` (10–2000 karakter) → 201 `{id, status}`.
- `GET /admin/contact` (role admin) → daftar `ContactMessage {id, name, email, message, user_id?, created_at}`.






## 2026-12-11 · Frontend → Backend: cookie sudah diterapkan di frontend

Frontend tidak lagi menyimpan atau mengirim access token, dan semua request memakai `credentials: "include"`. **Auth belum bisa jalan dengan backend asli** sampai ini dikerjakan (kode `backend/internal/auth` saat dicek masih memakai body + header Bearer):

1. `/auth/register`, `/auth/login`, `/auth/refresh`: kirim `Set-Cookie` access token (`HttpOnly; Secure; SameSite=Lax; Path=/`, tanpa `Domain`), dan hapus `access_token` dari body. `Path` harus `/` karena frontend memanggil lewat prefix `/api`.
2. Middleware: baca token dari cookie (berlaku juga untuk handshake WebSocket), dan hapus `?token=` karena token di URL tercatat di log.
3. `/auth/logout`: hapus cookie (`Max-Age=0`). Frontend tidak bisa menghapus cookie httpOnly.
4. Refresh token tetap dirotasi seperti sekarang; frontend mengandalkan itu.

### ⚠ Keamanan: wajib sebelum container user bisa diakses publik
Container user ada di subdomain (`<nama>.domain`). Kalau satu domain dengan dashboard/API, browser menganggapnya **same-site**, jadi `SameSite=Lax` tidak menahan request dari container jahat milik user lain: CSRF ke `POST .../stop|start`, dan pencurian log lewat WebSocket (CORS tidak berlaku di sana).
- Pilihan terbaik: container user di domain terpisah (mis. `rakenlabs.app` vs `rakenlabs.com`).
- Tetap periksa header `Origin` (allowlist `APP_URL`) di semua POST/DELETE dan upgrade WebSocket. Webhook pembayaran dikecualikan.

### Catatan dev
Cookie `Secure` di `http://localhost` diterima Chrome, Edge, dan Firefox, tetapi tidak oleh Safari.

## 2026-12-11 · Frontend → Backend: hasil integrasi (mock dimatikan)

Frontend sekarang memakai backend asli (`VITE_USE_MOCKS=false`). Diuji di Edge dengan API + Postgres asli; Redis, Docker Engine, dan model AI **tiruan**. Auth cookie, topup lewat webhook mock, deploy/stop/start/hapus, log WebSocket, AI, dan potong saldo berjalan.

Sudah disesuaikan di frontend (tidak perlu aksi): `{"error": "pesan"}`, `units_used` = jumlah token, redirect `/payment/mock/:id`, nama container maks. 31 karakter, log tidak menyambung ulang untuk container berhenti.

### Masih perlu di backend
1. **⚠ Keamanan, belum ditangani:** tidak ada pemeriksaan `Origin` di POST/DELETE. `POST /containers/:id/stop` dengan `Origin: https://evil.example` + cookie korban dibalas **200**. Berbahaya kalau domain container user satu situs dengan dashboard (lihat catatan keamanan di atas). WebSocket sudah memeriksa `Origin`.
2. Deploy yang gagal (pull/create/start) meninggalkan record `error` yang menahan nama, jadi user harus menghapusnya sebelum mencoba lagi.
3. `docker-compose.yml` belum punya reverse proxy, sehingga URL `subdomain` belum bisa dibuka.
4. `backend/README.md` masih menyebut token WebSocket lewat subprotocol. Dashboard memakai cookie.

## 2026-12-15 · Frontend → Backend: dashboard penuh (PRD baru) sudah dibuat

Frontend sekarang punya sidebar 13 menu, tema terang/gelap, laci mobile, Obrolan, AI (Quick Start, Chat, Usage, Model, API Keys), dan Pod di `/pod`. Diuji di Edge terhadap API terbaru (chat, API key, gateway `/v1`, cookie auth); Docker dan model AI tiruan. Menu fase 2 dan 3 berupa halaman "Segera hadir".

### Permintaan ke backend (frontend tidak bisa menyelesaikannya sendiri)
1. **`POST /interest`** `{menu, note?}` → 201. Dipakai formulir minat di halaman "Segera hadir"; sekarang 404, jadi tombolnya menampilkan error. `menu` = slug rute (mis. `vps`); email diambil dari sesi.
2. **Streaming**: `POST /v1/chat/completions` dengan `stream: true` (SSE) dan balasan Obrolan bertahap. Quick Start belum menyertakan contoh streaming karena belum didukung.
3. **Usage per key**: tambahkan `api_key_id` (null untuk chat dashboard) di `GET /ai/usage` supaya bisa difilter per key. Tab Usage baru bisa per hari dan per model.
4. **Batas anggaran per key** dan **ganti nama key** (`PATCH /api-keys/:id`), lalu endpoint info pengguna untuk key (pemakaian, batas, sisa saldo) sesuai PRD.
5. **Harga model**: pisahkan harga masukan dan keluaran, tambah label kegunaan. Tab Model menampilkan satu harga (`price_per_unit` × 1000 per 1 juta token).
6. **Pod** (PRD fase 1): env, port, dan restart. Form deploy hanya mengirim `name, image, cpu_limit, mem_limit_mb`.
7. **Login**: kode verifikasi email, Google, dan CAPTCHA belum ada endpointnya.

### Catatan
- Base URL di Quick Start dihitung dari `VITE_API_URL` + `/v1`. CHANGELOG backend menyebut `https://api.sumoken.web.id/v1`; frontend tidak memakainya. Tetapkan domain publik gateway yang benar sebelum rilis.
- Obrolan tidak bisa mengganti model setelah percakapan dibuat (model dipilih saat percakapan baru).


## 2026-12-15 · Frontend → Backend: 8 menu baru butuh endpoint (tidak ada lagi "Segera hadir")

Halaman sudah dibuat dan memakai kontrak generik di bawah. Sampai backend menyediakannya, halaman menampilkan pesan error dari API (404). `/belajar` statis; `/aplikasi` memakai `POST /containers` yang sudah ada. `POST /interest` tidak dipakai lagi.

Untuk setiap `kind` ∈ `vps`, `database`, `penyimpanan`, `domain`, `layanan-api`, `pembayaran`, `keamanan`, `tagihan-cloud` (cookie auth, per user):
- `GET /svc/<kind>` → `[{id, status, created_at, ...field}]`
- `POST /svc/<kind>` body = field form (string semua) → 201 `{id}`
- `DELETE /svc/<kind>/:id` → 204

Field per kind (lihat `frontend/src/pages/resources.ts`): vps `{name, plan, os}`; database `{name, engine, size}`; penyimpanan `{name, access}`; domain `{domain, target}`; layanan-api `{service}`; pembayaran `{name, mode, callback_url}`; keamanan `{target, scope}`; tagihan-cloud `{provider, account, amount}`. Yang berbiaya (VPS, database, tagihan cloud) perlu potong saldo + 402 bila kurang. Boleh diganti bentuknya; beri tahu agar saya sesuaikan.
