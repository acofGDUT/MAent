/// <reference path="./types/index.d.ts" />
/// <reference path="./tcp-socket.d.ts" />
/// <reference path="./miniprogram-augment.d.ts" />

interface IDeviceInfo {
  deviceCode?: string
  deviceSN?: string
  ip: string
  port: number
}

type PairingSessionStatus =
  | 'pending'
  | 'wifi_sent'
  | 'device_registered'
  | 'mqtt_online'
  | 'activated'
  | 'bound'
  | 'success'
  | 'timeout'
  | 'cancelled'
  | 'failed'

interface IPairingFlowContext {
  sessionId: string
  pairingToken: string
  status: PairingSessionStatus
  expiresAt: string
  deviceSN?: string
  deviceId?: string
  operationType?: 'initial' | 'reconfigure'
  localWifiDelivered?: boolean
  wifiSentConfirmed?: boolean
}

interface IBindFlowBaselineDevice {
  deviceId: number
  status?: number
  mqttStatus?: number
  bindAt?: string
}

interface IAppOption {
  globalData: {
    userInfo?: WechatMiniprogram.UserInfo
    deviceInfo?: IDeviceInfo
    pairingFlow?: IPairingFlowContext
    bindFlowBaseDevices?: IBindFlowBaselineDevice[]
  }
  userInfoReadyCallback?: WechatMiniprogram.GetUserInfoSuccessCallback
}
