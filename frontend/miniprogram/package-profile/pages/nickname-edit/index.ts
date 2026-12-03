import { getMemberUserInfo, updateMemberUserPreservingFields } from '../../../api/member-user'
import { getAccessToken } from '../../../utils/request'
import { getStoredUserDisplayName, mergeStoredUserProfile } from '../../../utils/user-info'

/** 与后端 `AppMemberUserUpdateReqVO` 中昵称 `@Size(max = 20)` 一致 */
const NICKNAME_MAX_LEN = 20

function computeNavBarInnerHeight(): number {
  try {
    const win = wx.getSystemInfoSync()
    const menu = wx.getMenuButtonBoundingClientRect()
    const topGap = menu.top - win.statusBarHeight
    return topGap * 2 + menu.height
  } catch {
    return 44
  }
}

Page({
  data: {
    statusBarHeight: 0,
    navBarInnerHeight: 44,
    nickname: '',
    saveBusy: false,
  },

  onLoad() {
    const win = wx.getSystemInfoSync()
    const navBarInnerHeight = computeNavBarInnerHeight()
    const local = getStoredUserDisplayName() || ''
    this.setData({
      statusBarHeight: win.statusBarHeight,
      navBarInnerHeight,
      nickname: local,
    })
    void this.bootstrapNicknameFromServer(local)
  },

  /**
   * 登录态下先拉服务端昵称再结束加载，避免请求返回时的 setData 打断正在输入的中文组合。
   */
  async bootstrapNicknameFromServer(localNick: string) {
    if (!getAccessToken()) return
    wx.showLoading({ title: '加载中', mask: true })
    try {
      const res = await getMemberUserInfo()
      if (res.code !== 0 || !res.data) return
      const server = (res.data.nickname || '').trim()
      if (server) {
        this.setData({ nickname: server })
      } else if (!localNick.trim()) {
        this.setData({ nickname: '' })
      }
    } catch {
      /* ignore */
    } finally {
      wx.hideLoading()
    }
  },

  goBack() {
    wx.navigateBack()
  },

  async onSave() {
    if (this.data.saveBusy) return
    const nick = this.data.nickname.trim()
    if (!nick) {
      wx.showToast({ title: '昵称不能为空', icon: 'none' })
      return
    }
    if (nick.length > NICKNAME_MAX_LEN) {
      wx.showToast({ title: `昵称最多${NICKNAME_MAX_LEN}个字`, icon: 'none' })
      return
    }
    if (!getAccessToken()) {
      wx.showToast({ title: '请先登录', icon: 'none' })
      return
    }

    this.setData({ saveBusy: true })
    wx.showLoading({ title: '保存中', mask: true })
    try {
      const res = await updateMemberUserPreservingFields({ nickname: nick })
      if (res.code !== 0) {
        const msg = (res.msg || '').trim() || '保存失败'
        wx.showToast({
          title: msg.length > 20 ? `${msg.slice(0, 20)}…` : msg,
          icon: 'none',
        })
        return
      }
      mergeStoredUserProfile({ nickname: nick })
      wx.showToast({ title: '保存成功', icon: 'success' })
      setTimeout(() => wx.navigateBack(), 600)
    } catch (e) {
      const msg = e instanceof Error ? e.message : '保存失败'
      wx.showToast({ title: msg, icon: 'none' })
    } finally {
      wx.hideLoading()
      this.setData({ saveBusy: false })
    }
  },
})
