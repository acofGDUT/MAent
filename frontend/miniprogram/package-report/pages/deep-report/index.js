const { getLatestReport, getReport, markRead, getGrowthChart, regenerateReport } = require('../../../services/deepreport')
const { hasDeepReportContent } = require('../../../utils/deep-report-payload')
const { trackPageContentReady } = require('../../../utils/behavior-tracker')

const TAB_BG_STYLES = {
  overview: '#fbfafb',
  decode:   '#fbfafb',
  secret:   '#fbfafb',
  track:    'linear-gradient(180deg, #f5f3f5 0%, #f3f1f3 55%, #f6f2f4 100%)',
  more:     'linear-gradient(180deg, #ffffff 0%, #ffffff 38%, #f4f9fd 62%, #eaf2f8 82%, #f0edf4 100%)',
}

// 导航栏背景：与页面底色对应的半透明磨砂感渐变
const TAB_HEADER_BG = {
  overview: 'linear-gradient(180deg, rgba(255,252,248,0.98) 0%, rgba(255,249,242,0.96) 70%, rgba(253,246,238,0.94) 100%)',
  decode:   'linear-gradient(180deg, rgba(253,251,255,0.98) 0%, rgba(251,248,255,0.96) 70%, rgba(248,240,252,0.94) 100%)',
  secret:   'linear-gradient(180deg, rgba(255,253,252,0.98) 0%, rgba(255,251,250,0.96) 70%, rgba(255,247,245,0.94) 100%)',
  track:    'linear-gradient(180deg, rgba(255,255,255,0.98) 0%, rgba(253,250,252,0.96) 70%, rgba(247,242,245,0.94) 100%)',
  more:     'linear-gradient(180deg, rgba(247,251,255,0.98) 0%, rgba(244,249,253,0.96) 70%, rgba(234,242,248,0.94) 100%)',
}

// 导航栏底部分割线颜色
const TAB_DIVIDER_COLOR = {
  overview: 'rgba(238,224,204,0.8)',
  decode:   'rgba(210,195,235,0.8)',
  secret:   'rgba(235,210,205,0.8)',
  track:    'rgba(240,218,226,0.8)',
  more:     'rgba(195,220,242,0.8)',
}

// coreMetric 已由数据库 slow_model_reports.overview_json.radarDimensions[].coreMetric 提供，无需前端静态配置

Page({
  data: {
    isLoggedIn: true,
    reportLoadState: 'idle',
    reportLoadMessage: '',
    statusBarHeight: 0,
    activeTab: 'overview',
    pageBgStyle: TAB_BG_STYLES.overview,
    pageHeaderBgStyle: TAB_HEADER_BG.overview,
    pageHeaderBorderColor: TAB_DIVIDER_COLOR.overview,

    tabIcons: [
      '/assets/icons/report-tab-overview.svg',
      '/assets/icons/report-tab-decode.svg',
      '/assets/icons/report-tab-secret.svg',
      '/assets/icons/report-tab-track.svg',
      '/assets/icons/report-tab-more.svg',
    ],

    // 以下字段由 API 响应后通过 _distributePageData() 分发，初始为空
    reportDate: '',
    reportType: '深度检测报告',
    hasOverview: false,
    hasOverviewData: false,
    hasRadarData: false,
    introText: '',

    radarDimensions: [],
    radarOverview: [],

    skinSignalCount: 0,
    skinSignalTags: [],
    skinSignalTextTop: '',
    skinSignalFooter: '',
    skinSignalImageUrl: '',
    skinSignalLocationLabels: [],

    skinStage: '',
    skinOilType: '',
    skinOilDesc: '',
    skinAttributeIntroText: '',

    // 注意：signal.tags 由 Python 深度报告服务从 user_query.用户愿望 解析

    // Tab2 数据（传给 skin-decode 组件）
    decodeBannerText: '',
    decodeSignals: [],

    // Tab3 数据（传给 magic-prescription 组件）
    secretIntroText: '',
    secretLocationText: '',
    secretMorningSteps: [],
    secretEveningSteps: [],
    secretInternalSteps: [],
    secretFocusTags: [],  // 用户心愿标签（从 user_query.用户愿望 解析），由深度分析模块生成

    // Tab4 数据（传给 growth-tracking 组件）
    trackTalentTags: [],
    trackSignalItems: [],
    chartPoints: [],
    chartTick: 0,
    isPageScrolling: false,
    dayNumber: 1,
    isFirstReport: true,

    isOverviewExpanded: true,
    isFairyWhisperExpanded: false,
    sparkleSrc: '/assets/images/chat_nav_sparkle_right_8709824.svg',
    navRightPadding: 24,
  },

  onLoad() {
    const win = wx.getSystemInfoSync()
    const menu = wx.getMenuButtonBoundingClientRect()
    const windowWidth = typeof win.windowWidth === 'number' ? win.windowWidth : 375
    this.setData({
      statusBarHeight: win.statusBarHeight,
      navRightPadding: Math.max(
        24,
        Math.round(windowWidth - (menu && menu.left ? menu.left : windowWidth) + 8),
      ),
    })
  },

  onShow() {
    const token = wx.getStorageSync('token')
    if (!token) {
      this.setData({ isLoggedIn: false })
      return
    }
    this.setData({ isLoggedIn: true })
    const pages = getCurrentPages()
    const currentPage = pages[pages.length - 1]
    // 只使用 URL 参数中的 reportId，不使用硬编码的测试 ID
    const reportId = (currentPage && currentPage.options && currentPage.options.reportId) || ''
    // 只在首次或 reportId 变化时重新加载
    if (this._loadedReportId === reportId && this._loadedReportId !== '') return
    this._loadedReportId = reportId
    // reportId 变化时重置成长图加载标记，下次切到 Tab4 重新拉
    this._growthChartLoaded = false
    this.setData({ chartPoints: [], chartTick: 0, dayNumber: 1, isFirstReport: true })
    this._loadReport(reportId)
  },

  handleGoLogin() {
    wx.navigateTo({ url: '/pages/activate/index' })
  },

  async _loadReport(reportId) {
    if (this._isLoading) return
    this._isLoading = true
    this.setData({ reportLoadState: 'loading', reportLoadMessage: '正在读取深度报告…' })
    try {
      let id = reportId
      if (!id) {
        // 没有指定 reportId，获取当前登录用户的最新报告
        const latest = await getLatestReport()
        if (!latest || !latest.reportId) {
          console.warn('[report] 暂无报告数据')
          this.setData({
            reportLoadState: 'empty',
            reportLoadMessage: '还没有生成深度报告，请先在对话中告诉魔镜精灵“生成深度报告”。',
          })
          return
        }
        id = latest.reportId
      }
      // 记录真实打开的报告 ID。聊天页入口不带 reportId 时，后续 Tab4 成长图
      // 仍必须按当前报告快照拉取，不能走 /growth-chart 的全量兼容路径。
      this._loadedReportId = id
      const report = await getReport(id)
      console.log('[report] getReport raw:', JSON.stringify(report).slice(0, 300))
      if (report && report.pageData && hasDeepReportContent(report)) {
        this._distributePageData(report)
        this.setData({ reportLoadState: 'ready', reportLoadMessage: '' })
        trackPageContentReady(this, 'deep_report.content_ready')
        markRead(id).catch(() => {})
        if (this.data.activeTab === 'track' && !this._growthChartLoaded) {
          this._loadGrowthChart()
        }
      } else {
        console.warn('[report] report 或 pageData 为空', report)
        this.setData({
          reportLoadState: 'unavailable',
          reportLoadMessage: '这份报告的数据生成不完整，请返回对话重新生成深度报告。',
        })
      }
    } catch (e) {
      console.error('[report] 加载报告失败', e)
      this.setData({
        reportLoadState: 'error',
        reportLoadMessage: '深度报告加载失败，请稍后重试。',
      })
    } finally {
      this._isLoading = false
    }
  },

  /**
   * 拆分 signal.footer 为上下两部分
   * 示例："你许的关于...的小愿望，魔镜都听见啦！下面我们逐一破译这4个信号背后的原因。"
   *  -> { textTop: "你许的关于...的小愿望，魔镜都听见啦！", footer: "下面我们逐一破译这4个信号背后的原因。" }
   */
  _splitSignalText(footer) {
    if (!footer) return { skinSignalTextTop: '', skinSignalFooter: '' }
    // 按句号分割，但保留第一句末尾的感叹号/句号
    const match = footer.match(/^(.*?[。！])(.*)$/)
    if (match) {
      return {
        skinSignalTextTop: match[1].trim(),
        skinSignalFooter: match[2].trim()
      }
    }
    return { skinSignalTextTop: '', skinSignalFooter: footer }
  },

  /**
   * 将 API 返回的 pageData 分发到各 Tab 所需的 data 字段
   */
  _distributePageData(report) {
    const { pageData, createTime } = report
    const overview  = pageData.overview  || {}
    const decode    = pageData.decode    || {}
    const secret    = pageData.secret    || {}
    const track     = pageData.track     || {}

    // reportDate：将 createTime 格式化为 "YYYY年M月D日"
    const date = createTime ? new Date(createTime) : new Date()
    const reportDate = `${date.getFullYear()}年${date.getMonth() + 1}月${date.getDate()}日`

    // 雷达图：coreMetric 已由数据库提供，直接使用
    const radarDimensions = (overview.radarDimensions || [])
    const radarOverview = radarDimensions.map(d => ({ ...d }))

    const signal = overview.signal || {}
    const skinAttr = overview.skinAttribute || {}
    const decodeSignals = Array.isArray(decode.signals) ? decode.signals : []
    const fallbackSignalTags = decodeSignals
      .map(item => item && (item.name || item.label))
      .filter(Boolean)
    const hasOverviewData = Object.keys(overview).length > 0
    const hasRadarData = radarDimensions.length > 0

    console.log('[report] decode:', JSON.stringify(decode).slice(0, 500))
    console.log('[report] decode.signals count:', (decode.signals || []).length)
    if (decode.signals && decode.signals.length > 0) {
      console.log('[report] first signal:', JSON.stringify(decode.signals[0]).slice(0, 300))
    }

    this.setData({
      reportDate,

      // Tab1 — 肌肤全貌
      introText: overview.introText || (
        decodeSignals.length > 0
          ? '本次深层分析已完成，概览指标暂未完整生成，可先查看“深层破译”和“护理方案”。'
          : ''
      ),
      hasOverviewData,
      hasRadarData,
      radarDimensions,
      radarOverview,
      skinSignalCount: signal.count || decodeSignals.length,
      skinSignalTags: signal.tags || fallbackSignalTags,
      ...this._splitSignalText(
        signal.footer || (decodeSignals.length > 0 ? `本次共识别出${decodeSignals.length}个重点肌肤信号，可前往深层破译查看完整分析。` : '')
      ),
      skinSignalImageUrl: signal.imageUrl || '',
      skinSignalLocationLabels: signal.locationLabels || [],
      skinStage: skinAttr.stage || '',
      skinOilType: skinAttr.oilType || '',
      skinOilDesc: skinAttr.oilDesc || '',
      skinAttributeIntroText: skinAttr.introText || '',

      // Tab2 — 深层破译
      decodeBannerText: decode.bannerText || '',
      decodeSignals,

      // Tab3 — 魔法秘典
      // 注意：focusTags 由 Java Agent 层根据用户愿望生成
      secretIntroText: secret.introText || '',
      secretLocationText: secret.locationText || '',
      secretMorningSteps: secret.morningSteps || [],
      secretEveningSteps: secret.eveningSteps || [],
      secretInternalSteps: secret.internalSteps || [],
      secretFocusTags: secret.focusTags || [],  // 用户心愿标签（如"成为大美女"、"拥有水嫩好皮肤"）

      // Tab4 — 成长追踪
      trackTalentTags: track.talentTags || [],
      trackSignalItems: track.signalItems || [],

      // 入口可点击判断（"深度检测报告"标签）：来自 overview.hasDeepOverview
      // 严格 === true 判定，防御 jackson 类型漂移把 boolean 序列化成字符串 "false" 等情况
      hasOverview: overview.hasDeepOverview === true,
    })
  },

  _scrollToTop() {
    this.createSelectorQuery()
      .select('#reportScroll')
      .node()
      .exec((res) => {
        if (res[0] && res[0].node) {
          res[0].node.scrollTo({ top: 0, animated: false })
        }
      })
  },

  handleToggleOverview() {
    this.setData({ isOverviewExpanded: !this.data.isOverviewExpanded })
  },

  handleToggleFairyWhisper() {
    this.setData({ isFairyWhisperExpanded: !this.data.isFairyWhisperExpanded })
  },

  handleTabTap(e) {
    const { tab } = e.currentTarget.dataset
    if (tab === 'overview' || tab === 'decode' || tab === 'secret' || tab === 'track' || tab === 'more') {
      this.setData({
        activeTab: tab,
        pageBgStyle: TAB_BG_STYLES[tab],
        pageHeaderBgStyle: TAB_HEADER_BG[tab],
        pageHeaderBorderColor: TAB_DIVIDER_COLOR[tab],
      })
      this._scrollToTop()
      if (tab === 'track' && !this._growthChartLoaded) {
        this._loadGrowthChart()
      }
    } else {
      wx.showToast({ title: '功能开发中', icon: 'none' })
    }
  },

  async _loadGrowthChart() {
    const reqReportId = this._loadedReportId || ''
    if (!reqReportId) return
    try {
      const { points, dayNumber, isFirstReport } = await getGrowthChart(reqReportId, 50)
      // 竞态保护：用户在 await 期间切到了别的报告，丢弃陈旧响应
      if (this._loadedReportId !== reqReportId) return
      // 防御性：剔除无评分点；同天保留最新一条（后端已按 createTime 升序排序，此处仅兜底）
      const valid = (points || []).filter(pt => pt.radarDimensions && pt.radarDimensions.length > 0)
      const dateMap = {}
      valid.forEach(pt => {
        const dateKey = pt.createTime.slice(0, 10)
        if (!dateMap[dateKey] || pt.createTime > dateMap[dateKey].createTime) {
          dateMap[dateKey] = pt
        }
      })
      const deduped = Object.values(dateMap).sort((a, b) => a.createTime.localeCompare(b.createTime))
      this._growthChartLoaded = true
      this.setData({
        chartPoints: deduped,
        dayNumber: dayNumber || 1,
        isFirstReport: !!isFirstReport,
      })
    } catch (e) {
      console.error('[deep-report] 加载成长折线图失败', e)
    }
  },

  /**
   * 滚动结束后触发成长折线图重绘：解决 wx canvas type="2d" 在 scroll-view enhanced
   * 内的"原生层脱层"问题（滚动后 canvas 内容停留在原始屏幕位置不跟随父容器移动）。
   * 防抖 180ms 后 bump chartTick → 组件 observer 触发 _drawChart 重建画布。
   */
  /**
   * 滚动期间用图片占位代替 canvas（解决 wx canvas type="2d" 在 scroll-view enhanced
   * 内的「原生层脱层」问题），停手 180ms 后切回 canvas + 触发重绘。
   */
  handlePageScroll() {
    if (this.data.activeTab !== 'track' || !this._growthChartLoaded) return
    if (!this.data.isPageScrolling) {
      this.setData({ isPageScrolling: true })
    }
    if (this._scrollEndTimer) clearTimeout(this._scrollEndTimer)
    this._scrollEndTimer = setTimeout(() => {
      this.setData({ isPageScrolling: false, chartTick: Date.now() })
    }, 180)
  },

  handleGoOverview() {
    this.setData({
      activeTab: 'overview',
      pageBgStyle: TAB_BG_STYLES.overview,
      pageHeaderBgStyle: TAB_HEADER_BG.overview,
      pageHeaderBorderColor: TAB_DIVIDER_COLOR.overview,
    })
    this._scrollToTop()
  },

  handleGoSecret() {
    this.setData({
      activeTab: 'secret',
      pageBgStyle: TAB_BG_STYLES.secret,
      pageHeaderBgStyle: TAB_HEADER_BG.secret,
      pageHeaderBorderColor: TAB_DIVIDER_COLOR.secret,
    })
    this._scrollToTop()
  },

  handleBack() {
    wx.navigateBack()
  },

  handleOpenHistory() {
    wx.navigateTo({ url: '/package-report/pages/deep-report-history/index' })
  },

  /**
   * 跳转 deep-report-overview 详情页：仅当 hasOverview=true 时生效。
   * bindtap 始终绑定，运行时再用 hasOverview 守卫，避免 wxml 条件 bindtap 兼容性坑。
   */
  handleOpenOverview() {
    if (!this.data.hasOverview) return
    const reportId = this._loadedReportId || ''
    if (!reportId) return
    wx.navigateTo({ url: '/package-report/pages/deep-report-overview/index?reportId=' + reportId })
  },

  handleRegenerate(e) {
    const reportId = this._loadedReportId
    if (!reportId) {
      wx.showToast({ title: '当前无报告可重新生成', icon: 'none' })
      return
    }
    const focusTags = (e && e.detail && e.detail.focusTags) || []
    wx.showLoading({ title: '生成中，请稍候…', mask: true })
    regenerateReport(reportId, focusTags)
      .then((result) => {
        wx.hideLoading()
        wx.showToast({ title: '重新生成成功', icon: 'success' })
        const newReportId = (result && result.reportId) || ''
        this._loadedReportId = ''
        this._growthChartLoaded = false
        this._loadReport(newReportId)
      })
      .catch((err) => {
        wx.hideLoading()
        console.error('[report] 重新生成深度报告失败', err)
        wx.showToast({ title: '生成失败，请稍后重试', icon: 'none' })
      })
  },

  handleViewSignals() {
    this.setData({
      activeTab: 'decode',
      pageBgStyle: TAB_BG_STYLES.decode,
      pageHeaderBgStyle: TAB_HEADER_BG.decode,
      pageHeaderBorderColor: TAB_DIVIDER_COLOR.decode,
    })
    this._scrollToTop()
  },

  handleViewAttribute() {
    wx.showToast({ title: '功能开发中', icon: 'none' })
  },
})
