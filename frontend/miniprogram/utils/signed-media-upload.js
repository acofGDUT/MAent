'use strict'

function uploadLocalFileToApi(options) {
  const { wxApi, filePath, url, header, formData } = options
  if (!filePath || !url) return Promise.reject(new Error('图片上传参数不完整'))
  return new Promise((resolve, reject) => {
    wxApi.uploadFile({
      url,
      filePath,
      name: 'file',
      header: header || {},
      formData: formData || {},
      timeout: 60000,
      success: (response) => {
        const statusCode = Number(response && response.statusCode)
        if (statusCode < 200 || statusCode >= 300) {
          reject(new Error(`图片上传失败（HTTP ${statusCode || 'unknown'}）`))
          return
        }
        try {
          resolve(typeof response.data === 'string' ? JSON.parse(response.data) : response.data)
        } catch {
          reject(new Error('图片上传响应不是有效 JSON'))
        }
      },
      fail: reject,
    })
  })
}

module.exports = { uploadLocalFileToApi }
