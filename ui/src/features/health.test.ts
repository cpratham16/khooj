import { afterEach, expect, test, vi } from 'vitest'
import { parseReadiness, readHealth } from './health'

afterEach(() => { vi.unstubAllGlobals() })

test('accepts only consistent, known readiness data', () => {
  const ready = { status: 'ready', unavailable: [] }
  const down = { status: 'degraded', unavailable: ['redis', 'kafka'] }
  expect(parseReadiness(200, ready)).toEqual(ready)
  expect(parseReadiness(503, down)).toEqual(down)
  expect(parseReadiness(503, ready)).toBeNull()
  expect(parseReadiness(200, down)).toBeNull()
  expect(parseReadiness(503, { status: 'degraded', unavailable: ['unknown'] })).toBeNull()
  expect(parseReadiness(503, { status: 'degraded', unavailable: [] })).toBeNull()
  expect(parseReadiness(200, null)).toBeNull()
})

test('a missing readiness response leaves an online API in an unknown state', async () => {
  const request = vi.fn().mockResolvedValueOnce(Response.json({ status: 'ok' })).mockRejectedValueOnce(new Error())
  vi.stubGlobal('fetch', request)
  expect(await readHealth(new AbortController().signal)).toEqual({ status: 'unknown' })
  expect(request.mock.calls.map(call => call[0])).toEqual(['/api/v1/live', '/api/v1/ready'])
})

test('a failed liveness check cannot be hidden by a successful readiness result', async () => {
  vi.stubGlobal('fetch', vi.fn().mockRejectedValueOnce(new Error())
    .mockResolvedValueOnce(Response.json({ status: 'ready', unavailable: [] })))
  expect(await readHealth(new AbortController().signal)).toEqual({ status: 'offline' })
})
