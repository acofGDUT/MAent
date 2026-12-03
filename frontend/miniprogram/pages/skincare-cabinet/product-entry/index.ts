import { SkincareCabinetApi, cabinetAccountKey, pickCabinetProductImages, skincareDateToPickerValue, type SkincareProductRespVO, type ProductCreateReqVO } from '../../../api/skincare-cabinet'
import { uploadInfraFile } from '../../../api/member-user'
import { clearPhotoEntrySession, getPhotoEntrySession, photoEntryImageForOpen, setPhotoEntrySession, startOrJoinPhotoRecognize } from '../../../services/skincare-photo-entry'

const statuses = ['正在使用', '未开封', '暂停使用', '已用完']
const statusValues = ['using', 'unopened', 'paused', 'finished'] as const
const categories = ['洁面', '卸妆', '爽肤水/化妆水', '精华', '眼霜', '面霜', '乳液', '防晒', '面膜', '身体护理', '其他']
const dateFields = ['openedDate', 'openedExpiry', 'expirationDate'] as const
const emptyForm = () => ({ brand: '', productName: '', spec: '', category: '其他', usageStatus: '', backupQuantity: '', openedDate: '', openedExpiry: '', expirationDate: '' })

Page({
  data: {
    navTop: 80, stage: 'review', error: '', saving: false, image: '', productId: '', version: 0,
    recognized: false, editing: false, alreadyInCabinet: false, form: emptyForm(), statuses, categories, statusLabel: '请选择',
    efficacyTags: [] as string[], coreIngredients: [] as string[], coreText: '',
    riskIngredients: [] as {name: string; desc: string}[], commercialImg: '', storageCond: '',
  },
  _sessionToken: '',
  _active: true,
  _fromPhoto: false,
  _fromAgent: false,
  _generation: 0,
  _uploadedImage: '',
  onLoad(query: Record<string, string>) {
    this._fromAgent = query.from === 'agent'
    this._sessionToken = cabinetAccountKey()
    this._active = true
    this.setData({ navTop: wx.getMenuButtonBoundingClientRect().bottom + 12 })
    if (!this._sessionToken) { this.setData({ stage: 'error', error: '请先登录后再录入产品' }); return }
    const fromPhoto = query.from === 'photo'
    if (query.id && /^[1-9][0-9]*$/.test(query.id)) {
      this._fromPhoto = fromPhoto
      const session = getPhotoEntrySession()
      this.setData({
        productId: query.id,
        editing: !fromPhoto && !this._fromAgent,
        image: session?.productId === query.id ? session.image : '',
      })
      void this.loadProduct(query.id)
      return
    }
    if (query.image) {
      const session = getPhotoEntrySession()
      const image = photoEntryImageForOpen(decodeURIComponent(query.image))
      this._fromPhoto = true
      this.setData({ image })
      if (session?.productId && session.image === image && session.stage === 'review') {
        this.setData({ productId: session.productId, editing: false })
        void this.loadProduct(session.productId)
      } else if (session?.stage === 'error' && session.image === image) {
        this.setData({ stage: 'error', error: session.error || '识别失败，请重拍后再试' })
      } else {
        void this.recognize()
      }
      return
    }
    this.setData({ stage: 'error', error: '请先拍摄产品后再录入' })
  },
  onUnload() { this._active = false; this._generation++ },
  isCurrent(generation: number) { return this._active && this._generation === generation && cabinetAccountKey() === this._sessionToken },
  async loadProduct(id: string) {
    const generation = ++this._generation
    this.setData({ stage: 'loading', error: '' })
    try {
      const response = await SkincareCabinetApi.getProduct(id)
      if (!this.isCurrent(generation)) return
      if (response.code !== 0 || !response.data) throw new Error(response.msg || '产品加载失败')
      this.applyDraft(response.data)
    } catch (error) { if (this.isCurrent(generation)) this.setData({ stage: 'error', error: error instanceof Error ? error.message : '产品加载失败' }) }
  },
  async recognize(imageOverride?: string) {
    const generation = ++this._generation
    this._fromPhoto = true
    const image = imageOverride || this.data.image
    this.setData({ stage: 'recognizing', error: '', image })
    try {
      const product = await startOrJoinPhotoRecognize(image)
      if (!this.isCurrent(generation)) return
      this.applyDraft(product)
    } catch (error) {
      if (!this.isCurrent(generation)) return
      const failed = getPhotoEntrySession()
      this.setData({
        stage: 'error',
        image: failed?.stage === 'error' && failed.image ? failed.image : image,
        error: error instanceof Error ? error.message : '识别失败，请重拍后再试',
      })
    }
  },
  applyDraft(product: SkincareProductRespVO) {
    const confirmed = product.usageStatusSource === 'user_confirmed'
    const image = pickCabinetProductImages({
      preferred: /^https?:\/\//i.test(product.userPhoto || '') ? product.userPhoto : this.data.image,
      userPhoto: product.userPhoto,
      commercialImg: product.commercialImg,
    }).displayImage
    if (this._fromPhoto) setPhotoEntrySession({ image, productId: product.id, stage: 'review', error: '' })
    this.setData({ stage: 'review', recognized: true, productId: product.id, alreadyInCabinet: product.inCabinet === true, version: product.version || 0,
      ...(this._fromAgent ? { editing: product.inCabinet === true } : {}),
      image, commercialImg: product.commercialImg || '',
      form: { brand: product.brand || '', productName: product.productName || '', spec: product.spec || '', category: product.category || '其他',
        usageStatus: confirmed ? product.usageStatus : '', backupQuantity: product.backupQuantity == null ? '' : String(product.backupQuantity),
        openedDate: skincareDateToPickerValue(product.openedDate), openedExpiry: skincareDateToPickerValue(product.openedExpiry), expirationDate: skincareDateToPickerValue(product.expirationDate) },
      statusLabel: confirmed ? statuses[statusValues.indexOf(product.usageStatus)] : '请选择',
      efficacyTags: product.efficacyTags || [], coreIngredients: product.coreIngredients || [], coreText: (product.coreIngredients || []).join('、'),
      riskIngredients: product.riskIngredients || [], storageCond: product.storageCond || '',
    })
  },
  onFieldInput(event: WechatMiniprogram.Input) {
    const field = String(event.currentTarget.dataset.field)
    if (!['brand','productName','spec','backupQuantity'].includes(field) || this.data.saving) return
    this.setData({ [`form.${field}`]: event.detail.value, error: '' })
  },
  onStatusChange(event: WechatMiniprogram.PickerChange) {
    if (this.data.saving) return
    const index = Number(event.detail.value)
    this.setData({ 'form.usageStatus': statusValues[index], statusLabel: statuses[index], error: '' })
  },
  onCategoryChange(event: WechatMiniprogram.PickerChange) { if (!this.data.saving) this.setData({ 'form.category': categories[Number(event.detail.value)] }) },
  onDateChange(event: WechatMiniprogram.PickerChange) {
    const field = event.currentTarget.dataset.field as typeof dateFields[number]
    if (dateFields.includes(field) && !this.data.saving) this.setData({ [`form.${field}`]: String(event.detail.value), error: '' })
  },
  onClearDate(event: WechatMiniprogram.TouchEvent) {
    const field = event.currentTarget.dataset.field as typeof dateFields[number]
    if (dateFields.includes(field) && !this.data.saving) this.setData({ [`form.${field}`]: '', error: '' })
  },
  onHeroError() {
    if (this.data.image && this.data.commercialImg && this.data.image !== this.data.commercialImg) {
      this.setData({ image: this.data.commercialImg })
    }
  },
  onRetry() {
    if (this.data.productId) return this.loadProduct(this.data.productId)
    const session = getPhotoEntrySession()
    const image = session?.stage === 'error' && session.image ? session.image : this.data.image
    if (!image) return
    return this.recognize(image)
  },
  onRetake() {
    if (this.data.saving) return
    clearPhotoEntrySession()
    wx.redirectTo({ url: `/pages/skincare-cabinet/recognize/index${this._fromAgent ? '?from=agent' : ''}` })
  },
  onBack() {
    if (this.data.saving) return
    if (this._fromAgent) {
      this.returnToAgent()
      return
    }
    if (this._fromPhoto) {
      wx.switchTab({ url: '/pages/skincare-cabinet/index' })
      return
    }
    wx.navigateBack({ fail: () => wx.switchTab({ url: '/pages/skincare-cabinet/index' }) })
  },
  returnToAgent() {
    wx.navigateBack({ fail: () => wx.switchTab({ url: '/pages/chat-detail/index' }) })
  },
  async onSave() {
    if (this.data.saving || this.data.stage !== 'review') return
    if (cabinetAccountKey() !== this._sessionToken) { this.setData({ error: '登录状态已变化，请重新打开录入页' }); return }
    const form = this.data.form
    if (!form.brand.trim() || !form.productName.trim()) { this.setData({ error: '请填写品牌和产品名称' }); return }
    if (!statusValues.includes(form.usageStatus as typeof statusValues[number])) { this.setData({ error: '请选择当前使用状态' }); return }
    if (form.backupQuantity && (!/^\d{1,4}$/.test(form.backupQuantity) || Number(form.backupQuantity) > 9999)) { this.setData({ error: '备用数量请填写 0–9999 的整数' }); return }
    if (form.openedDate && form.openedExpiry && form.openedExpiry < form.openedDate) { this.setData({ error: '建议用完日期不能早于开封日期' }); return }
    const generation = this._generation
    this.setData({ saving: true, error: '' })
    try {
      let photo = this.data.image
      if (photo && !/^https?:\/\//i.test(photo)) {
        if (!this._uploadedImage) {
          const upload = await uploadInfraFile({ filePath: photo, directory: 'skincare' })
          if (upload.code !== 0 || !upload.data) throw new Error(upload.msg || '图片保存失败，请重试')
          this._uploadedImage = upload.data
        }
        photo = this._uploadedImage
      }
      if (!this.isCurrent(generation)) return
      const payload: ProductCreateReqVO = { brand: form.brand.trim(), productName: form.productName.trim(), spec: form.spec.trim(), category: form.category,
        usageStatus: form.usageStatus, backupQuantity: form.backupQuantity === '' ? null : Number(form.backupQuantity), userPhoto: photo,
        commercialImg: this.data.commercialImg, efficacyTags: this.data.efficacyTags, coreIngredients: this.data.coreIngredients,
        riskIngredients: this.data.riskIngredients, storageCond: this.data.storageCond, clearFields: [],
      }
      for (const field of dateFields) { if (form[field]) payload[field] = form[field]; else payload.clearFields!.push(field) }
      if (form.backupQuantity === '') payload.clearFields!.push('backupQuantity')
      if (!form.spec.trim()) payload.clearFields!.push('spec')
      if (!this.data.productId) throw new Error('请先完成产品识别后再录入')
      const response = await SkincareCabinetApi.updateProduct(this.data.productId, { ...payload, expectedVersion: this.data.version, confirmInCabinet: true })
      if (!this.isCurrent(generation)) return
      if (response.code !== 0 || !response.data?.id) throw new Error(response.msg || '录入失败，请重试')
      const session = getPhotoEntrySession()
      if (!session || session.productId === this.data.productId || session.image === this.data.image) clearPhotoEntrySession()
      wx.showToast({ title: this.data.alreadyInCabinet ? '已保存产品信息' : '已加入护肤柜', icon: 'success' })
      if (this._fromAgent) this.returnToAgent()
      else wx.switchTab({ url: '/pages/skincare-cabinet/index' })
    } catch (error) { if (this.isCurrent(generation)) this.setData({ error: error instanceof Error ? error.message : '录入失败，请重试' }) }
    finally { if (this._active) this.setData({ saving: false }) }
  },
})
