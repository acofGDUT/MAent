export interface DeferredMessageSync {
  request(): Promise<void>
  flush(): Promise<void>
  hasPending(): boolean
  reset(): void
}

export function createDeferredMessageSync(dependencies: {
  isBlocked: () => boolean
  sync: () => void | Promise<void>
}): DeferredMessageSync
