export interface NotificationCreatedEvent {
  notificationId: string
  taskId: string
  serviceDomain: string
  status: string
  level: string
  title: string
  syncPath: string
  traceId: string
}

export interface NotificationRealtimeManager {
  connect(): Promise<void>
  disconnect(): void
  isConnected(): boolean
  onNotificationCreated(listener: (event: NotificationCreatedEvent) => void): () => void
}

export function normalizeNotificationCreated(payload: unknown): NotificationCreatedEvent | null
export function createNotificationRealtimeManager(dependencies: unknown): NotificationRealtimeManager
export const notificationRealtimeManager: NotificationRealtimeManager
