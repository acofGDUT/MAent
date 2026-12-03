import {
  getMemberUserInfo,
  uploadMemberAvatar,
} from '../../api/member-user'
import { getAccessToken } from '../../utils/request'
import { getStoredUserDisplayName, mergeStoredUserProfile, USER_INFO_STORAGE_KEY } from '../../utils/user-info'

const BIRTHDAY_STORAGE_KEY = 'profileBirthday'
const PROFILE_EDIT_CHEVRON_SRC = '/assets/images/profile_menu_chevron.svg'
const PROFILE_EDIT_ICON_SRC = '/assets/images/device_manage_edit_sm.svg'

const MAX_AVATAR_UPLOAD_BYTES = 500 * 1024
const AVATAR_COMPRESS_QUALITIES: readonly number[] = [80, 65, 50, 35]

function isoToSlash(iso: string): string {
  return iso.replace(/-/g, '/')
}

function formatBirthdayDisplay(iso: string): string {
  const m = /^(\d{4})-(\d{2})-(\d{2})$/.exec(iso)
  if (!m) return iso
  return `${m[1]}年${Number(m[2])}月${Number(m[3])}日`
}

function todayIso(): string {
  const d = new Date()
  const y = d.getFullYear()
  const m = String(d.getMonth() + 1).padStart(2, '0')
  const day = String(d.getDate()).padStart(2, '0')
  return `${y}-${m}-${day}`
}

function getLocalFileSizeBytes(filePath: string): Promise<number> {
  return new Promise((resolve) => {
    try {
      wx.getFileSystemManager().getFileInfo({
        filePath,
        success: (r) => resolve(typeof r.size === 'number' ? r.size : 0),
        fail: () => resolve(0),
      })
    } catch {
      resolve(0)
    }
  })
}

function compressImageOnce(src: string, quality: number): Promise<string> {
  return new Promise((resolve) => {
    wx.compressImage({
      src,
      quality,
      success: (res) => resolve(res.tempFilePath || src),
      fail: () => resolve(src),
    })
  })
}

async function compressAvatarForUpload(src: string): Promise<string> {
  let path = src
  for (let i = 0; i < AVATAR_COMPRESS_QUALITIES.length; i++) {
    const q = AVATAR_COMPRESS_QUALITIES[i]
    path = await compressImageOnce(path, q)
    const bytes = await getLocalFileSizeBytes(path)
    if (bytes === 0 || bytes <= MAX_AVATAR_UPLOAD_BYTES) {
      break
    }
  }
  return path
}

function isRemoteAvatar(value: string | undefined): value is string {
  return /^https?:\/\//i.test((value || '').trim())
}

function formatAccountDisplay(mobile?: string): string {
  return (mobile || '').trim() || '账号信息未完善'
}

function formatUserIdDisplay(id?: number | string): string {
  const value = String(id ?? '').trim()
  return value || ''
}

Page({
  data: {
    statusBarHeight: 0,
    navRightPadding: 24,
    birthday: '1990-01-08',
    showBirthdayModal: false,
    birthdayPickerValue: '1990-01-08',
    birthdayPickerEnd: todayIso(),
    birthdaySlashDisplay: '1990/01/08',
    birthdayDisplay: '1990年1月8日',
    fairyAvatarSrc: '',
    hasAvatar: false,
    displayNickname: '未设置昵称',
    userIdDisplay: '',
    accountDisplay: '账号信息未完善',
    chevronSrc: PROFILE_EDIT_CHEVRON_SRC,
    editIconSrc: PROFILE_EDIT_ICON_SRC,
    avatarUploadBusy: false,
  },

  onLoad() {
    const win = wx.getSystemInfoSync()
    let birthday = '1990-01-08'
    try {
      const saved = wx.getStorageSync(BIRTHDAY_STORAGE_KEY) as string | undefined
      if (saved && /^\d{4}-\d{2}-\d{2}$/.test(saved)) birthday = saved
    } catch {
      /* ignore */
    }
    const nick = getStoredUserDisplayName() || '未设置昵称'
    const localAvatar = (() => {
      try {
        const raw = wx.getStorageSync(USER_INFO_STORAGE_KEY)
        if (raw && typeof raw === 'object' && !Array.isArray(raw)) {
          const a = (raw as Record<string, unknown>).avatar
          return typeof a === 'string' && isRemoteAvatar(a) ? a.trim() : ''
        }
      } catch {
        /* ignore */
      }
      return ''
    })()
    const menu = wx.getMenuButtonBoundingClientRect()
    const windowWidth = typeof win.windowWidth === 'number' ? win.windowWidth : 375
    const navRightPadding = Math.max(
      24,
      Math.round(windowWidth - (menu?.left || windowWidth) + 8),
    )
    this.setData({
      statusBarHeight: win.statusBarHeight,
      navRightPadding,
      birthday,
      birthdayPickerValue: birthday,
      birthdayPickerEnd: todayIso(),
      birthdaySlashDisplay: isoToSlash(birthday),
      birthdayDisplay: formatBirthdayDisplay(birthday),
      displayNickname: nick,
      fairyAvatarSrc: localAvatar,
      hasAvatar: Boolean(localAvatar),
    })
  },

  onShow() {
    const nick = getStoredUserDisplayName()
    if (nick) {
      this.setData({ displayNickname: nick })
    }
    void this.refreshUserFromServer()
  },

  async refreshUserFromServer() {
    if (!getAccessToken()) return
    try {
      const res = await getMemberUserInfo()
      if (res.code !== 0 || !res.data) return
      const d = res.data
      const nick = (d.nickname || '').trim() || this.data.displayNickname
      const avatarSrc = isRemoteAvatar(d.avatar) ? d.avatar.trim() : ''
      this.setData({
        displayNickname: nick || '未设置昵称',
        userIdDisplay: formatUserIdDisplay(d.id),
        fairyAvatarSrc: avatarSrc,
        hasAvatar: Boolean(avatarSrc),
        accountDisplay: formatAccountDisplay(d.mobile),
      })
      mergeStoredUserProfile({
        nickname: nick || undefined,
        avatar: avatarSrc || undefined,
      })
    } catch {
      /* ignore */
    }
  },

  noop() {},

  goBack() {
    wx.navigateBack()
  },

  onAvatarTap() {
    const hasAvatar = this.data.hasAvatar
    wx.showActionSheet({
      itemList: hasAvatar ? ['查看大图', '修改头像'] : ['修改头像'],
      success: (res) => {
        if (hasAvatar && res.tapIndex === 0) {
          const url = this.data.fairyAvatarSrc
          wx.previewImage({ current: url, urls: [url] })
        } else {
          this.openAvatarSourcePicker()
        }
      },
    })
  },

  openAvatarSourcePicker() {
    if (this.data.avatarUploadBusy) return
    if (!getAccessToken()) {
      wx.showToast({ title: '请先登录', icon: 'none' })
      return
    }
    wx.showActionSheet({
      itemList: ['拍照上传', '相册上传'],
      success: (sheet) => {
        const sourceType = sheet.tapIndex === 0 ? (['camera'] as const) : (['album'] as const)
        wx.chooseMedia({
          count: 1,
          mediaType: ['image'],
          sourceType: [...sourceType],
          sizeType: ['compressed'],
          success: (r) => {
            const path = r.tempFiles[0]?.tempFilePath
            if (path) void this.handleAvatarPicked(path)
          },
          fail: (err: WechatMiniprogram.GeneralCallbackResult) => {
            const msg = String(err?.errMsg || '')
            if (/cancel|取消/i.test(msg)) return
            wx.showToast({ title: '无法选择图片，请检查权限', icon: 'none' })
          },
        })
      },
    })
  },

  async handleAvatarPicked(tempPath: string) {
    if (!getAccessToken()) {
      wx.showToast({ title: '请先登录', icon: 'none' })
      return
    }
    this.setData({ avatarUploadBusy: true })
    wx.showLoading({ title: '上传中', mask: true })
    try {
      let filePath = tempPath
      try {
        filePath = await compressAvatarForUpload(tempPath)
      } catch {
        /* 使用临时路径 */
      }

      const up = await uploadMemberAvatar(filePath)
      if (up.code !== 0 || !up.data) {
        wx.showToast({ title: (up.msg || '').trim() || '上传失败', icon: 'none' })
        return
      }
      const avatarUrl = up.data

      this.setData({ fairyAvatarSrc: avatarUrl, hasAvatar: true })
      mergeStoredUserProfile({ avatar: avatarUrl })
      wx.showToast({ title: '头像已更新', icon: 'success' })
    } catch (e) {
      const msg = e instanceof Error ? e.message : '操作失败'
      wx.showToast({ title: msg, icon: 'none' })
    } finally {
      wx.hideLoading()
      this.setData({ avatarUploadBusy: false })
    }
  },

  editNickname() {
    wx.navigateTo({ url: '/package-profile/pages/nickname-edit/index' })
  },

  onUserIdTap() {
    const userId = (this.data.userIdDisplay || '').trim()
    if (!userId) {
      wx.showToast({ title: '用户id未同步', icon: 'none' })
      return
    }
    wx.setClipboardData({
      data: userId,
      success: () => wx.showToast({ title: '已复制用户id', icon: 'none' }),
    })
  },

  onAccountTap() {
    wx.navigateTo({ url: '/package-profile/pages/phone-rebind/index' })
  },

  openBirthdayPicker() {
    const { birthday } = this.data
    this.setData({
      showBirthdayModal: true,
      birthdayPickerValue: birthday,
      birthdaySlashDisplay: isoToSlash(birthday),
      birthdayPickerEnd: todayIso(),
    })
  },

  closeBirthdayModal() {
    this.setData({ showBirthdayModal: false })
  },

  onBirthdayPickerChange(e: WechatMiniprogram.PickerChange) {
    const v = e.detail.value as string
    this.setData({
      birthdayPickerValue: v,
      birthdaySlashDisplay: isoToSlash(v),
    })
  },

  async confirmBirthday() {
    const v = this.data.birthdayPickerValue
    if (!/^\d{4}-\d{2}-\d{2}$/.test(v)) {
      wx.showToast({ title: '日期无效', icon: 'none' })
      return
    }
    try {
      wx.setStorageSync(BIRTHDAY_STORAGE_KEY, v)
      this.setData({
        birthday: v,
        birthdayDisplay: formatBirthdayDisplay(v),
        showBirthdayModal: false,
      })
      wx.showToast({ title: '已更新', icon: 'success' })
    } catch {
      wx.showToast({ title: '本地保存失败', icon: 'none' })
    }
  },
})
