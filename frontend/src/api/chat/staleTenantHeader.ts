export async function isStaleTenantHeaderStreamResponse(res: Response): Promise<boolean> {
  if (res.status !== 403) return false
  try {
    const body = await res.clone().json()
    const message = typeof body?.error === 'string'
      ? body.error
      : body?.error?.message || body?.message || ''
    return String(message).includes('insufficient permissions to access target tenant')
  } catch {
    return false
  }
}
