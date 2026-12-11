// Mock kontrak API PRD bagian 7. Bentuk respons = asumsi di CHANGELOG.md.
import { delay, http, HttpResponse, ws, type HttpResponseResolver, type PathParams } from 'msw'
import { API_URL } from '../api/client'
import type { Session, User } from '../api/types'
import { balanceOf, id, load, now, PRICING, PRODUCTS, save } from './db'

const url = (path: string) => `${API_URL}${path}`
// Bentuk error mengikuti backend (internal/httpx).
const fail = (status: number, message: string) => HttpResponse.json({ error: message }, { status })
const ACCESS_TTL_MS = 15 * 60_000

type Body = Record<string, unknown>
const readBody = async (request: Request) => ((await request.json().catch(() => null)) ?? {}) as Body

// MSW meniru cookie jar browser; httpOnly sungguhan hanya ada di backend asli.
const accessCookie = (value: string, maxAgeSec: number) => ({
  'Set-Cookie': `access_token=${value}; Path=/; HttpOnly; SameSite=Lax; Max-Age=${maxAgeSec}`,
})

function sessionResponse(user: User, status = 200) {
  const token = `access.${user.id}.${Date.now() + ACCESS_TTL_MS}`
  const body: Session = { user, refresh_token: `refresh.${user.id}.${id()}` }
  return HttpResponse.json(body, { status, headers: accessCookie(token, ACCESS_TTL_MS / 1000) })
}

type Ctx = { db: ReturnType<typeof load>; userId: string; params: PathParams; body: Body }

/** Handler yang butuh login; perubahan db disimpan otomatis. */
const authed =
  (handler: (ctx: Ctx) => Response): HttpResponseResolver =>
  async ({ request, params, cookies }) => {
    const [kind, userId, expires] = cookies.access_token?.split('.') ?? []
    const body = await readBody(request)
    await delay()
    const db = load()
    if (kind !== 'access' || Number(expires) < Date.now() || !db.users.some((u) => u.id === userId)) {
      return fail(401, 'Sesi tidak valid')
    }
    const response = handler({ db, userId, params, body })
    save(db)
    return response
  }

const findContainer = ({ db, userId, params }: Ctx) =>
  db.containers.find((c) => c.id === params.id && c.user_id === userId)

const setStatus = (running: boolean) =>
  authed((ctx) => {
    const container = findContainer(ctx)
    if (!container) return fail(404, 'Container tidak ditemukan')
    if (running && balanceOf(ctx.db, ctx.userId) < container.hourly_cost) return fail(402, 'Saldo tidak cukup')
    container.status = running ? 'running' : 'stopped'
    if (running) container.started_at = now()
    else container.stopped_at = now()
    return HttpResponse.json(container)
  })

const logs = ws.link('*/containers/:id/logs')

export const handlers = [
  http.post(url('/auth/register'), async ({ request }) => {
    const body = await readBody(request)
    const db = load()
    const email = String(body.email).toLowerCase()
    if (db.users.some((u) => u.email === email)) return fail(409, 'Email sudah terdaftar')
    const user: User = { id: id(), email, name: String(body.name), role: 'user', created_at: now() }
    db.users.push(user)
    save(db)
    return sessionResponse(user, 201)
  }),
  // Mock tidak menyimpan password: cukup email terdaftar + minimal 8 karakter.
  http.post(url('/auth/login'), async ({ request }) => {
    const body = await readBody(request)
    const user = load().users.find((u) => u.email === String(body.email).toLowerCase())
    if (!user || String(body.password).length < 8) return fail(401, 'Email atau password salah')
    return sessionResponse(user)
  }),
  http.post(url('/auth/refresh'), async ({ request }) => {
    const token = String((await readBody(request)).refresh_token)
    const db = load()
    const user = db.users.find((u) => u.id === token.split('.')[1])
    if (!user || db.revoked.includes(token)) return fail(401, 'Refresh token tidak valid')
    db.revoked.push(token) // rotasi
    save(db)
    return sessionResponse(user)
  }),
  http.post(url('/auth/logout'), async ({ request }) => {
    const db = load()
    db.revoked.push(String((await readBody(request)).refresh_token))
    save(db)
    return new HttpResponse(null, { status: 204, headers: accessCookie('', 0) })
  }),

  http.get(url('/wallet'), authed(({ db, userId }) => HttpResponse.json({ balance: balanceOf(db, userId), currency: 'IDR' }))),
  http.get(
    url('/wallet/ledger'),
    authed(({ db, userId }) => HttpResponse.json(db.ledger.filter((e) => e.user_id === userId).reverse())),
  ),
  http.post(
    url('/wallet/topup'),
    authed(({ db, userId, body }) => {
      const amount = Number(body.amount)
      if (!Number.isInteger(amount) || amount < 10_000) return fail(400, 'Nominal minimal Rp10.000')
      const payment = { id: id(), user_id: userId, amount, status: 'pending' as const }
      db.payments.push(payment)
      return HttpResponse.json({ payment_id: payment.id, redirect_url: `/mock-payment/${payment.id}` }, { status: 201 })
    }),
  ),
  // Dipanggil halaman pembayaran mock, meniru webhook gateway (idempoten).
  http.post(url('/webhooks/payment/mock'), async ({ request }) => {
    const body = await readBody(request)
    const db = load()
    const payment = db.payments.find((p) => p.id === body.payment_id)
    if (!payment) return fail(404, 'Pembayaran tidak ditemukan')
    if (payment.status === 'pending') {
      payment.status = body.status === 'paid' ? 'paid' : 'failed'
      if (payment.status === 'paid') {
        db.ledger.push({
          id: id(),
          user_id: payment.user_id,
          amount: payment.amount,
          type: 'topup',
          reference_id: payment.id,
          created_at: now(),
        })
      }
      save(db)
    }
    return HttpResponse.json({ status: payment.status })
  }),

  http.get(url('/pricing/containers'), authed(() => HttpResponse.json(PRICING))),
  http.get(
    url('/containers'),
    authed(({ db, userId }) => HttpResponse.json(db.containers.filter((c) => c.user_id === userId))),
  ),
  http.post(
    url('/containers'),
    authed(({ db, userId, body }) => {
      const name = String(body.name)
      const cpu = Number(body.cpu_limit)
      const mem = Number(body.mem_limit_mb)
      const hourly_cost = cpu * PRICING.cpu_hour + mem * PRICING.mem_mb_hour
      if (db.containers.some((c) => c.name === name)) return fail(409, 'Nama sudah dipakai')
      if (balanceOf(db, userId) < hourly_cost) return fail(402, 'Saldo tidak cukup. Topup dulu.')
      const container = {
        id: id(),
        user_id: userId,
        name,
        image: String(body.image),
        status: 'running' as const,
        cpu_limit: cpu,
        mem_limit_mb: mem,
        subdomain: `${name}.rakenlabs.test`,
        hourly_cost,
        started_at: now(),
        stopped_at: null,
      }
      db.containers.push(container)
      return HttpResponse.json(container, { status: 201 })
    }),
  ),
  http.get(
    url('/containers/:id'),
    authed((ctx) => {
      const container = findContainer(ctx)
      return container ? HttpResponse.json(container) : fail(404, 'Container tidak ditemukan')
    }),
  ),
  http.post(url('/containers/:id/start'), setStatus(true)),
  http.post(url('/containers/:id/stop'), setStatus(false)),
  http.delete(
    url('/containers/:id'),
    authed((ctx) => {
      const container = findContainer(ctx)
      if (!container) return fail(404, 'Container tidak ditemukan')
      ctx.db.containers.splice(ctx.db.containers.indexOf(container), 1)
      return new HttpResponse(null, { status: 204 })
    }),
  ),

  logs.addEventListener('connection', ({ client, params }) => {
    const find = () => load().containers.find((c) => c.id === params.id)
    const send = (log_line: string) => client.send(JSON.stringify({ log_line, created_at: now() }))
    send(`[mock] menyambung ke ${find()?.name ?? params.id}`)
    send(find()?.status === 'running' ? 'server listening on :3000' : 'container tidak berjalan')
    let n = 0
    const timer = setInterval(() => {
      if (find()?.status === 'running') send(`GET /health 200 (#${++n})`)
    }, 1500)
    client.addEventListener('close', () => clearInterval(timer))
  }),

  http.get(url('/ai/products'), authed(() => HttpResponse.json(PRODUCTS))),
  http.get(
    url('/ai/usage'),
    authed(({ db, userId }) => HttpResponse.json(db.usage.filter((u) => u.user_id === userId).reverse())),
  ),
  http.post(
    url('/ai/:productId/complete'),
    authed(({ db, userId, params, body }) => {
      const product = PRODUCTS.find((p) => p.id === params.productId)
      const prompt = String(body.prompt ?? '')
      if (!product || !prompt) return fail(400, 'Produk atau prompt tidak valid')
      const isImage = product.unit === 'per_image'
      const units_used = isImage ? 1 : Math.ceil(prompt.length / 4) + 50 // jumlah token
      const cost = isImage ? product.price_per_unit : Math.max(1, Math.ceil((units_used * product.price_per_unit) / 1000))
      if (balanceOf(db, userId) < cost) return fail(402, 'Saldo tidak cukup. Topup dulu.')
      const request_id = id()
      const created_at = now()
      db.usage.push({ id: id(), user_id: userId, ai_product_id: product.id, units_used, cost, request_id, created_at })
      db.ledger.push({ id: id(), user_id: userId, amount: -cost, type: 'ai_usage', reference_id: request_id, created_at })
      const svg = '<svg xmlns="http://www.w3.org/2000/svg" width="320" height="200"><rect width="320" height="200" fill="#6366f1"/><text x="160" y="105" fill="white" text-anchor="middle" font-family="sans-serif">gambar mock</text></svg>'
      const output = isImage
        ? `data:image/svg+xml,${encodeURIComponent(svg)}`
        : `Ini jawaban mock dari ${product.name} untuk: "${prompt}"`
      return HttpResponse.json({ request_id, output, units_used, cost })
    }),
  ),
]
