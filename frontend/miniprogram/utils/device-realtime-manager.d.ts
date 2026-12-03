export type DeviceCommandRealtimeStatus =
  | 'created'
  | 'accepted'
  | 'published'
  | 'sent'
  | 'executing'
  | 'publish_failed'
  | 'ack_success'
  | 'ack_failed'
  | 'timeout'

export interface DeviceCommandRealtimeData {
  action: string
  commandId: string
  deviceId: string
  command: string
  status: DeviceCommandRealtimeStatus
  result: Record<string, unknown>
  errorCode: string
  errorMessage: string
  message: string
  resultReady: boolean
  photoUrl: string
  updatedAt: string
}

export interface DeviceRealtimeManager {
  connect(): Promise<void>
  waitForCommand(commandId: string, timeoutMs?: number): Promise<DeviceCommandRealtimeData>
  disconnect(): void
  isConnected(): boolean
}

export function normalizeCommandEvent(payload: unknown): DeviceCommandRealtimeData | null
export function createDeviceRealtimeManager(dependencies: unknown): DeviceRealtimeManager
export const deviceRealtimeManager: DeviceRealtimeManager
