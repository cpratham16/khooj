import { useState } from 'react'
import {
  Activity, ChartColumn, FileChartColumn, Globe, Laptop, Menu,
  Network, Orbit, Radar, Search, X,
} from 'lucide-react'
import { Diagnostics } from './features/Diagnostics'
import { EmptySearch } from './features/EmptySearch'
import { useHealth } from './features/health'
import { StatusStrip } from './features/StatusStrip'

const plannedViews = [
  ['Crawls', Globe], ['Graph', Network], ['Site report', FileChartColumn],
  ['PageRank', Orbit], ['Benchmarks', ChartColumn],
] as const

type View = 'Search' | 'Diagnostics'

export function App() {
  const status = useHealth()
  const [view, setView] = useState<View>('Search')
  const [open, setOpen] = useState(false)

  function navigate(next: View) {
    setView(next)
    setOpen(false)
  }

  return (
    <div className="workspace">
      <aside>
        <div className="brand">
          <Radar size={32} aria-hidden /> Khooj
          <button className="toggle" aria-label="Navigation" aria-expanded={open}
            aria-controls="navigation" onClick={() => setOpen(!open)}>
            {open ? <X /> : <Menu />}
          </button>
        </div>
        <nav id="navigation" aria-label="Workspace" className={open ? 'open' : ''}>
          <button aria-current={view === 'Search' ? 'page' : undefined}
            onClick={() => navigate('Search')}><Search /> Search</button>
          <p className="eyebrow" id="planned">Coming soon</p>
          {plannedViews.map(([name, Icon]) => (
            <button key={name} disabled aria-describedby="planned"><Icon /> {name}</button>
          ))}
          <button className="diagnostics" aria-current={view === 'Diagnostics' ? 'page' : undefined}
            onClick={() => navigate('Diagnostics')}><Activity /> Diagnostics</button>
        </nav>
      </aside>
      <main>
        <header>
          <h1>{view}</h1>
          <span><Laptop size={18} /> Local workspace</span>
        </header>
        <StatusStrip health={status.health} />
        {view === 'Search' ? <EmptySearch /> : <Diagnostics {...status} />}
      </main>
    </div>
  )
}
