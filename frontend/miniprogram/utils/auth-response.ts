/**
 * HotGo 的鉴权失败使用统一业务码 61，具体原因放在消息文本中。
 * 只有 access token 失效或过期时才尝试 refresh token；缺失、撤销等错误直接交给登录流程，
 * 避免对不可恢复的响应形成刷新重试循环。
 */
export function shouldRefreshAccessToken(code: number, message?: string): boolean {
  if (code === 401) {
    return true;
  }
  if (code !== 61) {
    return false;
  }
  return /AUTH_TOKEN_(?:INVALID|EXPIRED)/i.test(message ?? '');
}
