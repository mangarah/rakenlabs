import { useEffect, useRef, useState } from 'react'
import { API_URL } from '../api/client'
import type { LogLine } from '../api/types'

const MAX_LINES = 500

function useContainerLogs(containerId: string, running: boolean) {
  const [lines, setLines] = useState<LogLine[]>([])
  const [connected, setConnected] = useState(false)
  const [reason, setReason] = useState('')

  useEffect(() => {
    let socket: WebSocket
    let retry: ReturnType<typeof setTimeout>
    let closed = false

    const connect = () => {
      const url = new URL(`${API_URL}/containers/${encodeURIComponent(containerId)}/logs`, window.location.href)
      url.protocol = url.protocol === 'https:' ? 'wss:' : 'ws:'
      // Cookie access token ikut otomatis di handshake.
      socket = new WebSocket(url)
      socket.onopen = () => {
        setLines([]) // server mengirim ulang riwayat tiap koneksi
        setConnected(true)
        setReason('')
      }
      socket.onmessage = (event) => {
        let line: LogLine
        try {
          line = JSON.parse(event.data)
        } catch {
          line = { log_line: String(event.data), created_at: new Date().toISOString() }
        }
        setLines((prev) => [...prev.slice(-(MAX_LINES - 1)), line])
      }
      socket.onclose = (event) => {
        if (closed) return
        setConnected(false)
        setReason(event.reason)
        // Backend menutup koneksi setelah riwayat container berhenti: jangan sambung ulang terus.
        if (running) retry = setTimeout(connect, 3000)
      }
    }

    connect()
    return () => {
      closed = true
      clearTimeout(retry)
      socket.close()
    }
  }, [containerId, running])

  return { lines, connected, reason }
}

export function LogViewer({ containerId, running }: { containerId: string; running: boolean }) {
  const { lines, connected, reason } = useContainerLogs(containerId, running)
  const box = useRef<HTMLPreElement>(null)
  const stick = useRef(true)

  useEffect(() => {
    if (stick.current && box.current) box.current.scrollTop = box.current.scrollHeight
  }, [lines])

  return (
    <div>
      <p role="status" className="mb-2 text-sm text-slate-500">
        {connected ? '● Tersambung' : `○ ${reason || (running ? 'Belum tersambung…' : 'Container tidak berjalan, menampilkan log terakhir')}`}
      </p>
      <pre
        ref={box}
        tabIndex={0}
        aria-label="Log container"
        onScroll={(e) => {
          const el = e.currentTarget
          stick.current = el.scrollHeight - el.scrollTop - el.clientHeight < 20
        }}
        className="h-80 overflow-auto rounded-md bg-slate-900 p-3 text-xs leading-5 text-slate-100"
      >
        {lines.length === 0 && 'Belum ada log.'}
        {lines.map((line, i) => (
          <div key={i}>
            <span className="text-slate-400">{new Date(line.created_at).toLocaleTimeString('id-ID')} </span>
            {line.log_line}
          </div>
        ))}
      </pre>
    </div>
  )
}
