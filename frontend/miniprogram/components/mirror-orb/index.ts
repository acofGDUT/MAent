Component({
  options: {
    virtualHost: true,
  },
  properties: {
    /** sm：我的页摘要；md：设备管理卡片；lg：空态 */
    size: {
      type: String,
      value: 'md',
    },
  },
})
