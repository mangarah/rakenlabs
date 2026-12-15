import { Card } from '../components/ui'
import { TopupForm } from './DashboardPage'

export function TopupPage() {
  return (
    <div className="max-w-lg space-y-4">
      <h1 className="text-xl font-bold">Topup saldo</h1>
      <Card>
        <TopupForm />
      </Card>
    </div>
  )
}
