const ENTRY_ASSET_PREFIX = '/assets/index-'
const RELOAD_KEY = 'lexcog_frontend_bundle_reload'

export function getCurrentFrontendEntryAsset(): string {
  if (typeof window === 'undefined' || typeof document === 'undefined') return ''
  const currentScript = Array.from(document.scripts).find((script) => {
    try {
      return new URL(script.src, window.location.origin).pathname.startsWith(ENTRY_ASSET_PREFIX)
    } catch {
      return false
    }
  })
  if (!currentScript) return ''
  return new URL(currentScript.src, window.location.origin).pathname
}

export function detectFrontendEntryAsset(scriptUrls: string[], origin: string): string {
  for (const src of scriptUrls) {
    try {
      const pathname = new URL(src, origin).pathname
      if (pathname.startsWith(ENTRY_ASSET_PREFIX) && pathname.endsWith('.js')) {
        return pathname
      }
    } catch {
      // ignore malformed URLs
    }
  }
  return ''
}

function getCurrentFrontendEntryAssetFromPerformance(): string {
  if (typeof window === 'undefined' || !window.performance?.getEntriesByType) return ''
  const urls = window.performance
    .getEntriesByType('resource')
    .map((entry) => entry.name)
    .filter((name): name is string => typeof name === 'string')
  return detectFrontendEntryAsset(urls, window.location.origin)
}

export function getRunningFrontendEntryAsset(): string {
  return getCurrentFrontendEntryAsset() || getCurrentFrontendEntryAssetFromPerformance()
}

export function normalizeFrontendBuildId(buildId?: string): string {
  if (!buildId || buildId === 'unknown') return ''
  return buildId.startsWith(ENTRY_ASSET_PREFIX) ? buildId : ''
}

export function shouldReloadForFrontendEntry(currentAsset: string, expectedAsset: string): boolean {
  return !!currentAsset && !!expectedAsset && currentAsset !== expectedAsset
}

function reloadOnce(currentAsset: string, expectedAsset: string) {
  const currentMarker = `${currentAsset}->${expectedAsset}`
  try {
    if (sessionStorage.getItem(RELOAD_KEY) === currentMarker) return
    sessionStorage.setItem(RELOAD_KEY, currentMarker)
  } catch {
    // Private browsing or strict storage policies may block sessionStorage.
  }
  window.location.reload()
}

export function refreshIfStaleFrontendBundle(): boolean {
  const expectedAsset = normalizeFrontendBuildId(window.__RUNTIME_CONFIG__?.BUILD_ID)
  const currentAsset = getRunningFrontendEntryAsset()
  if (!shouldReloadForFrontendEntry(currentAsset, expectedAsset)) return false
  reloadOnce(currentAsset, expectedAsset)
  return true
}

export async function refreshIfRemoteFrontendBundleChanged(): Promise<boolean> {
  if (typeof window === 'undefined') return false
  const currentAsset = getRunningFrontendEntryAsset()
  if (!currentAsset) return false

  try {
    const response = await fetch(`/config.js?t=${Date.now()}`, {
      cache: 'no-store',
      credentials: 'same-origin',
    })
    if (!response.ok) return false

    const script = await response.text()
    const match = script.match(/BUILD_ID:\s*["']([^"']+)["']/)
    const expectedAsset = normalizeFrontendBuildId(match?.[1])
    if (!shouldReloadForFrontendEntry(currentAsset, expectedAsset)) return false

    try {
      window.__RUNTIME_CONFIG__ = {
        ...(window.__RUNTIME_CONFIG__ || {}),
        BUILD_ID: expectedAsset,
      }
    } catch {
      // Best effort; the reload below is the important side effect.
    }
    reloadOnce(currentAsset, expectedAsset)
    return true
  } catch {
    return false
  }
}
