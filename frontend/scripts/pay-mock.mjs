// Dev only: kirim webhook "paid" bertanda tangan ke provider mock backend.
import { createHmac } from 'node:crypto'

const [id, status = 'paid'] = process.argv.slice(2)
if (!id) throw new Error('Pakai: node scripts/pay-mock.mjs <payment_id> [paid|failed]')

const secret = process.env.JWT_SECRET || 'dev-insecure-secret-change-me' // default backend
const backend = process.env.BACKEND_URL || 'http://localhost:8080'
const body = JSON.stringify({ provider_ref: id, status })
const res = await fetch(`${backend}/webhooks/payment/midtrans`, {
  method: 'POST',
  headers: { 'Content-Type': 'application/json', 'X-Mock-Signature': createHmac('sha256', secret).update(body).digest('hex') },
  body,
})
console.log(res.status, await res.text())
process.exit(res.ok ? 0 : 1)
