import { ArrowRight, Search } from 'lucide-react'

export function EmptySearch() {
  return (
    <section className="search">
      <label htmlFor="query">Search your index</label>
      <div className="field">
        <Search aria-hidden />
        <input id="query" type="search" disabled placeholder="Search indexed pages"
          aria-describedby="empty" />
        <button disabled aria-label="Search"><ArrowRight /></button>
      </div>
      <div id="empty">
        <svg width="192" height="120" viewBox="0 0 192 120" fill="none" aria-hidden>
          <circle cx="96" cy="59" r="55" fill="#e6eeff" />
          <g stroke="#82a4ec" strokeWidth="2" strokeLinecap="round">
            <path d="M16 78h12m-6-6v12m132-58h10m-5-5v10M33 38h7m-3.5-3.5v7" />
            <rect x="55" y="26" width="57" height="74" rx="6" fill="#d2e1ff"
              transform="rotate(-12 83 63)" />
          </g>
          <g stroke="#1d4ed8" strokeWidth="2.5" strokeLinecap="round">
            <rect x="71" y="17" width="59" height="79" rx="6" fill="white" />
            <path d="M82 33h21m-21 12h36m-36 11h18M82 67h12" />
            <circle cx="123" cy="75" r="21" fill="#eff6ff" />
            <path d="M138 90l15 15" strokeWidth="7" />
            <path d="M113 75a10 10 0 0 1 10-10" stroke="#82a4ec" />
          </g>
        </svg>
        <h2>No pages indexed</h2>
        <p>Search will be available once your first crawl adds pages to the local index.</p>
      </div>
    </section>
  )
}
