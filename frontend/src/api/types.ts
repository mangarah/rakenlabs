// Mengikuti skema PRD bagian 6. Bentuk respons yang tidak ada di PRD dicatat di CHANGELOG.md.
export type User = { id: string; email: string; name: string; role: string; created_at: string }
// Access token ada di cookie httpOnly, tidak pernah dipegang JavaScript.
export type Session = { refresh_token: string; user: User }
export type Wallet = { balance: number; currency: string }
export type LedgerEntry = {
  id: string
  amount: number
  type: 'topup' | 'container_billing' | 'ai_usage' | 'refund'
  reference_id: string
  created_at: string
}
export type TopupResponse = { payment_id: string; redirect_url: string }
export type Container = {
  id: string
  name: string
  image: string
  status: 'running' | 'stopped' | 'error'
  cpu_limit: number
  mem_limit_mb: number
  subdomain: string
  hourly_cost: number
  started_at: string | null
  stopped_at: string | null
}
export type NewContainer = Pick<Container, 'name' | 'image' | 'cpu_limit' | 'mem_limit_mb'>
export type LogLine = { log_line: string; created_at: string }
export type ContainerPricing = { cpu_hour: number; mem_mb_hour: number }
export type AiProduct = {
  id: string
  name: string
  provider: string
  unit: 'per_1k_token' | 'per_image'
  price_per_unit: number
  input_price_per_million: number
  output_price_per_million: number
  is_active: boolean
}
export type AiCompletion = { request_id: string; output: string; units_used: number; cost: number }
export type AiUsage = {
  id: string
  ai_product_id: string
  units_used: number
  cost: number
  request_id: string
  created_at: string
}
export type Chat = { id: string; title: string; ai_product_id: string | null; created_at: string; updated_at: string }
export type ChatMessage = {
  id: string
  chat_id: string
  role: 'user' | 'assistant'
  content: string
  units_used: number
  cost: number
  created_at: string
}
export type ApiKey = { id: string; name: string; prefix: string; created_at: string; last_used_at: string | null; revoked_at: string | null }
export type NewApiKey = Pick<ApiKey, 'id' | 'name' | 'prefix' | 'created_at'> & { key: string }
