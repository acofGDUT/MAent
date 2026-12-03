import { switchHubTab } from '../utils/hub-tab-nav'

Component({
  data: {
    hidden: false,
    selected: 0,
  },
  methods: {
    switchTab(e: WechatMiniprogram.TouchEvent) {
      const path = String(e.currentTarget.dataset.path || '')
      const index = Number(e.currentTarget.dataset.index)
      if (!path) return
      if (switchHubTab(path) && Number.isFinite(index) && index >= 0) {
        this.setData({ selected: index })
      }
    },
  },
})
