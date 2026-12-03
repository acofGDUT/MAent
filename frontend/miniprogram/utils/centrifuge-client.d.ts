export type RealtimeChannelKind = 'tasks' | 'devices' | 'messages' | 'notifications'

export interface RealtimeSyncSignal {
  reason: 'connected' | 'reconnected' | 'disconnected'
}

export interface CentrifugeClient {
  connect(): Promise<void>
  disconnect(): void
  isConnected(): boolean
  subscribe(kind: RealtimeChannelKind, listener: (payload: unknown) => void): () => void
  onSyncRequired(listener: (signal: RealtimeSyncSignal) => void): () => void
}

export function createCentrifugeClient(dependencies: unknown): CentrifugeClient
export const centrifugeClient: CentrifugeClient
