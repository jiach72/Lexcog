type RetryableSyncStatus = 'failed' | 'partial'

export function canRetrySyncLog(log: { status: string }, canManage?: boolean): boolean {
  if (canManage !== true) return false
  return (['failed', 'partial'] as RetryableSyncStatus[]).includes(log.status as RetryableSyncStatus)
}
