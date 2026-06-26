import assert from 'node:assert/strict'
import test from 'node:test'

import { sectionsToLoadForTab, useLexOpsWorkspace } from './useLexOpsWorkspace.ts'

function deferred<T>() {
  let resolve!: (value: T | PromiseLike<T>) => void
  let reject!: (reason?: unknown) => void
  const promise = new Promise<T>((res, rej) => {
    resolve = res
    reject = rej
  })
  return { promise, resolve, reject }
}

type DeferredCall = {
  promise: Promise<boolean | void>
  resolve: (value: boolean | void | PromiseLike<boolean | void>) => void
  reject: (reason?: unknown) => void
}

function flush() {
  return new Promise<void>((resolve) => setImmediate(resolve))
}

test('maps each lex ops tab to the sections it should lazily load', () => {
  assert.deepEqual(sectionsToLoadForTab('overview'), [])
  assert.deepEqual(sectionsToLoadForTab('workspace'), [])
  assert.deepEqual(sectionsToLoadForTab('orders'), ['orders'])
  assert.deepEqual(sectionsToLoadForTab('subscription'), ['subscription'])
  assert.deepEqual(sectionsToLoadForTab('usage'), ['usage'])
  assert.deepEqual(sectionsToLoadForTab('modelGateway'), ['modelGateway'])
  assert.deepEqual(sectionsToLoadForTab('permissions'), ['permissions'])
  assert.deepEqual(sectionsToLoadForTab('templates'), ['templates'])
  assert.deepEqual(sectionsToLoadForTab('feedback'), ['feedback'])
  assert.deepEqual(sectionsToLoadForTab('audit'), ['audit'])
})

test('invalidates a loaded section so the next lazy load fetches it again', async () => {
  let loads = 0
  const workspace = useLexOpsWorkspace({
    subscription: async () => {
      loads += 1
      return true
    },
    orders: async () => true,
    modelGateway: async () => true,
    permissions: async () => true,
    templates: async () => true,
    usage: async () => true,
    feedback: async () => true,
    audit: async () => true,
  })

  workspace.ensureSectionsLoaded('subscription')
  await flush()
  assert.equal(loads, 1)
  assert.equal(workspace.sectionLoaded.subscription, true)

  workspace.invalidateSections('subscription')
  assert.equal(workspace.sectionLoaded.subscription, false)

  workspace.ensureSectionsLoaded('subscription')
  await flush()
  assert.equal(loads, 2)
  assert.equal(workspace.sectionLoaded.subscription, true)
})

test('ignores an in-flight load that finishes after invalidation and accepts the fresh reload', async () => {
  const loads: DeferredCall[] = []
  const workspace = useLexOpsWorkspace({
    subscription: () => {
      const call = deferred<boolean | void>()
      loads.push(call)
      return call.promise
    },
    orders: async () => true,
    modelGateway: async () => true,
    permissions: async () => true,
    templates: async () => true,
    usage: async () => true,
    feedback: async () => true,
    audit: async () => true,
  })

  workspace.ensureSectionsLoaded('subscription')
  assert.equal(loads.length, 1)

  workspace.invalidateSections('subscription')
  workspace.ensureSectionsLoaded('subscription')
  assert.equal(loads.length, 2)

  loads[0].resolve(true)
  await flush()
  assert.equal(workspace.sectionLoaded.subscription, false)

  loads[1].resolve(true)
  await flush()
  assert.equal(workspace.sectionLoaded.subscription, true)
})

test('keeps the workspace tab shell lazy-load free', async () => {
  let loads = 0
  const workspace = useLexOpsWorkspace({
    subscription: async () => {
      loads += 1
      return true
    },
    orders: async () => true,
    modelGateway: async () => true,
    permissions: async () => true,
    templates: async () => true,
    usage: async () => true,
    feedback: async () => true,
    audit: async () => true,
  })

  workspace.ensureSectionsLoaded('workspace')
  await flush()
  assert.equal(loads, 0)
  assert.equal(workspace.sectionLoaded.subscription, false)
})
