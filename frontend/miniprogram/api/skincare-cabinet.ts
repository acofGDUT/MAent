/**
 * 护肤柜 API —— HotGo `/api/mojing/skincare-cabinet*`
 * 页面内容保持不变，本文件只负责把 HotGo DTO 适配成现有页面使用的字段。
 */
import request, { type RequestCustom, getAccessToken, getTenantId, HTTP_BASE_URL, HTTP_API_PATH, getNgrokInterstitialBypassHeaders, PLATFORM_HEADER, TERMINAL_WECHAT_MINI_PROGRAM } from '../utils/request'

/** Stable across token refresh; account changes invalidate pending page work. */
export function cabinetAccountKey(): string {
  if (!getAccessToken()) return ''
  const user = wx.getStorageSync('userInfo')
  const id = user && typeof user === 'object' ? user.userId ?? user.id : undefined
  return id == null ? getAccessToken() : String(id)
}

/** switchTab 不能带 query，从护肤柜首页点产品进「全部产品」时用本地存储传 id */
export const SKINCARE_PRODUCT_LIST_FOCUS_ID_STORAGE_KEY = 'skincare_cabinet_pl_focus_product_id'

/** 从 Agent 结果卡打开护肤柜详情时，关闭详情后切回的 Tab 路由 */
export const SKINCARE_CABINET_FOCUS_RETURN_ROUTE_STORAGE_KEY = 'skincare_cabinet_focus_return_route_v1'

/** switchTab 不能带 query，完成卡进入待入柜产品页时用本地存储传范围 */
export const SKINCARE_PRODUCT_LIST_PENDING_SCOPE_STORAGE_KEY = 'skincare_cabinet_pl_pending_scope_v1'

export type SkincareProductListScope = 'in_cabinet' | 'researched_not_recorded' | 'all_researched'

/**
 * 「拍照识别」拍/选图后跳转魔镜精灵会话，以图片发送；redirectTo 无法带临时路径，用本地存储传递。
 */
export const SKINCARE_RECOGNIZE_PENDING_IMAGE_KEY = 'skincare_recognize_pending_image_v1'

// ---------------------------------------------------------------------------
// VO 类型定义
// ---------------------------------------------------------------------------

export interface RiskIngredientVO {
  name: string
  desc: string
}

export interface SkincareProductRespVO {
  id: string
  brand: string
  productName: string
  spec?: string
  category: string
  usageStatus: 'using' | 'unopened' | 'paused' | 'finished'
  usageStatusSource?: 'user_confirmed' | 'legacy_unknown' | 'unconfirmed'
  usageConfirmedAt?: string
  identityStatus?: 'confirmed' | 'unconfirmed'
  inCabinet?: boolean
  backupQuantity?: number | null
  version: number
  updatedAt?: string
  efficacyTags?: string[]
  coreIngredients?: string[]
  riskIngredients?: RiskIngredientVO[]
  commercialImg?: string
  userPhoto: string
  /** yyyy-MM-dd 或 Jackson 数组 [y,m,d]；展示请用 formatSkincareDateDisplay */
  openedDate?: string | number[]
  openedExpiry?: string | number[]
  expirationDate?: string | number[]
  storageCond?: string
  daysUntilExpiry?: number
  createTime: string
}

export interface TodayProductItem {
  stepId: string
  stepOrder: number
  stepTitle: string
  usage?: string
  effect?: string
  focusArea?: string
  cabinetProductId?: string
  productVersionAtGeneration?: number
  selectionReason?: string
  product: SkincareProductRespVO | null
  availability: 'available' | 'general_step' | 'paused' | 'finished' | 'unopened' | 'not_recorded' | 'unconfirmed' | 'expired' | 'missing' | 'unknown'
  changeStatus: 'unchanged' | 'changed' | 'unknown'
}

export interface TodayCustomRespVO {
  businessDate: string
  timezone: string
  planStatus: 'ready' | 'no_plan' | 'legacy_unlinked'
  diaryId?: string
  planVersion?: number
  diaryStateLabel: string | null
  morning: TodayProductItem[]
  evening: TodayProductItem[]
  hasPlacement: boolean
  requiresReview: boolean
  generation?: { status?: string; taskId?: string | null; errorCode?: string | null; retryable?: boolean }
  warnings?: Array<{ code: string; retryable?: boolean }>
}

export interface CategoryRespVO {
  category: string
  count: number
}

export interface ProductCreateReqVO {
  backupQuantity?: number | null
  clearFields?: string[]
  brand: string
  productName: string
  spec?: string
  category: string
  usageStatus?: string
  efficacyTags?: string[]
  coreIngredients?: string[]
  riskIngredients?: RiskIngredientVO[]
  commercialImg?: string
  userPhoto: string
  openedDate?: string
  openedExpiry?: string
  expirationDate?: string
  storageCond?: string
}

export interface ProductUpdateReqVO {
  expectedVersion: number
  backupQuantity?: number | null
  clearFields?: string[]
  confirmInCabinet?: boolean
  brand?: string
  productName?: string
  spec?: string
  category?: string
  usageStatus?: string
  efficacyTags?: string[]
  coreIngredients?: string[]
  riskIngredients?: RiskIngredientVO[]
  commercialImg?: string
  userPhoto?: string
  openedDate?: string
  openedExpiry?: string
  expirationDate?: string
  storageCond?: string
}

export interface PageResult<T> {
  list: T[]
  total: number
}

type HotGoProductListDTO = {
  list?: SkincareProductRespVO[]
  total?: number
}

type HotGoCategoryListDTO = {
  list?: CategoryRespVO[]
}

type HotGoProductCountDTO = {
  count?: number
}

const PATCH_METHOD = 'PATCH' as WechatMiniprogram.RequestOption['method']

/**
 * 后端 `LocalDate` 常序列化为 JSON 数组 [year, month, day]；`String(数组)` 会变成 `2026,5,17`，
 * 直接用 `{{字段}}` 也会像逗号分隔。统一格式化为 `YYYY.MM.DD`（月日补零）。
 */
function pad2(n: number): string {
  return String(n).padStart(2, '0')
}

function tryYmdParts(raw: unknown): { y: number; m: number; d: number } | null {
  if (raw == null || raw === '') return null
  if (Array.isArray(raw) && raw.length >= 3) {
    const y = Number(raw[0])
    const m = Number(raw[1])
    const d = Number(raw[2])
    if (!Number.isFinite(y) || !Number.isFinite(m) || !Number.isFinite(d)) return null
    return { y, m, d }
  }
  const s = String(raw).trim()
  if (!s) return null
  const comma = s.match(/^(\d{4}),(\d{1,2}),(\d{1,2})$/)
  if (comma) {
    return { y: Number(comma[1]), m: Number(comma[2]), d: Number(comma[3]) }
  }
  return null
}

export function formatSkincareDateDisplay(raw: unknown): string {
  const parts = tryYmdParts(raw)
  if (parts) {
    return `${parts.y}.${pad2(parts.m)}.${pad2(parts.d)}`
  }
  const s = String(raw ?? '').trim()
  if (!s) return ''
  const dotted = s.match(/^(\d{4})\.(\d{1,2})\.(\d{1,2})$/)
  if (dotted) {
    return `${dotted[1]}.${dotted[2].padStart(2, '0')}.${dotted[3].padStart(2, '0')}`
  }
  const m = s.match(/^(\d{4})[-/.年](\d{1,2})[-/.月/](\d{1,2})/)
  if (m) {
    return `${m[1]}.${m[2].padStart(2, '0')}.${m[3].padStart(2, '0')}`
  }
  const iso = s.match(/^(\d{4}-\d{2}-\d{2})/)
  if (iso) {
    const [y, mo, day] = iso[1].split('-')
    return `${y}.${mo}.${day}`
  }
  return s
}

/** 供微信 `picker mode="date"` 的 value：`YYYY-MM-DD` */
export function skincareDateToPickerValue(raw: unknown): string {
  const parts = tryYmdParts(raw)
  if (parts) {
    return `${parts.y}-${pad2(parts.m)}-${pad2(parts.d)}`
  }
  const s = String(raw ?? '').trim()
  if (!s) return ''
  const dot = s.match(/^(\d{4})\.(\d{1,2})\.(\d{1,2})$/)
  if (dot) {
    return `${dot[1]}-${dot[2].padStart(2, '0')}-${dot[3].padStart(2, '0')}`
  }
  const sep = s.match(/^(\d{4})[-/](\d{1,2})[-/](\d{1,2})/)
  if (sep) {
    return `${sep[1]}-${sep[2].padStart(2, '0')}-${sep[3].padStart(2, '0')}`
  }
  const iso = s.match(/^(\d{4}-\d{2}-\d{2})/)
  if (iso) return iso[1]
  return ''
}

/** WeChat 真机 image 不加载 http；空值和占位字符串不当成图片。 */
export function toHttpsImageUrl(value: unknown): string {
  const url = String(value ?? '').trim()
  if (!url || /^(null|undefined)$/i.test(url)) return ''
  return url.replace(/^http:\/\//i, 'https://')
}

/** 确认录入优先用拍摄图；卡片/详情优先商业图，失败后再回退拍摄图。 */
export function pickCabinetProductImages(input: {
  preferred?: string
  commercialImg?: string
  userPhoto?: string
}): { displayImage: string; fallbackImage: string } {
  const preferred = toHttpsImageUrl(input.preferred) || String(input.preferred || '').trim()
  const commercial = toHttpsImageUrl(input.commercialImg)
  const userPhoto = toHttpsImageUrl(input.userPhoto)
  const displayImage = preferred || commercial || userPhoto
  const fallbackImage = [commercial, userPhoto].find((url) => url && url !== displayImage) || ''
  return { displayImage, fallbackImage }
}

function normalizeProductId(raw: unknown): string {
  // Reject already-rounded numeric IDs instead of opening a different product.
  if (typeof raw === 'number' && !Number.isSafeInteger(raw)) return ''
  const value = String(raw ?? '').trim()
  return /^[1-9][0-9]*$/.test(value) ? value : ''
}

function normalizeProduct(raw: SkincareProductRespVO | null | undefined): SkincareProductRespVO | null {
  if (!raw) return null
  if (!normalizeProductId(raw.id)) throw new Error('产品标识无效，请刷新后重试')
  return {
    ...raw,
    id: normalizeProductId(raw.id),
    version: Number(raw.version ?? 0) || 0,
  }
}

function normalizeProductList(raw: HotGoProductListDTO | null | undefined): PageResult<SkincareProductRespVO> {
  const list = Array.isArray(raw?.list)
    ? raw.list.map((item) => normalizeProduct(item)).filter((item): item is SkincareProductRespVO => !!item)
    : []
  return {
    list,
    total: Number(raw?.total ?? list.length) || 0,
  }
}

// ---------------------------------------------------------------------------
// API
// ---------------------------------------------------------------------------

export const SkincareCabinetApi = {
  getResearchProduct(taskId: string) {
    return request<SkincareProductRespVO>({
      url: `/mojing/skincare-cabinet/research/${encodeURIComponent(taskId)}/product`, method: 'GET',
      custom: { showLoading: false, showError: false },
    }).then(response => ({ ...response, data: response.code === 0 ? normalizeProduct(response.data) : null }))
  },
  recognizeProduct(filePath: string): Promise<{ code: number; msg?: string; data: SkincareProductRespVO | null }> {
    const token = getAccessToken()
    if (!token) return Promise.reject(new Error('请先登录后再识别产品'))
    return new Promise((resolve, reject) => {
      wx.uploadFile({
        url: `${HTTP_BASE_URL}${HTTP_API_PATH}/mojing/skincare-cabinet/recognize`,
        name: 'file', filePath, timeout: 190000,
        header: { ...getNgrokInterstitialBypassHeaders(), Authorization: token.startsWith('Bearer ') ? token : `Bearer ${token}`,
          'tenant-id': getTenantId(), platform: PLATFORM_HEADER, terminal: String(TERMINAL_WECHAT_MINI_PROGRAM) },
        success: (response) => {
          try {
            if (response.statusCode === 404) throw new Error('产品识别服务暂不可用，请稍后重试')
            if (response.statusCode === 401 || response.statusCode === 403) throw new Error('登录已失效，请重新登录')
            if (response.statusCode === 413) throw new Error('图片过大，请压缩后重新上传')
            if (response.statusCode === 408 || response.statusCode === 504) throw new Error('产品资料查询超时，请重试')
            if (response.statusCode < 200 || response.statusCode >= 300) throw new Error('产品识别服务暂不可用，请稍后重试')
            let result: { code: number; msg?: string; message?: string; data?: SkincareProductRespVO }
            try { result = JSON.parse(response.data) } catch (_) { throw new Error('产品识别服务响应异常，请重试') }
            if (!result || typeof result !== 'object' || typeof result.code !== 'number') throw new Error('产品识别服务响应异常，请重试')
            if (result.code !== 0) throw new Error(result.msg || result.message || '识别失败，请重试')
            resolve({ ...result, data: normalizeProduct(result.data) })
          } catch (error) { reject(error) }
        }, fail: (error) => {
          const detail = String(error?.errMsg || '')
          if (/file|路径|not exist|not found|no such/i.test(detail)) reject(new Error('图片已失效，请重新拍摄'))
          else reject(new Error('图片上传失败，请检查网络后重试'))
        },
      })
    })
  },
  /** PATCH /mojing/skincare-cabinet/products/{id} — 更新产品 */
  updateProduct(id: string, data: ProductUpdateReqVO, custom?: Partial<RequestCustom>) {
    return request<SkincareProductRespVO>({
      url: `/mojing/skincare-cabinet/products/${id}`,
      method: PATCH_METHOD,
      data: { ...data, apiVersion: 2 } as unknown as Record<string, unknown>,
      custom: { showLoading: true, loadingMsg: '更新中', ...(custom || {}) },
    }).then((resp) => ({
      ...resp,
      data: resp.code === 0 ? normalizeProduct(resp.data) : null,
    }))
  },

  /** POST /mojing/skincare-cabinet/products/{id}/confirm — 确认产品状态 */
  confirmProduct(id: string, usageStatus: SkincareProductRespVO['usageStatus'] = 'finished', expectedVersion = 0) {
    return request<SkincareProductRespVO>({
      url: `/mojing/skincare-cabinet/products/${id}/confirm`,
      method: 'POST',
      data: { usageStatus, expectedVersion },
      custom: { showLoading: true, loadingMsg: '更新中' },
    }).then((resp) => {
      const product = resp.code === 0 ? normalizeProduct(resp.data) : null
      if (resp.code === 0 && (!product || product.id !== id || product.usageStatus !== usageStatus
        || product.usageStatusSource !== 'user_confirmed' || product.version <= expectedVersion)) {
        wx.showToast({ title: '状态尚未同步，请刷新后重试', icon: 'none' })
        return { ...resp, code: 502, msg: '产品状态确认结果不完整', data: null }
      }
      return { ...resp, data: product }
    })
  },

  /** DELETE /mojing/skincare-cabinet/products/{id} — 删除产品 */
  deleteProduct(id: string) {
    return request<{ deleted?: boolean }>({
      url: `/mojing/skincare-cabinet/products/${id}`,
      method: 'DELETE',
      custom: { showLoading: true, loadingMsg: '删除中' },
    }).then((resp) => ({
      ...resp,
      data: Boolean(resp.data?.deleted ?? resp.code === 0),
    }))
  },

  /** GET /mojing/skincare-cabinet/products/{id} — 产品详情 */
  getProduct(id: string, custom?: Partial<RequestCustom>) {
    return request<SkincareProductRespVO>({
      url: `/mojing/skincare-cabinet/products/${id}`,
      method: 'GET',
      custom: { showLoading: true, ...(custom || {}) },
    }).then((resp) => ({
      ...resp,
      data: normalizeProduct(resp.data) as SkincareProductRespVO,
    }))
  },

  /** GET /mojing/skincare-cabinet/products — 产品列表（支持分类和数据范围筛选） */
  listProducts(params: {
    category?: string
    pageNo?: number
    pageSize?: number
    scope?: SkincareProductListScope
  } = {}) {
    const pageNo = params.pageNo ?? 1
    const pageSize = params.pageSize ?? 20
    return request<HotGoProductListDTO>({
      url: '/mojing/skincare-cabinet/products',
      method: 'GET',
      params: {
        category: params.category,
        scope: params.scope,
        limit: pageSize,
        offset: Math.max(0, (pageNo - 1) * pageSize),
      },
      custom: { showLoading: false, showError: false },
      timeout: 30000,
    }).then((resp) => ({
      ...resp,
      data: normalizeProductList(resp.data),
    }))
  },

  /** GET /mojing/skincare-cabinet/categories — 分类统计 */
  listCategories() {
    return request<HotGoCategoryListDTO>({
      url: '/mojing/skincare-cabinet/categories',
      method: 'GET',
      custom: { showLoading: false, showError: false },
      timeout: 30000,
    }).then((resp) => ({
      ...resp,
      data: Array.isArray(resp.data?.list) ? resp.data.list : [],
    }))
  },

  /** GET /mojing/skincare-cabinet/today — 今日定制 */
  getToday(date?: string, diaryId?: string) {
    return request<TodayCustomRespVO>({
      url: '/mojing/skincare-cabinet/today',
      method: 'GET',
      params: { date, diaryId },
      custom: { showLoading: false, showError: false },
      timeout: 30000,
    }).then((resp) => ({
      ...resp,
      data: resp.data ? {
        ...resp.data,
        morning: Array.isArray(resp.data.morning)
          ? resp.data.morning.map((item) => ({ ...item, product: normalizeProduct(item.product) }))
          : [],
        evening: Array.isArray(resp.data.evening)
          ? resp.data.evening.map((item) => ({ ...item, product: normalizeProduct(item.product) }))
          : [],
      } : resp.data,
    }))
  },

  /** GET /mojing/skincare-cabinet/products/count — 产品总数 */
  getProductCount() {
    return request<HotGoProductCountDTO>({
      url: '/mojing/skincare-cabinet/products/count',
      method: 'GET',
      custom: { showLoading: false, showError: false },
      timeout: 30000,
    }).then((resp) => ({
      ...resp,
      data: Number(resp.data?.count ?? 0) || 0,
    }))
  },
}

export default SkincareCabinetApi
