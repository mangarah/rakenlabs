import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import { BrowserRouter } from 'react-router'
import { ApiError } from './api/client'
import { getSession, subscribeSession } from './api/session'
import { App } from './App'
import './index.css'

const queryClient = new QueryClient({
  defaultOptions: {
    // 4xx tidak akan berubah kalau diulang.
    queries: { retry: (count, error) => !(error instanceof ApiError && error.status < 500) && count < 2 },
  },
})

// Buang cache saat akun berganti, supaya data user lama tidak tampil ke user berikutnya.
let userId = getSession()?.user.id
subscribeSession(() => {
  const next = getSession()?.user.id
  if (next !== userId) queryClient.clear()
  userId = next
})

async function start() {
  if (import.meta.env.VITE_USE_MOCKS === 'true') {
    const { worker } = await import('./mocks/browser')
    await worker.start({ onUnhandledFrame: 'bypass' })
  }
  createRoot(document.getElementById('root')!).render(
    <StrictMode>
      <QueryClientProvider client={queryClient}>
        <BrowserRouter>
          <App />
        </BrowserRouter>
      </QueryClientProvider>
    </StrictMode>,
  )
}

start()
