export interface TaskChangedEvent {
  taskId: string
  serviceDomain: string
  status: string
  stage: string
  traceId: string
}

export interface TaskSyncSignal {
  reason: 'connected' | 'reconnected' | 'disconnected' | 'task.changed'
  event?: TaskChangedEvent
}

export interface TaskRealtimeManager {
  connect(): Promise<void>
  disconnect(): void
  isConnected(): boolean
  onTaskChanged(listener: (event: TaskChangedEvent) => void): () => void
  onSyncRequired(listener: (signal: TaskSyncSignal) => void): () => void
}

export function normalizeTaskChanged(payload: unknown): TaskChangedEvent | null
export function createTaskRealtimeManager(dependencies: unknown): TaskRealtimeManager
export const taskRealtimeManager: TaskRealtimeManager
