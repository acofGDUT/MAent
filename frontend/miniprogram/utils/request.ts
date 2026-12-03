/**
 * 原生 wx.request 封装，对齐 mojing-uniapp/sheep/request/index.js（luch-request）行为：
 *
 * ## 后端 Base Path（与 mojing-project-master 一致）
 * - 芋道 `WebProperties`：`**.controller.app.**` 下 Controller 统一前缀为 **`/app-api`**（见 `yudao.web.app-api.prefix`），
 *   不是从站点根路径 `/` 直接接业务路径。
 * - 单次请求 URL：`HTTP_BASE_URL` + `HTTP_API_PATH` + 业务路径（如 `/mojing/auth/...`、`/member/auth/...`）。
 * - **ngrok 直连 Spring Boot**：`HTTP_BASE_URL` = `https://<隧道域名>`（无尾斜杠），**不要**夹带 `/app-api`；
 *   若线上 Nginx 有路径如 `/mojing`，应写在 `HTTP_BASE_URL` 末尾（例：`https://host/mojing`），再拼 `/app-api`。
 * - **ngrok 免费域名**：未带 `ngrok-skip-browser-warning` 时，隧道会先返回 **HTML 验证页**，小程序会报「响应为 HTML 而非 JSON」。本文件在检测到 `HTTP_BASE_URL` 含 `ngrok` 时会自动附加该请求头；SSE/上传见 `api/chat.ts` 的 `buildSseOrUploadHeaders`。
 *
 * ## 内网穿透端口
 * - 隧道应转发到 **yudao-server** 的监听端口；仓库 `application-local.yaml` 默认 **`server.port: 48080`**。
 * - 配置中出现的 **8001** 多为 **Agent（Python）** `agent-backend-url`，勿与 Java API 端口混淆；若你把 Java 改为 8001，隧道应对准该端口。
 *
 * - Header：Authorization(Bearer)、terminal、tenant-id、platform、Accept、Content-Type
 * - Token：wx.getStorageSync('token') / 'refresh-token'；租户 wx.getStorageSync('tenant-id') 或 DEFAULT_TENANT_ID
 * - 登录成功：`/member/auth/*`、`/mojing/auth/*` 且业务 code===0 时，本文件内会 **直接** `wx.setStorageSync` 写入 token（不依赖是否注入 setToken）；后续请求由 buildRequestHeaders 自动带 `Authorization: Bearer <token>`
 * - 业务码：code === 0 成功；401 或 HotGo 61 + AUTH_TOKEN_INVALID/EXPIRED 刷新令牌队列 + 重试；其它错误 toast
 * - 可继续通过 configureRequestAuth 注入 setToken / logout / 登录跳转（用于额外业务态）
 */

import { resolveHttpBaseUrl } from '../config/api'
import { shouldRefreshAccessToken } from './auth-response'
import { persistUserInfoFromAuthData } from './user-info'

/** 与旧版 sheep/helper/const TerminalEnum.WECHAT_MINI_PROGRAM 一致 */
export const TERMINAL_WECHAT_MINI_PROGRAM = 10;

/** 与旧版 sheep/platform MP-WEIXIN 的 name 一致 */
export const PLATFORM_HEADER = 'WechatMiniProgram';

/**
 * 协议 + 主机（+ 可选网关路径如 `/mojing`），**不含** `/app-api`。
 * 联调 ngrok：与后端 `application-local*.yaml` 中回调地址一致，为 `https://kolby-palaeontologic-fuzzily.ngrok-free.dev`。
 */
export let HTTP_BASE_URL = resolveHttpBaseUrl()

/** HotGo App API 前缀；当前原生路由为 `/api`。 */
export const HTTP_API_PATH = '/api';

/** 对应 .env MOJING_TENANT_ID */
export let DEFAULT_TENANT_ID = '1';

const TOKEN_KEY = 'token';
/** 少数项目或旧代码可能用此键，作兜底 */
const TOKEN_KEY_ALT = 'accessToken';
const REFRESH_TOKEN_KEY = 'refresh-token';
const TENANT_STORAGE_KEY = 'tenant-id';
const AUTH_LOCK_KEY = 'auth-lock';
const AUTH_LOCK_TTL_MS = 1200;

const DEFAULT_TIMEOUT_MS = 8000;

export interface ApiResponse<T = unknown> {
  code: number;
  msg?: string;
  message?: string;
  data?: T;
}

/** 对齐旧版 request custom 选项 */
export interface RequestCustom {
  showSuccess?: boolean;
  successMsg?: string;
  showError?: boolean;
  errorMsg?: string;
  showLoading?: boolean;
  loadingMsg?: string;
  /** 为 true 时需已登录，否则跳转登录 */
  auth?: boolean;
  /** 是否携带 Authorization（默认 true） */
  isToken?: boolean;
  /** Token 失效时是否刷新并重放请求（默认 true） */
  refreshOnAuthFailure?: boolean;
}

export interface RequestOptions {
  url: string;
  method?: WechatMiniprogram.RequestOption['method'];
  data?: Record<string, unknown> | unknown[] | string | ArrayBuffer;
  /** 拼到 URL 的 query，与旧版 luch-request params 一致（GET/POST 均可带） */
  params?: Record<string, string | number | boolean | undefined | null>;
  header?: Record<string, string>;
  custom?: RequestCustom;
  timeout?: number;
}

/** 与旧版 sheep/store user 对应，由业务在启动时注入 */
export interface RequestAuthHooks {
  isLogin?: () => boolean;
  setToken?: (accessToken: string, refreshToken?: string) => void;
  logout?: (silent?: boolean) => void;
  navigateToLogin?: (redirectFullPath: string) => void;
  /** 默认 `/pages/login/index` */
  loginPagePath?: string;
}

let authHooks: RequestAuthHooks = {};

export function configureRequestAuth(hooks: RequestAuthHooks): void {
  authHooks = { ...authHooks, ...hooks };
}

export function setHttpBaseUrl(baseUrl: string): void {
  HTTP_BASE_URL = baseUrl.replace(/\/$/, '');
}

export function setDefaultTenantId(tenantId: string): void {
  DEFAULT_TENANT_ID = tenantId;
}

/**
 * ngrok 免费隧道对「非浏览器」请求若未带此头，会返回 HTML 中间页而非转发到本地服务。
 * 小程序 `wx.request` 需显式带上，值任意非空即可（常用 `true`）。
 *
 * @see https://ngrok.com/docs/pricing-limits/free-plan-limits（免费隧道与浏览器警告说明）
 */
export function getNgrokInterstitialBypassHeaders(): Record<string, string> {
  if (/\bngrok\b/i.test(HTTP_BASE_URL)) {
    return { 'ngrok-skip-browser-warning': 'true' };
  }
  return {};
}

const defaultCustom: Required<RequestCustom> = {
  showSuccess: false,
  successMsg: '',
  showError: true,
  errorMsg: '',
  showLoading: true,
  loadingMsg: '加载中',
  auth: false,
  isToken: true,
  refreshOnAuthFailure: true,
};

function mergeCustom(custom?: RequestCustom): Required<RequestCustom> {
  return { ...defaultCustom, ...custom };
}

let loadingCount = 0;

function closeLoading(): void {
  if (loadingCount > 0) loadingCount--;
  if (loadingCount === 0) {
    wx.hideLoading();
  }
}

function showLoadingOnce(title: string): void {
  loadingCount++;
  if (loadingCount === 1) {
    wx.showLoading({ title, mask: true, fail: () => wx.hideLoading() });
  }
}

function shouldBlockAuthRedirect(): boolean {
  try {
    const last = Number(wx.getStorageSync(AUTH_LOCK_KEY) || 0);
    return Date.now() - last < AUTH_LOCK_TTL_MS;
  } catch {
    return false;
  }
}

function setAuthRedirectLock(): void {
  try {
    wx.setStorageSync(AUTH_LOCK_KEY, Date.now());
  } catch {
    /* ignore */
  }
}

function getCurrentFullPath(): string {
  try {
    const pages = getCurrentPages();
    const cur = pages[pages.length - 1] as WechatMiniprogram.Page.TrivialInstance | undefined;
    const route = cur?.route;
    const options = (cur?.options || {}) as Record<string, string>;
    const query = Object.keys(options)
      .map((k) => `${k}=${options[k]}`)
      .join('&');
    if (!route) {
      return '/pages/chat-detail/index';
    }
    return '/' + route + (query ? `?${query}` : '');
  } catch {
    return '/pages/chat-detail/index';
  }
}

function navigateToLoginDefault(redirectFullPath: string): void {
  if (shouldBlockAuthRedirect()) {
    return;
  }
  setAuthRedirectLock();
  const path = authHooks.loginPagePath ?? '/pages/login/index';
  const redirect = encodeURIComponent(redirectFullPath || getCurrentFullPath());
  const targetUrl = `${path}?redirect=${redirect}`;
  wx.navigateTo({
    url: targetUrl,
    fail: () => {
      wx.redirectTo({ url: targetUrl });
    },
  });
}

function gotoLoginWithRedirect(redirectTarget = ''): void {
  const target = redirectTarget || getCurrentFullPath();
  const fn = authHooks.navigateToLogin ?? navigateToLoginDefault;
  fn(target);
}

function isUserLoggedIn(): boolean {
  if (authHooks.isLogin) {
    return authHooks.isLogin();
  }
  return Boolean(getAccessToken());
}

function appendQuery(url: string, params?: Record<string, string | number | boolean | undefined | null>): string {
  if (!params || Object.keys(params).length === 0) {
    return url;
  }
  const parts: string[] = [];
  for (const [k, v] of Object.entries(params)) {
    if (v === undefined || v === null) continue;
    parts.push(`${encodeURIComponent(k)}=${encodeURIComponent(String(v))}`);
  }
  if (parts.length === 0) {
    return url;
  }
  const q = parts.join('&');
  return url + (url.includes('?') ? '&' : '?') + q;
}

function buildFullUrl(url: string, params?: Record<string, string | number | boolean | undefined | null>): string {
  const base = `${HTTP_BASE_URL.replace(/\/$/, '')}${HTTP_API_PATH}`;
  const path = url.startsWith('/') ? url : `/${url}`;
  return appendQuery(`${base}${path}`, params);
}

function normalizeBearer(token: string): string {
  const trimmed = token.trim();
  if (!trimmed) return '';
  return trimmed.startsWith('Bearer ') ? trimmed : `Bearer ${trimmed}`;
}

/**
 * 每次调用都从 Storage **同步读取**（无缓存），供即将发起的 wx.request 使用。
 * 登录成功后应写入 `token`（与 trySaveTokenFromLoginResponse 一致）。
 */
export function getAccessToken(): string {
  try {
    const raw = wx.getStorageSync(TOKEN_KEY);
    if (typeof raw === 'string' && raw.trim()) {
      return raw.trim();
    }
    const alt = wx.getStorageSync(TOKEN_KEY_ALT);
    if (typeof alt === 'string' && alt.trim()) {
      return alt.trim();
    }
    if (raw !== undefined && raw !== null && raw !== '') {
      return String(raw).trim();
    }
    return '';
  } catch {
    return '';
  }
}

/** 获得刷新令牌 */
export function getRefreshToken(): string {
  try {
    const t = wx.getStorageSync(REFRESH_TOKEN_KEY);
    return typeof t === 'string' ? t : '';
  } catch {
    return '';
  }
}

/** 获得租户编号 */
export function getTenantId(): string {
  try {
    const id = wx.getStorageSync(TENANT_STORAGE_KEY);
    if (id !== undefined && id !== null && id !== '') {
      return String(id);
    }
  } catch {
    /* ignore */
  }
  return DEFAULT_TENANT_ID;
}

function getTerminal(): number {
  return TERMINAL_WECHAT_MINI_PROGRAM;
}

function asRecord(value: unknown): Record<string, unknown> {
  return value && typeof value === 'object' && !Array.isArray(value)
    ? value as Record<string, unknown>
    : {};
}

function unwrapHotGoResult(value: unknown): Record<string, unknown> {
  const root = asRecord(value);
  const result = asRecord(root.result);
  return Object.keys(result).length > 0 ? result : root;
}

function normalizeApiResponse(body: ApiResponse): ApiResponse {
  if (body && typeof body === 'object' && body.msg === undefined && typeof body.message === 'string') {
    return { ...body, msg: body.message };
  }
  return body;
}

/**
 * 登录/刷新令牌类接口成功后，将 accessToken、refreshToken 写入本地；
 * 兼容旧芋道 `data.accessToken` 和 HotGo `data.result.access_token`。
 */
function trySaveTokenFromLoginResponse(url: string, body: ApiResponse): void {
  if (body.code !== 0 || !body.data || typeof body.data !== 'object' || body.data === null) {
    return;
  }
  const isAuthUrl = url.indexOf('/member/auth/') >= 0 || url.indexOf('/mojing/auth/') >= 0;
  if (!isAuthUrl) {
    return;
  }
  const d = unwrapHotGoResult(body.data);
  const accessToken = d.accessToken ?? d.access_token;
  if (typeof accessToken !== 'string' || !accessToken) {
    return;
  }
  const refreshTokenRaw = d.refreshToken ?? d.refresh_token;
  const refreshToken = typeof refreshTokenRaw === 'string' ? refreshTokenRaw : undefined;
  try {
    wx.setStorageSync(TOKEN_KEY, accessToken);
    if (refreshToken) {
      wx.setStorageSync(REFRESH_TOKEN_KEY, refreshToken);
    }
    persistUserInfoFromAuthData(d);
  } catch {
    /* ignore */
  }
  authHooks.setToken?.(accessToken, refreshToken);
}

function mapHttpStatusToMessage(statusCode: number, loggedIn: boolean): string {
  switch (statusCode) {
    case 400:
      return '请求错误';
    case 401:
      return loggedIn ? '您的登陆已过期' : '请先登录';
    case 403:
      return '拒绝访问';
    case 404:
      return '请求出错';
    case 408:
      return '请求超时';
    case 429:
      return '请求频繁, 请稍后再访问';
    case 500:
      return '服务器开小差啦,请稍后再试~';
    case 501:
      return '服务未实现';
    case 502:
      return '网络错误';
    case 503:
      return '服务不可用';
    case 504:
      return '网络超时';
    case 505:
      return 'HTTP 版本不受支持';
    default:
      return '网络请求出错';
  }
}

function handleAuthorized(): Promise<never> {
  const loggedIn = isUserLoggedIn();
  authHooks.logout?.(true);
  gotoLoginWithRedirect(getCurrentFullPath());
  return Promise.reject({
    code: 401,
    msg: loggedIn ? '您的登陆已过期' : '请先登录',
  } as ApiResponse);
}

/** Axios 无感知刷新队列（对齐旧版 requestList / isRefreshToken） */
let requestList: Array<() => void> = [];
let isRefreshToken = false;

function buildRequestHeaders(
  custom: Required<RequestCustom>,
  extra?: Record<string, string>,
): Record<string, string> {
  const extraSafe = { ...(extra || {}) };
  // 避免业务传入空 Authorization 覆盖；最终统一用 Storage 里的 token 写入
  delete extraSafe.Authorization;
  delete extraSafe.authorization;

  const header: Record<string, string> = {
    Accept: 'text/json',
    'Content-Type': 'application/json;charset=UTF-8',
    platform: PLATFORM_HEADER,
    ...extraSafe,
  };

  if (custom.isToken) {
    const rawToken = getAccessToken();
    if (rawToken) {
      header.Authorization = normalizeBearer(rawToken);
    }
  }

  header.terminal = String(getTerminal());
  header.Accept = '*/*';
  header['tenant-id'] = getTenantId();
  Object.assign(header, getNgrokInterstitialBypassHeaders());
  return header;
}

/**
 * 解析芋道 CommonResult JSON。
 * 常见失败原因：网关/ngrok 返回 HTML、空 body、或非 CommonResult 对象被 String 成 "[object Object]"。
 */
function parseJsonResponse(data: unknown): ApiResponse {
  if (typeof data === 'object' && data !== null && 'code' in (data as Record<string, unknown>)) {
    return normalizeApiResponse(data as ApiResponse);
  }

  if (typeof data === 'object' && data !== null) {
    try {
      return normalizeApiResponse(JSON.parse(JSON.stringify(data)) as ApiResponse);
    } catch {
      /* fallthrough */
    }
  }

  const raw = typeof data === 'string' ? data.trim() : String(data ?? '');
  if (!raw) {
    throw new Error('响应体为空，无法解析为 JSON');
  }
  if (raw.startsWith('<') || /<!DOCTYPE/i.test(raw)) {
    throw new Error(
      '响应为 HTML 而非 JSON（常见于 ngrok 免费域名验证页、网关错误页或反代未指到后端）',
    );
  }
  if (raw === '[object Object]') {
    throw new Error('响应格式异常（缺少业务 code 字段）');
  }

  try {
    return normalizeApiResponse(JSON.parse(raw) as ApiResponse);
  } catch {
    throw new Error(`响应非合法 JSON，片段：${raw.slice(0, 120)}`);
  }
}

/**
 * 对齐 HotGo：POST /mojing/auth/refresh
 * 成功后需写入 token（trySaveTokenFromLoginResponse 或业务 setToken）
 */
async function callRefreshTokenApi(refreshTokenValue: string): Promise<ApiResponse> {
  const url = buildFullUrl('/mojing/auth/refresh');
  const custom = mergeCustom({ showLoading: false, showError: false, isToken: true });
  const header = buildRequestHeaders(custom);

  return new Promise((resolve, reject) => {
    wx.request({
      url,
      method: 'POST',
      data: { refresh_token: refreshTokenValue } as WechatMiniprogram.IAnyObject,
      header,
      timeout: DEFAULT_TIMEOUT_MS,
      success(res) {
        if (res.statusCode !== 200) {
          reject(new Error('刷新失败'));
          return;
        }
        try {
          const body = parseJsonResponse(res.data);
          trySaveTokenFromLoginResponse('/mojing/auth/refresh', body);
          resolve(body);
        } catch {
          reject(new Error('刷新响应解析失败'));
        }
      },
      fail: reject,
    });
  });
}

/**
 * 供无法走 JSON request() 封装的接口使用，例如 SSE / upload。
 * 成功后会把新的 accessToken 写入 storage；若已有 JSON 请求正在刷新，则等待它完成。
 */
export async function refreshAccessTokenForRequest(): Promise<boolean> {
  if (isRefreshToken) {
    await new Promise<void>((resolve) => {
      requestList.push(resolve);
    });
    return Boolean(getAccessToken());
  }

  const rt = getRefreshToken();
  if (!rt) {
    return false;
  }

  isRefreshToken = true;
  try {
    const refreshTokenResult = await callRefreshTokenApi(rt);
    return refreshTokenResult.code === 0 && Boolean(getAccessToken());
  } catch {
    return false;
  } finally {
    requestList.forEach((cb) => {
      cb();
    });
    requestList = [];
    isRefreshToken = false;
  }
}

async function refreshTokenAndReplay<T>(options: RequestOptions): Promise<ApiResponse<T>> {
  if (options.url.indexOf('/member/auth/refresh-token') >= 0) {
    return Promise.reject('error');
  }

  if (!isRefreshToken) {
    isRefreshToken = true;
    const rt = getRefreshToken();
    if (!rt) {
      try {
        requestList.forEach((cb) => {
          cb();
        });
      } finally {
        requestList = [];
        isRefreshToken = false;
      }
      return handleAuthorized();
    }

    try {
      const refreshTokenResult = await callRefreshTokenApi(rt);
      if (refreshTokenResult.code !== 0) {
        throw new Error('刷新令牌失败');
      }
      requestList.forEach((cb) => {
        cb();
      });
      requestList = [];
      return await request<T>(options);
    } catch {
      requestList.forEach((cb) => {
        cb();
      });
      requestList = [];
      return handleAuthorized();
    } finally {
      requestList = [];
      isRefreshToken = false;
    }
  }

  return new Promise((resolve, reject) => {
    requestList.push(() => {
      request<T>(options)
        .then(resolve)
        .catch(reject);
    });
  });
}

function applyBusinessCodeHandling<T>(
  body: ApiResponse<T>,
  custom: Required<RequestCustom>,
  options: RequestOptions,
): Promise<ApiResponse<T>> {
  if (body.code !== 0) {
    if (custom.refreshOnAuthFailure && shouldRefreshAccessToken(body.code, body.msg ?? body.message)) {
      return refreshTokenAndReplay<T>(options);
    }
    if (String(body.code).includes('1011007')) {
      console.error(`分销用户绑定失败，原因：${body.msg ?? ''}`);
    } else if (custom.showError) {
      wx.showToast({
        title: body.msg || custom.errorMsg || '服务器开小差啦,请稍后再试~',
        icon: 'none',
        mask: true,
      });
    }
  } else if (custom.showSuccess && custom.successMsg !== '') {
    wx.showToast({ title: custom.successMsg, icon: 'none' });
  }
  return Promise.resolve(body);
}

function wxHttpRequest<T>(
  options: RequestOptions,
  custom: Required<RequestCustom>,
): Promise<ApiResponse<T>> {
  const method = options.method ?? 'GET';
  const fullUrl = buildFullUrl(options.url, options.params);
  const header = buildRequestHeaders(custom, options.header);

  const jsonBody =
    method === 'GET' || method === 'OPTIONS'
      ? undefined
      : options.data !== undefined
        ? options.data
        : {};

  return new Promise((resolve, reject) => {
    wx.request({
      url: fullUrl,
      method,
      data: jsonBody as WechatMiniprogram.IAnyObject | string | ArrayBuffer,
      header,
      timeout: options.timeout ?? DEFAULT_TIMEOUT_MS,
      success(res) {
        const sc = res.statusCode;
        if (sc !== undefined && (sc < 200 || sc >= 300)) {
          const msg = mapHttpStatusToMessage(sc, isUserLoggedIn());
          if (custom.showError) {
            const errBody = res.data as { msg?: string } | undefined;
            wx.showToast({
              title: errBody?.msg || msg,
              icon: 'none',
              mask: true,
            });
          }
          // 附带 HTTP 状态码便于排查（如 502=网关/上游不可用）
          reject(new Error(`${msg}（HTTP ${sc}）`));
          return;
        }
        try {
          const body = parseJsonResponse(res.data) as ApiResponse<T>;
          resolve(body);
        } catch (e) {
          const detail = e instanceof Error ? e.message : '响应解析失败';
          try {
            console.error('[request] 解析失败', options.method, fullUrl, detail);
          } catch {
            /* ignore */
          }
          reject(new Error(detail));
        }
      },
      fail(err) {
        let errorMessage = '网络请求出错';
        if (err?.errMsg?.includes('timeout')) {
          errorMessage = '请求超时';
        }
        if (custom.showError) {
          wx.showToast({ title: errorMessage, icon: 'none', mask: true });
        }
        reject(err);
      },
    });
  });
}

/**
 * 发起请求（对齐旧版 export default request）
 */
export default function request<T = unknown>(options: RequestOptions): Promise<ApiResponse<T>> {
  const custom = mergeCustom(options.custom);

  if (custom.auth && !isUserLoggedIn()) {
    gotoLoginWithRedirect(getCurrentFullPath());
    return Promise.reject(new Error('需要登录'));
  }

  if (custom.showLoading) {
    showLoadingOnce(custom.loadingMsg);
  }

  return wxHttpRequest<T>(options, custom)
    .then(async (body) => {
      trySaveTokenFromLoginResponse(options.url, body);
      custom.showLoading && closeLoading();
      return applyBusinessCodeHandling(body, custom, options);
    })
    .catch((err) => {
      custom.showLoading && closeLoading();
      return Promise.reject(err);
    });
}

/** wx.request fail、断网、超时等，用于中枢提示「网络不可用」而不是业务错误。 */
export function isLikelyNetworkFailure(err: unknown): boolean {
  if (!err) return false
  const raw =
    err instanceof Error
      ? `${err.message} ${err.name}`
      : typeof err === 'string'
        ? err
        : JSON.stringify(err)
  const msg = raw.toLowerCase()
  return (
    msg.includes('request:fail') ||
    msg.includes('fail net') ||
    msg.includes('offline') ||
    msg.includes('network') ||
    msg.includes('timeout') ||
    msg.includes('超时') ||
    msg.includes('网络')
  )
}

export function toastNetworkUnavailable(): void {
  wx.showToast({ title: '网络不可用', icon: 'none' })
}

export function isDeviceOfflineNetworkType(networkType: string): boolean {
  return networkType === 'none' || networkType === 'offline'
}
