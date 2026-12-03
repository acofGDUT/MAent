const assert = require('node:assert/strict')
const fs = require('node:fs')
const path = require('node:path')
const test = require('node:test')

const projectRoot = path.resolve(__dirname, '..')
const componentFile = path.join(
  projectRoot,
  'miniprogram',
  'components',
  'biz',
  'growth-tracking',
  'index.js',
)

test('成长轨迹只引用包内持久化图片资源', () => {
  const source = fs.readFileSync(componentFile, 'utf8')
  assert.doesNotMatch(source, /figma\.com\/api\/mcp\/asset/)

  const assetPaths = [...source.matchAll(/['"](\/assets\/images\/growth-tracking\/[^'"]+)['"]/g)]
    .map((match) => match[1])
  assert.ok(assetPaths.length >= 7)

  for (const assetPath of new Set(assetPaths)) {
    const localPath = path.join(projectRoot, 'miniprogram', assetPath.slice(1))
    assert.equal(fs.existsSync(localPath), true, `missing local asset: ${assetPath}`)
  }
})
