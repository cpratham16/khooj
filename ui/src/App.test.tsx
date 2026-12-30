import { renderToStaticMarkup } from 'react-dom/server'
import { expect, test } from 'vitest'
import { App } from './App'

test('the initial workspace explains why search is unavailable', () => {
  const html = renderToStaticMarkup(<App />)
  expect(html).toContain('No pages indexed')
  expect(html).toMatch(/<input[^>]*disabled/)
  expect(html).toContain('Diagnostics')
})
