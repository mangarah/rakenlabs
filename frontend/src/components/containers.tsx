import { useMutation, useQueryClient } from '@tanstack/react-query'
import { api } from '../api/client'
import type { Container } from '../api/types'
import { ErrorText, secondaryClass } from './ui'

const statusStyle = {
  running: 'bg-green-100 text-green-800',
  stopped: 'bg-slate-200 text-slate-700',
  error: 'bg-red-100 text-red-800',
}

export const StatusBadge = ({ status }: { status: Container['status'] }) => (
  <span className={`rounded-full px-2 py-0.5 text-xs font-medium ${statusStyle[status]}`}>{status}</span>
)

export function ContainerActions({ container, onDeleted }: { container: Container; onDeleted?: () => void }) {
  const queryClient = useQueryClient()
  const action = useMutation({
    mutationFn: (kind: 'start' | 'stop' | 'delete') => {
      const path = `/containers/${encodeURIComponent(container.id)}`
      return kind === 'delete' ? api(path, { method: 'DELETE' }) : api(`${path}/${kind}`, { method: 'POST' })
    },
    onSuccess: async (_, kind) => {
      if (kind === 'delete') {
        onDeleted?.()
        queryClient.removeQueries({ queryKey: ['containers', container.id] })
      }
      await queryClient.invalidateQueries({ queryKey: ['containers'] })
    },
  })

  return (
    <div className="space-y-2">
      <div className="flex gap-2">
        {container.status === 'running' ? (
          <button className={secondaryClass} disabled={action.isPending} onClick={() => action.mutate('stop')}>
            Stop
          </button>
        ) : (
          <button className={secondaryClass} disabled={action.isPending} onClick={() => action.mutate('start')}>
            Start
          </button>
        )}
        <button
          className={`${secondaryClass} text-red-700`}
          disabled={action.isPending}
          onClick={() => {
            if (window.confirm(`Hapus container "${container.name}"? Tindakan ini tidak bisa dibatalkan.`)) {
              action.mutate('delete')
            }
          }}
        >
          Hapus
        </button>
      </div>
      <ErrorText error={action.error} />
    </div>
  )
}
