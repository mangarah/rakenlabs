import { useQuery } from '@tanstack/react-query'
import { useState } from 'react'
import { Link } from 'react-router'
import { api, API_URL } from '../../api/client'
import type { AiProduct } from '../../api/types'
import { Card, CopyButton, secondaryClass } from '../../components/ui'

export function QuickStartPage() {
  const products = useQuery({ queryKey: ['ai', 'products'], queryFn: () => api<AiProduct[]>('/ai/products') })
  const [lang, setLang] = useState(0)
  const base = new URL(`${API_URL}/v1`, window.location.href).href
  const model = products.data?.[0]?.provider ?? 'NAMA_MODEL'
  const messages = '[{"role":"user","content":"Halo!"}]'

  const samples = [
    {
      name: 'cURL',
      code: `curl ${base}/chat/completions \\
  -H "Authorization: Bearer YOUR_API_KEY" \\
  -H "Content-Type: application/json" \\
  -d '{"model":"${model}","messages":${messages}}'`,
    },
    {
      name: 'Python',
      code: `from openai import OpenAI

client = OpenAI(base_url="${base}", api_key="YOUR_API_KEY")
res = client.chat.completions.create(
    model="${model}",
    messages=${messages},
)
print(res.choices[0].message.content)`,
    },
    {
      name: 'JavaScript',
      code: `const res = await fetch("${base}/chat/completions", {
  method: "POST",
  headers: {
    Authorization: "Bearer YOUR_API_KEY",
    "Content-Type": "application/json",
  },
  body: JSON.stringify({ model: "${model}", messages: ${messages} }),
});
const data = await res.json();
console.log(data.choices[0].message.content);`,
    },
    {
      name: 'Node.js',
      code: `import OpenAI from "openai";

const client = new OpenAI({ baseURL: "${base}", apiKey: "YOUR_API_KEY" });
const res = await client.chat.completions.create({
  model: "${model}",
  messages: ${messages},
});
console.log(res.choices[0].message.content);`,
    },
  ]
  const sample = samples[lang]

  return (
    <div className="space-y-4">
      <Card title="1. Base URL">
        <div className="flex flex-wrap items-center gap-2">
          <code className="rounded-md bg-slate-100 px-2 py-1 text-sm break-all">{base}</code>
          <CopyButton text={base} />
        </div>
      </Card>
      <Card title="2. Autentikasi">
        <p className="text-sm">
          <Link to="/ai/keys" className="text-accent underline">
            Buat API key
          </Link>
          , lalu kirim di header <code>Authorization: Bearer &lt;key&gt;</code>. Key hanya tampil sekali saat dibuat.
        </p>
      </Card>
      <Card title="3. Kirim request">
        <div className="mb-3 flex flex-wrap items-center gap-2" role="group" aria-label="Bahasa contoh">
          {samples.map((s, i) => (
            <button key={s.name} aria-pressed={i === lang} onClick={() => setLang(i)} className={`${secondaryClass} aria-pressed:border-indigo-600 aria-pressed:bg-accent-soft`}>
              {s.name}
            </button>
          ))}
          <span className="ml-auto">
            <CopyButton text={sample.code} />
          </span>
        </div>
        <pre className="overflow-x-auto rounded-md bg-slate-100 p-3 text-xs leading-5">{sample.code}</pre>
        <p className="mt-2 text-xs text-slate-500">Ganti YOUR_API_KEY dengan key Anda. Biaya dipotong dari saldo per request.</p>
      </Card>
      <Card title="Model tersedia">
        <ul className="flex flex-wrap gap-2 text-sm">
          {products.data?.map((p) => (
            <li key={p.id} className="rounded-full bg-slate-100 px-3 py-1">
              {p.provider}
            </li>
          ))}
        </ul>
        {products.data?.length === 0 && <p className="text-sm text-slate-500">Belum ada model aktif.</p>}
      </Card>
      <Card title="Sambung ke n8n">
        <ol className="list-decimal space-y-1 pl-5 text-sm">
          <li>Di n8n buat credential baru bertipe OpenAI.</li>
          <li>
            Isi API Key dengan key Rakenlabs dan Base URL dengan <code className="break-all">{base}</code>.
          </li>
          <li>Pakai node OpenAI Chat Model, lalu isi nama model secara manual (mis. {model}).</li>
        </ol>
      </Card>
    </div>
  )
}
