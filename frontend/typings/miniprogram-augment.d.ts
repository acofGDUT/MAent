/**
 * 补充微信类型定义中未收录但运行时/文档已支持的字段，以及 TS lib 未包含的 Web API 最小声明。
 */

/** 基础库提供，与 DOM TextDecoder 行为一致；项目 tsconfig 仅 ES2020 无 DOM lib。 */
declare class TextDecoder {
  constructor(label?: string)
  decode(input?: ArrayBuffer | ArrayBufferView | null, options?: { stream?: boolean }): string
}

declare namespace WechatMiniprogram {
  interface RequestOption<
    T extends string | IAnyObject | ArrayBuffer = string | IAnyObject | ArrayBuffer,
  > {
    /** 开启 transfer-encoding chunked，配合 onChunkReceived 解析流式响应。最低基础库 2.20.1 */
    enableChunked?: boolean
  }

  interface OnChunkReceivedListenerResult {
    /** 本次收到的分块数据 */
    data: ArrayBuffer
  }

  interface RequestTask {
    /** 监听分块接收；需 enableChunked: true。最低基础库 2.20.1 */
    onChunkReceived(callback: (res: OnChunkReceivedListenerResult) => void): void
  }

  interface SystemInfo {
    /** 安全区域 inset（部分基础库/接口与 safeArea 并存） */
    safeAreaInsets?: SafeAreaInset
  }

  interface SafeAreaInset {
    top?: number
    bottom?: number
    left?: number
    right?: number
  }
}
