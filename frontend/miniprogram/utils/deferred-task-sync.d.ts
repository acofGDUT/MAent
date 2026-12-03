export interface DeferredTaskSync {
  request(taskId?: string): Promise<void>
  flush(): Promise<void>
  hasPending(): boolean
  reset(): void
}

export function createDeferredTaskSync(dependencies: {
  isBlocked: () => boolean
  refresh: (request: {
    fullSync: boolean
    taskIds: string[]
  }) => void | Promise<void>
}): DeferredTaskSync
