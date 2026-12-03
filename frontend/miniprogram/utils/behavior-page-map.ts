const PAGE_ID_BY_ROUTE: Record<string, string> = {
  'pages/splash/index': 'page.splash',
  'pages/onboard/index': 'page.onboard',
  'pages/activate/index': 'page.activate',
  'pages/phone-login/index': 'page.phone_login',
  'pages/provisioning-choice/index': 'page.provisioning_choice',
  'pages/legal/index': 'page.legal',
  'pages/bind-mirror/index': 'page.bind_mirror',
  'pages/wifi-setup/index': 'page.wifi_setup',
  'pages/bind-result/index': 'page.bind_result',
  'pages/chat/index': 'page.chat_home',
  'pages/chat-detail/index': 'page.chat_home',
  'pages/chat-session/index': 'page.chat_detail',
  'pages/wiki/index': 'page.wiki',
  'pages/profile/index': 'page.profile',
  'pages/profile-edit/index': 'page.profile_edit',
  'package-profile/pages/nickname-edit/index': 'page.nickname_edit',
  'package-profile/pages/phone-rebind/index': 'page.phone_rebind',
  'package-profile/pages/settings/index': 'page.settings',
  'pages/device-manage/index': 'page.device_manage',
  'pages/device-detail/index': 'page.device_detail',
  'pages/camera/index': 'page.camera',
  'pages/report-history/index': 'page.skin_diary_history',
  'pages/skin-diary-history-detail/index': 'page.skin_diary_history_detail',
  'pages/skin-diary-entry/index': 'page.skin_diary_entry',
  'pages/skin-diary/index': 'page.skin_diary_home',
  'pages/deep-report/index': 'page.deep_report',
  'package-report/pages/deep-report/index': 'page.deep_report',
  'pages/deep-report-overview/index': 'page.deep_report_overview',
  'package-report/pages/deep-report-overview/index': 'page.deep_report_overview',
  'pages/deep-report-history/index': 'page.deep_report_history',
  'package-report/pages/deep-report-history/index': 'page.deep_report_history',
  'pages/skincare-cabinet/index': 'page.cabinet_home',
  'pages/skincare-cabinet/recognize/index': 'page.cabinet_recognize',
  'pages/skincare-cabinet/product-list/index': 'page.cabinet_products',
  'pages/flow-failure/index': 'page.flow_failure',
  'package-scan/pages/scan/index': 'page.device_scan',
}
export function resolveBehaviorPageId(
  route: string,
  options: Record<string, string | undefined> = {},
): string {
  const normalizedRoute = route.replace(/^\//, '')
  if (normalizedRoute === 'pages/chat-detail/index') {
    const type = options.type
    if (type === 'report') return 'page.chat_detail.report'
    if (type === 'device') return 'page.chat_detail.device'
    return 'page.chat_detail.genie'
  }
  if (normalizedRoute === 'pages/chat-session/index') {
    const type = options.type
    if (type === 'report') return 'page.chat_detail.report'
    if (type === 'device') return 'page.chat_detail.device'
    return 'page.chat_detail.genie'
  }
  if (normalizedRoute === 'pages/generation-progress/index') {
    return options.kind === 'deep-report'
      ? 'page.generation_progress.deep_report'
      : 'page.generation_progress.skin_diary'
  }
  return PAGE_ID_BY_ROUTE[normalizedRoute] || `page.unknown.${normalizeRoute(normalizedRoute)}`
}

function normalizeRoute(route: string): string {
  const normalized = route
    .replace(/\/index$/, '')
    .replace(/^pages\//, '')
    .replace(/^package-scan\/pages\//, 'scan.')
    .replace(/^package-report\/pages\//, 'report.')
    .replace(/^package-profile\/pages\//, 'profile.')
    .replace(/[^a-zA-Z0-9]+/g, '.')
    .replace(/^\.+|\.+$/g, '')
    .toLowerCase()
  return normalized || 'unknown'
}
