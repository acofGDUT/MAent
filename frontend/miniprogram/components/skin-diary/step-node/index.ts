// Figma: node 104-266 / step-node 浮动卡
// 点击卡片 → 触发 tap 事件，父组件决定跳转（Story 2.2 规范：navigateTo chat）

Component({
  options: {
    addGlobalClass: true,
  },

  properties: {
    step: {
      type: Object,
      value: { order: 0, title: '', usage: '', effect: '', focus_area: '' },
    },
    index: { type: Number, value: 0 },
    activeTab: { type: String, value: 'morning' as 'morning' | 'evening' },
  },

  data: {},

  methods: {
    onTap() {
      this.triggerEvent('tap', {
        step: this.properties.step,
        index: this.properties.index,
        activeTab: this.properties.activeTab,
      })
    },
  },
})
