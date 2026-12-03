const assert = require('node:assert/strict')
const fs = require('node:fs')
const test = require('node:test')
const ts = require('typescript')

function loadModule(file, requireImpl) {
  const source = fs.readFileSync(require.resolve(file), 'utf8')
  const output = ts.transpileModule(source, { compilerOptions: { module: ts.ModuleKind.CommonJS, target: ts.ScriptTarget.ES2020 } }).outputText
  const module = { exports: {} }
  new Function('require', 'exports', 'module', output)(requireImpl, module.exports, module)
  return module.exports
}

function loadPage(api = {}) {
  let page, account = 'account-a'
  const calls = []
  const storage = {}
  const navigations = []
  const wx = {
    getMenuButtonBoundingClientRect: () => ({ bottom: 60 }),
    showToast() {},
    switchTab(opts) { navigations.push(['switchTab', opts.url]) },
    redirectTo(opts) { navigations.push(['redirectTo', opts.url]) },
    navigateTo(opts) { navigations.push(['navigateTo', opts.url]) },
    getStorageSync: (key) => storage[key],
    setStorageSync: (key, value) => { storage[key] = value },
    removeStorageSync: (key) => { delete storage[key] },
    saveFile({ tempFilePath, success }) { success({ savedFilePath: `wxfile://store/${tempFilePath.replace(/^.*\//, '')}` }) },
    removeSavedFile() {},
  }
  global.wx = wx
  const cabinet = {
    cabinetAccountKey: () => account,
    skincareDateToPickerValue: value => value || '',
    pickCabinetProductImages: ({ preferred, commercialImg, userPhoto } = {}) => {
      const toHttps = (value) => {
        const url = String(value ?? '').trim()
        if (!url || /^(null|undefined)$/i.test(url)) return ''
        return url.replace(/^http:\/\//i, 'https://')
      }
      const chosen = toHttps(preferred) || String(preferred || '').trim()
      const commercial = toHttps(commercialImg)
      const shot = toHttps(userPhoto)
      const displayImage = chosen || commercial || shot
      return { displayImage, fallbackImage: [commercial, shot].find((url) => url && url !== displayImage) || '' }
    },
    SkincareCabinetApi: {
      updateProduct: async (id, data) => { calls.push(['update', id, data]); return { code: 0, data: { ...product, id, version: (product.version || 0) + 1, userPhoto: data.userPhoto || product.userPhoto } } },
      getProduct: async (id) => { calls.push(['get', id]); return { code: 0, data: { ...product, id } } },
      listProducts: async () => ({ code: 0, data: { list: [], total: 0 } }),
      ...api,
    },
  }
  const modules = {}
  const requireImpl = (name) => {
    if (String(name).includes('skincare-photo-entry')) return modules.photoEntry
    if (String(name).includes('skincare-cabinet')) return cabinet
    if (String(name).includes('member-user')) {
      return { uploadInfraFile: async ({ filePath }) => ({ code: 0, data: `https://cdn.example/${filePath}` }) }
    }
    return {}
  }
  modules.photoEntry = loadModule('../miniprogram/services/skincare-photo-entry.ts', requireImpl)
  const source = fs.readFileSync(require.resolve('../miniprogram/pages/skincare-cabinet/product-entry/index.ts'), 'utf8')
  const output = ts.transpileModule(source, { compilerOptions: { module: ts.ModuleKind.CommonJS, target: ts.ScriptTarget.ES2020 } }).outputText
  new Function('require', 'exports', 'Page', 'wx', output)(requireImpl, {}, value => { page = value }, wx)
  page.data = structuredClone(page.data)
  page.setData = patch => { for (const [key, value] of Object.entries(patch)) { const parts = key.split('.'); if (parts.length === 2) page.data[parts[0]][parts[1]] = value; else page.data[key] = value } }
  page.onLoad({})
  return { page, calls, navigations, photoEntry: modules.photoEntry, setAccount: value => { account = value } }
}

function loadHome(photoEntry) {
  let page
  const navigations = []
  const wx = {
    navigateTo(opts) { navigations.push(opts.url) },
    showToast() {},
  }
  const source = fs.readFileSync(require.resolve('../miniprogram/pages/skincare-cabinet/index.ts'), 'utf8')
  const output = ts.transpileModule(source, { compilerOptions: { module: ts.ModuleKind.CommonJS, target: ts.ScriptTarget.ES2020 } }).outputText
  new Function('require', 'exports', 'Page', 'wx', output)((name) => {
    if (String(name).includes('skincare-photo-entry')) return photoEntry
    return {}
  }, {}, value => { page = value }, wx)
  page.data = structuredClone(page.data)
  page.setData = patch => Object.assign(page.data, patch)
  return { page, navigations }
}

const product = { id: '9007199254740993', version: 4, brand: '测试品牌', productName: '面霜', inCabinet: false, usageStatus: 'using', usageStatusSource: 'unconfirmed', coreIngredients: ['甘油'] }

test('资料返回前保持进度页，完成后仅展示确认页；用户点击确认才更新原记录', async () => {
  let finish
  const { page, calls } = loadPage({ recognizeProduct: () => new Promise(resolve => { finish = resolve }) })
  page.setData({ image: 'wxfile://photo.jpg' })
  const pending = page.recognize()
  assert.equal(page.data.stage, 'recognizing')
  await page.onSave()
  assert.deepEqual(calls, [])
  finish({ code: 0, data: product })
  await pending
  assert.equal(page.data.stage, 'review')
  assert.equal(page.data.productId, product.id)
  assert.equal(page.data.form.usageStatus, '')
  assert.equal(calls.length, 1)
  assert.equal(calls[0][0], 'update')
  assert.equal(calls[0][2].userPhoto, 'https://cdn.example/wxfile://store/photo.jpg')
  assert.equal(calls[0][2].confirmInCabinet, undefined)
  await page.onSave()
  assert.equal(calls.length, 1)
  page.onStatusChange({ detail: { value: 0 } })
  await page.onSave()
  assert.equal(calls.length, 2)
  assert.equal(calls[1][0], 'update')
  assert.equal(calls[1][1], product.id)
  assert.equal(calls[1][2].confirmInCabinet, true)
})

test('返回或切换账号后，识别结果不会进入当前确认页', async () => {
  for (const action of ['unload', 'account']) {
    let finish
    const { page, setAccount, calls, photoEntry } = loadPage({ recognizeProduct: () => new Promise(resolve => { finish = resolve }) })
    page.setData({ image: 'wxfile://photo.jpg' })
    const pending = page.recognize()
    if (action === 'unload') page.onUnload(); else setAccount('account-b')
    finish({ code: 0, data: product })
    await pending
    assert.equal(page.data.stage, 'recognizing')
    assert.equal(page.data.productId, '')
    if (action === 'unload') {
      assert.equal(photoEntry.getPhotoEntrySession().stage, 'review')
      assert.equal(photoEntry.getPhotoEntrySession().productId, product.id)
      assert.equal(calls[0][2].userPhoto, 'https://cdn.example/wxfile://store/photo.jpg')
    } else {
      assert.equal(photoEntry.getPhotoEntrySession(), null)
    }
  }
})

test('未完成或失败结果不能伪装为识别成功；重试后才展示确认页', async () => {
  let attempts = 0
  const { page, calls } = loadPage({ recognizeProduct: async () => ++attempts === 1 ? { code: 0, data: { brand: '品牌', productName: '名称' } } : { code: 0, data: product } })
  page.setData({ image: 'wxfile://photo.jpg' })
  await page.recognize()
  assert.equal(page.data.stage, 'error')
  await page.onSave()
  assert.deepEqual(calls, [])
  await page.recognize()
  assert.equal(page.data.stage, 'review')
})

test('复用已入柜产品，保留其使用状态和版本', async () => {
  const { page } = loadPage({ recognizeProduct: async () => ({ code: 0, data: { ...product, inCabinet: true, usageStatus: 'paused', usageStatusSource: 'user_confirmed', backupQuantity: 2 } }) })
  page.setData({ image: 'wxfile://photo.jpg' })
  await page.recognize()
  assert.equal(page.data.alreadyInCabinet, true)
  assert.equal(page.data.editing, false)
  assert.equal(page.data.form.usageStatus, 'paused')
  assert.equal(page.data.form.backupQuantity, '2')
  assert.equal(page.data.version, 5)
})

test('没有图片或产品 ID 时不能走空白手动录入', async () => {
  const { page, calls } = loadPage()
  assert.equal(page.data.stage, 'error')
  await page.onSave()
  assert.deepEqual(calls, [])
})

test('离开识别页后首页显示进度圆点，点进去回到识别中或确认录入', async () => {
  let finish
  const { page, photoEntry } = loadPage({ recognizeProduct: () => new Promise(resolve => { finish = resolve }) })
  page.setData({ image: 'wxfile://photo.jpg' })
  const pending = page.recognize()
  page.onUnload()
  const home = loadHome(photoEntry)
  home.page.setData({
    photoEntryActive: true,
    photoEntryStage: photoEntry.getPhotoEntrySession().stage,
    photoEntryImage: photoEntry.getPhotoEntrySession().image,
    photoEntryCta: photoEntry.photoEntryActionLabel(photoEntry.getPhotoEntrySession().stage),
  })
  assert.equal(home.page.data.photoEntryActive, true)
  assert.equal(home.page.data.photoEntryStage, 'recognizing')
  home.page.onCameraTap()
  assert.equal(home.navigations[0], `/pages/skincare-cabinet/product-entry/index?image=${encodeURIComponent(photoEntry.getPhotoEntrySession().image)}`)
  finish({ code: 0, data: product })
  await pending
  assert.equal(photoEntry.getPhotoEntrySession().stage, 'review')
  assert.match(photoEntry.getPhotoEntrySession().image, /^https:\/\//)
  home.page.onCameraTap()
  assert.equal(home.navigations[1], `/pages/skincare-cabinet/product-entry/index?id=${product.id}&from=photo`)
})

test('拍照进度页返回护肤柜，不回到相机', () => {
  const { page, navigations } = loadPage()
  page._fromPhoto = true
  page.onBack()
  assert.deepEqual(navigations, [['switchTab', '/pages/skincare-cabinet/index']])
})

test('确认页展示拍摄图，检索商业图只作回退', () => {
  const { page } = loadPage()
  page._fromPhoto = true
  page.setData({ image: 'wxfile://photo.jpg' })
  page.applyDraft({ ...product, commercialImg: 'https://cdn.example/official.jpg', userPhoto: '' })
  assert.equal(page.data.image, 'wxfile://photo.jpg')
  page.applyDraft({ ...product, commercialImg: 'https://cdn.example/official.jpg', userPhoto: 'https://cdn.example/shot.jpg' })
  assert.equal(page.data.image, 'https://cdn.example/shot.jpg')
})

test('清缓存后从待入柜产品恢复进度圆，不把会话图当成待入柜拍照', async () => {
  const pending = { ...product, inCabinet: false, userPhoto: 'https://cdn.example/skincare/photo.jpg' }
  const agent = { ...product, id: '11', inCabinet: false, userPhoto: 'https://cdn.example/app-chat/user-1/photo.jpg' }
  const { photoEntry, setAccount } = loadPage({
    listProducts: async () => ({ code: 0, data: { list: [agent, pending], total: 2 } }),
  })
  photoEntry.clearPhotoEntrySession()
  setAccount('account-a')
  const restored = await photoEntry.restorePhotoEntrySessionFromCabinet()
  assert.equal(restored.productId, pending.id)
  assert.equal(restored.stage, 'review')
  assert.equal(restored.image, pending.userPhoto)
  assert.equal(photoEntry.isPhotoEntryUserPhoto(agent.userPhoto), false)
})
