const SKIN_DIARY_TAB_ROUTE = '/pages/skin-diary/index'

Page({
  data: {
    redirectFailed: false,
  },

  onLoad() {
    this.openSkinDiaryTab()
  },

  openSkinDiaryTab() {
    this.setData({ redirectFailed: false })
    wx.switchTab({
      url: SKIN_DIARY_TAB_ROUTE,
      fail: (error) => {
        console.error('[skin-diary-entry] switchTab failed', error)
        this.setData({ redirectFailed: true })
      },
    })
  },
})
