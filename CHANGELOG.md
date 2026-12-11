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
