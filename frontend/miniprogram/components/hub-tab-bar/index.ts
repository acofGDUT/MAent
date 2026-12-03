import { switchHubTab } from '../../utils/hub-tab-nav'

Component({
  properties: {
    selected: {
      type: Number,
      value: 0,
    },
    stayOnAgent: {
      type: Boolean,
      value: false,
    },
  },
  methods: {
    onTap(e: WechatMiniprogram.TouchEvent) {
      const path = String(e.currentTarget.dataset.path || '')
      switchHubTab(path, { stayOnAgent: this.properties.stayOnAgent })
    },
  },
})
