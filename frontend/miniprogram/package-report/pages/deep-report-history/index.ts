
const { getReportList } = require('../../../services/deepreport')

const REPORT_ICON_SRC = '/assets/images/profile_menu_report.svg'
const NAV_SUBTITLE_BASE = '阶段性完整分析'

function parseReportDate(createTime?: string): Date | null {
  const raw = (createTime || '').trim()
  if (!raw) return null
  const date = new Date(raw.includes('T') ? raw : raw.replace(' ', 'T'))
  return Number.isNaN(date.getTime()) ? null : date
}

function formatMonthLabel(createTime?: string): string {
  const date = parseReportDate(createTime)
  if (!date) return '深度报告'
  return `${date.getFullYear()}年${date.getMonth() + 1}月`
}

interface ReportRow {
  reportId: string
  monthLabel: string
  featured: boolean
}

Page({
  data: {
    statusBarHeight: 0,
    navRightPadding: 24,
    reportIconSrc: REPORT_ICON_SRC,
    navSubtitle: NAV_SUBTITLE_BASE,
    reports: [] as ReportRow[],
    showEmpty: false,
    loading: true,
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
    void this._loadData()
  },

  _loadData() {
    this.setData({ loading: true })
    getReportList(50).then((list: Array<{
      reportId?: string
      summary?: string
      createTime?: string
    }>) => {
      if (!list || list.length === 0) {
        this.setData({
          reports: [],
          navSubtitle: NAV_SUBTITLE_BASE,
          showEmpty: true,
          loading: false,
        })
        return
      }

      const reports: ReportRow[] = list.map((item, index) => {
        const featured = index === 0
        return {
          reportId: String(item.reportId || ''),
          monthLabel: formatMonthLabel(item.createTime),
          featured,
        }
      }).filter((item) => item.reportId)

      this.setData({
        reports,
        navSubtitle: `${NAV_SUBTITLE_BASE} · 共${reports.length}份`,
        showEmpty: reports.length === 0,
        loading: false,
      })
    }).catch(() => {
      this.setData({
        reports: [],
        navSubtitle: NAV_SUBTITLE_BASE,
        showEmpty: true,
        loading: false,
      })
    })
  },

  handleCardTap(e: WechatMiniprogram.BaseEvent) {
    const reportId = (e.currentTarget.dataset as { reportId: string }).reportId
    if (!reportId) return
    wx.navigateTo({ url: `/package-report/pages/deep-report/index?reportId=${reportId}` })
  },

  goBack() {
    wx.navigateBack()
  },
})
