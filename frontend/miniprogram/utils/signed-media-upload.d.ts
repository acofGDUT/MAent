export function uploadLocalFileToApi(options: {
  wxApi: Pick<WechatMiniprogram.Wx, 'uploadFile'>
  filePath: string
  url: string
  header?: Record<string, string>
  formData?: Record<string, string>
}): Promise<unknown>
