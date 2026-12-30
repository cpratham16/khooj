import { useEffect, useState } from 'react'

export const labels = {
  postgres: 'PostgreSQL',
  redis: 'Redis',
  kafka: 'Kafka',
  controls: 'Local controls',
} as const

type Service = keyof typeof labels
export const services = Object.keys(labels) as Service[]
type Readiness = { status: 'ready' | 'degraded', unavailable: Service[] }
export type Health = Readiness | { status: 'checking' | 'offline' | 'unknown' }

export function parseReadiness(code: number, data: unknown): Readiness | null {
  if (!data || typeof data !== 'object' || !('status' in data) || !('unavailable' in data)) return null
  const { status, unavailable } = data
  if (!Array.isArray(unavailable) || unavailable.length > services.length ||
      !unavailable.every(name => services.includes(name)) ||
      new Set(unavailable).size !== unavailable.length) return null
  if (code === 200 && status === 'ready' && unavailable.length === 0) return { status, unavailable }
  if (code === 503 && status === 'degraded' && unavailable.length > 0) return { status, unavailable }
  return null
}

async function probe(path: 'live' | 'ready', signal: AbortSignal) {
  try {
    const response = await fetch('/api/v1/' + path, { signal, cache: 'no-store', redirect: 'error' })
    return { code: response.status, data: await response.json() }
  } catch {
    return null
  }
}

export async function readHealth(signal: AbortSignal): Promise<Health> {
  const [live, ready] = await Promise.all([probe('live', signal), probe('ready', signal)])
  if (live?.code !== 200 || live.data?.status !== 'ok') return { status: 'offline' }
  return (ready && parseReadiness(ready.code, ready.data)) ?? { status: 'unknown' }
}

export function useHealth() {
  const [health, setHealth] = useState<Health>({ status: 'checking' })
  const [checking, setChecking] = useState(true)
  const [attempt, setAttempt] = useState(0)

  useEffect(() => {
    const controller = new AbortController()
    let timer: number
    async function refresh() {
      setChecking(true)
      const signal = AbortSignal.any([controller.signal, AbortSignal.timeout(4500)])
      const next = await readHealth(signal)
      if (controller.signal.aborted) return
      setHealth(next)
      setChecking(false)
      timer = window.setTimeout(refresh, 10000)
    }
    void refresh()
    return () => {
      controller.abort()
      window.clearTimeout(timer)
    }
  }, [attempt])

  return { health, checking, refresh: () => setAttempt(value => value + 1) }
}
