import { syncMessageNotifyEnabled } from '../../api/notify'
import { getMemberUserInfo } from '../../api/member-user'
import DeviceApi, { type DeviceListItem } from '../../api/device'
import { FIGMA_FAIRY_AVATAR } from '../../constants/figma-assets'
import { getStoredUserAvatarUrl, getStoredUserDisplayName, mergeStoredUserProfile } from '../../utils/user-info'
import { getAccessToken } from '../../utils/request'
import { syncCustomTabBarForPage } from '../../utils/skin-diary-tab'
import { promptAccountCancellationIfNeeded } from '../../utils/account-cancel-guard'
import { trackPageAction } from '../../utils/behavior-tracker'
import { clearAuthSessionStorage, reLaunchToSplashAfterLogout } from '../../utils/session-cleanup'
import { persistDeviceNameForDeviceId, resolveDeviceDisplayName, formatDeviceCompanionDuration } from '../../utils/device-display-names'
import {
  CUSTOMER_SERVICE_PHONE_DIAL,
  CUSTOMER_SERVICE_PHONE_DISPLAY,
  digitsForPhoneCall,
} from '../../utils/customer-service'

/** 订阅消息模板 ID（微信公众平台 → 功能 → 订阅消息，与 wx.requestSubscribeMessage 的 tmplIds 一致） */
const TEMPLATE_ID = 'p-DK-Rkiyh6cXOWBmBCPC7BYQvJANYhmRgkpFf4Zxcw'

/** 与 chat / chat-detail 一致（Figma MCP 图，不入包） */
const PROFILE_FAIRY_SRC = FIGMA_FAIRY_AVATAR
/** Figma 368:4481 设备管理 / 消息通知 / 设置 行图标（本地 SVG） */
const PROFILE_DEVICE_ICON_SRC = '/assets/images/profile_menu_device.svg'
const PROFILE_NOTIFY_ICON_SRC = '/assets/images/profile_menu_notify.svg'
const PROFILE_SETTINGS_ICON_SRC = '/assets/images/profile_menu_settings.svg'
const PROFILE_CONTACT_ICON_SRC = '/assets/images/profile_menu_contact.svg'
const PROFILE_LOGOUT_ICON_SRC = '/assets/images/profile_menu_logout.svg'
const PROFILE_REPORT_ICON_SRC = '/assets/images/profile_menu_report.svg'
const PROFILE_CHEVRON_SRC = '/assets/images/profile_menu_chevron.svg'
const PROFILE_DEVICE_EDIT_SRC = '/assets/images/device_manage_edit_sm.svg'
const PROFILE_DEVICE_MAGIC_SRC = '/assets/images/device_detail_stat_magic.svg'
const PROFILE_DEVICE_TIME_SRC = '/assets/images/device_detail_stat_time.svg'
/** 未登录占位头像（设计稿 PNG） */
const PROFILE_GUEST_AVATAR_SRC = '/assets/images/profile_guest_avatar.png'
const BIRTHDAY_STORAGE_KEY = 'profileBirthday'

/** 与后端约定：仅明确为「开」时为 true；null/undefined/其它一律关（默认关） */
function parseSubscribeMessageNotifyOn(v: unknown): boolean {
  if (v === true) return true
  if (v === false) return false
  if (typeof v === 'number' && v === 1) return true
  if (typeof v === 'number' && v === 0) return false
  if (typeof v === 'string') {
    const s = v.trim().toLowerCase()
    if (s === '1' || s === 'true') return true
    if (s === '0' || s === 'false' || s === '') return false
  }
  return false
}

function readCachedBirthday(): string {
  try {
    const value = wx.getStorageSync(BIRTHDAY_STORAGE_KEY)
    if (typeof value === 'string' && /^\d{4}-\d{2}-\d{2}$/.test(value)) {
      return value
    }
  } catch {
    /* 本地缓存不可用时使用未设置态 */
  }
  return '未设置'
}

function resolveProfileInitial(name: string): string {
  const normalized = name.trim()
  if (!normalized || normalized === '未设置昵称') return '我'
  return Array.from(normalized)[0] || '我'
}

function isDeviceOnline(device: Pick<DeviceListItem, 'status' | 'mqttStatus'>): boolean {
  return device.status === 1 || device.mqttStatus === 1
}

function formatDeviceLastUsed(lastConnectTime?: string, online = false): string {
  const prefix = online ? '最近使用' : '最后在线'
  const raw = (lastConnectTime || '').trim()
  if (!raw) return online ? '设备状态已同步' : '暂无最近在线时间'
  const date = new Date(raw.replace(' ', 'T'))
  if (Number.isNaN(date.getTime())) return online ? '设备状态已同步' : '暂无最近在线时间'
  const today = new Date()
  const startOfToday = new Date(today.getFullYear(), today.getMonth(), today.getDate()).getTime()
  const startOfThatDay = new Date(date.getFullYear(), date.getMonth(), date.getDate()).getTime()
  const dayDiff = Math.round((startOfToday - startOfThatDay) / 86400000)
  const hours = String(date.getHours()).padStart(2, '0')
  const minutes = String(date.getMinutes()).padStart(2, '0')
  if (dayDiff === 0) return `${prefix} · 今天${hours}:${minutes}`
  if (dayDiff === 1) return `${prefix} · 昨天${hours}:${minutes}`
  return `${prefix} · ${date.getMonth() + 1}月${date.getDate()}日`
}

function formatAccountInfo(mobile?: string): string {
  const value = (mobile || '').trim()
  return value || '账号信息未完善'
}

Page({
  data: {
    statusBarHeight: 0,
    /** 无 token 时展示未登录态（Figma 870:15299），有 token 展示精灵档案 */
    isLoggedIn: false,
    guestAvatarSrc: PROFILE_GUEST_AVATAR_SRC,
    /** 与后端一致前默认为关；TODO: onShow 中请求用户信息拉取服务端开关 */
    notifyOn: false,
    /** 防止重复点击；异步流程中禁用 switch */
    notifySwitchBusy: false,
    fairyAvatarSrc: PROFILE_FAIRY_SRC,
    hasProfileAvatar: false,
    profileUserName: '未设置昵称',
    profileUserInitial: '我',
    profileUserSub: '个人资料与账号信息',
    profileBirthday: '未设置',
    profileAccount: '账号信息未完善',
    deviceOverviewLoading: false,
    deviceOverviewError: false,
    deviceCount: 0,
    devicePagerDots: [] as { id: number; active: boolean }[],
    onlineDeviceCount: 0,
    primaryDeviceId: 0,
    primaryDeviceName: '',
    primaryDeviceStatus: '',
    primaryDeviceOnline: false,
    primaryDeviceHint: '',
    primaryDeviceBattery: '',
    primaryDeviceBindDuration: '',
    deviceImageSrc: PROFILE_DEVICE_ICON_SRC,
    notifyImageSrc: PROFILE_NOTIFY_ICON_SRC,
    settingsImageSrc: PROFILE_SETTINGS_ICON_SRC,
    contactImageSrc: PROFILE_CONTACT_ICON_SRC,
    logoutImageSrc: PROFILE_LOGOUT_ICON_SRC,
    reportImageSrc: PROFILE_REPORT_ICON_SRC,
    deviceEditSrc: PROFILE_DEVICE_EDIT_SRC,
    deviceMagicSrc: PROFILE_DEVICE_MAGIC_SRC,
    deviceTimeSrc: PROFILE_DEVICE_TIME_SRC,
    chevronSrc: PROFILE_CHEVRON_SRC,
    /** 联系客服弹窗 */
    showContactModal: false,
    contactPhoneDisplay: '',
    contactPhoneDial: '',
    /** 退出登录确认弹窗 */
    showLogoutModal: false,
    showLoginSheet: false,
  },
  onLoad() {
    this.setData({ statusBarHeight: wx.getSystemInfoSync().statusBarHeight })
  },
  onShow() {
    const token = wx.getStorageSync('token')
    const loggedIn = !!token
    const displayName = getStoredUserDisplayName()
    const cachedAvatar = getStoredUserAvatarUrl()
    this.setData({
      isLoggedIn: loggedIn,
      fairyAvatarSrc: loggedIn && cachedAvatar ? cachedAvatar : PROFILE_FAIRY_SRC,
      hasProfileAvatar: loggedIn && !!cachedAvatar,
      profileUserName: displayName || '未设置昵称',
      profileUserInitial: resolveProfileInitial(displayName || ''),
      profileUserSub: loggedIn ? '个人资料与账号信息' : '登录后查看个人资料',
      profileBirthday: readCachedBirthday(),
      profileAccount: loggedIn ? '账号信息读取中' : '登录后同步账号信息',
    })
    syncCustomTabBarForPage(this, 'profile')
    if (!this.data.showLoginSheet) {
      const tb = this.getTabBar()
      if (tb) tb.setData({ hidden: false })
    }
    if (loggedIn && getAccessToken()) {
      void this.refreshMemberBriefFromServer()
      void this.refreshDeviceOverview()
    } else {
      this.setData({
        deviceOverviewLoading: false,
        deviceOverviewError: false,
        deviceCount: 0,
        devicePagerDots: [],
        onlineDeviceCount: 0,
        primaryDeviceId: 0,
        primaryDeviceName: '',
        primaryDeviceStatus: '',
        primaryDeviceOnline: false,
        primaryDeviceHint: '',
        primaryDeviceBattery: '',
        primaryDeviceBindDuration: '',
      })
    }
  },

  /** 登录态下轻量拉取会员信息，同步头像/昵称到 Tab 展示与本地缓存 */
  async refreshMemberBriefFromServer() {
    try {
      const res = await getMemberUserInfo()
      if (res.code !== 0 || !res.data) return
      const d = res.data
      promptAccountCancellationIfNeeded(d)
      const nick = (d.nickname || '').trim()
      const av = (d.avatar || '').trim()
      mergeStoredUserProfile({
        nickname: nick || undefined,
        avatar: /^https?:\/\//i.test(av) ? av : undefined,
      })
      const displayName = nick || getStoredUserDisplayName() || '未设置昵称'
      const avatarUrl = /^https?:\/\//i.test(av) ? av : getStoredUserAvatarUrl()
      const notifyPatch = { notifyOn: parseSubscribeMessageNotifyOn(d.subscribeMessageNotify) }
      this.setData({
        profileUserName: displayName,
        profileUserInitial: resolveProfileInitial(displayName),
        profileUserSub: '个人资料与账号信息',
        fairyAvatarSrc: avatarUrl || PROFILE_FAIRY_SRC,
        hasProfileAvatar: /^https?:\/\//i.test(avatarUrl),
        profileBirthday: readCachedBirthday(),
        profileAccount: formatAccountInfo(d.mobile),
        ...notifyPatch,
      })
    } catch {
      /* ignore */
    }
  },

  /** 首页仅展示主设备摘要，完整设备管理仍由原页面负责。 */
  async refreshDeviceOverview() {
    this.setData({ deviceOverviewLoading: true, deviceOverviewError: false })
    try {
      const res = await DeviceApi.getDeviceList({
        showLoading: false,
        showError: false,
      })
      if (res.code !== 0) {
        this.setData({ deviceOverviewLoading: false, deviceOverviewError: true })
        return
      }
      const items = res.data || []
      const primary = items.find((item) => item.isPrimary) || items[0]
      const onlineDeviceCount = items.filter(isDeviceOnline).length
      const online = primary ? isDeviceOnline(primary) : false
      this.setData({
        deviceOverviewLoading: false,
        deviceOverviewError: false,
        deviceCount: items.length,
        devicePagerDots: items.map((item, index) => ({
          id: item.deviceId || index,
          active: primary ? item === primary : index === 0,
        })),
        onlineDeviceCount,
        primaryDeviceId: primary ? primary.deviceId : 0,
        primaryDeviceName: primary ? resolveDeviceDisplayName(primary.deviceId, primary.deviceName) : '',
        primaryDeviceStatus: primary ? (online ? '在线' : '离线') : '',
        primaryDeviceOnline: online,
        primaryDeviceHint: primary ? formatDeviceLastUsed(primary.lastConnectTime, online) : '',
        primaryDeviceBattery: primary && primary.batteryLevel != null
          ? `${primary.batteryLevel}%`
          : '--',
        primaryDeviceBindDuration: primary ? formatDeviceCompanionDuration(primary.bindAt) : '',
      })
    } catch {
      this.setData({ deviceOverviewLoading: false, deviceOverviewError: true })
    }
  },
  /** 精灵服务未登录入口：在当前页拉起半屏登录弹窗 */
  goLogin() {
    this.setData({ showLoginSheet: true })
    // 隐藏底部 tabBar，避免盖在半屏弹窗之上
    const tb = this.getTabBar()
    if (tb) tb.setData({ hidden: true })
  },

  onLoginSheetMaskTap() {
    this.setData({ showLoginSheet: false })
    const tb = this.getTabBar()
    if (tb) tb.setData({ hidden: false })
  },

  onLoginSheetSuccess() {
    this.setData({ showLoginSheet: false })
    const tb = this.getTabBar()
    if (tb) tb.setData({ hidden: false })
    // 刷新登录态
    const token = wx.getStorageSync('token')
    if (token) {
      this.setData({ isLoggedIn: true })
      void this.refreshMemberBriefFromServer()
      void this.refreshDeviceOverview()
    }
  },

  goPhoneLoginFromSheet() {
    this.setData({ showLoginSheet: false })
    const tb = this.getTabBar()
    if (tb) tb.setData({ hidden: false })
    wx.navigateTo({ url: '/pages/phone-login/index?from=profile' })
  },

  goLoginAgreement() {
    wx.navigateTo({ url: '/pages/legal/index?type=agreement' })
  },

  goLoginPrivacy() {
    wx.navigateTo({ url: '/pages/legal/index?type=privacy' })
  },
  goProfile() { wx.navigateTo({ url: '/pages/profile-edit/index' }) },
  goDevice() {
    wx.navigateTo({ url: '/pages/device-manage/index' })
  },
  onEmptyDeviceTap() {
    if (this.data.deviceOverviewError) {
      void this.refreshDeviceOverview()
      return
    }
    this.bindDevice()
  },
  bindDevice() {
    if (!this.data.isLoggedIn) {
      this.goLogin()
      return
    }
    wx.navigateTo({
      url: '/pages/bind-mirror/index',
      fail: () => wx.showToast({ title: '无法打开绑定页', icon: 'none' }),
    })
  },
  onEditName() {
    const deviceId = this.data.primaryDeviceId
    if (!deviceId) return
    const current = this.data.primaryDeviceName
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
        persistDeviceNameForDeviceId(deviceId, raw)
        this.setData({ primaryDeviceName: raw })
        wx.showToast({ title: '已保存', icon: 'success' })
      },
    })
  },
  goReportHistory() {
    if (!this.data.isLoggedIn) {
      this.goLogin()
      return
    }
    wx.navigateTo({ url: '/package-report/pages/deep-report-history/index' })
  },
  toggleNotify(e: WechatMiniprogram.SwitchChange) {
    const nextOn = e.detail.value
    const prevOn = this.data.notifyOn

    if (nextOn === prevOn) {
      return
    }

    if (!this.data.isLoggedIn) {
      this.setData({ notifyOn: false })
      wx.showToast({ title: '请先登录', icon: 'none' })
      return
    }

    if (nextOn) {
      this.openNotifyAfterSubscribe()
    } else {
      this.closeNotifyAfterApi()
    }
  },

  /** 关 -> 开：先保持关闭态，订阅授权成功后再调后端，最后亮灯 */
  openNotifyAfterSubscribe() {
    this.setData({ notifyOn: false, notifySwitchBusy: true })

    const tmplIds = TEMPLATE_ID ? [TEMPLATE_ID] : []
    if (!tmplIds.length) {
      this.setData({ notifySwitchBusy: false })
      wx.showToast({
        title: '未配置订阅模板',
        icon: 'none',
      })
      return
    }

    wx.requestSubscribeMessage({
      tmplIds,
      success: (res) => {
        const status = (res as Record<string, string>)[TEMPLATE_ID]
        const accepted = status === 'accept'

        if (!accepted) {
          this.setData({ notifyOn: false, notifySwitchBusy: false })
          wx.showToast({ title: '已取消授权', icon: 'none' })
          return
        }

        void this.persistNotifyOnAfterSubscribeAccepted()
      },
      fail: () => {
        this.setData({ notifyOn: false, notifySwitchBusy: false })
        wx.showToast({ title: '已取消授权', icon: 'none' })
      },
    })
  },

  async persistNotifyOnAfterSubscribeAccepted() {
    try {
      const body = await syncMessageNotifyEnabled(true)
      if (body.code === 0) {
        this.setData({ notifyOn: true, notifySwitchBusy: false })
        trackPageAction(this, 'profile.notification_change', { value: true })
        return
      }
      this.setData({ notifyOn: false, notifySwitchBusy: false })
      wx.showToast({ title: body.msg || '开启失败', icon: 'none' })
    } catch {
      this.setData({ notifyOn: false, notifySwitchBusy: false })
      wx.showToast({ title: '开启失败', icon: 'none' })
    }
  },

  /** 开 -> 关：不调微信授权，仅后端；失败则回滚为开启 */
  async closeNotifyAfterApi() {
    this.setData({ notifyOn: true, notifySwitchBusy: true })

    try {
      const body = await syncMessageNotifyEnabled(false)
      if (body.code === 0) {
        this.setData({ notifyOn: false, notifySwitchBusy: false })
        trackPageAction(this, 'profile.notification_change', { value: false })
        return
      }
      this.setData({ notifyOn: true, notifySwitchBusy: false })
      wx.showToast({ title: '关闭失败', icon: 'none' })
    } catch {
      this.setData({ notifyOn: true, notifySwitchBusy: false })
      wx.showToast({ title: '关闭失败', icon: 'none' })
    }
  },
  goSettings() {
    wx.navigateTo({ url: '/package-profile/pages/settings/index' })
  },

  /** Figma 1613:1765 — 联系客服：弹窗展示虚拟号，用户确认后拨打 */
  goContactService() {
    const display = (CUSTOMER_SERVICE_PHONE_DISPLAY || '').trim()
    if (!display) {
      wx.showToast({ title: '客服号码未配置', icon: 'none' })
      return
    }
    const num = digitsForPhoneCall(display, CUSTOMER_SERVICE_PHONE_DIAL)
    if (!num) {
      wx.showToast({ title: '客服号码格式无效', icon: 'none' })
      return
    }
    this.setData({
      showContactModal: true,
      contactPhoneDisplay: display,
      contactPhoneDial: num,
    })
  },

  preventContactModalScroll() {
    /* 遮罩层阻止底层页面滚动 */
  },

  onContactModalMaskTap() {
    this.setData({ showContactModal: false })
  },

  onContactModalCancel() {
    this.setData({ showContactModal: false })
  },

  onContactModalCall() {
    const num = (this.data.contactPhoneDial || '').replace(/\D/g, '')
    if (!num) {
      this.setData({ showContactModal: false })
      return
    }
    wx.makePhoneCall({
      phoneNumber: num,
      complete: () => {
        this.setData({ showContactModal: false })
      },
      fail: () => {
        wx.showToast({ title: '无法拨打电话', icon: 'none' })
      },
    })
  },
  onLogout() {
    this.setData({ showLogoutModal: true })
  },

  preventLogoutModalScroll() {
    /* 遮罩层阻止底层页面滚动 */
  },

  onLogoutModalMaskTap() {
    this.setData({ showLogoutModal: false })
  },

  onLogoutModalCancel() {
    this.setData({ showLogoutModal: false })
  },

  onLogoutModalConfirm() {
    this.setData({ showLogoutModal: false })
    clearAuthSessionStorage()
    wx.clearStorageSync()
    reLaunchToSplashAfterLogout()
  },
})
