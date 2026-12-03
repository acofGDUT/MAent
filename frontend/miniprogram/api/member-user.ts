/**
 * 会员用户个人中心 —— 对齐 ruoyi-vue-pro `AppMemberUserController`、`AppFileController`
 * - GET `/member/user/get`
 * - PUT `/member/user/update`
 * - POST `/mojing/user/avatar` — multipart `file`，上传后写入用户头像
 * - POST `/infra/file/upload` — 旧芋道上传，护肤柜等仍在使用
 */

import request, {
  HTTP_API_PATH,
  HTTP_BASE_URL,
  PLATFORM_HEADER,
  TERMINAL_WECHAT_MINI_PROGRAM,
  getAccessToken,
  getNgrokInterstitialBypassHeaders,
  getTenantId,
  type ApiResponse,
} from '../utils/request'
import { mergeStoredUserProfile } from '../utils/user-info'

/** 与 `AppMemberUserInfoRespVO` 字段一致 */
export interface AppMemberUserInfoRespVO {
  id?: number | string
  nickname?: string
  avatar?: string
  mobile?: string
  sex?: number
  /**
   * 芋道 Jackson：`LocalDateTime` 默认序列化为**毫秒时间戳**（见 `TimestampLocalDateTimeSerializer`）
   */
  birthday?: string | number
  point?: number
  experience?: number
  /** 与后端 `AppMemberUserInfoRespVO.subscribeMessageNotify` 一致 */
  subscribeMessageNotify?: boolean
  /**
   * 账号状态（后端需在 VO 中返回；当前仓库 Java VO 可能尚未加字段，小程序侧先做兼容）。
   * 冷静期示例：`canceling`
   */
  status?: string | number
}

/** 与 `AppMemberUserUpdateReqVO` 一致；未修改的字段可不传（由服务端/MP 更新策略处理） */
export interface AppMemberUserUpdateReq {
  nickname?: string
  /** 须为可访问的 http(s) URL，与上传接口返回一致 */
  avatar?: string
  sex?: number
  /** 须为毫秒时间戳，与后端 `AppMemberUserUpdateReqVO` 说明一致 */
  birthday?: number
}

/** `yyyy-MM-dd` → 当日 0 点本地时区的毫秒时间戳，供更新生日 */
export function memberBirthdayIsoToApiMillis(isoDate: string): number {
  const m = isoDate.match(/^(\d{4})-(\d{2})-(\d{2})/)
  if (!m) {
    throw new Error('生日格式无效')
  }
  const y = Number(m[1])
  const mo = Number(m[2])
  const d = Number(m[3])
  return new Date(y, mo - 1, d, 0, 0, 0, 0).getTime()
}

/** 将 GET 返回的生日（时间戳或字符串）规范为 `yyyy-MM-dd`，供日期选择器 */
export function memberBirthdayFromApiToIso(v: string | number | undefined | null, fallback: string): string {
  if (v == null || v === '') return fallback
  if (typeof v === 'number' && Number.isFinite(v)) {
    return millisToLocalIsoDate(v)
  }
  const s = String(v).trim()
  if (/^\d{10,}$/.test(s)) {
    const ms = Number(s)
    return Number.isFinite(ms) ? millisToLocalIsoDate(ms) : fallback
  }
  const iso = s.match(/^(\d{4}-\d{2}-\d{2})/)
  return iso ? iso[1] : fallback
}

function millisToLocalIsoDate(ms: number): string {
  const d = new Date(ms)
  const y = d.getFullYear()
  const m = String(d.getMonth() + 1).padStart(2, '0')
  const day = String(d.getDate()).padStart(2, '0')
  return `${y}-${m}-${day}`
}

const INFRA_FILE_UPLOAD_PATH = '/infra/file/upload'

type AnyRecord = Record<string, unknown>

function asRecord(value: unknown): AnyRecord {
  return value && typeof value === 'object' && !Array.isArray(value)
    ? value as AnyRecord
    : {}
}

function unwrapHotGoResult(value: unknown): AnyRecord {
  const root = asRecord(value)
  const result = asRecord(root.result)
  return Object.keys(result).length > 0 ? result : root
}

function stringValue(value: unknown): string | undefined {
  return typeof value === 'string' && value.trim() ? value.trim() : undefined
}

function normalizeMojingProfileResponse(resp: ApiResponse<unknown>): ApiResponse<AppMemberUserInfoRespVO> {
  const result = unwrapHotGoResult(resp.data)
  const profile = asRecord(result.profile)
  const identity = asRecord(result.identity_summary)
  const data: AppMemberUserInfoRespVO = {
    id: stringValue(result.user_id),
    nickname: stringValue(profile.nickname),
    avatar: stringValue(profile.avatar_url),
    mobile: stringValue(identity.mobile_masked),
  }
  mergeStoredUserProfile({
    nickname: data.nickname,
    avatar: data.avatar,
  })
  return { ...resp, data }
}

function buildAppApiUrl(path: string): string {
  const base = `${HTTP_BASE_URL.replace(/\/$/, '')}${HTTP_API_PATH}`
  const p = path.startsWith('/') ? path : `/${path}`
  return `${base}${p}`
}

function normalizeBearer(token: string): string {
  return token.startsWith('Bearer ') ? token : `Bearer ${token}`
}

function buildUploadHeaders(): Record<string, string> {
  const headers: Record<string, string> = {
    ...getNgrokInterstitialBypassHeaders(),
    Accept: '*/*',
    platform: PLATFORM_HEADER,
    terminal: String(TERMINAL_WECHAT_MINI_PROGRAM),
    'tenant-id': getTenantId(),
  }
  const token = getAccessToken()
  if (token) {
    headers.Authorization = normalizeBearer(token)
  }
  return headers
}

function parseUploadFileBodyAsJson<T>(res: WechatMiniprogram.UploadFileSuccessCallbackResult): ApiResponse<T> {
  const sc = res.statusCode
  if (typeof sc === 'number' && (sc < 200 || sc >= 300)) {
    const body = String(res.data ?? '')
    const isHtml = body.trimStart().startsWith('<')
    throw new Error(
      isHtml ? `上传失败（HTTP ${sc}，服务返回了错误页）` : `上传失败（HTTP ${sc}）`,
    )
  }
  const raw = res.data
  if (typeof raw !== 'string') {
    throw new Error('上传失败：响应类型异常')
  }
  const trimmed = raw.trim()
  if (!trimmed) {
    throw new Error('上传失败：响应为空')
  }
  if (trimmed.startsWith('<')) {
    throw new Error('上传失败：服务返回了 HTML 而非 JSON')
  }
  try {
    return JSON.parse(trimmed) as ApiResponse<T>
  } catch {
    throw new Error('上传失败：无法解析 JSON')
  }
}

/** GET /mojing/user/profile */
export function getMemberUserInfo() {
  return request<unknown>({
    url: '/mojing/user/profile',
    method: 'GET',
    custom: {
      auth: true,
      showLoading: false,
      showError: false,
    },
  }).then(normalizeMojingProfileResponse)
}

/** POST /mojing/user/profile */
export function updateMemberUser(data: AppMemberUserUpdateReq) {
  return request<unknown>({
    url: '/mojing/user/profile',
    method: 'POST',
    data: {
      nickname: data.nickname,
      avatar_url: data.avatar,
    },
    custom: {
      auth: true,
      showLoading: false,
      showError: false,
    },
  }).then((resp) => {
    const normalized = normalizeMojingProfileResponse(resp)
    return {
      ...normalized,
      data: normalized.code === 0,
    } as ApiResponse<boolean>
  })
}

/**
 * 撤销注销申请（冷静期内）。
 * 后端需在 `AppMemberUserController` 等增加对应 POST/PUT 后，将 url 改为实际路径。
 * 未实现时请求会失败，弹窗内会提示用户。
 */
export function revokeMemberAccountCancellation() {
  return request<boolean>({
    url: '/member/user/cancel-revoke',
    method: 'POST',
    data: {},
    custom: {
      auth: true,
      showLoading: true,
      showError: false,
    },
  })
}

/**
 * 先 GET 当前会员资料，再带上 patch 中未出现的 avatar/sex/birthday，避免 `updateById` 把未传字段写成 null。
 */
export async function updateMemberUserPreservingFields(patch: AppMemberUserUpdateReq) {
  const body: AppMemberUserUpdateReq = { ...patch }
  try {
    const cur = await getMemberUserInfo()
    if (cur.code === 0 && cur.data) {
      const u = cur.data
      if (body.nickname === undefined) {
        const n = (u.nickname || '').trim()
        if (n) body.nickname = n
      }
      if (body.avatar === undefined) {
        const av = (u.avatar || '').trim()
        if (/^https?:\/\//i.test(av)) body.avatar = av
      }
      if (body.sex === undefined && u.sex != null) body.sex = u.sex
      if (body.birthday === undefined && u.birthday != null && u.birthday !== '') {
        if (typeof u.birthday === 'number' && Number.isFinite(u.birthday)) {
          body.birthday = u.birthday
        } else {
          const s = String(u.birthday).trim()
          if (/^\d{10,}$/.test(s)) {
            body.birthday = Number(s)
          } else {
            const iso = s.match(/^(\d{4}-\d{2}-\d{2})/)
            if (iso) body.birthday = memberBirthdayIsoToApiMillis(iso[1])
          }
        }
      }
    }
  } catch {
    /* 网络失败时仍尝试仅提交 patch */
  }
  return updateMemberUser(body)
}

/**
 * POST /mojing/user/avatar — 上传图片并保存为当前用户头像。
 * 成功时 data 为可展示的 https 头像地址。
 */
export function uploadMemberAvatar(filePath: string): Promise<ApiResponse<string>> {
  if (!filePath) {
    return Promise.reject(new Error('filePath is required'))
  }
  if (!getAccessToken()) {
    return Promise.reject(new Error('未登录，无法上传'))
  }
  const url = buildAppApiUrl('/mojing/user/avatar')
  const header = buildUploadHeaders()
  return new Promise((resolve, reject) => {
    wx.uploadFile({
      url,
      filePath,
      name: 'file',
      header,
      success(res) {
        try {
          const body = parseUploadFileBodyAsJson<unknown>(res)
          const avatarURL = avatarURLFromUploadBody(body)
          if (body.code !== 0) {
            resolve({ ...body, data: avatarURL, msg: body.msg || body.message || '上传失败' })
            return
          }
          if (!avatarURL) {
            resolve({ ...body, code: body.code === 0 ? -1 : body.code, data: '', msg: '头像地址无效' })
            return
          }
          resolve({ ...body, data: avatarURL })
        } catch (e) {
          reject(e)
        }
      },
      fail: reject,
    })
  })
}

function avatarURLFromUploadBody(body: ApiResponse<unknown>): string {
  const root = asRecord(body.data)
  const result = unwrapHotGoResult(body.data)
  const profile = asRecord(result.profile)
  const candidates = [profile.avatar_url, result.avatar_url, result.stable_url, root.avatar_url]
  for (const value of candidates) {
    if (typeof value === 'string' && /^https?:\/\//i.test(value.trim())) {
      return value.trim()
    }
  }
  return ''
}

/**
 * POST /infra/file/upload — `wx.uploadFile`，字段名 `file`；`directory` 须符合后端校验（无路径分隔符）
 */
export function uploadInfraFile(options: { filePath: string; directory?: string }): Promise<ApiResponse<string>> {
  const { filePath, directory } = options
  if (!filePath) {
    return Promise.reject(new Error('filePath is required'))
  }
  if (!getAccessToken()) {
    return Promise.reject(new Error('未登录，无法上传'))
  }
  const url = buildAppApiUrl(INFRA_FILE_UPLOAD_PATH)
  const header = buildUploadHeaders()

  const formData: Record<string, string> = {}
  if (directory) {
    formData.directory = directory
  }

  return new Promise((resolve, reject) => {
    wx.uploadFile({
      url,
      filePath,
      name: 'file',
      formData,
      header,
      success(res) {
        try {
          resolve(parseUploadFileBodyAsJson<string>(res))
        } catch (e) {
          reject(e)
        }
      },
      fail: reject,
    })
  })
}
