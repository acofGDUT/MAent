const test = require('node:test')
const assert = require('node:assert/strict')
const fs = require('node:fs')
const ts = require('typescript')
function apiFor(response) {
 const exports = {}
 const source = fs.readFileSync(require.resolve('../miniprogram/api/skincare-cabinet.ts'), 'utf8')
 const output = ts.transpileModule(source, { compilerOptions: { module: ts.ModuleKind.CommonJS, target: ts.ScriptTarget.ES2020 } }).outputText
 new Function('require', 'exports', 'wx', output)(() => ({ getAccessToken: () => 'test-token', getTenantId: () => '1', getNgrokInterstitialBypassHeaders: () => ({}) }), exports, { uploadFile: options => options.success(response) })
 return exports.SkincareCabinetApi
}
test('404 纯文本响应不会被当成 JSON 解析', async () => {
 await assert.rejects(apiFor({ statusCode: 404, data: '404 - 你似乎来到了没有知识存在的荒原…' }).recognizeProduct('photo'), /产品识别服务暂不可用/)
})
test('网关错误和非法成功响应使用可读错误', async () => {
 for (const response of [{ statusCode: 502, data: '<html>bad gateway</html>' }, { statusCode: 200, data: '<html>bad response</html>' }, { statusCode: 200, data: 'null' }]) {
  await assert.rejects(apiFor(response).recognizeProduct('photo'), /产品识别服务/)
 }
})
test('合法结果保留大整数 ID 和版本', async () => {
 const result = await apiFor({ statusCode: 200, data: JSON.stringify({ code: 0, data: { id: '9007199254740993', version: 4 } }) }).recognizeProduct('photo')
 assert.equal(result.data.id, '9007199254740993')
 assert.equal(result.data.version, 4)
})
