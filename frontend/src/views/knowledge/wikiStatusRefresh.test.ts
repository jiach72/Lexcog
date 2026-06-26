import assert from 'node:assert/strict'
import test from 'node:test'

import {
  isKnowledgeParseInFlight,
  isKnowledgePostProcessing,
  isKnowledgePrimaryParseInFlight,
  shouldRefreshWikiStatusAfterKnowledgePoll,
} from './wikiStatusRefresh.ts'

test('refreshes wiki status when a polled document leaves an in-flight state', () => {
  assert.equal(
    shouldRefreshWikiStatusAfterKnowledgePoll(
      { parse_status: 'finalizing', summary_status: 'processing' },
      { parse_status: 'completed', summary_status: 'completed' },
    ),
    true,
  )
})

test('does not refresh wiki status for ordinary in-flight polling updates', () => {
  assert.equal(
    shouldRefreshWikiStatusAfterKnowledgePoll(
      { parse_status: 'pending' },
      { parse_status: 'processing' },
    ),
    false,
  )
})

test('distinguishes primary parsing from background post-processing', () => {
  assert.equal(isKnowledgePrimaryParseInFlight('pending'), true)
  assert.equal(isKnowledgePrimaryParseInFlight('processing'), true)
  assert.equal(isKnowledgePrimaryParseInFlight('finalizing'), false)

  assert.equal(isKnowledgePostProcessing('finalizing'), true)
  assert.equal(isKnowledgePostProcessing('processing'), false)

  assert.equal(isKnowledgeParseInFlight('finalizing'), true)
})
