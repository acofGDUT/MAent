import DeviceApi, { type DeviceCommandStatusData, type DeviceStatusData } from '../../api/device'
import { FIGMA_DEVICE_MIRROR_HERO, FLOW_FAILURE_GENIE_ILLUSTRATION } from '../../constants/figma-assets'
import { deviceRealtimeManager, type DeviceCommandRealtimeData } from '../../utils/device-realtime-manager'
import { trackPageAction } from '../../utils/behavior-tracker'

const MIRROR_SRC = FIGMA_DEVICE_MIRROR_HERO
const STAT_MAGIC_SRC = '/assets/images/device_detail_stat_magic.svg'
const STAT_TIME_SRC = '/assets/images/device_detail_stat_time.svg'
const ICON_BRIGHTNESS = '/assets/images/device_detail_icon_brightness.svg'
const ICON_COLORTEMP = '/assets/images/device_detail_icon_colortemp.svg'
const ICON_VOLUME = '/assets/images/device_detail_icon_volume.svg'
const ICON_WIFI = '/assets/images/device_detail_icon_wifi.svg'
const ICON_PHOTO = '/assets/images/device_detail_icon_photo.svg'
const CHEVRON_SRC = '/assets/images/device_detail_chevron.svg'
/** Figma 1613:4282「重新加载」图标 */
const DEVICE_DETAIL_RELOAD_ICON_SRC = '/assets/images/device_detail_reload.svg'

/**
 * 后端 CapturePhotoReqVO 要求 uploadUrl 非空；服务端 processCapturePhoto 会用 TOS 预签名 URL 覆盖。
 */
const CAPTURE_UPLOAD_URL_PLACEHOLDER = 'https://example.com/mojing-capture-placeholder'
const DEVICE_DETAIL_COMMAND_SNAPSHOT_KEY = 'device_detail_command_param_snapshots'
const DEVICE_DETAIL_COMMAND_SNAPSHOT_MAX = 200
const DEVICE_DETAIL_UI_STATE_KEY = 'device_detail_ui_state_snapshots'
const DEVICE_DETAIL_UI_STATE_MAX = 100

/** 色温滑块 0–100 → 2700K–6500K（展示用） */
function kelvinFromSlider(v: number): number {
  return Math.round(2700 + (v / 100) * (6500 - 2700))
}

function sliderFromKelvin(k: number): number {
  return Math.round(((k - 2700) / (6500 - 2700)) * 100)
}

/** 后端 LightColorTempEnum：cool / warm / mixed */
function kelvinToColorTempMode(k: number): 'cool' | 'warm' | 'mixed' {
  if (k <= 3800) return 'warm'
  if (k >= 5200) return 'cool'
  return 'mixed'
}

/** 解析路由上的设备名 */
function parseDeviceNameFromQuery(raw?: string): string {
  if (!raw) return '魔镜'
  try {
    if (/%[0-9A-Fa-f]{2}/.test(raw)) {
      return decodeURIComponent(raw)
    }
  } catch {
    /* ignore */
  }
  return raw
}

function parseMaybeDate(raw?: string | number | Date | null): Date | null {
  if (raw == null || raw === '') return null
  if (raw instanceof Date) {
    return Number.isNaN(raw.getTime()) ? null : raw
  }
  if (typeof raw === 'number' && Number.isFinite(raw)) {
    const d = new Date(raw)
    return Number.isNaN(d.getTime()) ? null : d
  }
  if (typeof raw !== 'string') {
    return null
  }
  const normalized = raw.includes('T') ? raw : raw.replace(' ', 'T')
  const d = new Date(normalized)
  return Number.isNaN(d.getTime()) ? null : d
}

function formatLastConnectAgo(raw?: string | number | Date | null): string {
  const d = parseMaybeDate(raw)
  if (!d) return '--'
  const diffMs = Date.now() - d.getTime()
  if (diffMs <= 0) return '刚刚'
  const minutes = Math.floor(diffMs / 60000)
  if (minutes < 1) return '刚刚'
  if (minutes < 60) return `${minutes}分钟前`
  const hours = Math.floor(minutes / 60)
  if (hours < 24) return `${hours}小时前`
  const days = Math.floor(hours / 24)
  return `${days}天前`
}

function isDeviceOnline(st?: Pick<DeviceStatusData, 'status' | 'mqttStatus'> | null): boolean {
  if (!st) return false
  return st.status === 1 || st.mqttStatus === 1
}

interface CommandParamSnapshot {
  commandId: string
  deviceId: number
  command: string
  params: Record<string, unknown>
  ts: number
}

interface DeviceDetailUiStateSnapshot {
  deviceId: number
  brightness: number
  colorTemp: number
  volume: number
  ts: number
}

function readCommandSnapshots(): CommandParamSnapshot[] {
  try {
    const raw = wx.getStorageSync(DEVICE_DETAIL_COMMAND_SNAPSHOT_KEY)
    if (!Array.isArray(raw)) return []
    return raw
      .map((it) => (it && typeof it === 'object' ? (it as CommandParamSnapshot) : null))
      .filter((it): it is CommandParamSnapshot => !!it && !!it.commandId && !!it.command)
  } catch {
    return []
  }
}

function writeCommandSnapshots(rows: CommandParamSnapshot[]) {
  try {
    wx.setStorageSync(DEVICE_DETAIL_COMMAND_SNAPSHOT_KEY, rows.slice(0, DEVICE_DETAIL_COMMAND_SNAPSHOT_MAX))
  } catch {
    /* ignore */
  }
}

function readUiStateSnapshots(): DeviceDetailUiStateSnapshot[] {
  try {
    const raw = wx.getStorageSync(DEVICE_DETAIL_UI_STATE_KEY)
    if (!Array.isArray(raw)) return []
    return raw
      .map((it) => (it && typeof it === 'object' ? (it as DeviceDetailUiStateSnapshot) : null))
      .filter(
        (it): it is DeviceDetailUiStateSnapshot =>
          !!it &&
          Number.isFinite(it.deviceId) &&
          Number.isFinite(it.brightness) &&
          Number.isFinite(it.colorTemp) &&
          Number.isFinite(it.volume),
      )
  } catch {
    return []
  }
}

function writeUiStateSnapshots(rows: DeviceDetailUiStateSnapshot[]) {
  try {
    wx.setStorageSync(DEVICE_DETAIL_UI_STATE_KEY, rows.slice(0, DEVICE_DETAIL_UI_STATE_MAX))
  } catch {
    /* ignore */
  }
}

function saveUiStateSnapshot(deviceId: number, params: ControlParamRow[]) {
  if (!deviceId || !params?.length) return
  const brightness = Number(params[0]?.sliderValue)
  const colorTemp = Number(params[1]?.sliderValue)
  const volume = Number(params[2]?.sliderValue)
  if (!Number.isFinite(brightness) || !Number.isFinite(colorTemp) || !Number.isFinite(volume)) return

  const rows = readUiStateSnapshots().filter((r) => r.deviceId !== deviceId)
  rows.unshift({
    deviceId,
    brightness: Math.max(0, Math.min(100, Math.round(brightness))),
    colorTemp: Math.max(0, Math.min(100, Math.round(colorTemp))),
    volume: Math.max(0, Math.min(100, Math.round(volume))),
    ts: Date.now(),
  })
  writeUiStateSnapshots(rows)
}

function readUiStateSnapshotByDeviceId(deviceId: number): DeviceDetailUiStateSnapshot | null {
  if (!deviceId) return null
  const hit = readUiStateSnapshots().find((r) => r.deviceId === deviceId)
  return hit || null
}

function rememberCommandSnapshot(
  commandId: string,
  deviceId: number,
  command: string,
  params: Record<string, unknown>,
) {
  if (!commandId || !deviceId || !command) return
  const rows = readCommandSnapshots()
  const filtered = rows.filter((r) => r.commandId !== commandId)
  filtered.unshift({
    commandId,
    deviceId,
    command,
    params,
    ts: Date.now(),
  })
  writeCommandSnapshots(filtered)
}

function readSnapshotParamsByCommandId(commandId?: string): Record<string, unknown> | null {
  if (!commandId) return null
  const hit = readCommandSnapshots().find((r) => r.commandId === commandId)
  return hit?.params || null
}

function parseRawParams(raw: unknown): Record<string, unknown> | null {
  if (!raw) return null
  if (typeof raw === 'object') {
    return raw as Record<string, unknown>
  }
  if (typeof raw === 'string') {
    try {
      const parsed = JSON.parse(raw) as unknown
      if (parsed && typeof parsed === 'object') return parsed as Record<string, unknown>
    } catch {
      /* ignore */
    }
  }
  return null
}

function pickCommandParams(row: Record<string, unknown>): Record<string, unknown> | null {
  const fromServer =
    parseRawParams(row.paramsJson) || parseRawParams(row.params) || parseRawParams(row.payload)
  if (fromServer) return fromServer
  const commandId = typeof row.commandId === 'string' ? row.commandId : ''
  return readSnapshotParamsByCommandId(commandId)
}

function parseNumber(v: unknown): number | null {
  if (typeof v === 'number' && Number.isFinite(v)) return v
  if (typeof v === 'string') {
    const n = Number(v)
    if (Number.isFinite(n)) return n
  }
  return null
}

function sliderFromColorTempMode(mode: unknown): number | null {
  const m = String(mode || '').toLowerCase()
  if (m === 'warm') return sliderFromKelvin(3200)
  if (m === 'mixed') return sliderFromKelvin(4500)
  if (m === 'cool') return sliderFromKelvin(5800)
  return null
}

function parseSliderValueFromCommand(
  command: string,
  params: Record<string, unknown>,
): { idx: 0 | 1 | 2; sliderValue: number; valueText: string } | null {
  if (command === 'light_brightness_set') {
    const n = parseNumber(params.percentage ?? params.brightness)
    if (n == null) return null
    const v = Math.max(0, Math.min(100, Math.round(n)))
    return { idx: 0, sliderValue: v, valueText: `${v}%` }
  }
  if (command === 'volume_set') {
    const n = parseNumber(params.percentage)
    if (n == null) return null
    const v = Math.max(0, Math.min(100, Math.round(n)))
    return { idx: 2, sliderValue: v, valueText: `${v}%` }
  }
  if (command === 'light_color_temp') {
    const byKelvin = parseNumber(params.kelvin)
    const byMode = sliderFromColorTempMode(params.colorTempMode ?? params.mode)
    const sliderValue =
      byKelvin != null
        ? Math.max(0, Math.min(100, sliderFromKelvin(byKelvin)))
        : byMode != null
          ? Math.max(0, Math.min(100, byMode))
          : null
    if (sliderValue == null) return null
    const k = kelvinFromSlider(sliderValue)
    return { idx: 1, sliderValue, valueText: `${k}K` }
  }
  return null
}

function selectLatestUsefulCommands(
  rows: DeviceCommandStatusData[],
): Record<string, DeviceCommandStatusData> {
  const targets = ['light_brightness_set', 'light_color_temp', 'volume_set']
  const hit: Record<string, DeviceCommandStatusData> = {}
  const fallback: Record<string, DeviceCommandStatusData> = {}
  for (let i = 0; i < rows.length; i++) {
    const row = rows[i]
    const cmd = row.command
    if (!targets.includes(cmd)) continue
    if (!hit[cmd] && row.status === 'ack_success') {
      hit[cmd] = row
    }
    if (!fallback[cmd] && row.status === 'sent') {
      fallback[cmd] = row
    }
  }
  targets.forEach((cmd) => {
    if (!hit[cmd] && fallback[cmd]) hit[cmd] = fallback[cmd]
  })
  return hit
}

interface ControlParamRow {
  iconSrc: string
  iconBg: string
  label: string
  desc: string
  value: string
  hasSlider: boolean
  sliderValue: number
  sliderMin: number
  sliderMax: number
}

function cloneParams(rows: ControlParamRow[]): ControlParamRow[] {
  return rows.map((r) => ({ ...r }))
}

function buildParamsAfterSliderMove(
  params: ControlParamRow[],
  idx: number,
  val: number,
): ControlParamRow[] {
  return params.map((p, i) => {
    if (i !== idx) return p
    if (idx === 0) {
      return { ...p, value: `${Math.round(val)}%`, sliderValue: val }
    }
    if (idx === 1) {
      const k = kelvinFromSlider(val)
      return { ...p, value: `${k}K`, sliderValue: val }
    }
    return { ...p, value: `${Math.round(val)}%`, sliderValue: val }
  })
}

function getErrorMessage(e: unknown): string {
  if (e instanceof Error) return e.message
  if (typeof e === 'string') return e
  try {
    return JSON.stringify(e)
  } catch {
    return String(e)
  }
}

async function waitCommandFinished(commandId: string): Promise<void> {
  let realtime: DeviceCommandRealtimeData | null = null
  try {
    realtime = await deviceRealtimeManager.waitForCommand(commandId)
  } catch {
    // WSS 断线、页面恢复或实时事件丢失时只查询一次，不进入轮询。
    const res = await DeviceApi.getCommandStatus(commandId, {
      showLoading: false,
      showError: false,
    })
    if (res.code !== 0 || !res.data) throw new Error('无法恢复设备命令结果，请重试')
    const st = res.data.status
    if (st === 'ack_success') return
    if (st === 'ack_failed' || st === 'publish_failed') throw new Error(res.data.errorMsg || '设备执行失败')
    if (st === 'timeout') throw new Error(res.data.errorMsg || '设备响应超时')
    throw new Error('设备命令仍在执行，请稍后查看')
  }
  if (realtime.status === 'ack_success') return
  if (realtime.status === 'ack_failed' || realtime.status === 'publish_failed') {
    throw new Error(realtime.errorMessage || realtime.message || '设备执行失败')
  }
  if (realtime.status === 'timeout') throw new Error(realtime.errorMessage || '设备响应超时')
  throw new Error('设备命令结果异常，请重试')
}

async function prepareDeviceRealtime(): Promise<void> {
  try {
    await deviceRealtimeManager.connect()
  } catch (error) {
    console.warn('[device-detail] 实时通道预连接失败，本次命令将使用单次 GET 兜底', error)
  }
}

Page({
  data: {
    statusBarHeight: 0,
    scrollHeightPx: 500,
    deviceName: '魔镜',
    deviceId: 0,
    mirrorSrc: MIRROR_SRC,
    statMagicSrc: STAT_MAGIC_SRC,
    statTimeSrc: STAT_TIME_SRC,
    wifiIconSrc: ICON_WIFI,
    photoIconSrc: ICON_PHOTO,
    chevronSrc: CHEVRON_SRC,
    /** Figma 1613:4270 设备详情加载失败全屏态 */
    detailLoadFailed: false,
    errorGenieSrc: FLOW_FAILURE_GENIE_ILLUSTRATION,
    reloadIconSrc: DEVICE_DETAIL_RELOAD_ICON_SRC,
    magicValueText: '--',
    companionValueText: '--',
    wifiDescText: '设备状态：未知',
    photoBusy: false,
    controlStatusText: '',
    controlStatusType: 'idle' as 'idle' | 'working' | 'success' | 'error',
    params: [
      {
        iconSrc: ICON_BRIGHTNESS,
        iconBg: 'rgba(248, 210, 157, 0.2)',
        label: '亮度',
        desc: '调节魔镜亮度',
        value: '75%',
        hasSlider: true,
        sliderValue: 75,
        sliderMin: 0,
        sliderMax: 100,
      },
      {
        iconSrc: ICON_COLORTEMP,
        iconBg: 'rgba(144, 196, 169, 0.2)',
        label: '色温',
        desc: '调节光线色温（暖/混合/冷）',
        value: '4500K',
        hasSlider: true,
        sliderValue: sliderFromKelvin(4500),
        sliderMin: 0,
        sliderMax: 100,
      },
      {
        iconSrc: ICON_VOLUME,
        iconBg: 'rgba(124, 191, 212, 0.2)',
        label: '音量',
        desc: '调节语音音量',
        value: '60%',
        hasSlider: true,
        sliderValue: 60,
        sliderMin: 0,
        sliderMax: 100,
      },
    ] as ControlParamRow[],
  },

  onLoad(options: Record<string, string>) {
    const win = wx.getSystemInfoSync()
    const statusBarHeight = win.statusBarHeight
    const navBlock = statusBarHeight + 54
    const deviceId = Number(options.deviceId)
    const deviceName = parseDeviceNameFromQuery(options.name)

    this.setData({
      statusBarHeight,
      scrollHeightPx: (win.windowHeight ?? 0) - navBlock,
      deviceName,
      deviceId: Number.isNaN(deviceId) ? 0 : deviceId,
    })

    if (!options.deviceId || Number.isNaN(deviceId) || deviceId <= 0) {
      wx.showToast({ title: '缺少设备信息，请从设备列表进入', icon: 'none' })
      setTimeout(() => wx.navigateBack(), 400)
      return
    }

    this.restoreSlidersFromLocalSnapshot()
    void this.loadDeviceDetailPrimary()
  },

  onShow() {
    void deviceRealtimeManager.connect().catch((error) => {
      console.warn('[device-detail] 设备实时通道暂不可用，将在命令结束时单次查询恢复', error)
    })
    if (this.data.deviceId > 0 && !this.data.detailLoadFailed) {
      this.restoreSlidersFromLocalSnapshot()
      void this.refreshDeviceRealtimeStatus()
      void this.restoreSlidersFromLatestCommands()
    }
  },

  /** 进入页 / 点击「重新加载」：失败则全屏错误态（Figma 1613:4270） */
  async loadDeviceDetailPrimary() {
    const deviceId = this.data.deviceId
    if (!deviceId) return
    try {
      const res = await DeviceApi.getDeviceStatus(deviceId, {
        showLoading: false,
        showError: false,
      })
      // #region agent log
      console.info('[agent-log][H4] loadDeviceDetailPrimary response', {
        deviceId,
        code: res?.code,
        msg: res?.msg,
        lastConnectTimeType: typeof res?.data?.lastConnectTime,
        lastConnectTime: res?.data?.lastConnectTime,
      })
      // #endregion
      if (res.code !== 0) {
        console.error('[device-detail] loadDeviceDetailPrimary business failed', {
          deviceId,
          code: res.code,
          msg: res.msg,
          data: res.data,
        })
        this.setData({ detailLoadFailed: true })
        return
      }
      this.setData({ detailLoadFailed: false })
      this.applyDeviceStatusToView(res.data ?? null)
      void this.restoreSlidersFromLatestCommands()
    } catch (e) {
      console.error('[device-detail] loadDeviceDetailPrimary request failed', {
        deviceId,
        error: getErrorMessage(e),
        raw: e,
      })
      this.setData({ detailLoadFailed: true })
    }
  },

  retryDeviceDetail() {
    void this.loadDeviceDetailPrimary()
  },

  goDeviceList() {
    wx.redirectTo({ url: '/pages/device-manage/index' })
  },

  applyDeviceStatusToView(st: DeviceStatusData | null | undefined) {
    const online = isDeviceOnline(st)
    const battery =
      typeof st?.batteryLevel === 'number' && Number.isFinite(st.batteryLevel)
        ? Math.max(0, Math.min(100, Math.round(st.batteryLevel)))
        : null
    const magicValueText = battery != null ? `${battery}%` : '--'
    const companionValueText = formatLastConnectAgo(st?.lastConnectTime)
    const wifiDescText = online ? '设备状态：已连接' : '设备状态：离线'
    this.setData({
      magicValueText,
      companionValueText,
      wifiDescText,
    })
  },

  async refreshDeviceRealtimeStatus() {
    const deviceId = this.data.deviceId
    if (!deviceId) return
    try {
      const res = await DeviceApi.getDeviceStatus(deviceId, {
        showLoading: false,
        showError: false,
      })
      // #region agent log
      console.info('[agent-log][H4] refreshDeviceRealtimeStatus response', {
        deviceId,
        code: res?.code,
        msg: res?.msg,
        lastConnectTimeType: typeof res?.data?.lastConnectTime,
        lastConnectTime: res?.data?.lastConnectTime,
      })
      // #endregion
      if (res.code !== 0) {
        console.warn('[device-detail] refreshDeviceRealtimeStatus business failed', {
          deviceId,
          code: res.code,
          msg: res.msg,
        })
        return
      }
      this.applyDeviceStatusToView(res.data ?? null)
    } catch (e) {
      console.warn('[device-detail] refreshDeviceRealtimeStatus request failed', {
        deviceId,
        error: getErrorMessage(e),
      })
      /* 状态刷新失败时保留当前展示，避免打断操作 */
    }
  },

  async restoreSlidersFromLatestCommands() {
    const deviceId = this.data.deviceId
    if (!deviceId) return
    try {
      const res = await DeviceApi.getLatestCommandStatus(deviceId, 30, {
        showLoading: false,
        showError: false,
      })
      if (res.code !== 0 || !res.data?.length) return

      const latestByCommand = selectLatestUsefulCommands(res.data)
      /** 本地快照存在时，避免用服务端仅含 colorTempMode 的记录覆盖精细色温滑块（亮度/音量回显为精确 percentage） */
      const localUi = readUiStateSnapshotByDeviceId(deviceId)
      const next = cloneParams(this.data.params)
      let changed = false
      Object.keys(latestByCommand).forEach((cmd) => {
        const row = latestByCommand[cmd]
        const params = pickCommandParams(row as unknown as Record<string, unknown>)
        if (!params) return
        if (cmd === 'light_color_temp' && localUi) {
          const hasKelvin = parseNumber(params.kelvin) != null
          if (!hasKelvin) return
        }
        const patch = parseSliderValueFromCommand(cmd, params)
        if (!patch) return
        const old = next[patch.idx]
        if (!old) return
        if (old.sliderValue === patch.sliderValue && old.value === patch.valueText) return
        next[patch.idx] = { ...old, sliderValue: patch.sliderValue, value: patch.valueText }
        changed = true
      })
      if (changed) {
        this.setData({ params: next })
        this.persistCurrentSliders()
      }
    } catch {
      /* 忽略恢复失败，保留当前值 */
    }
  },

  restoreSlidersFromLocalSnapshot() {
    const deviceId = this.data.deviceId
    if (!deviceId) return
    const snapshot = readUiStateSnapshotByDeviceId(deviceId)
    if (!snapshot) return

    let next = cloneParams(this.data.params)
    next = buildParamsAfterSliderMove(next, 0, snapshot.brightness)
    next = buildParamsAfterSliderMove(next, 1, snapshot.colorTemp)
    next = buildParamsAfterSliderMove(next, 2, snapshot.volume)
    this.setData({ params: next })
  },

  persistCurrentSliders() {
    const deviceId = this.data.deviceId
    if (!deviceId) return
    saveUiStateSnapshot(deviceId, this.data.params)
  },

  goBack() {
    wx.navigateBack()
  },

  goWifi() {
    wx.navigateTo({ url: '/pages/wifi-setup/index' })
  },

  onSliderChange(e: WechatMiniprogram.SliderChange) {
    const idx = Number(e.currentTarget.dataset.idx)
    const val = Number(e.detail.value)
    const rollback = cloneParams(this.data.params)
    const params = buildParamsAfterSliderMove(rollback, idx, val)
    this.setData({ params })
    this.persistCurrentSliders()
    void this.commitSliderControl(idx, val, rollback)
  },

  async commitSliderControl(idx: number, val: number, rollbackParams: ControlParamRow[]) {
    const deviceId = this.data.deviceId
    if (!deviceId) return

    const custom = { showLoading: false, showError: false, showSuccess: false }
    this.setData({
      controlStatusText: '指令下发中，正在等待设备确认...',
      controlStatusType: 'working',
    })

    try {
      await prepareDeviceRealtime()
      if (idx === 0) {
        const payload = { percentage: Math.round(val) }
        const res = await DeviceApi.lightBrightnessSet(
          { deviceId, brightness: Math.round(val) },
          custom,
        )
        if (res.code !== 0) {
          throw new Error(res.msg || '亮度设置失败')
        }
        const commandId = res.data?.commandId
        if (!commandId) throw new Error('亮度设置失败：缺少命令ID')
        rememberCommandSnapshot(commandId, deviceId, 'light_brightness_set', payload)
        await waitCommandFinished(commandId)
      } else if (idx === 1) {
        const k = kelvinFromSlider(val)
        const mode = kelvinToColorTempMode(k)
        const payload = { colorTempMode: mode, kelvin: k }
        const res = await DeviceApi.lightColorTemp({ deviceId, colorTempMode: mode }, custom)
        if (res.code !== 0) {
          throw new Error(res.msg || '色温设置失败')
        }
        const commandId = res.data?.commandId
        if (!commandId) throw new Error('色温设置失败：缺少命令ID')
        rememberCommandSnapshot(commandId, deviceId, 'light_color_temp', payload)
        await waitCommandFinished(commandId)
      } else if (idx === 2) {
        const payload = { percentage: Math.round(val) }
        const res = await DeviceApi.volumeSet(
          { deviceId, percentage: Math.round(val) },
          custom,
        )
        if (res.code !== 0) {
          throw new Error(res.msg || '音量设置失败')
        }
        const commandId = res.data?.commandId
        if (!commandId) throw new Error('音量设置失败：缺少命令ID')
        rememberCommandSnapshot(commandId, deviceId, 'volume_set', payload)
        await waitCommandFinished(commandId)
      }
      if (idx === 0) {
        trackPageAction(this, 'device_detail.light_brightness_change', {
          value: Math.round(val),
          deviceId,
        })
      } else if (idx === 1) {
        trackPageAction(this, 'device_detail.light_temperature_change', {
          value: kelvinFromSlider(val),
          deviceId,
        })
      } else if (idx === 2) {
        trackPageAction(this, 'device_detail.volume_change', {
          value: Math.round(val),
          deviceId,
        })
      }
      this.setData({
        controlStatusText: '设备执行成功',
        controlStatusType: 'success',
      })
    } catch (e) {
      const msg = e instanceof Error ? e.message : '控制失败，请重试'
      wx.showToast({ title: msg, icon: 'none' })
      this.setData({ params: rollbackParams })
      this.persistCurrentSliders()
      this.setData({
        controlStatusText: msg,
        controlStatusType: 'error',
      })
    }
  },

  async onCapturePhoto() {
    const deviceId = this.data.deviceId
    if (!deviceId) {
      wx.showToast({ title: '缺少设备信息', icon: 'none' })
      return
    }
    if (this.data.photoBusy) return

    this.setData({ photoBusy: true })
    this.setData({
      controlStatusText: '拍照指令下发中，正在等待设备确认...',
      controlStatusType: 'working',
    })
    wx.showLoading({ title: '发送拍照指令…', mask: true })
    try {
      await prepareDeviceRealtime()
      const res = await DeviceApi.capturePhoto(
        {
          deviceId,
          uploadUrl: CAPTURE_UPLOAD_URL_PLACEHOLDER,
          quality: 'high',
        },
        {
          showLoading: false,
          showError: false,
          showSuccess: false,
        },
      )
      if (res.code !== 0) {
        throw new Error(res.msg || '拍照指令发送失败')
      }
      const commandId = res.data?.commandId
      if (!commandId) {
        throw new Error('拍照指令发送失败：缺少命令ID')
      }
      await waitCommandFinished(commandId)
      this.setData({
        controlStatusText: '拍照指令已执行',
        controlStatusType: 'success',
      })
      wx.showToast({ title: '已发送拍照指令', icon: 'success' })
    } catch (e) {
      const msg = e instanceof Error ? e.message : '拍照失败，请重试'
      wx.showToast({ title: msg, icon: 'none' })
      this.setData({
        controlStatusText: msg,
        controlStatusType: 'error',
      })
    } finally {
      try {
        wx.hideLoading()
      } catch {
        /* ignore */
      }
      this.setData({ photoBusy: false })
    }
  },
})
