import { setupServer } from 'msw/node'
import { afterAll, beforeAll, beforeEach, expect, test, vi } from 'vitest'

// Node tidak punya localStorage/origin: sediakan sebelum modul aplikasi di-import.
const store = new Map<string, string>()
vi.stubGlobal('localStorage', {
  getItem: (k: string) => store.get(k) ?? null,
  setItem: (k: string, v: string) => store.set(k, v),
  removeItem: (k: string) => store.delete(k),
})
vi.stubEnv('VITE_API_URL', 'http://api.test')

const { api } = await import('./client')
const { getSession, setSession } = await import('./session')
const { handlers } = await import('../mocks/handlers')
const server = setupServer(...handlers)

// Node tidak punya cookie jar: tiru browser, cookie hanya jalan dengan credentials: 'include'.
let jar = ''
beforeAll(() => {
  server.listen({ onUnhandledFrame: 'error' })
  const intercepted = globalThis.fetch
  vi.stubGlobal('fetch', async (input: string, init?: RequestInit) => {
    const include = init?.credentials === 'include'
    const headers = new Headers(init?.headers)
    if (include && jar) headers.set('Cookie', jar)
    const res = await intercepted(input, { ...init, headers })
    const setCookie = res.headers.get('set-cookie')
    if (include && setCookie) jar = setCookie.split(';')[0]
    return res
  })
})
afterAll(() => server.close())
beforeEach(() => {
  store.clear()
  jar = ''
})

const login = async () =>
  setSession(await api('/auth/login', { method: 'POST', body: { email: 'demo@rakenlabs.test', password: 'password123' } }))
const balance = async () => (await api<{ balance: number }>('/wallet')).balance
const expire = () => (jar = 'access_token=access.demo.0')

test('access token kedaluwarsa: satu refresh untuk request paralel', async () => {
  await login()
  expire()
  // Mock merotasi refresh token, jadi refresh ganda akan menendang sesi.
  await expect(Promise.all([balance(), balance(), balance()])).resolves.toEqual([100_000, 100_000, 100_000])
  expect(getSession()).not.toBeNull()
})

test('access token hanya di cookie, tidak pernah di localStorage', async () => {
  await login()
  expect(jar).toMatch(/^access_token=access\.demo\./)
  // Backend lama masih mengirim access_token di body: harus dibuang.
  setSession({ ...getSession()!, access_token: 'bocor' } as never)
  expect([...store.values()].join()).not.toMatch(/access|bocor/)
})

test('refresh token ditolak: sesi dibuang', async () => {
  await login()
  expire()
  setSession({ ...getSession()!, refresh_token: 'rusak' })
  await expect(balance()).rejects.toMatchObject({ status: 401 })
  expect(getSession()).toBeNull()
})

test('topup hanya menambah saldo sekali walau webhook ganda', async () => {
  await login()
  const { payment_id } = await api<{ payment_id: string }>('/wallet/topup', { method: 'POST', body: { amount: 50_000 } })
  expect(await balance()).toBe(100_000)
  for (let i = 0; i < 2; i++) {
    await api('/webhooks/payment/mock', { method: 'POST', body: { payment_id, status: 'paid' } })
  }
  expect(await balance()).toBe(150_000)
})

test('deploy, stop, hapus, dan pemakaian AI memotong saldo', async () => {
  await login()
  const body = { name: 'web', image: 'nginx:alpine', cpu_limit: 1, mem_limit_mb: 1024 }
  const created = await api<{ id: string; hourly_cost: number }>('/containers', { method: 'POST', body })
  expect(created.hourly_cost).toBe(2024)
  await expect(api(`/containers/${created.id}/stop`, { method: 'POST' })).resolves.toMatchObject({ status: 'stopped' })
  await expect(api(`/containers/${created.id}`, { method: 'DELETE' })).resolves.toBeUndefined()
  await expect(api(`/containers/${created.id}`)).rejects.toMatchObject({ status: 404 })

  const { cost } = await api<{ cost: number }>('/ai/image-gen/complete', { method: 'POST', body: { prompt: 'kucing' } })
  expect(await balance()).toBe(100_000 - cost)
  await expect(api('/ai/usage')).resolves.toHaveLength(1)
})

test('chat memotong saldo dan tersimpan; API key tampil sekali dan bisa dicabut', async () => {
  await login()
  const chat = await api<{ id: string }>('/ai/chats', { method: 'POST', body: {} })
  const sent = await api<{ message: { cost: number; role: string }; chat: { title: string } }>(`/ai/chats/${chat.id}/messages`, { method: 'POST', body: { prompt: 'halo dunia' } })
  expect(sent.chat.title).toBe('halo dunia')
  expect(await balance()).toBe(100_000 - sent.message.cost)
  await expect(api<{ messages: unknown[] }>(`/ai/chats/${chat.id}`)).resolves.toMatchObject({ messages: [{ role: 'user' }, { role: 'assistant' }] })

  const created = await api<{ id: string; key: string }>('/api-keys', { method: 'POST', body: { name: 'n8n' } })
  expect(created.key).toMatch(/^rl_/)
  expect(JSON.stringify(await api('/api-keys'))).not.toContain(created.key)
  await api(`/api-keys/${created.id}`, { method: 'DELETE' })
  await expect(api('/api-keys')).resolves.toMatchObject([{ name: 'n8n', revoked_at: expect.any(String) }])
})
