/**
 * Cross-page photo-entry session: keep one in-flight recognize job, persist the
 * photo locally and on the pending cabinet product, and let the cabinet home
 * resume recognizing or confirm-entry after storage is cleared.
 */
import { uploadInfraFile } from '../api/member-user'
import { cabinetAccountKey, SkincareCabinetApi, type SkincareProductRespVO } from '../api/skincare-cabinet'

export const SKINCARE_PHOTO_ENTRY_SESSION_KEY = 'skincare_photo_entry_session_v1'

export type PhotoEntryStage = 'recognizing' | 'review' | 'error'

export interface PhotoEntrySession {
  accountKey: string
  image: string
  productId: string
  stage: PhotoEntryStage
  error: string
}

type SessionListener = (session: PhotoEntrySession | null) => void
type RecognizeJob = { account: string; image: string; promise: Promise<SkincareProductRespVO> }

const listeners = new Set<SessionListener>()
let memorySession: PhotoEntrySession | null = null
let recognizeJob: RecognizeJob | null = null
let recognizeEpoch = 0
let restoring = false

function isSession(value: unknown): value is PhotoEntrySession {
  if (!value || typeof value !== 'object') return false
  const session = value as PhotoEntrySession
  return typeof session.accountKey === 'string'
    && typeof session.image === 'string'
    && typeof session.productId === 'string'
    && (session.stage === 'recognizing' || session.stage === 'review' || session.stage === 'error')
    && typeof session.error === 'string'
}

function isRemoteUrl(value: string): boolean {
  return /^https?:\/\//i.test(value)
}

function isSavedFilePath(value: string): boolean {
  return /wxfile:\/\/(?:store|_fs)/i.test(value) || /\/usr\//i.test(value)
}

/** Chat photos use `app-chat/`; photo-entry uploads go through infra `skincare`. */
export function isPhotoEntryUserPhoto(url: string): boolean {
  if (!isRemoteUrl(url) || /app-chat/i.test(url)) return false
  return true
}

function readStored(): PhotoEntrySession | null {
  try {
    const raw = wx.getStorageSync(SKINCARE_PHOTO_ENTRY_SESSION_KEY)
    return isSession(raw) ? raw : null
  } catch (_) {
    return null
  }
}

function writeStored(session: PhotoEntrySession | null) {
  try {
    if (session) wx.setStorageSync(SKINCARE_PHOTO_ENTRY_SESSION_KEY, session)
    else wx.removeStorageSync(SKINCARE_PHOTO_ENTRY_SESSION_KEY)
  } catch (_) { /* Keep the in-memory session even if storage is unavailable. */ }
}

function notify() {
  const session = getPhotoEntrySession()
  listeners.forEach((listener) => listener(session))
}

function forgetSavedImage(image: string) {
  if (!image || isRemoteUrl(image) || !isSavedFilePath(image)) return
  try { wx.removeSavedFile({ filePath: image }) } catch (_) { /* Quota cleanup is best-effort. */ }
}

function persistLocalImage(image: string): Promise<string> {
  if (!image || isRemoteUrl(image) || isSavedFilePath(image)) return Promise.resolve(image)
  return new Promise((resolve) => {
    wx.saveFile({
      tempFilePath: image,
      success: (res) => resolve(res.savedFilePath || image),
      fail: () => resolve(image),
    })
  })
}

async function persistRemoteImage(image: string): Promise<string> {
  if (!image) return ''
  if (isRemoteUrl(image)) return image
  const upload = await uploadInfraFile({ filePath: image, directory: 'skincare' })
  return upload.code === 0 && upload.data && isRemoteUrl(upload.data) ? upload.data : ''
}

async function persistRecognizedPhoto(image: string, product: SkincareProductRespVO): Promise<SkincareProductRespVO> {
  const remote = await persistRemoteImage(image).catch(() => '')
  const displayImage = remote || image
  if (!remote || !product.id) return { ...product, userPhoto: product.userPhoto || displayImage }
  let expectedVersion = product.version
  for (let attempt = 0; attempt < 2; attempt += 1) {
    try {
      const patched = await SkincareCabinetApi.updateProduct(
        product.id,
        { expectedVersion, userPhoto: remote },
        { showLoading: false, showError: false },
      )
      if (patched.code === 0 && patched.data?.id === product.id) {
        return {
          ...product,
          userPhoto: patched.data.userPhoto || remote,
          version: Number(patched.data.version) || expectedVersion,
        }
      }
      const latest = await SkincareCabinetApi.getProduct(product.id, { showLoading: false, showError: false })
      if (latest.code === 0 && latest.data?.id === product.id) {
        if (isRemoteUrl(latest.data.userPhoto || '') && latest.data.userPhoto === remote) {
          return { ...product, userPhoto: latest.data.userPhoto, version: latest.data.version || expectedVersion }
        }
        expectedVersion = latest.data.version || expectedVersion
      }
    } catch (_) { /* Keep the captured photo on the confirm page even if cabinet write lags. */ }
  }
  return { ...product, userPhoto: remote }
}

export function photoEntryActionLabel(stage?: PhotoEntryStage | ''): string {
  if (stage === 'review') return '继续确认录入'
  if (stage === 'error') return '查看识别结果'
  return '查看识别进度'
}

export function getPhotoEntrySession(): PhotoEntrySession | null {
  const account = cabinetAccountKey()
  const session = memorySession || readStored()
  if (!session) return null
  if (!account || session.accountKey !== account) {
    memorySession = null
    writeStored(null)
    return null
  }
  memorySession = session
  return session
}

export function setPhotoEntrySession(patch: {
  image?: string
  productId?: string
  stage: PhotoEntryStage
  error?: string
}): PhotoEntrySession | null {
  const account = cabinetAccountKey()
  if (!account) return null
  const current = getPhotoEntrySession()
  const next: PhotoEntrySession = {
    accountKey: account,
    image: patch.image ?? current?.image ?? '',
    productId: patch.productId !== undefined ? patch.productId : (current?.productId ?? ''),
    stage: patch.stage,
    error: patch.error ?? '',
  }
  if (!next.image && !next.productId) return current
  memorySession = next
  writeStored(next)
  notify()
  return next
}

export function clearPhotoEntrySession() {
  const previous = memorySession || readStored()
  recognizeEpoch += 1
  recognizeJob = null
  memorySession = null
  writeStored(null)
  if (previous?.image) forgetSavedImage(previous.image)
  notify()
}

export function subscribePhotoEntrySession(listener: SessionListener): () => void {
  listeners.add(listener)
  listener(getPhotoEntrySession())
  return () => { listeners.delete(listener) }
}

/**
 * A failed attempt keeps the saved file in the session while the page query can
 * still be the temp path. saveFile has already moved that temp file.
 */
export function photoEntryImageForOpen(requested: string): string {
  const session = getPhotoEntrySession()
  if (!session || session.stage !== 'error' || !session.image || session.image === requested) return requested
  if (!isSavedFilePath(session.image) && !isRemoteUrl(session.image)) return requested
  if (isSavedFilePath(requested) || isRemoteUrl(requested)) return requested
  return session.image
}

export function photoEntryResumeUrl(): string | null {
  const session = getPhotoEntrySession()
  if (!session) return null
  if (session.productId && /^[1-9][0-9]*$/.test(session.productId)) {
    return `/pages/skincare-cabinet/product-entry/index?id=${session.productId}&from=photo`
  }
  if (session.image) {
    return `/pages/skincare-cabinet/product-entry/index?image=${encodeURIComponent(session.image)}`
  }
  return null
}

/** After 清缓存, rebuild the home orb from the latest photo-origin pending product. */
export async function restorePhotoEntrySessionFromCabinet(): Promise<PhotoEntrySession | null> {
  if (getPhotoEntrySession() || restoring) return getPhotoEntrySession()
  restoring = true
  try {
    const response = await SkincareCabinetApi.listProducts({
      scope: 'researched_not_recorded',
      pageNo: 1,
      pageSize: 20,
    })
    if (getPhotoEntrySession()) return getPhotoEntrySession()
    const product = (response.code === 0 ? response.data?.list : [])?.find((item) => (
      item.inCabinet === false && isPhotoEntryUserPhoto(item.userPhoto || '')
    ))
    if (!product?.id) return null
    return setPhotoEntrySession({
      image: product.userPhoto,
      productId: product.id,
      stage: 'review',
      error: '',
    })
  } catch (_) {
    return getPhotoEntrySession()
  } finally {
    restoring = false
  }
}

export function startOrJoinPhotoRecognize(image: string): Promise<SkincareProductRespVO> {
  const account = cabinetAccountKey()
  if (!account) return Promise.reject(new Error('请先登录后再识别产品'))
  if (recognizeJob && recognizeJob.account === account) {
    return recognizeJob.promise
  }
  const epoch = recognizeEpoch
  const job: RecognizeJob = { account, image, promise: Promise.resolve(null as unknown as SkincareProductRespVO) }
  setPhotoEntrySession({ image, productId: '', stage: 'recognizing', error: '' })
  const localImagePromise = persistLocalImage(image).then((localImage) => {
    if (epoch === recognizeEpoch && cabinetAccountKey() === account) {
      setPhotoEntrySession({ image: localImage, productId: '', stage: 'recognizing', error: '' })
    }
    return localImage
  })
  job.promise = (async () => {
    // saveFile moves the temp file, so both uploads must use the saved path.
    const localImage = await localImagePromise.catch(() => image)
    const remoteUpload = persistRemoteImage(localImage).catch(() => '')
    try {
      const response = await SkincareCabinetApi.recognizeProduct(localImage)
      if (cabinetAccountKey() !== account) throw new Error('登录状态已变化，请重新识别')
      if (response.code !== 0 || !response.data?.id || !response.data.brand || !response.data.productName) {
        throw new Error('产品资料暂未完成，请重试')
      }
      let product = response.data
      if (epoch === recognizeEpoch && cabinetAccountKey() === account) {
        const remote = await remoteUpload
        product = await persistRecognizedPhoto(remote || localImage, product)
        setPhotoEntrySession({
          image: product.userPhoto || remote || localImage,
          productId: product.id,
          stage: 'review',
          error: '',
        })
      }
      return product
    } catch (error) {
      if (epoch === recognizeEpoch && cabinetAccountKey() === account) {
        setPhotoEntrySession({
          image: localImage,
          stage: 'error',
          error: error instanceof Error ? error.message : '识别失败，请重拍后再试',
        })
      }
      throw error
    } finally {
      if (recognizeJob === job) recognizeJob = null
    }
  })()
  recognizeJob = job
  return job.promise
}
