export function unwrapDownloadResponse(response: unknown): Blob {
  if (response instanceof Blob) {
    return response
  }

  if (
    response &&
    typeof response === 'object' &&
    'data' in response &&
    (response as { data?: unknown }).data instanceof Blob
  ) {
    return (response as { data: Blob }).data
  }

  throw new Error('Invalid download response')
}
