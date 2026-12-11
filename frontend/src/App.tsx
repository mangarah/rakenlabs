import { lazy, Suspense } from 'react'
import { Navigate, NavLink, Outlet, Route, Routes } from 'react-router'
import { api } from './api/client'
import { getSession, setSession, useSession } from './api/session'
import { Loading, secondaryClass } from './components/ui'
import { AiPage } from './pages/AiPage'
import { AuthPage } from './pages/AuthPage'
import { ContainerDetailPage } from './pages/ContainerDetailPage'
import { ContainersPage } from './pages/ContainersPage'
import { DashboardPage } from './pages/DashboardPage'
import { DeployPage } from './pages/DeployPage'
import { PaymentMockPage } from './pages/PaymentMockPage'

// Halaman "gateway sandbox" palsu, hanya ada saat mock aktif.
const MockPaymentPage =
  import.meta.env.VITE_USE_MOCKS === 'true' ? lazy(() => import('./mocks/MockPaymentPage')) : null

function logout() {
  const session = getSession()
  if (session) {
    // Best effort: sesi lokal tetap dibuang walau server tidak terjangkau.
    api('/auth/logout', { method: 'POST', body: { refresh_token: session.refresh_token } }).catch(() => {})
  }
  setSession(null)
}

function ProtectedLayout() {
  const session = useSession()
  if (!session) return <Navigate to="/login" replace />

  const link = ({ isActive }: { isActive: boolean }) =>
    `rounded-md px-3 py-1.5 text-sm font-medium ${isActive ? 'bg-indigo-50 text-indigo-700' : 'hover:bg-slate-100'}`

  return (
    <>
      <header className="border-b border-slate-200 bg-white">
        <nav className="mx-auto flex max-w-5xl flex-wrap items-center gap-2 px-4 py-3">
          <span className="mr-4 font-bold">Rakenlabs</span>
          <NavLink to="/dashboard" className={link}>
            Dashboard
          </NavLink>
          <NavLink to="/containers" className={link}>
            Container
          </NavLink>
          <NavLink to="/ai" className={link}>
            Marketplace AI
          </NavLink>
          <span className="ml-auto text-sm text-slate-500">{session.user.email}</span>
          <button className={secondaryClass} onClick={logout}>
            Keluar
          </button>
        </nav>
      </header>
      <main className="mx-auto max-w-5xl px-4 py-6">
        <Outlet />
      </main>
    </>
  )
}

export function App() {
  return (
    <Routes>
      <Route path="/login" element={<AuthPage key="login" mode="login" />} />
      <Route path="/register" element={<AuthPage key="register" mode="register" />} />
      {/* Tujuan redirect provider mock milik backend (tanpa server key Midtrans). */}
      <Route path="/payment/mock/:paymentId" element={<PaymentMockPage />} />
      {MockPaymentPage && (
        <Route
          path="/mock-payment/:paymentId"
          element={
            <Suspense fallback={<Loading />}>
              <MockPaymentPage />
            </Suspense>
          }
        />
      )}
      <Route element={<ProtectedLayout />}>
        <Route path="/dashboard" element={<DashboardPage />} />
        <Route path="/containers" element={<ContainersPage />} />
        <Route path="/containers/new" element={<DeployPage />} />
        <Route path="/containers/:id" element={<ContainerDetailPage />} />
        <Route path="/ai" element={<AiPage />} />
      </Route>
      <Route path="*" element={<Navigate to="/dashboard" replace />} />
    </Routes>
  )
}
