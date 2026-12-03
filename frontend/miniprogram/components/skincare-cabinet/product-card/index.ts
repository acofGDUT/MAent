import { formatSkincareDateDisplay, pickCabinetProductImages, type SkincareProductRespVO } from '../../../api/skincare-cabinet'

/** 对齐 Figma 护肤柜主页 SquareProductCard 分类胶囊配色 */
function categoryTagModFromName(cat: string): string {
  const c = (cat || '').trim()
  const map: Record<string, string> = {
    洁面: 'category-tag--cleanse',
    爽肤水: 'category-tag--toner',
    眼霜: 'category-tag--eye',
    精华: 'category-tag--serum',
    面霜: 'category-tag--cream',
    防晒: 'category-tag--sun',
    乳液: 'category-tag--toner',
    面膜: 'category-tag--serum',
  }
  if (map[c]) return map[c]
  if (c.includes('洁面')) return 'category-tag--cleanse'
  if (c.includes('爽肤') || c.includes('化妆水')) return 'category-tag--toner'
  if (c.includes('眼')) return 'category-tag--eye'
  if (c.includes('精华')) return 'category-tag--serum'
  if (c.includes('面霜') || c.includes('乳霜')) return 'category-tag--cream'
  if (c.includes('防晒')) return 'category-tag--sun'
  return 'category-tag--default'
}

Component({
  properties: {
    vaultV4: { type: Boolean, value: false },
    subtitle: { type: String, value: '' },
    stateLabel: { type: String, value: '' },
    product: {
      type: Object,
      /** 未传入时为 undefined，避免 null 与小程序组件 property 类型不兼容 */
      value: undefined as unknown as SkincareProductRespVO | undefined,
    },
    /** 紧凑模式（用于3列网格） */
    compact: {
      type: Boolean,
      value: false,
    },
    /** 护肤柜主页 Figma 方卡（描边、阴影、彩色分类胶囊） */
    cabinetHome: {
      type: Boolean,
      value: false,
    },
    /** 全部产品页 Figma 16:5549：浅底方图、图上储存胶囊、无分类角标 */
    productList: {
      type: Boolean,
      value: false,
    },
    /** 全部产品页长按进入批量模式 */
    selectableMode: {
      type: Boolean,
      value: false,
    },
    /** 批量模式下是否已选中 */
    selected: {
      type: Boolean,
      value: false,
    },
    /** 用户在列表里批量「标记用完」后由父页写入 YYYY.MM.DD；有此值时徽标显示「已用完 日期」，否则仅「已用完」 */
    finishedDateText: {
      type: String,
      value: '',
    },
  },

  data: {
    displayImage: '',
    fallbackImage: '',
    imageFailed: false,
    expiryBadge: '',
    visualTone: '',
    expiryLabel: '',
    showExpiry: false,
    categoryTagClass: '',
    storagePillText: '',
    isFinished: false,
    finishedBadgeText: '',
  },

  observers: {
    'product, cabinetHome, productList, finishedDateText'() {
      const product = this.properties.product as SkincareProductRespVO | undefined
      if (!product) return
      wx.nextTick(() => {
        // 微信小程序 image 在真机不再支持 HTTP，强转 HTTPS；agent 端会写入 sina 等公网 http 链接
        const { displayImage, fallbackImage } = pickCabinetProductImages({
          commercialImg: product.commercialImg,
          userPhoto: product.userPhoto,
        })
        let expiryLabel = ''
        let showExpiry = false

        if (product.daysUntilExpiry != null && product.daysUntilExpiry <= 30) {
          expiryLabel = product.daysUntilExpiry < 0
            ? '已过期'
            : `还有${product.daysUntilExpiry}天过期`
          showExpiry = true
        } else if (product.expirationDate) {
          expiryLabel = formatSkincareDateDisplay(product.expirationDate)
          showExpiry = true
        }

        const cabinetHome = Boolean(this.properties.cabinetHome)
        const productList = Boolean(this.properties.productList)
        const categoryTagClass = cabinetHome
          ? `category-tag--pill ${categoryTagModFromName(product.category || '')}`
          : ''

        let storagePillText = ''
        if (productList) {
          const s = String(product.storageCond || '').trim()
          if (s) storagePillText = s.length > 8 ? `${s.slice(0, 8)}…` : s
        }

        const isFinished = String(product.usageStatus || '') === 'finished'
        /** 仅父页「标记用完」写入的 finished-date-text 才带日期；未标记时只显示「已用完」 */
        const markedDate = String(this.properties.finishedDateText || '').trim()
        const finishedBadgeText = isFinished
          ? (markedDate ? `已用完 ${markedDate}` : '已用完')
          : ''

        this.setData({
          displayImage,
          fallbackImage,
          imageFailed: false,
          visualTone: categoryTagModFromName(product.category || '').replace('category-tag--', ''),
          expiryBadge: product.daysUntilExpiry == null || product.daysUntilExpiry > 30 ? ''
            : product.daysUntilExpiry < 0 ? '已过期' : product.daysUntilExpiry === 0 ? '今日到期' : '临期',
          expiryLabel,
          showExpiry,
          categoryTagClass,
          storagePillText,
          isFinished,
          finishedBadgeText,
        })
      })
    },
  },

  methods: {
    onImageError() {
      const fallbackImage = this.data.fallbackImage
      if (fallbackImage && fallbackImage !== this.data.displayImage) {
        this.setData({ displayImage: fallbackImage, fallbackImage: '' })
        return
      }
      this.setData({ imageFailed: true, displayImage: '' })
    },
    onTap() {
      if (this.properties.selectableMode) {
        this.triggerEvent('toggleselect', { product: this.properties.product })
        return
      }
      this.triggerEvent('tap', { product: this.properties.product })
    },
    onLongPress() {
      this.triggerEvent('longpress', { product: this.properties.product })
    },
    onSelectTap() {
      this.triggerEvent('toggleselect', { product: this.properties.product })
    },
  },
})
