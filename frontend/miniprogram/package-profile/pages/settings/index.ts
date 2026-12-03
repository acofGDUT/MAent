const SETTINGS_CHEVRON_SRC = '/assets/images/profile_menu_chevron.svg'
const SETTINGS_AGREEMENT_SRC = '/assets/images/settings_agreement.svg'
const SETTINGS_PRIVACY_SRC = '/assets/images/settings_privacy.svg'
const SETTINGS_VERSION_SRC = '/assets/images/settings_version.svg'

Page({
  data: {
    statusBarHeight: 0,
    chevronSrc: SETTINGS_CHEVRON_SRC,
    agreementSrc: SETTINGS_AGREEMENT_SRC,
    privacySrc: SETTINGS_PRIVACY_SRC,
    versionSrc: SETTINGS_VERSION_SRC,
    versionText: 'MagicMirror 1.0.0',
  },
  onLoad() {
    this.setData({ statusBarHeight: wx.getSystemInfoSync().statusBarHeight })
  },
  goBack() { wx.navigateBack() },
  goAgreement() { wx.navigateTo({ url: '/pages/legal/index?type=agreement' }) },
  goPrivacy() { wx.navigateTo({ url: '/pages/legal/index?type=privacy' }) },
})
