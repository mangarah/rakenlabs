# Deploy ke VPS

Target: satu VPS Ubuntu (2 vCPU / 4 GB cukup untuk MVP) dengan Docker Engine.
Traefik menangani TLS + routing dashboard/API (`rakenlabas.com`) dan container user
(`*.rakenlabas.app`). Postgres/Redis tidak membuka port ke internet.

## 1. DNS

Arahkan ke IP VPS (A record):

| Host | Nilai |
|---|---|
| `rakenlabas.com` | IP VPS (frontend) |
| `api.rakenlabas.com` | IP VPS (backend) |
| `*.rakenlabas.app` | IP VPS (container user) |

`rakenlabas.app` dan `rakenlabas.com` sengaja beda registrable domain (dipaksa oleh
backend saat start; lihat CHANGELOG soal CSRF).

## 2. VPS

```bash
curl -fsSL https://get.docker.com | sh
sudo ufw allow 22,80,443/tcp && sudo ufw enable
```

Clone repo, lalu buat `.env`:

```bash
cp .env.example .env
openssl rand -hex 32   # JWT_SECRET
openssl rand -hex 16   # POSTGRES_PASSWORD
```

Isi `.env` produksi:

```dotenv
APP_URL=https://rakenlabas.com
ALLOWED_ORIGINS=https://rakenlabas.com
API_HOST=api.rakenlabas.com
ACME_EMAIL=admin@rakenlabas.com

POSTGRES_PASSWORD=<hasil-openssl>
JWT_SECRET=<hasil-openssl>

PAYMENT_PROVIDER=midtrans
PAYMENT_MOCK=false
MIDTRANS_SERVER_KEY=<server key sandbox/production>
MIDTRANS_BASE_URL=https://app.sandbox.midtrans.com
XENDIT_SECRET_KEY=
XENDIT_CALLBACK_TOKEN=

CONTAINER_DOMAIN=rakenlabas.app
CONTAINER_NETWORK=rakenlab-edge
CONTAINER_ENTRYPOINT=websecure
CONTAINER_CERT_RESOLVER=le
ALLOWED_IMAGES=nginx:alpine,python:3.12-slim,node:20-alpine

AI_BASE_URL=<https://api.openai.com/v1 atau upstream lain>
AI_API_KEY=<key>
```

Catatan:
- `PAYMENT_MOCK=false` wajib di produksi; mock hanya untuk lokal.
- `POSTGRES_PASSWORD` hanya dipakai saat database pertama kali dibuat. Jangan
  diganti setelah data ada.
- `MIDTRANS_BASE_URL` ganti ke `https://app.midtrans.com` saat go-live.

## 3. Jalankan

```bash
docker compose -f docker-compose.prod.yml up -d --build
docker compose -f docker-compose.prod.yml logs -f api
```

Migrasi dijalankan otomatis oleh API saat start. Cek:

```bash
curl https://api.rakenlabas.com/healthz
```

Lalu daftarkan user pertama (dari mesin lokal, Origin harus `APP_URL`):

```bash
curl -X POST https://api.rakenlabas.com/auth/register \
  -H "Content-Type: application/json" \
  -H "Origin: https://rakenlabas.com" \
  -d '{"name":"Admin","email":"admin@rakenlabas.com","password":"<min-8-karakter>"}'
```

Webhook Midtrans: set Notification URL ke
`https://api.rakenlabas.com/webhooks/payment/midtrans` (endpoint ini dikecualikan
dari Origin check karena diverifikasi lewat signature).

### Alternatif ingress: Cloudflare Tunnel

Kalau port 80/443 di VPS sudah dipakai stack lain (jangan dihentikan), lewati
service `traefik` dan pakai tunnel:

```dotenv
CLOUDFLARE_TUNNEL_TOKEN=<token dari Zero Trust -> Networks -> Tunnels>
```

```bash
docker compose -f docker-compose.prod.yml up -d postgres redis api worker web cloudflared
```

Di dashboard Cloudflare, tambahkan Public Hostname pada tunnel tersebut:
- `api.<domain>` → `http://api:8080`
- `<domain>` (apex) → `http://web:80`

Frontend dibangun oleh service `web` (nginx) dari `frontend/.env.production`
(`VITE_API_URL=https://api.<domain>`). TLS diterminasi Cloudflare, jadi cookie
`Secure` tetap bekerja dan `Origin` frontend harus ada di `ALLOWED_ORIGINS`.


## 4. Frontend

Deploy `frontend/` terpisah (Vercel/Netlify/nginx) dengan:

```
VITE_API_URL=https://api.rakenlabas.com
```

Frontend harus memakai `credentials: "include"` (cookie access token httpOnly) dan
Origin-nya harus ada di `ALLOWED_ORIGINS`. Jangan set `VITE_API_URL` ke `/api` di
produksi kecuali Anda menambahkan reverse proxy sendiri.

## 5. Container user

- `POST /containers` memakai image dari `ALLOWED_IMAGES`; pastikan aplikasi di dalam
  image listen di port `CONTAINER_APP_PORT` (default 80).
- Traefik membuat router dari label Docker dan menerbitkan sertifikat per subdomain
  (HTTP-01). DNS wildcard `*.rakenlabas.app` wajib sudah aktif sebelum deploy.
- Let's Encrypt punya rate limit; untuk banyak container, pertimbangkan wildcard
  certificate via DNS-01 (perlu konfigurasi provider DNS).

## Update

```bash
git pull
docker compose -f docker-compose.prod.yml up -d --build
```

## Backup

```bash
docker compose -f docker-compose.prod.yml exec postgres \
  pg_dump -U raken rakenlabas | gzip > rakenlabas-$(date +%F).sql.gz
```

## Batasan keamanan MVP

- Socket Docker di-mount ke api/worker (setara akses root host). Untuk produksi
  serius, tambahkan docker-socket-proxy dengan allowlist endpoint.
- Container user berbagi network `rakenlab-edge` (bisa saling akses); isolasi per
  container belum diterapkan. Postgres/Redis tidak ada di network itu.
- Redis belum memakai password (hanya network internal compose).
