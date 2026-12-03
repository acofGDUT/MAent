/** Agent Tab 即中枢页。switchTab 不能带 query。 */
export const HUB_GENIE_CHAT_URL = '/pages/chat-detail/index'

export function openGenieHub(): void {
  wx.switchTab({ url: HUB_GENIE_CHAT_URL })
}
