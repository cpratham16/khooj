import { CircleAlert, CircleCheck, CircleHelp, RefreshCw } from 'lucide-react'
import { labels, services, type Health } from './health'

const messages = {
  checking: 'Checking the API and its dependencies…',
  ready: 'The local API is responding. All checks passed.',
  degraded: 'Check the unavailable services below. Khooj checks again automatically.',
  offline: 'The local API is unavailable. Start it with go run ./cmd/api.',
  unknown: 'The API is responding, but its readiness check did not return a valid result.',
}

type Props = { health: Health, checking: boolean, refresh: () => void }

export function Diagnostics({ health, checking, refresh }: Props) {
  const failed = 'unavailable' in health ? health.unavailable : null
  return (
    <section className="panel">
      <h2>Service health</h2>
      <p>{messages[health.status]}</p>
      <ul className="services">
        {services.map(name => {
          const down = failed?.includes(name)
          const Icon = !failed ? CircleHelp : down ? CircleAlert : CircleCheck
          return (
            <li key={name}>
              {labels[name]}
              <span className={!failed ? 'unknown' : down ? 'degraded' : 'online'}>
                <Icon size={16} aria-hidden />{!failed ? 'Unknown' : down ? 'Unavailable' : 'Ready'}
              </span>
            </li>
          )
        })}
      </ul>
      {failed?.includes('controls') && <p>Run <code>go run ./cmd/setup</code> and restart the API.</p>}
      <button className="check" onClick={refresh} disabled={checking}>
        <RefreshCw size={18} aria-hidden /> {checking ? 'Checking…' : 'Check connection'}
      </button>
    </section>
  )
}
