import {
  SkincareCabinetApi, cabinetAccountKey,
  type SkincareProductRespVO,
  type RiskIngredientVO,
  type ProductUpdateReqVO,
  formatSkincareDateDisplay,
  pickCabinetProductImages,
  skincareDateToPickerValue,
} from '../../../api/skincare-cabinet'


type ExpiryDateField = 'expirationDate' | 'openedDate' | 'openedExpiry'

interface CmpData {
  opened: boolean
  scrollMaxPx: number
  modalTopPx: number
  loading: boolean
  loadError: string
  product: SkincareProductRespVO | null
  heroImage: string
  usageStatus: '' | SkincareProductRespVO['usageStatus']
  statusPillMod: '' | 'status-pill--unopened' | 'status-pill--finished'
  statusText: string
  backupQuantityText: string
  openedDateText: string
  openedPickerValue: string
  coreIngredientText: string
  specLine: string
  /** 保质期卡片：未开封一行截止日；使用中仅开封日+建议用完日；已用完含截止日+两条 */
  expiryRows: ExpiryRowVm[]
  hasRisk: boolean
  efficacyTags: string[]
  coreIngredients: string[]
  riskList: RiskIngredientVO[]
  confirming: boolean
  saving: boolean
  editingInventory: boolean
  quantityDraft: string
  loadSequence: number
}

interface ExpiryRowVm {
  label: string
  value: string
  has: boolean
  field: ExpiryDateField
  /** picker mode=date 需要 YYYY-MM-DD；无数据时用当天占位 */
  pickerValue: string
}

function windowHeight(): number {
  const api = wx as WechatMiniprogram.Wx & { getWindowInfo?: () => { windowHeight: number } }
  return api.getWindowInfo ? api.getWindowInfo().windowHeight : api.getSystemInfoSync().windowHeight
}

function defaultPickerDate(): string {
  const d = new Date()
  const y = d.getFullYear()
  const m = String(d.getMonth() + 1).padStart(2, '0')
  const day = String(d.getDate()).padStart(2, '0')
  return `${y}-${m}-${day}`
}

function expiryRow(
  label: string,
  raw: unknown,
  field: ExpiryDateField,
): ExpiryRowVm {
  const value = formatSkincareDateDisplay(raw)
  const pv = skincareDateToPickerValue(raw)
  return {
    label,
    value,
    has: Boolean(value),
    field,
    pickerValue: pv || defaultPickerDate(),
  }
}

function buildExpiryRows(
  _usage: SkincareProductRespVO['usageStatus'],
  p: SkincareProductRespVO,
): ExpiryRowVm[] {
  return [
    expiryRow('保质期截止日', p.expirationDate, 'expirationDate'),
    expiryRow('开封日期', p.openedDate, 'openedDate'),
    expiryRow('开封后建议用完日期', p.openedExpiry, 'openedExpiry'),
  ]
}

function productDateRaw(p: SkincareProductRespVO, field: ExpiryDateField): unknown {
  if (field === 'expirationDate') return p.expirationDate
  if (field === 'openedDate') return p.openedDate
  return p.openedExpiry
}

function normalizeUsage(raw: unknown): SkincareProductRespVO['usageStatus'] {
  const s = String(raw ?? '').trim()
  const low = s.toLowerCase()
  if (low === 'paused' || s.includes('暂停')) return 'paused'
  if (low === 'using' || s.includes('使用中')) return 'using'
  if (low === 'unopened' || s.includes('未开封')) return 'unopened'
  if (low === 'finished' || s.includes('已用完') || s.includes('用完')) return 'finished'
  return 'using'
}

function emptyVm(): Omit<CmpData, 'opened' | 'scrollMaxPx' | 'modalTopPx' | 'loadSequence'> {
  return {
    loading: true,
    loadError: '',
    product: null,
    heroImage: '',
    usageStatus: '',
    statusPillMod: '',
    statusText: '',
    specLine: '', backupQuantityText: '待确认', openedDateText: '', openedPickerValue: '', coreIngredientText: '',
    expiryRows: [] as ExpiryRowVm[],
    hasRisk: false,
    efficacyTags: [],
    coreIngredients: [],
    riskList: [],
    confirming: false, saving: false, editingInventory: false, quantityDraft: '',
  }
}

Component({
  properties: {
    visible: { type: Boolean, value: false },
    /** 商品 id；与 visible 同时为真时拉取详情 */
    productId: { type: String, value: '' },
    /** 待入柜产品详情显示确认操作 */
    allowCabinetConfirm: { type: Boolean, value: false },
  },

  data: {
    opened: false,
    scrollMaxPx: 440,
    modalTopPx: 96,
    loadSequence: 0,
    ...emptyVm(),
  } as CmpData,

  observers: {
    'visible, productId'() {
      const vis = Boolean(this.properties.visible)
      const pid = String(this.properties.productId || '')
      if (!vis || !/^[1-9][0-9]*$/.test(pid)) {
        if (this.data.opened) {
          this.setData({ opened: false, ...emptyVm(), loadSequence: this.data.loadSequence + 1, loading: true, loadError: '' })
        }
        return
      }
      void this.openAndLoad(pid)
    },
  },

  lifetimes: {
    attached() {
      try {
        const h = windowHeight()
        /* 留出详情标题、底部操作和安全区。 */
        const modalTopPx = wx.getMenuButtonBoundingClientRect().bottom + 12
        const maxPx = (Number(h) || 667) - modalTopPx - 20
        this.setData({ modalTopPx, scrollMaxPx: Math.max(220, maxPx - (this.properties.allowCabinetConfirm ? 118 : 0)) })
      } catch {
        this.setData({ scrollMaxPx: 440 })
      }
    },
  },

  methods: {
    onHeroImageError() {
      const fallback = pickCabinetProductImages({
        commercialImg: this.data.product?.commercialImg,
        userPhoto: this.data.product?.userPhoto,
      }).fallbackImage
      if (fallback && fallback !== this.data.heroImage) {
        this.setData({ heroImage: fallback })
        return
      }
      this.setData({ heroImage: '' })
    },
    async openAndLoad(id: string) {
      const sequence = this.data.loadSequence + 1
      const token = cabinetAccountKey()
      const winH = windowHeight()
      const modalTopPx = wx.getMenuButtonBoundingClientRect().bottom + 12
      const maxPx = (Number(winH) || 667) - modalTopPx - 20
      this.setData({
        opened: true,
        modalTopPx,
        scrollMaxPx: Math.max(220, maxPx - (this.properties.allowCabinetConfirm ? 118 : 0)),
        ...emptyVm(),
        loadSequence: sequence,
        loading: true,
        loadError: '',
      })
      try {
        const res = await SkincareCabinetApi.getProduct(id)
        if (sequence !== this.data.loadSequence || !this.properties.visible || this.properties.productId !== id || cabinetAccountKey() !== token) return
        if (res.code !== 0 || !res.data) {
          this.setData({
            loading: false,
            loadError: res.msg || '加载失败',
            product: null,
          })
          return
        }
        this.applyProduct(res.data)
      } catch (e) {
        if (sequence !== this.data.loadSequence || !this.properties.visible || this.properties.productId !== id || cabinetAccountKey() !== token) return
        console.error('[product-detail-modal]', e)
        this.setData({ loading: false, loadError: '加载失败', product: null })
      }
    },

    applyProduct(p: SkincareProductRespVO) {
      const heroImage = pickCabinetProductImages({
        commercialImg: p.commercialImg,
        userPhoto: p.userPhoto,
      }).displayImage
      const usage = normalizeUsage(p.usageStatus)

      let statusText = '使用中'
      let statusPillMod: CmpData['statusPillMod'] = ''
      if (usage === 'unopened') {
        statusText = '未开封'
        statusPillMod = 'status-pill--unopened'
      } else if (usage === 'finished') {
        statusText = '已用完'
        statusPillMod = 'status-pill--finished'
      } else if (usage === 'paused') {
        statusText = '暂停使用'
        statusPillMod = 'status-pill--unopened'
      }
      if (p.usageStatusSource !== 'user_confirmed') {
        statusText = p.usageStatusSource ? '待确认' : '状态未同步'
      }

      const riskList = Array.isArray(p.riskIngredients) ? p.riskIngredients : []
      const hasRisk = riskList.length > 0
      const efficacyTags = (p.efficacyTags || []).map((t) => String(t).trim()).filter(Boolean)
      const coreIngredients = (p.coreIngredients || []).map((t) => String(t).trim()).filter(Boolean)
      const specLine = String(p.spec || '').trim()
      const expiryRows = buildExpiryRows(usage, p)

      this.setData({
        loading: false,
        loadError: '',
        product: p,
        heroImage,
        usageStatus: usage,
        statusPillMod,
        statusText,
        specLine,
        quantityDraft: p.backupQuantity == null ? '' : String(p.backupQuantity),
        backupQuantityText: p.backupQuantity == null ? '待确认' : `${p.backupQuantity} 件`,
        openedDateText: formatSkincareDateDisplay(p.openedDate),
        openedPickerValue: skincareDateToPickerValue(p.openedDate) || defaultPickerDate(),
        coreIngredientText: coreIngredients.join('、'),
        expiryRows,
        hasRisk,
        efficacyTags,
        coreIngredients,
        riskList,
      })
    },

    close() {
      if (this.data.saving || this.data.confirming) return
      this.setData({ loadSequence: this.data.loadSequence + 1 })
      this.triggerEvent('close')
    },

    onMaskTap() {
      this.close()
    },

    /** 点击左上角状态 → 选项 → PUT 持久化 usageStatus */
    onStatusPillTap() {
      if (this.data.loading || this.data.loadError || this.data.saving || !this.data.product) return

      wx.showActionSheet({
        itemList: ['使用中', '未开封', '暂停使用', '已用完'],
        success: (res) => {
          const map: Array<'using' | 'unopened' | 'paused' | 'finished'> = ['using', 'unopened', 'paused', 'finished']
          const next = map[res.tapIndex]
          if (!next) return
          void this.persistUsageStatus(next)
        },
      })
    },

    async persistUsageStatus(next: SkincareProductRespVO['usageStatus']) {
      if (next === this.data.usageStatus && this.data.product?.usageStatusSource === 'user_confirmed') return
      await this.savePatch({ usageStatus: next, confirmInCabinet: true })
    },

    async savePatch(fields: Omit<ProductUpdateReqVO, 'expectedVersion'>) {
      const product = this.data.product
      if (!product || this.data.saving) return
      const token = cabinetAccountKey()
      this.setData({ saving: true })
      try {
        const result = await SkincareCabinetApi.updateProduct(product.id, { ...fields, expectedVersion: product.version })
        if (!this.properties.visible || this.properties.productId !== product.id || cabinetAccountKey() !== token) return
        if (result.code !== 0 || !result.data || result.data.id !== product.id || result.data.version <= product.version) {
          wx.showToast({ title: result.msg || '保存结果未同步，请刷新后重试', icon: 'none' })
          return
        }
        this.applyProduct(result.data)
        this.setData({ editingInventory: false })
        this.triggerEvent('updated', { id: product.id })
        wx.showToast({ title: '已保存', icon: 'success' })
      } catch { wx.showToast({ title: '网络异常，请重试', icon: 'none' }) }
      finally { this.setData({ saving: false }) }
    },
    onEditQuantity() { if (!this.data.saving) this.setData({ editingInventory: true }) },
    onQuantityInput(event: WechatMiniprogram.Input) { this.setData({ quantityDraft: event.detail.value }) },
    onCancelQuantity() { if (!this.data.saving) this.setData({ editingInventory: false, quantityDraft: this.data.product?.backupQuantity == null ? '' : String(this.data.product.backupQuantity) }) },
    async onSaveQuantity() {
      const value = this.data.quantityDraft.trim()
      if (value !== '' && !/^\d{1,4}$/.test(value)) { wx.showToast({ title: '请填写 0–9999 的整数', icon: 'none' }); return }
      await this.savePatch(value === '' ? { clearFields: ['backupQuantity'] } : { backupQuantity: Number(value) })
    },
    onClearDate(event: WechatMiniprogram.TouchEvent) {
      const field = event.currentTarget.dataset.field as ExpiryDateField
      if (['openedDate', 'openedExpiry', 'expirationDate'].includes(field)) void this.savePatch({ clearFields: [field] })
    },
    onOfficialPrice() { wx.showToast({ title: '官方价格查询即将开放', icon: 'none' }) },

    onCatchMove() {
      /* catchtouchmove 阻止穿透，无需逻辑 */
    },

    onPreventBubble() {
      /* catchtap：仅阻止冒泡到 mask */
    },

    onAddToCabinet() {
      const product = this.data.product
      if (!product || this.data.saving) return
      this.close()
      wx.navigateTo({ url: `/pages/skincare-cabinet/product-entry/index?id=${product.id}` })
    },

    onSkipCabinet() {
      if (this.data.confirming) return
      this.close()
    },

    async onRetry() {
      const pid = String(this.properties.productId || '')
      if (!/^[1-9][0-9]*$/.test(pid)) return
      await this.openAndLoad(pid)
    },

    async persistDateField(field: ExpiryDateField, value: string) {
      if (!this.data.product || this.data.saving) return
      if (skincareDateToPickerValue(productDateRaw(this.data.product, field)) === value) return
      const opened = field === 'openedDate' ? value : skincareDateToPickerValue(this.data.product.openedDate)
      const expiry = field === 'openedExpiry' ? value : skincareDateToPickerValue(this.data.product.openedExpiry)
      if (opened && expiry && expiry < opened) { wx.showToast({ title: '建议用完日期不能早于开封日期', icon: 'none' }); return }
      await this.savePatch({ [field]: value })
    },

    onExpiryDatePickChange(e: WechatMiniprogram.PickerChange) {
      const field = e.currentTarget.dataset.field as ExpiryDateField | undefined
      const val = String(e.detail?.value ?? '').trim()
      if (!field || !val) return
      void this.persistDateField(field, val)
    },

  },
})
