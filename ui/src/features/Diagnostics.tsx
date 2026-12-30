import { useState } from 'react'
import { RefreshCw } from 'lucide-react'

const messages = {
  idle: 'Check whether the local API is running.',
  checking: 'Checking the local API…',
  online: 'The local API is responding.',
  offline: 'The local API is unavailable. Start it with go run ./cmd/api and try again.',
}

export function Diagnostics() {
  const [status, setStatus] = useState<keyof typeof messages>('idle')

  async function checkHealth() {
    setStatus('checking')
    try {
      const response = await fetch('/api/v1/health', { signal: AbortSignal.timeout(5000) })
      const ok = response.ok && (await response.json()).status === 'ok'
      setStatus(ok ? 'online' : 'offline')
    } catch {
      setStatus('offline')
    }
  }

  return (
    <section className="panel">
      <h2>API connection</h2>
      <p role="status" className={status}>{messages[status]}</p>
      <button className="check" onClick={checkHealth} disabled={status === 'checking'}>
        <RefreshCw size={18} /> Check connection
      </button>
    </section>
  )
}
