import { renderToStaticMarkup } from 'react-dom/server'
import { expect, test } from 'vitest'
import { App } from './App'
import { Diagnostics } from './features/Diagnostics'
import { StatusStrip } from './features/StatusStrip'

test('the initial workspace explains why search is unavailable', () => {
  const html = renderToStaticMarkup(<App />)
  expect(html).toContain('No pages indexed')
  expect(html).toMatch(/<input[^>]*disabled/)
  expect(html).toContain('Diagnostics')
  expect(html).toContain('Checking local services')
})

test('the status strip distinguishes dependency loss from a stopped API', () => {
  const fault = { status: 'degraded' as const, unavailable: ['redis' as const] }
  expect(renderToStaticMarkup(<StatusStrip health={fault} />)).toContain('API online · Redis unavailable')
  expect(renderToStaticMarkup(<StatusStrip health={{ status: 'offline' }} />)).toContain('API offline')
  const diagnostics = renderToStaticMarkup(<Diagnostics health={fault} checking={false} refresh={() => {}} />)
  expect(diagnostics).toContain('Unavailable')
  expect(diagnostics.match(/>Ready</g)).toHaveLength(3)
})
