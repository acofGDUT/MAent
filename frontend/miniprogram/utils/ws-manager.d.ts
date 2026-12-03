export type WsMessageType = 'NEW_MESSAGE'

export interface WsMessage {
  type: WsMessageType
  sessionId: string
  messageId: string
  senderType: 'user' | 'ai'
  content?: string
  action: string
  syncPath: string
  traceId: string
}

export type OnNewMessageCallback = (message: WsMessage) => void

export type WsChunkType = 'MESSAGE_CHUNK'

export interface WsChunk {
  type: WsChunkType
  sessionId: string
  messageId: string
  text: string
  userText: string
  final: boolean
  seq: number
  action: string
  syncPath: string
  traceId: string
}

export type OnMessageChunkCallback = (chunk: WsChunk) => void

export interface WsManager {
  connect(): void
  disconnect(): void
  onNewMessage(callback: OnNewMessageCallback): () => void
  onMessageChunk(callback: OnMessageChunkCallback): () => void
  isActive(): boolean
}

export function normalizeMessageChanged(payload: unknown): WsMessage | null
export function normalizeMessageChunk(payload: unknown): WsChunk | null
export function createWsManager(dependencies: unknown): WsManager
export const wsManager: WsManager
