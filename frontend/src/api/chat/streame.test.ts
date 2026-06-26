import assert from 'node:assert/strict'
import test from 'node:test'

import { isStaleTenantHeaderStreamResponse } from './staleTenantHeader.ts'

function jsonResponse(status: number, body: unknown): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json' },
  })
}

test('detects stale tenant header errors on SSE open', async () => {
  const response = jsonResponse(403, {
    error: 'Forbidden: insufficient permissions to access target tenant',
  })

  assert.equal(await isStaleTenantHeaderStreamResponse(response), true)
})

test('does not treat ordinary system-admin 403 as stale tenant header', async () => {
  const response = jsonResponse(403, {
    error: 'Forbidden: system administrator required',
  })

  assert.equal(await isStaleTenantHeaderStreamResponse(response), false)
})

test('does not treat non-403 responses as stale tenant header', async () => {
  const response = jsonResponse(401, {
    error: 'Unauthorized',
  })

  assert.equal(await isStaleTenantHeaderStreamResponse(response), false)
})
