// towxml 放在分包 package-report/towxml/，避免撑爆主包 2MB 上限
const towxml = require('../../towxml/index')
const { getReportOverview } = require('../../../services/deepreport')

Page({
  data: {
    statusBarHeight: 0,

    reportId: '',

    // towxml 解析后的节点树
    markdownTree: {},
    references: [],
    hasOverview: false,

    // scroll-view 锚点（点击正文 [N] 后写入 ref-N）
    scrollTarget: '',

    loading: true,
    errored: false,
  },

  onLoad(options) {
    const sys = wx.getSystemInfoSync()
    this.setData({ statusBarHeight: sys.statusBarHeight || 0 })

    const reportId = (options && options.reportId) || ''
    if (!reportId) {
      wx.showToast({ title: '加载失败', icon: 'none' })
      setTimeout(() => wx.navigateBack(), 800)
      return
    }
    this.setData({ reportId })
    this._fetchOverview(reportId)
  },

  /**
   * 拉取 overview markdown，调用 towxml 解析时挂载 events.tap
   * 拦截上标 [N] 链接的默认"复制 href 到剪贴板"行为，改为 scrollTarget 滚动至参考项。
   *
   * towxml 把 markdown link `[text](href)` 解析为 <navigator url="href"> 节点，class=h2w__a；
   * tap 事件 dataset.data.attr.href 即可拿到原始 href。
   */
  _fetchOverview(reportId) {
    const _self = this
    getReportOverview(reportId)
      .then((data) => {
        if (!data || !data.hasOverview) {
          _self.setData({
            loading: false,
            hasOverview: false,
            references: [],
            markdownTree: {},
          })
          return
        }

        const tree = towxml(data.markdownBody || '', 'markdown', {
          theme: 'light',
          events: {
            tap(e) {
              try {
                const node = e && e.currentTarget && e.currentTarget.dataset && e.currentTarget.dataset.data
                if (!node) return
                // 仅拦截渲染为 navigator 的 markdown 链接
                if (node.tag !== 'navigator') return
                const href = node.attr && node.attr.href
                if (!href || typeof href !== 'string') return
                const m = href.match(/^#(ref-\d+)$/)
                if (!m) return
                _self.setData({ scrollTarget: '' }, () => {
                  _self.setData({ scrollTarget: m[1] })
                })
              } catch (err) {
                console.warn('[deep-report-overview] tap intercept error', err)
              }
            },
          },
        })

        _self.setData({
          loading: false,
          hasOverview: true,
          markdownTree: tree,
          references: Array.isArray(data.references) ? data.references : [],
        })
      })
      .catch((err) => {
        console.error('[deep-report-overview] 加载失败', err)
        wx.showToast({ title: '加载失败', icon: 'none' })
        _self.setData({ loading: false, errored: true })
        setTimeout(() => wx.navigateBack(), 800)
      })
  },

  handleCopyRef(e) {
    const url = (e && e.currentTarget && e.currentTarget.dataset && e.currentTarget.dataset.url) || ''
    if (!url) return
    wx.setClipboardData({
      data: url,
      success() {
        wx.showToast({ title: '链接已复制', icon: 'none' })
      },
      fail() {
        wx.showToast({ title: '复制失败', icon: 'none' })
      },
    })
  },

  handleBack() {
    wx.navigateBack()
  },
})
