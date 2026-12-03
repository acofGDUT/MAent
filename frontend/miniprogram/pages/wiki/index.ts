import { getAccessToken } from '../../utils/request'
import { fetchAndPromptAccountCancellationIfNeeded } from '../../utils/account-cancel-guard'
import { ensureCustomTabBarVisible, syncCustomTabBarForPage } from '../../utils/skin-diary-tab'

Page({
  onShow() {
    syncCustomTabBarForPage(this, 'wiki')
    ensureCustomTabBarVisible()
    if (getAccessToken()) {
      void fetchAndPromptAccountCancellationIfNeeded()
    }
  },
})
