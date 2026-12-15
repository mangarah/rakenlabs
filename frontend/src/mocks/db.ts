// "Database" mock, disimpan di localStorage supaya bertahan setelah redirect pembayaran.
import type { AiProduct, AiUsage, ApiKey, Chat, ChatMessage, Container, LedgerEntry, User } from '../api/types'

export type Payment = { id: string; user_id: string; amount: number; status: 'pending' | 'paid' | 'failed' }
type Db = {
  users: User[]
  revoked: string[]
  ledger: (LedgerEntry & { user_id: string })[]
  payments: Payment[]
  containers: (Container & { user_id: string })[]
  usage: (AiUsage & { user_id: string })[]
  chats: (Chat & { user_id: string })[]
  messages: ChatMessage[]
  apiKeys: (ApiKey & { user_id: string })[]
  resources: Record<string, ({ id: string; user_id: string; status: string; created_at: string } & Record<string, string>)[]>
}

const KEY = 'rakenlabs.mockdb'
export const PRICING = { cpu_hour: 1000, mem_mb_hour: 1 } // default backend
export const PRODUCTS: AiProduct[] = [
  { id: 'chat-mini', name: 'Chat Mini', provider: 'qwen', unit: 'per_1k_token', price_per_unit: 25, input_price_per_million: 25000, output_price_per_million: 100000, is_active: true },
  { id: 'chat-pro', name: 'Chat Pro', provider: 'llama', unit: 'per_1k_token', price_per_unit: 120, input_price_per_million: 120000, output_price_per_million: 480000, is_active: true },
  { id: 'image-gen', name: 'Image Gen', provider: 'sdxl', unit: 'per_image', price_per_unit: 500, input_price_per_million: 0, output_price_per_million: 0, is_active: true },
]

export const id = () => crypto.randomUUID()
export const now = () => new Date().toISOString()

function seed(): Db {
  const user: User = { id: 'demo', email: 'demo@rakenlabs.test', name: 'Demo', role: 'user', created_at: now() }
  return {
    users: [user],
    revoked: [],
    ledger: [{ id: id(), user_id: user.id, amount: 100_000, type: 'topup', reference_id: 'seed', created_at: now() }],
    payments: [],
    containers: [
      {
        id: 'demo-bot',
        user_id: user.id,
        name: 'bot-crm',
        image: 'node:20-alpine',
        status: 'running',
        cpu_limit: 0.5,
        mem_limit_mb: 512,
        subdomain: 'bot-crm.rakenlabs.test',
        hourly_cost: 1012,
        started_at: now(),
        stopped_at: null,
      },
    ],
    usage: [],
    chats: [],
    messages: [],
    apiKeys: [],
    resources: {},
  }
}

export function load(): Db {
  const saved = localStorage.getItem(KEY)
  // Data lama (sebelum ada chat/API key) tidak punya field baru.
  const db = saved ? (JSON.parse(saved) as Db) : seed()
  return { ...db, chats: db.chats ?? [], messages: db.messages ?? [], apiKeys: db.apiKeys ?? [], resources: db.resources ?? {} }
}

export const save = (db: Db) => localStorage.setItem(KEY, JSON.stringify(db))

/** Saldo = jumlah ledger (PRD bagian 5), bukan angka yang ditimpa. */
export const balanceOf = (db: Db, userId: string) =>
  db.ledger.filter((e) => e.user_id === userId).reduce((sum, e) => sum + e.amount, 0)
