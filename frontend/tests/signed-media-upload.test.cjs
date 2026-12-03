const assert = require('node:assert/strict')
const test = require('node:test')

const { uploadLocalFileToApi } = require('../miniprogram/utils/signed-media-upload.js')

test('media upload passes the WeChat temp path directly to wx.uploadFile', async () => {
  let uploadOptions
  const wxApi = {
    uploadFile(options) {
      uploadOptions = options
      options.success({ statusCode: 200, data: '{"code":0,"data":{"result":{"asset_id":"asset-1"}}}' })
    },
  }

  const result = await uploadLocalFileToApi({
    wxApi,
    filePath: 'http://tmp/photo.jpg',
    url: 'http://127.0.0.1:18082/api/mojing/media/assets/upload',
    header: { Authorization: 'Bearer test' },
    formData: { session_id: 'session-1' },
  })

  assert.equal(uploadOptions.filePath, 'http://tmp/photo.jpg')
  assert.equal(uploadOptions.name, 'file')
  assert.equal(uploadOptions.header.Authorization, 'Bearer test')
  assert.equal(uploadOptions.formData.session_id, 'session-1')
  assert.equal(result.code, 0)
})
