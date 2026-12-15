import { lazy, Suspense } from 'react'
import { Navigate, Route, Routes } from 'react-router'
import { Layout } from './components/Layout'
import { Loading } from './components/ui'
import { AiLayout } from './pages/ai/AiLayout'
import { ApiKeysPage } from './pages/ai/ApiKeysPage'
import { ChatPage } from './pages/ai/ChatPage'
import { ModelsPage } from './pages/ai/ModelsPage'
import { QuickStartPage } from './pages/ai/QuickStartPage'
import { UsagePage } from './pages/ai/UsagePage'
import { AuthPage } from './pages/AuthPage'
import { LegalPage } from './pages/LegalPage'
import { AplikasiPage } from './pages/AplikasiPage'
import { ResourcePage } from './pages/ResourcePage'
import { RESOURCES } from './pages/resources'
import { BelajarPage } from './pages/BelajarPage'
import { ContainerDetailPage } from './pages/ContainerDetailPage'
import { ContainersPage } from './pages/ContainersPage'
import { DashboardPage } from './pages/DashboardPage'
import { DeployPage } from './pages/DeployPage'
import { ContactPage, FaqPage, RefundPage, TermsPage } from './pages/LegalPages'
import { PaymentMockPage } from './pages/PaymentMockPage'
import { TopupPage } from './pages/TopupPage'

// Halaman "gateway sandbox" palsu, hanya ada saat mock aktif.
const MockPaymentPage =
  import.meta.env.VITE_USE_MOCKS === 'true' ? lazy(() => import('./mocks/MockPaymentPage')) : null

export function App() {
  return (
    <Routes>
      <Route path="/login" element={<AuthPage key="login" mode="login" />} />
      <Route path="/register" element={<AuthPage key="register" mode="register" />} />
      <Route path="/faq" element={<FaqPage />} />
      <Route path="/refund" element={<RefundPage />} />
      <Route path="/syarat-ketentuan" element={<TermsPage />} />
      <Route path="/kontak" element={<ContactPage />} />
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
      {(['faq', 'refund', 'syarat-ketentuan', 'kontak'] as const).map((s) => (
        <Route key={s} path={`/${s}`} element={<LegalPage slug={s} />} />
      ))}
      <Route element={<Layout />}>
        <Route path="/dashboard" element={<DashboardPage />} />
        <Route path="/topup" element={<TopupPage />} />
        <Route path="/obrolan/:chatId?" element={<ChatPage base="/obrolan" />} />
        <Route path="/ai" element={<AiLayout />}>
          <Route index element={<Navigate to="quick-start" replace />} />
          <Route path="quick-start" element={<QuickStartPage />} />
          <Route path="chat/:chatId?" element={<ChatPage base="/ai/chat" />} />
          <Route path="usage" element={<UsagePage />} />
          <Route path="models" element={<ModelsPage />} />
          <Route path="keys" element={<ApiKeysPage />} />
        </Route>
        <Route path="/pod" element={<ContainersPage />} />
        <Route path="/pod/new" element={<DeployPage />} />
        <Route path="/pod/:id" element={<ContainerDetailPage />} />
        <Route path="/belajar" element={<BelajarPage />} />
        <Route path="/aplikasi" element={<AplikasiPage />} />
        {RESOURCES.map((r) => (
          <Route key={r.kind} path={`/${r.kind}`} element={<ResourcePage config={r} />} />
        ))}
      </Route>
      <Route path="*" element={<Navigate to="/dashboard" replace />} />
    </Routes>
  )
}
