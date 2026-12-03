/**
 * 全部产品 — Figma「护肤柜1.0」node 16:5549
 * @see https://www.figma.com/design/lXQFzqg3oeQhqCAtGV0gQN/%E6%8A%A4%E8%82%A4%E6%9F%9C1.0?node-id=16-5549
 */
import {
  getWindowLayoutMetrics,
  provisionalHeaderOffsetPx,
  syncPageHeaderOffsetPx,
} from '../../../utils/window-metrics'
import { ensureCustomTabBarVisible, syncCustomTabBarForPage } from '../../../utils/skin-diary-tab'
import { getAccessToken } from '../../../utils/request'
import {
  SkincareCabinetApi,
  SKINCARE_PRODUCT_LIST_FOCUS_ID_STORAGE_KEY,
  SKINCARE_PRODUCT_LIST_PENDING_SCOPE_STORAGE_KEY,
  type SkincareProductRespVO,
  type CategoryRespVO,
  type SkincareProductListScope,
} from '../../../api/skincare-cabinet'

interface PageData {
  loading: boolean
  products: SkincareProductRespVO[]
  sortedProducts: SkincareProductRespVO[]
  categories: CategoryRespVO[]
  scope: SkincareProductListScope
  activeCategory: string
  totalCount: number
  pageNo: number
  hasMore: boolean
  statusBarHeight: number
  headerOffset: number
  productDetailModalVisible: boolean
  productDetailModalProductId: string
  selectableMode: boolean
  selectedIds: string[]
  selectedCount: number
  selectedIdMap: Record<string, boolean>
  finishedDateMap: Record<string, string>
  researchDetailOpened: boolean
}

const PAGE_SIZE = 20

Page({
  data: {
    loading: false,
    products: [] as SkincareProductRespVO[],
    sortedProducts: [] as SkincareProductRespVO[],
    categories: [] as CategoryRespVO[],
    scope: 'in_cabinet' as SkincareProductListScope,
    activeCategory: '',
    totalCount: 0,
    pageNo: 1,
    hasMore: true,
    statusBarHeight: 0,
    headerOffset: 0,
    productDetailModalVisible: false,
    productDetailModalProductId: '',
    selectableMode: false,
    selectedIds: [] as string[],
    selectedCount: 0,
    selectedIdMap: {} as Record<string, boolean>,
    finishedDateMap: {} as Record<string, string>,
    researchDetailOpened: false,
  } as PageData,

  onLoad() {
    const { statusBarHeight, windowWidth } = getWindowLayoutMetrics()
    /* index.scss `.nav-bar` min-height 72rpx + padding-bottom 22rpx */
    this.setData({
      statusBarHeight,
      headerOffset: provisionalHeaderOffsetPx(statusBarHeight, windowWidth, 72 + 22),
    })
  },

  onReady() {
    syncPageHeaderOffsetPx(this, '.nav-bar-wrap')
  },

  onShow() {
    if (!getAccessToken()) {
      wx.switchTab({ url: '/pages/profile/index' })
      return
    }
    syncCustomTabBarForPage(this, 'cabinet')
    ensureCustomTabBarVisible()
    const pendingScope = this.consumePendingScope()
    const scope: SkincareProductListScope = pendingScope || 'in_cabinet'
    this.resetListState(scope)
    if (scope === 'in_cabinet') void this.loadCategories()
    else this.setData({ categories: [] })
    this.applyPendingFocusProduct()
    void this.loadProducts(true)
  },

  consumePendingScope(): SkincareProductListScope | null {
    let raw: unknown
    try {
      raw = wx.getStorageSync(SKINCARE_PRODUCT_LIST_PENDING_SCOPE_STORAGE_KEY)
      wx.removeStorageSync(SKINCARE_PRODUCT_LIST_PENDING_SCOPE_STORAGE_KEY)
    } catch {
      return null
    }
    const scope = String(raw || '') as SkincareProductListScope
    if (scope === 'researched_not_recorded' || scope === 'all_researched' || scope === 'in_cabinet') {
      return scope
    }
    return null
  },

  resetListState(scope: SkincareProductListScope) {
    this.setData({
      scope,
      activeCategory: '',
      products: [],
      sortedProducts: [],
      pageNo: 1,
      hasMore: true,
      selectableMode: false,
      selectedIds: [],
      selectedCount: 0,
      selectedIdMap: {},
      finishedDateMap: {},
      researchDetailOpened: false,
    })
  },

  async loadCategories() {
    try {
      const res = await SkincareCabinetApi.listCategories()
      const raw = res.data ?? []
      const categories = [...raw]
        .filter((c) => (c.count ?? 0) > 0 && String(c.category || '').trim() !== '')
        .sort((a, b) => String(a.category).localeCompare(String(b.category), 'zh-Hans-CN'))
      this.setData({ categories })
    } catch (e) {
      console.error('[skincare-cabinet] 加载分类失败', e)
    }
  },

  async loadProducts(reset = true) {
    if (this.data.loading) return
    if (!reset && !this.data.hasMore) return

    const pageNo = reset ? 1 : this.data.pageNo + 1
    this.setData({ loading: true })

    try {
      const res = await SkincareCabinetApi.listProducts({
        category: this.data.activeCategory || undefined,
        pageNo,
        pageSize: PAGE_SIZE,
        scope: this.data.scope,
      })
      const list = res.data?.list ?? []
      const total = res.data?.total ?? 0
      const nextProducts = reset ? list : [...this.data.products, ...list]
      const prunedMap = this.pruneFinishedDateMap(nextProducts)
      const prunedSelected = this.pruneSelectedIds(nextProducts)

      const shouldOpenResearchDetail = Boolean(
        reset &&
        this.data.scope === 'researched_not_recorded' &&
        nextProducts[0] &&
        !this.data.researchDetailOpened,
      )
      this.setData({
        products: nextProducts,
        sortedProducts: this.sortProductsByUsage(nextProducts),
        selectedIds: prunedSelected,
        selectedCount: prunedSelected.length,
        selectedIdMap: this.buildSelectedIdMap(prunedSelected),
        finishedDateMap: prunedMap,
        totalCount: total,
        pageNo,
        hasMore: list.length >= PAGE_SIZE,
        loading: false,
        researchDetailOpened: shouldOpenResearchDetail || this.data.researchDetailOpened,
        ...(shouldOpenResearchDetail ? {
          productDetailModalVisible: true,
          productDetailModalProductId: nextProducts[0].id,
        } : {}),
      })
    } catch (e) {
      console.error('[skincare-cabinet] 加载产品失败', e)
      this.setData({ loading: false })
    }
  },

  onCategoryTap(e: WechatMiniprogram.TouchEvent) {
    const category = String(e.currentTarget?.dataset?.category ?? '')
    if (category === this.data.activeCategory) return
    this.setData({
      activeCategory: category,
      products: [],
      sortedProducts: [],
      pageNo: 1,
      hasMore: true,
      selectableMode: false,
      selectedIds: [],
      selectedCount: 0,
      selectedIdMap: {},
      finishedDateMap: {},
    })
    this.loadProducts(true)
  },

  onCategoryAllTap() {
    if (this.data.activeCategory === '') return
    this.setData({
      activeCategory: '',
      products: [],
      sortedProducts: [],
      pageNo: 1,
      hasMore: true,
      selectableMode: false,
      selectedIds: [],
      selectedCount: 0,
      selectedIdMap: {},
      finishedDateMap: {},
    })
    this.loadProducts(true)
  },

  onProductTap(e: WechatMiniprogram.CustomEvent<{ product: SkincareProductRespVO }>) {
    if (this.data.selectableMode) return
    const product = e.detail.product
    this.setData({
      productDetailModalVisible: true,
      productDetailModalProductId: product.id,
    })
  },

  onProductLongPress(e: WechatMiniprogram.CustomEvent<{ product: SkincareProductRespVO }>) {
    if (this.data.scope !== 'in_cabinet' || this.data.selectableMode) return
    const id = String(e.detail?.product?.id || '')
    const initialSelected = id ? [id] : []
    this.setData({
      selectableMode: true,
      selectedIds: initialSelected,
      selectedCount: initialSelected.length,
      selectedIdMap: this.buildSelectedIdMap(initialSelected),
    })
  },

  onToggleSelect(e: WechatMiniprogram.CustomEvent<{ product: SkincareProductRespVO }>) {
    if (this.data.scope !== 'in_cabinet' || !this.data.selectableMode) return
    const id = String(e.detail?.product?.id || '')
    if (!id) return
    const set = new Set(this.data.selectedIds)
    if (set.has(id)) set.delete(id)
    else set.add(id)
    const ids = Array.from(set)
    this.setData({
      selectedIds: ids,
      selectedCount: set.size,
      selectedIdMap: this.buildSelectedIdMap(ids),
    })
  },

  onExitSelectableMode() {
    this.setData({ selectableMode: false, selectedIds: [], selectedCount: 0, selectedIdMap: {} })
  },

  async onBatchMarkFinished() {
    if (this.data.scope !== 'in_cabinet') return
    const ids = this.data.selectedIds
    if (!ids.length) {
      wx.showToast({ title: '请先选择商品', icon: 'none' })
      return
    }
    const succeededIds: string[] = []
    const updatedProducts = new Map<string, SkincareProductRespVO>()
    for (const id of ids) {
      try {
        const product = this.data.products.find((item) => item.id === id)
        const res = await SkincareCabinetApi.confirmProduct(id, 'finished', product?.version ?? 0)
        if (res.code === 0) {
          succeededIds.push(id)
          if (res.data) updatedProducts.set(id, res.data)
        }
      } catch (e) {
        console.error('[product-list] 标记用完失败', id, e)
      }
    }
    if (succeededIds.length <= 0) {
      wx.showToast({ title: '操作失败，请重试', icon: 'none' })
      return
    }
    const succeededSet = new Set(succeededIds)
    const failedIds = ids.filter((id) => !succeededSet.has(id))
    const now = this.todayText()
    const finishedDateMap = { ...this.data.finishedDateMap }
    succeededIds.forEach((id) => {
      finishedDateMap[id] = now
    })
    const nextProducts = this.data.products.map((p) => (
      succeededSet.has(p.id)
        ? (updatedProducts.get(p.id) ?? { ...p, usageStatus: 'finished' as SkincareProductRespVO['usageStatus'] })
        : p
    ))
    this.setData({
      products: nextProducts,
      sortedProducts: this.sortProductsByUsage(nextProducts),
      finishedDateMap,
      selectableMode: failedIds.length > 0,
      selectedIds: failedIds,
      selectedCount: failedIds.length,
      selectedIdMap: this.buildSelectedIdMap(failedIds),
    })
    wx.showToast({
      title: failedIds.length ? `成功${succeededIds.length}，失败${failedIds.length}` : '已标记用完',
      icon: failedIds.length ? 'none' : 'success',
    })
  },

  onBatchDelete() {
    if (this.data.scope !== 'in_cabinet') return
    const ids = this.data.selectedIds
    if (!ids.length) {
      wx.showToast({ title: '请先选择商品', icon: 'none' })
      return
    }
    wx.showModal({
      title: '删除商品',
      content: `确认删除已选 ${ids.length} 个商品吗？`,
      confirmColor: '#d94b4b',
      success: async (r) => {
        if (!r.confirm) return
        let ok = 0
        for (const id of ids) {
          try {
            const res = await SkincareCabinetApi.deleteProduct(id)
            if (res.code === 0) ok += 1
          } catch (e) {
            console.error('[product-list] 删除失败', id, e)
          }
        }
        if (ok <= 0) {
          wx.showToast({ title: '删除失败，请重试', icon: 'none' })
          return
        }
        void this.loadProducts(true)
        this.setData({ selectableMode: false, selectedIds: [], selectedCount: 0, selectedIdMap: {} })
        wx.showToast({ title: `已删除${ok}个`, icon: 'success' })
      },
    })
  },

  onProductDetailModalClose() {
    this.setData({ productDetailModalVisible: false, productDetailModalProductId: '' })
  },

  onProductDetailUpdated() {
    void this.loadProducts(true)
  },

  onBack() {
    wx.switchTab({ url: '/pages/skincare-cabinet/index' })
  },

  /** switchTab 前写入 focus id → 弹出设计稿商品详情弹窗 */
  applyPendingFocusProduct() {
    let raw: string | number | undefined
    try {
      raw = wx.getStorageSync(SKINCARE_PRODUCT_LIST_FOCUS_ID_STORAGE_KEY) as string | number
      wx.removeStorageSync(SKINCARE_PRODUCT_LIST_FOCUS_ID_STORAGE_KEY)
    } catch {
      return
    }
    if (raw == null || raw === '') return
    const id = String(raw)
    if (!/^[1-9][0-9]*$/.test(id)) return
    this.setData({
      productDetailModalVisible: true,
      productDetailModalProductId: id,
    })
  },

  onReachBottom() {
    this.loadProducts(false)
  },

  sortProductsByUsage(list: SkincareProductRespVO[]): SkincareProductRespVO[] {
    const rank = (usage: string): number => (usage === 'finished' ? 1 : 0)
    return [...list].sort((a, b) => {
      const diff = rank(String(a.usageStatus || '')) - rank(String(b.usageStatus || ''))
      if (diff !== 0) return diff
      return b.id.length - a.id.length || b.id.localeCompare(a.id)
    })
  },

  pruneSelectedIds(list: SkincareProductRespVO[]): string[] {
    const idSet = new Set(list.map((p) => String(p.id)).filter(Boolean))
    return this.data.selectedIds.filter((id) => idSet.has(id))
  },

  buildSelectedIdMap(ids: string[]): Record<string, boolean> {
    const map: Record<string, boolean> = {}
    ids.forEach((id) => { map[id] = true })
    return map
  },

  pruneFinishedDateMap(list: SkincareProductRespVO[]): Record<string, string> {
    const idSet = new Set(list.map((p) => String(p.id)).filter(Boolean))
    const next: Record<string, string> = {}
    Object.keys(this.data.finishedDateMap).forEach((k) => {
      const id = String(k)
      if (idSet.has(id) && this.data.finishedDateMap[id]) next[id] = this.data.finishedDateMap[id]
    })
    return next
  },

  todayText(): string {
    const d = new Date()
    const y = d.getFullYear()
    const m = String(d.getMonth() + 1).padStart(2, '0')
    const day = String(d.getDate()).padStart(2, '0')
    return `${y}.${m}.${day}`
  },

})
