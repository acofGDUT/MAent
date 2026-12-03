/** 兼容旧路径：不再作为 Tab。产品入口是 Agent 中枢 `pages/chat-detail`。 */
Page({
  onShow() {
    wx.switchTab({ url: '/pages/chat-detail/index' })
  },
})
