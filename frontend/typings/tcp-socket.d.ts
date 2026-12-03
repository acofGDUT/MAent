/**
 * 微信小程序 TCPSocket API 类型声明
 * 官方类型库尚未包含，手动补充
 */

declare namespace WechatMiniprogram {
  interface TCPSocket {
    connect(options: { address: string; port: number }): void
    bindWifi?(options: { BSSID: string }): void
    write(data: string | ArrayBuffer | Uint8Array): void
    close(): void
    onConnect(callback: () => void): void
    onBindWifi?(callback: () => void): void
    onMessage(callback: (res: { message: ArrayBuffer; remoteInfo: { address: string; port: number } }) => void): void
    onError(callback: (err: { errMsg: string }) => void): void
    onClose(callback: () => void): void
  }

  interface Wx {
    createTCPSocket(): TCPSocket
  }
}
