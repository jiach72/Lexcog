import assert from 'node:assert/strict'
import test from 'node:test'

import { unwrapDownloadResponse } from './downloadResponse.ts'

test('keeps a Blob that was already unwrapped by the axios response interceptor', async () => {
  const blob = new Blob(['hello'], { type: 'text/plain' })

  assert.equal(unwrapDownloadResponse(blob), blob)
})

test('unwraps raw axios responses when a caller bypasses the shared interceptor', async () => {
  const blob = new Blob(['hello'], { type: 'text/plain' })

  assert.equal(unwrapDownloadResponse({ data: blob }), blob)
})

test('rejects non-Blob download payloads with a stable error', async () => {
  assert.throws(
    () => unwrapDownloadResponse(undefined),
    /Invalid download response/,
  )
})
