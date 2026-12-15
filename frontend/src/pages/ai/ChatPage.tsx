import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { useDeferredValue, useEffect, useRef, useState, type FormEvent } from 'react'
import { Link, useNavigate, useParams } from 'react-router'
import { api } from '../../api/client'
import type { AiProduct, Chat, ChatMessage } from '../../api/types'
import { buttonClass, Card, Empty, ErrorText, inputClass } from '../../components/ui'
import { formatMoney } from '../../format'

const enc = encodeURIComponent

// Dipakai di menu Obrolan dan tab AI > Chat; base = prefix rute.
export function ChatPage({ base }: { base: string }) {
  const { chatId } = useParams()
  const navigate = useNavigate()
  const queryClient = useQueryClient()
  const [search, setSearch] = useState('')
  const q = useDeferredValue(search)
  const [prompt, setPrompt] = useState('')
  const [productId, setProductId] = useState('')
  const end = useRef<HTMLDivElement>(null)

  const chats = useQuery({ queryKey: ['chats', q], queryFn: () => api<Chat[]>(`/ai/chats?q=${enc(q)}`) })
  const products = useQuery({ queryKey: ['ai', 'products'], queryFn: () => api<AiProduct[]>('/ai/products') })
  const detail = useQuery({
    queryKey: ['chat', chatId],
    enabled: !!chatId,
    queryFn: () => api<{ chat: Chat; messages: ChatMessage[] }>(`/ai/chats/${enc(chatId!)}`),
  })

  const send = useMutation({
    mutationFn: async (text: string) => {
      let id = chatId
      if (!id) {
        const chat = await api<Chat>('/ai/chats', { method: 'POST', body: { ai_product_id: productId || products.data?.[0]?.id } })
        id = chat.id
        navigate(`${base}/${enc(id)}`)
      }
      return api(`/ai/chats/${enc(id)}/messages`, { method: 'POST', body: { prompt: text } })
    },
    onSuccess: () => setPrompt(''),
    onSettled: () => {
      for (const key of ['chats', 'chat', 'wallet', 'ai']) queryClient.invalidateQueries({ queryKey: [key] })
    },
  })
  const remove = useMutation({
    mutationFn: (id: string) => api(`/ai/chats/${enc(id)}`, { method: 'DELETE' }),
    onSuccess: (_, id) => {
      queryClient.invalidateQueries({ queryKey: ['chats'] })
      if (id === chatId) navigate(base)
    },
  })

  const messages = detail.data?.messages ?? []
  useEffect(() => {
    end.current?.scrollIntoView({ block: 'end' })
  }, [messages.length, send.isPending])

  const submit = (e: FormEvent) => {
    e.preventDefault()
    if (prompt.trim() && !send.isPending) send.mutate(prompt)
  }
  const modelName = products.data?.find((p) => p.id === (detail.data?.chat.ai_product_id ?? undefined))?.name

  return (
    <div className="grid gap-4 md:grid-cols-[16rem_1fr]">
      <Card>
        <Link to={base} className={`${buttonClass} block text-center`}>
          Percakapan baru
        </Link>
        <input
          type="search"
          aria-label="Cari percakapan"
          placeholder="Cari judul…"
          value={search}
          onChange={(e) => setSearch(e.target.value)}
          className={inputClass}
        />
        <ErrorText error={chats.error} />
        <ErrorText error={remove.error} />
        {chats.data?.length === 0 && <div className="mt-3"><Empty>Belum ada percakapan.</Empty></div>}
        <ul className="mt-3 max-h-60 space-y-1 overflow-y-auto md:max-h-[55vh]">
          {chats.data?.map((c) => (
            <li key={c.id} className="flex items-center gap-1">
              <Link
                to={`${base}/${enc(c.id)}`}
                aria-current={c.id === chatId ? 'page' : undefined}
                className="min-w-0 flex-1 truncate rounded-xl px-2 py-1.5 text-sm hover:bg-slate-100 aria-[current=page]:bg-accent-soft aria-[current=page]:text-accent"
              >
                {c.title || 'Percakapan baru'}
              </Link>
              <button
                aria-label={`Hapus percakapan ${c.title}`}
                className="rounded-xl px-2 py-1 text-sm text-danger hover:bg-slate-100"
                onClick={() => window.confirm('Hapus percakapan ini?') && remove.mutate(c.id)}
              >
                ✕
              </button>
            </li>
          ))}
        </ul>
      </Card>

      <Card>
        <div className="mb-3 flex flex-wrap items-center gap-2 text-sm">
          <span className="text-slate-500">Model</span>
          {chatId ? (
            <strong>{modelName ?? 'Bawaan'}</strong>
          ) : (
            <select aria-label="Model" value={productId} onChange={(e) => setProductId(e.target.value)} className={`${inputClass} mt-0 w-auto`}>
              {products.data?.map((p) => (
                <option key={p.id} value={p.id}>
                  {p.name}
                </option>
              ))}
            </select>
          )}
        </div>
        <div role="log" aria-live="polite" className="h-[50vh] space-y-3 overflow-y-auto rounded-xl bg-slate-50 p-3">
          {detail.isError && <ErrorText error={detail.error} />}
          {!chatId && !send.isPending && <Empty>Mulai percakapan dengan mengetik pesan di bawah.</Empty>}
          {messages.map((m) => (
            <Bubble key={m.id} role={m.role} text={m.content} meta={m.role === 'assistant' ? `${m.units_used.toLocaleString('id-ID')} token · ${formatMoney(m.cost)}` : undefined} />
          ))}
          {send.isPending && <Bubble role="user" text={send.variables} />}
          {send.isPending && <p className="text-sm text-slate-500">Model sedang menjawab…</p>}
          <div ref={end} />
        </div>
        <form onSubmit={submit} className="mt-3 space-y-2">
          <textarea
            aria-label="Pesan"
            rows={3}
            required
            maxLength={4000}
            value={prompt}
            onChange={(e) => setPrompt(e.target.value)}
            onKeyDown={(e) => {
              if (e.key === 'Enter' && !e.shiftKey && !e.nativeEvent.isComposing) submit(e)
            }}
            className={inputClass}
          />
          <ErrorText error={send.error} />
          <div className="flex items-center justify-between">
            <span className="text-xs text-slate-500">Enter kirim · Shift+Enter baris baru · saldo terpotong per balasan</span>
            <button className={buttonClass} disabled={send.isPending}>
              Kirim
            </button>
          </div>
        </form>
      </Card>
    </div>
  )
}

function Bubble({ role, text, meta }: { role: string; text: string; meta?: string }) {
  const mine = role === 'user'
  return (
    <div className={mine ? 'flex justify-end' : 'flex'}>
      <div className={`max-w-[85%] rounded-2xl px-3.5 py-2 text-sm ${mine ? 'bg-primary text-on-primary' : 'border border-slate-200 bg-surface'}`}>
        {/* Teks polos: keluaran model tidak dirender sebagai HTML/markdown. */}
        <p className="whitespace-pre-wrap">{text}</p>
        {meta && <p className="mt-1 text-xs text-slate-500">{meta}</p>}
      </div>
    </div>
  )
}
