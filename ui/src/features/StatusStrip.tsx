import { Activity, CircleAlert, CircleCheck, CircleHelp, Unplug } from 'lucide-react'
import { labels, type Health } from './health'

export function StatusStrip({ health }: { health: Health }) {
  const { status } = health
  const Icon = { checking: Activity, ready: CircleCheck, offline: Unplug, degraded: CircleAlert, unknown: CircleHelp }[status]
  let message: string
  switch (status) {
    case 'checking': message = 'Checking local services…'; break
    case 'offline': message = 'API offline'; break
    case 'unknown': message = 'API online · Service status unknown'; break
    case 'ready': message = 'API online · All required services ready'; break
    case 'degraded': message = 'API online · ' + health.unavailable.map(key => labels[key]).join(', ') + ' unavailable'; break
  }
  return (
    <div className={'strip ' + status} role="status" aria-atomic="true">
      <Icon size={18} aria-hidden />
      <span>{message}</span>
    </div>
  )
}
