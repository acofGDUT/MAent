import DeviceApi, {
  forgetDeviceLocalAliases,
  type DeviceListItem,
  type DeviceUnbindHardwareCleanupStatus,
} from '../../api/device'
import PairingApi from '../../api/pairing'
import {
  type DeviceManageRow,
  persistDeviceNameForDeviceId,
  removeStoredDisplayNameForDeviceId,
  resolveDeviceDisplayName,
  formatDeviceCompanionDuration,
} from '../../utils/device-display-names'
import { clearBindFlowDraftState, savePairingFlowContext } from '../../utils/bind-flow-state'

const EDIT_ICON_SM = '/assets/images/device_manage_edit_sm.svg'
const RECONFIGURE_ICON = '/assets/images/device_manage_reconfigure.svg'
const UNBIND_ICON = '/assets/images/device_manage_unbind.svg'
const MAGIC_ICON = '/assets/images/device_detail_stat_magic.svg'
const TIME_ICON = '/assets/images/device_detail_stat_time.svg'

/** 设备在线：status 1 或 MQTT 已连接 1（与 DeviceListRespVO 注释一致） */
function isDeviceOnline(it: Pick<DeviceListItem, 'status' | 'mqttStatus'>): boolean {
  return it.status === 1 || it.mqttStatus === 1
}

function confirmUnbind(row: DeviceManageRow): Promise<boolean> {
  const content = row.connected
    ? `解绑后，${row.name}会清除当前账号和 WiFi 配置，并重新开启配网热点。`
    : `${row.name}当前离线。云端可以解除绑定，但设备可能收不到清理命令，之后可能需要重启或手动清理配网信息。`
  return new Promise((resolve) => {
    wx.showModal({
      title: '确认解绑设备',
      content,
      confirmText: '确认解绑',
      confirmColor: '#c56f63',
      cancelText: '取消',
      success: (res) => resolve(res.confirm),
      fail: () => resolve(false),
    })
  })
}

function hardwareCleanupConfirmed(status: DeviceUnbindHardwareCleanupStatus): boolean {
  return status === 'ack_success' || status === 'completed'
}

function formatLastSeen(lastConnectTime?: string): string {
  if (!lastConnectTime) return ''
  const timestamp = Date.parse(lastConnectTime)
  if (Number.isNaN(timestamp)) return ''
  const d = new Date(timestamp)
  const now = new Date()
  const h = String(d.getHours()).padStart(2, '0')
  const m = String(d.getMinutes()).padStart(2, '0')
  const startOfToday = new Date(now.getFullYear(), now.getMonth(), now.getDate()).getTime()
  const startOfThatDay = new Date(d.getFullYear(), d.getMonth(), d.getDate()).getTime()
  const dayDiff = Math.round((startOfToday - startOfThatDay) / 86400000)
  if (dayDiff === 0) return `今天${h}:${m}`
  if (dayDiff === 1) return `昨天${h}:${m}`
  return `${d.getMonth() + 1}月${d.getDate()}日${h}:${m}`
}

function formatDeviceStatus(connected: boolean, lastConnectTime?: string): string {
  const seen = formatLastSeen(lastConnectTime)
  if (connected) return seen ? `设备在线 · ${seen}使用` : '设备在线'
  return seen ? `设备离线 · 最近在线${seen}` : '设备离线'
}

function deviceStatusSummary(rows: DeviceManageRow[]): string {
  if (rows.length === 0) return '还没有绑定魔镜'
  const current = rows[0]
  return `${current.name} · ${current.connected ? '在线' : '离线'}`
}

function mapItemsToRows(items: DeviceListItem[], prev: DeviceManageRow[]): DeviceManageRow[] {
  const sorted = [...items].sort((a, b) => {
    if (a.isPrimary === b.isPrimary) return 0
    return a.isPrimary ? -1 : 1
  })
  return sorted.map((it, index) => {
    const deviceId = it.deviceId
    const prevRow = prev.find((p) => p.deviceId === deviceId)
    const connected = isDeviceOnline(it)
    return {
      id: String(deviceId),
      deviceId,
      backendDeviceId: it.backendDeviceId,
      deviceCode: it.deviceCode ?? '',
      name: resolveDeviceDisplayName(deviceId, it.deviceName),
      connected,
      compact: index > 0,
      statusText: formatDeviceStatus(connected, it.lastConnectTime),
      batteryText: it.batteryLevel != null ? `${it.batteryLevel}%` : '--',
      companionText: formatDeviceCompanionDuration(it.bindAt),
      actionBusy: prevRow?.actionBusy === true,
    }
  })
}

let statusPollTimer: ReturnType<typeof setInterval> | null = null

function clearStatusPollTimer() {
  if (statusPollTimer != null) {
    clearInterval(statusPollTimer)
    statusPollTimer = null
  }
}

Page({
  data: {
    statusBarHeight: 0,
    navRightPadding: 24,
    editIconSmSrc: EDIT_ICON_SM,
    reconfigureIconSrc: RECONFIGURE_ICON,
    unbindIconSrc: UNBIND_ICON,
    magicIconSrc: MAGIC_ICON,
    timeIconSrc: TIME_ICON,
    devices: [] as DeviceManageRow[],
    deviceStatusSummary: '管理已绑定的魔镜',
    addBusy: false,
  },

  onLoad() {
    const win = wx.getSystemInfoSync()
    const menu = wx.getMenuButtonBoundingClientRect()
    const windowWidth = typeof win.windowWidth === 'number' ? win.windowWidth : 375
    this.setData({
      statusBarHeight: win.statusBarHeight,
      navRightPadding: Math.max(
        24,
        Math.round(windowWidth - (menu?.left || windowWidth) + 8),
      ),
    })
    void this.loadInitialDevices()
  },

  onShow() {
    clearStatusPollTimer()
    statusPollTimer = setInterval(() => {
      void this.pollRefreshDevices()
    }, 5000)
    void this.pollRefreshDevices()
  },

  onHide() {
    clearStatusPollTimer()
  },

  onUnload() {
    clearStatusPollTimer()
  },

  async loadInitialDevices(options?: { silent?: boolean }) {
    const silent = options?.silent === true
    if (!silent) {
      wx.showLoading({ title: '加载中', mask: true })
    }
    try {
      const res = await DeviceApi.getDeviceList({
        showLoading: false,
        showError: false,
      })
      if (res.code !== 0) {
        if (!silent) {
          wx.showToast({ title: res.msg || '加载设备列表失败', icon: 'none' })
        }
        this.setData({ devices: [], deviceStatusSummary: '暂时无法读取设备' })
        return
      }
      const list = res.data ?? []
      const rows = mapItemsToRows(list, this.data.devices)
      this.setData({
        devices: rows,
        deviceStatusSummary: deviceStatusSummary(rows),
      })
    } catch (e) {
      const msg = e instanceof Error ? e.message : '网络异常，请稍后重试'
      if (!silent) {
        wx.showToast({ title: msg, icon: 'none' })
      }
      this.setData({ devices: [], deviceStatusSummary: '暂时无法读取设备' })
    } finally {
      if (!silent) {
        wx.hideLoading()
      }
    }
  },

  /**
   * 轮询：复用列表接口一次拉全量，更新在线状态（不展示全屏 loading）
   */
  async pollRefreshDevices() {
    try {
      const res = await DeviceApi.getDeviceList({
        showLoading: false,
        showError: false,
      })
      if (res.code !== 0 || !res.data) return
      const rows = mapItemsToRows(res.data, this.data.devices)
      this.setData({
        devices: rows,
        deviceStatusSummary: deviceStatusSummary(rows),
      })
    } catch {
      /* 轮询失败不打断用户 */
    }
  },

  setDeviceActionBusy(deviceId: number, busy: boolean) {
    const devices = this.data.devices.map((d) =>
      d.deviceId === deviceId ? { ...d, actionBusy: busy } : d,
    )
    this.setData({ devices })
  },

  goBack() {
    wx.navigateBack()
  },

  goDetail(e: WechatMiniprogram.TouchEvent) {
    const name = e.currentTarget.dataset.name as string | undefined
    const deviceId = Number(e.currentTarget.dataset.deviceId)
    if (!name || Number.isNaN(deviceId)) return
    wx.navigateTo({ url: `/pages/device-detail/index?name=${name}&deviceId=${deviceId}` })
  },

  onEditName(e: WechatMiniprogram.TouchEvent) {
    const deviceId = Number(e.currentTarget.dataset.deviceId)
    if (!deviceId || Number.isNaN(deviceId)) return
    const idx = this.data.devices.findIndex((d) => d.deviceId === deviceId)
    if (idx < 0) return
    const current = this.data.devices[idx].name

    wx.showModal({
      title: '修改设备名称',
      editable: true,
      placeholderText: '请输入设备名称',
      content: current,
      confirmText: '保存',
      cancelText: '取消',
      success: (res) => {
        if (!res.confirm) return
        const raw = (res.content || '').trim()
        if (!raw) {
          wx.showToast({ title: '名称不能为空', icon: 'none' })
          return
        }
        if (raw.length > 24) {
          wx.showToast({ title: '名称请控制在24字以内', icon: 'none' })
          return
        }
        try {
          const devices = this.data.devices.map((d: DeviceManageRow, i: number) =>
            i === idx ? { ...d, name: raw } : d,
          )
          this.setData({
            devices,
            deviceStatusSummary: deviceStatusSummary(devices),
          })
          persistDeviceNameForDeviceId(deviceId, raw)
          wx.showToast({ title: '已保存', icon: 'success' })
        } catch (_e) {
          wx.showToast({ title: '保存失败', icon: 'none' })
        }
      },
    })
  },

  async onReconfigure(e: WechatMiniprogram.TouchEvent) {
    const deviceId = Number(e.currentTarget.dataset.deviceId)
    if (!deviceId || Number.isNaN(deviceId)) return
    const row = this.data.devices.find((d) => d.deviceId === deviceId)
    if (!row || row.actionBusy) return
    if (!row.backendDeviceId) {
      wx.showToast({ title: '设备标识缺失，请刷新后重试', icon: 'none' })
      return
    }
    const confirmed = await new Promise<boolean>((resolve) => {
      wx.showModal({
        title: '重新配网',
        content: `请让${row.name}进入配网热点模式，然后为它更换 WiFi。设备会保持绑定，只需重新连接网络。`,
        confirmText: '开始配网',
        cancelText: '取消',
        success: (res) => resolve(res.confirm),
        fail: () => resolve(false),
      })
    })
    if (!confirmed) return

    this.setDeviceActionBusy(deviceId, true)
    try {
      const res = await PairingApi.create({
        operationType: 'reconfigure',
        deviceId: row.backendDeviceId,
      })
      if (res.code !== 0 || !res.data?.pairingSessionId || !res.data.pairingToken) {
        wx.showToast({ title: res.msg || res.message || '无法开始重新配网', icon: 'none' })
        return
      }
      clearBindFlowDraftState()
      savePairingFlowContext({
        sessionId: res.data.pairingSessionId,
        pairingToken: res.data.pairingToken,
        status: res.data.status,
        expiresAt: res.data.expiresAt,
        deviceId: row.backendDeviceId,
        operationType: 'reconfigure',
      })
      wx.navigateTo({
        url: '/pages/bind-mirror/index',
        fail: () => wx.showToast({ title: '无法打开配网页', icon: 'none' }),
      })
    } catch (err) {
      const msg = err instanceof Error ? err.message : '无法开始重新配网'
      wx.showToast({ title: msg, icon: 'none' })
    } finally {
      this.setDeviceActionBusy(deviceId, false)
    }
  },

  async onUnbind(e: WechatMiniprogram.TouchEvent) {
    const deviceId = Number(e.currentTarget.dataset.deviceId)
    if (!deviceId || Number.isNaN(deviceId)) return
    const row = this.data.devices.find((d) => d.deviceId === deviceId)
    if (!row || row.actionBusy) return
    if (!row.backendDeviceId) {
      wx.showToast({ title: '设备标识缺失，请刷新后重试', icon: 'none' })
      return
    }
    this.setDeviceActionBusy(deviceId, true)
    if (!await confirmUnbind(row)) {
      this.setDeviceActionBusy(deviceId, false)
      return
    }

    try {
      const res = await DeviceApi.unbindDevice(row.backendDeviceId, {
        showLoading: true,
        showError: false,
        showSuccess: false,
      })
      if (res.code !== 0) {
        wx.showModal({
          title: '解绑失败',
          content: res.msg || res.message || '解绑失败，请稍后重试',
          showCancel: false,
        })
        return
      }

      const cleanupStatus = res.data?.hardwareCleanupStatus ?? 'unknown'
      clearBindFlowDraftState()
      forgetDeviceLocalAliases(deviceId, row.backendDeviceId, row.deviceCode)
      removeStoredDisplayNameForDeviceId(deviceId)
      await this.loadInitialDevices({ silent: true })

      if (hardwareCleanupConfirmed(cleanupStatus)) {
        wx.showModal({
          title: '解绑成功',
          content: '魔镜已确认清除当前账号和 WiFi 配置，正在重新开启配网热点。',
          showCancel: false,
          confirmText: '知道了',
        })
      } else {
        const pending = cleanupStatus === 'pending'
        const failed = cleanupStatus === 'ack_failed'
        wx.showModal({
          title: '云端已解绑',
          content: pending
            ? '云端已解绑，设备尚未确认清理完成。请查看是否出现 MoJing_ 开头的热点；如未出现，请稍后重启魔镜再看一次。'
            : failed
              ? '设备返回了清理失败。请重启魔镜并确认是否出现 MoJing_ 开头的热点；如未出现，请手动清理设备配网信息。'
              : '没有收到设备清理成功回执。请确认是否出现 MoJing_ 开头的热点；如未出现，请重启魔镜或手动清理设备配网信息。',
          showCancel: false,
          confirmText: '知道了',
        })
      }
    } catch (e) {
      const msg = e instanceof Error ? e.message : '解绑失败，请重试'
      wx.showModal({ title: '解绑失败', content: msg, showCancel: false })
    } finally {
      this.setDeviceActionBusy(deviceId, false)
    }
  },

  addDevice() {
    if (this.data.addBusy) return
    this.setData({ addBusy: true })
    try {
      wx.navigateTo({
        url: '/pages/bind-mirror/index',
        complete: () => {
          this.setData({ addBusy: false })
        },
        fail: () => {
          this.setData({ addBusy: false })
          wx.showToast({ title: '无法打开添加设备页面', icon: 'none' })
        },
      })
    } catch (_e) {
      this.setData({ addBusy: false })
      wx.showToast({ title: '操作失败', icon: 'none' })
    }
  },
})
